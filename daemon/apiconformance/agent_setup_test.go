package apiconformance

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	c "zbot/daemon/apiclient"
)

func TestAgentSetupRecreatesDeletedAgentOnProduct(t *testing.T) {
	if !optIn() || Target() != "product" {
		t.Skip("requires product conformance")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	d := StartDaemon(ctx, t)
	t.Cleanup(func() { d.Stop(context.Background()) })
	driver, err := NewDriver(d)
	if err != nil {
		t.Fatal(err)
	}
	const ward = "image-analyzer"
	inspect := func(want c.AgentSetupAction) c.AgentSetupInspection {
		t.Helper()
		view, err := driver.Client.InspectAgentSetupWithResponse(ctx, c.AgentSetupLocation{Name: ward})
		if err != nil {
			t.Fatal(err)
		}
		if view.JSON200 == nil || len(view.JSON200.Actions) == 0 || view.JSON200.Actions[0] != want {
			t.Fatalf("inspect %q: %s", want, view.Body)
		}
		return *view.JSON200
	}
	create := func(view c.AgentSetupInspection, action c.AgentSetupAction, operation, prompt string) c.AgentSetupCommit {
		t.Helper()
		role := c.AgentTypeWard
		useWardPrompt := true
		payload := c.AgentSetupCommit{Action: action, OperationId: operation, Fingerprint: view.Fingerprint,
			Location: c.AgentSetupLocation{Name: ward}, Agent: c.AgentCreate{Name: ward, Ward: ptrString(ward),
				Type: &role, WardDefault: &useWardPrompt, WardPrompt: &useWardPrompt, SystemPrompt: &prompt}}
		committed, err := driver.Client.CommitAgentSetupWithResponse(ctx, payload)
		if err != nil {
			t.Fatal(err)
		}
		if committed.JSON201 == nil {
			t.Fatalf("commit %q: %s", action, committed.Body)
		}
		return payload
	}
	view := inspect("create")
	create(view, "create", "00000000-0000-0000-0000-000000000001", "First instructions")
	marker := filepath.Join(view.Path, ".zbot", "ward-id")
	id, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	deleted, err := driver.Client.DeleteAgentWithResponse(ctx, ward)
	if err != nil || deleted.StatusCode() != 204 {
		t.Fatalf("delete agent: %v", err)
	}
	if err := os.Rename(view.Path, filepath.Join(d.VaultRoot(), "moved-outside-app")); err != nil {
		t.Fatal(err)
	}
	recovery := inspect("recreate")
	if !recovery.LocalityUnknown || !recovery.LocalOnly {
		t.Fatalf("recovery locality: %+v", recovery)
	}
	payload := create(recovery, "recreate", "00000000-0000-0000-0000-000000000002", "Recovered instructions")
	markerNow, err := os.ReadFile(marker)
	if err != nil || string(markerNow) != string(id) {
		t.Fatalf("ward identity changed: %v", err)
	}
	policy, err := os.ReadFile(filepath.Join(view.Path, ".zbot", "config.yaml"))
	if err != nil || !strings.Contains(string(policy), "local_only: true") {
		t.Fatalf("local-only policy missing: %v", err)
	}
	result, err := driver.Client.CommitAgentSetupWithResponse(ctx, payload)
	if err != nil || result.JSON201 == nil {
		t.Fatalf("retry: %v", err)
	}
}

func ptrString(s string) *string { return &s }
