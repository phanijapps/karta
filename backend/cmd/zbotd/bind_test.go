package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func netSplitHostPort(a string) (string, string, error) { return net.SplitHostPort(a) }

func TestExposedBindFor(t *testing.T) {
	cases := map[string]bool{"": true, "0.0.0.0": true, "::": true, "192.168.1.9": true, "127.0.0.1": false, "::1": false, "localhost": false}
	for host, want := range cases {
		if got := exposedBindFor(host); got != want {
			t.Fatalf("exposedBindFor(%q) = %v, want %v", host, got, want)
		}
	}
	// the empty host is what ":8787" yields
	h, _, err := netSplitHostPort(":8787")
	if err != nil || h != "" {
		t.Fatalf("SplitHostPort(:8787) = %q %v", h, err)
	}
	if !exposedBindFor(h) {
		t.Fatal(":8787 binds every interface — exposed")
	}
}

// The seed refuses an existing database BEFORE anything opens it, and
// fails closed on filesystem surprises (G2 P1-4).
func TestSeedTargetFresh(t *testing.T) {
	data := t.TempDir()
	if err := seedTargetFresh(data); err != nil {
		t.Fatalf("fresh: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(data, "db"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := seedTargetFresh(data); err != nil {
		t.Fatalf("an empty db/ is fresh: %v", err)
	}
	if err := os.WriteFile(filepath.Join(data, "db", "alaya.lbug"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := seedTargetFresh(data); err == nil || !strings.Contains(err.Error(), "already holds an alaya database") {
		t.Fatalf("an existing database is refused: %v", err)
	}
	// a FILE named db is not a database directory — refused, not seeded over
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "db"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := seedTargetFresh(other); err == nil {
		t.Fatal("a filesystem surprise fails closed")
	}
}

// Anything the daemon cannot prove is loopback reads as exposed (G2 P1-1).
func TestExposedBindForFailsClosed(t *testing.T) {
	for host, want := range map[string]bool{"localhost": false, "127.0.0.1": false, "::1": false, "127.5.6.7": false,
		"": true, "0.0.0.0": true, "::": true, "192.168.1.9": true, "myhost.local": true, "fe80::1%eth0": true, "karta.internal": true} {
		if got := exposedBindFor(host); got != want {
			t.Fatalf("exposedBindFor(%q) = %v, want %v", host, got, want)
		}
	}
}
