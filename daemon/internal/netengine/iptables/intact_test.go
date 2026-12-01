package iptables

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

func TestIntactFollowsTheKernel(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		table  plan.Table
		owner  Owner
		damage func(k *simKernel)
	}{
		{"netd flushes filter INPUT", proxyTable(t, netengine.ModeTProxy), OwnerProxy,
			func(k *simKernel) { k.tables[tableFilter].rules["INPUT"] = nil }},
		{"netd flushes mangle PREROUTING", proxyTable(t, netengine.ModeTProxy), OwnerProxy,
			func(k *simKernel) { k.tables[tableMangle].rules["PREROUTING"] = nil }},
		{"a jump appears twice", proxyTable(t, netengine.ModeRedirect), OwnerProxy,
			func(k *simKernel) {
				out := k.tables[tableNAT].rules["OUTPUT"]
				k.tables[tableNAT].rules["OUTPUT"] = append(out, out...)
			}},
		{"a guard rule is lost", guardTable(t), OwnerGuard,
			func(k *simKernel) {
				locked := k.tables[tableFilter].rules["SATSUMA_GUARD_LOCKED"]
				k.tables[tableFilter].rules["SATSUMA_GUARD_LOCKED"] = locked[:len(locked)-1]
			}},
		{"a stale chain is left", guardTable(t), OwnerGuard,
			func(k *simKernel) { k.tables[tableFilter].declare("SATSUMA_GUARD_OLD") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := newSimRunner()
			b := newTestBackend(run)
			if err := b.ApplyTable(ctx, tt.table, tt.owner, true); err != nil {
				t.Fatalf("ApplyTable: %v", err)
			}
			checkIntact(t, b, tt.table, tt.owner, true)
			tt.damage(run.v4)
			checkIntact(t, b, tt.table, tt.owner, false)
			if err := b.ApplyTable(ctx, tt.table, tt.owner, true); err != nil {
				t.Fatalf("ApplyTable again: %v", err)
			}
			checkIntact(t, b, tt.table, tt.owner, true)
		})
	}
}

func checkIntact(t *testing.T, b *Backend, table plan.Table, owner Owner, want bool) {
	t.Helper()
	got, err := b.Intact(context.Background(), table, owner, true)
	if err != nil || got != want {
		t.Fatalf("Intact = %v, %v; want %v", got, err, want)
	}
}

func TestIntactSeesTheOtherOwnerAsForeign(t *testing.T) {
	run := newSimRunner()
	b := newTestBackend(run)
	ctx := context.Background()
	if err := b.ApplyTable(ctx, guardTable(t), OwnerGuard, true); err != nil {
		t.Fatal(err)
	}
	proxy := proxyTable(t, netengine.ModeRedirect)
	if err := b.ApplyTable(ctx, proxy, OwnerProxy, true); err != nil {
		t.Fatal(err)
	}
	checkIntact(t, b, proxy, OwnerProxy, true)
	checkIntact(t, b, guardTable(t), OwnerGuard, true)
}

// TestApplyTableReportsIPv6Failure (SAT-011): an IPv6 restore that fails
// after the IPv4 one succeeded is an error, so the caller retries.
func TestApplyTableReportsIPv6Failure(t *testing.T) {
	boom := errors.New("exit status 4: another app is currently holding the xtables lock")
	run := &fakeRunner{
		saves: map[string]string{testBins.Save4: emptySave, testBins.Save6: emptySave},
		fail:  map[string]error{testBins.Restore6: boom},
	}
	err := newTestBackend(run).ApplyTable(context.Background(), guardTable(t), OwnerGuard, true)
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), "ip6tables-restore") {
		t.Fatalf("error = %v, want the IPv6 failure", err)
	}
	restores := run.restores()
	if len(restores) != 2 || restores[0].name != testBins.Restore4 || restores[1].name != testBins.Restore6 {
		t.Fatalf("restores = %v", restores)
	}
}
