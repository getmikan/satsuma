package config

import (
	"fmt"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// ValidateSettings checks every field of s against the schema: enums,
// patterns, limits and duplicates. It returns a *FieldError naming the first
// bad field.
func ValidateSettings(s apiv1.Settings) error {
	checks := []func(apiv1.Settings) error{
		validateGeneral, validateSplit, validateGuard, validateTrustedWifi,
		validateIPv6, validateTun, validateCore,
	}
	for _, check := range checks {
		if err := check(s); err != nil {
			return err
		}
	}
	return nil
}

func validateGeneral(s apiv1.Settings) error {
	if s.Revision < 0 {
		return fieldErr("revision", "must not be negative")
	}
	if err := ValidateOneOf("mode", s.Mode, apiv1.ModeTProxy, apiv1.ModeTUN, apiv1.ModeRedirect, apiv1.ModeMixed); err != nil {
		return err
	}
	if s.ActiveProfileID != "" {
		if err := ValidateProfileID("active_profile_id", s.ActiveProfileID); err != nil {
			return err
		}
	}
	return ValidateOneOf("hotspot.policy", s.Hotspot.Policy, apiv1.HotspotBypass, apiv1.HotspotProxy)
}

func validateSplit(s apiv1.Settings) error {
	if err := ValidateOneOf("split.mode", s.Split.Mode, apiv1.SplitAll, apiv1.SplitInclude, apiv1.SplitExclude); err != nil {
		return err
	}
	if err := validateMaxItems("split.apps", len(s.Split.Apps), apiv1.MaxSplitApps); err != nil {
		return err
	}
	seen := make(map[string]bool, len(s.Split.Apps))
	for i, app := range s.Split.Apps {
		field := indexed("split.apps", i)
		if err := validateApp(field, app.Package, app.UserID, seen); err != nil {
			return err
		}
	}
	return nil
}

func validateGuard(s apiv1.Settings) error {
	if err := validateMaxItems("guard.locked", len(s.Guard.Locked), apiv1.MaxLockedApps); err != nil {
		return err
	}
	seen := make(map[string]bool, len(s.Guard.Locked))
	for i, app := range s.Guard.Locked {
		field := indexed("guard.locked", i)
		if err := validateApp(field, app.Package, app.UserID, seen); err != nil {
			return err
		}
	}
	return nil
}

// validateApp checks a package of a user and that the pair is not repeated.
func validateApp(field, pkg string, userID int, seen map[string]bool) error {
	if err := ValidatePackageName(field+".package", pkg); err != nil {
		return err
	}
	if err := ValidateUserID(field+".user_id", userID); err != nil {
		return err
	}
	key := fmt.Sprintf("%s/%d", pkg, userID)
	if seen[key] {
		return fieldErr(field, "duplicate of %s in user %d", pkg, userID)
	}
	seen[key] = true
	return nil
}

func validateTrustedWifi(s apiv1.Settings) error {
	if err := validateMaxItems("trusted_wifi", len(s.TrustedWifi), apiv1.MaxTrustedWifi); err != nil {
		return err
	}
	seen := make(map[string]bool, len(s.TrustedWifi))
	for i, wifi := range s.TrustedWifi {
		field := indexed("trusted_wifi", i)
		if err := ValidateSSID(field+".ssid", wifi.SSID); err != nil {
			return err
		}
		if err := ValidateBSSID(field+".bssid", wifi.BSSID); err != nil {
			return err
		}
		if err := ValidateMaxRunes(field+".label", wifi.Label, apiv1.MaxLabelLen); err != nil {
			return err
		}
		key := wifi.SSID + "\x00" + wifi.BSSID
		if seen[key] {
			return fieldErr(field, "duplicate network")
		}
		seen[key] = true
	}
	return nil
}

func validateIPv6(s apiv1.Settings) error {
	ifaces := s.IPv6.ExcludeIfaces
	if err := validateMaxItems("ipv6.exclude_ifaces", len(ifaces), apiv1.MaxExcludeIfaces); err != nil {
		return err
	}
	seen := make(map[string]bool, len(ifaces))
	for i, name := range ifaces {
		field := indexed("ipv6.exclude_ifaces", i)
		if err := ValidateInterfaceName(field, name); err != nil {
			return err
		}
		if seen[name] {
			return fieldErr(field, "duplicate interface")
		}
		seen[name] = true
	}
	return nil
}

func validateTun(s apiv1.Settings) error {
	if err := ValidateOneOf("tun.stack", s.Tun.Stack, apiv1.StackMixed, apiv1.StackSystem, apiv1.StackGvisor, apiv1.StackMips); err != nil {
		return err
	}
	return ValidateOneOf("tun.congestion_controller", s.Tun.CongestionController,
		apiv1.CongestionBBR, apiv1.CongestionBBR3, apiv1.CongestionCubic, apiv1.CongestionReno)
}

func validateCore(s apiv1.Settings) error {
	core := s.Core
	if err := ValidateOneOf("core.log_level", core.LogLevel,
		apiv1.LogDebug, apiv1.LogInfo, apiv1.LogWarning, apiv1.LogError, apiv1.LogSilent); err != nil {
		return err
	}
	if err := ValidateOneOf("core.ca_roots", core.CaRoots, apiv1.CaRootsBoth, apiv1.CaRootsBundle, apiv1.CaRootsSystem); err != nil {
		return err
	}
	if err := ValidateOneOf("core.desync.method", core.Desync.Method,
		apiv1.DesyncTLSRec, apiv1.DesyncSplit, apiv1.DesyncDisorder, apiv1.DesyncFake); err != nil {
		return err
	}
	return validateDesyncDomains(core.Desync.Domains)
}

func validateDesyncDomains(domains []string) error {
	if err := validateMaxItems("core.desync.domains", len(domains), apiv1.MaxDesyncDomains); err != nil {
		return err
	}
	seen := make(map[string]bool, len(domains))
	for i, domain := range domains {
		field := indexed("core.desync.domains", i)
		if err := ValidateDomain(field, domain); err != nil {
			return err
		}
		key := strings.ToLower(domain)
		if seen[key] {
			return fieldErr(field, "duplicate domain")
		}
		seen[key] = true
	}
	return nil
}
