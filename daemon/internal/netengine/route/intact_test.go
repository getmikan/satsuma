package route

import (
	"context"
	"testing"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

func TestIntact(t *testing.T) {
	want := []plan.IPRule{dns4, dns6, data4, iif4}
	tests := []struct {
		name   string
		damage func(*fakeNetlink)
		intact bool
	}{
		{"untouched", func(*fakeNetlink) {}, true},
		{"rule deleted", func(nl *fakeNetlink) { nl.rules = nl.rules[1:] }, false},
		{"foreign rule at our priority", func(nl *fakeNetlink) {
			foreign := netlink.NewRule()
			foreign.Priority, foreign.Family, foreign.Table = 8002, unix.AF_INET, 99
			nl.rules = append(nl.rules, *foreign)
		}, false},
		{"route deleted", func(nl *fakeNetlink) { nl.routes = nl.routes[1:] }, false},
		{"stale route", func(nl *fakeNetlink) {
			nl.routes = append(nl.routes, netlink.Route{Family: unix.AF_INET6, Table: 2024, Type: unix.RTN_LOCAL})
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nl := &fakeNetlink{}
			r := NewPolicyRouter(nl)
			if err := r.Apply(context.Background(), want, routes); err != nil {
				t.Fatal(err)
			}
			tt.damage(nl)
			nl.ops = nil
			got, err := r.Intact(context.Background(), want, routes)
			if err != nil || got != tt.intact {
				t.Fatalf("Intact = %v, %v; want %v", got, err, tt.intact)
			}
			if len(nl.ops) != 0 {
				t.Fatalf("Intact wrote: %v", nl.ops)
			}
		})
	}
}
