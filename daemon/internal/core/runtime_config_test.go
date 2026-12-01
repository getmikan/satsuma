package core

import (
	"errors"
	"flag"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.yaml.in/yaml/v3"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

var updateGolden = flag.Bool("update", false, "rewrite the golden files in testdata")

const testSocket = "/data/adb/satsuma/run/citrus.sock"

func baseInput(t *testing.T, profileFile string) RuntimeInput {
	t.Helper()
	var profile []byte
	if profileFile != "" {
		var err error
		if profile, err = os.ReadFile(filepath.Join("testdata", profileFile)); err != nil {
			t.Fatal(err)
		}
	}
	return RuntimeInput{
		Profile:          profile,
		Settings:         apiv1.DefaultSettings(),
		Mode:             netengine.ModeTProxy,
		Scope:            netengine.ProxyScope{Kind: netengine.ScopeAllApps, Users: []uint32{0}},
		UpstreamDNS:      []netip.Addr{netip.MustParseAddr("192.168.1.1"), netip.MustParseAddr("2a02:6b8::feed:ff")},
		Gateway:          netip.MustParseAddr("192.168.1.1"),
		KernelIPv6:       true,
		ControllerSocket: testSocket,
	}
}

func TestGenerateRuntimeGolden(t *testing.T) {
	tests := []struct {
		name   string
		golden string
		input  func(t *testing.T) RuntimeInput
	}{
		{"tproxy over a desktop profile", "tproxy_desktop.golden.yaml", func(t *testing.T) RuntimeInput {
			return baseInput(t, "profile_desktop.yaml")
		}},
		{"tun for all apps of two users with a hotspot", "tun_all_apps.golden.yaml", func(t *testing.T) RuntimeInput {
			in := baseInput(t, "profile_desktop.yaml")
			in.Mode = netengine.ModeTUN
			in.Settings.Tun = apiv1.TunSettings{Stack: apiv1.StackMips, CongestionController: apiv1.CongestionBBR3}
			in.Scope = netengine.ProxyScope{Kind: netengine.ScopeAllApps, Users: []uint32{10, 0}}
			in.HotspotCIDRs = []netip.Prefix{netip.MustParsePrefix("192.168.43.1/24"), netip.MustParsePrefix("2a02:6b8:1::1/64")}
			return in
		}},
		{"mixed with an exclude list and no kernel IPv6", "mixed_exclude_v4.golden.yaml", func(t *testing.T) RuntimeInput {
			in := baseInput(t, "profile_minimal.yaml")
			in.Mode = netengine.ModeMixed
			in.KernelIPv6 = false
			in.Scope = netengine.ProxyScope{Kind: netengine.ScopeExclude, UIDs: []uint32{1010321, 10321}, Users: []uint32{0, 10}}
			return in
		}},
		{"tun with an empty include list", "tun_include_empty.golden.yaml", func(t *testing.T) RuntimeInput {
			in := baseInput(t, "profile_minimal.yaml")
			in.Mode = netengine.ModeTUN
			in.Scope = netengine.ProxyScope{Kind: netengine.ScopeInclude}
			return in
		}},
		{"profile without dns and with bittorrent and desync", "features.golden.yaml", func(t *testing.T) RuntimeInput {
			in := baseInput(t, "profile_features.yaml")
			in.Mode = netengine.ModeRedirect
			in.Settings.Core.BitTorrentDirect = true
			in.Settings.Core.LogLevel = apiv1.LogWarning
			in.Settings.Core.CaRoots = apiv1.CaRootsSystem
			in.Settings.Core.Desync = apiv1.DesyncSettings{Enabled: true, Method: apiv1.DesyncFake, Domains: apiv1.List[string]{"YouTube.com", "googlevideo.com"}}
			in.Settings.IPv6.Proxy = false
			return in
		}},
		{"empty profile", "empty.golden.yaml", func(t *testing.T) RuntimeInput {
			in := baseInput(t, "")
			in.UpstreamDNS = nil
			return in
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateRuntime(tt.input(t))
			if err != nil {
				t.Fatal(err)
			}
			assertGolden(t, tt.golden, got)
			assertParsesBack(t, got)
		})
	}
}

func assertGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *updateGolden {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), string(got)); diff != "" {
		t.Fatalf("%s (-want +got):\n%s", name, diff)
	}
}

