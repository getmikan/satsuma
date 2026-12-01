package plan

import "github.com/getmikan/satsuma/daemon/internal/netengine"

func validateScope(sc netengine.ProxyScope) error {
	for _, u := range sc.Users {
		if u > netengine.MaxUserID {
			return invalidf("scope: user %d is out of range", u)
		}
	}
	switch sc.Kind {
	case netengine.ScopeInclude:
		return nil
	case netengine.ScopeAllApps, netengine.ScopeExclude:
		if len(sc.Users) == 0 {
			return invalidf("scope: no users to expand the app uid range for")
		}
		return nil
	}
	return invalidf("scope: unknown kind %d", sc.Kind)
}

// scopeRanges expands the scope into the uid ranges the data plane proxies.
// System uids are never part of the result.
func scopeRanges(sc netengine.ProxyScope) []UIDRange {
	switch sc.Kind {
	case netengine.ScopeInclude:
		return uidRangesOf(appUIDs(sc.UIDs))
	case netengine.ScopeExclude:
		return subtractUIDs(appRanges(sc.Users), sc.UIDs)
	}
	return appRanges(sc.Users)
}

// appRanges is [u*PerUserRange+AppUIDStart, u*PerUserRange+PerUserRange-1]
// of every user.
func appRanges(users []uint32) []UIDRange {
	ranges := make([]UIDRange, len(users))
	for i, u := range users {
		base := u * netengine.PerUserRange
		ranges[i] = UIDRange{First: base + netengine.AppUIDStart, Last: base + netengine.PerUserRange - 1}
	}
	return normalizeUIDRanges(ranges)
}

func appUIDs(uids []uint32) []uint32 {
	var out []uint32
	for _, uid := range uids {
		if netengine.IsAppUID(uid) {
			out = append(out, uid)
		}
	}
	return out
}
