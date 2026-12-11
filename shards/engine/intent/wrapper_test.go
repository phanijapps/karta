package intent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

// fakeEngine records the last GoalRequest and streams one session event.
type fakeEngine struct {
	mu      sync.Mutex
	lastReq domain.GoalRequest
}

func (f *fakeEngine) Name() string { return "fake" }
func (f *fakeEngine) RunGoal(_ context.Context, req domain.GoalRequest) (<-chan domain.TimelineEvent, error) {
	f.mu.Lock()
	f.lastReq = req
	f.mu.Unlock()
	// Fresh channel per run (a cached closed channel would end every
	// later run instantly — the concurrency test's original failure).
	sid := req.SessionID
	if sid == "" {
		sid = "s1" // the real engine assigns one; the wrapper must learn it from this event
	}
	events := make(chan domain.TimelineEvent, 1)
	events <- domain.TimelineEvent{ID: "e1", SessionID: sid, Kind: domain.EventSession}
	close(events)
	return events, nil
}
func (f *fakeEngine) Resume(_ context.Context, _ string, _ domain.UserInput) (<-chan domain.TimelineEvent, error) {
	return nil, errors.New("unused")
}
func (f *fakeEngine) Cancel(_ context.Context, _ string) error                 { return nil }
func (f *fakeEngine) IsLive(_ string) bool                                     { return false }
func (f *fakeEngine) Steer(_ context.Context, _ string, _ string) (int, error) { return 1, nil }

func wrapSnap() registry.Snapshot {
	snap := registry.Snapshot{}
	snap.Skills = map[string]registry.SkillSpec{
		"clean-code": {Name: "clean-code", Description: "coding standards", Body: "- clean-code: Pragmatic coding standards. (/skills/clean-code/SKILL.md)"},
		"ghost":      {Name: "ghost", Description: "should drop"}, // recommended but not in index → dropped via name mismatch
	}
	snap.Agents = map[string]registry.AgentSpec{
		"research-agent": {Name: "research-agent", Description: "gathers evidence"},
	}
	return snap
}

func snapFn(s registry.Snapshot) func() registry.Snapshot {
	return func() registry.Snapshot { return s }
}

// testKindsDir holds the research kind the wrapper tests compose: the
// role file, then the four dynamic inputs in their order.
var testKindsDir = sync.OnceValue(func() string {
	dir, err := os.MkdirTemp("", "intent-kinds")
	if err != nil {
		panic(err)
	}
	body := "- role!: role\n- context: $recall\n- skills: $skills\n"
	if err := os.WriteFile(filepath.Join(dir, "research.yaml"), []byte(body), 0o644); err != nil {
		panic(err)
	}
	return dir
})

func testResearchRenderer(snap func() registry.Snapshot) func(sysprompt.Inputs, bool) (string, error) {
	withRole := func() registry.Snapshot {
		s := snap()
		s.Prompts = map[string]registry.Prompt{"role": {Name: "role", Raw: "I am Karta."}}
		return s
	}
	r := sysprompt.NewRenderer(testKindsDir(), withRole, nil)
	return func(inputs sysprompt.Inputs, dynamicOnly bool) (string, error) {
		return r.Render("research", inputs, dynamicOnly)
	}
}

func newWrapper(snap registry.Snapshot) *Wrapper {
	eng := &fakeEngine{}
	return &Wrapper{
		Engine:   eng,
		Snapshot: snapFn(snap),
		RecallFn: func(context.Context, string) ([]string, []string) {
			return []string{"prior fact"}, []string{"entity: ACME"}
		},
		Cfg: Config{BindModel: func(context.Context, string) (string, string, error) { return "", "cloud", nil },
			RenderResearch: testResearchRenderer(snapFn(snap))},
	}
}

func TestWrapperPersonaFailureFailsLoud(t *testing.T) {
	w := newWrapper(wrapSnap())
	w.Cfg.RenderResearch = func(sysprompt.Inputs, bool) (string, error) {
		return "", errors.New("role missing")
	}
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{Goal: "task"}); err == nil {
		t.Fatal("broken composed persona must fail the run (no empty prompt)")
	}
}

// TestWrapperOrchestratorOverride: an explicit run model wins for execution;
// the ward's model orchestrates its hosted sessions when none is given.
func TestWrapperOrchestratorOverride(t *testing.T) {
	w := newWrapper(wrapSnap())
	w.Cfg.OrchestratorModel = func(sessionID string) string {
		if sessionID == "s-ward" {
			return "ollama/qwen3"
		}
		return ""
	}
	eng := w.Engine.(*fakeEngine)
	_, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-ward", Goal: "g", Model: "zai/glm-5.3-flash"})
	if err != nil {
		t.Fatal(err)
	}
	eng.mu.Lock()
	got := eng.lastReq.Model
	eng.mu.Unlock()
	if got != "zai/glm-5.3-flash" {
		t.Fatalf("explicit selection must win: %q", got)
	}
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-ward", Goal: "g"}); err != nil {
		t.Fatal(err)
	}
	eng.mu.Lock()
	got = eng.lastReq.Model
	source := eng.lastReq.ModelSource
	eng.mu.Unlock()
	if got != "ollama/qwen3" || source != "ward" {
		t.Fatalf("ward default: %s (%s)", got, source)
	}
	// No override: the picker default stands.
	eng.mu.Lock()
	eng.lastReq.Model = ""
	eng.mu.Unlock()
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s-plain", Goal: "g", Model: "zai/glm-5.3-flash"}); err != nil {
		t.Fatal(err)
	}
	eng.mu.Lock()
	got = eng.lastReq.Model
	eng.mu.Unlock()
	if got != "zai/glm-5.3-flash" {
		t.Fatalf("no override must inherit: %q", got)
	}
}

