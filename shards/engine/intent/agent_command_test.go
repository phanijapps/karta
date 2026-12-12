package intent

import (
	"context"
	"strings"
	"testing"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

func TestDollarAgentCommandEntersWardAndAppliesWorkflow(t *testing.T) {
	var enteredSession, enteredWard string
	var gotReq domain.GoalRequest
	recalls := 0
	noRecall := false
	noSkills := false

	cap := &captureEngine{onRun: func(req domain.GoalRequest) { gotReq = req }}
	snap := registry.Snapshot{Agents: map[string]registry.AgentSpec{
		"markets": {
			Name:         "markets",
			Ward:         "equities",
			MaxSteps:     14,
			MemoryRecall: &noRecall,
			Skills:       &noSkills,
		},
	}}
	w := &Wrapper{
		Engine:   cap,
		Snapshot: func() registry.Snapshot { return snap },
		RecallFn: func(context.Context, string) ([]string, []string) { recalls++; return []string{"shared fact"}, nil },
		Cfg: Config{
			DefaultSteps: 32,
			EnsureWard: func(_ context.Context, sid, ward string) error {
				enteredSession, enteredWard = sid, ward
				return nil
			},
			RenderResearch: func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error) {
				b, _ := inputs["budget"]()
				return b, nil
			},
		},
	}

	ch, err := w.RunGoal(t.Context(), domain.GoalRequest{
		SessionID: "s-mkt",
		Goal:      "$markets analyze Q3 earnings",
		Model:     "p/m",
	})
	if err != nil {
		t.Fatalf("RunGoal($markets): %v", err)
	}
	for range ch {
	}

	if enteredSession != "s-mkt" || enteredWard != "equities" {
		t.Fatalf("expected ward auto-entry (s-mkt, equities), got (%q, %q)", enteredSession, enteredWard)
	}
	if gotReq.Agent != "markets" || gotReq.Goal != "analyze Q3 earnings" || gotReq.MaxSteps != 14 {
		t.Fatalf("resolved request mismatch: %+v", gotReq)
	}
	if recalls != 0 {
		t.Fatalf("memory_recall: false should skip recall, got %d calls", recalls)
	}
	if _, err := w.RunGoal(t.Context(), domain.GoalRequest{Goal: "$unknown do x", Model: "p/m"}); err == nil || !strings.Contains(err.Error(), "markets") {
		t.Fatalf("unknown $agent should fail naming available agents, got: %v", err)
	}
}

type captureEngine struct {
	onRun func(domain.GoalRequest)
}

func (c *captureEngine) Name() string { return "capture" }
func (c *captureEngine) RunGoal(_ context.Context, req domain.GoalRequest) (<-chan domain.TimelineEvent, error) {
	if c.onRun != nil {
		c.onRun(req)
	}
	ch := make(chan domain.TimelineEvent)
	close(ch)
	return ch, nil
}
func (*captureEngine) Resume(context.Context, string, domain.UserInput) (<-chan domain.TimelineEvent, error) {
	return nil, nil
}
func (*captureEngine) Cancel(context.Context, string) error               { return nil }
func (*captureEngine) IsLive(string) bool                                 { return false }
func (*captureEngine) Steer(context.Context, string, string) (int, error) { return 0, nil }
