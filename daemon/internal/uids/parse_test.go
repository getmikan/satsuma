package uids

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Real-world shapes of /data/system/packages.list. Android 12-16 write ten
// columns ending with the installer; Android 9/10 stopped after the version
// code, and some builds append columns after the installer.
const (
	lineVending   = "com.android.vending 10112 0 /data/user/0/com.android.vending platform:privapp:targetSdkVersion=34 3002,3003,3001 0 83831810 1 @system"
	lineTelegram  = "org.telegram.messenger 10245 0 /data/user/0/org.telegram.messenger default:targetSdkVersion=34 3003 0 48751 1 com.android.vending"
	lineProduct   = "com.google.android.apps.maps 10180 0 /data/user/0/com.google.android.apps.maps default:privapp:targetSdkVersion=34 3003 0 1101 1 @product"
	lineVendor    = "com.qualcomm.qti.ims 10090 0 /data/user/0/com.qualcomm.qti.ims platform:targetSdkVersion=30 none 0 30 1 @vendor"
	lineNull      = "com.example.sideload 10300 1 /data/user/0/com.example.sideload default:targetSdkVersion=33 none 1 7 0 @null"
	lineAndroid10 = "com.example.old 10301 0 /data/user/0/com.example.old default:targetSdkVersion=29 3003 0 12"
	lineNoVersion = "com.example.min 10302 0 /data/user/0/com.example.min default none"
	lineExtraCols = "com.example.future 10303 0 /data/user/0/com.example.future default:targetSdkVersion=36 3003 0 99 1 @system extra1 extra2"
	lineFramework = "android 1000 0 /data/system platform:privapp:targetSdkVersion=36 3002,3003,3001,1065 0 36 1 @system"
)

func TestParsePackagesList(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Package
	}{
		{
			name: "android 12-16 installers",
			in:   strings.Join([]string{lineVending, lineTelegram, lineProduct, lineVendor, lineNull}, "\n") + "\n",
			want: []Package{
				{Name: "com.android.vending", AppID: 10112, DataDir: "/data/user/0/com.android.vending", SEInfo: "platform:privapp:targetSdkVersion=34", Installer: "@system", System: true},
				{Name: "org.telegram.messenger", AppID: 10245, DataDir: "/data/user/0/org.telegram.messenger", SEInfo: "default:targetSdkVersion=34", Installer: "com.android.vending"},
				{Name: "com.google.android.apps.maps", AppID: 10180, DataDir: "/data/user/0/com.google.android.apps.maps", SEInfo: "default:privapp:targetSdkVersion=34", Installer: "@product", System: true},
				{Name: "com.qualcomm.qti.ims", AppID: 10090, DataDir: "/data/user/0/com.qualcomm.qti.ims", SEInfo: "platform:targetSdkVersion=30", Installer: "@vendor", System: true},
				{Name: "com.example.sideload", AppID: 10300, Debuggable: true, DataDir: "/data/user/0/com.example.sideload", SEInfo: "default:targetSdkVersion=33", Installer: "@null"},
			},
		},
		{
			name: "missing trailing columns of older releases",
			in:   lineAndroid10 + "\n" + lineNoVersion,
			want: []Package{
				{Name: "com.example.old", AppID: 10301, DataDir: "/data/user/0/com.example.old", SEInfo: "default:targetSdkVersion=29"},
				{Name: "com.example.min", AppID: 10302, DataDir: "/data/user/0/com.example.min", SEInfo: "default"},
			},
		},
		{
			name: "extra trailing columns are ignored",
			in:   lineExtraCols,
			want: []Package{
				{Name: "com.example.future", AppID: 10303, DataDir: "/data/user/0/com.example.future", SEInfo: "default:targetSdkVersion=36", Installer: "@system", System: true},
			},
		},
		{
			name: "framework package without a dot in its name",
			in:   lineFramework,
			want: []Package{
				{Name: "android", AppID: 1000, DataDir: "/data/system", SEInfo: "platform:privapp:targetSdkVersion=36", Installer: "@system", System: true},
			},
		},
		{
			name: "blank lines, CRLF and repeated spaces",
			in:   "\r\n  \n" + strings.ReplaceAll(lineTelegram, " ", "  ") + "\r\n\n",
			want: []Package{
				{Name: "org.telegram.messenger", AppID: 10245, DataDir: "/data/user/0/org.telegram.messenger", SEInfo: "default:targetSdkVersion=34", Installer: "com.android.vending"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePackagesList(strings.NewReader(tt.in))
			if err != nil {
				t.Fatalf("ParsePackagesList: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("packages (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParsePackagesListSkipsBrokenLines(t *testing.T) {
	broken := []string{
		"com.example.short 10400 0 /data/user/0/x default",         // five columns
		"com.example.uid notanumber 0 /data/user/0/x default none", // app id
		"com.example.neg -5 0 /data/user/0/x default none",
		"com.example.big 100000 0 /data/user/0/x default none", // beyond one user's range
		"com.example.debug 10401 2 /data/user/0/x default none",
		"9bad.name 10402 0 /data/user/0/x default none",
		"bad/name 10403 0 /data/user/0/x default none",
		lineTelegram, // duplicate of the first entry
	}
	in := lineTelegram + "\n" + strings.Join(broken, "\n") + "\n" + lineVending + "\n"

	pkgs, skipped, err := parsePackages(strings.NewReader(in))
	if err != nil {
		t.Fatalf("parsePackages: %v", err)
	}
	if skipped != len(broken) {
		t.Errorf("skipped = %d, want %d", skipped, len(broken))
	}
	var names []string
	for _, p := range pkgs {
		names = append(names, p.Name)
	}
	if diff := cmp.Diff([]string{"org.telegram.messenger", "com.android.vending"}, names); diff != "" {
		t.Fatalf("names (-want +got):\n%s", diff)
	}
}

func TestParsePackagesListRejectsUnusableInput(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"empty file", ""},
		{"only blank lines", "\n \r\n\t\n"},
		{"only broken lines", "garbage\nmore garbage here\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParsePackagesList(strings.NewReader(tt.in)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("disk on fire") }

func TestParsePackagesListReadError(t *testing.T) {
	_, err := ParsePackagesList(failingReader{})
	if err == nil || !strings.Contains(err.Error(), "disk on fire") {
		t.Fatalf("error = %v, want the read error", err)
	}
}

func TestParsePackagesListLongLine(t *testing.T) {
	gids := strings.Repeat("3003,", 20000) + "3003"
	line := "com.example.gids 10500 0 /data/user/0/com.example.gids default " + gids + " 0 1 1 @null"
	pkgs, err := ParsePackagesList(strings.NewReader(line))
	if err != nil {
		t.Fatalf("ParsePackagesList: %v", err)
	}
	if len(pkgs) != 1 || pkgs[0].AppID != 10500 {
		t.Fatalf("packages = %+v", pkgs)
	}
}
