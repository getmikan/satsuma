package plan

// Action decides what happens to a packet that matched a rule.
type Action interface {
	isAction()
}
