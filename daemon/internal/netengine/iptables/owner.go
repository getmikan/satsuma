package iptables

import "strings"

const (
	// ChainPrefix starts every chain Satsuma creates.
	ChainPrefix = "SATSUMA_"
	// GuardChainPrefix starts the Anti-Leak guard chains.
	GuardChainPrefix = ChainPrefix + "GUARD"
	// ProbeChainPrefix starts the throwaway chains of the runtime probe.
	ProbeChainPrefix = ChainPrefix + "PROBE_"
)

// Owner is the component a set of SATSUMA_* chains belongs to; applying or
// removing one owner's chains never touches another's.
type Owner uint8

const (
	OwnerProxy Owner = iota + 1
	OwnerGuard
)

func (o Owner) owns(chain string) bool {
	if !strings.HasPrefix(chain, ChainPrefix) {
		return false
	}
	guard := strings.HasPrefix(chain, GuardChainPrefix)
	switch o {
	case OwnerGuard:
		return guard
	case OwnerProxy:
		return !guard && !strings.HasPrefix(chain, ProbeChainPrefix)
	}
	return false
}

// tables are the iptables tables the owner's chains can live in, in the
// order they are restored.
func (o Owner) tables() []string {
	if o == OwnerGuard {
		return []string{tableFilter}
	}
	return []string{tableMangle, tableNAT, tableFilter}
}

// ChainName is the iptables chain of a plan chain.
func ChainName(planChain string) string { return ChainPrefix + strings.ToUpper(planChain) }
