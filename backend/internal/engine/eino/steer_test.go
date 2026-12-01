package eino

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/tools"
)

// steerGen records every request the model receives. Turn 1 runs a tool;
// turn 2 signals (so the test can steer between turns), waits for the
// steer to be queued, then answers. nil `tooled` = never wait (a run that
// is steered before it starts, or not at all).
type steerGen struct {
	mu       sync.Mutex
	requests [][]*schema.Message
	tooled   chan struct{}
	release  chan struct{}
}

func (g *steerGen) Generate(ctx context.Context, msgs []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	g.mu.Lock()
	g.requests = append(g.requests, msgs)
	n := len(g.requests)
	g.mu.Unlock()
	if n == 1 {
		// Announce the tool round on the way OUT of turn 1 so the test can
		// steer while the tool executes — before turn 2's BeforeModel hook.
		if g.tooled != nil {
			close(g.tooled)
			<-g.release // wait until the test has queued its steer
		}
		return &schema.Message{Role: schema.Assistant, ToolCalls: []schema.ToolCall{{ID: "c1", Type: "function", Function: schema.FunctionCall{Name: "probe", Arguments: `{}`}}}}, nil
	}
	return &schema.Message{Role: schema.Assistant, Content: "done"}, nil
}

func (g *steerGen) request(i int) []*schema.Message {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.requests[i]
}

func steerAdapter(t *testing.T, g *steerGen) *Adapter {
	t.Helper()
	a := newADKDelegating(t, g, nil)
	a.toolProv = &liveProvider{ts: []tools.Tool{namedTool{name: "probe", out: "small"}}}
	a.SetRunOptions(RunOptions{InputBudget: fixedBudget(func(_, _ string) int { return 20000 })})
	return a
}

// TestSteerLandsBeforeTheNextModelCall: a message queued while a run is
// between turns is injected as a USER message at the end of the next
// request — AFTER the tool results — and is visible to the model there.
func TestSteerLandsBeforeTheNextModelCall(t *testing.T) {
	t.Parallel()
	const sid = "steer-mid"
	g := &steerGen{tooled: make(chan struct{}), release: make(chan struct{})}
	a := steerAdapter(t, g)
	go func() {
		<-g.tooled
		if _, err := a.Steer(context.Background(), sid, "STEER-ME narrow to FY13"); err != nil {
			t.Errorf("steer: %v", err)
		}
		close(g.release)
	}()
	drainEvents(t, mustRun(t, a, domain.GoalRequest{SessionID: sid, Goal: sid, Model: "prov/m1"}))

	req := g.request(1) // the call AFTER the tool round
	var sawTool, sawSteer = -1, -1
	for i, m := range req {
		if m.Role == schema.Tool && sawTool < 0 {
			sawTool = i
		}
		if m.Role == schema.User && strings.Contains(m.Content, "STEER-ME") {
			sawSteer = i
		}
	}
	if sawSteer < 0 {
		t.Fatal("steer was not injected into the next model call")
	}
	if sawTool >= 0 && sawSteer < sawTool {
		t.Fatalf("steer landed before the tool result (user %d < tool %d)", sawSteer, sawTool)
	}
}

// TestSteerPersistsInTheTranscript: the injected message is a real user
// row — unlike the transient nudge, which is stripped after one call.
func TestSteerPersistsInTheTranscript(t *testing.T) {
	t.Parallel()
	const sid = "steer-persist"
	g := &steerGen{tooled: make(chan struct{}), release: make(chan struct{})}
	a := steerAdapter(t, g)
	go func() {
		<-g.tooled
		_, _ = a.Steer(context.Background(), sid, "STEER-PERSIST please narrow to FY13")
		close(g.release)
	}()
	drainEvents(t, mustRun(t, a, domain.GoalRequest{SessionID: sid, Goal: sid, Model: "prov/m1"}))
	rows, _ := a.st.Replay(sid, 0, 100)
	var found bool
	for _, r := range rows {
		if r.Role == "user" && strings.Contains(r.Content, "STEER-PERSIST") {
			found = true
		}
	}
	if !found {
		t.Fatal("steer must persist as a user row in the transcript")
	}
}

// TestSteerRefusesWithoutLiveRun: a message can never be queued against
// an idle session (2026-12-01: a queued probe drained into a goal started
// minutes later and the model stopped on the garbage). The caller gets
// ErrNoLiveRun and sends a normal turn instead.
func TestSteerRefusesWithoutLiveRun(t *testing.T) {
	t.Parallel()
	a := newADKDelegating(t, &routingGenerator{}, nil)
	n, err := a.Steer(context.Background(), "idle-session", "continue")
	if !errors.Is(err, ErrNoLiveRun) || n != 0 {
		t.Fatalf("idle steer must be refused with ErrNoLiveRun: %d %v", n, err)
	}
	if a.steers.Len("idle-session") != 0 {
		t.Fatal("refused steer must not be queued")
	}
}

func TestSteerRejectsBlank(t *testing.T) {
	t.Parallel()
	a := newADKDelegating(t, &routingGenerator{}, nil)
	if _, err := a.Steer(context.Background(), "s", "   "); err == nil {
		t.Fatal("blank steer must be rejected")
	}
	if _, err := a.Steer(context.Background(), "", "x"); err == nil {
		t.Fatal("missing session must be rejected")
	}
}
