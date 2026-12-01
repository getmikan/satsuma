package plan

// Direction selects the input or the output interface.
type Direction uint8

const (
	DirIn Direction = iota + 1
	DirOut
)

func (d Direction) String() string {
	if d == DirIn {
		return "iifname"
	}
	return "oifname"
}
