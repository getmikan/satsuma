package plan

// L4Proto matches the transport protocol, after IPv6 extension headers.
type L4Proto struct {
	Protos []Proto
}

func (L4Proto) isMatch() {}
