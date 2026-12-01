package netengine

import "fmt"

// EffectiveMode resolves the mode that can actually run on this kernel.
// TPROXY falls back to REDIRECT when the chosen backend cannot TPROXY, mixed
// falls back to REDIRECT without a TUN device; TUN without a TUN device is
// an error. The daemon generates the Citrus config from the result, so both
// sides of the data plane agree.
func EffectiveMode(requested Mode, caps Capabilities, backend BackendKind) (Mode, error) {
	switch requested {
	case ModeOff, ModeRedirect:
		return requested, nil
	case ModeTProxy:
		if tproxyCapable(caps, backend) {
			return ModeTProxy, nil
		}
		return ModeRedirect, nil
	case ModeTUN:
		if !caps.TunDevice {
			return ModeOff, fmt.Errorf("%w: no usable TUN device (/dev/tun or /dev/net/tun)", ErrUnsupported)
		}
		return ModeTUN, nil
	case ModeMixed:
		if !caps.TunDevice {
			return ModeRedirect, nil
		}
		return ModeMixed, nil
	}
	return ModeOff, fmt.Errorf("%w: unknown mode %d", ErrInvalidState, requested)
}

func tproxyCapable(caps Capabilities, backend BackendKind) bool {
	switch backend {
	case BackendNftables:
		return caps.NftTProxy
	case BackendIptables:
		return caps.XtTProxy
	}
	return false
}
