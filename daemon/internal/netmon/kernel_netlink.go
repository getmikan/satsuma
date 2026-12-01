package netmon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"sync"
	"syscall"

	"github.com/vishvananda/netlink"
)

// subscriptionBuffer lets a burst of updates queue while the forwarder
// coalesces them into one change signal.
const subscriptionBuffer = 64

// NetlinkKernel implements Kernel with rtnetlink.
type NetlinkKernel struct {
	Logger *slog.Logger
}

// Links implements Kernel.
func (NetlinkKernel) Links() ([]Link, error) {
	links, err := netlink.LinkList()
	if err != nil {
		return nil, fmt.Errorf("list links: %w", err)
	}
	addrs, err := netlink.AddrList(nil, netlink.FAMILY_ALL)
	if err != nil {
		return nil, fmt.Errorf("list addresses: %w", err)
	}
	byIndex := make(map[int][]netip.Prefix, len(links))
	for _, addr := range addrs {
		if prefix, ok := prefixOf(addr); ok {
			byIndex[addr.LinkIndex] = append(byIndex[addr.LinkIndex], prefix)
		}
	}
	out := make([]Link, 0, len(links))
	for _, link := range links {
		attrs := link.Attrs()
		out = append(out, Link{
			Name:  attrs.Name,
			Index: attrs.Index,
			Up:    attrs.Flags&syscall.IFF_UP != 0,
			MTU:   attrs.MTU,
			Addrs: byIndex[attrs.Index],
		})
	}
	return out, nil
}

func prefixOf(addr netlink.Addr) (netip.Prefix, bool) {
	if addr.IPNet == nil {
		return netip.Prefix{}, false
	}
	ip, ok := netip.AddrFromSlice(addr.IP)
	if !ok {
		return netip.Prefix{}, false
	}
	ones, _ := addr.Mask.Size()
	return netip.PrefixFrom(ip.Unmap(), ones), true
}

// RouteTo implements Kernel.
func (NetlinkKernel) RouteTo(dst netip.Addr) (Route, bool, error) {
	routes, err := netlink.RouteGet(dst.AsSlice())
	if errors.Is(err, syscall.ENETUNREACH) || errors.Is(err, syscall.EHOSTUNREACH) {
		return Route{}, false, nil
	}
	if err != nil {
		return Route{}, false, fmt.Errorf("route to %s: %w", dst, err)
	}
	if len(routes) == 0 {
		return Route{}, false, nil
	}
	route := Route{LinkIndex: routes[0].LinkIndex}
	if gw, ok := netip.AddrFromSlice(routes[0].Gw); ok {
		route.Gateway = gw.Unmap()
	}
	return route, true, nil
}

// Watch implements Kernel: one subscription per group (links, addresses,
// routes) sharing a done channel; an error callback or a closed channel of
// any of them ends the watch.
func (k NetlinkKernel) Watch(ctx context.Context) (<-chan struct{}, error) {
	w := newNetlinkWatch()
	options := func(fail func(error)) (netlink.LinkSubscribeOptions, netlink.AddrSubscribeOptions, netlink.RouteSubscribeOptions) {
		return netlink.LinkSubscribeOptions{ErrorCallback: fail},
			netlink.AddrSubscribeOptions{ErrorCallback: fail},
			netlink.RouteSubscribeOptions{ErrorCallback: fail}
	}
	linkOpts, addrOpts, routeOpts := options(w.fail)
	if err := netlink.LinkSubscribeWithOptions(w.links, w.done, linkOpts); err != nil {
		return nil, w.abort(fmt.Errorf("subscribe to links: %w", err))
	}
	if err := netlink.AddrSubscribeWithOptions(w.addrs, w.done, addrOpts); err != nil {
		return nil, w.abort(fmt.Errorf("subscribe to addresses: %w", err))
	}
	if err := netlink.RouteSubscribeWithOptions(w.routes, w.done, routeOpts); err != nil {
		return nil, w.abort(fmt.Errorf("subscribe to routes: %w", err))
	}
	w.subscribed = 3
	go w.forward(ctx, k.Logger)
	return w.changes, nil
}

// netlinkWatch owns the channels of one watch.
type netlinkWatch struct {
	done       chan struct{}
	links      chan netlink.LinkUpdate
	addrs      chan netlink.AddrUpdate
	routes     chan netlink.RouteUpdate
	failed     chan error
	changes    chan struct{}
	subscribed int
	closeOnce  sync.Once
}

func newNetlinkWatch() *netlinkWatch {
	return &netlinkWatch{
		done:    make(chan struct{}),
		links:   make(chan netlink.LinkUpdate, subscriptionBuffer),
		addrs:   make(chan netlink.AddrUpdate, subscriptionBuffer),
		routes:  make(chan netlink.RouteUpdate, subscriptionBuffer),
		failed:  make(chan error, 1),
		changes: make(chan struct{}, 1),
	}
}

// fail is the error callback of the subscriptions; it may run on any of
// their goroutines and must never block them.
func (w *netlinkWatch) fail(err error) {
	select {
	case w.failed <- err:
	default:
	}
}

// abort undoes a partial subscription.
func (w *netlinkWatch) abort(err error) error {
	w.stop()
	return err
}

func (w *netlinkWatch) stop() {
	w.closeOnce.Do(func() { close(w.done) })
}

func (w *netlinkWatch) forward(ctx context.Context, logger *slog.Logger) {
	defer close(w.changes)
	defer w.drain()
	for {
		var ok bool
		select {
		case <-ctx.Done():
			return
		case err := <-w.failed:
			logger.Warn("netlink subscription failed", "error", err)
			return
		case _, ok = <-w.links:
		case _, ok = <-w.addrs:
		case _, ok = <-w.routes:
		}
		if !ok {
			return
		}
		select {
		case w.changes <- struct{}{}:
		default: // a change is already pending
		}
	}
}

// drain stops the subscriptions and reads their channels until the library
// closes them, so none of its goroutines stays blocked on a send.
func (w *netlinkWatch) drain() {
	w.stop()
	for range w.links {
	}
	for range w.addrs {
	}
	for range w.routes {
	}
}
