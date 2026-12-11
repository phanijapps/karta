package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestKindsLoseTheRetiredInputs (38b): the analyst's two inputs left with
// it — a research kind that still lists `task_analysis: $task_analysis`
// or `ward_step: $ward_step` loses those lines once, comments and mode
// kept; a kind without them is never written.
func TestKindsLoseTheRetiredInputs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "research.yaml")
	before := "# A root goal run's system prompt.\n- role!: role.md\n- task_analysis: $task_analysis\n- skills: $skills\n- ward_step: $ward_step\n- mcp: $mcp\n"
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := migrateRetiredInputs(dir); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(path)
	if string(after) != "# A root goal run's system prompt.\n- role!: role.md\n- skills: $skills\n- mcp: $mcp\n" {
		t.Fatalf("the retired lines stayed:\n%s", after)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Fatalf("the mode was not kept: %v", info.Mode())
	}
	// idempotent, and a clean file is never written
	_ = os.WriteFile(filepath.Join(dir, "quick_chat.yaml"), []byte("- role!: role.md\n"), 0o644)
	if err := migrateRetiredInputs(dir); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(path); string(again) != string(after) {
		t.Fatalf("a second pass changed the file:\n%s", again)
	}
}
