package uids

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

const (
	// Columns every release writes: name appId debuggable dataDir seinfo gids.
	minColumns = 6
	// The installer is the tenth column (Android 11 and later); later columns
	// are ignored so future releases may append more.
	installerColumn = 9

	maxLineBytes      = 1 << 20
	maxPackageNameLen = 255
	readBufferBytes   = 64 << 10

	installerNull   = "@null"
	installerMarker = "@"
)

// ParsePackagesList parses packages.list. A malformed line is skipped, so
// one bad entry cannot hide every other app; a file without any valid entry
// (empty or unreadable) is an error.
func ParsePackagesList(r io.Reader) ([]Package, error) {
	pkgs, _, err := parsePackages(r)
	return pkgs, err
}

// parsePackages is ParsePackagesList that also reports how many non-blank
// lines were skipped as malformed or duplicate.
func parsePackages(r io.Reader) ([]Package, int, error) {
	var (
		pkgs    []Package
		skipped int
		seen    = make(map[string]bool)
	)
	err := readLines(r, func(line []byte, tooLong bool) {
		text := strings.TrimSpace(string(line))
		if text == "" && !tooLong {
			return
		}
		pkg, ok := parseLine(text)
		if tooLong || !ok || seen[pkg.Name] {
			skipped++
			return
		}
		seen[pkg.Name] = true
		pkgs = append(pkgs, pkg)
	})
	if err != nil {
		return nil, skipped, fmt.Errorf("read packages.list: %w", err)
	}
	if len(pkgs) == 0 {
		return nil, skipped, fmt.Errorf("packages.list has no valid entries (%d malformed lines)", skipped)
	}
	return pkgs, skipped, nil
}

// readLines calls fn for every line without its terminator. Lines longer than
// maxLineBytes are reported as tooLong and truncated instead of growing the
// buffer without bound.
func readLines(r io.Reader, fn func(line []byte, tooLong bool)) error {
	br := bufio.NewReaderSize(r, readBufferBytes)
	var (
		buf     []byte
		tooLong bool
	)
	for {
		chunk, err := br.ReadSlice('\n')
		if len(buf)+len(chunk) > maxLineBytes {
			tooLong = true
		} else {
			buf = append(buf, chunk...)
		}
		switch {
		case err == nil:
			fn(buf, tooLong)
			buf, tooLong = buf[:0], false
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF):
			if len(buf) > 0 || tooLong {
				fn(buf, tooLong)
			}
			return nil
		default:
			return err
		}
	}
}

func parseLine(text string) (Package, bool) {
	cols := strings.Fields(text)
	if len(cols) < minColumns || !validPackageName(cols[0]) {
		return Package{}, false
	}
	appID, err := strconv.ParseUint(cols[1], 10, 32)
	if err != nil || appID >= netengine.PerUserRange {
		return Package{}, false
	}
	debuggable, ok := parseFlag(cols[2])
	if !ok {
		return Package{}, false
	}
	pkg := Package{
		Name:       cols[0],
		AppID:      uint32(appID),
		Debuggable: debuggable,
		DataDir:    cols[3],
		SEInfo:     cols[4],
	}
	if len(cols) > installerColumn {
		pkg.Installer = cols[installerColumn]
		pkg.System = strings.HasPrefix(pkg.Installer, installerMarker) && pkg.Installer != installerNull
	}
	return pkg, true
}

func parseFlag(s string) (bool, bool) {
	switch s {
	case "0":
		return false, true
	case "1":
		return true, true
	}
	return false, false
}

// validPackageName accepts Java-style package names, including the
// framework's dotless "android".
func validPackageName(name string) bool {
	if name == "" || len(name) > maxPackageNameLen || !isLetter(name[0]) {
		return false
	}
	if strings.HasSuffix(name, ".") || strings.Contains(name, "..") {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		if !isLetter(c) && !isDigit(c) && c != '_' && c != '.' {
			return false
		}
	}
	return true
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
