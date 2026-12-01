package iptables

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/netengine/plan"
)

func guardTable(t *testing.T) plan.Table {
	t.Helper()
	p, err := plan.Guard(netengine.GuardState{
		Enabled:           true,
		LockedUIDs:        []uint32{10123, 10245},
		HomeOKUIDs:        []uint32{10245},
		TrustedHomeIfaces: []string{"wlan0"},
	}, netengine.BackendIptables)
	if err != nil {
		t.Fatalf("Guard: %v", err)
	}
	return p.Table
}

func proxyTable(t *testing.T, mode netengine.Mode) plan.Table {
	t.Helper()
	p, err := plan.Proxy(netengine.DesiredState{
		Mode:  mode,
		Scope: netengine.ProxyScope{Kind: netengine.ScopeAllApps, Users: []uint32{0}},
		DNS:   netengine.DNSPlane{Enabled: true},
	}, netengine.Capabilities{IptablesRestore: true, XtTProxy: true, TunDevice: true}, netengine.BackendIptables)
	if err != nil {
		t.Fatalf("Proxy: %v", err)
	}
	return p.Table
}

func TestApplyTableRunsSaveThenRestorePerFamily(t *testing.T) {
	run := &fakeRunner{saves: map[string]string{testBins.Save4: emptySave, testBins.Save6: emptySave}}
	b := newTestBackend(run)
	if err := b.ApplyTable(context.Background(), guardTable(t), OwnerGuard, true); err != nil {
		t.Fatalf("ApplyTable: %v", err)
	}
	var got []string
	for _, c := range run.calls {
		got = append(got, c.String())
	}
	want := []string{
		"/system/bin/iptables-save ",
		"/system/bin/iptables-restore --noflush -w 5",
		"/system/bin/ip6tables-save ",
		"/system/bin/ip6tables-restore --noflush -w 5",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("commands (-want +got):\n%s", diff)
	}
	script := run.calls[1].stdin
	for _, line := range []string{
		"*filter", ":SATSUMA_GUARD - [0:0]", ":SATSUMA_GUARD_LOCKED - [0:0]",
		"-A SATSUMA_GUARD -m owner --uid-owner 10123 -j SATSUMA_GUARD_LOCKED",
		"-A SATSUMA_GUARD_LOCKED -o wlan0 -m owner --uid-owner 10245 -j RETURN",
		"-A SATSUMA_GUARD_LOCKED -j REJECT --reject-with icmp-admin-prohibited",
		"-I OUTPUT 1 -j SATSUMA_GUARD", "COMMIT",
	} {
		if !strings.Contains(script, line+"\n") {
			t.Errorf("script lacks %q:\n%s", line, script)
		}
	}
	if !strings.Contains(run.calls[3].stdin, "--reject-with icmp6-adm-prohibited") {
		t.Errorf("ip6tables script rejects with an IPv4 type:\n%s", run.calls[3].stdin)
	}
}

func TestApplyTableKeepsExistingJump(t *testing.T) {
	applied := strings.Replace(emptySave, ":fw_OUTPUT - [0:0]\n",
		":fw_OUTPUT - [0:0]\n:SATSUMA_GUARD - [0:0]\n:SATSUMA_GUARD_LOCKED - [0:0]\n-A OUTPUT -j SATSUMA_GUARD\n"+
			"-A SATSUMA_GUARD -m owner --uid-owner 10999 -j SATSUMA_GUARD_LOCKED\n", 1)
	run := &fakeRunner{saves: map[string]string{testBins.Save4: applied}}
	if err := newTestBackend(run).ApplyTable(context.Background(), guardTable(t), OwnerGuard, false); err != nil {
		t.Fatalf("ApplyTable: %v", err)
	}
	script := run.restores()[0].stdin
	if strings.Contains(script, "-I OUTPUT") || strings.Contains(script, "-D OUTPUT") {
		t.Fatalf("a repeated apply touched the jump:\n%s", script)
	}
	if !strings.Contains(script, ":SATSUMA_GUARD - [0:0]\n") || strings.Contains(script, "10999") {
		t.Fatalf("the chain is not regenerated:\n%s", script)
	}
}

