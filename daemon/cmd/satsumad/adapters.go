package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/actor"
	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/core"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
	"github.com/getmikan/satsuma/daemon/internal/uids"
)

// maxPackagesListBytes bounds the read of packages.list; a device with a few
// thousand apps has well under 2 MiB.
const maxPackagesListBytes = 16 << 20

// packageSource adapts uids.Source to the actor.
type packageSource struct {
	source uids.Source
}

// Load reads the installed packages for apps.list and the app id of every
// package for the uids.
func (p packageSource) Load() (actor.Packages, error) {
	snap, err := p.source.Load()
	if err != nil {
		return nil, err
	}
	appIDs, err := readAppIDs(p.source.PackagesList)
	if err != nil {
		return nil, err
	}
	return installedPackages{snap: snap, appIDs: appIDs}, nil
}

func readAppIDs(path string) (map[string]uint32, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open packages.list: %w", err)
	}
	defer f.Close()
	packages, err := uids.ParsePackagesList(io.LimitReader(f, maxPackagesListBytes))
	if err != nil {
		return nil, fmt.Errorf("parse packages.list: %w", err)
	}
	appIDs := make(map[string]uint32, len(packages))
	for _, pkg := range packages {
		appIDs[pkg.Name] = pkg.AppID
	}
	return appIDs, nil
}

// Version changes whenever PackageManager rewrites packages.list or a user,
// or a user's data directory of an app, comes or goes.
func (p packageSource) Version() (string, error) {
	var version strings.Builder
	if err := appendStamp(&version, p.source.PackagesList); err != nil {
		return "", err
	}
	if err := appendStamp(&version, p.source.UserDE); err != nil {
		return "", err
	}
	users, err := os.ReadDir(p.source.UserDE)
	if err != nil {
		return "", fmt.Errorf("list users: %w", err)
	}
	for _, user := range users {
		if err := appendStamp(&version, filepath.Join(p.source.UserDE, user.Name())); err != nil {
			return "", err
		}
	}
	return version.String(), nil
}

// appendStamp adds the modification time and size of path to version.
func appendStamp(version *strings.Builder, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	fmt.Fprintf(version, "%s:%d/%d;", filepath.Base(path), info.ModTime().UnixNano(), info.Size())
	return nil
}

type installedPackages struct {
	snap   *uids.Snapshot
	appIDs map[string]uint32
}

// UID resolves pkg in userID from packages.list alone: an app has the same
// app id in every user, and locking a uid that runs no process is harmless,
// while waiting for the app's data directory (made only when a stopped work
// profile starts) would leave the app unlocked.
func (p installedPackages) UID(pkg string, userID uint32) (uint32, bool) {
	appID, ok := p.appIDs[pkg]
	if !ok || userID > netengine.MaxUserID {
		return 0, false
	}
	return netengine.UID(userID, appID), true
}

func (p installedPackages) Users() []uint32 { return p.snap.Users() }

func (p installedPackages) List() apiv1.PackageList {
	installed := p.snap.Installed()
	out := make(apiv1.List[apiv1.InstalledPackage], 0, len(installed))
	for _, pkg := range installed {
		users := make(apiv1.List[int], 0, len(pkg.Users))
		for _, u := range pkg.Users {
			users = append(users, int(u))
		}
		out = append(out, apiv1.InstalledPackage{Package: pkg.Name, AppID: int(pkg.AppID), Users: users, System: pkg.System})
	}
	return apiv1.PackageList{Packages: out}
}

// citrusSupervisor adapts core.Supervisor to the actor: Start returns the
// interface, never a typed nil.
type citrusSupervisor struct {
	*core.Supervisor
}

func (c citrusSupervisor) Start(ctx context.Context) (actor.Instance, error) {
	inst, err := c.Supervisor.Start(ctx)
	if err != nil {
		return nil, err
	}
	return inst, nil
}
