package ipc

import (
	"sync"
	"time"
)

// Limits of failed authentication on the app port.
const (
	failureWindow = time.Minute
	failureLimit  = 10
	blockDuration = time.Minute
)

type failureEntry struct {
	windowStart  time.Time
	count        int
	blockedUntil time.Time
}

// failureLimiter blocks a peer (by uid) for a while after too many failed
// authentications in a window. Tokens are 256-bit and cannot be guessed; the
// limit stops a misbehaving app from burning CPU on hashing.
type failureLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[string]*failureEntry
}

func newFailureLimiter(now func() time.Time) *failureLimiter {
	return &failureLimiter{now: now, entries: map[string]*failureEntry{}}
}

// Blocked reports whether the peer is blocked right now.
func (l *failureLimiter) Blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[key]
	return ok && l.now().Before(entry.blockedUntil)
}

// Fail records a failed attempt of the peer.
func (l *failureLimiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.forgetStale(now)
	entry, ok := l.entries[key]
	if !ok || now.Sub(entry.windowStart) > failureWindow {
		entry = &failureEntry{windowStart: now}
		l.entries[key] = entry
	}
	entry.count++
	if entry.count >= failureLimit {
		entry.blockedUntil = now.Add(blockDuration)
	}
}

// forgetStale drops entries that neither block nor count any more, so the
// map stays as small as the set of recently failing peers.
func (l *failureLimiter) forgetStale(now time.Time) {
	for key, entry := range l.entries {
		if now.Sub(entry.windowStart) > failureWindow && !now.Before(entry.blockedUntil) {
			delete(l.entries, key)
		}
	}
}
