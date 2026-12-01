package plan

// Standard netfilter priorities of the base chains.
const (
	PriorityMangle int32 = -150
	PriorityDstNAT int32 = -100
	PriorityFilter int32 = 0
)

// Chain is a base chain (Hook set, policy accept) or a regular chain that
// base chains of the same table jump to.
type Chain struct {
	Name     string
	Hook     Hook
	Type     ChainType
	Priority int32
	Rules    []Rule
}

// Base reports whether the chain is attached to a hook.
func (c Chain) Base() bool { return c.Hook != HookNone }
