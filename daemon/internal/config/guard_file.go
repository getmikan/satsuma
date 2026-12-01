package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const guardFileVersion = 1

// maxGuardUIDs bounds the file: every locked app of every user resolves to
// one uid.
const maxGuardUIDs = apiv1.MaxLockedApps

// guardFile is the JSON form of the guard state early-guard raises. Only the
// uid sets are persisted: at boot Wi-Fi is not verified yet and Citrus is not
// running, so the trusted home and TUN interfaces always start empty.
//
// Unknown fields are ignored, so a file written by another version (an older
// one also stored reject_dot_853) still raises the lock at boot: refusing it
// would leave locked apps unlocked until the daemon starts.
type guardFile struct {
	Version    int      `json:"version"`
	Enabled    bool     `json:"enabled"`
	LockedUIDs []uint32 `json:"locked_uids"`
	HomeOKUIDs []uint32 `json:"home_ok_uids"`
}

// GuardStore persists the allowed guard state for early-guard.
type GuardStore struct {
	path string
}

// NewGuardStore returns the store of the file at path.
func NewGuardStore(path string) *GuardStore { return &GuardStore{path: path} }

// Load returns the persisted guard state; ok is false when there is no file.
func (s *GuardStore) Load() (state netengine.GuardState, ok bool, err error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return netengine.GuardState{}, false, nil
	}
	if err != nil {
		return netengine.GuardState{}, false, fmt.Errorf("read guard file: %w", err)
	}
	var file guardFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return netengine.GuardState{}, false, fmt.Errorf("parse %s: %w", s.path, err)
	}
	if err := file.validate(); err != nil {
		return netengine.GuardState{}, false, fmt.Errorf("invalid %s: %w", s.path, err)
	}
	return netengine.GuardState{Enabled: file.Enabled, LockedUIDs: file.LockedUIDs, HomeOKUIDs: file.HomeOKUIDs}, true, nil
}

// Save persists the uid sets and the enabled flag of state.
func (s *GuardStore) Save(state netengine.GuardState) error {
	file := guardFile{
		Version:    guardFileVersion,
		Enabled:    state.Enabled,
		LockedUIDs: sortedUnique(state.LockedUIDs),
		HomeOKUIDs: sortedUnique(state.HomeOKUIDs),
	}
	if err := file.validate(); err != nil {
		return fmt.Errorf("refusing to save the guard state: %w", err)
	}
	raw, err := json.Marshal(file)
	if err != nil {
		return fmt.Errorf("encode guard file: %w", err)
	}
	return WriteFileAtomic(s.path, append(raw, '\n'), ModePrivate)
}

func (f guardFile) validate() error {
	if f.Version != guardFileVersion {
		return fmt.Errorf("unsupported version %d", f.Version)
	}
	if len(f.LockedUIDs) > maxGuardUIDs || len(f.HomeOKUIDs) > maxGuardUIDs {
		return fmt.Errorf("more than %d uids", maxGuardUIDs)
	}
	for _, uid := range f.LockedUIDs {
		if !netengine.IsAppUID(uid) {
			return fmt.Errorf("locked uid %d is not an app uid", uid)
		}
	}
	for _, uid := range f.HomeOKUIDs {
		if !slices.Contains(f.LockedUIDs, uid) {
			return fmt.Errorf("home-ok uid %d is not locked", uid)
		}
	}
	return nil
}

// sortedUnique returns a sorted copy of uids without repeats; never nil, so
// the file always has arrays.
func sortedUnique(uids []uint32) []uint32 {
	out := slices.Clone(uids)
	slices.Sort(out)
	out = slices.Compact(out)
	if out == nil {
		return []uint32{}
	}
	return out
}
