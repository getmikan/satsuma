package netmon

import (
	"context"
	"log/slog"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// Defaults of the monitor's timing.
const (
	DefaultDebounce       = 300 * time.Millisecond
	DefaultWifiRecheck    = 30 * time.Second
	DefaultReportTTL      = 10 * time.Minute
	DefaultResubscribeMin = time.Second
	DefaultResubscribeMax = 30 * time.Second
	// stableWatch is how long a subscription must have lived for the
	// resubscribe backoff to start over.
	stableWatch = time.Minute
)

// Options configure a Monitor. Zero durations take the defaults above.
type Options struct {
	Kernel         Kernel
	Runner         CommandRunner
	Now            func() time.Time
	Logger         *slog.Logger
	Debounce       time.Duration
	WifiRecheck    time.Duration
	ReportTTL      time.Duration
	ResubscribeMin time.Duration
	ResubscribeMax time.Duration
}

type timing struct {
	debounce, wifiRecheck, reportTTL, resubscribeMin, resubscribeMax time.Duration
}

// storedReport is the app's last network.report and when it arrived.
type storedReport struct {
	report apiv1.NetworkReport
	at     time.Time
}

// Monitor keeps the current NetworkSnapshot. Run owns the rebuilds; the
// other methods may be called from any goroutine.
type Monitor struct {
	kernel  Kernel
	runner  CommandRunner
	now     func() time.Time
	logger  *slog.Logger
	timing  timing
	latest  atomic.Pointer[apiv1.NetworkSnapshot]
	updates chan apiv1.NetworkSnapshot
	trigger chan struct{}

	reportMu sync.Mutex
	report   *storedReport
}

// New returns a monitor; Run starts it.
func New(opts Options) *Monitor {
	m := &Monitor{
		kernel: opts.Kernel, runner: opts.Runner, now: opts.Now, logger: opts.Logger,
		timing: timing{
			debounce:       orDefault(opts.Debounce, DefaultDebounce),
			wifiRecheck:    orDefault(opts.WifiRecheck, DefaultWifiRecheck),
			reportTTL:      orDefault(opts.ReportTTL, DefaultReportTTL),
			resubscribeMin: orDefault(opts.ResubscribeMin, DefaultResubscribeMin),
			resubscribeMax: orDefault(opts.ResubscribeMax, DefaultResubscribeMax),
		},
		updates: make(chan apiv1.NetworkSnapshot, 1),
		trigger: make(chan struct{}, 1),
	}
	empty := emptySnapshot(opts.Now())
	m.latest.Store(&empty)
	return m
}

func orDefault(d, fallback time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return fallback
}

func emptySnapshot(now time.Time) apiv1.NetworkSnapshot {
	return apiv1.NetworkSnapshot{
		TakenAt:    now.UTC(),
		Interfaces: apiv1.List[apiv1.NetInterface]{},
		Hotspot:    apiv1.HotspotInfo{Ifaces: apiv1.List[string]{}, CIDRs: apiv1.List[string]{}},
		DNSServers: apiv1.List[string]{},
		PrivateDNS: apiv1.PrivateDNS{Mode: apiv1.PrivateDNSUnknown},
	}
}

// Snapshot returns the latest snapshot.
func (m *Monitor) Snapshot() apiv1.NetworkSnapshot { return *m.latest.Load() }

// Updates delivers each changed snapshot; a slow reader gets the latest.
func (m *Monitor) Updates() <-chan apiv1.NetworkSnapshot { return m.updates }

// Report stores the app's LinkProperties of the default network and
// rebuilds the snapshot.
func (m *Monitor) Report(report apiv1.NetworkReport) {
	m.reportMu.Lock()
	m.report = &storedReport{report: report, at: m.now()}
	m.reportMu.Unlock()
	m.Refresh()
}

// Refresh asks for a rebuild as soon as possible.
func (m *Monitor) Refresh() {
	select {
	case m.trigger <- struct{}{}:
	default:
	}
}

// freshReport returns the app's report when it is recent and describes the
// current default interface.
func (m *Monitor) freshReport(defaults defaultIfaces) (apiv1.NetworkReport, bool) {
	m.reportMu.Lock()
	stored := m.report
	m.reportMu.Unlock()
	if stored == nil || m.now().Sub(stored.at) > m.timing.reportTTL || !defaults.has(stored.report.Interface) {
		return apiv1.NetworkReport{}, false
	}
	return stored.report, true
}

// Run watches the kernel until ctx ends, resubscribing with backoff after a
// failed subscription and rebuilding the snapshot on every change burst.
func (m *Monitor) Run(ctx context.Context) {
	m.rebuild(ctx)
	backoff := m.timing.resubscribeMin
	for ctx.Err() == nil {
		changes, err := m.kernel.Watch(ctx)
		if err != nil {
			m.logger.Warn("cannot subscribe to netlink", "error", err, "retry_in", backoff)
		} else {
			started := m.now()
			m.rebuild(ctx) // whatever happened while unsubscribed
			m.follow(ctx, changes)
			if m.now().Sub(started) >= stableWatch {
				backoff = m.timing.resubscribeMin
			}
			if ctx.Err() != nil {
				return
			}
			m.logger.Warn("netlink subscription closed, resubscribing", "in", backoff)
		}
		if !sleep(ctx, backoff) {
			return
		}
		backoff = min(backoff*2, m.timing.resubscribeMax)
	}
}

// follow rebuilds after changes settle for the debounce interval, on
// request, and re-reads the Wi-Fi identity while connected: roaming between
// access points changes the BSSID without any netlink event.
func (m *Monitor) follow(ctx context.Context, changes <-chan struct{}) {
	debounce := time.NewTimer(m.timing.debounce)
	debounce.Stop()
	defer debounce.Stop()
	recheck := time.NewTicker(m.timing.wifiRecheck)
	defer recheck.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-changes:
			if !ok {
				return
			}
			debounce.Reset(m.timing.debounce)
		case <-m.trigger:
			m.rebuild(ctx)
		case <-debounce.C:
			m.rebuild(ctx)
		case <-recheck.C:
			if m.wifiChanged(ctx) || m.privateDNSChanged(ctx) {
				m.rebuild(ctx)
			}
		}
	}
}

// wifiChanged re-reads the connected network: roaming changes the BSSID
// without any netlink event.
func (m *Monitor) wifiChanged(ctx context.Context) bool {
	current := m.Snapshot().Wifi
	if current == nil {
		return false
	}
	identity, ok := m.queryWifi(ctx)
	return !ok || identity.SSID != current.SSID || identity.BSSID != current.BSSID
}

// privateDNSChanged re-reads the Private DNS setting, which the user changes
// without any netlink event; the DNS plane's DoT reject depends on it. A
// fresh report with a known mode decides instead.
func (m *Monitor) privateDNSChanged(ctx context.Context) bool {
	current := m.Snapshot()
	if report, ok := m.freshReport(defaultsOf(current)); ok && report.PrivateDNS.Mode != apiv1.PrivateDNSUnknown {
		return false
	}
	return m.privateDNS(ctx) != current.PrivateDNS
}

// rebuild takes a snapshot and publishes it when something but the time
// changed.
func (m *Monitor) rebuild(ctx context.Context) {
	next := m.build(ctx)
	previous := *m.latest.Load()
	previous.TakenAt = next.TakenAt
	if reflect.DeepEqual(previous, next) {
		return
	}
	m.latest.Store(&next)
	select {
	case <-m.updates: // drop the unread older one; Run is the only sender
	default:
	}
	m.updates <- next
}

func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
