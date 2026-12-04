package store

import (
	"context"
	"testing"
	"time"
)

func readChildNativeCoverage(ctx context.Context, s *Store, root string) (ChildNativeCoverage, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ChildNativeCoverage{}, err
	}
	defer func() { _ = tx.Rollback() }() //nolint:errcheck // read-only cleanup
	_, mcpNodes, err := childMCPHistorySnapshot(ctx, tx, "research", root, 128, 32*1024*1024)
	if err != nil {
		return ChildNativeCoverage{}, err
	}
	mcpCoverage, err := childMCPExecutionCoverage(ctx, tx, "research", root, mcpNodes)
	if err != nil {
		return ChildNativeCoverage{}, err
	}
	_, nodes, err := childNativeFetchSnapshot(ctx, tx, "research", root, mcpNodes)
	if err != nil {
		return ChildNativeCoverage{}, err
	}
	return childNativeExecutionCoverage(ctx, tx, "research", root, mcpCoverage, nodes)
}

func TestChildNativeCoverageFindsUnrecordedFetch(t *testing.T) {
	t.Parallel()
	s, root, child, args := childNativeFetchFixture(t)
	coverage, err := readChildNativeCoverage(t.Context(), s, root)
	if err != nil || coverage.Unmarked || coverage.FirstUnrecordedSeq <= 0 || len(coverage.Recipients) != 1 {
		t.Fatalf("unrecorded fetch not detected: %+v %v", coverage, err)
	}
	if err = s.SaveChildNativeFetch(t.Context(), "fetch", "research", root, child.ExecutionID, child.Agent, child.AttemptID, args, "source", time.Now(), true); err != nil {
		t.Fatal(err)
	}
	coverage, err = readChildNativeCoverage(t.Context(), s, root)
	if err != nil || coverage.Unmarked || coverage.FirstUnrecordedSeq != 0 {
		t.Fatalf("guarded fetch rejected: %+v %v", coverage, err)
	}
	if _, err = s.db.Exec(`DELETE FROM guarded_child_native_fetch_v1 WHERE message_id='fetch'`); err != nil {
		t.Fatal(err)
	}
	coverage, err = readChildNativeCoverage(t.Context(), s, root)
	if err != nil || coverage.FirstUnrecordedSeq <= 0 {
		t.Fatalf("deleted fetch not detected: %+v %v", coverage, err)
	}
}

func TestChildNativeCoverageDoesNotPromoteOldChild(t *testing.T) {
	t.Parallel()
	s, root, child, _ := childNativeFetchFixture(t)
	if _, err := s.db.Exec(`DELETE FROM guarded_child_native_audits_v1 WHERE execution_id=?`, child.ExecutionID); err != nil {
		t.Fatal(err)
	}
	coverage, err := readChildNativeCoverage(t.Context(), s, root)
	if err != nil || !coverage.Unmarked {
		t.Fatalf("old child was treated as guarded: %+v %v", coverage, err)
	}
}
