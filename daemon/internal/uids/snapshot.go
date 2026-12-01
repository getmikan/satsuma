package uids

import (
	"slices"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Snapshot is an immutable view of the installed packages at Load time.
type Snapshot struct {
	users    []uint32
	packages map[string]Package
	// installed maps a package name to its users, ascending.
	installed map[string][]uint32
	skipped   int
}

func newSnapshot(pkgs []Package, users []uint32, skipped int) *Snapshot {
	byName := make(map[string]Package, len(pkgs))
	for _, p := range pkgs {
		byName[p.Name] = p
	}
	return &Snapshot{
		users:     users,
		packages:  byName,
		installed: make(map[string][]uint32),
		skipped:   skipped,
	}
}

// markInstalled records user for every listed package with a DE directory.
// Users are added in ascending order, so the per-package lists stay sorted.
func (s *Snapshot) markInstalled(user uint32, dirs map[string]bool) {
	for name := range s.packages {
		if dirs[name] {
			s.installed[name] = append(s.installed[name], user)
		}
	}
}

// UID returns the full uid of pkg in userID; false when the package is not
// installed for that user.
func (s *Snapshot) UID(pkg string, userID uint32) (uint32, bool) {
	p, ok := s.packages[pkg]
	if !ok {
		return 0, false
	}
	if _, found := slices.BinarySearch(s.installed[pkg], userID); !found {
		return 0, false
	}
	return netengine.UID(userID, p.AppID), true
}

// Users returns the Android users on the device, ascending.
func (s *Snapshot) Users() []uint32 { return slices.Clone(s.users) }

// Installed returns every package installed for at least one user, sorted by
// name.
func (s *Snapshot) Installed() []InstalledPackage {
	out := make([]InstalledPackage, 0, len(s.installed))
	for name, users := range s.installed {
		p := s.packages[name]
		out = append(out, InstalledPackage{
			Name:   name,
			AppID:  p.AppID,
			Users:  slices.Clone(users),
			System: p.System,
		})
	}
	slices.SortFunc(out, func(a, b InstalledPackage) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// SkippedLines is the number of malformed or duplicate packages.list lines
// that were ignored.
func (s *Snapshot) SkippedLines() int { return s.skipped }
