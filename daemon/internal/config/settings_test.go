package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

func validSettings() apiv1.Settings {
	s := apiv1.DefaultSettings()
	s.ActiveProfileID = "home-sub"
	s.Split = apiv1.SplitSettings{Mode: apiv1.SplitExclude, Apps: apiv1.List[apiv1.AppRef]{{Package: "com.android.vending", UserID: 0}}}
	s.Guard.Locked = apiv1.List[apiv1.LockedApp]{{Package: "org.telegram.messenger", UserID: 10, AllowTrustedHome: true}}
	s.TrustedWifi = apiv1.List[apiv1.TrustedWifi]{{SSID: "Дом 5G", BSSID: "a4:2b:b0:01:02:03", Label: "Дом"}}
	s.IPv6.ExcludeIfaces = apiv1.List[string]{"rmnet_ims*"}
	s.Core.Desync = apiv1.DesyncSettings{Enabled: true, Method: apiv1.DesyncFake, Domains: apiv1.List[string]{"youtube.com"}}
	return s
}

func TestValidateSettingsAcceptsDefaultsAndFixture(t *testing.T) {
	for name, s := range map[string]apiv1.Settings{"defaults": apiv1.DefaultSettings(), "full": validSettings()} {
		if err := ValidateSettings(s); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestValidateSettingsRejects(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*apiv1.Settings)
		field  string
	}{
		{"negative revision", func(s *apiv1.Settings) { s.Revision = -1 }, "revision"},
		{"unknown mode", func(s *apiv1.Settings) { s.Mode = "vpn" }, "mode"},
		{"bad profile id", func(s *apiv1.Settings) { s.ActiveProfileID = "Home" }, "active_profile_id"},
		{"bad hotspot policy", func(s *apiv1.Settings) { s.Hotspot.Policy = "" }, "hotspot.policy"},
		{"bad split mode", func(s *apiv1.Settings) { s.Split.Mode = "some" }, "split.mode"},
		{"bad package", func(s *apiv1.Settings) { s.Split.Apps[0].Package = "vending" }, "split.apps[0].package"},
		{"package injection", func(s *apiv1.Settings) { s.Split.Apps[0].Package = "a.b;reboot" }, "split.apps[0].package"},
		{"user id too big", func(s *apiv1.Settings) { s.Split.Apps[0].UserID = 1000 }, "split.apps[0].user_id"},
		{"negative user id", func(s *apiv1.Settings) { s.Guard.Locked[0].UserID = -1 }, "guard.locked[0].user_id"},
		{"duplicate split app", func(s *apiv1.Settings) { s.Split.Apps = append(s.Split.Apps, s.Split.Apps[0]) }, "split.apps[1]"},
		{"duplicate locked app", func(s *apiv1.Settings) { s.Guard.Locked = append(s.Guard.Locked, s.Guard.Locked[0]) }, "guard.locked[1]"},
		{"upper case bssid", func(s *apiv1.Settings) { s.TrustedWifi[0].BSSID = "A4:2B:B0:01:02:03" }, "trusted_wifi[0].bssid"},
		{"empty ssid", func(s *apiv1.Settings) { s.TrustedWifi[0].SSID = "" }, "trusted_wifi[0].ssid"},
		{"ssid over 32 bytes", func(s *apiv1.Settings) { s.TrustedWifi[0].SSID = strings.Repeat("ж", 17) }, "trusted_wifi[0].ssid"},
		{"label too long", func(s *apiv1.Settings) { s.TrustedWifi[0].Label = strings.Repeat("x", 65) }, "trusted_wifi[0].label"},
		{"duplicate wifi", func(s *apiv1.Settings) { s.TrustedWifi = append(s.TrustedWifi, s.TrustedWifi[0]) }, "trusted_wifi[1]"},
		{"bad iface", func(s *apiv1.Settings) { s.IPv6.ExcludeIfaces[0] = "rmnet ims" }, "ipv6.exclude_ifaces[0]"},
		{"duplicate iface", func(s *apiv1.Settings) { s.IPv6.ExcludeIfaces = append(s.IPv6.ExcludeIfaces, "rmnet_ims*") }, "ipv6.exclude_ifaces[1]"},
		{"bad stack", func(s *apiv1.Settings) { s.Tun.Stack = "lwip" }, "tun.stack"},
		{"bad congestion", func(s *apiv1.Settings) { s.Tun.CongestionController = "vegas" }, "tun.congestion_controller"},
		{"bad log level", func(s *apiv1.Settings) { s.Core.LogLevel = "trace" }, "core.log_level"},
		{"bad ca roots", func(s *apiv1.Settings) { s.Core.CaRoots = "none" }, "core.ca_roots"},
		{"bad desync method", func(s *apiv1.Settings) { s.Core.Desync.Method = "oob" }, "core.desync.method"},
		{"bad domain", func(s *apiv1.Settings) { s.Core.Desync.Domains[0] = "you tube.com" }, "core.desync.domains[0]"},
		{"duplicate domain", func(s *apiv1.Settings) {
			s.Core.Desync.Domains = append(s.Core.Desync.Domains, "YouTube.com")
		}, "core.desync.domains[1]"},
		{"too many split apps", func(s *apiv1.Settings) {
			s.Split.Apps = make(apiv1.List[apiv1.AppRef], apiv1.MaxSplitApps+1)
		}, "split.apps"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := validSettings()
			tt.mutate(&s)
			err := ValidateSettings(s)
			var fe *FieldError
			if !errors.As(err, &fe) {
				t.Fatalf("error = %v, want a FieldError", err)
			}
			if fe.Field != tt.field {
				t.Fatalf("field = %q, want %q (%v)", fe.Field, tt.field, err)
			}
		})
	}
}

func TestNextRevision(t *testing.T) {
	current := validSettings()
	current.Revision = 7

	next := current
	next.Mode = apiv1.ModeTUN
	stored, err := NextRevision(current, next)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Revision != 8 || stored.Mode != apiv1.ModeTUN {
		t.Fatalf("stored revision %d mode %s", stored.Revision, stored.Mode)
	}

	stale := next
	stale.Revision = 6
	_, err = NextRevision(current, stale)
	var conflict *ConflictError
	if !errors.As(err, &conflict) || conflict.Current != 7 || !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("stale update: %v", err)
	}

	invalid := next
	invalid.Mode = "vpn"
	if _, err := NextRevision(current, invalid); err == nil {
		t.Fatal("an invalid update was accepted")
	}
}

func TestSettingsStoreFirstStartWritesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := NewSettingsStore(path)
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(apiv1.DefaultSettings(), got); diff != "" {
		t.Fatalf("defaults (-want +got):\n%s", diff)
	}
	assertMode(t, path, ModePrivate)

	want := validSettings()
	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("reload (-want +got):\n%s", diff)
	}
}

func TestSettingsStoreRefusesCorruptFile(t *testing.T) {
	for name, content := range map[string]string{
		"not json":      "{",
		"unknown field": `{"revision":1,"extra":true}`,
		"invalid value": `{"revision":1,"mode":"vpn"}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := NewSettingsStore(path).Load(); err == nil {
				t.Fatal("a corrupt settings file was accepted")
			}
		})
	}
}

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("%s mode %o, want %o", path, got, want)
	}
}
