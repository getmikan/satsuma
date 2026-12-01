//go:build linux && integration

package engine

import (
	"context"
	"net/netip"
	"testing"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

func lockState() netengine.GuardState {
	return netengine.GuardState{
		Enabled:           true,
		LockedUIDs:        []uint32{lockedUID, homeUID},
		HomeOKUIDs:        []uint32{homeUID},
		TrustedHomeIfaces: []string{homeIface},
		ActiveTunIfaces:   []string{tunIface},
	}
}

func TestIntegrationNftablesGuard(t *testing.T) {
	ns := testNetns(t)
	e, ipv6 := integrationEngine(t, ns, netengine.BackendNftables)
	checkGuard(t, e, ipv6)
}

func TestIntegrationIptablesGuard(t *testing.T) {
	ns := testNetns(t)
	e, ipv6 := integrationEngine(t, ns, netengine.BackendIptables)
	checkGuard(t, e, ipv6)
}

// checkGuard proves the lock on real traffic: a locked uid reaches nothing
// but lo, the TUN device and (home-ok only) the trusted home interface.
func checkGuard(t *testing.T, e *Engine, ipv6 bool) {
	ctx := context.Background()
	if err := e.ApplyGuardOnly(ctx, lockState()); err != nil {
		t.Fatalf("ApplyGuardOnly: %v", err)
	}
	listenTCP(t, "127.0.0.1:18080", false)

	expect(t, exitRejected, lockedUID, "udp", port(internet4, 9))
	expect(t, exitReset, lockedUID, "tcp", port(internet4, 80))
	expect(t, exitReset, lockedUID, "tcp", port(internet4, 853))
	if ipv6 {
		expect(t, exitRejected, lockedUID, "udp", port(internet6, 9))
		expect(t, exitReset, lockedUID, "tcp", port(internet6, 80))
	}

	expect(t, exitPassed, lockedUID, "tcp", netip.MustParseAddrPort("127.0.0.1:18080"))
	expect(t, exitPassed, lockedUID, "udp", port(tunPeer, 9))
	expect(t, exitPassed, homeUID, "udp", port(homePeer, 9))
	expect(t, exitRejected, lockedUID, "udp", port(homePeer, 9))
	expect(t, exitPassed, freeUID, "udp", port(internet4, 9))
	expect(t, exitSilent, freeUID, "tcp", port(internet4, 80))

	counters, err := e.GuardCounters(ctx)
	if err != nil || counters.Packets == 0 || counters.Bytes == 0 {
		t.Fatalf("GuardCounters = %+v, %v; want the rejects counted", counters, err)
	}

	// Locking one more app only changes a set: the rules, and with
	// nftables their counters, stay.
	more := lockState()
	more.LockedUIDs = append(more.LockedUIDs, freeUID)
	if err := e.ApplyGuardOnly(ctx, more); err != nil {
		t.Fatalf("ApplyGuardOnly(update): %v", err)
	}
	expect(t, exitRejected, freeUID, "udp", port(internet4, 9))
	if e.opts.Backend == netengine.BackendNftables {
		after, err := e.GuardCounters(ctx)
		if err != nil || after.Packets < counters.Packets {
			t.Errorf("counters after a set update = %+v, %v; were %+v", after, err, counters)
		}
	}

	if err := e.TeardownGuard(ctx); err != nil {
		t.Fatalf("TeardownGuard: %v", err)
	}
	expect(t, exitPassed, lockedUID, "udp", port(internet4, 9))
}

func TestIntegrationNftablesGuardLeavesDoTAlone(t *testing.T) {
	ns := testNetns(t)
	e, ipv6 := integrationEngine(t, ns, netengine.BackendNftables)
	checkGuardLeavesDoT(t, e, ipv6)
}

func TestIntegrationIptablesGuardLeavesDoTAlone(t *testing.T) {
	ns := testNetns(t)
	e, ipv6 := integrationEngine(t, ns, netengine.BackendIptables)
	checkGuardLeavesDoT(t, e, ipv6)
}

// checkGuardLeavesDoT: the lock rejects only locked uids. netd (root) and
// apps that are not locked keep TCP/853 while an app is locked: the DoT
// reject lives only in the running proxy, whose DNS plane captures port 53.
func checkGuardLeavesDoT(t *testing.T, e *Engine, ipv6 bool) {
	ctx := context.Background()
	targets := []netip.AddrPort{netip.MustParseAddrPort("127.0.0.1:853")}
	if ipv6 {
		targets = append(targets, netip.MustParseAddrPort("[::1]:853"))
	}
	for _, to := range targets {
		listenTCP(t, to.String(), false)
	}
	if err := e.ApplyGuardOnly(ctx, netengine.GuardState{Enabled: true, LockedUIDs: []uint32{lockedUID}}); err != nil {
		t.Fatalf("ApplyGuardOnly: %v", err)
	}
	for _, to := range targets {
		expectAs(t, exitPassed, freeUID, freeUID, "tcp", to)
		expectAs(t, exitPassed, 0, 0, "tcp", to)
	}
}
