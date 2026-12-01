package plan

// Reject drops the packet and answers with an error the sender sees at once
// (ECONNREFUSED, EACCES or EPERM for local sockets).
type Reject struct {
	With RejectKind
}

func (Reject) isAction() {}
