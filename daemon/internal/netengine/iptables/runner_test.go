package iptables

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// helperEnv makes the test binary act as a fake program for ExecRunner.
const helperEnv = "SATSUMA_IPTABLES_TEST_HELPER"

func TestMain(m *testing.M) {
	switch os.Getenv(helperEnv) {
	case "echo":
		input, _ := io.ReadAll(os.Stdin)
		fmt.Printf("%s|%s", strings.Join(os.Args[1:], " "), input)
		os.Exit(0)
	case "fail":
		fmt.Fprintln(os.Stderr, "iptables-restore: line 3 failed")
		os.Exit(1)
	case "hang":
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestExecRunner(t *testing.T) {
	t.Setenv(helperEnv, "echo")
	out, err := ExecRunner{}.Run(context.Background(), os.Args[0], []string{"--noflush", "-w", "5"}, []byte("*filter\nCOMMIT\n"))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, want := string(out), "--noflush -w 5|*filter\nCOMMIT\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestExecRunnerReportsStderr(t *testing.T) {
	t.Setenv(helperEnv, "fail")
	_, err := ExecRunner{}.Run(context.Background(), os.Args[0], nil, nil)
	if err == nil || !strings.Contains(err.Error(), "line 3 failed") {
		t.Fatalf("error = %v, want the program's stderr", err)
	}
}

func TestExecRunnerTimeout(t *testing.T) {
	t.Setenv(helperEnv, "hang")
	start := time.Now()
	_, err := ExecRunner{Timeout: 200 * time.Millisecond}.Run(context.Background(), os.Args[0], nil, nil)
	if err == nil || time.Since(start) > 10*time.Second {
		t.Fatalf("error = %v after %v, want a quick timeout", err, time.Since(start))
	}
}

func TestResolveBinaries(t *testing.T) {
	inPath := map[string]string{"iptables-restore": "/usr/sbin/iptables-restore", "iptables-save": "/usr/sbin/iptables-save"}
	files := map[string]bool{"/data/adb/bin/iptables-legacy-save": true}
	r := binaryResolver{
		lookPath: func(name string) (string, error) {
			if p, ok := inPath[name]; ok {
				return p, nil
			}
			return "", errors.New("not found")
		},
		exists: func(path string) bool { return files[path] },
	}
	tests := []struct {
		name               string
		restore4, restore6 string
		want               Binaries
	}{
		{
			name: "PATH, then /system/bin",
			want: Binaries{
				Restore4: "/usr/sbin/iptables-restore", Save4: "/usr/sbin/iptables-save",
				Restore6: "/system/bin/ip6tables-restore", Save6: "/system/bin/ip6tables-save",
			},
		},
		{
			name:     "configured program with its save sibling",
			restore4: "/data/adb/bin/iptables-legacy-restore",
			restore6: "/data/adb/bin/ip6tables-legacy-restore",
			want: Binaries{
				Restore4: "/data/adb/bin/iptables-legacy-restore", Save4: "/data/adb/bin/iptables-legacy-save",
				Restore6: "/data/adb/bin/ip6tables-legacy-restore", Save6: "/system/bin/ip6tables-save",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.resolve(tt.restore4, tt.restore6)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("binaries (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseSave(t *testing.T) {
	out := "# comment\n*filter\n:INPUT ACCEPT [1:2]\n:SATSUMA_X - [0:0]\n[5:300] -A SATSUMA_X -o lo -j RETURN\n-A INPUT -g SATSUMA_X\nCOMMIT\n"
	tables, err := parseSave([]byte(out))
	if err != nil {
		t.Fatalf("parseSave: %v", err)
	}
	f := tables["filter"]
	if diff := cmp.Diff([]string{"INPUT", "SATSUMA_X"}, f.chains); diff != "" {
		t.Fatalf("chains (-want +got):\n%s", diff)
	}
	want := []saveRule{
		{chain: "SATSUMA_X", spec: "-o lo -j RETURN", packets: 5, bytes: 300},
		{chain: "INPUT", spec: "-g SATSUMA_X"},
	}
	if diff := cmp.Diff(want, f.rules, cmp.AllowUnexported(saveRule{})); diff != "" {
		t.Fatalf("rules (-want +got):\n%s", diff)
	}
	if f.rules[1].target() != "SATSUMA_X" {
		t.Fatalf("goto target = %q", f.rules[1].target())
	}
	for _, bad := range []string{"-A X -j Y\n", "*filter\n[1 -A X\n", "*filter\n[a:1] -A X\n", "*filter\n-I X\n", "*filter\n:\n"} {
		if _, err := parseSave([]byte(bad)); err == nil {
			t.Errorf("parsed %q", bad)
		}
	}
}
