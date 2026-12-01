package main

import (
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// unprivilegedPortStartFile holds the lowest port a process without
// CAP_NET_BIND_SERVICE may bind.
const unprivilegedPortStartFile = "/proc/sys/net/ipv4/ip_unprivileged_port_start"

// portProtection tells whether apps are kept off the ports of Satsuma. Its
// listeners (DNS, TPROXY, REDIRECT, the app port and the controller) are
// below 1024 so that no app can bind or share them, which holds only while
// the kernel keeps unprivileged processes above them.
type portProtection struct {
	unprivilegedStart int
	highest           int
}

func (p portProtection) protected() bool { return p.unprivilegedStart > p.highest }

// String is the line of satsumad diag.
func (p portProtection) String() string {
	if p.protected() {
		return fmt.Sprintf("protected: ip_unprivileged_port_start is %d, above the ports of Satsuma (up to %d)",
			p.unprivilegedStart, p.highest)
	}
	return fmt.Sprintf("NOT protected: ip_unprivileged_port_start is %d, so apps can bind the ports of Satsuma (up to %d)",
		p.unprivilegedStart, p.highest)
}

func readPortProtection(path string) (portProtection, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return portProtection{}, fmt.Errorf("read %s: %w", path, err)
	}
	start, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		return portProtection{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return portProtection{unprivilegedStart: start, highest: highestSatsumaPort()}, nil
}

// highestSatsumaPort is the highest port Satsuma listens on.
func highestSatsumaPort() int {
	controller := int(netip.MustParseAddrPort(apiv1.CitrusControllerAddr).Port())
	return max(netengine.DNSPort, netengine.TProxyPort, netengine.RedirPort, apiv1.DefaultAppPort, controller)
}
