package netmon

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

type fakeKernel struct {
	mu       sync.Mutex
	links    []Link
	routes   map[netip.Addr]Route
	watches  chan chan struct{}
	watchErr error
}

func (k *fakeKernel) Links() ([]Link, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	return append([]Link(nil), k.links...), nil
}

func (k *fakeKernel) RouteTo(dst netip.Addr) (Route, bool, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	r, ok := k.routes[dst]
	return r, ok, nil
}

func (k *fakeKernel) Watch(ctx context.Context) (<-chan struct{}, error) {
	k.mu.Lock()
	err := k.watchErr
	k.mu.Unlock()
	if err != nil {
		return nil, err
	}
	ch := make(chan struct{}, 1)
	k.watches <- ch
	return ch, nil
}

func (k *fakeKernel) set(links []Link, routes map[netip.Addr]Route) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.links, k.routes = links, routes
}

type fakeRunner struct {
	mu      sync.Mutex
	outputs map[string]string
	calls   []string
}

func (r *fakeRunner) Run(_ context.Context, argv ...string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := strings.Join(argv, " ")
	r.calls = append(r.calls, key)
	out, ok := r.outputs[key]
	if !ok {
		return "", errors.New("not found")
	}
	return out, nil
}

func (r *fakeRunner) set(argv []string, out string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.outputs[strings.Join(argv, " ")] = out
}

func (r *fakeRunner) count(argv []string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, c := range r.calls {
		if c == strings.Join(argv, " ") {
			n++
		}
	}
	return n
}

func homeWifiLinks() ([]Link, map[netip.Addr]Route) {
	links := []Link{
		{Name: "lo", Index: 1, Up: true, MTU: 65536, Addrs: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/8"), netip.MustParsePrefix("::1/128")}},
		{Name: "rmnet_data2", Index: 18, Up: true, MTU: 1500, Addrs: []netip.Prefix{netip.MustParsePrefix("10.170.1.5/30")}},
		{Name: "wlan0", Index: 30, Up: true, MTU: 1500, Addrs: []netip.Prefix{netip.MustParsePrefix("192.168.1.23/24"), netip.MustParsePrefix("2a02:6b8::23/64")}},
		{Name: "wlan1", Index: 41, Up: true, MTU: 1500, Addrs: []netip.Prefix{netip.MustParsePrefix("192.168.43.1/24"), netip.MustParsePrefix("fe80::1/64")}},
	}
	routes := map[netip.Addr]Route{
		probeV4: {LinkIndex: 30, Gateway: netip.MustParseAddr("192.168.1.1")},
		probeV6: {LinkIndex: 30, Gateway: netip.MustParseAddr("fe80::1")},
	}
	return links, routes
}

type monitorFixture struct {
	monitor *Monitor
	kernel  *fakeKernel
	runner  *fakeRunner
	now     *time.Time
	mu      *sync.Mutex
}

func newMonitorFixture(t *testing.T) monitorFixture {
	t.Helper()
	links, routes := homeWifiLinks()
	kernel := &fakeKernel{watches: make(chan chan struct{}, 4)}
	kernel.set(links, routes)
	runner := &fakeRunner{outputs: map[string]string{}}
	runner.set(cmdWifiStatus, readSample(t, "wifi_status_a12.txt"))
	runner.set(cmdDumpsysConnect, readSample(t, "dumpsys_connectivity_a13.txt"))
	runner.set(cmdPrivateDNSMode, "opportunistic\n")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	var mu sync.Mutex
	clock := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	m := New(Options{
		Kernel: kernel, Runner: runner, Now: clock,
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Debounce: 20 * time.Millisecond, WifiRecheck: 50 * time.Millisecond,
		ResubscribeMin: 10 * time.Millisecond, ResubscribeMax: 20 * time.Millisecond,
	})
	return monitorFixture{monitor: m, kernel: kernel, runner: runner, now: &now, mu: &mu}
}

func (f monitorFixture) advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	*f.now = f.now.Add(d)
}

func nextUpdate(t *testing.T, m *Monitor) apiv1.NetworkSnapshot {
	t.Helper()
	select {
	case snap := <-m.Updates():
		return snap
	case <-time.After(5 * time.Second):
		t.Fatal("no snapshot update")
		return apiv1.NetworkSnapshot{}
	}
}

// updateWhere skips snapshots until one matches: Run rebuilds right after it
// subscribes, and that rebuild can read the fixture while a test is still
// changing it, so one stale snapshot may come first.
func updateWhere(t *testing.T, m *Monitor, match func(apiv1.NetworkSnapshot) bool) apiv1.NetworkSnapshot {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case snap := <-m.Updates():
			if match(snap) {
				return snap
			}
		case <-deadline:
			t.Fatal("no matching snapshot update")
			return apiv1.NetworkSnapshot{}
		}
	}
}

