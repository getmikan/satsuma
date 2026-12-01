package logs

import (
	"errors"
	"fmt"
	"os"
	"sync"
)

// rotatedSuffix names the one previous generation kept next to the file.
const rotatedSuffix = ".1"

const logFileMode os.FileMode = 0o600

// RotatingFile appends to a file and, once it reaches maxBytes, renames it
// to <name>.1 (replacing the previous one) and starts a new file. At most
// twice maxBytes of logs exist at any time.
type RotatingFile struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	file     *os.File
	size     int64
}

// OpenRotatingFile opens path for appending.
func OpenRotatingFile(path string, maxBytes int64) (*RotatingFile, error) {
	r := &RotatingFile{path: path, maxBytes: maxBytes}
	if err := r.open(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *RotatingFile) open() error {
	file, err := os.OpenFile(r.path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, logFileMode)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		return errors.Join(fmt.Errorf("stat log file: %w", err), file.Close())
	}
	r.file, r.size = file, info.Size()
	return nil
}

// Write appends p, rotating first when the file would grow past maxBytes.
func (r *RotatingFile) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return 0, os.ErrClosed
	}
	if r.size > 0 && r.size+int64(len(p)) > r.maxBytes {
		// A failed rename keeps appending to the old file rather than losing
		// the line; only a file that could not be reopened stops writing.
		if err := r.rotate(); err != nil && r.file == nil {
			return 0, err
		}
	}
	n, err := r.file.Write(p)
	r.size += int64(n)
	if err != nil {
		return n, fmt.Errorf("write log file: %w", err)
	}
	return n, nil
}

func (r *RotatingFile) rotate() error {
	closeErr := r.file.Close()
	r.file = nil
	renameErr := os.Rename(r.path, r.path+rotatedSuffix)
	if err := r.open(); err != nil {
		return errors.Join(closeErr, renameErr, err)
	}
	return errors.Join(closeErr, renameErr)
}

// Close closes the file.
func (r *RotatingFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return nil
	}
	err := r.file.Close()
	r.file = nil
	return err
}
