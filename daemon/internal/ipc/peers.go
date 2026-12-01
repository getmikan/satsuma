package ipc

import (
	"errors"
	"fmt"
	"net"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// PeerCredentials tells who is on the other end of a unix socket.
type PeerCredentials interface {
	PeerUID(conn net.Conn) (uint32, error)
}

// SocketPeerCredentials reads SO_PEERCRED.
type SocketPeerCredentials struct{}

// PeerUID implements PeerCredentials.
func (SocketPeerCredentials) PeerUID(conn net.Conn) (uint32, error) {
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return 0, fmt.Errorf("not a unix socket: %T", conn)
	}
	raw, err := unixConn.SyscallConn()
	if err != nil {
		return 0, fmt.Errorf("raw socket: %w", err)
	}
	var cred *unix.Ucred
	var credErr error
	if err := raw.Control(func(fd uintptr) {
		cred, credErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	}); err != nil {
		return 0, fmt.Errorf("control socket: %w", err)
	}
	if credErr != nil {
		return 0, fmt.Errorf("SO_PEERCRED: %w", credErr)
	}
	return cred.Uid, nil
}

// PeerResolver finds the owner uid of the client socket of a loopback TCP
// connection.
type PeerResolver interface {
	// PeerUID gets the accepted connection's addresses as the server sees
	// them: local is the daemon's end, remote the client's.
	PeerUID(local, remote net.Addr) (uint32, error)
}

// sockDiagAttempts retries a dump interrupted by a concurrent change.
const sockDiagAttempts = 3

// SockDiagResolver asks NETLINK_SOCK_DIAG (INET_DIAG) for the socket.
type SockDiagResolver struct{}

// PeerUID implements PeerResolver. The client's socket is the one whose
// source is the connection's remote end and whose destination is our local
// end; the accepted socket (owned by the daemon) has them the other way.
func (SockDiagResolver) PeerUID(local, remote net.Addr) (uint32, error) {
	server, okLocal := local.(*net.TCPAddr)
	client, okRemote := remote.(*net.TCPAddr)
	if !okLocal || !okRemote {
		return 0, fmt.Errorf("not a TCP connection: %T %T", local, remote)
	}
	var lastErr error
	for range sockDiagAttempts {
		sock, err := netlink.SocketGet(client, server)
		if errors.Is(err, netlink.ErrDumpInterrupted) {
			lastErr = err
			continue
		}
		if err != nil {
			return 0, fmt.Errorf("sock_diag: %w", err)
		}
		if !sock.ID.Source.Equal(client.IP) || int(sock.ID.SourcePort) != client.Port ||
			!sock.ID.Destination.Equal(server.IP) || int(sock.ID.DestinationPort) != server.Port {
			return 0, errors.New("sock_diag answered with another socket")
		}
		return sock.UID, nil
	}
	return 0, fmt.Errorf("sock_diag: %w", lastErr)
}
