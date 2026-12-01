package netmon

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

func readSample(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestParseWifiStatus(t *testing.T) {
	tests := []struct {
		sample string
		want   WifiIdentity
		ok     bool
	}{
		{"wifi_status_a12.txt", WifiIdentity{SSID: "Home 5G", BSSID: "a4:2b:b0:01:02:03"}, true},
		// The SSID itself contains ", BSSID: "; the secondary instance is ignored.
		{"wifi_status_a14.txt", WifiIdentity{SSID: "Кафе, BSSID: guest", BSSID: "58:8b:f3:aa:10:2e"}, true},
		{"wifi_status_a16_disconnected.txt", WifiIdentity{}, false},
		// Bytes that are not UTF-8 cannot be a contract SSID.
		{"wifi_status_hex_ssid.txt", WifiIdentity{SSID: "", BSSID: "10:7b:44:9a:00:01"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.sample, func(t *testing.T) {
			got, ok := parseWifiStatus(readSample(t, tt.sample))
			if ok != tt.ok || got != tt.want {
				t.Fatalf("got %+v ok=%v, want %+v ok=%v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

// SAT-013: whoever runs the access point names it, so the SSID is hostile
// input that must not choose the BSSID or the supplicant state.
func TestParseWifiInfoWithHostileSSIDs(t *testing.T) {
	const real = "66:55:44:33:22:11"
	tests := []struct {
		name string
		info string
		want WifiIdentity
		ok   bool
	}{
		{
			name: "a fake BSSID inside the SSID",
			info: `SSID: "a", BSSID: a4:2b:b0:01:02:03", BSSID: ` + real + `, MAC: 02:00:00:00:00:00, Supplicant state: COMPLETED, RSSI: -50`,
			want: WifiIdentity{SSID: `a", BSSID: a4:2b:b0:01:02:03`, BSSID: real}, ok: true,
		},
		{
			name: "a fake COMPLETED inside the SSID of a disconnected network",
			info: `SSID: "x, Supplicant state: COMPLETED", BSSID: ` + real + `, MAC: 02:00:00:00:00:00, Supplicant state: DISCONNECTED, RSSI: -127`,
			ok:   false,
		},
		{
			name: "the SSID printed again at the end with a fake BSSID",
			info: `SSID: "h", BSSID: ` + real + `, MAC: 02:00:00:00:00:00, Supplicant state: COMPLETED, Requesting package name: <none>"h", BSSID: a4:2b:b0:01:02:03"MLO Information: `,
			want: WifiIdentity{SSID: "h", BSSID: real}, ok: true,
		},
		{
			name: "a 32-byte SSID ending in a quote and a separator",
			info: `SSID: "` + strings.Repeat("z", 21) + `", BSSID: "` + `", BSSID: ` + real + `, Supplicant state: COMPLETED, RSSI: -40`,
			want: WifiIdentity{SSID: strings.Repeat("z", 21) + `", BSSID: "`, BSSID: real}, ok: true,
		},
		{
			name: "no separator a real SSID could end at",
			info: `SSID: "` + strings.Repeat("y", 40) + `", BSSID: ` + real + `, Supplicant state: COMPLETED`,
			ok:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseWifiInfo(tt.info)
			if ok != tt.ok || got != tt.want {
				t.Fatalf("got %+v ok=%v, want %+v ok=%v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestParseWifiStatusRejectsRedactedBSSID(t *testing.T) {
	out := "Wifi is enabled\nWifi is connected to \"x\"\nWifiInfo: SSID: \"x\", BSSID: 02:00:00:00:00:00, MAC: 02:00:00:00:00:00, Supplicant state: COMPLETED\n"
	if _, ok := parseWifiStatus(out); ok {
		t.Fatal("a redacted BSSID was accepted")
	}
}

func TestParseDumpsysWifi(t *testing.T) {
	got, ok := parseDumpsysWifi(readSample(t, "dumpsys_wifi_a13.txt"))
	want := WifiIdentity{SSID: "Home 5G", BSSID: "a4:2b:b0:01:02:03"}
	if !ok || got != want {
		t.Fatalf("got %+v ok=%v", got, ok)
	}
}

func TestParseConnectivity(t *testing.T) {
	a13 := parseConnectivity(readSample(t, "dumpsys_connectivity_a13.txt"))
	want := connectivityState{
		DefaultIface: "wlan0",
		Networks: map[string][]netip.Addr{
			// The scoped link-local server is dropped.
			"wlan0":       {netip.MustParseAddr("192.168.1.1"), netip.MustParseAddr("2a02:6b8::feed:ff")},
			"rmnet_data2": {netip.MustParseAddr("10.10.10.10"), netip.MustParseAddr("2a00:1fa0::10")},
		},
	}
	if diff := cmp.Diff(want, a13, cmp.Comparer(func(a, b netip.Addr) bool { return a == b })); diff != "" {
		t.Fatalf("android 13 (-want +got):\n%s", diff)
	}

	vpn := parseConnectivity(readSample(t, "dumpsys_connectivity_a15_vpn.txt"))
	if vpn.DefaultIface != "tun0" {
		t.Fatalf("default iface %q", vpn.DefaultIface)
	}
	// The daemon's own traffic leaves through rmnet_data0, not the VPN: the
	// stacked clat link must not replace the base link's servers.
	got := dnsOfDefault(vpn, defaultIfaces{"rmnet_data0"})
	if diff := cmp.Diff(apiv1.List[string]{"2a00:1fa0::10", "2a00:1fa0::11"}, got); diff != "" {
		t.Fatalf("dns of the underlying network (-want +got):\n%s", diff)
	}
	if got := dnsOfDefault(vpn, nil); len(got) != 1 || got[0] != "10.8.0.1" {
		t.Fatalf("fallback to android's default network: %v", got)
	}
}

func TestParsePrivateDNS(t *testing.T) {
	tests := []struct {
		mode, host string
		want       apiv1.PrivateDNS
	}{
		{"off\n", "", apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOff}},
		{"null\n", "", apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOpportunistic}},
		{"opportunistic", "", apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOpportunistic}},
		{"hostname\n", "dns.adguard-dns.com\n", apiv1.PrivateDNS{Mode: apiv1.PrivateDNSHostname, Hostname: "dns.adguard-dns.com"}},
		{"hostname", "bad host;", apiv1.PrivateDNS{Mode: apiv1.PrivateDNSHostname}},
		{"strict", "", apiv1.PrivateDNS{Mode: apiv1.PrivateDNSUnknown}},
	}
	for _, tt := range tests {
		if got := parsePrivateDNS(tt.mode, tt.host); got != tt.want {
			t.Errorf("parsePrivateDNS(%q, %q) = %+v, want %+v", tt.mode, tt.host, got, tt.want)
		}
	}
}

func TestClassify(t *testing.T) {
	names := map[string]apiv1.InterfaceKind{
		"lo": apiv1.IfaceLoopback, "wlan0": apiv1.IfaceWifi, "rmnet_data2": apiv1.IfaceCellular,
		"ccmni1": apiv1.IfaceCellular, "v4-rmnet_data0": apiv1.IfaceCellular, "v4-wlan0": apiv1.IfaceWifi,
		"clat4": apiv1.IfaceCellular, "satsuma0": apiv1.IfaceTun, "tun0": apiv1.IfaceTun,
		"ppp0": apiv1.IfaceVPN, "ipsec1": apiv1.IfaceVPN, "ap0": apiv1.IfaceTether, "swlan0": apiv1.IfaceTether,
		"softap0": apiv1.IfaceTether, "rndis0": apiv1.IfaceTether, "ncm0": apiv1.IfaceTether, "bt-pan": apiv1.IfaceTether,
		"eth0": apiv1.IfaceEthernet, "dummy0": apiv1.IfaceOther, "p2p-wlan0-0": apiv1.IfaceOther,
	}
	for name, want := range names {
		if got := classifyName(name); got != want {
			t.Errorf("classifyName(%q) = %s, want %s", name, got, want)
		}
	}
	v4 := []netip.Prefix{netip.MustParsePrefix("192.168.43.1/24")}
	tests := []struct {
		link     Link
		defaults defaultIfaces
		want     apiv1.InterfaceKind
	}{
		{Link{Name: "wlan1", Up: true, Addrs: v4}, defaultIfaces{"wlan0"}, apiv1.IfaceTether},
		{Link{Name: "wlan1", Up: true, Addrs: v4}, defaultIfaces{"wlan1"}, apiv1.IfaceWifi},
		{Link{Name: "wlan1", Up: false, Addrs: v4}, nil, apiv1.IfaceWifi},
		{Link{Name: "wlan1", Up: true}, nil, apiv1.IfaceWifi},
		{Link{Name: "wlan0", Up: true, Addrs: v4}, nil, apiv1.IfaceWifi},
	}
	for _, tt := range tests {
		if got := classify(tt.link, tt.defaults); got != tt.want {
			t.Errorf("classify(%+v, %v) = %s, want %s", tt.link, tt.defaults, got, tt.want)
		}
	}
}
