package core

import (
	"errors"
	"fmt"

	"github.com/vishvananda/netlink"
)

// NetlinkLinks removes interfaces through rtnetlink.
type NetlinkLinks struct{}

// RemoveLink deletes the link named name if it exists.
func (NetlinkLinks) RemoveLink(name string) (bool, error) {
	link, err := netlink.LinkByName(name)
	var notFound netlink.LinkNotFoundError
	if errors.As(err, &notFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find link %s: %w", name, err)
	}
	if err := netlink.LinkDel(link); err != nil {
		return false, fmt.Errorf("delete link %s: %w", name, err)
	}
	return true, nil
}
