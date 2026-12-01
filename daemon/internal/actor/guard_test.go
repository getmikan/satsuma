package actor

import (
	"net/netip"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

func TestComputeGuard(t *testing.T) {
	packages := fakePackages{uids: map[string]uint32{
		"org.telegram.messenger/0":  10245,
		"org.telegram.messenger/10": 1010245,
		"com.android.phone/0":       1001, // a system uid must never be locked
	}}
	settings := apiv1.DefaultSettings()
	settings.Guard.Locked = apiv1.List[apiv1.LockedApp]{
		{Package: "org.telegram.messenger", UserID: 10, AllowTrustedHome: false},
		{Package: "org.telegram.messenger", UserID: 0, AllowTrustedHome: true},
		{Package: "com.android.phone", UserID: 0},
		{Package: "com.whatsapp", UserID: 0},
	}
	settings.TrustedWifi = apiv1.List[apiv1.TrustedWifi]{{SSID: "Home 5G", BSSID: "a4:2b:b0:01:02:03"}}
	home := homeSnapshot("Home 5G", "a4:2b:b0:01:02:03")

	state, locked := computeGuard(guardInputs{settings: settings, packages: packages, network: home, tunActive: true})
	// Every locked uid comes with the uid of its SDK Runtime (+10000).
	want := netengine.GuardState{
		Enabled:           true,
		LockedUIDs:        []uint32{10245, 20245, 1010245, 1020245},
		HomeOKUIDs:        []uint32{10245, 20245},
		TrustedHomeIfaces: []string{"wlan0"},
		ActiveTunIfaces:   []string{netengine.TunDevice},
	}
	if diff := cmp.Diff(want, state); diff != "" {
		t.Fatalf("guard (-want +got):\n%s", diff)
	}
	resolved := []bool{true, true, false, false}
	for i, status := range locked {
		if status.Resolved != resolved[i] {
			t.Errorf("locked[%d] %+v", i, status)
		}
	}

	notDefault := homeSnapshot("Home 5G", "a4:2b:b0:01:02:03")
	notDefault.Wifi.DefaultRoute = false
	if state, _ := computeGuard(guardInputs{settings: settings, packages: packages, network: notDefault}); len(state.TrustedHomeIfaces) != 0 {
		t.Fatalf("wifi without the default route trusted: %+v", state)
	}
}

// TestComputeGuardIgnoresDoT: the lock is the same whatever the DoT setting
// and the Private DNS mode; the DoT reject lives only in the running proxy.
func TestComputeGuardIgnoresDoT(t *testing.T) {
	packages := fakePackages{uids: map[string]uint32{"org.telegram.messenger/0": 10245}}
	base := apiv1.DefaultSettings()
	base.Guard.Locked = apiv1.List[apiv1.LockedApp]{{Package: "org.telegram.messenger", UserID: 0}}
	network := homeSnapshot("Office", "00:11:22:33:44:55")
	want, _ := computeGuard(guardInputs{settings: base, packages: packages, network: network})
	modes := []apiv1.PrivateDNSMode{apiv1.PrivateDNSOff, apiv1.PrivateDNSOpportunistic, apiv1.PrivateDNSUnknown, apiv1.PrivateDNSHostname}
	for _, setting := range []bool{true, false} {
		for _, mode := range modes {
			settings := base
			settings.DNS.RejectDoT853 = setting
			net := network
			net.PrivateDNS = apiv1.PrivateDNS{Mode: mode}
			got, _ := computeGuard(guardInputs{settings: settings, packages: packages, network: net})
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("reject_dot_853=%v, private dns %s changed the lock (-want +got):\n%s", setting, mode, diff)
			}
		}
	}
}

func TestComputeScope(t *testing.T) {
	packages := fakePackages{uids: map[string]uint32{"a.b/0": 10100, "a.b/10": 1010100, "c.d/0": 10200}}
	split := apiv1.SplitSettings{Mode: apiv1.SplitExclude, Apps: apiv1.List[apiv1.AppRef]{
		{Package: "c.d", UserID: 0}, {Package: "a.b", UserID: 10}, {Package: "missing.app", UserID: 0},
	}}
	got := computeScope(split, packages)
	want := netengine.ProxyScope{Kind: netengine.ScopeExclude, UIDs: []uint32{10200, 20200, 1010100, 1020100}, Users: []uint32{0, 10}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("scope (-want +got):\n%s", diff)
	}
	split.Mode = apiv1.SplitInclude
	if include := computeScope(split, packages); include.Kind != netengine.ScopeInclude || !slices.Equal(include.UIDs, want.UIDs) {
		t.Fatalf("include scope %+v", include)
	}
	if all := computeScope(apiv1.SplitSettings{Mode: apiv1.SplitAll}, packages); all.Kind != netengine.ScopeAllApps || all.UIDs != nil {
		t.Fatalf("all apps %+v", all)
	}
}