func TestMonitorBuildsTheSnapshotOfTheFixture(t *testing.T) {
	fx := newMonitorFixture(t)
	got := fx.monitor.build(context.Background())
	want := apiv1.NetworkSnapshot{
		TakenAt:   *fx.now,
		DefaultV4: &apiv1.DefaultRoute{Iface: "wlan0", Gateway: "192.168.1.1"},
		DefaultV6: &apiv1.DefaultRoute{Iface: "wlan0", Gateway: "fe80::1"},
		Wifi:      &apiv1.WifiInfo{Iface: "wlan0", SSID: "Home 5G", BSSID: "a4:2b:b0:01:02:03", DefaultRoute: true},
		Interfaces: apiv1.List[apiv1.NetInterface]{
			{Name: "lo", Index: 1, Kind: apiv1.IfaceLoopback, Up: true, MTU: 65536, Addrs: apiv1.List[string]{"127.0.0.1/8", "::1/128"}},
			{Name: "rmnet_data2", Index: 18, Kind: apiv1.IfaceCellular, Up: true, MTU: 1500, Addrs: apiv1.List[string]{"10.170.1.5/30"}},
			{Name: "wlan0", Index: 30, Kind: apiv1.IfaceWifi, Up: true, MTU: 1500, Addrs: apiv1.List[string]{"192.168.1.23/24", "2a02:6b8::23/64"}},
			{Name: "wlan1", Index: 41, Kind: apiv1.IfaceTether, Up: true, MTU: 1500, Addrs: apiv1.List[string]{"192.168.43.1/24", "fe80::1/64"}},
		},
		Hotspot:    apiv1.HotspotInfo{Active: true, Ifaces: apiv1.List[string]{"wlan1"}, CIDRs: apiv1.List[string]{"192.168.43.0/24"}},
		DNSServers: apiv1.List[string]{"192.168.1.1", "2a02:6b8::feed:ff"},
		PrivateDNS: apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOpportunistic},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("snapshot (-want +got):\n%s", diff)
	}
}

func TestMonitorPrefersAFreshReportOfTheDefaultInterface(t *testing.T) {
	fx := newMonitorFixture(t)
	report := apiv1.NetworkReport{
		Interface:  "wlan0",
		DNSServers: apiv1.List[string]{"9.9.9.9"},
		PrivateDNS: apiv1.PrivateDNS{Mode: apiv1.PrivateDNSHostname, Hostname: "dns.quad9.net"},
	}
	fx.monitor.Report(report)
	snap := fx.monitor.build(context.Background())
	if snap.DNSServers[0] != "9.9.9.9" || snap.PrivateDNS.Hostname != "dns.quad9.net" {
		t.Fatalf("report ignored: %+v %+v", snap.DNSServers, snap.PrivateDNS)
	}

	fx.advance(DefaultReportTTL + time.Second)
	if snap := fx.monitor.build(context.Background()); snap.DNSServers[0] != "192.168.1.1" {
		t.Fatalf("a stale report was used: %v", snap.DNSServers)
	}

	report.Interface = "rmnet_data2"
	fx.monitor.Report(report)
	if snap := fx.monitor.build(context.Background()); snap.DNSServers[0] != "192.168.1.1" {
		t.Fatalf("a report of another interface was used: %v", snap.DNSServers)
	}
}

func TestMonitorKeepsItsPrivateDNSReadingOverAnUnknownReport(t *testing.T) {
	fx := newMonitorFixture(t)
	fx.runner.set(cmdPrivateDNSMode, "hostname\n")
	fx.runner.set(cmdPrivateDNSHost, "dns.adguard-dns.com\n")
	fx.monitor.Report(apiv1.NetworkReport{
		Interface:  "wlan0",
		DNSServers: apiv1.List[string]{"9.9.9.9"},
		PrivateDNS: apiv1.PrivateDNS{Mode: apiv1.PrivateDNSUnknown},
	})
	snap := fx.monitor.build(context.Background())
	if snap.DNSServers[0] != "9.9.9.9" {
		t.Fatalf("the fresh report's servers must still win: %v", snap.DNSServers)
	}
	want := apiv1.PrivateDNS{Mode: apiv1.PrivateDNSHostname, Hostname: "dns.adguard-dns.com"}
	if snap.PrivateDNS != want {
		t.Fatalf("private dns %+v, want the daemon's own reading %+v", snap.PrivateDNS, want)
	}

	fx.monitor.Report(apiv1.NetworkReport{
		Interface:  "wlan0",
		DNSServers: apiv1.List[string]{"9.9.9.9"},
		PrivateDNS: apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOff},
	})
	if snap := fx.monitor.build(context.Background()); snap.PrivateDNS.Mode != apiv1.PrivateDNSOff {
		t.Fatalf("a known mode of a fresh report must win: %+v", snap.PrivateDNS)
	}
}

