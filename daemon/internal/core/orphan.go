package core

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/config"
)

const (
	orphanPoll = 100 * time.Millisecond
	// deletedSuffix marks /proc/<pid>/exe of a binary replaced on disk, as
	// after a core upgrade.
	deletedSuffix = " (deleted)"
)

// orphanFinder recognises the Citrus process a previous daemon started: the
// pid file names it, and /proc must show our binary running our runtime
// config. Processes are never matched by name alone.
type orphanFinder struct {
	procRoot string
	pidFile  string
	binary   string
	config   string
}

func (f orphanFinder) find() (int, bool, error) {
	raw, err := os.ReadFile(f.pidFile)
	if errors.Is(err, os.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("read pid file: %w", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 1 {
		return 0, false, nil
	}
	return pid, f.isOurs(pid), nil
}

func (f orphanFinder) isOurs(pid int) bool {
	dir := filepath.Join(f.procRoot, strconv.Itoa(pid))
	exe, err := os.Readlink(filepath.Join(dir, "exe"))
	if err != nil || strings.TrimSuffix(exe, deletedSuffix) != f.binary {
		return false
	}
	cmdline, err := os.ReadFile(filepath.Join(dir, "cmdline"))
	if err != nil {
		return false
	}
	args := bytes.Split(bytes.TrimRight(cmdline, "\x00"), []byte{0})
	for i := 0; i+1 < len(args); i++ {
		if string(args[i]) == "-f" && string(args[i+1]) == f.config {
			return true
		}
	}
	return false
}

func (f orphanFinder) alive(pid int) bool {
	_, err := os.Stat(filepath.Join(f.procRoot, strconv.Itoa(pid)))
	return err == nil
}

// StopOrphan stops the Citrus process a previous daemon left running
// (SIGTERM, then SIGKILL after the grace period) and removes its pid file.
func (s *Supervisor) StopOrphan(ctx context.Context) error {
	finder := s.orphans
	pid, ours, err := finder.find()
	if err != nil || pid == 0 {
		return err
	}
	if ours {
		s.logger.Warn("stopping the citrus core of a previous daemon", "pid", pid)
		if err := s.killOrphan(ctx, finder, pid); err != nil {
			return err
		}
	}
	return removeFile(finder.pidFile)
}

func (s *Supervisor) killOrphan(ctx context.Context, finder orphanFinder, pid int) error {
	for _, step := range []struct {
		sig  syscall.Signal
		wait time.Duration
	}{{syscall.SIGTERM, s.stopGrace}, {syscall.SIGKILL, killWait}} {
		if err := syscall.Kill(pid, step.sig); err != nil {
			if errors.Is(err, syscall.ESRCH) {
				return nil
			}
			return fmt.Errorf("signal orphan %d: %w", pid, err)
		}
		if waitGone(ctx, finder, pid, step.wait) {
			return nil
		}
	}
	return fmt.Errorf("orphan citrus %d survived SIGKILL", pid)
}

func waitGone(ctx context.Context, finder orphanFinder, pid int, wait time.Duration) bool {
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	tick := time.NewTicker(orphanPoll)
	defer tick.Stop()
	for finder.alive(pid) {
		select {
		case <-ctx.Done():
			return false
		case <-deadline.C:
			return false
		case <-tick.C:
		}
	}
	return true
}

func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}

func newOrphanFinder(layout config.Layout) orphanFinder {
	return orphanFinder{
		procRoot: "/proc",
		pidFile:  layout.CitrusPIDFile(),
		binary:   layout.CitrusBin(),
		config:   layout.RuntimeConfig(),
	}
}
