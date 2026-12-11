package intent

import (
	"context"
	"testing"

	"zbot/shard/engine/registry"
	"zbot/zh/domain"
)

// The run's model, bound before the run (38b: the analyst left; these are
// the wrapper's own rules — locality, pins, the ward's orchestrator).

func localBinding(w *Wrapper) {
	w.Cfg.ModelIsLocal = func(ref string) bool { return ref == "p/local" }
	w.Cfg.BindModel = func(_ context.Context, ref string) (string, string, error) {
		if ref == "p/cloud" {
			return "fp-cloud", "cloud", nil
		}
		return "fp-local", "local", nil
	}
}

// TestLocalOnlyRejectsCloud: a local-only session refuses a cloud model,
// and the policy reaches the engine for a local one.
func TestLocalOnlyRejectsCloud(t *testing.T) {
	w := newWrapper(wrapSnap())
	w.Cfg.LocalOnly = func(string) (bool, error) { return true, nil }
	localBinding(w)
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research something important", Model: "p/cloud"}); err == nil {
		t.Fatal("cloud root accepted for a local-only session")
	}
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research something important", Model: "p/local"}); err != nil {
		t.Fatal(err)
	}
	req := w.Engine.(*fakeEngine).lastReq
	if !req.LocalOnly || req.Model != "p/local" || req.ModelSource != "user" || req.ProviderFingerprint != "fp-local" {
		t.Fatalf("the local run: %+v", req)
	}
}

// TestExplicitLocalSelectionIsNotRaised: an explicit local model is not
// raised to the ward's cloud orchestrator model.
func TestExplicitLocalSelectionIsNotRaised(t *testing.T) {
	w := newWrapper(wrapSnap())
	w.Cfg.LocalOnly = func(string) (bool, error) { return true, nil }
	localBinding(w)
	w.Cfg.OrchestratorModel = func(string) string { return "p/cloud" }
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "local-explicit", Goal: "research this goal", Model: "p/local"}); err != nil {
		t.Fatal(err)
	}
	if req := w.Engine.(*fakeEngine).lastReq; req.Model != "p/local" || req.ModelSource != "user" {
		t.Fatalf("local selection raised: %+v", req)
	}
}

// TestAgentPinIsBoundBeforeTheRun: an agent-named run takes the agent's
// pinned model, frozen, with the routing fingerprint bound.
func TestAgentPinIsBoundBeforeTheRun(t *testing.T) {
	snap := wrapSnap()
	snap.Agents["worker"] = registry.AgentSpec{Name: "worker", Model: "p/cloud"}
	w := newWrapper(snap)
	localBinding(w)
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "pin", Goal: "research an important question", Agent: "worker"}); err != nil {
		t.Fatal(err)
	}
	req := w.Engine.(*fakeEngine).lastReq
	if req.Model != "p/cloud" || req.ModelSource != "agent_pin" || !req.FreezeAgentModel || req.ProviderFingerprint != "fp-cloud" {
		t.Fatalf("the pin was not bound: %+v", req)
	}
}

// TestAbsentAgentPinStaysAbsent: an agent without a pin leaves the model
// to the engine's own resolution.
func TestAbsentAgentPinStaysAbsent(t *testing.T) {
	snap := wrapSnap()
	snap.Agents["worker"] = registry.AgentSpec{Name: "worker"}
	w := newWrapper(snap)
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "empty-pin", Goal: "research an important question", Agent: "worker"}); err != nil {
		t.Fatal(err)
	}
	if req := w.Engine.(*fakeEngine).lastReq; req.Model != "" || !req.FreezeAgentModel {
		t.Fatalf("an absent pin: %+v", req)
	}
}

// TestUnknownAgentIsRefused: an agent the roster lacks fails the run.
func TestUnknownAgentIsRefused(t *testing.T) {
	w := newWrapper(wrapSnap())
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "g", Agent: "nobody"}); err == nil {
		t.Fatal("an unknown agent ran")
	}
}
