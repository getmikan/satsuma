//go:build linux && integration

package engine

import (
	"context"
	"net"
	"net/netip"
	"testing"

	"github.com/vishvananda/netlink"
	"github.com/vishvananda/netns"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// The LAN link: lan0 in the test namespace stands for the phone's Wi-Fi,
// lanpeer0 in a second namespace for another host on that Wi-Fi.
const (
	lanIface     = "lan0"
	lanPeerIface = "lanpeer0"
)

var (
	lanPhone = netip.MustParseAddr("192.168.77.1")
	lanHost  = "192.168.77.2/24"
)

func TestIntegrationNftablesListenersStayLocalFromTheStart(t *testing.T) {
	checkListenersStayLocal(t, netengine.BackendNftables)
}

func TestIntegrationIptablesListenersStayLocalFromTheStart(t *testing.T) {
	checkListenersStayLocal(t, netengine.BackendIptables)
}

// checkListenersStayLocal: a listener on :: like the core's DNS one answers
// a host on the Wi-Fi until PrepareProxy puts the INPUT filter in place;
// from then on, through ApplyProxy, only lo reaches it, and TeardownProxy
// takes the filter away again (SAT-010).
func checkListenersStayLocal(t *testing.T, backend netengine.BackendKind) {
	ns := testNetns(t)
	peer := lanPeer(t, ns)
	e, _ := integrationEngine(t, ns, backend)
	ctx := context.Background()
	listenTCP(t, net.JoinHostPort("::", "953"), false)
	fromLAN := netip.AddrPortFrom(lanPhone, netengine.DNSPort)
	local := netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), netengine.DNSPort)
	state := proxyState(netengine.ModeTProxy, "192.0.2.1/32", lanPhone.String()+"/32")

	expectFromPeer(t, ns, peer, exitPassed, fromLAN)
	if err := e.PrepareProxy(ctx, state); err != nil {
		t.Fatalf("PrepareProxy: %v", err)
	}
	expectFromPeer(t, ns, peer, exitSilent, fromLAN)
	expectAs(t, exitPassed, 0, 0, "tcp", local)

	if err := e.ApplyProxy(ctx, state); err != nil {
		t.Fatalf("ApplyProxy: %v", err)
	}
	expectFromPeer(t, ns, peer, exitSilent, fromLAN)
	expectAs(t, exitPassed, 0, 0, "tcp", local)

	if err := e.TeardownProxy(ctx); err != nil {
		t.Fatalf("TeardownProxy: %v", err)
	}
	expectFromPeer(t, ns, peer, exitPassed, fromLAN)
}

// lanPeer links the test namespace to a fresh one over a veth pair.
func lanPeer(t *testing.T, ns netns.NsHandle) netns.NsHandle {
	t.Helper()
	peer, err := netns.New()
	if err != nil {
		t.Skipf("a second network namespace is unavailable: %v", err)
	}
	must(t, netns.Set(ns))
	t.Cleanup(func() { peer.Close() })

	h, err := netlink.NewHandleAt(ns)
	must(t, err)
	defer h.Close()
	veth := &netlink.Veth{LinkAttrs: netlink.LinkAttrs{Name: lanIface}, PeerName: lanPeerIface}
	if err := h.LinkAdd(veth); err != nil {
		t.Skipf("veth is unavailable: %v", err)
	}
	peerLink, err := h.LinkByName(lanPeerIface)
	must(t, err)
	must(t, h.LinkSetNsFd(peerLink, int(peer)))
	setUpLink(t, h, lanIface, lanPhone.String()+"/24")

	ph, err := netlink.NewHandleAt(peer)
	must(t, err)
	defer ph.Close()
	lo, err := ph.LinkByName("lo")
	must(t, err)
	must(t, ph.LinkSetUp(lo))
	setUpLink(t, ph, lanPeerIface, lanHost)
	return peer
}

func setUpLink(t *testing.T, h *netlink.Handle, name, cidr string) {
	t.Helper()
	link, err := h.LinkByName(name)
	must(t, err)
	must(t, h.AddrAdd(link, &netlink.Addr{IPNet: mustCIDR(cidr), Flags: unix.IFA_F_NODAD}))
	must(t, h.LinkSetUp(link))
}

// expectFromPeer connects from the other host on the Wi-Fi: the sender is
// started while the test thread sits in the peer namespace.
func expectFromPeer(t *testing.T, ns, peer netns.NsHandle, want int, to netip.AddrPort) {
	t.Helper()
	must(t, netns.Set(peer))
	got := send(t, 0, 0, "tcp", to)
	must(t, netns.Set(ns))
	if got != want {
		t.Errorf("from the Wi-Fi to %s: exit %d, want %d", to, got, want)
	}
}
