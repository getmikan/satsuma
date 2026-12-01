package plan

// Hook is the netfilter hook a base chain is attached to.
type Hook uint8

const (
	// HookNone marks a regular chain, reached only through Jump.
	HookNone Hook = iota
	HookPrerouting
	HookInput
	HookOutput
)

func (h Hook) String() string {
	switch h {
	case HookPrerouting:
		return "prerouting"
	case HookInput:
		return "input"
	case HookOutput:
		return "output"
	}
	return "none"
}
