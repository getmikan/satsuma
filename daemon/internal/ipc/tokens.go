package ipc

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

const (
	// TokenTTL is the life of an app token.
	TokenTTL = 24 * time.Hour
	// maxTokensPerApp bounds the live tokens of one app id; issuing another
	// evicts the oldest.
	maxTokensPerApp = 8
	tokenBytes      = 32
)

type grant struct {
	hash      [sha256.Size]byte
	appID     int
	issuedAt  time.Time
	expiresAt time.Time
}

// Tokens keeps the app tokens: only their SHA-256 is held, in memory, so
// they die with the daemon.
type Tokens struct {
	mu     sync.Mutex
	grants []grant
	now    func() time.Time
	random io.Reader
}

// NewTokens returns an empty token store.
func NewTokens(now func() time.Time, random io.Reader) *Tokens {
	return &Tokens{now: now, random: random}
}

// Issue creates a token for an app id and returns it with its expiry.
func (t *Tokens) Issue(appID int) (string, time.Time, error) {
	raw := make([]byte, tokenBytes)
	if _, err := io.ReadFull(t.random, raw); err != nil {
		return "", time.Time{}, fmt.Errorf("generate token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	now := t.now()
	g := grant{hash: sha256.Sum256([]byte(token)), appID: appID, issuedAt: now, expiresAt: now.Add(TokenTTL)}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.dropExpired(now)
	if t.countApp(appID) >= maxTokensPerApp {
		t.evictOldest(appID)
	}
	t.grants = append(t.grants, g)
	return token, g.expiresAt, nil
}

// Verify returns the app id of a live token. Every stored hash is compared
// in constant time, whatever matches, so timing tells nothing about the
// position of a match.
func (t *Tokens) Verify(token string) (int, bool) {
	if !apiv1.TokenRE.MatchString(token) {
		return 0, false
	}
	hash := sha256.Sum256([]byte(token))
	now := t.now()
	t.mu.Lock()
	defer t.mu.Unlock()
	appID, found := 0, false
	for _, g := range t.grants {
		match := subtle.ConstantTimeCompare(g.hash[:], hash[:]) == 1
		if match && now.Before(g.expiresAt) {
			appID, found = g.appID, true
		}
	}
	return appID, found
}

// RevokeAll forgets every token.
func (t *Tokens) RevokeAll() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.grants = nil
}

func (t *Tokens) dropExpired(now time.Time) {
	t.grants = slices.DeleteFunc(t.grants, func(g grant) bool { return !now.Before(g.expiresAt) })
}

func (t *Tokens) countApp(appID int) int {
	n := 0
	for _, g := range t.grants {
		if g.appID == appID {
			n++
		}
	}
	return n
}

func (t *Tokens) evictOldest(appID int) {
	oldest := -1
	for i, g := range t.grants {
		if g.appID == appID && (oldest < 0 || g.issuedAt.Before(t.grants[oldest].issuedAt)) {
			oldest = i
		}
	}
	if oldest >= 0 {
		t.grants = slices.Delete(t.grants, oldest, oldest+1)
	}
}
