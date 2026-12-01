package actor

import (
	"slices"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// guardInputs is everything the Anti-Leak Lock depends on.
type guardInputs struct {
	settings  apiv1.Settings
	packages  Packages
	network   apiv1.NetworkSnapshot
	tunActive bool
}

// computeGuard resolves the locked apps to uids and decides which interfaces
// locked apps may use besides the proxy. A package that is not installed for
// its user, or resolves to a system uid, stays unresolved: the lock never
// touches system uids.
func computeGuard(in guardInputs) (netengine.GuardState, []apiv1.LockedAppStatus) {
	state := netengine.GuardState{Enabled: in.settings.Guard.Enabled}
	locked := make([]apiv1.LockedAppStatus, 0, len(in.settings.Guard.Locked))
	for _, app := range in.settings.Guard.Locked {
		status := apiv1.LockedAppStatus{Package: app.Package, UserID: app.UserID, AllowTrustedHome: app.AllowTrustedHome}
		if uid, ok := resolveUID(in.packages, app.Package, app.UserID); ok {
			status.UID, status.Resolved = int64(uid), true
			state.LockedUIDs = append(state.LockedUIDs, withSDKRuntime(uid)...)
			if app.AllowTrustedHome {
				state.HomeOKUIDs = append(state.HomeOKUIDs, withSDKRuntime(uid)...)
			}
		}
		locked = append(locked, status)
	}
	state.LockedUIDs = sortedUnique(state.LockedUIDs)
	state.HomeOKUIDs = sortedUnique(state.HomeOKUIDs)
	if iface, ok := trustedHomeIface(in.network, in.settings.TrustedWifi); ok {
		state.TrustedHomeIfaces = []string{iface}
	}
	if in.tunActive {
		state.ActiveTunIfaces = []string{netengine.TunDevice}
	}
	return state, locked
}

// sdkRuntimeOffset: on Android 13 and later the runtime-enabled SDKs of an
// app (app id 10000-19999) run in an SDK Runtime process with uid app uid +
// 10000, which has network access of its own.
const sdkRuntimeOffset = 10000

// withSDKRuntime returns uid and the uid of its SDK Runtime process, so a
// locked or split app takes its SDK code with it.
func withSDKRuntime(uid uint32) []uint32 {
	appID := uid % netengine.PerUserRange
	if appID < netengine.AppUIDStart || appID >= netengine.AppUIDStart+sdkRuntimeOffset {
		return []uint32{uid}
	}
	return []uint32{uid, uid + sdkRuntimeOffset}
}

func resolveUID(packages Packages, pkg string, userID int) (uint32, bool) {
	if packages == nil || userID < 0 {
		return 0, false
	}
	uid, ok := packages.UID(pkg, uint32(userID))
	if !ok || !netengine.IsAppUID(uid) {
		return 0, false
	}
	return uid, true
}

// trustedHomeIface returns the Wi-Fi interface while the device is on a
// trusted network: SSID and BSSID both match, Wi-Fi carries the default
// route, and the interface really is Wi-Fi. Cellular never qualifies.
func trustedHomeIface(snap apiv1.NetworkSnapshot, trusted []apiv1.TrustedWifi) (string, bool) {
	wifi := snap.Wifi
	if wifi == nil || !wifi.DefaultRoute || wifi.BSSID == "" {
		return "", false
	}
	if interfaceKind(snap, wifi.Iface) != apiv1.IfaceWifi {
		return "", false
	}
	matches := slices.ContainsFunc(trusted, func(t apiv1.TrustedWifi) bool {
		return t.SSID == wifi.SSID && t.BSSID == wifi.BSSID
	})
	return wifi.Iface, matches
}

func interfaceKind(snap apiv1.NetworkSnapshot, name string) apiv1.InterfaceKind {
	for _, iface := range snap.Interfaces {
		if iface.Name == name {
			return iface.Kind
		}
	}
	return apiv1.IfaceOther
}

func sortedUnique(uids []uint32) []uint32 {
	out := slices.Clone(uids)
	slices.Sort(out)
	return slices.Compact(out)
}
