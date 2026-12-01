package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// AgeKeyStore keeps the age identity Citrus reads with -age-secret-key-file.
// The key is written once and never read back by the daemon's API.
type AgeKeyStore struct {
	path string
}

// NewAgeKeyStore returns the store of the file at path.
func NewAgeKeyStore(path string) *AgeKeyStore { return &AgeKeyStore{path: path} }

// Path is the key file passed to Citrus.
func (s *AgeKeyStore) Path() string { return s.path }

// Set stores key (validated against the schema) or removes the file when key
// is empty. It reports whether a key is configured afterwards.
func (s *AgeKeyStore) Set(key string) (bool, error) {
	if key == "" {
		return false, removeIfExists(s.path)
	}
	if !apiv1.AgeKeyRE.MatchString(key) {
		return false, fieldErr("key", "not an age secret key")
	}
	if err := WriteFileAtomic(s.path, []byte(key+"\n"), ModePrivate); err != nil {
		return false, err
	}
	return true, nil
}

// Configured reports whether a key file exists.
func (s *AgeKeyStore) Configured() (bool, error) {
	_, err := os.Stat(s.path)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("stat age key: %w", err)
}