func TestApplyTableRepairsJumps(t *testing.T) {
	broken := strings.Replace(emptySave, ":fw_OUTPUT - [0:0]\n",
		":fw_OUTPUT - [0:0]\n:SATSUMA_GUARD - [0:0]\n:SATSUMA_GUARD_LOCKED - [0:0]\n"+
			"-A OUTPUT -j SATSUMA_GUARD\n-A OUTPUT -j SATSUMA_GUARD\n-A OUTPUT -p tcp -j SATSUMA_GUARD_LOCKED\n", 1)
	run := &fakeRunner{saves: map[string]string{testBins.Save4: broken}}
	if err := newTestBackend(run).ApplyTable(context.Background(), guardTable(t), OwnerGuard, false); err != nil {
		t.Fatalf("ApplyTable: %v", err)
	}
	script := run.restores()[0].stdin
	for _, line := range []string{"-D OUTPUT -j SATSUMA_GUARD\n", "-D OUTPUT -p tcp -j SATSUMA_GUARD_LOCKED\n"} {
		if strings.Count(script, line) != 1 {
			t.Errorf("want one %q in:\n%s", line, script)
		}
	}
	if strings.Contains(script, "-I OUTPUT") {
		t.Errorf("a valid jump was left, none must be added:\n%s", script)
	}
}

func TestApplyTableRemovesStaleChains(t *testing.T) {
	tproxyState := strings.Replace(emptySave, ":POSTROUTING ACCEPT [0:0]\nCOMMIT\n*nat",
		":POSTROUTING ACCEPT [0:0]\n:SATSUMA_PRE_TPROXY - [0:0]\n:SATSUMA_ROUTE_OUT - [0:0]\n"+
			"-A PREROUTING -j SATSUMA_PRE_TPROXY\n-A OUTPUT -j SATSUMA_ROUTE_OUT\n"+
			"-A SATSUMA_PRE_TPROXY -m mark --mark 0x2000000/0x2000000 -j RETURN\nCOMMIT\n*nat", 1)
	tproxyState = strings.Replace(tproxyState, ":fw_OUTPUT - [0:0]\n", ":fw_OUTPUT - [0:0]\n:SATSUMA_GUARD - [0:0]\n-A OUTPUT -j SATSUMA_GUARD\n", 1)
	run := &fakeRunner{saves: map[string]string{testBins.Save4: tproxyState}}
	if err := newTestBackend(run).ApplyTable(context.Background(), proxyTable(t, netengine.ModeRedirect), OwnerProxy, false); err != nil {
		t.Fatalf("ApplyTable: %v", err)
	}
	script := run.restores()[0].stdin
	for _, line := range []string{
		"-D PREROUTING -j SATSUMA_PRE_TPROXY", "-F SATSUMA_PRE_TPROXY", "-X SATSUMA_PRE_TPROXY",
		":SATSUMA_ROUTE_OUT - [0:0]",
		fmt.Sprintf("-A SATSUMA_NAT_OUT -p tcp -m owner --uid-owner 10000-99999 -j REDIRECT --to-ports %d", netengine.RedirPort),
	} {
		if !strings.Contains(script, line+"\n") {
			t.Errorf("script lacks %q:\n%s", line, script)
		}
	}
	if strings.Contains(script, "SATSUMA_GUARD") || strings.Contains(script, "-D OUTPUT -j SATSUMA_ROUTE_OUT") {
		t.Errorf("the proxy touched the guard or its own valid jump:\n%s", script)
	}
	if !(strings.Index(script, "-F SATSUMA_PRE_TPROXY") < strings.Index(script, "-X SATSUMA_PRE_TPROXY")) {
		t.Errorf("chain deleted before it was flushed:\n%s", script)
	}
}

