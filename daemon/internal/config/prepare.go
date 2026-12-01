package config

import (
	"fmt"
	"os"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// Permissions of the layout. run/ and citrus/ belong to the core's group so
// the Citrus process (uid 0, gid CoreGID) owns what it creates there.
const (
	modeRoot    os.FileMode = 0o700
	modeBin     os.FileMode = 0o700
	modeRun     os.FileMode = 0o750
	modeState   os.FileMode = 0o700
	modeProfile os.FileMode = 0o700
	modeCitrus  os.FileMode = 0o750
	modeLogs    os.FileMode = 0o750
	// ModePrivate is the mode of every state, secret and runtime file.
	ModePrivate os.FileMode = 0o600
)

const rootUID = 0

// ChownFunc changes the owner of a path; os.Chown in production.
type ChownFunc func(path string, uid, gid int) error

type layoutDir struct {
	path string
	mode os.FileMode
	gid  int
}

func (l Layout) dirs() []layoutDir {
	return []layoutDir{
		{l.Root, modeRoot, rootUID},
		{l.BinDir(), modeBin, rootUID},
		{l.RunDir(), modeRun, netengine.CoreGID},
		{l.StateDir(), modeState, rootUID},
		{l.ProfilesDir(), modeProfile, rootUID},
		{l.CitrusHome(), modeCitrus, netengine.CoreGID},
		{l.LogsDir(), modeLogs, rootUID},
	}
}

// EnsureLayout creates the directories of the layout and resets their modes
// and owners, so a tampered or half-installed tree is repaired on every start.
func EnsureLayout(l Layout, chown ChownFunc) error {
	for _, dir := range l.dirs() {
		if err := os.MkdirAll(dir.path, dir.mode); err != nil {
			return fmt.Errorf("create %s: %w", dir.path, err)
		}
		if err := os.Chmod(dir.path, dir.mode); err != nil {
			return fmt.Errorf("chmod %s: %w", dir.path, err)
		}
		if err := chown(dir.path, rootUID, dir.gid); err != nil {
			return fmt.Errorf("chown %s: %w", dir.path, err)
		}
	}
	return nil
}
