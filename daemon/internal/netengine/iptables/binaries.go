package iptables

import (
	"os"
	"os/exec"
	"path"
	"strings"
)

const (
	systemBin     = "/system/bin"
	restoreSuffix = "-restore"
	saveSuffix    = "-save"
	iptablesBase  = "iptables"
	ip6tablesBase = "ip6tables"
)

// Binaries are the programs of both families.
type Binaries struct {
	Restore4 string
	Save4    string
	Restore6 string
	Save6    string
}

// ResolveBinaries finds iptables-restore and ip6tables-restore (the given
// paths, else PATH, else /system/bin) and the -save programs next to them.
func ResolveBinaries(restore4, restore6 string) Binaries {
	r := binaryResolver{lookPath: exec.LookPath, exists: regularFile}
	return r.resolve(restore4, restore6)
}

type binaryResolver struct {
	lookPath func(string) (string, error)
	exists   func(string) bool
}

func (r binaryResolver) resolve(restore4, restore6 string) Binaries {
	b := Binaries{
		Restore4: r.program(restore4, iptablesBase+restoreSuffix),
		Restore6: r.program(restore6, ip6tablesBase+restoreSuffix),
	}
	b.Save4 = r.save(b.Restore4, iptablesBase+saveSuffix)
	b.Save6 = r.save(b.Restore6, ip6tablesBase+saveSuffix)
	return b
}

func (r binaryResolver) program(configured, name string) string {
	if configured != "" {
		return configured
	}
	if found, err := r.lookPath(name); err == nil {
		return found
	}
	return path.Join(systemBin, name)
}

// save prefers the -save program beside the restore program, so a custom
// iptables build is used for both.
func (r binaryResolver) save(restorePath, name string) string {
	dir, base := path.Split(restorePath)
	if before, ok := strings.CutSuffix(base, restoreSuffix); ok {
		if sibling := path.Join(dir, before+saveSuffix); dir != "" && r.exists(sibling) {
			return sibling
		}
	}
	return r.program("", name)
}

func regularFile(file string) bool {
	info, err := os.Stat(file)
	return err == nil && info.Mode().IsRegular()
}
