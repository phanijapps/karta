package main

import (
	"net"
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
