package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
	"github.com/getmikan/satsuma/daemon/internal/netengine"
)

func TestWriteFileAtomicReplacesWithoutLeftovers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(path, []byte("new"), ModePrivate); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "new" {
		t.Fatalf("content %q, %v", got, err)
	}
	assertMode(t, path, ModePrivate)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("leftover files: %v", entries)
	}
}

func TestWriteFileAtomicFailsInMissingDir(t *testing.T) {
	err := WriteFileAtomic(filepath.Join(t.TempDir(), "missing", "file"), []byte("x"), ModePrivate)
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestEnsureLayoutModesAndOwners(t *testing.T) {
	layout := NewLayout(filepath.Join(t.TempDir(), "satsuma"))
	owners := map[string]int{}
	chown := func(path string, uid, gid int) error {
		owners[path] = gid
		return nil
	}
	if err := EnsureLayout(layout, chown); err != nil {
		t.Fatal(err)
	}
	assertMode(t, layout.RunDir(), 0o750)
	assertMode(t, layout.StateDir(), 0o700)
	assertMode(t, layout.CitrusHome(), 0o750)
	if owners[layout.RunDir()] != netengine.CoreGID || owners[layout.CitrusHome()] != netengine.CoreGID {
		t.Fatalf("run and citrus must belong to gid %d: %v", netengine.CoreGID, owners)
	}
	if owners[layout.StateDir()] != 0 {
		t.Fatalf("state must belong to gid 0: %v", owners)
	}

	if err := os.Chmod(layout.StateDir(), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := EnsureLayout(layout, chown); err != nil {
		t.Fatal(err)
	}
	assertMode(t, layout.StateDir(), 0o700)
}

func TestGuardStoreRoundTrip(t *testing.T) {
	store := NewGuardStore(filepath.Join(t.TempDir(), "guard_uids.json"))
	if _, ok, err := store.Load(); ok || err != nil {
		t.Fatalf("missing file: ok=%v err=%v", ok, err)
	}
	state := netengine.GuardState{
		Enabled:           true,
		LockedUIDs:        []uint32{1010245, 10245, 10245},
		HomeOKUIDs:        []uint32{10245},
		TrustedHomeIfaces: []string{"wlan0"},
		ActiveTunIfaces:   []string{netengine.TunDevice},
	}
	if err := store.Save(state); err != nil {
		t.Fatal(err)
	}
	got, ok, err := store.Load()
	if err != nil || !ok {
		t.Fatalf("load: ok=%v err=%v", ok, err)
	}
	want := netengine.GuardState{Enabled: true, LockedUIDs: []uint32{10245, 1010245}, HomeOKUIDs: []uint32{10245}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("the uid sets must persist, the interfaces must not (-want +got):\n%s", diff)
	}
	raw, err := os.ReadFile(store.path)
	if err != nil || strings.Contains(string(raw), "reject_dot_853") {
		t.Fatalf("the lock no longer stores a DoT reject: %s %v", raw, err)
	}
}

// A file of the build that still stored the DoT reject in the lock, or of
// any other version with fields this one does not know, must still raise the
// lock at boot: the unknown fields are ignored.
func TestGuardStoreIgnoresUnknownFields(t *testing.T) {
	for _, content := range []string{
		`{"version":1,"enabled":true,"locked_uids":[10245],"home_ok_uids":[],"reject_dot_853":true}`,
		`{"version":1,"enabled":true,"locked_uids":[10245],"home_ok_uids":[],"future_field":{"x":1}}`,
	} {
		path := filepath.Join(t.TempDir(), "guard_uids.json")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		got, ok, err := NewGuardStore(path).Load()
		want := netengine.GuardState{Enabled: true, LockedUIDs: []uint32{10245}, HomeOKUIDs: []uint32{}}
		if err != nil || !ok || cmp.Diff(want, got) != "" {
			t.Fatalf("%s: %+v ok=%v err=%v", content, got, ok, err)
		}
	}
}

func TestGuardStoreRejectsUnsafeState(t *testing.T) {
	store := NewGuardStore(filepath.Join(t.TempDir(), "guard_uids.json"))
	if err := store.Save(netengine.GuardState{Enabled: true, LockedUIDs: []uint32{1000}}); err == nil {
		t.Fatal("a system uid was persisted as locked")
	}
	if err := store.Save(netengine.GuardState{Enabled: true, HomeOKUIDs: []uint32{10245}}); err == nil {
		t.Fatal("a home-ok uid outside the locked set was persisted")
	}
	path := filepath.Join(t.TempDir(), "guard_uids.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"enabled":true,"locked_uids":[0],"home_ok_uids":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := NewGuardStore(path).Load(); err == nil {
		t.Fatal("a tampered file with uid 0 was loaded")
	}
}

func TestProfileStorePutNeverCreatesAClientID(t *testing.T) {
	dir := t.TempDir()
	store := NewProfileStore(dir, time.Now, bytes.NewReader(bytes.Repeat([]byte{1}, 64)))
	if _, err := store.Put("chosen-by-client", "Mine", []byte("rules: []\n")); !errors.Is(err, ErrProfileNotFound) {
		t.Fatalf("error = %v, want ErrProfileNotFound", err)
	}
	if list, err := store.List(); err != nil || len(list) != 0 {
		t.Fatalf("the refused put left %v (%v)", list, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "chosen-by-client"+profileExt)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the refused put wrote content: %v", err)
	}
}

func TestProfileStore(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	store := NewProfileStore(t.TempDir(), func() time.Time { return now }, bytes.NewReader(bytes.Repeat([]byte{0xab}, 64)))

	created, err := store.Put("", "Home subscription!", []byte("proxies: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "home-subscription-ababab" {
		t.Fatalf("generated id %q", created.ID)
	}
	digest := sha256.Sum256([]byte("proxies: []\n"))
	if created.SHA256 != hex.EncodeToString(digest[:]) {
		t.Fatalf("sha256 %q", created.SHA256)
	}
	if created.SizeBytes != 12 || !created.UpdatedAt.Equal(now) {
		t.Fatalf("info %+v", created)
	}

	if _, err := store.Put(created.ID, "Renamed", []byte("rules: []\n")); err != nil {
		t.Fatal(err)
	}
	info, content, err := store.Get(created.ID)
	if err != nil || info.Name != "Renamed" || string(content) != "rules: []\n" {
		t.Fatalf("get: %+v %q %v", info, content, err)
	}
	list, err := store.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %v", list, err)
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Get(created.ID); !errors.Is(err, ErrProfileNotFound) {
		t.Fatalf("get after delete: %v", err)
	}
	if err := store.Delete(created.ID); !errors.Is(err, ErrProfileNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}

func TestProfileStoreRejectsTamperedIndex(t *testing.T) {
	dir := t.TempDir()
	index := `[{"id":"../../etc","name":"x","sha256":"","size_bytes":0,"updated_at":"2026-12-01T10:00:00Z","active":false}]`
	if err := os.WriteFile(filepath.Join(dir, profileIndexFile), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewProfileStore(dir, time.Now, bytes.NewReader(nil)).List(); err == nil {
		t.Fatal("an index with a path in the id was accepted")
	}
}

func TestSlugify(t *testing.T) {
	for name, want := range map[string]string{
		"Home subscription":     "home-subscription",
		"  ##VPN__2026## ":      "vpn-2026",
		"Подписка":              "profile",
		strings.Repeat("a", 50): strings.Repeat("a", profileSlugLen),
	} {
		if got := slugify(name); got != want {
			t.Errorf("slugify(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestNewCitrusSecretIsFreshEveryTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "citrus.secret")
	var chowned []int
	chown := func(_ string, uid, gid int) error {
		chowned = append(chowned, uid, gid)
		return nil
	}
	first, err := NewCitrusSecret(path, chown)
	if err != nil {
		t.Fatal(err)
	}
	if !apiv1.TokenRE.MatchString(first) {
		t.Fatalf("secret %q is not 43 base64url characters", first)
	}
	assertMode(t, path, ModePrivate)
	if diff := cmp.Diff([]int{0, netengine.CoreGID}, chowned); diff != "" {
		t.Fatalf("owner (-want +got):\n%s", diff)
	}
	second, err := NewCitrusSecret(path, chown)
	if err != nil || second == first || !apiv1.TokenRE.MatchString(second) {
		t.Fatalf("every core start needs a new secret: %q after %q (%v)", second, first, err)
	}
	stored, err := os.ReadFile(path)
	if err != nil || string(stored) != second {
		t.Fatalf("the file holds %q, want the latest secret (%v)", stored, err)
	}
}

func TestAgeKeyStore(t *testing.T) {
	store := NewAgeKeyStore(filepath.Join(t.TempDir(), "age.key"))
	if _, err := store.Set("AGE-SECRET-KEY-1short"); err == nil {
		t.Fatal("a malformed key was stored")
	}
	key := "AGE-SECRET-KEY-1" + strings.Repeat("Q", 58)
	configured, err := store.Set(key)
	if err != nil || !configured {
		t.Fatalf("set: %v %v", configured, err)
	}
	assertMode(t, store.Path(), ModePrivate)
	if ok, err := store.Configured(); !ok || err != nil {
		t.Fatalf("configured: %v %v", ok, err)
	}
	configured, err = store.Set("")
	if err != nil || configured {
		t.Fatalf("remove: %v %v", configured, err)
	}
	if ok, _ := store.Configured(); ok {
		t.Fatal("the key file survived removal")
	}
}
