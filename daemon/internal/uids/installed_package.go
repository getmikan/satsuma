package uids

// InstalledPackage is a package with the users it is installed for.
type InstalledPackage struct {
	Name  string
	AppID uint32
	// Users is ascending and never empty.
	Users  []uint32
	System bool
}
