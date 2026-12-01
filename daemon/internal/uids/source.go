package uids

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const (
	DefaultPackagesList = "/data/system/packages.list"
	DefaultUserDE       = "/data/user_de"

	// packages.list of a device with a few thousand apps is well under 2 MiB.
	maxPackagesListBytes = 16 << 20
)

// Source locates the files a Snapshot is built from. An empty field means the
// device default.
type Source struct {
	PackagesList string
	UserDE       string
}

func (s Source) withDefaults() Source {
	if s.PackagesList == "" {
		s.PackagesList = DefaultPackagesList
	}
	if s.UserDE == "" {
		s.UserDE = DefaultUserDE
	}
	return s
}

// Load reads packages.list and the per-user DE directories. A package counts
// as installed for user u when /data/user_de/<u>/<package> exists.
func (s Source) Load() (*Snapshot, error) {
	s = s.withDefaults()
	pkgs, skipped, err := s.readPackages()
	if err != nil {
		return nil, err
	}
	users, err := listUsers(s.UserDE)
	if err != nil {
		return nil, err
	}
	snap := newSnapshot(pkgs, users, skipped)
	for _, user := range users {
		dirs, err := userPackageDirs(s.UserDE, user)
		if err != nil {
			return nil, err
		}
		snap.markInstalled(user, dirs)
	}
	return snap, nil
}

func (s Source) readPackages() ([]Package, int, error) {
	f, err := os.Open(s.PackagesList)
	if err != nil {
		return nil, 0, fmt.Errorf("open packages.list: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("stat packages.list: %w", err)
	}
	if info.Size() > maxPackagesListBytes {
		return nil, 0, fmt.Errorf("packages.list is %d bytes, more than %d", info.Size(), maxPackagesListBytes)
	}
	return parsePackages(io.LimitReader(f, maxPackagesListBytes))
}

// listUsers returns the numeric subdirectories of user_de, ascending.
func listUsers(userDE string) ([]uint32, error) {
	entries, err := os.ReadDir(userDE)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	var users []uint32
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id, err := strconv.ParseUint(e.Name(), 10, 32)
		if err != nil || id > netengine.MaxUserID {
			continue
		}
		users = append(users, uint32(id))
	}
	slices.Sort(users)
	return users, nil
}

func userPackageDirs(userDE string, user uint32) (map[string]bool, error) {
	dir := filepath.Join(userDE, strconv.FormatUint(uint64(user), 10))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list packages of user %d: %w", user, err)
	}
	names := make(map[string]bool, len(entries))
	for _, e := range entries {
		names[e.Name()] = true
	}
	return names, nil
}
