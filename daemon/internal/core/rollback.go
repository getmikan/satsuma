package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/getmikan/satsuma/daemon/internal/config"
)

// binaryMode is the mode of the binaries in bin/.
const binaryMode os.FileMode = 0o700

// BinaryRollback restores the core binary Citrus backed up to
// bin/citrus-backup/ before it replaced itself, and restarts the core
// through the daemon.
type BinaryRollback struct {
	Layout config.Layout
	// RestartCore runs the core again (the actor's restart).
	RestartCore func(ctx context.Context) error
}

// Restore implements Rollback.
func (r BinaryRollback) Restore() error {
	return replaceFile(r.Layout.CitrusBackup(), r.Layout.CitrusBin(), binaryMode)
}

// Restart implements Rollback.
func (r BinaryRollback) Restart(ctx context.Context) error {
	return r.RestartCore(ctx)
}

// replaceFile copies src next to dst and renames it over dst, so dst is
// either the old or the complete new binary at any moment.
func replaceFile(src, dst string, mode os.FileMode) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open the backup: %w", err)
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+".rollback-*")
	if err != nil {
		return fmt.Errorf("create the restored binary: %w", err)
	}
	if err := copyInto(tmp, in, mode); err != nil {
		return errors.Join(err, removeFile(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), dst); err != nil {
		return errors.Join(fmt.Errorf("put the backup in place: %w", err), removeFile(tmp.Name()))
	}
	return nil
}

func copyInto(tmp *os.File, in io.Reader, mode os.FileMode) error {
	if _, err := io.Copy(tmp, in); err != nil {
		return errors.Join(fmt.Errorf("copy the backup: %w", err), tmp.Close())
	}
	if err := tmp.Chmod(mode); err != nil {
		return errors.Join(fmt.Errorf("chmod the restored binary: %w", err), tmp.Close())
	}
	if err := tmp.Sync(); err != nil {
		return errors.Join(fmt.Errorf("sync the restored binary: %w", err), tmp.Close())
	}
	return tmp.Close()
}
