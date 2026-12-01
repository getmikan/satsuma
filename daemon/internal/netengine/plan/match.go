package plan

// Match is one condition of a rule. The concrete types are the closed set
// both backends know how to render.
type Match interface {
	isMatch()
}
