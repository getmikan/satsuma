package uids

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// fakeDevice lays out packages.list and a /data/user_de tree in a temp dir.
type fakeDevice struct {
	root   string
	list   string
	userDE string
}

func newFakeDevice(t *testing.T, list string, installed map[string][]string) fakeDevice {
	t.Helper()
	root := t.TempDir()
	d := fakeDevice{
		root:   root,
		list:   filepath.Join(root, "packages.list"),
		userDE: filepath.Join(root, "user_de"),
	}
	if err := os.WriteFile(d.list, []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}
	for user, pkgs := range installed {
		for _, pkg := range pkgs {
			if err := os.MkdirAll(filepath.Join(d.userDE, user, pkg), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.MkdirAll(filepath.Join(d.userDE, user), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func (d fakeDevice) source() Source { return Source{PackagesList: d.list, UserDE: d.userDE} }

func TestSnapshotMultiUser(t *testing.T) {
	list := strings.Join([]string{lineVending, lineTelegram, lineNull, lineFramework}, "\n") + "\n"
	d := newFakeDevice(t, list, map[string][]string{
		"0":   {"com.android.vending", "org.telegram.messenger", "android", "com.unknown.leftover"},
		"10":  {"org.telegram.messenger", "android"},
		"150": {},
		// Not a user: ignored.
		"tmp": {"org.telegram.messenger"},
	})
	// A regular file in user_de is not a user either.
	if err := os.WriteFile(filepath.Join(d.userDE, "11"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	snap, err := d.source().Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if diff := cmp.Diff([]uint32{0, 10, 150}, snap.Users()); diff != "" {
		t.Errorf("users (-want +got):\n%s", diff)
	}

	uidTests := []struct {
		pkg   string
		user  uint32
		want  uint32
		found bool
	}{
		{"org.telegram.messenger", 0, 10245, true},
		{"org.telegram.messenger", 10, 1010245, true},
		{"org.telegram.messenger", 150, 0, false},
		{"com.android.vending", 10, 0, false},
		{"com.example.sideload", 0, 0, false}, // listed but no user_de directory
		{"com.unknown.leftover", 0, 0, false}, // directory but not listed
		{"android", 10, 1001000, true},
		{"org.telegram.messenger", 7, 0, false}, // no such user
	}
	for _, tt := range uidTests {
		got, found := snap.UID(tt.pkg, tt.user)
		if got != tt.want || found != tt.found {
			t.Errorf("UID(%q, %d) = %d, %v; want %d, %v", tt.pkg, tt.user, got, found, tt.want, tt.found)
		}
	}

	want := []InstalledPackage{
		{Name: "android", AppID: 1000, Users: []uint32{0, 10}, System: true},
		{Name: "com.android.vending", AppID: 10112, Users: []uint32{0}, System: true},
		{Name: "org.telegram.messenger", AppID: 10245, Users: []uint32{0, 10}},
	}
	if diff := cmp.Diff(want, snap.Installed()); diff != "" {
		t.Errorf("installed (-want +got):\n%s", diff)
	}
	if got := snap.SkippedLines(); got != 0 {
		t.Errorf("SkippedLines = %d, want 0", got)
	}
}

func TestSnapshotResultsAreCopies(t *testing.T) {
	d := newFakeDevice(t, lineTelegram+"\n", map[string][]string{"0": {"org.telegram.messenger"}})
	snap, err := d.source().Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	snap.Users()[0] = 99
	snap.Installed()[0].Users[0] = 99
	if diff := cmp.Diff([]uint32{0}, snap.Users()); diff != "" {
		t.Errorf("users changed through a returned slice:\n%s", diff)
	}
	if diff := cmp.Diff([]uint32{0}, snap.Installed()[0].Users); diff != "" {
		t.Errorf("installed users changed through a returned slice:\n%s", diff)
	}
}

func TestSnapshotCountsSkippedLines(t *testing.T) {
	d := newFakeDevice(t, lineTelegram+"\nbroken line\n", map[string][]string{"0": {"org.telegram.messenger"}})
	snap, err := d.source().Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := snap.SkippedLines(); got != 1 {
		t.Fatalf("SkippedLines = %d, want 1", got)
	}
}

func TestLoadErrors(t *testing.T) {
	good := newFakeDevice(t, lineTelegram+"\n", map[string][]string{"0": {"org.telegram.messenger"}})
	empty := newFakeDevice(t, "", map[string][]string{"0": {}})
	tests := []struct {
		name string
		src  Source
	}{
		{"missing packages.list", Source{PackagesList: filepath.Join(good.root, "nope"), UserDE: good.userDE}},
		{"missing user_de", Source{PackagesList: good.list, UserDE: filepath.Join(good.root, "nope")}},
		{"empty packages.list", empty.source()},
		{"packages.list is a directory", Source{PackagesList: good.userDE, UserDE: good.userDE}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.src.Load(); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestLoadNoUsers(t *testing.T) {
	d := newFakeDevice(t, lineTelegram+"\n", nil)
	if err := os.MkdirAll(d.userDE, 0o700); err != nil {
		t.Fatal(err)
	}
	snap, err := d.source().Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(snap.Users()) != 0 || len(snap.Installed()) != 0 {
		t.Fatalf("users = %v, installed = %v", snap.Users(), snap.Installed())
	}
}

func TestSourceDefaults(t *testing.T) {
	got := Source{}.withDefaults()
	want := Source{PackagesList: DefaultPackagesList, UserDE: DefaultUserDE}
	if got != want {
		t.Fatalf("defaults = %+v, want %+v", got, want)
	}
}
