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
//
// The app port is IPv4, but Android's Java stack opens every TCP socket as a
// dual-stack AF_INET6 one, so the app's client socket is an IPv6 socket with
// v4-mapped addresses (::ffff:127.0.0.1). sock_diag filters a dump by socket
// family, so an AF_INET lookup never finds it; the AF_INET6 table is searched
// next for the same four-tuple.
func (SockDiagResolver) PeerUID(local, remote net.Addr) (uint32, error) {
	server, okLocal := local.(*net.TCPAddr)
	client, okRemote := remote.(*net.TCPAddr)
	if !okLocal || !okRemote {
		return 0, fmt.Errorf("not a TCP connection: %T %T", local, remote)
	}
	uid, v4err := ipv4PeerUID(client, server)
	if v4err == nil {
		return uid, nil
	}
	if client.IP.To4() == nil || server.IP.To4() == nil {
		return 0, fmt.Errorf("sock_diag: %w", v4err)
	}
	uid, v6err := mappedIPv6PeerUID(client, server)
	if v6err == nil {
		return uid, nil
	}
	return 0, fmt.Errorf("sock_diag: AF_INET: %w; AF_INET6: %w", v4err, v6err)
}

func ipv4PeerUID(client, server *net.TCPAddr) (uint32, error) {
	var lastErr error
	for range sockDiagAttempts {
		sock, err := netlink.SocketGet(client, server)
		if errors.Is(err, netlink.ErrDumpInterrupted) {
			lastErr = err
			continue
		}
		if err != nil {
			return 0, err
		}
		if !isClientSocket(sock, client, server) {
			return 0, errors.New("answered with another socket")
		}
		return sock.UID, nil
	}
	return 0, lastErr
}

// mappedIPv6PeerUID dumps the AF_INET6 TCP table and takes the one
// established socket with the client's four-tuple. A loopback four-tuple
// belongs to one live connection, so the match is as strict as SocketGet's.
func mappedIPv6PeerUID(client, server *net.TCPAddr) (uint32, error) {
	var lastErr error
	for range sockDiagAttempts {
		socks, err := netlink.SocketDiagTCP(unix.AF_INET6)
		if errors.Is(err, netlink.ErrDumpInterrupted) {
			lastErr = err
			continue
		}
		if err != nil {
			return 0, err
		}
		return uniqueClientUID(socks, client, server)
	}
	return 0, lastErr
}

// uniqueClientUID picks the established client socket out of a dump.
func uniqueClientUID(socks []*netlink.Socket, client, server *net.TCPAddr) (uint32, error) {
	var found *netlink.Socket
	for _, sock := range socks {
		if sock.State != netlink.TCP_ESTABLISHED || !isClientSocket(sock, client, server) {
			continue
		}
		if found != nil {
			return 0, errors.New("more than one matching socket")
		}
		found = sock
	}
	if found == nil {
		return 0, errors.New("no matching socket")
	}
	return found.UID, nil
}

// isClientSocket compares addresses with net.IP.Equal, which treats
// 127.0.0.1 and ::ffff:127.0.0.1 as the same address.
func isClientSocket(sock *netlink.Socket, client, server *net.TCPAddr) bool {
	return sock.ID.Source.Equal(client.IP) && int(sock.ID.SourcePort) == client.Port &&
		sock.ID.Destination.Equal(server.IP) && int(sock.ID.DestinationPort) == server.Port
}
