package nft

import (
	"context"
	"fmt"

	"github.com/google/nftables"
	"github.com/mdlayher/netlink"
	"golang.org/x/sys/unix"
)

// recorder is an nf_tables connection that acknowledges every request and
// keeps it, so tests can check what one operation sends.
type recorder struct {
	requests [][]netlink.Message
}

func (r *recorder) backend() *Backend {
	return &Backend{connect: r.conn}
}

func (r *recorder) conn(context.Context) (*nftables.Conn, error) {
	return nftables.New(nftables.WithTestDial(func(req []netlink.Message) ([]netlink.Message, error) {
		// A receive with nothing queued asks for multicast traffic: none.
		if len(req) == 0 {
			return nil, nil
		}
		r.requests = append(r.requests, req)
		acks := make([]netlink.Message, 0, len(req))
		for _, msg := range req {
			if msg.Header.Flags&netlink.Acknowledge != 0 {
				acks = append(acks, netlink.Message{
					Header: netlink.Header{Length: 4, Type: netlink.Error, Sequence: msg.Header.Sequence, PID: msg.Header.PID},
					Data:   []byte{0, 0, 0, 0},
				})
			}
		}
		return acks, nil
	}))
}

var msgNames = map[uint16]string{
	unix.NFT_MSG_NEWTABLE:   "newtable",
	unix.NFT_MSG_DELTABLE:   "deltable",
	unix.NFT_MSG_NEWCHAIN:   "newchain",
	unix.NFT_MSG_NEWRULE:    "newrule",
	unix.NFT_MSG_NEWSET:     "newset",
	unix.NFT_MSG_NEWSETELEM: "newsetelem",
	unix.NFT_MSG_DELSETELEM: "delsetelem",
}

// kinds names the messages of one send: batch markers and nf_tables
// commands.
func kinds(msgs []netlink.Message) []string {
	out := make([]string, len(msgs))
	for i, m := range msgs {
		t := uint16(m.Header.Type)
		switch {
		case t == unix.NFNL_MSG_BATCH_BEGIN:
			out[i] = "begin"
		case t == unix.NFNL_MSG_BATCH_END:
			out[i] = "end"
		default:
			name, ok := msgNames[t&0xff]
			if !ok {
				name = fmt.Sprintf("msg%d", t&0xff)
			}
			out[i] = name
		}
	}
	return out
}

func count(names []string, want string) int {
	n := 0
	for _, name := range names {
		if name == want {
			n++
		}
	}
	return n
}
