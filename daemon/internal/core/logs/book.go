package logs

import (
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

// Publisher receives every line after redaction (the event bus).
type Publisher func(apiv1.LogLine)

// Book is where the lines of one source go: redaction, then the ring for
// logs.tail, the log file and the subscribers. It is safe for concurrent use.
type Book struct {
	ring      *Ring
	file      io.Writer
	redactor  atomic.Pointer[Redactor]
	publisher atomic.Pointer[Publisher]
	// fileFailed reports a failing log file once, in the ring, instead of
	// once per line.
	fileFailed atomic.Bool
}

// NewBook returns a book over ring and file; file may be nil.
func NewBook(ring *Ring, file io.Writer) *Book {
	b := &Book{ring: ring, file: file}
	b.redactor.Store(NewRedactor())
	return b
}

// SetRedactor replaces the redactor, for secrets known only after startup.
func (b *Book) SetRedactor(r *Redactor) { b.redactor.Store(r) }

// Redactor is the current redactor, for text that leaves through other paths
// (validation output, update errors).
func (b *Book) Redactor() *Redactor { return b.redactor.Load() }

// SetPublisher sets where lines are published; nil stops publishing.
func (b *Book) SetPublisher(p Publisher) {
	if p == nil {
		b.publisher.Store(nil)
		return
	}
	b.publisher.Store(&p)
}

// Write records a line. A failing log file does not stop the ring or the
// subscribers; the failure itself is recorded in the ring once.
func (b *Book) Write(line apiv1.LogLine) {
	line.Message = b.redactor.Load().Redact(line.Message)
	b.ring.Append(line)
	b.writeFile(line)
	if p := b.publisher.Load(); p != nil {
		(*p)(line)
	}
}

func (b *Book) writeFile(line apiv1.LogLine) {
	if b.file == nil {
		return
	}
	_, err := fmt.Fprintf(b.file, "%s %-7s %s\n", line.Time.UTC().Format(time.RFC3339Nano), line.Level, line.Message)
	if err == nil {
		b.fileFailed.Store(false)
		return
	}
	if b.fileFailed.CompareAndSwap(false, true) {
		b.ring.Append(apiv1.LogLine{
			Time: line.Time, Level: apiv1.LogError, Source: line.Source,
			Message: "log file write failed: " + err.Error(),
		})
	}
}

// Tail returns up to n most recent lines, oldest first.
func (b *Book) Tail(n int) []apiv1.LogLine { return b.ring.Tail(n) }
