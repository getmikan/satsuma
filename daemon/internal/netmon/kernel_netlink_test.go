package netmon

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
)

// These run against the real rtnetlink of the test machine (the Linux
// container of "just daemon-test"); they only read.

func TestNetlinkKernelListsLoopback(t *testing.T) {
	links, err := NetlinkKernel{}.Links()
	if err != nil {
		t.Skipf("no rtnetlink here: %v", err)
	}
	for _, link := range links {
		if link.Name == "lo" {
			if !link.Up || len(link.Addrs) == 0 || !link.Addrs[0].Addr().IsLoopback() {
				t.Fatalf("lo %+v", link)
			}
			return
		}
	}
	t.Fatalf("no lo in %+v", links)
}

func TestNetlinkKernelWatchEndsWithContext(t *testing.T) {
	kernel := NetlinkKernel{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	ctx, cancel := context.WithCancel(context.Background())
	changes, err := kernel.Watch(ctx)
	if err != nil {
		t.Skipf("no rtnetlink subscriptions here: %v", err)
	}
	cancel()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-changes:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("the change channel was not closed after cancel")
		}
	}
}

func TestNetlinkKernelRouteToResolvesTheLink(t *testing.T) {
	route, ok, err := NetlinkKernel{}.RouteTo(probeV4)
	if err != nil {
		t.Fatalf("an unreachable destination must not be an error: %v", err)
	}
	if !ok {
		t.Skip("the test machine has no IPv4 default route")
	}
	if route.LinkIndex <= 0 {
		t.Fatalf("route without an interface: %+v", route)
	}
}