func TestRemoveChains(t *testing.T) {
	withGuard := strings.Replace(emptySave, ":fw_OUTPUT - [0:0]\n",
		":fw_OUTPUT - [0:0]\n:SATSUMA_GUARD - [0:0]\n:SATSUMA_GUARD_LOCKED - [0:0]\n:SATSUMA_FILTER_OUT - [0:0]\n"+
			"-A OUTPUT -j SATSUMA_GUARD\n-A OUTPUT -j SATSUMA_FILTER_OUT\n-A SATSUMA_GUARD -m owner --uid-owner 10123 -j SATSUMA_GUARD_LOCKED\n", 1)
	run := &fakeRunner{saves: map[string]string{testBins.Save4: withGuard, testBins.Save6: emptySave}}
	if err := newTestBackend(run).RemoveChains(context.Background(), OwnerGuard, true); err != nil {
		t.Fatalf("RemoveChains: %v", err)
	}
	restores := run.restores()
	if len(restores) != 1 {
		t.Fatalf("restores = %v, want only IPv4 (IPv6 has nothing)", restores)
	}
	want := "*filter\n-D OUTPUT -j SATSUMA_GUARD\n-F SATSUMA_GUARD\n-F SATSUMA_GUARD_LOCKED\n-X SATSUMA_GUARD\n-X SATSUMA_GUARD_LOCKED\nCOMMIT\n"
	if diff := cmp.Diff(want, restores[0].stdin); diff != "" {
		t.Fatalf("script (-want +got):\n%s", diff)
	}
}

func TestResidueAndCounters(t *testing.T) {
	saved := strings.Replace(emptySave, ":fw_OUTPUT - [0:0]\n-A OUTPUT -j fw_OUTPUT\n",
		":fw_OUTPUT - [0:0]\n:SATSUMA_GUARD - [0:0]\n:SATSUMA_GUARD_LOCKED - [0:0]\n"+
			"[0:0] -A OUTPUT -j fw_OUTPUT\n[12:720] -A OUTPUT -j SATSUMA_GUARD\n"+
			"[7:7] -A fw_OUTPUT -j REJECT --reject-with icmp-port-unreachable\n"+
			"[1:60] -A SATSUMA_GUARD -p tcp -m tcp --dport 853 -j REJECT --reject-with tcp-reset\n"+
			"[3:180] -A SATSUMA_GUARD_LOCKED -p tcp -j REJECT --reject-with tcp-reset\n"+
			"[2:96] -A SATSUMA_GUARD_LOCKED -j REJECT --reject-with icmp-admin-prohibited\n"+
			"[9:999] -A SATSUMA_GUARD_LOCKED -o lo -j RETURN\n", 1)
	run := &fakeRunner{saves: map[string]string{testBins.Save4: saved}}
	b := newTestBackend(run)
	residue, err := b.Residue(context.Background(), OwnerGuard, false)
	if err != nil {
		t.Fatalf("Residue: %v", err)
	}
	want := []string{
		"iptables filter chain SATSUMA_GUARD",
		"iptables filter chain SATSUMA_GUARD_LOCKED",
		"iptables filter rule -A OUTPUT -j SATSUMA_GUARD",
	}
	if diff := cmp.Diff(want, residue); diff != "" {
		t.Fatalf("residue (-want +got):\n%s", diff)
	}
	// Every REJECT of the guard's chains counts, the DoT one in the base chain
	// too; netd's own rejects do not.
	packets, bytes, err := b.RejectCounters(context.Background(), OwnerGuard, false)
	if err != nil || packets != 6 || bytes != 336 {
		t.Fatalf("counters = %d/%d, %v; want 6/336", packets, bytes, err)
	}
	if got := run.calls[len(run.calls)-1].args; !cmp.Equal(got, []string{"-c"}) {
		t.Fatalf("counters read with %v, want -c", got)
	}
	proxyResidue, err := b.Residue(context.Background(), OwnerProxy, false)
	if err != nil || len(proxyResidue) != 0 {
		t.Fatalf("proxy residue = %v, %v", proxyResidue, err)
	}
}

func TestBackendErrors(t *testing.T) {
	boom := errors.New("exit status 1")
	run := &fakeRunner{
		saves: map[string]string{testBins.Save4: emptySave},
		fail:  map[string]error{testBins.Restore4: boom},
	}
	err := newTestBackend(run).ApplyTable(context.Background(), guardTable(t), OwnerGuard, false)
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want the restore failure", err)
	}
	run = &fakeRunner{saves: map[string]string{testBins.Save4: "garbage before a table\n"}}
	if err := newTestBackend(run).ApplyTable(context.Background(), guardTable(t), OwnerGuard, false); err == nil {
		t.Fatal("unparsable iptables-save accepted")
	}
	if len(run.restores()) != 0 {
		t.Fatal("restored without knowing the current state")
	}
}
