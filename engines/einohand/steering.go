package einohand

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"zbot/shard/engine/store"
	"zbot/zh/domain"
)

// User steering, in the first engine's wire shapes: a queued agent_step,
// then dispatched / confirmed / undelivered session events carrying a
// steering payload — so the UI reads einohand runs like any other's.

type steerQueue struct {
	mu      sync.Mutex
	next    int
	entries []steerEntry
}

type steerEntry struct{ id, text string }

func newSteerQueue() *steerQueue { return &steerQueue{} }

func (q *steerQueue) push(text string) string {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.next++
	id := fmt.Sprintf("steer-%d-%d", time.Now().UnixNano(), q.next)
	q.entries = append(q.entries, steerEntry{id: id, text: text})
	return id
}

func (q *steerQueue) drain() []steerEntry {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := q.entries
	q.entries = nil
	return out
}

func (q *steerQueue) len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.entries)
}

// Steer queues user text for the run's next turn boundary; with no run in
// flight it returns the seam's ErrNoLiveRun.
func (e *Engine) Steer(ctx context.Context, sessionID, text string) (int, error) {
	if sessionID == "" || strings.TrimSpace(text) == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 65536 {
		return 0, fmt.Errorf("einohand: steer requires a session and valid text of at most 65536 characters")
	}
	e.mu.Lock()
	run := e.runs[sessionID]
	e.mu.Unlock()
	if run == nil {
		return 0, domain.ErrNoLiveRun
	}
	rc := run.runScope()
	rc.losses = run.losses
	id := run.steers.push(text)
	steering := &domain.SteeringEvent{SubmissionID: id, Status: "queued", Text: text}
	evt := &domain.TimelineEvent{Kind: domain.EventAgentStep, Steering: steering}
	e.emitEvent(ctx, rc, domain.EventAgentStep, "User steering queued", evt,
		map[string]any{"text": "User steering queued", "agent": rc.agent, "steering": steering})
	if e.deps.Store != nil {
		if err := e.deps.Store.AppendQueuedSteering(ctx, store.Event{ID: evt.ID, SessionID: sessionID, ExecutionID: rc.execID, Kind: string(evt.Kind), Payload: string(mustJSON(evt))}, ""); err != nil {
			return 0, fmt.Errorf("einohand: record queued steering: %w", err)
		}
	}
	return run.steers.len(), nil
}

var steeringText = map[string]string{
	"dispatched":  "User steering was included in a request sent to the model; no response observed yet",
	"confirmed":   "A model responded to a request containing the user steering",
	"undelivered": "User steering was not delivered before the run ended",
}

// steeringOutcome records one delivery transition.
func (e *Engine) steeringOutcome(ctx context.Context, rc runScope, en steerEntry, status string) {
	text := steeringText[status]
	steering := &domain.SteeringEvent{SubmissionID: en.id, Status: status, Text: en.text}
	evt := &domain.TimelineEvent{Kind: domain.EventSession, Steering: steering}
	e.emitEvent(ctx, rc, domain.EventSession, text, evt, map[string]any{"text": text, "agent": rc.agent, "steering": steering})
	if e.deps.Store != nil {
		rc.losses.add("steering outcome", e.deps.Store.AppendSteeringOutcome(ctx, store.Event{ID: evt.ID, SessionID: rc.sessionID, ExecutionID: rc.execID, Kind: string(evt.Kind), Payload: string(mustJSON(evt))}))
	}
}

func (r *liveRun) runScope() runScope {
	return runScope{sessionID: r.sessionID, execID: r.execID, agent: r.agent, losses: r.losses}
}
