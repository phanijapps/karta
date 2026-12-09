//go:build einohand

package boot

// The hand build's session hosts (20): one sticky ward host per session
// over the product's ward provider, created lazily; an enter binds the
// session row (a restart re-enters the bound ward through the research
// path's ensureWard) and emits ward_entered / ward_created durable-first,
// as the first engine's adapter and the chat plane do. Each run's
// capabilities are the research plane's plus the session host's tools
// (never `wards`, the chat-only index), and each session gets a run
// directory under the home — the shell's working directory when no ward
// is entered, and the `karta` shim's home.

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"sync"
	"time"

	zbotstore "zbot/shard/engine/store"
	"zbot/zh/domain"
	"zbot/zh/eventbus"
)

type wardHosts struct {
	provider domain.WardProvider
	db       *zbotstore.Store
	bus      *eventbus.Bus
	home     string

	mu    sync.Mutex
	hosts map[string]domain.WardHost
}

func newWardHosts(provider domain.WardProvider, db *zbotstore.Store, bus *eventbus.Bus, home string) *wardHosts {
	return &wardHosts{provider: provider, db: db, bus: bus, home: home, hosts: map[string]domain.WardHost{}}
}

// host returns the session's sticky host, created on first use with the
// run-directory policy and the transition hook (binding + events).
func (w *wardHosts) host(sessionID string) domain.WardHost {
	if w.provider == nil {
		return nil // no ward provider (the bare daemon): no hosts, no ward tools
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if h, ok := w.hosts[sessionID]; ok {
		return h
	}
	h := w.provider.NewHost()
	if rh, ok := h.(interface{ SetRunDir(func(string) string) }); ok {
		rh.SetRunDir(w.runDir)
	}
	h.SetOnTransition(func(tr domain.WardTransition) { w.transition(sessionID, tr) })
	w.hosts[sessionID] = h
	return h
}

// transition binds the session and emits the ward event durable-first.
func (w *wardHosts) transition(sessionID string, tr domain.WardTransition) {
	if err := w.db.SetSessionWard(sessionID, tr.Ward); err != nil {
		log.Printf("einohand: session %s ward binding %q failed: %v", sessionID, tr.Ward, err)
	}
	kind, text := domain.EventWardEntered, "entered ward "+tr.Ward
	if tr.Previous != "" {
		text = "switched ward " + tr.Previous + " → " + tr.Ward
	}
	if tr.Created {
		kind, text = domain.EventWardCreated, "created ward "+tr.Ward
	}
	payload := &domain.WardEventPayload{Ward: tr.Ward, Archetype: tr.Archetype, Previous: tr.Previous, Digest: tr.Digest}
	id := fmt.Sprintf("evt-ward-%d", time.Now().UnixNano())
	execID := "exec-root-" + sessionID
	raw, _ := json.Marshal(map[string]any{"text": text, "agent": domain.AgentRoot, "ward": payload})
	_ = w.db.AppendEvent(zbotstore.Event{ID: id, SessionID: sessionID, ExecutionID: execID, Kind: string(kind), Payload: string(raw)}) //nolint:errcheck // best-effort durable-first, like the chat plane's
	if w.bus != nil {
		_ = w.bus.Publish(context.Background(), domain.TimelineEvent{ //nolint:errcheck // fire-and-forget after the durable append // ctx-ok: fire-and-forget
			ID: id, SessionID: sessionID, ExecutionID: execID, Agent: domain.AgentRoot, Kind: kind, Text: text, Ward: payload, Timestamp: time.Now().UTC(),
		})
	}
}

// ensure re-enters a session's bound ward (the research path calls it at
// run start; a restart re-enters from the binding).
func (w *wardHosts) ensure(ctx context.Context, sessionID, ward string) error {
	h := w.host(sessionID)
	if h == nil {
		return fmt.Errorf("einohand: no ward provider: cannot enter ward %q", ward)
	}
	_, err := h.Reenter(ctx, ward)
	return err
}

// active names the session's active ward ("" = none).
func (w *wardHosts) active(sessionID string) string {
	h := w.host(sessionID)
	if h == nil {
		return ""
	}
	if v := h.Active(); v != nil {
		return v.Name
	}
	return ""
}

// runDir is the session's run directory under the home.
func (w *wardHosts) runDir(sessionID string) string {
	return filepath.Join(w.home, "runs", sessionID)
}

// toolsFor is the run's capability provider for a session: the research
// plane's capabilities plus the session host's tools (the ward tools and
// the shell; never `wards`, the chat-only index).
func (w *wardHosts) toolsFor(caps *domain.CapabilityRegistry) func(string) domain.Provider {
	return func(sessionID string) domain.Provider {
		var tools []domain.Tool
		tools = append(tools, caps.ProviderFor(domain.PlaneResearch).Tools()...)
		h := w.host(sessionID)
		if h == nil {
			return staticProvider{tools}
		}
		for _, t := range h.Tools().Provider().Tools() {
			if t.Def().Name != "wards" {
				tools = append(tools, t)
			}
		}
		return staticProvider{domain.DedupeTools(tools)}
	}
}
