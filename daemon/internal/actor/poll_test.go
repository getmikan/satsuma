package actor

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const fastPoll = 5 * time.Millisecond

func (fx *fixture) engineCount(get func(e *fakeEngine) int) int {
	n := 0
	fx.engine.with(func(e *fakeEngine) { n = get(e) })
	return n
}

// TestPollRetriesAFailedGuardApply: a failed apply is never recorded as
// applied, and the next poll applies the guard again with no input change.
// The failing streak is logged as an error once.
func TestPollRetriesAFailedGuardApply(t *testing.T) {
	logs := &syncBuffer{}
	fx := newFixture(t, fixtureOptions{noRun: true, packagesPoll: time.Hour, countersPoll: fastPoll, logTo: logs})
	fx.engine.with(func(e *fakeEngine) { e.guardErr = errors.New("ip6tables-restore: xtables lock held") })
	fx.run()
	fx.waitFor("polls retrying the guard", func() bool {
		return fx.engineCount(func(e *fakeEngine) int { return e.guardCalls }) >= 3
	})
	if guard := fx.actor.Guard(); guard.Active {
		t.Fatalf("a guard that never applied is reported: %+v", guard)
	}
	if n := fx.guards.count(); n != 0 {
		t.Fatalf("a guard that never applied was saved for early-guard (%d times)", n)
	}

	fx.engine.with(func(e *fakeEngine) { e.guardErr = nil })
	fx.waitFor("a poll applying the guard", func() bool { return fx.actor.Guard().Active })
	if got := fx.engine.lastGuard().LockedUIDs; !slices.Equal(got, []uint32{10245, 20245}) {
		t.Fatalf("guard %v", got)
	}
	if n := fx.guards.count(); n != 1 {
		t.Fatalf("saved %d times", n)
	}
	if n := strings.Count(logs.String(), `level=ERROR msg="cannot apply the guard`); n != 1 {
		t.Fatalf("the failing streak was logged %d times as an error:\n%s", n, logs.String())
	}
}

// TestPrivateDNSModeDecidesTheDoTRejectAndAFailedApplyIsRetried: the DoT
// reject follows the Private DNS mode of the network, and a proxy apply that
// fails is retried by the poll until it goes through.
func TestPrivateDNSModeDecidesTheDoTRejectAndAFailedApplyIsRetried(t *testing.T) {
	fx := newFixture(t, fixtureOptions{countersPoll: fastPoll})
	fx.start()
	if !fx.engine.lastProxy().DNS.RejectDoT853 {
		t.Fatal("DoT must be rejected while Private DNS is off")
	}

	fx.engine.with(func(e *fakeEngine) { e.applyErr = errors.New("nftables: netlink busy") })
	hostname := homeSnapshot("Office", "00:11:22:33:44:55")
	hostname.PrivateDNS = apiv1.PrivateDNS{Mode: apiv1.PrivateDNSHostname, Hostname: "dns.example.org"}
	fx.network.push(hostname)
	fx.waitFor("polls retrying the proxy rules", func() bool { return fx.log.count("engine.apply failed") >= 2 })

	fx.engine.with(func(e *fakeEngine) { e.applyErr = nil })
	fx.waitFor("DoT allowed with a Private DNS hostname", func() bool { return !fx.engine.lastProxy().DNS.RejectDoT853 })
	if status := fx.actor.Status(); status.State != apiv1.StateRunning || fx.citrus.startCount() != 1 {
		t.Fatalf("status %s, starts %d", status.State, fx.citrus.startCount())
	}
	applies := fx.log.count("engine.apply tproxy")
	time.Sleep(10 * fastPoll)
	if got := fx.log.count("engine.apply tproxy"); got != applies {
		t.Fatalf("the poll kept applying after a success: %d applies, then %d", applies, got)
	}

	automatic := homeSnapshot("Office", "00:11:22:33:44:55")
	automatic.PrivateDNS = apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOpportunistic}
	fx.network.push(automatic)
	fx.waitFor("DoT rejected again in automatic mode", func() bool { return fx.engine.lastProxy().DNS.RejectDoT853 })
}

