package core

import (
	"bytes"
	"sync"
)

// maxLogLine bounds one line of Citrus output; a longer line is cut into
// pieces so a runaway write cannot grow memory.
const maxLogLine = 16 << 10

// lineWriter splits what a process writes into lines and hands each to
// emit. exec copies a pipe into it from one goroutine; Flush runs after the
// copy ended, so the mutex only guards against a late Flush.
type lineWriter struct {
	mu      sync.Mutex
	pending []byte
	emit    func(string)
}

func newLineWriter(emit func(string)) *lineWriter {
	return &lineWriter{emit: emit}
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pending = append(w.pending, p...)
	for {
		i := bytes.IndexByte(w.pending, '\n')
		if i < 0 {
			break
		}
		w.emitLine(w.pending[:i])
		w.pending = w.pending[i+1:]
	}
	for len(w.pending) >= maxLogLine {
		w.emitLine(w.pending[:maxLogLine])
		w.pending = w.pending[maxLogLine:]
	}
	w.pending = append([]byte(nil), w.pending...)
	return len(p), nil
}

// Flush emits a final line without a newline.
func (w *lineWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.pending) > 0 {
		w.emitLine(w.pending)
		w.pending = nil
	}
}

func (w *lineWriter) emitLine(line []byte) {
	line = bytes.TrimRight(line, "\r")
	if len(line) > 0 {
		w.emit(string(line))
	}
}