func TestWithSDKRuntime(t *testing.T) {
	for _, tc := range []struct {
		uid  uint32
		want []uint32
	}{
		{10000, []uint32{10000, 20000}},
		{19999, []uint32{19999, 29999}},
		{1010245, []uint32{1010245, 1020245}},
		// SDK Runtime and isolated uids have no SDK Runtime of their own.
		{20245, []uint32{20245}},
		{99000, []uint32{99000}},
		{9999, []uint32{9999}},
	} {
		if got := withSDKRuntime(tc.uid); !slices.Equal(got, tc.want) {
			t.Errorf("withSDKRuntime(%d) = %v, want %v", tc.uid, got, tc.want)
		}
	}
}

// TestBuildDesiredRejectsDoTUnlessPrivateDNSHasAHostname: with a hostname
// DoT has no fallback to port 53, so rejecting it would end DNS.
func TestBuildDesiredRejectsDoTUnlessPrivateDNSHasAHostname(t *testing.T) {
	for _, tc := range []struct {
		setting bool
		mode    apiv1.PrivateDNSMode
		want    bool
	}{
		{true, apiv1.PrivateDNSOff, true},
		{true, apiv1.PrivateDNSOpportunistic, true},
		{true, apiv1.PrivateDNSUnknown, true},
		{true, apiv1.PrivateDNSHostname, false},
		{false, apiv1.PrivateDNSOpportunistic, false},
		{false, apiv1.PrivateDNSOff, false},
	} {
		snap := homeSnapshot("Office", "00:11:22:33:44:55")
		snap.PrivateDNS = apiv1.PrivateDNS{Mode: tc.mode}
		settings := apiv1.DefaultSettings()
		settings.DNS.RejectDoT853 = tc.setting
		desired := buildDesired(netengine.ModeTProxy, netengine.ProxyScope{}, snap, settings, fullCaps)
		if desired.DNS.RejectDoT853 != tc.want {
			t.Errorf("reject_dot_853=%v private dns %s: RejectDoT853 %v, want %v", tc.setting, tc.mode, desired.DNS.RejectDoT853, tc.want)
		}
	}
}

func TestBuildDesired(t *testing.T) {
	snap := homeSnapshot("Office", "00:11:22:33:44:55")
	snap.Hotspot = apiv1.HotspotInfo{Active: true, Ifaces: apiv1.List[string]{"wlan1"}, CIDRs: apiv1.List[string]{"192.168.43.0/24"}}
	settings := apiv1.DefaultSettings()
	settings.Hotspot.Policy = apiv1.HotspotProxy
	settings.DNS.RejectDoT853 = true
	desired := buildDesired(netengine.ModeMixed, netengine.ProxyScope{}, snap, settings, netengine.Capabilities{IPv6: false})
	if desired.TunDevice != netengine.TunDevice || desired.Hotspot.Policy != netengine.HotspotProxy || !desired.DNS.RejectDoT853 {
		t.Fatalf("desired %+v", desired)
	}
	if desired.IPv6.Proxy || desired.IPv6.LeakPrevention {
		t.Fatal("IPv6 rules without an IPv6 kernel")
	}
	wantLocal := []netip.Prefix{netip.MustParsePrefix("192.168.1.23/32"), netip.MustParsePrefix("10.170.1.5/32")}
	if diff := cmp.Diff(wantLocal, desired.LocalAddrs, cmp.Comparer(func(a, b netip.Prefix) bool { return a == b })); diff != "" {
		t.Fatalf("local addrs (-want +got):\n%s", diff)
	}
	if desired.Ports != (netengine.Ports{TProxy: netengine.TProxyPort, Redir: netengine.RedirPort, DNS: netengine.DNSPort}) {
		t.Fatalf("ports %+v", desired.Ports)
	}
}