// assertParsesBack checks the invariants every runtime config must hold,
// whatever the profile said.
func assertParsesBack(t *testing.T, raw []byte) {
	t.Helper()
	var cfg map[string]any
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("the output does not parse: %v", err)
	}
	for _, key := range droppedKeys {
		if key == "listeners" {
			continue
		}
		if _, ok := cfg[key]; ok {
			t.Errorf("key %q must not reach Citrus", key)
		}
	}
	if cfg["external-controller"] != apiv1.CitrusControllerAddr || cfg["log-format"] != "json" {
		t.Errorf("controller or log format not overridden: %v %v", cfg["external-controller"], cfg["log-format"])
	}
	if iptables, _ := cfg["iptables"].(map[string]any); iptables["enable"] != false {
		t.Errorf("iptables must be off: %v", cfg["iptables"])
	}
	if tun, _ := cfg["tun"].(map[string]any); tun["auto-redirect"] != false {
		t.Errorf("tun.auto-redirect must be off: %v", cfg["tun"])
	}
	dns, _ := cfg["dns"].(map[string]any)
	if dns["enable"] != true || dns["enhanced-mode"] != "redir-host" {
		t.Errorf("dns not forced: %v", dns)
	}
	if strings.Contains(string(raw), "system://") || strings.Contains(string(raw), "dhcp://system") {
		t.Errorf("a system nameserver survived:\n%s", raw)
	}
}

func TestGenerateRuntimeErrors(t *testing.T) {
	t.Run("system dns without upstreams", func(t *testing.T) {
		in := baseInput(t, "profile_desktop.yaml")
		in.UpstreamDNS = nil
		in.Gateway = netip.Addr{}
		if _, err := GenerateRuntime(in); !errors.Is(err, ErrNoUpstreamDNS) {
			t.Fatalf("error = %v, want ErrNoUpstreamDNS", err)
		}
	})
	t.Run("link-local gateway is not an upstream", func(t *testing.T) {
		in := baseInput(t, "")
		in.UpstreamDNS = nil
		in.Gateway = netip.MustParseAddr("fe80::1")
		if _, err := GenerateRuntime(in); !errors.Is(err, ErrNoUpstreamDNS) {
			t.Fatalf("error = %v, want ErrNoUpstreamDNS", err)
		}
	})
	t.Run("not a mapping", func(t *testing.T) {
		in := baseInput(t, "")
		in.Profile = []byte("- a\n- b\n")
		if _, err := GenerateRuntime(in); !errors.Is(err, ErrProfileNotMapping) {
			t.Fatalf("error = %v, want ErrProfileNotMapping", err)
		}
	})
	t.Run("broken yaml", func(t *testing.T) {
		in := baseInput(t, "")
		in.Profile = []byte("dns: [\n")
		if _, err := GenerateRuntime(in); err == nil {
			t.Fatal("broken YAML was accepted")
		}
	})
	t.Run("mode off", func(t *testing.T) {
		in := baseInput(t, "")
		in.Mode = netengine.ModeOff
		if _, err := GenerateRuntime(in); !errors.Is(err, netengine.ErrInvalidState) {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestGenerateRuntimeIsPure(t *testing.T) {
	in := baseInput(t, "profile_features.yaml")
	in.Settings.Core.BitTorrentDirect = true
	in.Settings.Core.Desync = apiv1.DesyncSettings{Enabled: true, Method: apiv1.DesyncSplit, Domains: apiv1.List[string]{"example.com"}}
	first, err := GenerateRuntime(in)
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateRuntime(in)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("two runs over the same input differ")
	}
}

func TestDesyncPresets(t *testing.T) {
	tests := map[apiv1.DesyncMethod]string{
		apiv1.DesyncTLSRec:   "tlsrec: 1+s",
		apiv1.DesyncSplit:    "split: 1+s",
		apiv1.DesyncDisorder: "disorder: true",
		apiv1.DesyncFake:     "randomize: true",
	}
	for method, want := range tests {
		node := desyncOutbound(method)
		raw, err := yaml.Marshal(node)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), want) || !strings.Contains(string(raw), "type: desync") {
			t.Errorf("%s preset:\n%s", method, raw)
		}
	}
}