// TestWrapperSkillsAreRows (34, the FreeHand way): the research kind's
// <skills> section lists the session's skills — name, description, path —
// from the index; a person-only skill is not listed; with no rows the
// section is skipped; nothing of a skill's body is in the prompt.
func TestWrapperSkillsAreRows(t *testing.T) {
	w := newWrapper(wrapSnap())
	w.SkillRows = func(sessionID string) []registry.SkillEntry {
		if sessionID != "s1" {
			t.Fatalf("rows asked for %q", sessionID)
		}
		return []registry.SkillEntry{
			{Name: "clean-code", Description: "Pragmatic coding standards.", Location: "/home/u/.zbot/skills/clean-code/SKILL.md"},
			{Name: "secret", Description: "Person-only.", Location: "/home/u/.zbot/skills/secret/SKILL.md", Disabled: true},
		}
	}
	if _, err := w.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s1", Goal: "research amd vs intel"}); err != nil {
		t.Fatalf("RunGoal: %v", err)
	}
	eng := w.Engine.(*fakeEngine)
	eng.mu.Lock()
	sp := eng.lastReq.SystemPrompt
	eng.mu.Unlock()
	// 35c: the section points at the search by meaning, with two rows only
	for _, want := range []string{"<skills>", "Instructions the person keeps for particular kinds of task", `karta skill search "`, "- clean-code: Pragmatic coding standards. (/home/u/.zbot/skills/clean-code/SKILL.md)"} {
		if !strings.Contains(sp, want) {
			t.Fatalf("prompt missing %q:\n%s", want, sp)
		}
	}
	if strings.Contains(sp, "secret") || strings.Contains(sp, "- clean-code: Pragmatic coding standards. (/skills/clean-code/SKILL.md)") || strings.Contains(sp, "skill(name)") {
		t.Fatalf("a person-only skill, a body or the retired skill tool leaked:\n%s", sp)
	}
	// none: the section is skipped
	w2 := newWrapper(wrapSnap())
	w2.SkillRows = func(string) []registry.SkillEntry { return nil }
	if _, err := w2.RunGoal(context.Background(), domain.GoalRequest{SessionID: "s2", Goal: "research amd vs intel"}); err != nil {
		t.Fatal(err)
	}
	eng2 := w2.Engine.(*fakeEngine)
	eng2.mu.Lock()
	sp2 := eng2.lastReq.SystemPrompt
	eng2.mu.Unlock()
	if strings.Contains(sp2, "<skills>") {
		t.Fatalf("no rows, no section:\n%s", sp2)
	}
}

func TestContinuationReusesOriginalWithoutAnalystOrOldPlan(t *testing.T) {
	w := newWrapper(wrapSnap())
	events, err := w.RunGoal(t.Context(), domain.GoalRequest{SessionID: "s1", Goal: "Focus on the second question", ResearchContinuation: true, ResearchOriginalGoal: "Original goal with exact constraints", ResearchOriginalAnalysis: &domain.IntentAnalysisPayload{PrimaryIntent: "original-purpose", SolutionPath: "OLD-PLAN-SENTINEL"}})
	if err != nil {
		t.Fatal(err)
	}
	var got []domain.TimelineEvent
	for ev := range events {
		got = append(got, ev)
	}
	// no analysis event rides a continuation since the analyst left (38b):
	// the engine's own events only
	if len(got) != 1 {
		t.Fatalf("events: %+v", got)
	}
	engine := w.Engine.(*fakeEngine)
	engine.mu.Lock()
	defer engine.mu.Unlock()
	if engine.lastReq.Goal != "Focus on the second question" || !strings.Contains(engine.lastReq.SystemPrompt, "Original goal with exact constraints") || !strings.Contains(engine.lastReq.SystemPrompt, "original-purpose") || strings.Contains(engine.lastReq.SystemPrompt, "OLD-PLAN-SENTINEL") {
		t.Fatalf("request: %+v", engine.lastReq)
	}
	if !engine.lastReq.ResearchContinuation || engine.lastReq.ResearchIntentOwner || engine.lastReq.ResearchOriginalGoal != "Original goal with exact constraints" {
		t.Fatal("continuation identity was not passed to the engine")
	}
	if len(engine.lastReq.PlanSteps) != 0 || len(engine.lastReq.ModelAssignments) != 0 {
		t.Fatal("reused executable plan or model assignment")
	}
}

