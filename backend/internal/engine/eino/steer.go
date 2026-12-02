package eino

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"

	"zbot/backend/internal/domain"
)

// Steer lets the user speak INTO a running agent: the message is queued
// per session and injected as a real user message before the next model
// call, so the model reads it mid-run and adjusts. It never interrupts a
// tool or a model call in flight — it lands at the next turn boundary —
// and it never edits history: the injected message persists like any user
// turn, so the transcript shows exactly what the user said and when.
//
// Scope: steering reaches the ROOT run of the session. A delegated child
// runs an isolated context under its own task; steering the root is what
// changes what happens next (the root can re-delegate). Children are not
// steered directly — their brief is the contract.

// SteerQueues holds the pending user messages per session. Safe for
// concurrent senders; drained by the run's middleware.
type SteerQueues struct {
	mu     sync.Mutex
	queues map[string][]*schema.Message
}

// NewSteerQueues returns an empty set of per-session steer queues.
func NewSteerQueues() *SteerQueues {
	return &SteerQueues{queues: map[string][]*schema.Message{}}
}

// Push queues a user message for the session's next model call. Returns
// the queue depth after the push.
func (q *SteerQueues) Push(sessionID, text string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.queues[sessionID] = append(q.queues[sessionID], schema.UserMessage(text))
	return len(q.queues[sessionID])
}

// Drain returns and clears the pending messages for a session (nil when none).
func (q *SteerQueues) Drain(sessionID string) []*schema.Message {
	q.mu.Lock()
	defer q.mu.Unlock()
	msgs := q.queues[sessionID]
	delete(q.queues, sessionID)
	return msgs
}

// Len reports the pending count for a session.
func (q *SteerQueues) Len(sessionID string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.queues[sessionID])
}

// steerMW injects queued user messages before the model call. Ordered
// FIRST among the BeforeModel hooks so the rest (reduction, budget,
// reclaim, usage) see the injected turn and size the request with it.
type steerMW struct {
	adk.BaseChatModelAgentMiddleware
	queues  *SteerQueues
	session string
	emit    emitFunc
	in      runInput
	// persist writes the injected message as a durable user row before the
	// model reads it (durable-first, like the opening goal). nil in tests
	// that don't care about the transcript.
	persist func(m *schema.Message)
	// onlyRoot: children never inject (their brief is the contract).
	onlyRoot bool
}

func (m *steerMW) BeforeModelRewriteState(ctx context.Context, state *adk.ChatModelAgentState, _ *adk.ModelContext) (context.Context, *adk.ChatModelAgentState, error) {
	if m.onlyRoot && m.in.isChild {
		return ctx, state, nil
	}
	msgs := m.queues.Drain(m.session)
	if len(msgs) == 0 {
		return ctx, state, nil
	}
	// Durable-first: write each injected message as a user row BEFORE the
	// model reads it, so the transcript shows what the user said even if
	// the run dies mid-call. The row is the record; the injection is the
	// model's copy of it.
	if m.persist != nil {
		for _, msg := range msgs {
			m.persist(msg)
		}
	}
	// Inject as user messages at the END of the working history: the model
	// reads them as the user speaking now, after everything so far. They
	// persist (no stripping) — the transcript must show the steer.
	state.Messages = append(state.Messages, msgs...)
	if m.emit != nil {
		m.emit(domain.EventAgentStep, "engine: user steered the run — message injected before this model call")
	}
	return ctx, state, nil
}

// Steer queues a user message for the session's active run; it is injected
// as a user turn before the run's next model call. Queuing succeeds even
// when no run is active (the next run picks it up at its first call), so
// a user who types just as a turn ends never loses the message.
// Steer queues a user message into the session's LIVE run. It requires a
// run that is actually in flight — the same fact Cancel uses — so a
// message can never sit queued against an idle session and poison the next
// turn (2026-12-01: a queued probe drained into a goal started minutes
// later). The caller gets a typed refusal and sends a normal turn instead.
func (a *Adapter) Steer(ctx context.Context, sessionID, text string) (int, error) {
	if sessionID == "" || strings.TrimSpace(text) == "" {
		return 0, fmt.Errorf("engine: steer requires a session and a message")
	}
	a.mu.Lock()
	_, live := a.cancels[sessionID]
	a.mu.Unlock()
	if !live {
		return 0, ErrNoLiveRun
	}
	n := a.steers.Push(sessionID, text)
	_ = ctx
	return n, nil
}

// ErrNoLiveRun is returned by Steer when the session has no run in flight.
var ErrNoLiveRun = errors.New("engine: no live run to steer")

// IsLive implements domain.AgentEngine: a run is live exactly when this
// session has a registered cancel — the same truth Steer and Cancel use.
func (a *Adapter) IsLive(sessionID string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, live := a.cancels[sessionID]
	return live
}
