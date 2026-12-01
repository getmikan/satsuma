package plan

// Redirect rewrites the destination to this host on Port (127.0.0.1 or ::1
// for locally generated packets).
type Redirect struct {
	Port uint16
}

func (Redirect) isAction() {}
