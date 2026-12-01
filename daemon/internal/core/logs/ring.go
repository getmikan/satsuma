// Package logs keeps the recent log lines of the daemon and of Citrus: a
// bounded ring for logs.tail, a size-capped rotating file under logs/, and
// redaction of secrets before a line goes anywhere.
package logs

import (
	"sync"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// Ring holds the last lines written to it.
type Ring struct {
	mu    sync.Mutex
	lines []apiv1.LogLine
	next  int
	full  bool
}

// NewRing returns a ring of capacity lines.
func NewRing(capacity int) *Ring {
	return &Ring{lines: make([]apiv1.LogLine, capacity)}
}

// Append adds a line, dropping the oldest when the ring is full.
func (r *Ring) Append(line apiv1.LogLine) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines[r.next] = line
	r.next = (r.next + 1) % len(r.lines)
	if r.next == 0 {
		r.full = true
	}
}

// Tail returns up to n most recent lines, oldest first.
func (r *Ring) Tail(n int) []apiv1.LogLine {
	r.mu.Lock()
	defer r.mu.Unlock()
	size := r.next
	if r.full {
		size = len(r.lines)
	}
	n = min(n, size)
	out := make([]apiv1.LogLine, 0, max(n, 0))
	for i := size - n; i < size; i++ {
		index := i
		if r.full {
			index = (r.next + i) % len(r.lines)
		}
		out = append(out, r.lines[index])
	}
	return out
}
