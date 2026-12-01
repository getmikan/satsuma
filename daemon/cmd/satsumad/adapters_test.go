package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/uids"
)

const (
	telegramLine = "org.telegram.messenger 10245 0 /data/user/0/org.telegram.messenger default:targetSdkVersion=34 3003 0 48751 1 com.android.vending\n"
	phoneLine    = "com.android.phone 1001 0 /data/user_de/0/com.android.phone platform:privapp:targetSdkVersion=34 3002,3003 0 34 1 @system\n"
)

// fakeDevice lays out packages.list and /data/user_de: Telegram has its data
// directory in user 0 only, as when the work profile (user 10) was stopped
// while it was installed.
func fakeDevice(t *testing.T) packageSource {
	t.Helper()
	root := t.TempDir()
	source := uids.Source{PackagesList: filepath.Join(root, "packages.list"), UserDE: filepath.Join(root, "user_de")}
	if err := os.WriteFile(source.PackagesList, []byte(telegramLine+phoneLine), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"0/org.telegram.messenger", "0/com.android.phone", "10"} {
		if err := os.MkdirAll(filepath.Join(source.UserDE, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return packageSource{source: source}
}

// TestPackageUIDWithoutTheDataDirectory: the uid of a user comes from
// packages.list alone, without waiting for the app's data directory there.
func TestPackageUIDWithoutTheDataDirectory(t *testing.T) {
	packages, err := fakeDevice(t).Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		pkg  string
		user uint32
		uid  uint32
		ok   bool
	}{
		{"org.telegram.messenger", 0, 10245, true},
		{"org.telegram.messenger", 10, 1010245, true},
		{"com.android.phone", 0, 1001, true},
		{"com.whatsapp", 0, 0, false},
		{"org.telegram.messenger", 1 << 30, 0, false},
	} {
		uid, ok := packages.UID(tc.pkg, tc.user)
		if uid != tc.uid || ok != tc.ok {
			t.Errorf("UID(%s, %d) = %d %v, want %d %v", tc.pkg, tc.user, uid, ok, tc.uid, tc.ok)
		}
	}
	list := packages.List().Packages
	if len(list) != 2 || list[1].Package != "org.telegram.messenger" || len(list[1].Users) != 1 {
		t.Fatalf("apps.list shows the apps with data directories: %+v", list)
	}
}

// TestPackageVersionFollowsTheDataDirectories: a data directory made when a
// work profile starts reloads the list, though packages.list stays as it is.
func TestPackageVersionFollowsTheDataDirectories(t *testing.T) {
	source := fakeDevice(t)
	before, err := source.Version()
	if err != nil {
		t.Fatal(err)
	}
	userDir := filepath.Join(source.source.UserDE, "10")
	if err := os.Mkdir(filepath.Join(userDir, "org.telegram.messenger"), 0o700); err != nil {
		t.Fatal(err)
	}
	stamp, err := os.Stat(userDir)
	if err != nil {
		t.Fatal(err)
	}
	// Coarse file system clocks could give the directory its old time.
	if err := os.Chtimes(userDir, stamp.ModTime(), stamp.ModTime().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	after, err := source.Version()
	if err != nil {
		t.Fatal(err)
	}
	if before == after {
		t.Fatalf("version %q did not change", after)
	}
}
