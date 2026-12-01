package logs

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

var testNow = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func line(msg string) apiv1.LogLine {
	return apiv1.LogLine{Time: testNow, Level: apiv1.LogInfo, Source: apiv1.SourceDaemon, Message: msg}
}

func TestRingKeepsTheLastLines(t *testing.T) {
	ring := NewRing(3)
	if got := ring.Tail(10); len(got) != 0 {
		t.Fatalf("empty ring: %v", got)
	}
	for _, msg := range []string{"a", "b"} {
		ring.Append(line(msg))
	}
	assertMessages(t, ring.Tail(10), "a", "b")
	for _, msg := range []string{"c", "d", "e"} {
		ring.Append(line(msg))
	}
	assertMessages(t, ring.Tail(10), "c", "d", "e")
	assertMessages(t, ring.Tail(2), "d", "e")
}

func assertMessages(t *testing.T, lines []apiv1.LogLine, want ...string) {
	t.Helper()
	got := make([]string, len(lines))
	for i, l := range lines {
		got[i] = l.Message
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("messages %v, want %v", got, want)
	}
}

func TestRotatingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "citrus.log")
	file, err := OpenRotatingFile(path, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, chunk := range []string{"12345678\n", "abcdefgh\n", "XYZ\n"} {
		if _, err := file.Write([]byte(chunk)); err != nil {
			t.Fatal(err)
		}
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	current, err := os.ReadFile(path)
	if err != nil || string(current) != "XYZ\n" {
		t.Fatalf("current %q %v", current, err)
	}
	previous, err := os.ReadFile(path + rotatedSuffix)
	if err != nil || string(previous) != "abcdefgh\n" {
		t.Fatalf("previous generation %q %v", previous, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != logFileMode {
		t.Fatalf("mode %v %v", info.Mode(), err)
	}
}

func TestRedactor(t *testing.T) {
	secret := "c2VjcmV0LXNlY3JldC1zZWNyZXQtc2VjcmV0LXNlY3JldA"
	r := NewRedactor(secret, "short")
	tests := map[string]string{
		"auth with " + secret + " failed":                       "auth with [REDACTED] failed",
		"key AGE-SECRET-KEY-1QQQQQQQQQQQQQQQQQQQQQQQQQQQQQ ok":  "key [REDACTED] ok",
		"header Authorization: Bearer abc.def-ghi":              "header Authorization: Bearer [REDACTED]",
		`fetch "https://sub.example.com/api/v1/sub?token=abc"`:  `fetch "https://sub.example.com/[REDACTED]"`,
		"share vless://0000-1111@nl.example.com:443?sni=x#name": "share vless://nl.example.com:443/[REDACTED]",
		"dns udp://1.1.1.1:53 timeout":                          "dns udp://1.1.1.1:53 timeout",
		"panel https://example.com/ is up":                      "panel https://example.com/ is up",
		"form password=hunter2&user=me":                         "form password=[REDACTED]&user=me",
		"nothing short here":                                    "nothing short here",
	}
	for in, want := range tests {
		if got := r.Redact(in); got != want {
			t.Errorf("Redact(%q)\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestParseCitrusLine(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		fallback apiv1.LogLevel
		want     apiv1.LogLine
	}{
		{"json", `{"level":"warning","msg":"[TCP] dial failed","time":"2026-12-01T09:59:58.123456789Z"}`, apiv1.LogInfo,
			apiv1.LogLine{Time: time.Date(2026, 12, 1, 9, 59, 58, 123456789, time.UTC), Level: apiv1.LogWarning, Source: apiv1.SourceCitrus, Message: "[TCP] dial failed"}},
		{"logrus text", `time="2026-12-01T09:59:57.000000000Z" level=info msg="Start initial configuration in progress"`, apiv1.LogInfo,
			apiv1.LogLine{Time: time.Date(2026, 12, 1, 9, 59, 57, 0, time.UTC), Level: apiv1.LogInfo, Source: apiv1.SourceCitrus, Message: "Start initial configuration in progress"}},
		{"fatal", `time="2026-12-01T09:59:57Z" level=fatal msg="Parse config error: x"`, apiv1.LogInfo,
			apiv1.LogLine{Time: time.Date(2026, 12, 1, 9, 59, 57, 0, time.UTC), Level: apiv1.LogError, Source: apiv1.SourceCitrus, Message: "Parse config error: x"}},
		{"panic on stderr", "goroutine 1 [running]:", apiv1.LogError,
			apiv1.LogLine{Time: testNow, Level: apiv1.LogError, Source: apiv1.SourceCitrus, Message: "goroutine 1 [running]:"}},
		{"broken json", `{"level":"info"`, apiv1.LogInfo,
			apiv1.LogLine{Time: testNow, Level: apiv1.LogInfo, Source: apiv1.SourceCitrus, Message: `{"level":"info"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseCitrusLine(tt.raw, tt.fallback, testNow); got != tt.want {
				t.Fatalf("got %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestBookRedactsAndReportsFileFailureOnce(t *testing.T) {
	book := NewBook(NewRing(10), failingWriter{})
	book.SetRedactor(NewRedactor("supersecretvalue"))
	var published []apiv1.LogLine
	book.SetPublisher(func(l apiv1.LogLine) { published = append(published, l) })
	book.Write(line("token supersecretvalue"))
	book.Write(line("second"))
	tail := book.Tail(10)
	assertMessages(t, tail, "token [REDACTED]", "log file write failed: disk full", "second")
	assertMessages(t, published, "token [REDACTED]", "second")
}

func TestHandler(t *testing.T) {
	book := NewBook(NewRing(10), nil)
	var level slog.LevelVar
	level.Set(slog.LevelInfo)
	logger := slog.New(NewHandler(book, &level)).With("component", "netmon").WithGroup("route")
	logger.Debug("hidden")
	logger.Warn("subscription closed", "family", "v6", "error", errors.New("receive failed: bad fd"))
	tail := book.Tail(10)
	if len(tail) != 1 {
		t.Fatalf("lines %v", tail)
	}
	want := `subscription closed component=netmon route.family=v6 route.error="receive failed: bad fd"`
	if tail[0].Message != want || tail[0].Level != apiv1.LogWarning || tail[0].Source != apiv1.SourceDaemon {
		t.Fatalf("line %+v", tail[0])
	}
	if !NewHandler(book, &level).Enabled(context.Background(), slog.LevelError) {
		t.Fatal("error level must be enabled")
	}
	level.Set(SlogLevel(apiv1.LogSilent))
	logger.Warn("quiet")
	logger.Error("kept")
	if tail := book.Tail(10); len(tail) != 2 || tail[1].Message != "kept component=netmon" {
		t.Fatalf("silent must drop warnings and keep the daemon's errors: %v", tail)
	}
}
