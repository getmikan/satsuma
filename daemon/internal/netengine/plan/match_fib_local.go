package plan

// FibDaddrLocal matches packets whose destination is an address of this
// host (fib daddr type local, -m addrtype --dst-type LOCAL).
type FibDaddrLocal struct{}

func (FibDaddrLocal) isMatch() {}
