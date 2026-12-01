package plan

// SocketTransparent matches packets of an established transparent socket.
type SocketTransparent struct{}

func (SocketTransparent) isMatch() {}
