package config

import (
	"net/netip"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// ValidatePackageName checks an Android package name of the schema.
func ValidatePackageName(field, name string) error {
	if len(name) > apiv1.MaxPackageNameLen || !apiv1.PackageNameRE.MatchString(name) {
		return fieldErr(field, "not a package name")
	}
	return nil
}

// ValidateUserID checks an Android user id (0..999).
func ValidateUserID(field string, id int) error {
	if id < 0 || id > apiv1.MaxUserID {
		return fieldErr(field, "must be 0..%d", apiv1.MaxUserID)
	}
	return nil
}

// ValidateProfileID checks a profile id; empty is refused.
func ValidateProfileID(field, id string) error {
	if !apiv1.ProfileIDRE.MatchString(id) {
		return fieldErr(field, "must match %s", apiv1.ProfileIDRE)
	}
	return nil
}

// ValidateInterfaceName checks an interface name or prefix pattern.
func ValidateInterfaceName(field, name string) error {
	if !apiv1.InterfacePatternRE.MatchString(name) {
		return fieldErr(field, "not an interface name")
	}
	return nil
}

// ValidateDomain checks a DNS name of the schema.
func ValidateDomain(field, domain string) error {
	if len(domain) > apiv1.MaxDomainLen || !apiv1.DomainRE.MatchString(domain) {
		return fieldErr(field, "not a domain name")
	}
	return nil
}

// ValidateIPAddress checks an IPv4 or IPv6 address without a zone.
func ValidateIPAddress(field, addr string) error {
	ip, err := netip.ParseAddr(addr)
	if err != nil || ip.Zone() != "" {
		return fieldErr(field, "not an IP address without zone")
	}
	return nil
}

// ValidateSSID checks a Wi-Fi network name: 1..32 bytes of UTF-8.
func ValidateSSID(field, ssid string) error {
	if ssid == "" || len(ssid) > apiv1.MaxSSIDBytes || !utf8.ValidString(ssid) {
		return fieldErr(field, "must be 1..%d bytes of UTF-8", apiv1.MaxSSIDBytes)
	}
	return nil
}

// ValidateBSSID checks a lower-case MAC address.
func ValidateBSSID(field, bssid string) error {
	if !apiv1.BSSIDRE.MatchString(bssid) {
		return fieldErr(field, "must be a lower-case MAC address")
	}
	return nil
}

// ValidateMaxRunes checks the length of free text in characters.
func ValidateMaxRunes(field, text string, maxRunes int) error {
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > maxRunes {
		return fieldErr(field, "at most %d characters of UTF-8", maxRunes)
	}
	return nil
}

// ValidateOneOf checks an enum value.
func ValidateOneOf[T ~string](field string, value T, allowed ...T) error {
	if slices.Contains(allowed, value) {
		return nil
	}
	names := make([]string, len(allowed))
	for i, a := range allowed {
		names[i] = string(a)
	}
	return fieldErr(field, "must be one of %s", strings.Join(names, ", "))
}

func validateMaxItems(field string, n, limit int) error {
	if n > limit {
		return fieldErr(field, "at most %d items", limit)
	}
	return nil
}