func TestMonitorFallsBackToDumpsysWifi(t *testing.T) {
	fx := newMonitorFixture(t)
	fx.runner.set(cmdWifiStatus, "Wifi is enabled\nWifi is connected to \"Home 5G\"\nunexpected format\n")
	fx.runner.set(cmdDumpsysWifi, readSample(t, "dumpsys_wifi_a13.txt"))
	snap := fx.monitor.build(context.Background())
	if snap.Wifi == nil || snap.Wifi.BSSID != "a4:2b:b0:01:02:03" {
		t.Fatalf("wifi %+v", snap.Wifi)
	}
	fx.runner.set(cmdWifiStatus, readSample(t, "wifi_status_a16_disconnected.txt"))
	before := fx.runner.count(cmdDumpsysWifi)
	if snap := fx.monitor.build(context.Background()); snap.Wifi != nil {
		t.Fatalf("disconnected wifi reported: %+v", snap.Wifi)
	}
	if fx.runner.count(cmdDumpsysWifi) != before {
		t.Fatal("dumpsys wifi ran although cmd wifi said not connected")
	}
}

func TestMonitorRunDebouncesAndResubscribes(t *testing.T) {
	fx := newMonitorFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		fx.monitor.Run(ctx)
		close(done)
	}()
	first := nextUpdate(t, fx.monitor)
	if first.DefaultV4 == nil || first.DefaultV4.Iface != "wlan0" {
		t.Fatalf("first snapshot %+v", first.DefaultV4)
	}
	watch := <-fx.kernel.watches

	// Wi-Fi goes away: the default route moves to cellular.
	links, _ := homeWifiLinks()
	fx.kernel.set(links[:2], map[netip.Addr]Route{probeV4: {LinkIndex: 18, Gateway: netip.MustParseAddr("10.170.1.6")}})
	fx.runner.set(cmdWifiStatus, readSample(t, "wifi_status_a16_disconnected.txt"))
	for range 3 {
		watch <- struct{}{}
	}
	cellular := updateWhere(t, fx.monitor, func(s apiv1.NetworkSnapshot) bool {
		return s.DefaultV4 != nil && s.DefaultV4.Iface != "wlan0"
	})
	if cellular.DefaultV4.Iface != "rmnet_data2" || cellular.Wifi != nil || cellular.DefaultV6 != nil {
		t.Fatalf("after wifi loss %+v %+v", cellular.DefaultV4, cellular.Wifi)
	}
	if diff := cmp.Diff(apiv1.List[string]{"10.10.10.10", "2a00:1fa0::10"}, cellular.DNSServers); diff != "" {
		t.Fatalf("cellular dns (-want +got):\n%s", diff)
	}

	// The subscription dies: the monitor watches again and catches up.
	close(watch)
	select {
	case <-fx.kernel.watches:
	case <-time.After(5 * time.Second):
		t.Fatal("no resubscription")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop")
	}
}

func TestMonitorRecheckFindsRoaming(t *testing.T) {
	fx := newMonitorFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go fx.monitor.Run(ctx)
	nextUpdate(t, fx.monitor)
	<-fx.kernel.watches
	roamed := strings.ReplaceAll(readSample(t, "wifi_status_a12.txt"), "A4:2B:B0:01:02:03", "a4:2b:b0:01:02:99")
	fx.runner.set(cmdWifiStatus, roamed)
	snap := nextUpdate(t, fx.monitor)
	if snap.Wifi == nil || snap.Wifi.BSSID != "a4:2b:b0:01:02:99" {
		t.Fatalf("roaming not noticed: %+v", snap.Wifi)
	}
}

// SAT-004: the DoT reject follows the Private DNS mode, which changes in
// Settings without a netlink event.
func TestMonitorRecheckFindsAPrivateDNSChange(t *testing.T) {
	fx := newMonitorFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go fx.monitor.Run(ctx)
	if first := nextUpdate(t, fx.monitor); first.PrivateDNS.Mode != apiv1.PrivateDNSOpportunistic {
		t.Fatalf("first private dns %+v", first.PrivateDNS)
	}
	<-fx.kernel.watches
	fx.runner.set(cmdPrivateDNSMode, "hostname\n")
	fx.runner.set(cmdPrivateDNSHost, "dns.adguard-dns.com\n")
	snap := nextUpdate(t, fx.monitor)
	if snap.PrivateDNS != (apiv1.PrivateDNS{Mode: apiv1.PrivateDNSHostname, Hostname: "dns.adguard-dns.com"}) {
		t.Fatalf("private dns after the change %+v", snap.PrivateDNS)
	}
}

func TestMonitorRetriesAFailedSubscription(t *testing.T) {
	fx := newMonitorFixture(t)
	fx.kernel.watchErr = errors.New("netlink: permission denied")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	fx.monitor.Run(ctx)
	if got := fx.monitor.Snapshot(); got.DefaultV4 == nil {
		t.Fatal("the snapshot must still be built without a subscription")
	}
}

func TestEmptySnapshotEncodesArrays(t *testing.T) {
	snap := emptySnapshot(time.Now())
	if diff := cmp.Diff(apiv1.NetworkSnapshot{}, snap, cmpopts.IgnoreFields(apiv1.NetworkSnapshot{}, "TakenAt"), cmpopts.EquateEmpty()); diff == "" {
		t.Fatal("the empty snapshot must have a private DNS mode")
	}
	if snap.Interfaces == nil || snap.DNSServers == nil || snap.Hotspot.Ifaces == nil {
		t.Fatal("lists must not be nil")
	}
}
