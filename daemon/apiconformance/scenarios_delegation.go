package apiconformance

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	c "zbot/daemon/apiclient"
	_ "zbot/shard/engine/store" // registers the sqlite driver the daemon writes through
)

// scenarioResearchDelegation (40): a research run whose scripted model
// delegates a review to a described agent — `karta delegate run` starts a
// CHILD: a separate execution in the same session under that agent, with
// its own context; `karta delegate wait` returns its answer; the
// delegation is on the Timeline. The proof that the wiring reaches the
// product: the config's hold, the roster, the engine, the rows.

// delegationChildMark ends a child's system prompt (the engine's own words).
const delegationChildMark = "You are a delegated specialist in a Karta session."

var delegationID = regexp.MustCompile(`(exec-child-[\w-]+)`)

type delegationModel struct {
	mu          sync.Mutex
	parentCalls int
	childCalls  int
}

func (m *delegationModel) counts() (int, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.parentCalls, m.childCalls
}

func startDelegationModel() (*httptest.Server, *delegationModel) {
	m := &delegationModel{}
	call := func(id, command string) []map[string]any {
		return []map[string]any{{"id": id, "type": "function", "function": map[string]any{"name": "bash", "arguments": mustJSON(map[string]any{"command": command, "description": "test"})}}}
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			if strings.HasSuffix(r.URL.Path, "/models") {
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(`{"object":"list","data":[{"id":"m","object":"model"}]}`)); err != nil {
					return
				}
				return
			}
			http.Error(w, "not a chat completion", http.StatusNotFound)
			return
		}
		var req struct {
			Messages []struct {
				Role       string `json:"role"`
				Content    string `json:"content"`
				ToolCallID string `json:"tool_call_id"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		child, lastTool := false, ""
		for _, msg := range req.Messages {
			if msg.Role == "system" && strings.Contains(msg.Content, delegationChildMark) {
				child = true
			}
			if msg.Role == "tool" {
				lastTool = msg.Content
			}
		}
		if child {
			m.childCalls++
			writeCompletion(w, "the review: three flaws", nil, "stop")
			return
		}
		m.parentCalls++
		switch m.parentCalls {
		case 1:
			writeCompletion(w, "", call("c_run", "karta delegate run --agent reviewer-agent -- review the plan"), "tool_calls")
		case 2:
			id := delegationID.FindString(lastTool)
			if id == "" {
				http.Error(w, "no child id in the run's result", http.StatusInternalServerError)
				return
			}
			writeCompletion(w, "", call("c_wait", "karta delegate wait "+id+" --timeout 60"), "tool_calls")
		default:
			writeCompletion(w, "root: got the review", nil, "stop")
		}
	})), m
}

func scenarioResearchDelegation(ctx context.Context, d *Driver) error {
	defer func() { _ = os.Remove(filepath.Join(d.daemon.home, "config", "providers", "fake.yaml")) }()
	srv, model := startDelegationModel()
	defer srv.Close()
	if err := oneSchemaProvider(d, srv.URL); err != nil {
		return err
	}
	if err := waitForProvider(ctx, d, "fake", srv.URL); err != nil {
		return err
	}
	title := "delegated review"
	created, err := d.Client.CreateSessionWithResponse(ctx, c.CreateSessionJSONRequestBody{Title: &title})
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	if created.JSON201 == nil {
		return fmt.Errorf("create session: status %s", status(created.HTTPResponse))
	}
	session := created.JSON201.Id
	r, err := d.Client.SendChatMessageWithResponse(ctx, c.SendChatMessageJSONRequestBody{Model: "fake/m", Text: "get the plan reviewed", SessionId: &session})
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	if r.JSON200 == nil {
		if r.JSON502 != nil {
			return fmt.Errorf("the research run failed: %s", r.JSON502.Error.Message)
		}
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	var runRow, waitRow, rootAnswer string
	for _, m := range r.JSON200.Messages {
		if m.ToolName != nil && *m.ToolName == "delegate_run" {
			runRow = m.Content
		}
		if m.ToolName != nil && *m.ToolName == "delegate_wait" {
			waitRow = m.Content
		}
		if m.Role == "assistant" && (m.ToolCalls == nil || *m.ToolCalls == "") && m.Content != "" {
			rootAnswer = m.Content
		}
	}
	if !strings.Contains(runRow, "started exec-child-") || !strings.Contains(waitRow, "the review: three flaws") || !strings.Contains(rootAnswer, "root: got the review") {
		return fmt.Errorf("run = %q; wait = %q; root answer = %q", runRow, waitRow, rootAnswer)
	}
	parentCalls, childCalls := model.counts()
	if parentCalls != 3 || childCalls != 1 {
		return fmt.Errorf("model calls: parent %d, child %d; want 3 and 1", parentCalls, childCalls)
	}
	return delegationRows(d.daemon.home, session)
}

// delegationRows reads the daemon's own record: the child execution tied
// to the root's, and the delegation on the Timeline.
func delegationRows(home, session string) error {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(home, "data", "zbot.db")+"?mode=ro")
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	var child, agent, childStatus string
	if err := db.QueryRow(`SELECT id, agent, status FROM executions WHERE session_id = ? AND parent_id = ?`, session, "exec-root-"+session).Scan(&child, &agent, &childStatus); err != nil {
		return fmt.Errorf("the session's child execution: %w", err)
	}
	if agent != "reviewer-agent" || childStatus != "completed" {
		return fmt.Errorf("child %s: agent %q, status %q", child, agent, childStatus)
	}
	for _, kind := range []string{"delegation_started", "delegation_completed"} {
		var payload string
		if err := db.QueryRow(`SELECT payload FROM timeline_events WHERE session_id = ? AND kind = ? ORDER BY rowid DESC LIMIT 1`, session, kind).Scan(&payload); err != nil {
			return fmt.Errorf("no %s event: %w", kind, err)
		}
		if !strings.Contains(payload, child) {
			return fmt.Errorf("the %s event does not name the child %s: %s", kind, child, payload)
		}
	}
	var childRows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM messages WHERE session_id = ? AND execution_id = ? AND role = 'assistant'`, session, child).Scan(&childRows); err != nil {
		return fmt.Errorf("the child's rows: %w", err)
	}
	if childRows == 0 {
		return fmt.Errorf("the child %s wrote no row", child)
	}
	return nil
}
