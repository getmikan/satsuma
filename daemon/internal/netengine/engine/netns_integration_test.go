//go:build linux && integration

package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/vishvananda/netlink"
	"github.com/vishvananda/netns"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// The test binary doubles as the traffic generator: re-executed as an app
// uid with these variables set, it connects or sends once and reports the
// outcome in its exit code.
const (
	senderEnv     = "SATSUMA_NETTEST_SENDER"
	senderProto   = "SATSUMA_NETTEST_PROTO"
	senderAddr    = "SATSUMA_NETTEST_ADDR"
	senderTimeout = 400 * time.Millisecond

	exitPassed   = 0  // connected, or the datagram left the socket
	exitRejected = 10 // refused at once: the packet filter said no
	exitReset    = 11 // refused with a TCP reset (ECONNREFUSED)
	exitSilent   = 20 // no answer in time: nothing rejected the packet
	exitOther    = 30
)

// Test addresses: uplink0 carries the default routes, tun9 stands in for the
// Citrus TUN device and home0 for a trusted home Wi-Fi.
var (
	internet4 = netip.MustParseAddr("198.51.100.10")
	internet6 = netip.MustParseAddr("2001:db8:2::10")
	dnsServer = netip.MustParseAddr("198.51.100.53")
	tunPeer   = netip.MustParseAddr("203.0.113.10")
	homePeer  = netip.MustParseAddr("198.18.50.10")
)

const (
	uplinkIface = "uplink0"
	tunIface    = "tun9"
	homeIface   = "home0"

	lockedUID = 10123
	homeUID   = 10124
	freeUID   = 10125
)

// senderBinary is a world-executable copy of the test binary: the go test
// build directory is private to root, so an app uid could not exec it.
var senderBinary string

func TestMain(m *testing.M) {
	if os.Getenv(senderEnv) != "" {
		os.Exit(runSender())
	}
	dir, err := prepareSender()
	if err != nil {
		fmt.Fprintln(os.Stderr, "prepare sender:", err)
		os.Exit(1)
	}
	code := m.Run()
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintln(os.Stderr, "remove sender:", err)
	}
	os.Exit(code)
}

func prepareSender() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "satsuma-nettest-")
	if err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		return dir, err
	}
	src, err := os.Open(self)
	if err != nil {
		return dir, err
	}
	defer src.Close()
	senderBinary = filepath.Join(dir, "sender")
	dst, err := os.OpenFile(senderBinary, os.O_CREATE|os.O_WRONLY, 0o755)
	if err != nil {
		return dir, err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return dir, err
	}
	return dir, dst.Close()
}

// runSender is the child side: one connection or datagram.
func runSender() int {
	proto, addr := os.Getenv(senderProto), os.Getenv(senderAddr)
	conn, err := net.DialTimeout(proto, addr, senderTimeout)
	if err == nil && proto == "udp" {
		_, err = conn.Write([]byte("satsuma"))
	}
	if conn != nil {
		conn.Close()
	}
	var netErr net.Error
	switch {
	case err == nil:
		return exitPassed
	case errors.Is(err, unix.ECONNREFUSED):
		return exitReset
	case errors.Is(err, unix.EPERM), errors.Is(err, unix.EACCES), errors.Is(err, unix.ENETUNREACH), errors.Is(err, unix.EHOSTUNREACH):
		return exitRejected
	case errors.As(err, &netErr) && netErr.Timeout():
		return exitSilent
	}
	fmt.Fprintln(os.Stderr, "sender:", err)
	return exitOther
}

// testNetns moves the test goroutine's thread into a fresh network
// namespace for the rest of the test. Children started from it inherit the
// namespace; subtests would run elsewhere, so the tests do not use t.Run.
func testNetns(t *testing.T) netns.NsHandle {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root (run the integration tests in a privileged container)")
	}
	runtime.LockOSThread()
	orig, err := netns.Get()
	if err != nil {
		runtime.UnlockOSThread()
		t.Fatalf("current netns: %v", err)
	}
	ns, err := netns.New()
	if err != nil {
		orig.Close()
		runtime.UnlockOSThread()
		t.Skipf("network namespaces are unavailable here: %v", err)
	}
	t.Cleanup(func() {
		if err := netns.Set(orig); err != nil {
			t.Errorf("restore netns: %v", err)
		}
		orig.Close()
		ns.Close()
		runtime.UnlockOSThread()
	})
	setupLinks(t, ns)
	return ns
}

func setupLinks(t *testing.T, ns netns.NsHandle) {
	t.Helper()
	h, err := netlink.NewHandleAt(ns)
	if err != nil {
		t.Fatalf("netlink handle: %v", err)
	}
	defer h.Close()
	lo, err := h.LinkByName("lo")
	if err != nil {
		t.Fatal(err)
	}
	must(t, h.LinkSetUp(lo))
	uplink := addDummy(t, h, uplinkIface, "192.0.2.1/24", "2001:db8:1::1/64")
	must(t, h.RouteAdd(&netlink.Route{LinkIndex: uplink, Dst: mustCIDR("0.0.0.0/0")}))
	must(t, h.RouteAdd(&netlink.Route{LinkIndex: uplink, Dst: mustCIDR("::/0")}))
	addDummy(t, h, tunIface, "203.0.113.1/24")
	addDummy(t, h, homeIface, "198.18.50.1/24")
}

