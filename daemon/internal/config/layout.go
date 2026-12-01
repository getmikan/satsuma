// Package config owns the on-device layout of /data/adb/satsuma and the
// persistent state in it: settings, the early-guard file, profiles, the age
// key and the Citrus controller secret. Every write is atomic (temporary
// file, fsync, rename) so a crash or power loss never leaves a torn file.
package config

import "path/filepath"

// DefaultRoot is the daemon's directory on the device.
const DefaultRoot = "/data/adb/satsuma"

// Android sources of the installed packages.
const (
	PackagesList = "/data/system/packages.list"
	UserDEDir    = "/data/user_de"
)

// Layout resolves every path of the daemon below Root. Tests point Root at a
// temporary directory.
type Layout struct {
	Root string
}

// NewLayout returns the layout below root.
func NewLayout(root string) Layout { return Layout{Root: root} }

func (l Layout) join(parts ...string) string {
	return filepath.Join(append([]string{l.Root}, parts...)...)
}

// BinDir holds satsumad and citrus.
func (l Layout) BinDir() string { return l.join("bin") }

// DaemonBin is the satsumad binary.
func (l Layout) DaemonBin() string { return l.join("bin", "satsumad") }

// CitrusBin is the Citrus core binary.
func (l Layout) CitrusBin() string { return l.join("bin", "citrus") }

// CitrusBackup is where Citrus keeps the previous binary during a
// self-update (citrus-backup/ next to the executable).
func (l Layout) CitrusBackup() string { return l.join("bin", "citrus-backup", "citrus") }

// RunDir holds the sockets, the Citrus secret and the runtime config.
func (l Layout) RunDir() string { return l.join("run") }

// AdminSocket is the root-only JSON-RPC socket.
func (l Layout) AdminSocket() string { return l.join("run", "admin.sock") }

// CitrusSocket is the unix controller socket Citrus creates.
func (l Layout) CitrusSocket() string { return l.join("run", "citrus.sock") }

// CitrusSecret is the controller secret file passed with -secret-file.
func (l Layout) CitrusSecret() string { return l.join("run", "citrus.secret") }

// RuntimeConfig is the generated Citrus configuration (-f).
func (l Layout) RuntimeConfig() string { return l.join("run", "runtime.yaml") }

// LockFile keeps a second "satsumad run" from starting.
func (l Layout) LockFile() string { return l.join("run", "satsumad.lock") }

// CitrusPIDFile records the Citrus process of this daemon, so the next daemon
// can stop an orphan without matching processes by name.
func (l Layout) CitrusPIDFile() string { return l.join("run", "citrus.pid") }

// StateDir holds the persistent state.
func (l Layout) StateDir() string { return l.join("state") }

// SettingsFile is the persisted apiv1.Settings.
func (l Layout) SettingsFile() string { return l.join("state", "settings.json") }

// GuardFile is the guard state early-guard raises before Zygote.
func (l Layout) GuardFile() string { return l.join("state", "guard_uids.json") }

// ProfilesDir holds the profile contents and their index.
func (l Layout) ProfilesDir() string { return l.join("state", "profiles") }

// AgeKey is the age identity for encrypted profiles and providers.
func (l Layout) AgeKey() string { return l.join("state", "age.key") }

// CitrusHome is the Citrus home directory (-d).
func (l Layout) CitrusHome() string { return l.join("citrus") }

// LogsDir holds the rotated log files.
func (l Layout) LogsDir() string { return l.join("logs") }

// DaemonLog is the satsumad log file.
func (l Layout) DaemonLog() string { return l.join("logs", "satsumad.log") }

// CitrusLog is the Citrus log file.
func (l Layout) CitrusLog() string { return l.join("logs", "citrus.log") }
