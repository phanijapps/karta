package store

import "testing"

func TestChildMCPCoverageDistinguishesAuditedLegacyAndToolFree(t *testing.T) {
	t.Parallel()
	s, root, ref := childMCPFixture(t)
	before, err := s.ExactRootSnapshot(t.Context(), "research", root, 100, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if before.ChildMCPCoverage.Unmarked || before.ChildMCPCoverage.FirstUnrecordedSeq <= 0 || len(before.ChildMCPCoverage.Recipients) != 1 {
		t.Fatalf("unrecorded audited result missed: %+v", before.ChildMCPCoverage)
	}
	if _, err = s.SaveChildMCPHistory(t.Context(), root, ref, "approved child source"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateAnalysisExecution("research", "intent-analyst", "goal"); err != nil {
		t.Fatal(err)
	}
	complete, err := s.ExactRootSnapshot(t.Context(), "research", root, 100, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if complete.ChildMCPCoverage.Unmarked || complete.ChildMCPCoverage.FirstUnrecordedSeq != 0 || len(complete.ChildMCPCoverage.Recipients) != 1 {
		t.Fatalf("guarded coverage missing: %+v", complete.ChildMCPCoverage)
	}
	if _, err = s.CreateGuardedChildExecution("research", root, "intent-analyst"); err != nil {
		t.Fatal(err)
	}
	legacy, err := s.ExactRootSnapshot(t.Context(), "research", root, 100, 4096)
	if err != nil || !legacy.ChildMCPCoverage.Unmarked {
		t.Fatalf("name-only child was trusted: %+v %v", legacy.ChildMCPCoverage, err)
	}
}

func TestChildMCPCoverageRejectsToolActivityInToolFreeExecution(t *testing.T) {
	t.Parallel()
	s, root, _ := rootMCPFixture(t)
	analysis, err := s.CreateAnalysisExecution("research", "intent-analyst", "goal")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Append(Message{ID: "bad-analysis-tool", SessionID: "research", ExecutionID: analysis, Role: "tool", ToolName: "mcp_web_search", Content: "private"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ExactRootSnapshot(t.Context(), "research", root, 100, 4096); err == nil {
		t.Fatal("tool activity in tool-free execution was accepted")
	}
}

func TestToolFreeAnalysisMarkerIsAtomic(t *testing.T) {
	t.Parallel()
	s, root, _ := rootMCPFixture(t)
	if _, err := s.db.Exec(`CREATE TRIGGER reject_toolfree_marker BEFORE INSERT ON guarded_toolfree_children_v1 BEGIN SELECT RAISE(ABORT,'test'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateAnalysisExecution("research", "intent-analyst", "goal"); err == nil {
		t.Fatal("tool-free execution was created without its marker")
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM executions WHERE session_id='research' AND parent_id=?`, root).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial analysis execution: %d %v", count, err)
	}
}
