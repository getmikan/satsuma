package guard

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/filter/filtertest"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

var quiet = slog.New(slog.DiscardHandler)

func locked(uids ...uint32) netengine.GuardState {
	return netengine.GuardState{Enabled: true, LockedUIDs: uids, ActiveTunIfaces: []string{"satsuma0"}}
}

func fakes() (*filtertest.Log, *filtertest.Table, *filtertest.Table) {
	log := &filtertest.Log{}
	return log,
		&filtertest.Table{Kind: netengine.BackendNftables, Log: log},
		&filtertest.Table{Kind: netengine.BackendIptables, Log: log}
}

func TestApplyPrefersNftablesAndClearsIptables(t *testing.T) {
	log, nft, ipt := fakes()
	k := NewKeeper(quiet, nft, ipt)
	if err := k.Apply(context.Background(), locked(10123)); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if diff := cmp.Diff([]string{"nftables replace satsuma_guard", "iptables remove"}, log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	log.Ops = nil
	if err := k.Apply(context.Background(), locked(10123, 10245)); err != nil {
		t.Fatalf("second Apply: %v", err)
	}
	if diff := cmp.Diff([]string{"nftables update satsuma_guard"}, log.Ops); diff != "" {
		t.Fatalf("a set change must only update the sets (-want +got):\n%s", diff)
	}
	set, _ := nft.Present.Set(netengine.SetLockedUIDs)
	if diff := cmp.Diff([]uint32{10123, 10245}, set.UIDs); diff != "" {
		t.Fatalf("locked uids (-want +got):\n%s", diff)
	}
}

func TestApplyFallsBackToIptables(t *testing.T) {
	log, nft, ipt := fakes()
	nft.ReplaceErr = errors.New("nf_tables: operation not supported")
	k := NewKeeper(quiet, nft, ipt)
	if err := k.Apply(context.Background(), locked(10123)); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := []string{"nftables replace satsuma_guard", "iptables replace satsuma_guard", "nftables remove"}
	if diff := cmp.Diff(want, log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if ipt.Present == nil || ipt.Present.Chains[0].Name != plan.ChainGuard {
		t.Fatalf("iptables got the wrong plan flavour: %+v", ipt.Present)
	}
}

func TestApplyReportsEveryBackend(t *testing.T) {
	_, nft, ipt := fakes()
	nft.Unavailable = errors.New("no nf_tables")
	ipt.ReplaceErr = errors.New("iptables-restore: exit status 1")
	err := NewKeeper(quiet, nft, ipt).Apply(context.Background(), locked(10123))
	if err == nil || !strings.Contains(err.Error(), "no nf_tables") || !strings.Contains(err.Error(), "exit status 1") {
		t.Fatalf("error = %v", err)
	}
}

func TestApplyInvalidStateDoesNotFallBack(t *testing.T) {
	log, nft, ipt := fakes()
	err := NewKeeper(quiet, nft, ipt).Apply(context.Background(), locked(1000))
	if !errors.Is(err, netengine.ErrInvalidState) || len(log.Ops) != 0 {
		t.Fatalf("error = %v, operations = %v", err, log.Ops)
	}
}

func TestDisabledGuardTearsDown(t *testing.T) {
	log, nft, ipt := fakes()
	k := NewKeeper(quiet, nft, ipt)
	if err := k.Apply(context.Background(), locked(10123)); err != nil {
		t.Fatal(err)
	}
	log.Ops = nil
	if err := k.Apply(context.Background(), netengine.GuardState{}); err != nil {
		t.Fatalf("Apply(disabled): %v", err)
	}
	if diff := cmp.Diff([]string{"nftables remove", "iptables remove"}, log.Ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if nft.Present != nil {
		t.Fatal("guard still present")
	}
}

func TestTeardownFailsWhenTheHolderIsGone(t *testing.T) {
	_, nft, ipt := fakes()
	k := NewKeeper(quiet, nft, ipt)
	if err := k.Apply(context.Background(), locked(10123)); err != nil {
		t.Fatal(err)
	}
	nft.Unavailable = errors.New("netlink: timeout")
	if err := k.Teardown(context.Background()); err == nil {
		t.Fatal("teardown hid that the guard may still be in nftables")
	}
}

func TestCountersFindTheHolder(t *testing.T) {
	_, nft, ipt := fakes()
	ipt.Present = &plan.Table{Name: netengine.GuardTableName}
	ipt.Counted = netengine.GuardCounters{Packets: 7, Bytes: 420}
	// A fresh process: the guard was raised by early-guard.
	got, err := NewKeeper(quiet, nft, ipt).Counters(context.Background())
	if err != nil || got != ipt.Counted {
		t.Fatalf("Counters = %+v, %v; want %+v", got, err, ipt.Counted)
	}
	got, err = NewKeeper(quiet, &filtertest.Table{Kind: netengine.BackendNftables}).Counters(context.Background())
	if err != nil || got != (netengine.GuardCounters{}) {
		t.Fatalf("Counters without a guard = %+v, %v", got, err)
	}
}

func TestDescribeNamesTheGuardOnlyWhenPresent(t *testing.T) {
	_, nft, ipt := fakes()
	nft.Unavailable = errors.New("no nf_tables")
	k := NewKeeper(quiet, nft, ipt)
	text, err := k.Describe(context.Background())
	if err != nil || !strings.Contains(text, "unavailable") || !strings.Contains(text, "guard table: none") {
		t.Fatalf("Describe = %q, %v", text, err)
	}
	if strings.Contains(text, netengine.GuardTableName) {
		t.Fatalf("an absent guard is named:\n%s", text)
	}
	if err := k.Apply(context.Background(), locked(10123)); err != nil {
		t.Fatal(err)
	}
	text, err = k.Describe(context.Background())
	if err != nil || !strings.Contains(text, "guard on iptables:\ntable "+netengine.GuardTableName) || strings.Contains(text, "none") {
		t.Fatalf("Describe = %q, %v", text, err)
	}
}
