package config

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

// secretBytes is the entropy of the Citrus controller secret (256 bits).
const secretBytes = 32

// NewCitrusSecret writes a fresh controller secret to path (32 random bytes,
// base64url without padding, mode 0600, root:CoreGID) and returns it. The
// supervisor calls it before every core start, so a secret that leaked
// (a cached copy in a killed app, a dashboard's storage) dies with the core
// it was issued for.
func NewCitrusSecret(path string, chown ChownFunc) (string, error) {
	secret, err := newRandomToken(rand.Reader)
	if err != nil {
		return "", err
	}
	if err := WriteFileAtomicOwned(path, []byte(secret), ModePrivate, rootUID, netengine.CoreGID, chown); err != nil {
		return "", err
	}
	return secret, nil
}

// newRandomToken returns 32 random bytes as base64url without padding.
func newRandomToken(random io.Reader) (string, error) {
	buf := make([]byte, secretBytes)
	if _, err := io.ReadFull(random, buf); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
