package netmon

import (
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// unsetSetting is what "settings get" prints for a setting never written.
const unsetSetting = "null"

// parsePrivateDNS maps the global settings private_dns_mode and
// private_dns_specifier. An unset mode is AOSP's default, opportunistic.
func parsePrivateDNS(mode, specifier string) apiv1.PrivateDNS {
	switch strings.TrimSpace(mode) {
	case "off":
		return apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOff}
	case "opportunistic", unsetSetting, "":
		return apiv1.PrivateDNS{Mode: apiv1.PrivateDNSOpportunistic}
	case "hostname":
		host := strings.TrimSpace(specifier)
		if host == unsetSetting || len(host) > apiv1.MaxDomainLen || !apiv1.DomainRE.MatchString(host) {
			host = ""
		}
		return apiv1.PrivateDNS{Mode: apiv1.PrivateDNSHostname, Hostname: host}
	}
	return apiv1.PrivateDNS{Mode: apiv1.PrivateDNSUnknown}
}
