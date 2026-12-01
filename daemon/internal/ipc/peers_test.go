package ipc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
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