func addDummy(t *testing.T, h *netlink.Handle, name string, cidrs ...string) int {
	t.Helper()
	if err := h.LinkAdd(&netlink.Dummy{LinkAttrs: netlink.LinkAttrs{Name: name}}); err != nil {
		t.Skipf("dummy interfaces are unavailable (modprobe dummy): %v", err)
	}
	link, err := h.LinkByName(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cidrs {
		// No duplicate address detection: the address is usable at once.
		must(t, h.AddrAdd(link, &netlink.Addr{IPNet: mustCIDR(c), Flags: unix.IFA_F_NODAD}))
	}
	must(t, h.LinkSetUp(link))
	return link.Attrs().Index
}

// mustCIDR keeps the host part: "192.0.2.1/24" is an address on a /24.
func mustCIDR(s string) *net.IPNet {
	ip, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return &net.IPNet{IP: ip, Mask: n.Mask}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// send runs the sender as uid:gid and returns its exit code.
func send(t *testing.T, uid, gid uint32, proto string, to netip.AddrPort) int {
	t.Helper()
	cmd := exec.Command(senderBinary)
	cmd.Env = []string{senderEnv + "=1", senderProto + "=" + proto, senderAddr + "=" + to.String()}
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: gid}}
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return exitPassed
	case errors.As(err, &exit):
		if exit.ExitCode() == exitOther {
			t.Logf("sender %d:%d %s %s: %s", uid, gid, proto, to, out)
		}
		return exit.ExitCode()
	}
	t.Fatalf("run sender: %v", err)
	return exitOther
}

// expect checks what happens to traffic of an app, whose gid is its uid.
func expect(t *testing.T, want int, uid uint32, proto string, to netip.AddrPort) {
	t.Helper()
	expectAs(t, want, uid, uid, proto, to)
}

func expectAs(t *testing.T, want int, uid, gid uint32, proto string, to netip.AddrPort) {
	t.Helper()
	if got := send(t, uid, gid, proto, to); got != want {
		t.Errorf("%d:%d %s to %s: exit %d, want %d", uid, gid, proto, to, got, want)
	}
}

// integrationEngine is an engine acting on the test namespace; ipv6 reports
// whether it filters IPv6. On a kernel whose ip6tables cannot load (the WSL2
// kernel of Docker Desktop has no ip6_tables), the iptables engine is told
// the kernel has no IPv6: the guard would otherwise refuse to run with an
// IPv6 hole, which is right on a device and untestable here.
func integrationEngine(t *testing.T, ns netns.NsHandle, backend netengine.BackendKind) (e *Engine, ipv6 bool) {
	t.Helper()
	e = probedEngine(t, target{netns: ns}, backend)
	if backend == netengine.BackendIptables && e.caps.IPv6 && !e.caps.Ip6tablesRestore {
		t.Log("ip6tables-restore does not work on this kernel: checking the iptables backend on IPv4 only")
		e = probedEngine(t, target{netns: ns, ipv6Path: filepath.Join(t.TempDir(), "no-ipv6")}, backend)
	}
	switch backend {
	case netengine.BackendNftables:
		if !e.caps.Nftables {
			t.Skip("the kernel has no usable nftables")
		}
	case netengine.BackendIptables:
		if !e.caps.IptablesRestore {
			t.Skip("iptables-restore does not work here")
		}
	}
	return e, e.caps.IPv6
}

func probedEngine(t *testing.T, at target, backend netengine.BackendKind) *Engine {
	t.Helper()
	log := slog.New(slog.NewTextHandler(testWriter{t}, &slog.HandlerOptions{Level: slog.LevelWarn}))
	e := newEngine(netengine.Options{Backend: backend, Logger: log}, at)
	caps, err := e.Probe(context.Background())
	if err != nil {
		t.Fatalf("Probe: %v", err)
	}
	t.Logf("caps: %+v, backend %s", caps, e.Backend())
	return e
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(string(p))
	return len(p), nil
}

// listenTCP accepts and closes connections on addr until the test ends.
func listenTCP(t *testing.T, addr string, transparent bool) {
	t.Helper()
	lc := net.ListenConfig{}
	if transparent {
		lc.Control = func(_, _ string, c syscall.RawConn) error {
			var serr error
			err := c.Control(func(fd uintptr) {
				serr = unix.SetsockoptInt(int(fd), unix.SOL_IP, unix.IP_TRANSPARENT, 1)
			})
			return errors.Join(err, serr)
		}
	}
	l, err := lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		t.Fatalf("listen %s: %v", addr, err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
}

// listenUDP returns a socket on addr to read what reaches it.
func listenUDP(t *testing.T, addr string) *net.UDPConn {
	t.Helper()
	c, err := net.ListenPacket("udp", addr)
	if err != nil {
		t.Fatalf("listen %s: %v", addr, err)
	}
	t.Cleanup(func() { c.Close() })
	return c.(*net.UDPConn)
}

func received(t *testing.T, c *net.UDPConn) bool {
	t.Helper()
	buf := make([]byte, 64)
	if err := c.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	n, _, err := c.ReadFromUDP(buf)
	return err == nil && string(buf[:n]) == "satsuma"
}

func port(a netip.Addr, p uint16) netip.AddrPort { return netip.AddrPortFrom(a, p) }
