package engine_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"zbot/shard/engine/store"
	"zbot/shard/engine/sysprompt"

	"testing"

	"zbot/shard/engine/intent"
	"zbot/zh/domain"
)

func TestPrepareResearchIntentFirstContinuationAndLegacy(t *testing.T) {
	t.Parallel()
	db, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	p, err := db.PrepareResearchIntent("new", "first goal")
	if err != nil || !p.Research || !p.Owner || p.Goal != "first goal" || p.Analysis != nil {
		t.Fatalf("first: %t %t %q %+v %v", p.Research, p.Owner, p.Goal, p.Analysis, err)
	}
	p, err = db.PrepareResearchIntent("new", "follow-up")
	if err != nil || !p.Research || p.Owner || p.Goal != "first goal" || p.Analysis != nil {
		t.Fatalf("continuation: %t %t %q %+v %v", p.Research, p.Owner, p.Goal, p.Analysis, err)
	}
	root, err := db.EnsureSession("old", "research")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Append(store.Message{ID: "old-goal", SessionID: "old", ExecutionID: root, Role: "user", Content: "historic purpose"}); err != nil {
		t.Fatal(err)
	}
	p, err = db.PrepareResearchIntent("old", "different follow-up")
	if err != nil || !p.Research || p.Owner || p.Goal != "" {
		t.Fatalf("legacy: %t %t %q %v", p.Research, p.Owner, p.Goal, err)
	}
	if _, err = db.EnsureSession("chat", "chat"); err != nil {
		t.Fatal(err)
	}
	p, err = db.PrepareResearchIntent("chat", "hello")
	if err != nil || p.Research {
		t.Fatalf("chat: %t %v", p.Research, err)
	}
}

func TestPrepareResearchIntentCleansFailedOversizedFirstClaim(t *testing.T) {
	t.Parallel()
	db, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.PrepareResearchIntent("new", strings.Repeat("x", 65537)); err == nil {
		t.Fatal("oversized first goal accepted")
	}
	original, err := db.ResearchIntent("new")
	if err != nil || original != nil {
		t.Fatalf("failed claim retained: %+v %v", original, err)
	}
	status, _, err := db.ExecutionResult("exec-root-new")
	if err != nil || status == "running" {
		t.Fatalf("ghost execution: %q %v", status, err)
	}
	p, err := db.PrepareResearchIntent("new", "valid goal")
	if err != nil || !p.Research || !p.Owner || p.Goal != "valid goal" {
		t.Fatalf("new first goal: %t %t %q %v", p.Research, p.Owner, p.Goal, err)
	}
}

type intentFixtureEngine struct {
	db       *store.Store
	requests []domain.GoalRequest
}

func (f *intentFixtureEngine) Name() string { return "fixture" }
func (f *intentFixtureEngine) RunGoal(_ context.Context, req domain.GoalRequest) (<-chan domain.TimelineEvent, error) {
	f.requests = append(f.requests, req)
	root, err := f.db.EnsureSession(req.SessionID, "research")
	if err != nil {
		return nil, err
	}
	_, err = f.db.Append(store.Message{ID: fmt.Sprintf("goal-%d", len(f.requests)), SessionID: req.SessionID, ExecutionID: root, Role: "user", Content: req.Goal})
	if err != nil {
		return nil, err
	}
	c := make(chan domain.TimelineEvent, 1)
	c <- domain.TimelineEvent{SessionID: req.SessionID, Kind: domain.EventSession}
	close(c)
	return c, nil
}
func (f *intentFixtureEngine) Resume(context.Context, string, domain.UserInput) (<-chan domain.TimelineEvent, error) {
	return nil, errors.New("unused")
}
func (f *intentFixtureEngine) Cancel(context.Context, string) error               { return nil }
func (f *intentFixtureEngine) IsLive(string) bool                                 { return false }
func (f *intentFixtureEngine) Steer(context.Context, string, string) (int, error) { return 0, nil }

func TestResearchIntentEndToEndAcrossContinuationAndRestart(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	engine := &intentFixtureEngine{db: db}
	makeWrapper := func(db *store.Store) *intent.Wrapper {
		return &intent.Wrapper{Engine: engine, Cfg: intent.Config{
			BindModel:      func(context.Context, string) (string, string, error) { return "fingerprint", "cloud", nil },
			RenderResearch: func(sysprompt.Inputs, bool) (string, error) { return "<role>I am Karta.</role>", nil },
			AbortResearchStart: func(sid, goal string, owner bool) {
				if owner {
					if err := db.DiscardUnstartedResearchClaim(sid, goal); err != nil {
						t.Error(err)
					}
				}
			},
			PrepareResearchIntent: func(sid, goal string) (bool, bool, string, *domain.IntentAnalysisPayload, error) {
				out, err := db.PrepareResearchIntent(sid, goal)
				return out.Research, out.Owner, out.Goal, out.Analysis, err
			},
		}}
	}
	run := func(w *intent.Wrapper, goal string) {
		ch, e := w.RunGoal(t.Context(), domain.GoalRequest{SessionID: "research", Goal: goal, Model: "p/m"})
		if e != nil {
			t.Fatal(e)
		}
		for range ch {
		}
	}
	w := makeWrapper(db)
	run(w, "Research the original question")
	run(w, "Focus on the second issue")
	original, err := db.ResearchIntent("research")
	// the session's purpose is its original goal, claimed on the first
	// send; no analysis is made or recorded since the analyst left (38b)
	if err != nil || original == nil || original.Availability != "unavailable" || original.Goal != "Research the original question" || original.EventID != "" {
		t.Fatalf("original: %+v %v", original, err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	engine.db = db
	w = makeWrapper(db)
	run(w, "Finish the report")
	history, err := db.Events("research", "", 100)
	if err != nil {
		t.Fatal(err)
	}
	completed, bypassed := 0, 0
	for _, event := range history {
		if event.Kind == string(domain.EventAnalysisCompleted) {
			completed++
		}
		if event.Kind == string(domain.EventAnalysisBypassed) {
			bypassed++
		}
	}
	if completed != 0 || bypassed != 0 {
		t.Fatalf("analysis event history: completed=%d bypassed=%d (none since the analyst left)", completed, bypassed)
	}
	last := engine.requests[len(engine.requests)-1]
	if last.Goal != "Finish the report" || !strings.Contains(last.SystemPrompt, "Research the original question") {
		t.Fatalf("continuation lost purpose: %+v", last)
	}
	if len(last.PlanSteps) != 0 || len(last.ModelAssignments) != 0 {
		t.Fatal("historical executable plan was replayed")
	}
}
