package nft

import (
	"testing"

	"github.com/google/nftables"
)

func TestSameElementsIgnoresOrder(t *testing.T) {
	a := []nftables.SetElement{{Key: []byte{10, 0, 0, 1}}, {Key: []byte{10, 0, 0, 2}, IntervalEnd: true}}
	reversed := []nftables.SetElement{a[1], a[0]}
	if !sameElements(a, reversed) {
		t.Fatal("the dump order changed the result")
	}
	flagLost := []nftables.SetElement{{Key: []byte{10, 0, 0, 1}}, {Key: []byte{10, 0, 0, 2}}}
	if sameElements(a, flagLost) {
		t.Fatal("an interval end must not match a start")
	}
	if sameElements(a, a[:1]) {
		t.Fatal("a missing element must not match")
	}
}
