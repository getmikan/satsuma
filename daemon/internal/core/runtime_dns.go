package core

import (
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Nameserver lists whose "system" entries are replaced by real upstreams:
// the standalone core on Android has no system resolver to ask.
var nameserverLists = []string{
	"nameserver", "default-nameserver", "proxy-server-nameserver", "direct-nameserver", "fallback",
}

var nameserverPolicies = []string{"nameserver-policy", "proxy-server-nameserver-policy"}

var fakeIPKeys = []string{
	"fake-ip-range", "fake-ip-range6", "fake-ip-filter", "fake-ip-filter-mode", "fake-ip-ttl",
}

// applyDNS turns on the DNS listener the engine's DNS plane points at, forces
// redir-host (the data plane carries real addresses) and resolves "system"
// to the servers of the current network.
func applyDNS(root *yaml.Node, in RuntimeInput) error {
	dns := mapSection(root, "dns")
	mapSet(dns, "enable", boolNode(true))
	mapSet(dns, "listen", strNode(hostPort(in.wildcard(), netengine.DNSPort)))
	mapSet(dns, "ipv6", boolNode(in.ipv6()))
	mapSet(dns, "enhanced-mode", strNode("redir-host"))
	mapDelete(dns, fakeIPKeys...)

	upstreams := in.upstreams()
	for _, key := range nameserverLists {
		if err := replaceSystemIn(dns, key, upstreams); err != nil {
			return err
		}
	}
	for _, key := range nameserverPolicies {
		if err := replaceSystemInPolicy(mapGet(dns, key), upstreams); err != nil {
			return err
		}
	}
	return fillDefaultNameservers(dns, upstreams)
}

// fillDefaultNameservers gives a profile without nameservers the network's
// servers. Without default-nameserver Citrus would fall back to its built-in
// Chinese resolvers, so it gets the network's servers too when they are known.
func fillDefaultNameservers(dns *yaml.Node, upstreams []string) error {
	if servers, _ := scalarValues(mapGet(dns, "nameserver")); len(servers) == 0 {
		if len(upstreams) == 0 {
			return ErrNoUpstreamDNS
		}
		mapSet(dns, "nameserver", strSeq(upstreams))
	}
	if mapGet(dns, "default-nameserver") == nil && len(upstreams) > 0 {
		mapSet(dns, "default-nameserver", strSeq(upstreams))
	}
	return nil
}

func replaceSystemIn(dns *yaml.Node, key string, upstreams []string) error {
	value := mapGet(dns, key)
	if value == nil {
		return nil
	}
	replaced, changed, err := replaceSystem(value, upstreams)
	if err != nil || !changed {
		return err
	}
	mapSet(dns, key, replaced)
	return nil
}

func replaceSystemInPolicy(policy *yaml.Node, upstreams []string) error {
	if policy == nil || policy.Kind != yaml.MappingNode {
		return nil
	}
	for i := 1; i < len(policy.Content); i += mapPairSz {
		replaced, changed, err := replaceSystem(policy.Content[i], upstreams)
		if err != nil {
			return err
		}
		if changed {
			policy.Content[i] = replaced
		}
	}
	return nil
}

// replaceSystem returns value as a sequence with every system entry replaced
// by the upstreams (without repeats). Values that are not scalars or lists
// of scalars are left to Citrus to reject.
func replaceSystem(value *yaml.Node, upstreams []string) (*yaml.Node, bool, error) {
	servers, ok := scalarValues(value)
	if !ok || !containsSystem(servers) {
		return nil, false, nil
	}
	if len(upstreams) == 0 {
		return nil, false, ErrNoUpstreamDNS
	}
	var out []string
	seen := map[string]bool{}
	for _, server := range servers {
		expanded := []string{server}
		if isSystemDNS(server) {
			expanded = upstreams
		}
		for _, s := range expanded {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return strSeq(out), true, nil
}

func containsSystem(servers []string) bool {
	for _, s := range servers {
		if isSystemDNS(s) {
			return true
		}
	}
	return false
}

// isSystemDNS matches the spellings Citrus resolves with the OS resolver.
func isSystemDNS(server string) bool {
	server = strings.TrimSpace(server)
	return server == "system" || strings.HasPrefix(server, "system://") || server == "dhcp://system"
}
