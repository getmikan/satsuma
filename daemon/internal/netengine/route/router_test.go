package route

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

var (
	dns4  = plan.IPRule{Priority: 7998, Family: plan.FamilyIPv4, Mark: 0x2000000, Mask: 0x2000000, Table: 2025}
	dns6  = plan.IPRule{Priority: 7998, Family: plan.FamilyIPv6, Mark: 0x2000000, Mask: 0x2000000, Table: 2025}
	data4 = plan.IPRule{Priority: 7999, Family: plan.FamilyIPv4, Mark: 0x1000000, Mask: 0x1000000, Table: 2024}
	iif4  = plan.IPRule{Priority: 8000, Family: plan.FamilyIPv4, IIF: "wlan1", Goto: 9010}
	cidr4 = plan.IPRule{Priority: 8002, Family: plan.FamilyIPv4, Dst: netip.MustParsePrefix("192.168.43.0/24"), Goto: 9010}

	routes = []plan.LocalRoute{{Family: plan.FamilyIPv4, Table: 2025}, {Family: plan.FamilyIPv6, Table: 2025}, {Family: plan.FamilyIPv4, Table: 2024}}
)

func priorities(rules []netlink.Rule) []int {
	var out []int
	for _, r := range rules {
		out = append(out, r.Priority)
	}
	slices.Sort(out)
	return out
}

func TestApplyIsIdempotent(t *testing.T) {
	nl := &fakeNetlink{}
	r := NewPolicyRouter(nl)
	want := []plan.IPRule{dns4, dns6, data4, iif4, cidr4}
	if err := r.Apply(context.Background(), want, routes); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if diff := cmp.Diff([]int{7998, 7998, 7999, 8000, 8002}, priorities(nl.rules)); diff != "" {
		t.Fatalf("rules (-want +got):\n%s", diff)
	}
	if len(nl.routes) != 3 {
		t.Fatalf("routes = %+v", nl.routes)
	}
	for _, rt := range nl.routes {
		if rt.Type != unix.RTN_LOCAL || rt.LinkIndex != loIndex || rt.Dst == nil {
			t.Fatalf("route is not local default dev lo: %+v", rt)
		}
	}
	nl.ops = nil
	if err := r.Apply(context.Background(), want, routes); err != nil {
		t.Fatalf("second Apply: %v", err)
	}
	for _, op := range nl.ops {
		if op != "route replace 2025" && op != "route replace 2024" {
			t.Fatalf("second Apply changed something: %v", nl.ops)
		}
	}
}

func TestApplyAddsBeforeDeleting(t *testing.T) {
	nl := &fakeNetlink{}
	r := NewPolicyRouter(nl)
	if err := r.Apply(context.Background(), []plan.IPRule{dns4, iif4}, routes); err != nil {
		t.Fatal(err)
	}
	nl.ops = nil
	iifNew := iif4
	iifNew.IIF = "ap0"
	if err := r.Apply(context.Background(), []plan.IPRule{dns4, iifNew}, routes[:2]); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := []string{"route replace 2025", "route replace 2025", "rule add 8000", "rule del 8000", "route del 2024"}
	if diff := cmp.Diff(want, nl.ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	if len(nl.rules) != 2 || nl.rules[1].IifName != "ap0" {
		t.Fatalf("rules = %+v", nl.rules)
	}
}

func TestApplyRemovesForeignAndDuplicateRules(t *testing.T) {
	foreign := netlink.NewRule()
	foreign.Priority, foreign.Family, foreign.Table = 7998, unix.AF_INET, 42
	singTun := netlink.NewRule()
	singTun.Priority, singTun.Family, singTun.Table = 9010, unix.AF_INET, 2022
	nl := &fakeNetlink{rules: []netlink.Rule{*foreign, *singTun, *netlinkRule(data4), *netlinkRule(data4)}}
	if err := NewPolicyRouter(nl).Apply(context.Background(), []plan.IPRule{data4}, nil); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if diff := cmp.Diff([]int{7999, 9010}, priorities(nl.rules)); diff != "" {
		t.Fatalf("rules (-want +got):\n%s", diff)
	}
}

func TestApplyRemovesStaleRoutesOnlyInOurTables(t *testing.T) {
	stale := netlink.Route{Family: unix.AF_INET, Table: 2024, Type: unix.RTN_UNICAST, LinkIndex: 5}
	main := netlink.Route{Family: unix.AF_INET, Table: 254, Type: unix.RTN_UNICAST, LinkIndex: 5}
	nl := &fakeNetlink{routes: []netlink.Route{stale, main}}
	if err := NewPolicyRouter(nl).Apply(context.Background(), nil, nil); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(nl.routes) != 1 || nl.routes[0].Table != 254 {
		t.Fatalf("routes = %+v", nl.routes)
	}
}

func TestTeardownRemovesRulesBeforeRoutes(t *testing.T) {
	nl := &fakeNetlink{}
	r := NewPolicyRouter(nl)
	if err := r.Apply(context.Background(), []plan.IPRule{dns4, data4}, routes); err != nil {
		t.Fatal(err)
	}
	nl.ops = nil
	if err := r.Teardown(context.Background()); err != nil {
		t.Fatalf("Teardown: %v", err)
	}
	want := []string{"rule del 7998", "rule del 7999", "route del 2024", "route del 2025", "route del 2025"}
	if diff := cmp.Diff(want, nl.ops); diff != "" {
		t.Fatalf("operations (-want +got):\n%s", diff)
	}
	residue, err := r.Residue()
	if err != nil || len(residue) != 0 {
		t.Fatalf("residue = %v, %v", residue, err)
	}
}

func TestApplyWithoutIPv6(t *testing.T) {
	nl := &fakeNetlink{noIPv6: true}
	if err := NewPolicyRouter(nl).Apply(context.Background(), []plan.IPRule{dns4}, routes[:1]); err != nil {
		t.Fatalf("Apply: %v", err)
	}
}

func TestApplyStopsOnErrorAndCancel(t *testing.T) {
	boom := errors.New("netlink: operation not permitted")
	nl := &fakeNetlink{failAdd: boom}
	if err := NewPolicyRouter(nl).Apply(context.Background(), []plan.IPRule{dns4}, nil); !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := NewPolicyRouter(&fakeNetlink{}).Apply(ctx, []plan.IPRule{dns4}, routes); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestResidueAndDescribe(t *testing.T) {
	nl := &fakeNetlink{}
	r := NewPolicyRouter(nl)
	if err := r.Apply(context.Background(), []plan.IPRule{dns4, iif4, cidr4}, routes[:1]); err != nil {
		t.Fatal(err)
	}
	residue, err := r.Residue()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"ip -4 rule 7998: fwmark 0x2000000/0x2000000 lookup 2025",
		"ip -4 rule 8000: iif wlan1 goto 9010",
		"ip -4 rule 8002: to 192.168.43.0/24 goto 9010",
		"ip -4 route table 2025: local default ifindex 1",
	}
	if diff := cmp.Diff(want, residue); diff != "" {
		t.Fatalf("residue (-want +got):\n%s", diff)
	}
	text, err := r.Describe()
	if err != nil || len(text) == 0 {
		t.Fatalf("Describe = %q, %v", text, err)
	}
}
