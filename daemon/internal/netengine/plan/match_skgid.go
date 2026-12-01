package plan

// SkGID matches the primary gid of the local socket owner.
type SkGID struct {
	GID uint32
}

func (SkGID) isMatch() {}
