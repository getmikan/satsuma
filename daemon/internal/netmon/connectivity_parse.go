package netmon

import (
	"bufio"
	"net/netip"
	"regexp"
	"strings"
)

var (
	activeDefaultRE = regexp.MustCompile(`Active default network: (\d+)`)
	ifaceNameRE     = regexp.MustCompile(`InterfaceName: (\S+)`)
	// dnsAddressesRE needs a separator before the name: the later
	// "ValidatedPrivateDnsAddresses: [" must not match.
	dnsAddressesRE = regexp.MustCompile(`[\s{]DnsAddresses: \[([^\]]*)\]`)
)

const (
	agentInfoMarker = "NetworkAgentInfo{"
	linkPropsMarker = "lp{"
)

// connectivityState is what "dumpsys connectivity" says about the connected
// networks: the DNS servers of each by interface, and the interface of
// Android's active default network.
type connectivityState struct {
	DefaultIface string
	Networks     map[string][]netip.Addr
}

// parseConnectivity reads the NetworkAgentInfo line of every network.
func parseConnectivity(output string) connectivityState {
	state := connectivityState{Networks: map[string][]netip.Addr{}}
	marker := ""
	if match := activeDefaultRE.FindStringSubmatch(output); match != nil {
		marker = "network{" + match[1] + "}"
	}
	scanner := bufio.NewScanner(strings.NewReader(output))
	scanner.Buffer(nil, maxOutputLine)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, agentInfoMarker) {
			continue
		}
		lp := strings.Index(line, linkPropsMarker)
		if lp < 0 {
			continue
		}
		iface, dns := parseLinkProperties(line[lp:])
		if iface == "" {
			continue
		}
		state.Networks[iface] = dns
		if marker != "" && strings.Contains(line, marker) {
			state.DefaultIface = iface
		}
	}
	return state
}

// parseLinkProperties reads the base link of LinkProperties.toString(); the
// first InterfaceName and DnsAddresses belong to it, stacked links follow.
func parseLinkProperties(lp string) (string, []netip.Addr) {
	m := ifaceNameRE.FindStringSubmatch(lp)
	if m == nil {
		return "", nil
	}
	iface := m[1]
	m = dnsAddressesRE.FindStringSubmatch(lp)
	if m == nil {
		return iface, nil
	}
	var dns []netip.Addr
	for _, item := range strings.Split(m[1], ",") {
		if addr, ok := parseDNSAddress(item); ok {
			dns = append(dns, addr)
		}
	}
	return iface, dns
}

// parseDNSAddress reads InetAddress.toString(): "/192.168.1.1", or
// "hostname/1.2.3.4". Scoped link-local servers cannot be written to the
// config without their zone and are skipped.
func parseDNSAddress(item string) (netip.Addr, bool) {
	item = strings.TrimSpace(item)
	if i := strings.LastIndexByte(item, '/'); i >= 0 {
		item = item[i+1:]
	}
	addr, err := netip.ParseAddr(item)
	if err != nil || addr.Zone() != "" || addr.IsLinkLocalUnicast() || addr.IsUnspecified() {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}
