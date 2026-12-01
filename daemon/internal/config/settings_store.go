package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// ErrStaleRevision is wrapped by ConflictError.
var ErrStaleRevision = errors.New("settings revision is stale")

// ConflictError reports a settings.update against an old revision.
type ConflictError struct {
	Current int64
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("%v: current revision is %d", ErrStaleRevision, e.Current)
}

func (e *ConflictError) Unwrap() error { return ErrStaleRevision }

// SettingsStore persists apiv1.Settings as JSON.
type SettingsStore struct {
	path string
}

// NewSettingsStore returns the store of the file at path.
func NewSettingsStore(path string) *SettingsStore {
	return &SettingsStore{path: path}
}

// Load reads the settings. On the first start (no file) it writes and
// returns apiv1.DefaultSettings. A file that does not parse or validate is an
// error: silently falling back to the defaults would unlock the apps of the
// Anti-Leak Lock.
func (s *SettingsStore) Load() (apiv1.Settings, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		defaults := apiv1.DefaultSettings()
		return defaults, s.Save(defaults)
	}
	if err != nil {
		return apiv1.Settings{}, fmt.Errorf("read settings: %w", err)
	}
	var settings apiv1.Settings
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return apiv1.Settings{}, fmt.Errorf("parse %s: %w", s.path, err)
	}
	if err := ValidateSettings(settings); err != nil {
		return apiv1.Settings{}, fmt.Errorf("invalid %s: %w", s.path, err)
	}
	return settings, nil
}

// Save writes the settings atomically with mode 0600.
func (s *SettingsStore) Save(settings apiv1.Settings) error {
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	return WriteFileAtomic(s.path, append(raw, '\n'), ModePrivate)
}

// NextRevision validates next as a full replacement of current with
// compare-and-swap on the revision and returns what must be stored: next
// with the revision incremented.
func NextRevision(current, next apiv1.Settings) (apiv1.Settings, error) {
	if next.Revision != current.Revision {
		return apiv1.Settings{}, &ConflictError{Current: current.Revision}
	}
	if err := ValidateSettings(next); err != nil {
		return apiv1.Settings{}, err
	}
	next.Revision = current.Revision + 1
	return next, nil
}
