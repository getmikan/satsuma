package plan

// RejectKind is the error a Reject answers with.
type RejectKind uint8

const (
	// RejectPortUnreachable is ICMP(v6) port unreachable.
	RejectPortUnreachable RejectKind = iota
	// RejectTCPReset answers TCP with a reset; the rule must match TCP.
	RejectTCPReset
	// RejectAdminProhibited is ICMP(v6) administratively prohibited.
	RejectAdminProhibited
)
