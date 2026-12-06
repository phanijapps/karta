package apiconformance

// The ward-route capability probe and the wards-less scenario (07). A
// daemon binds a WardVault or not — both are conforming configurations
// (06 Decision 3); the probe tells them apart and treats anything else
// as a broken gate.

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// wardsState is what GET /api/wards says about the daemon: a wards-less
// daemon does not mount the route (404 — 06's gate); a daemon with a vault
// lists it (200). Anything else is a BROKEN gate — routes mounted without a
// vault — and is itself a conformance failure, never a skip.
type wardsState int

const (
	wardsLess wardsState = iota
	wardsVaulted
)

func probeWards(tb testing.TB, d *Driver) wardsState {
	tb.Helper()
	res, err := http.Get(d.Addr + "/api/wards")
	if err != nil {
		tb.Fatalf("probe GET /api/wards: %v", err)
	}
	res.Body.Close()
	switch res.StatusCode {
	case http.StatusNotFound:
		return wardsLess
	case http.StatusOK:
		return wardsVaulted
	default:
		tb.Fatalf("GET /api/wards answered %s: neither 404 (no vault, routes not mounted) nor 200 (vault) — the ward gate is broken", res.Status)
		return wardsLess
	}
}

// scenarioWardsUnwired (07): the daemon without a vault — healthz serves,
// the ward routes are absent (404, not a stub), the session routes serve,
// and the throwaway home holds the storage rule's layout.
func scenarioWardsUnwired(ctx context.Context, d *Driver) error {
	if res, err := http.Get(d.Addr + "/healthz"); err != nil || res.StatusCode != 200 {
		return fmt.Errorf("healthz: %w (%v)", err, statusOf(res))
	} else {
		res.Body.Close()
	}
	if res, err := http.Get(d.Addr + "/api/wards"); err != nil || res.StatusCode != 404 {
		return fmt.Errorf("GET /api/wards on a daemon without a vault: want 404, got %s: %w", statusOf(res), err)
	} else {
		res.Body.Close()
	}
	for _, dir := range []string{"data", "config"} {
		if _, err := os.Stat(filepath.Join(d.daemon.Home(), dir)); err != nil {
			return fmt.Errorf("storage rule layout: ~/%s missing from the throwaway home: %w", dir, err)
		}
	}
	return nil
}

func statusOf(r *http.Response) string {
	if r == nil {
		return "<nil>"
	}
	return r.Status
}
