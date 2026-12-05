package core

import (
	"os/exec"
	"strings"
	"testing"
)

// TestBoundary enforces rule 6.2 for this shard: its full dependency
// closure imports zbot/zh and itself — never another shard, never
// agent-jk, never the old backend. A reach through an intermediary
// counts, because go list -deps is transitive.
func TestBoundary(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-test", "./...").Output()
	if err != nil {
		t.Fatalf("go list -deps: %v", err)
	}
	var offenders []string
	for _, dep := range strings.Fields(string(out)) {
		if !strings.HasPrefix(dep, "zbot/") {
			continue
		}
		if strings.HasPrefix(dep, "zbot/zh/") || strings.HasPrefix(dep, "zbot/shard/tools/") {
			continue
		}
		offenders = append(offenders, dep)
	}
	if len(offenders) > 0 {
		t.Fatalf("shard boundary violated — zh and itself only; offending deps: %s", strings.Join(offenders, ", "))
	}
}
