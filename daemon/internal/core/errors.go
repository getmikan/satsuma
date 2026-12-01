package core

import (
	"errors"
	"fmt"
)

var (
	// ErrNotRunning is returned by calls that need a running core.
	ErrNotRunning = errors.New("citrus is not running")
	// ErrNotReady means the core did not become ready in time.
	ErrNotReady = errors.New("citrus did not become ready")
	// ErrAgeKeyMissing means an age-encrypted profile met no age key.
	ErrAgeKeyMissing = errors.New("the profile is age-encrypted and no age key is set")
)

// SpawnError means the core binary could not be started at all.
type SpawnError struct {
	Err error
}

func (e *SpawnError) Error() string { return "cannot start citrus: " + e.Err.Error() }

func (e *SpawnError) Unwrap() error { return e.Err }

// ExitedError means the core exited before it became ready.
type ExitedError struct {
	Exit Exit
}

func (e *ExitedError) Error() string {
	return fmt.Sprintf("citrus exited during startup: %s", e.Exit.Status)
}
