//go:build linux && integration

package engine

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/vishvananda/netlink"
	"github.com/vishvananda/netns"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/nft"
)

// TestIntegrationReassertNftables: tables and an ip rule removed underneath
// the engine come back on the next Reassert; an intact state is left alone.
func TestIntegrationReassertNftables(t *testing.T) {
	ns := testNetns(t)
	e, _ := integrationEngine(t, ns, netengine.BackendNftables)
	applyGuardAndProxy(t, e)
	expectReassert(t, e, false)

	ctx := context.Background()
	backend := nft.NewBackend(e.at.nftDialer())
	for _, table := range []string{netengine.ProxyTableName, netengine.GuardTableName} {
		if err := backend.DeleteTable(ctx, table); err != nil {
			t.Fatal(err)
		}
	}
	deleteRule(t, ns, netengine.DNSRulePriority)
	expectReassert(t, e, true)

	for _, table := range []string{netengine.ProxyTableName, netengine.GuardTableName} {
		if ok, err := backend.TableExists(ctx, table); err != nil || !ok {
			t.Fatalf("table %s not restored: %v", table, err)
		}
	}
	residue, err := e.VerifyClean(ctx)
	if err != nil || !strings.Contains(strings.Join(residue.Items, "\n"), "rule 7998") {
		t.Fatalf("rule 7998 not restored: %v, %v", residue.Items, err)
	}
	expectReassert(t, e, false)
	expect(t, exitReset, homeUID, "tcp", port(internet4, 80))
}

// TestIntegrationReassertIptables: netd flushes its built-in chains when it
// restarts; Reassert puts the jumps back, once each.
func TestIntegrationReassertIptables(t *testing.T) {
	ns := testNetns(t)
	e, _ := integrationEngine(t, ns, netengine.BackendIptables)
	applyGuardAndProxy(t, e)
	expectReassert(t, e, false)

	runIptables(t, "-t", "filter", "-F", "INPUT")
	expectReassert(t, e, true)
	expectJumps(t, "-A INPUT -j SATSUMA_FILTER_IN")

	runIptables(t, "-t", "filter", "-F", "OUTPUT")
	expectReassert(t, e, true)
	expectJumps(t, "-A OUTPUT -j SATSUMA_GUARD", "-A OUTPUT -j SATSUMA_FILTER_OUT")
	expectReassert(t, e, false)
	expect(t, exitReset, homeUID, "tcp", port(internet4, 80))
}

func applyGuardAndProxy(t *testing.T, e *Engine) {
	t.Helper()
	ctx := context.Background()
	if err := e.ApplyGuardOnly(ctx, lockState()); err != nil {
		t.Fatalf("ApplyGuardOnly: %v", err)
	}
	if err := e.ApplyProxy(ctx, proxyState(netengine.ModeRedirect, "192.0.2.1/32")); err != nil {
		t.Fatalf("ApplyProxy: %v", err)
	}
}

func expectReassert(t *testing.T, e *Engine, want bool) {
	t.Helper()
	restored, err := e.Reassert(context.Background())
	if err != nil || restored != want {
		t.Fatalf("Reassert = %v, %v; want %v", restored, err, want)
	}
}

func deleteRule(t *testing.T, ns netns.NsHandle, priority int) {
	t.Helper()
	h, err := netlink.NewHandleAt(ns)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	rules, err := h.RuleList(unix.AF_INET)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rules {
		if r.Priority == priority {
			if err := h.RuleDel(&r); err != nil {
				t.Fatalf("delete rule %d: %v", priority, err)
			}
			return
		}
	}
	t.Fatalf("no rule %d to delete", priority)
}

// runIptables runs iptables from the test thread, so in the test namespace.
func runIptables(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("iptables", args...).CombinedOutput(); err != nil {
		t.Fatalf("iptables %v: %v: %s", args, err, out)
	}
}

func expectJumps(t *testing.T, jumps ...string) {
	t.Helper()
	saved := iptablesSave(t, "iptables-save")
	for _, jump := range jumps {
		if n := strings.Count(saved, jump+"\n"); n != 1 {
			t.Errorf("%q appears %d times:\n%s", jump, n, saved)
		}
	}
}
