package core

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"testing"

	"go.yaml.in/yaml/v3"
)

// TestMain doubles as a fake citrus: the supervisor tests copy the test
// binary to bin/citrus, and a run with the controller flags serves the
// controller and a DNS listener as the runtime config describes.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "-d" {
		os.Exit(runFakeCitrus(os.Args[1:]))
	}
	os.Exit(m.Run())
}

type fakeConfig struct {
	Behavior string `yaml:"behavior"` // ready, crash, never-ready, ignore-term
	DNS      struct {
		Listen string `yaml:"listen"`
	} `yaml:"dns"`
}

func runFakeCitrus(args []string) int {
	flags := flag.NewFlagSet("citrus", flag.ContinueOnError)
	home := flags.String("d", "", "")
	configPath := flags.String("f", "", "")
	secretFile := flags.String("secret-file", "", "")
	unixPath := flags.String("ext-ctl-unix", "", "")
	flags.String("ext-ctl", "", "")
	flags.String("age-secret-key-file", "", "")
	if err := flags.Parse(args); err != nil || *home == "" {
		return 2
	}
	raw, err := os.ReadFile(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var cfg fakeConfig
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return 1
	}
	fmt.Printf(`{"level":"info","msg":"fake citrus %s","time":"2026-12-01T10:00:00Z"}`+"\n", cfg.Behavior)
	switch cfg.Behavior {
	case "crash":
		fmt.Fprintln(os.Stderr, "panic: fake crash")
		return 3
	case "ignore-term":
		signal.Ignore(syscall.SIGTERM)
	}
	secret, err := os.ReadFile(*secretFile)
	if err != nil {
		return 1
	}
	if cfg.Behavior != "never-ready" {
		go serveFakeDNS(cfg.DNS.Listen)
	}
	serveFakeController(*unixPath, strings.TrimSpace(string(secret)))
	return 0
}

func serveFakeController(path, secret string) {
	// Like Citrus, take over the socket a killed core left behind.
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		os.Exit(1)
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		os.Exit(1)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewEncoder(w).Encode(map[string]any{"meta": true, "version": "v1.0.0-test", "core": "citrus"}); err != nil {
			os.Exit(1)
		}
	})
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"type":"config.reload","time":"2026-12-01T10:00:00Z","data":{"status":"ok"}}`)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+secret {
				http.Error(w, `{"message":"Unauthorized"}`, http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	if err := http.Serve(listener, auth(mux)); err != nil {
		os.Exit(1)
	}
}

func serveFakeDNS(addr string) {
	conn, err := net.ListenPacket("udp", addr)
	if err != nil {
		os.Exit(1)
	}
	buf := make([]byte, maxDNSPacketSize)
	for {
		n, from, err := conn.ReadFrom(buf)
		if err != nil || n < dnsHeaderLen {
			continue
		}
		answer := append([]byte(nil), buf[:n]...)
		answer[2] |= 0x80 // QR
		if _, err := conn.WriteTo(answer, from); err != nil {
			continue
		}
	}
}
