package engine

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

func TestReassertWithoutStateDoesNothing(t *testing.T) {
	e, err := New(netengine.Options{})
	if err != nil {
		t.Fatal(err)
	}
	restored, err := e.Reassert(context.Background())
	if restored || err != nil || e.(*Engine).comps != nil {
		t.Fatalf("Reassert on a fresh engine = %v, %v; touched: %v", restored, err, e.(*Engine).comps != nil)
	}

	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.ApplyProxy(ctx, tproxyState()); err != nil {
		t.Fatal(err)
	}
	if err := r.engine.TeardownProxy(ctx); err != nil {
		t.Fatal(err)
	}
	r.log.Ops = nil
	if restored, err := r.engine.Reassert(ctx); restored || err != nil || len(r.log.Ops) != 0 {
		t.Fatalf("Reassert after the teardown = %v, %v, operations %v", restored, err, r.log.Ops)
	}
}

func TestReassertIntactStateOnlyReads(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.ApplyProxy(ctx, tproxyState()); err != nil {
		t.Fatal(err)
	}
	r.log.Ops = nil
	restored, err := r.engine.Reassert(ctx)
	if restored || err != nil || len(r.log.Ops) != 0 {
		t.Fatalf("Reassert = %v, %v, operations %v; want a read-only no-op", restored, err, r.log.Ops)
	}
}

func TestReassertRestoresWhatIsMissing(t *testing.T) {
	tests := []struct {
		name    string
		backend netengine.BackendKind
		damage  func(*rig)
		want    []string
	}{
		{"table deleted", netengine.BackendNftables, func(r *rig) { r.nft.Present = nil }, []string{"nftables replace satsuma_proxy"}},
		{"jump flushed by netd", netengine.BackendIptables, func(r *rig) { r.ipt.Unhooked = true }, []string{"iptables replace satsuma_proxy"}},
		{"ip rules flushed", netengine.BackendNftables, func(r *rig) { r.router.rules = nil }, []string{"router apply 3 rules"}},
		{
			"routing and table", netengine.BackendNftables,
			func(r *rig) { r.router.rules, r.nft.Present = nil, nil },
			[]string{"router apply 3 rules", "nftables replace satsuma_proxy"},
		},
		{"guard", netengine.BackendNftables, func(r *rig) { r.guard.lost = true }, []string{"guard restore"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(fullCaps, tt.backend)
			ctx := context.Background()
			if err := r.engine.ApplyProxy(ctx, tproxyState()); err != nil {
				t.Fatal(err)
			}
			tt.damage(r)
			r.log.Ops = nil
			restored, err := r.engine.Reassert(ctx)
			if !restored || err != nil {
				t.Fatalf("Reassert = %v, %v", restored, err)
			}
			if diff := cmp.Diff(tt.want, r.log.Ops); diff != "" {
				t.Fatalf("operations (-want +got):\n%s", diff)
			}
			r.log.Ops = nil
			if restored, err := r.engine.Reassert(ctx); restored || err != nil || len(r.log.Ops) != 0 {
				t.Fatalf("second Reassert = %v, %v, operations %v", restored, err, r.log.Ops)
			}
		})
	}
}

// TestReassertConvergesAfterFailedRollback: when even the rollback fails, the
// previous state stays the target and Reassert puts it back.
func TestReassertConvergesAfterFailedRollback(t *testing.T) {
	r := newRig(fullCaps, netengine.BackendNone)
	ctx := context.Background()
	if err := r.engine.ApplyProxy(ctx, tproxyState()); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("nftables: replace table satsuma_proxy: device or resource busy")
	r.nft.ReplaceErr = boom
	next := tproxyState()
	next.Mode = netengine.ModeRedirect
	if err := r.engine.ApplyProxy(ctx, next); !errors.Is(err, boom) {
		t.Fatalf("ApplyProxy = %v, want %v", err, boom)
	}
	if r.engine.applied == nil || r.engine.applied.plan.Mode != netengine.ModeTProxy {
		t.Fatal("the engine forgot the state it has to hold")
	}
	r.nft.ReplaceErr, r.nft.Present = nil, nil
	restored, err := r.engine.Reassert(ctx)
	if !restored || err != nil {
		t.Fatalf("Reassert = %v, %v", restored, err)
	}
	if _, ok := r.nft.Present.Chain(plan.ChainPreTProxy); !ok {
		t.Fatal("the TPROXY table was not put back")
	}
}
