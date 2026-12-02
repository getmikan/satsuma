package ipc

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// These run against the kernel of the test machine (the Linux container).

func TestSockDiagFindsTheClientSocketOwner(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	client, err := net.Dial("tcp4", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	uid, err := SockDiagResolver{}.PeerUID(server.LocalAddr(), server.RemoteAddr())
	if err != nil {
		t.Skipf("NETLINK_SOCK_DIAG unavailable here: %v", err)
	}
	if int(uid) != os.Getuid() {
		t.Fatalf("uid %d, want %d", uid, os.Getuid())
	}
}

func TestPeerCredentialsOfAUnixSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	client, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	uid, err := SocketPeerCredentials{}.PeerUID(server)
	if err != nil || int(uid) != os.Getuid() {
		t.Fatalf("uid %d %v, want %d", uid, err, os.Getuid())
	}
	if _, err := (SocketPeerCredentials{}).PeerUID(&net.TCPConn{}); err == nil {
		t.Fatal("a TCP connection has no SO_PEERCRED")
	}
}

// Android's Java stack opens dual-stack AF_INET6 sockets: a client of
// 127.0.0.1 is an IPv6 socket with v4-mapped addresses.
func TestSockDiagFindsAMappedIPv6ClientSocket(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if _, err := sockDiagProbe(listener); err != nil {
		t.Skipf("NETLINK_SOCK_DIAG unavailable here: %v", err)
	}
	fd, err := unix.Socket(unix.AF_INET6, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Skipf("no AF_INET6 here: %v", err)
	}
	defer unix.Close(fd)
	if err := unix.SetsockoptInt(fd, unix.IPPROTO_IPV6, unix.IPV6_V6ONLY, 0); err != nil {
		t.Fatal(err)
	}
	mapped := unix.SockaddrInet6{Port: listener.Addr().(*net.TCPAddr).Port}
	copy(mapped.Addr[:], net.ParseIP("127.0.0.1").To16())
	if err := unix.Connect(fd, &mapped); err != nil {
		t.Skipf("cannot connect a mapped IPv6 socket here: %v", err)
	}
	server, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	uid, err := SockDiagResolver{}.PeerUID(server.LocalAddr(), server.RemoteAddr())
	if err != nil {
		t.Fatalf("mapped IPv6 client not found: %v", err)
	}
	if int(uid) != os.Getuid() {
		t.Fatalf("uid %d, want %d", uid, os.Getuid())
	}
}

// sockDiagProbe tells whether sock_diag works at all on this machine.
func sockDiagProbe(listener net.Listener) (uint32, error) {
	client, err := net.Dial("tcp4", listener.Addr().String())
	if err != nil {
		return 0, err
	}
	defer client.Close()
	server, err := listener.Accept()
	if err != nil {
		return 0, err
	}
	defer server.Close()
	return SockDiagResolver{}.PeerUID(server.LocalAddr(), server.RemoteAddr())
}

func TestUniqueClientUIDMatchesMappedAddressesStrictly(t *testing.T) {
	client := &net.TCPAddr{IP: net.ParseIP("127.0.0.1").To4(), Port: 40000}
	server := &net.TCPAddr{IP: net.ParseIP("127.0.0.1").To4(), Port: 9090}
	mapped := net.ParseIP("::ffff:127.0.0.1")
	sock := func(state uint8, uid uint32, src net.IP, sport uint16, dst net.IP, dport uint16) *netlink.Socket {
		s := &netlink.Socket{State: state, UID: uid}
		s.ID.Source, s.ID.SourcePort = src, sport
		s.ID.Destination, s.ID.DestinationPort = dst, dport
		return s
	}
	ours := sock(netlink.TCP_ESTABLISHED, 10120, mapped, 40000, mapped, 9090)
	// The daemon's own accepted end has the tuple the other way round.
	accepted := sock(netlink.TCP_ESTABLISHED, 0, mapped, 9090, mapped, 40000)
	otherPort := sock(netlink.TCP_ESTABLISHED, 10999, mapped, 40001, mapped, 9090)
	otherHost := sock(netlink.TCP_ESTABLISHED, 10998, net.ParseIP("::ffff:127.0.0.2"), 40000, mapped, 9090)
	timeWait := sock(netlink.TCP_TIME_WAIT, 0, mapped, 40000, mapped, 9090)

	uid, err := uniqueClientUID([]*netlink.Socket{accepted, otherPort, timeWait, otherHost, ours}, client, server)
	if err != nil || uid != 10120 {
		t.Fatalf("uid %d %v, want 10120", uid, err)
	}
	if _, err := uniqueClientUID([]*netlink.Socket{accepted, otherPort, otherHost, timeWait}, client, server); err == nil {
		t.Fatal("found a client socket that is not there")
	}
	twin := sock(netlink.TCP_ESTABLISHED, 10999, mapped, 40000, mapped, 9090)
	if _, err := uniqueClientUID([]*netlink.Socket{ours, twin}, client, server); err == nil {
		t.Fatal("picked one of two matching sockets")
	}
}
