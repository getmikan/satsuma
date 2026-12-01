package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// ErrProfileNotFound is returned for an id that is not in the index.
var ErrProfileNotFound = errors.New("profile not found")

const (
	profileIndexFile = "index.json"
	profileExt       = ".yaml"
	// profileSlugLen leaves room for "-" and the random suffix in 64 chars.
	profileSlugLen      = 40
	profileSuffixBytes  = 3
	profileDefaultSlug  = "profile"
	maxProfileIDRetries = 8
)

// ProfileStore keeps profile contents as <id>.yaml next to index.json.
// Writes come from one goroutine (the actor); reads may run concurrently
// because every file is replaced by an atomic rename.
type ProfileStore struct {
	dir    string
	now    func() time.Time
	random io.Reader
}

// NewProfileStore returns the store in dir.
func NewProfileStore(dir string, now func() time.Time, random io.Reader) *ProfileStore {
	return &ProfileStore{dir: dir, now: now, random: random}
}

// List returns the profiles in index order; Active is left false.
func (s *ProfileStore) List() ([]apiv1.ProfileInfo, error) {
	raw, err := os.ReadFile(filepath.Join(s.dir, profileIndexFile))
	if errors.Is(err, os.ErrNotExist) {
		return []apiv1.ProfileInfo{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read profile index: %w", err)
	}
	var index []apiv1.ProfileInfo
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&index); err != nil {
		return nil, fmt.Errorf("parse profile index: %w", err)
	}
	for i, info := range index {
		if err := ValidateProfileID(indexed("profiles", i)+".id", info.ID); err != nil {
			return nil, fmt.Errorf("profile index: %w", err)
		}
	}
	return index, nil
}

// Get returns the index entry and the content of the profile.
func (s *ProfileStore) Get(id string) (apiv1.ProfileInfo, []byte, error) {
	info, err := s.find(id)
	if err != nil {
		return apiv1.ProfileInfo{}, nil, err
	}
	content, err := os.ReadFile(s.contentPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return apiv1.ProfileInfo{}, nil, ErrProfileNotFound
	}
	if err != nil {
		return apiv1.ProfileInfo{}, nil, fmt.Errorf("read profile %s: %w", id, err)
	}
	return info, content, nil
}

// Put creates a profile under a new id derived from name when id is empty,
// or replaces the content of the existing profile id; an id that is not in
// the index is ErrProfileNotFound, clients never choose ids.
func (s *ProfileStore) Put(id, name string, content []byte) (apiv1.ProfileInfo, error) {
	if err := ValidateProfilePut(id, name, len(content)); err != nil {
		return apiv1.ProfileInfo{}, err
	}
	index, err := s.List()
	if err != nil {
		return apiv1.ProfileInfo{}, err
	}
	switch {
	case id == "":
		if id, err = s.newID(name, index); err != nil {
			return apiv1.ProfileInfo{}, err
		}
	case indexOf(index, id) < 0:
		return apiv1.ProfileInfo{}, ErrProfileNotFound
	}
	digest := sha256.Sum256(content)
	info := apiv1.ProfileInfo{
		ID:        id,
		Name:      name,
		SHA256:    hex.EncodeToString(digest[:]),
		SizeBytes: int64(len(content)),
		UpdatedAt: s.now().UTC(),
	}
	if err := WriteFileAtomic(s.contentPath(id), content, ModePrivate); err != nil {
		return apiv1.ProfileInfo{}, err
	}
	if i := indexOf(index, id); i >= 0 {
		index[i] = info
	} else {
		index = append(index, info)
	}
	return info, s.saveIndex(index)
}

// Delete removes the profile from the index and its content.
func (s *ProfileStore) Delete(id string) error {
	index, err := s.List()
	if err != nil {
		return err
	}
	i := indexOf(index, id)
	if i < 0 {
		return ErrProfileNotFound
	}
	if err := s.saveIndex(slices.Delete(index, i, i+1)); err != nil {
		return err
	}
	return removeIfExists(s.contentPath(id))
}

// ValidateProfilePut checks the params of profiles.put; the store checks
// them again because the id becomes a file name.
func ValidateProfilePut(id, name string, size int) error {
	if id != "" {
		if err := ValidateProfileID("id", id); err != nil {
			return err
		}
	}
	if name == "" {
		return fieldErr("name", "must not be empty")
	}
	if err := ValidateMaxRunes("name", name, apiv1.MaxProfileNameLen); err != nil {
		return err
	}
	return ValidateProfileSize(size)
}

// ValidateProfileSize checks the size of profile content.
func ValidateProfileSize(size int) error {
	if size > apiv1.MaxProfileBytes {
		return fieldErr("content", "larger than %d bytes", apiv1.MaxProfileBytes)
	}
	return nil
}

func (s *ProfileStore) find(id string) (apiv1.ProfileInfo, error) {
	index, err := s.List()
	if err != nil {
		return apiv1.ProfileInfo{}, err
	}
	if i := indexOf(index, id); i >= 0 {
		return index[i], nil
	}
	return apiv1.ProfileInfo{}, ErrProfileNotFound
}

func (s *ProfileStore) saveIndex(index []apiv1.ProfileInfo) error {
	raw, err := json.MarshalIndent(apiv1.List[apiv1.ProfileInfo](index), "", "  ")
	if err != nil {
		return fmt.Errorf("encode profile index: %w", err)
	}
	return WriteFileAtomic(filepath.Join(s.dir, profileIndexFile), append(raw, '\n'), ModePrivate)
}

// contentPath is only called with ids that passed ValidateProfileID or were
// generated, so the name never leaves dir.
func (s *ProfileStore) contentPath(id string) string {
	return filepath.Join(s.dir, id+profileExt)
}

// newID derives a readable id from the name with a random suffix, so two
// profiles with the same name never collide.
func (s *ProfileStore) newID(name string, index []apiv1.ProfileInfo) (string, error) {
	slug := slugify(name)
	suffix := make([]byte, profileSuffixBytes)
	for range maxProfileIDRetries {
		if _, err := io.ReadFull(s.random, suffix); err != nil {
			return "", fmt.Errorf("generate profile id: %w", err)
		}
		id := slug + "-" + hex.EncodeToString(suffix)
		if indexOf(index, id) < 0 {
			return id, nil
		}
	}
	return "", errors.New("generate profile id: every candidate is taken")
}

func indexOf(index []apiv1.ProfileInfo, id string) int {
	return slices.IndexFunc(index, func(p apiv1.ProfileInfo) bool { return p.ID == id })
}

// slugify keeps ASCII letters and digits of name, lower-cased, and joins the
// runs with "-".
func slugify(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
			continue
		}
		dash = true
	}
	slug := b.String()
	if len(slug) > profileSlugLen {
		slug = strings.TrimRight(slug[:profileSlugLen], "-")
	}
	if slug == "" {
		return profileDefaultSlug
	}
	return slug
}
