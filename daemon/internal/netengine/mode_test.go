package netengine

import (
	"errors"
	"testing"
)

func TestEffectiveMode(t *testing.T) {
	full := Capabilities{Nftables: true, NftTProxy: true, XtTProxy: true, TunDevice: true}
	noTproxy := Capabilities{Nftables: true, TunDevice: true}
	noTun := Capabilities{Nftables: true, NftTProxy: true}

	tests := []struct {
		name      string
		requested Mode
		caps      Capabilities
		backend   BackendKind
		want      Mode
		wantErr   error
	}{
		{"tproxy on nftables", ModeTProxy, full, BackendNftables, ModeTProxy, nil},
		{"tproxy on iptables", ModeTProxy, full, BackendIptables, ModeTProxy, nil},
		{"tproxy without nft_tproxy falls back", ModeTProxy, noTproxy, BackendNftables, ModeRedirect, nil},
		{"tproxy without xt_TPROXY falls back", ModeTProxy, Capabilities{IptablesRestore: true}, BackendIptables, ModeRedirect, nil},
		{"tproxy without backend falls back", ModeTProxy, full, BackendNone, ModeRedirect, nil},
		{"tun", ModeTUN, full, BackendNftables, ModeTUN, nil},
		{"tun without device", ModeTUN, noTun, BackendNftables, ModeOff, ErrUnsupported},
		{"mixed", ModeMixed, full, BackendIptables, ModeMixed, nil},
		{"mixed without device falls back", ModeMixed, noTun, BackendNftables, ModeRedirect, nil},
		{"redirect", ModeRedirect, Capabilities{}, BackendIptables, ModeRedirect, nil},
		{"off", ModeOff, Capabilities{}, BackendNone, ModeOff, nil},
		{"unknown", Mode(42), full, BackendNftables, ModeOff, ErrInvalidState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EffectiveMode(tt.requested, tt.caps, tt.backend)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("mode = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestUIDLayout(t *testing.T) {
	if got := UID(10, 10123); got != 1010123 {
		t.Fatalf("UID(10, 10123) = %d", got)
	}
	for uid, want := range map[uint32]bool{0: false, 1000: false, 9999: false, 10000: true, 1010123: true, 1001000: false} {
		if got := IsAppUID(uid); got != want {
			t.Errorf("IsAppUID(%d) = %v, want %v", uid, got, want)
		}
	}
}
