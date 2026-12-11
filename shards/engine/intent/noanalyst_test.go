package intent

import (
	"context"
	"testing"

	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

// TestRunGoalEmitsNoAnalysisEvent (38b): the pre-run analyst left — a
// root run's stream carries the engine's events alone: no bypassed event
// before them (the base emitted `analysis_bypassed` naming why no
// analysis ran), no started or terminal analysis ever. Built directly,
// not through the harness, so the claim reads on any base.
func TestRunGoalEmitsNoAnalysisEvent(t *testing.T) {
	var titled []string
	w := &Wrapper{
		Engine:   &fakeEngine{},
		Snapshot: snapFn(wrapSnap()),
		Cfg: Config{
			RenderResearch: func(sysprompt.Inputs, bool) (string, error) { return "<role>I am Karta.</role>", nil },
			DefaultSteps:   32, // the engine's default, passed as the run's budget
			TitleSession:   func(_, title string) { titled = append(titled, title) },
		},
	}
	events, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-" + t.Name(), Goal: "research the weather", Model: "p/m"})
	if err != nil {
		t.Fatal(err)
	}
	var got []domain.TimelineEvent
	for ev := range events {
		got = append(got, ev)
	}
	if len(got) != 1 || got[0].Kind != domain.EventSession {
		t.Fatalf("the stream must be the engine's own: %+v", got)
	}
	for _, ev := range got {
		switch ev.Kind {
		case domain.EventAnalysisStarted, domain.EventAnalysisCompleted, domain.EventAnalysisBypassed, domain.EventAnalysisFailed:
			t.Fatalf("an analysis event rode the run: %+v", ev)
		}
	}
	if req := w.Engine.(*fakeEngine).lastReq; req.MaxSteps != 32 || len(req.PlanSteps) != 0 || len(req.ModelAssignments) != 0 {
		t.Fatalf("the run request: %+v", req)
	}
	// kept (38): the session is titled from the goal's first line
	if len(titled) != 1 || titled[0] != "research the weather" {
		t.Fatalf("titled = %q", titled)
	}
}
