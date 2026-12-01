package plan

// ChainType is the nftables chain type of a base chain.
type ChainType uint8

const (
	ChainFilter ChainType = iota
	// ChainRoute re-routes locally generated packets whose mark changed.
	ChainRoute
	ChainNAT
)

func (t ChainType) String() string {
	switch t {
	case ChainRoute:
		return "route"
	case ChainNAT:
		return "nat"
	}
	return "filter"
}
