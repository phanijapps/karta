package store

import (
	"strings"
	"testing"
)

// TestSweepOrphansClosesOnlyPreviousLifetimes is the regression for the
// 2026-12-01 orphan: a run killed by a daemon restart stayed 'running'
// forever, so the UI showed a dead run as live. A new lifetime must close
// rows from previous lifetimes (and legacy unstamped rows) while leaving
// its own live runs untouched.
func TestSweepOrphansClosesOnlyPreviousLifetimes(t *testing.T) {
	s := openMem(t)

	// Lifetime A: a root that will be orphaned by the "restart".
	SetDaemonID("life-a")
	rootA, err := s.EnsureSession("sess-a", "research")
	if err != nil {
		t.Fatal(err)
	}
	// A legacy row with no stamp at all (predates the column).
	if _, err := s.DB().Exec(`INSERT INTO executions (id, session_id, agent, status, delegation, created_at) VALUES ('exec-legacy', 'sess-a', 'root', 'running', 'root', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	// A finished row from lifetime A must stay finished (not re-touched).
	if _, err := s.DB().Exec(`UPDATE executions SET status='completed', finished_at='x' WHERE id=?`, rootA); err != nil {
		t.Fatal(err)
	}
	// Reopen rootA so it is "running" when lifetime A dies.
	if _, err := s.EnsureSession("sess-a", "research"); err != nil {
		t.Fatal(err)
	}

	// Lifetime B boots: stamp, then sweep.
	SetDaemonID("life-b")
	n, err := s.SweepOrphans("daemon restarted")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 { // rootA + legacy; the completed row was already closed before reopen, so it's running again → counted
		t.Fatalf("want 2 orphans closed, got %d", n)
	}
	for _, id := range []string{rootA, "exec-legacy"} {
		st, errText := readStatusAndError(t, s, id)
		if st != "interrupted" {
			t.Fatalf("%s: want interrupted, got %s", id, st)
		}
		if !strings.Contains(errText, "daemon restarted") {
			t.Fatalf("%s: reason missing: %q", id, errText)
		}
	}

	// Lifetime B starts its own run: the sweep must NOT close it.
	rootB, err := s.EnsureSession("sess-b", "research")
	if err != nil {
		t.Fatal(err)
	}
	n, err = s.SweepOrphans("daemon restarted")
	if err != nil || n != 0 {
		t.Fatalf("second sweep must find nothing (own live run): %d %v", n, err)
	}
	if st, _ := readStatusAndError(t, s, rootB); st != "running" {
		t.Fatal("own live run must stay running")
	}
}

// TestSweepOrphansPreservesExistingError: an orphan that already carries an
// error keeps it (the sweep only fills a blank).
func TestSweepOrphansPreservesExistingError(t *testing.T) {
	s := openMem(t)
	SetDaemonID("life-a")
	root, _ := s.EnsureSession("sess-e", "research")
	if _, err := s.DB().Exec(`UPDATE executions SET error='provider said no' WHERE id=?`, root); err != nil {
		t.Fatal(err)
	}
	SetDaemonID("life-b")
	if _, err := s.SweepOrphans("restarted"); err != nil {
		t.Fatal(err)
	}
	if _, got := readStatusAndError(t, s, root); !strings.Contains(got, "provider said no") {
		t.Fatalf("existing error must be preserved, got %q", got)
	}
}

// TestSweepOrphansNoStampIsNoOp: without a lifetime stamp nothing is swept
// (tests and tools that never call SetDaemonID).
func TestSweepOrphansNoStampIsNoOp(t *testing.T) {
	s := openMem(t)
	daemonID = ""
	root, _ := s.EnsureSession("sess-n", "research")
	n, err := s.SweepOrphans("x")
	if err != nil || n != 0 {
		t.Fatalf("no stamp → no sweep: %d %v", n, err)
	}
	if st, _ := readStatusAndError(t, s, root); st != "running" {
		t.Fatal("run must stay running without a stamp")
	}
}

func readStatusAndError(t *testing.T, s *Store, id string) (string, string) {
	t.Helper()
	var st string
	var execErr *string
	if err := s.DB().QueryRow(`SELECT status, error FROM executions WHERE id=?`, id).Scan(&st, &execErr); err != nil {
		t.Fatal(err)
	}
	if execErr == nil {
		return st, ""
	}
	return st, *execErr
}
