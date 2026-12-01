package nft

import (
	"context"
	"time"

	"github.com/google/nftables"
	"github.com/mdlayher/netlink"
)

// defaultTimeout bounds a netlink exchange when the context has no deadline.
const defaultTimeout = 5 * time.Second

// Dialer opens nf_tables netlink connections that give up at the context
// deadline instead of blocking forever on a wedged socket.
type Dialer struct {
	// NetNS is a network namespace file descriptor; 0 is the caller's.
	NetNS int
}

func (d Dialer) conn(ctx context.Context) (*nftables.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(defaultTimeout)
	}
	opts := []nftables.ConnOption{
		nftables.WithSockOptions(func(c *netlink.Conn) error { return c.SetDeadline(deadline) }),
	}
	if d.NetNS != 0 {
		opts = append(opts, nftables.WithNetNSFd(d.NetNS))
	}
	return nftables.New(opts...)
}