func TestContinuationReportsUnknownOriginalPurpose(t *testing.T) {
	w := newWrapper(wrapSnap())
	events, err := w.RunGoal(t.Context(), domain.GoalRequest{SessionID: "s1", Goal: "Later follow-up", ResearchContinuation: true})
	if err != nil {
		t.Fatal(err)
	}
	for range events { // no analysis event since the analyst left (38b)
	}
	engine := w.Engine.(*fakeEngine)
	engine.mu.Lock()
	defer engine.mu.Unlock()
	prompt := engine.lastReq.SystemPrompt
	if !strings.Contains(prompt, "original research session purpose is unavailable") || strings.Contains(prompt, "## Original research session purpose (user data)") {
		t.Fatalf("unknown purpose was not represented correctly: prompt=%q", prompt)
	}
}

type failingGoalEngine struct{ fakeEngine }

func (f *failingGoalEngine) RunGoal(context.Context, domain.GoalRequest) (<-chan domain.TimelineEvent, error) {
	return nil, errors.New("startup rejected")
}

func TestResearchAdmissionDoesNotClaimRejectedModelAndCleansFailedStart(t *testing.T) {
	w := newWrapper(wrapSnap())
	claims, aborts := 0, 0
	w.Cfg.PrepareResearchIntent = func(string, string) (bool, bool, string, *domain.IntentAnalysisPayload, error) {
		claims++
		return true, true, "goal", nil, nil
	}
	w.Cfg.AbortResearchStart = func(_ string, _ string, owner bool) {
		if owner {
			aborts++
		}
	}
	w.Cfg.BindModel = func(context.Context, string) (string, string, error) { return "", "", errors.New("invalid model") }
	if _, err := w.RunGoal(t.Context(), domain.GoalRequest{SessionID: "new", Goal: "goal", Model: "bad/model"}); err == nil {
		t.Fatal("invalid model accepted")
	}
	if claims != 0 || aborts != 0 {
		t.Fatalf("invalid model mutated session: claims=%d aborts=%d", claims, aborts)
	}
	w.Cfg.BindModel = func(context.Context, string) (string, string, error) { return "fingerprint", "cloud", nil }
	w.Engine = &failingGoalEngine{}
	if _, err := w.RunGoal(t.Context(), domain.GoalRequest{SessionID: "new", Goal: "goal", Model: "ok/model"}); err == nil {
		t.Fatal("startup failure ignored")
	}
	if claims != 1 || aborts != 1 {
		t.Fatalf("unreleased claim: claims=%d aborts=%d", claims, aborts)
	}
}

type asyncGoalEngine struct {
	fakeEngine
	ctx    context.Context
	events chan domain.TimelineEvent
}

func (f *asyncGoalEngine) RunGoal(ctx context.Context, req domain.GoalRequest) (<-chan domain.TimelineEvent, error) {
	f.ctx = ctx
	return f.events, nil
}
func TestExplicitGoalDeadlineLivesUntilStreamEnds(t *testing.T) {
	w := newWrapper(wrapSnap())
	eng := &asyncGoalEngine{events: make(chan domain.TimelineEvent, 1)}
	w.Engine = eng
	events, err := w.RunGoal(t.Context(), domain.GoalRequest{SessionID: "s1", Goal: "goal", Model: "p/m", Budget: domain.GoalExecutionBudget{GoalTimeoutMS: 2000}})
	if err != nil {
		t.Fatal(err)
	}
	if eng.ctx.Err() != nil {
		t.Fatalf("context canceled when RunGoal returned: %v", eng.ctx.Err())
	}
	eng.events <- domain.TimelineEvent{SessionID: "s1", Kind: domain.EventSession}
	close(eng.events)
	for range events {
	}
	select {
	case <-eng.ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("deadline context not released after stream")
	}
}

// extenderEngine takes grants through the optional seam.
type extenderEngine struct {
	fakeEngine
	grants []int
}

func (e *extenderEngine) ExtendSteps(_ context.Context, _ string, additional int) (int, error) {
	e.grants = append(e.grants, additional)
	return 40 + additional, nil
}

// TestWrapperForwardsGrants (33): the Continue endpoint's seam reaches an
// engine that takes grants, and names the ones that cannot.
func TestWrapperForwardsGrants(t *testing.T) {
	ext := &extenderEngine{}
	w := &Wrapper{Engine: ext}
	n, err := w.ExtendSteps(context.Background(), "s", 8)
	if err != nil || n != 48 || len(ext.grants) != 1 || ext.grants[0] != 8 {
		t.Fatalf("grant = %d, %v, grants %v", n, err, ext.grants)
	}
	plain := &Wrapper{Engine: &fakeEngine{}}
	if _, err := plain.ExtendSteps(context.Background(), "s", 8); err == nil || !strings.Contains(err.Error(), "does not take grants") {
		t.Fatalf("an engine without the seam must be named: %v", err)
	}
}
