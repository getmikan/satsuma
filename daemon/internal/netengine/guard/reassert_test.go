package guard

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter/filtertest"
	"github.com/getmikan/satsuma/daemon/internal/netengine/iptables"
)

func TestReassertWithoutGuardDoesNothing(t *testing.T) {
	log, nft, ipt := fakes()
	k := NewKeeper(quiet, nft, ipt)
	if restored, err := k.Reassert(context.Background()); restored || err != nil || len(log.Ops) != 0 {
		t.Fatalf("Reassert = %v, %v, operations %v", restored, err, log.Ops)
	}
	if err := k.Apply(context.Background(), locked(10123)); err != nil {
		t.Fatal(err)
	}
	if err := k.Teardown(context.Background()); err != nil {
		t.Fatal(err)
	}
	log.Ops = nil
	if restored, err := k.Reassert(context.Background()); restored || err != nil || len(log.Ops) != 0 {
		t.Fatalf("Reassert after the teardown = %v, %v, operations %v", restored, err, log.Ops)
	}
}

func TestReassertGuard(t *testing.T) {
	tests := []struct {
		name   string
		damage func(nft, ipt *filtertest.Table)
		forced bool
		want   []string
	}{
		{"intact: reads only", func(_, _ *filtertest.Table) {}, false, nil},
		{"table removed", func(nft, _ *filtertest.Table) { nft.Present = nil }, false, []string{"nftables replace satsuma_guard"}},
		{"jump flushed", func(_, ipt *filtertest.Table) { ipt.Unhooked = true }, true, []string{"iptables update satsuma_guard"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, nft, ipt := fakes()
			k := NewKeeper(quiet, nft, ipt)
			if tt.forced {
				k = NewKeeper(quiet, ipt)
			}
			if err := k.Apply(context.Background(), locked(10123)); err != nil {
				t.Fatal(err)
			}
			tt.damage(nft, ipt)
			log.Ops = nil
			restored, err := k.Reassert(context.Background())
			if err != nil || restored != (tt.want != nil) {
				t.Fatalf("Reassert = %v, %v", restored, err)
			}
			if diff := cmp.Diff(tt.want, log.Ops); diff != "" {
				t.Fatalf("operations (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReassertRetriesAFailedApply(t *testing.T) {
	_, nft, ipt := fakes()
	nft.Unavailable = errors.New("no nf_tables")
	ipt.ReplaceErr = errors.New("iptables-restore: exit status 4")
	k := NewKeeper(quiet, nft, ipt)
	if err := k.Apply(context.Background(), locked(10123, 10245)); err == nil {
		t.Fatal("a failed apply must be reported")
	}
	ipt.ReplaceErr = nil
	restored, err := k.Reassert(context.Background())
	if !restored || err != nil {
		t.Fatalf("Reassert = %v, %v", restored, err)
	}
	set, _ := ipt.Present.Set(netengine.SetLockedUIDs)
	if diff := cmp.Diff([]uint32{10123, 10245}, set.UIDs); diff != "" {
		t.Fatalf("Reassert applied another state (-want +got):\n%s", diff)
	}
}

func TestInvalidRequestKeepsTheGuard(t *testing.T) {
	log, nft, ipt := fakes()
	k := NewKeeper(quiet, nft, ipt)
	if err := k.Apply(context.Background(), locked(10123)); err != nil {
		t.Fatal(err)
	}
	if err := k.Apply(context.Background(), locked(1000)); !errors.Is(err, netengine.ErrInvalidState) {
		t.Fatalf("error = %v, want ErrInvalidState", err)
	}
	log.Ops = nil
	if restored, err := k.Reassert(context.Background()); restored || err != nil || len(log.Ops) != 0 {
		t.Fatalf("an invalid request replaced the guard: %v, %v, %v", restored, err, log.Ops)
	}
}

// ip6FailingRunner stands in for iptables-save and iptables-restore; the
// IPv6 restore fails while broken is set, like a held xtables lock.
type ip6FailingRunner struct {
	broken  bool
	scripts map[string]string
}

const emptyFilterSave = "*filter\n:INPUT ACCEPT [0:0]\n:FORWARD ACCEPT [0:0]\n:OUTPUT ACCEPT [0:0]\nCOMMIT\n"

func (r *ip6FailingRunner) Run(_ context.Context, name string, _ []string, stdin []byte) ([]byte, error) {
	if strings.HasSuffix(name, "-save") {
		return []byte(emptyFilterSave), nil
	}
	if r.broken && strings.HasPrefix(name, "ip6tables") {
		return nil, errors.New("exit status 4: another app is currently holding the xtables lock")
	}
	r.scripts[name] = string(stdin)
	return nil, nil
}

// TestHalfAppliedIptablesGuardIsRetried (SAT-011): the IPv4 run succeeds,
// the IPv6 run fails; the apply reports it and the next Reassert finishes
// the job with the requested state.
func TestHalfAppliedIptablesGuardIsRetried(t *testing.T) {
	run := &ip6FailingRunner{broken: true, scripts: map[string]string{}}
	bins := iptables.Binaries{Restore4: "iptables-restore", Save4: "iptables-save", Restore6: "ip6tables-restore", Save6: "ip6tables-save"}
	table := filter.NewIptablesTable(iptables.NewBackend(run, bins, nil), netengine.GuardTableName, iptables.OwnerGuard, true)
	k := NewKeeper(quiet, table)
	ctx := context.Background()

	err := k.Apply(ctx, locked(10123))
	if err == nil || !strings.Contains(err.Error(), "ip6tables") {
		t.Fatalf("Apply = %v, want the IPv6 failure", err)
	}
	if !strings.Contains(run.scripts["iptables-restore"], "--uid-owner 10123") || run.scripts["ip6tables-restore"] != "" {
		t.Fatalf("want IPv4 applied and IPv6 not: %v", run.scripts)
	}

	run.broken = false
	restored, err := k.Reassert(ctx)
	if !restored || err != nil {
		t.Fatalf("Reassert = %v, %v", restored, err)
	}
	if !strings.Contains(run.scripts["ip6tables-restore"], "--uid-owner 10123") {
		t.Fatalf("IPv6 still lacks the lock:\n%s", run.scripts["ip6tables-restore"])
	}
}
