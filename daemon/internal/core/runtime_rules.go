package core

import (
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

const (
	// DesyncOutbound is the name of the daemon's desync outbound.
	DesyncOutbound = "satsuma-desync"
	// bitTorrentRule sends sniffed BitTorrent around the proxy.
	bitTorrentRule    = "PROTOCOL,bittorrent,DIRECT"
	bitTorrentSniffer = "BitTorrent"
	// desyncFakeTTL is the hop limit of the fake's decoy where the path
	// cannot be observed (IPv4); IPv6 derives it with auto-ttl.
	desyncFakeTTL = 4
	// desyncCut splits right after the first byte of the server name.
	desyncCut = "1+s"
)

// applyBitTorrent turns on the BitTorrent sniffer, keeping the profile's
// other sniffers as they are, and returns the DIRECT rule for it.
func applyBitTorrent(root *yaml.Node, core apiv1.CoreSettings) []string {
	if !core.BitTorrentDirect {
		return nil
	}
	sniffer := mapSection(root, "sniffer")
	if enabled := mapGet(sniffer, "enable"); enabled == nil || enabled.Value != "true" {
		// A disabled sniffer's TLS/HTTP entries were never in effect; turning
		// the sniffer on must not start them.
		mapDelete(sniffer, "sniff", "sniffing")
	}
	mapSet(sniffer, "enable", boolNode(true))
	switch sniff := mapGet(sniffer, "sniff"); {
	case sniff != nil && sniff.Kind == yaml.MappingNode:
		addBitTorrentSniff(sniff)
	case mapGet(sniffer, "sniffing") != nil:
		addBitTorrentSniffing(sniffer)
	default:
		mapSet(sniffer, "sniff", mapNode(strNode(bitTorrentSniffer), mapNode()))
	}
	return []string{bitTorrentRule}
}

func addBitTorrentSniff(sniff *yaml.Node) {
	for i := 0; i < len(sniff.Content); i += mapPairSz {
		if strings.EqualFold(sniff.Content[i].Value, bitTorrentSniffer) {
			return
		}
	}
	mapSet(sniff, bitTorrentSniffer, mapNode())
}

// addBitTorrentSniffing extends the deprecated "sniffing" list form, which
// Citrus reads only while "sniff" is absent.
func addBitTorrentSniffing(sniffer *yaml.Node) {
	names, ok := scalarValues(mapGet(sniffer, "sniffing"))
	if !ok {
		mapDelete(sniffer, "sniffing")
		mapSet(sniffer, "sniff", mapNode(strNode(bitTorrentSniffer), mapNode()))
		return
	}
	for _, name := range names {
		if strings.EqualFold(name, bitTorrentSniffer) {
			return
		}
	}
	mapSet(sniffer, "sniffing", strSeq(append(names, strings.ToLower(bitTorrentSniffer))))
}

// applyDesync adds the satsuma-desync outbound for the chosen preset and
// returns the rules that route the listed domain suffixes through it.
func applyDesync(root *yaml.Node, desync apiv1.DesyncSettings) []string {
	if !desync.Enabled {
		return nil
	}
	proxies := mapGet(root, "proxies")
	if proxies == nil || proxies.Kind != yaml.SequenceNode {
		proxies = seqNode()
		mapSet(root, "proxies", proxies)
	}
	kept := proxies.Content[:0]
	for _, proxy := range proxies.Content {
		if name := mapGetIfMapping(proxy, "name"); name == nil || name.Value != DesyncOutbound {
			kept = append(kept, proxy)
		}
	}
	proxies.Content = append(kept, desyncOutbound(desync.Method))
	rules := make([]string, 0, len(desync.Domains))
	for _, domain := range desync.Domains {
		rules = append(rules, "DOMAIN-SUFFIX,"+strings.ToLower(domain)+","+DesyncOutbound)
	}
	return rules
}

// desyncOutbound renders the preset of a method; see desync.mdx of Citrus.
func desyncOutbound(method apiv1.DesyncMethod) *yaml.Node {
	outbound := mapNode(strNode("name"), strNode(DesyncOutbound), strNode("type"), strNode("desync"))
	switch method {
	case apiv1.DesyncSplit:
		mapSet(outbound, "split", strNode(desyncCut))
	case apiv1.DesyncDisorder:
		mapSet(outbound, "split", strNode(desyncCut))
		mapSet(outbound, "disorder", boolNode(true))
	case apiv1.DesyncFake:
		mapSet(outbound, "fake", mapNode(
			strNode("ttl"), intNode(desyncFakeTTL),
			strNode("auto-ttl"), mapNode(),
			strNode("randomize"), boolNode(true),
		))
	default:
		mapSet(outbound, "tlsrec", strNode(desyncCut))
	}
	return outbound
}

// prependRules puts rules in front of the profile's rules.
func prependRules(root *yaml.Node, rules []string) {
	if len(rules) == 0 {
		return
	}
	existing := mapGet(root, "rules")
	if existing == nil || existing.Kind != yaml.SequenceNode {
		existing = seqNode()
		mapSet(root, "rules", existing)
	}
	existing.Content = append(strSeq(rules).Content, existing.Content...)
}

func mapGetIfMapping(n *yaml.Node, key string) *yaml.Node {
	n = resolve(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	return mapGet(n, key)
}
