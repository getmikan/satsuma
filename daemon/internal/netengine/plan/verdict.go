package plan

// Verdict is an action without arguments.
type Verdict uint8

const (
	// Accept ends the evaluation of the Satsuma base chain; the packet goes on
	// to the other tables at the hook. It is only valid in base chains.
	Accept Verdict = iota + 1
	// Return goes back to the calling chain, or ends a base chain.
	Return
	Drop
)

func (Verdict) isAction() {}

func (v Verdict) String() string {
	switch v {
	case Accept:
		return "accept"
	case Return:
		return "return"
	case Drop:
		return "drop"
	}
	return "invalid"
}
