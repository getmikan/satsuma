package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/getmikan/satsuma/daemon/internal/config"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const (
	// daemonUmask keeps everything the daemon creates private unless it
	// sets the mode itself.
	daemonUmask = 0o077
	lockMode    = 0o600
	// ipcShutdownTimeout bounds the wait for running requests at exit.
	ipcShutdownTimeout = 5 * time.Second
)

// cmdRun runs the daemon until SIGTERM or SIGINT. On exit the core is
// stopped and the proxy rules are removed; the guard stays.
func cmdRun(args []string, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: satsumad run")
		return exitUsage
	}
	if os.Geteuid() != 0 {
		fmt.Fprintln(stderr, "satsumad run: must run as root")
		return exitFailure
	}
	unix.Umask(daemonUmask)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	d, err := startDaemon(ctx)
	if err != nil {
		fmt.Fprintln(stderr, "satsumad run:", err)
		return exitFailure
	}
	if err := d.wait(ctx); err != nil {
		fmt.Fprintln(stderr, "satsumad run:", err)
		return exitFailure
	}
	return exitOK
}

// prepareHost creates the layout, takes the single-instance lock and drops
// the daemon's groups to DaemonGID (uid stays 0). The lock file stays open
// for the life of the daemon.
func prepareHost() (*os.File, error) {
	if err := config.EnsureLayout(layout, os.Chown); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(layout.LockFile(), os.O_RDWR|os.O_CREATE, lockMode)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		closeErr := lock.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, errors.Join(errors.New("another satsumad is already running"), closeErr)
		}
		return nil, errors.Join(fmt.Errorf("lock %s: %w", layout.LockFile(), err), closeErr)
	}
	if err := recordPID(lock); err != nil {
		return nil, errors.Join(err, lock.Close())
	}
	if err := dropGroups(); err != nil {
		return nil, errors.Join(err, lock.Close())
	}
	return lock, nil
}

// recordPID writes the daemon's pid into the lock file it holds: uninstall.sh
// stops exactly this process (checking /proc/<pid>/exe) instead of matching
// processes by name.
func recordPID(lock *os.File) error {
	if err := lock.Truncate(0); err != nil {
		return fmt.Errorf("truncate lock file: %w", err)
	}
	if _, err := lock.WriteAt([]byte(strconv.Itoa(os.Getpid())+"\n"), 0); err != nil {
		return fmt.Errorf("write pid: %w", err)
	}
	return nil
}

// dropGroups makes DaemonGID the only group of every thread: the engine's
// self-bypass matches uid 0 with CoreGID, so the daemon's own sockets stay
// under the rules like any root process.
func dropGroups() error {
	if err := syscall.Setgroups([]int{netengine.DaemonGID}); err != nil {
		return fmt.Errorf("setgroups: %w", err)
	}
	if err := syscall.Setresgid(netengine.DaemonGID, netengine.DaemonGID, netengine.DaemonGID); err != nil {
		return fmt.Errorf("setresgid: %w", err)
	}
	return nil
}
