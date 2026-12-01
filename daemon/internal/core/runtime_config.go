package core

import (
	"bytes"
	"fmt"
	"net"
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const yamlIndent = 2

// Keys of the profile that would open inbound ports, run the core's own
// firewall automation or carry a controller secret. They are removed; the
// daemon adds its own listeners and passes the secret with -secret-file.
var droppedKeys = []string{
	"port", "socks-port", "mixed-port", "tproxy-port", "redir-port",
	"ss-config", "vmess-config", "tuic-server", "tunnels", "listeners",
	"secret", "routing-mark", "interface-name",
	"external-controller-tls", "external-controller-pipe",
	"external-ui-name", "external-ui-allow-insecure",
}

// GenerateRuntime renders the Citrus runtime config: the profile with the
// daemon's overrides applied on top. Everything the daemon does not override
// is kept as the user wrote it.
func GenerateRuntime(in RuntimeInput) ([]byte, error) {
	if in.Mode == netengine.ModeOff {
		return nil, fmt.Errorf("%w: no runtime config for mode off", netengine.ErrInvalidState)
	}
	doc, err := parseProfile(in.Profile)
	if err != nil {
		return nil, err
	}
	root := doc.Content[0]
	flattenMerge(root)
	mapDelete(root, droppedKeys...)
	applyGeneral(root, in)
	applyController(root, in)
	if err := applyDNS(root, in); err != nil {
		return nil, err
	}
	applyTun(root, in)
	applyListeners(root, in)
	rules := applyBitTorrent(root, in.Settings.Core)
	rules = append(rules, applyDesync(root, in.Settings.Core.Desync)...)
	prependRules(root, rules)
	return encodeYAML(doc)
}

func parseProfile(profile []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(profile, &doc); err != nil {
		return nil, fmt.Errorf("parse profile: %w", err)
	}
	if doc.Kind == 0 { // empty input
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{mapNode()}}
	}
	if len(doc.Content) != 1 || resolve(doc.Content[0]).Kind != yaml.MappingNode {
		return nil, ErrProfileNotMapping
	}
	doc.Content[0] = resolve(doc.Content[0])
	return &doc, nil
}

func encodeYAML(doc *yaml.Node) ([]byte, error) {
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(yamlIndent)
	if err := encoder.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode runtime config: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("encode runtime config: %w", err)
	}
	return out.Bytes(), nil
}

// applyGeneral sets logging, IPv6 and the parts of the core that would
// otherwise touch the system on their own.
func applyGeneral(root *yaml.Node, in RuntimeInput) {
	mapSet(root, "log-level", strNode(string(in.Settings.Core.LogLevel)))
	mapSet(root, "log-format", strNode("json"))
	mapSet(root, "ipv6", boolNode(in.ipv6()))
	// The firewall belongs to the engine alone.
	mapSet(root, "iptables", mapNode(strNode("enable"), boolNode(false)))
	ntp := mapSection(root, "ntp")
	mapDelete(ntp, "allow-unsafe-write-to-system")
	mapSet(ntp, "write-to-system", boolNode(false))
	mapSet(mapSection(root, "profile"), "store-selected", boolNode(true))
	mapSet(mapSection(root, "tls"), "ca-roots", strNode(string(in.Settings.Core.CaRoots)))
}

// applyController pins the controller to loopback and the unix socket with
// the secret required everywhere, and the dashboard to the pinned release.
func applyController(root *yaml.Node, in RuntimeInput) {
	mapSet(root, "external-controller", strNode(apiv1.CitrusControllerAddr))
	mapSet(root, "external-controller-unix", strNode(in.ControllerSocket))
	mapSet(root, "external-controller-allow-insecure", boolNode(false))
	mapSet(root, "external-controller-allow-legacy-websocket-token", boolNode(false))
	mapSet(root, "health-without-auth", boolNode(false))
	mapSet(root, "external-ui", strNode(ZashboardDir))
	mapSet(root, "external-ui-url", strNode(ZashboardURL))
	mapSet(root, "external-ui-sha256", strNode(ZashboardSHA256))
}

// Names of the daemon's inbound listeners.
const (
	TProxyListenerName = "satsuma-tproxy"
	RedirListenerName  = "satsuma-redir"
)

// applyListeners adds the TPROXY (TCP and UDP) and REDIRECT listeners on
// every address, IPv4 and IPv6: the engine's INPUT rules accept them only
// from loopback and the tether interfaces. Both exist in every mode, so a
// mode switch never has to wait for a listener.
func applyListeners(root *yaml.Node, in RuntimeInput) {
	tproxy := mapNode(
		strNode("name"), strNode(TProxyListenerName),
		strNode("type"), strNode("tproxy"),
		strNode("listen"), strNode(in.wildcard()),
		strNode("port"), intNode(netengine.TProxyPort),
		strNode("udp"), boolNode(true),
	)
	redir := mapNode(
		strNode("name"), strNode(RedirListenerName),
		strNode("type"), strNode("redir"),
		strNode("listen"), strNode(in.wildcard()),
		strNode("port"), intNode(netengine.RedirPort),
	)
	mapSet(root, "listeners", seqNode(tproxy, redir))
}

func hostPort(host string, port int) string {
	return net.JoinHostPort(host, strconv.Itoa(port))
}
