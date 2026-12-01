package plan

import (
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// TestProxyListenersIsTheInputFilterAlone: before the core starts only the
// INPUT filter of the listener ports goes in, exactly as the whole table has
// it, so replacing one table with the other never opens the ports (SAT-010).
func TestProxyListenersIsTheInputFilterAlone(t *testing.T) {
	for _, backend := range []netengine.BackendKind{netengine.BackendNftables, netengine.BackendIptables} {
		s := baseState(netengine.ModeTProxy)
		s.Hotspot.Policy = netengine.HotspotProxy
		listeners, err := ProxyListeners(s, capsFull, backend)
		if err != nil {
			t.Fatalf("%s: ProxyListeners: %v", backend, err)
		}
		if len(listeners.Rules) != 0 || len(listeners.Routes) != 0 {
			t.Fatalf("%s: policy routing before the core runs: %+v %+v", backend, listeners.Rules, listeners.Routes)
		}
		chains := listeners.Table.Chains
		if len(chains) != 1 || chains[0].Name != ChainFilterIn {
			t.Fatalf("%s: chains %+v", backend, chains)
		}
		full, err := Proxy(s, capsFull, backend)
		if err != nil {
			t.Fatalf("%s: Proxy: %v", backend, err)
		}
		want, ok := chainNamed(full.Table, ChainFilterIn)
		if !ok {
			t.Fatalf("%s: the whole table has no input filter", backend)
		}
		if diff := cmp.Diff(want, chains[0]); diff != "" {
			t.Fatalf("%s: the filters differ (-whole +prepared):\n%s", backend, diff)
		}
		if !reflect.DeepEqual(full.Table.Sets, listeners.Table.Sets) {
			t.Fatalf("%s: the sets differ:\nwhole    %+v\nprepared %+v", backend, full.Table.Sets, listeners.Table.Sets)
		}
	}
}

func chainNamed(t Table, name string) (Chain, bool) {
	for _, c := range t.Chains {
		if c.Name == name {
			return c, true
		}
	}
	return Chain{}, false
}
