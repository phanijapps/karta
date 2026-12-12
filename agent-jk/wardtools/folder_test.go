package wardtools

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"zbot/zh/domain"
)

func TestShellToolRunsInAgentFolderWithoutPollutingIt(t *testing.T) {
	agentFolder := t.TempDir()
	runRoot := t.TempDir()
	h := NewHost(nil)
	h.SetRunDir(func(sessionID string) string { return filepath.Join(runRoot, sessionID) })

	ctx := domain.WithRunScope(context.Background(), domain.RunScope{SessionID: "s-folder", ExecutionID: "e1", Agent: "coder"})
	ctx = domain.WithWorkDir(ctx, agentFolder)
	res := (ShellTool{Host: h}).Exec(ctx, `{"command":"pwd"}`)
	if res.Err != nil {
		t.Fatalf("shell exec in agent folder failed: %v", res.Err)
	}
	if !strings.Contains(res.Output, agentFolder) {
		t.Fatalf("expected pwd to be %q, got:\n%s", agentFolder, res.Output)
	}
}