// TestPollRetriesAFailedTeardown: proxy rules a failed teardown left behind
// would send ordinary apps to a core that is not running.
func TestPollRetriesAFailedTeardown(t *testing.T) {
	fx := newFixture(t, fixtureOptions{countersPoll: fastPoll})
	fx.start()
	fx.engine.with(func(e *fakeEngine) { e.teardownErr = errors.New("iptables-restore: resource busy") })
	status, err := fx.actor.ProxyStop(context.Background())
	if err != nil || status.State != apiv1.StateStopped {
		t.Fatalf("stop: %+v %v", status, err)
	}
	fx.waitFor("polls retrying the teardown", func() bool { return fx.log.count("engine.teardown failed") >= 2 })

	fx.engine.with(func(e *fakeEngine) { e.teardownErr = nil })
	fx.waitFor("a poll removing the rules", func() bool { return fx.log.count("engine.teardown") == 1 })
	time.Sleep(10 * fastPoll)
	if got := fx.log.count("engine.teardown"); got != 1 {
		t.Fatalf("the poll kept removing after a success: %d teardowns", got)
	}
	if fx.engineCount(func(e *fakeEngine) int { return len(e.proxies) }) != 1 {
		t.Fatal("the retry of a teardown applied the proxy")
	}
}

// TestPollChecksTheRulesByBackend: one check costs up to four
// iptables-save on the iptables backend, so the poll runs it every third
// time there and every time with nftables.
func TestPollChecksTheRulesByBackend(t *testing.T) {
	for _, tc := range []struct {
		backend netengine.BackendKind
		want    int
	}{{netengine.BackendNftables, 6}, {netengine.BackendIptables, 2}} {
		fx := newFixture(t, fixtureOptions{backend: tc.backend, noRun: true})
		for range 6 {
			fx.actor.poll(context.Background())
		}
		if got := fx.engineCount(func(e *fakeEngine) int { return e.reasserts }); got != tc.want {
			t.Errorf("%s: %d checks in 6 polls, want %d", tc.backend, got, tc.want)
		}
	}
}

// TestNetworkEventPutsBackMissingRules: netd restarting comes with network
// events; the rules are checked on each, whatever the backend, and a restore
// is logged.
func TestNetworkEventPutsBackMissingRules(t *testing.T) {
	logs := &syncBuffer{}
	fx := newFixture(t, fixtureOptions{backend: netengine.BackendIptables, logTo: logs})
	fx.engine.with(func(e *fakeEngine) { e.restored = true })
	fx.network.push(homeSnapshot("Office", "00:11:22:33:44:66"))
	fx.waitFor("the restore logged", func() bool {
		return strings.Contains(logs.String(), `level=WARN msg="rules of Satsuma were missing from the kernel and have been put back"`)
	})
	if got := fx.engineCount(func(e *fakeEngine) int { return e.reasserts }); got != 1 {
		t.Fatalf("%d checks for one network event", got)
	}
}

// TestRestartCoreAfterARollback: the core restored by a rolled-back update
// runs at once in a running or failed-safe proxy; a stopped proxy stays
// stopped.
func TestRestartCoreAfterARollback(t *testing.T) {
	fx := newFixture(t, fixtureOptions{})
	if err := fx.actor.RestartCore(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fx.citrus.startCount() != 0 || fx.actor.Status().State != apiv1.StateStopped {
		t.Fatal("a stopped proxy must stay stopped")
	}

	fx.start()
	if err := fx.actor.RestartCore(context.Background()); err != nil {
		t.Fatal(err)
	}
	if fx.citrus.startCount() != 2 || fx.actor.Status().State != apiv1.StateRunning {
		t.Fatalf("running: starts %d, state %s", fx.citrus.startCount(), fx.actor.Status().State)
	}

	fx.citrus.mu.Lock()
	fx.citrus.startErrs = []error{errCrashOnStart, errCrashOnStart, errCrashOnStart}
	fx.citrus.mu.Unlock()
	fx.citrus.crash("signal: segmentation fault")
	for _, delay := range restartDelays {
		fx.waitFor("restart timer", func() bool { return slices.Equal(fx.clock.armed(), []time.Duration{delay}) })
		fx.clock.Advance(delay)
	}
	fx.waitState(apiv1.StateFailsafe)
	if err := fx.actor.RestartCore(context.Background()); err != nil {
		t.Fatal(err)
	}
	if status := fx.actor.Status(); status.State != apiv1.StateRunning || status.Reason != "" {
		t.Fatalf("after failsafe: %s %q", status.State, status.Reason)
	}
}
