package apiconformance

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	c "zbot/daemon/apiclient"
)

// scenarioResearchOneSchema (23): a goal run through the research path
// against a scripted fake model the product reaches over loopback. On the
// einohand build the model is offered EXACTLY one tool definition (bash)
// and its `karta help` call comes back as a tool row under `bash`; on the
// eino build the same run completes (the fake answers without a tool, since
// that build offers no bash). The intent analysis is answered with a 500:
// its failure is a valid run state, so the engine runs either way.
func scenarioResearchOneSchema(ctx context.Context, d *Driver) error {
	defer func() { _ = os.Remove(filepath.Join(d.daemon.home, "config", "providers", "fake.yaml")) }()
	srv, seen := startOneSchemaModel()
	defer srv.Close()
	// a provider the product can reach: the fake model over loopback
	if err := oneSchemaProvider(d, srv.URL); err != nil {
		return err
	}
	if err := waitForProvider(ctx, d, "fake", srv.URL); err != nil {
		return err
	}

	title := "one schema"
	created, err := d.Client.CreateSessionWithResponse(ctx, c.CreateSessionJSONRequestBody{Title: &title})
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	if created.JSON201 == nil {
		return fmt.Errorf("create session: status %s", status(created.HTTPResponse))
	}
	session := created.JSON201.Id
	r, err := d.Client.SendChatMessageWithResponse(ctx, c.SendChatMessageJSONRequestBody{Model: "fake/m", Text: "list what you can do", SessionId: &session})
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	if r.JSON200 == nil {
		if r.JSON502 != nil {
			return fmt.Errorf("the research run failed: %s", r.JSON502.Error.Message)
		}
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	counts, bashCalls := seen.snapshot()
	var toolRows int
	for _, m := range r.JSON200.Messages {
		if m.Role == "tool" && m.ToolName != nil && *m.ToolName == "bash" {
			toolRows++
			if !strings.Contains(m.Content, "Karta capabilities") {
				return fmt.Errorf("the bash tool row does not read as karta help's answer: %q", m.Content)
			}
		}
	}
	if Target() == "product-hand" {
		if len(counts) == 0 {
			return fmt.Errorf("the hand build never reached the fake model with a bash tool")
		}
		for _, n := range counts {
			if n != 1 {
				return fmt.Errorf("the einohand build offered %d tool definitions; the run must offer exactly one", n)
			}
		}
		if bashCalls < 2 || toolRows < 1 {
			return fmt.Errorf("the one-schema run did not complete its karta help round: %d bash requests, %d tool rows", bashCalls, toolRows)
		}
	}
	return nil
}

// scenarioResearchShellByDefault (20): a research run on the hand build
// whose scripted model runs a PLAIN command and then a ward verb. The
// plain command executes as the `shell` capability (no ward_required
// refusal); `karta ward list` executes as `ward_list`. On the eino build
// the same run completes (no bash offered there).
func scenarioResearchShellByDefault(ctx context.Context, d *Driver) error {
	defer func() { _ = os.Remove(filepath.Join(d.daemon.home, "config", "providers", "fake.yaml")) }()
	step := 0
	analysisCalls := 0 // requests with no tools: the intent analysis (28: none on the hand build)
	systemPrompt := "" // the run's first system message: the budget and the hand protocol are told there
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.Error(w, "not a chat completion", http.StatusNotFound)
			return
		}
		var req struct {
			Tools []struct {
				Function struct{ Name string } `json:"function"`
			} `json:"tools"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		hasBash := false
		for _, t := range req.Tools {
			if t.Function.Name == "bash" {
				hasBash = true
			}
		}
		mu.Lock()
		defer mu.Unlock()
		if hasBash && systemPrompt == "" {
			for _, m := range req.Messages {
				if m.Role == "system" {
					systemPrompt = m.Content
					break
				}
			}
		}
		if !hasBash {
			// eino's run, or the intent analysis (no tools): finish plainly / fail the analysis
			if len(req.Tools) == 0 {
				analysisCalls++
				http.Error(w, "analysis unavailable in this scenario", http.StatusInternalServerError)
				return
			}
			writeCompletion(w, "done", nil, "stop")
			return
		}
		step++
		switch step {
		case 1:
			writeCompletion(w, "", []map[string]any{{"id": "call_ls", "type": "function", "function": map[string]any{"name": "bash",
				"arguments": mustJSON(map[string]string{"command": "echo shell-by-default > marker.txt && cat marker.txt", "description": "A plain command, no ward"})}}}, "tool_calls")
		case 2:
			writeCompletion(w, "", []map[string]any{{"id": "call_wards", "type": "function", "function": map[string]any{"name": "bash",
				"arguments": mustJSON(map[string]string{"command": "karta ward list", "description": "List the wards"})}}}, "tool_calls")
		case 3:
			// a script that calls karta: the real shim, the `karta` client
			// beside the product, the run's bridge, the engine's help — end to end
			writeCompletion(w, "", []map[string]any{{"id": "call_script", "type": "function", "function": map[string]any{"name": "bash",
				"arguments": mustJSON(map[string]string{"command": "echo \"$(karta help | head -c 24)\"", "description": "A script calling karta"})}}}, "tool_calls")
		default:
			writeCompletion(w, "done: the shell is the default", nil, "stop")
		}
	}))
	defer srv.Close()
	if err := os.MkdirAll(filepath.Join(d.daemon.home, "config", "providers"), 0o755); err != nil {
		return err
	}
	yaml := "name: fake\ntype: openai-compatible\nbase_url: " + srv.URL + "/v1\napi_key: \"\"\n"
	if err := os.WriteFile(filepath.Join(d.daemon.home, "config", "providers", "fake.yaml"), []byte(yaml), 0o644); err != nil {
		return err
	}
	if err := waitForProvider(ctx, d, "fake", srv.URL); err != nil {
		return err
	}
	title := "shell by default"
	created, err := d.Client.CreateSessionWithResponse(ctx, c.CreateSessionJSONRequestBody{Title: &title})
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	if created.JSON201 == nil {
		return fmt.Errorf("create session: status %s", created.HTTPResponse.Status)
	}
	r, err := d.Client.SendChatMessageWithResponse(ctx, c.SendChatMessageJSONRequestBody{Model: "fake/m", Text: "show me the shell works", SessionId: &created.JSON201.Id})
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	if r.JSON200 == nil {
		return fmt.Errorf("send: status %s", r.HTTPResponse.Status)
	}
	var shellRow, wardRow, scriptRow, markerRow int
	for _, m := range r.JSON200.Messages {
		if m.Role == "tool" && m.ToolName != nil {
			if *m.ToolName == "shell" {
				shellRow++
				if strings.Contains(m.Content, "ward_required") || strings.Contains(m.Content, "WARNING: sonic") {
					return fmt.Errorf("a shell row carries a refusal or startup noise: %q", m.Content)
				}
			}
			if *m.ToolName == "shell" && strings.Contains(m.Content, "shell-by-default") {
				markerRow++
			}
			if *m.ToolName == "wards" { // `karta ward list` is the ward index (20)
				wardRow++
			}
		}
	}
	var rowsDebug strings.Builder
	for i, m := range r.JSON200.Messages {
		fmt.Fprintf(&rowsDebug, "\n  row %d role=%s tool=%v content=%.200q", i, m.Role, m.ToolName, m.Content)
	}
	// the script's own step: a `shell` row whose output carries karta help's
	// first words — the bridge answered through the real client
	for _, m := range r.JSON200.Messages {
		if m.Role == "tool" && m.ToolName != nil && *m.ToolName == "shell" && strings.Contains(m.Content, "Karta capabilities") {
			scriptRow++
		}
	}
	if Target() == "product-hand" && (shellRow != 2 || wardRow != 1 || scriptRow != 1 || markerRow != 1) {
		return fmt.Errorf("the hand build's run: shell rows %d (want 2: the plain command and the script), marker rows %d, ward index rows %d, script rows %d%s", shellRow, markerRow, wardRow, scriptRow, rowsDebug.String())
	}
	mu.Lock()
	analysed := analysisCalls
	mu.Unlock()
	if Target() == "product-hand" && analysed != 0 {
		return fmt.Errorf("the hand build made %d analysis call(s) before the run — 28 retired the analyst there", analysed)
	}
	if Target() == "product-hand" {
		// what the model is told instead: the budget, and the ward guidance
		// as text (a ward is for work worth keeping; work by script)
		for _, want := range []string{"<budget>\nStep budget: ", "</budget>", "<protocol>", "Do the work by script", "karta ward create"} {
			if !strings.Contains(systemPrompt, want) {
				return fmt.Errorf("the hand build's system prompt lacks %q", want)
			}
		}
		if strings.Contains(systemPrompt, "<task_analysis>") {
			return fmt.Errorf("the hand build's system prompt carries a task analysis without an analyst")
		}
		// the Timeline's durable row, replayed by a fresh stream
		if err := analysisBypassedRow(ctx, d, created.JSON201.Id); err != nil {
			return err
		}
		log.Printf("apiconformance: research.shell-by-default: analysis bypassed on the hand build (no analysis call reached the model)")
	}
	return nil
}

// scenarioChatShellByDefault (20): a Quick Chat exchange on the hand
// build whose scripted model runs a PLAIN command — it executes as the
// `shell` capability in the chat's run directory (no ward, no bridge),
// the tool row carries the command's output and no ward_use refusal.
func scenarioChatShellByDefault(ctx context.Context, d *Driver) error {
	defer func() { _ = os.Remove(filepath.Join(d.daemon.home, "config", "providers", "fake.yaml")) }()
	step := 0
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.Error(w, "not a chat completion", http.StatusNotFound)
			return
		}
		var req struct {
			Tools []struct {
				Function struct{ Name string } `json:"function"`
			} `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		hasBash := false
		for _, t := range req.Tools {
			if t.Function.Name == "bash" {
				hasBash = true
			}
		}
		mu.Lock()
		defer mu.Unlock()
		if !hasBash {
			writeCompletion(w, "done", nil, "stop")
			return
		}
		step++
		if step == 1 {
			writeCompletion(w, "", []map[string]any{{"id": "call_echo", "type": "function", "function": map[string]any{"name": "bash",
				"arguments": mustJSON(map[string]string{"command": "echo plain-in-chat", "description": "a plain command in chat"})}}}, "tool_calls")
			return
		}
		writeCompletion(w, "ran it", nil, "stop")
	}))
	defer srv.Close()
	if err := oneSchemaProvider(d, srv.URL); err != nil {
		return err
	}
	if err := waitForProvider(ctx, d, "fake", srv.URL); err != nil {
		return err
	}
	r, err := d.Client.SendChatMessageWithResponse(ctx, c.SendChatMessageJSONRequestBody{Model: "fake/m", Text: "run a plain command"})
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	if r.JSON200 == nil {
		if r.JSON502 != nil {
			return fmt.Errorf("the chat exchange failed: %s", r.JSON502.Error.Message)
		}
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	if Target() != "product-hand" {
		return nil
	}
	shellRow := 0
	for _, m := range r.JSON200.Messages {
		if m.Role == "tool" && m.ToolName != nil && *m.ToolName == "shell" {
			shellRow++
			if !strings.Contains(m.Content, "plain-in-chat") || strings.Contains(m.Content, "ward_use") {
				return fmt.Errorf("the chat's plain command did not run: %q", m.Content)
			}
		}
	}
	if shellRow != 1 {
		return fmt.Errorf("the hand build's chat exchange: shell rows %d, want 1", shellRow)
	}
	return nil
}

func writeCompletion(w http.ResponseWriter, content string, calls []map[string]any, finish string) {
	msg := map[string]any{"role": "assistant", "content": content}
	if len(calls) > 0 {
		msg["tool_calls"] = calls
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id": "chatcmpl-fake", "object": "chat.completion", "created": 1, "model": "m",
		"choices": []map[string]any{{"index": 0, "message": msg, "finish_reason": finish}},
		"usage":   map[string]int{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15},
	})
}

// waitForProvider waits for the provider to be listed AT the given base
// URL: a listing of the same name from an earlier scenario (a dead fake
// model's port) is stale, not loaded.
func waitForProvider(ctx context.Context, d *Driver, provider, baseURL string) error {
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		r, err := d.Raw.ListProviders(ctx)
		if err == nil && r.StatusCode == http.StatusOK {
			var body struct {
				Providers []struct {
					Name    string `json:"name"`
					BaseURL string `json:"base_url"`
				} `json:"providers"`
			}
			if json.NewDecoder(r.Body).Decode(&body) == nil {
				for _, p := range body.Providers {
					got := strings.TrimSuffix(p.BaseURL, "/")
					if p.Name == provider && (got == baseURL || got == baseURL+"/v1") {
						return nil
					}
				}
			}
		}
		_ = r.Body.Close()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return fmt.Errorf("provider %q at %q was not listed within 15s", provider, baseURL)
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// oneSchemaModel answers a request carrying a bash tool with a karta help
// call once, then a final answer; a request with typed tools (the eino
// build) with a plain answer; a request with no tools (the intent
// analysis) with 500 — its failure is a valid run state. It records every
// request's tool count and bash-tool request count.
type oneSchemaModel struct {
	mu         sync.Mutex
	toolCounts []int
	bashCalls  int
}

func (m *oneSchemaModel) snapshot() ([]int, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]int(nil), m.toolCounts...), m.bashCalls
}

func startOneSchemaModel() (*httptest.Server, *oneSchemaModel) {
	m := &oneSchemaModel{}
	help := map[string]any{"command": "karta help", "description": "List the verbs this run may use"}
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
			Tools []struct {
				Function struct {
					Name string `json:"name"`
				} `json:"function"`
			} `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		hasBash := false
		for _, t := range req.Tools {
			if t.Function.Name == "bash" {
				hasBash = true
			}
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		switch {
		case hasBash:
			m.toolCounts = append(m.toolCounts, len(req.Tools))
			m.bashCalls++
			if m.bashCalls == 1 {
				writeCompletion(w, "", []map[string]any{{"id": "call_help", "type": "function", "function": map[string]any{"name": "bash", "arguments": mustJSON(help)}}}, "tool_calls")
				return
			}
			writeCompletion(w, "done: listed what I can use", nil, "stop")
		case len(req.Tools) > 0:
			writeCompletion(w, "done", nil, "stop")
		default:
			http.Error(w, "analysis unavailable in this scenario", http.StatusInternalServerError)
		}
	})), m
}

// oneSchemaProvider writes a provider file the product loads (loopback).
func oneSchemaProvider(d *Driver, url string) error {
	if err := os.MkdirAll(filepath.Join(d.daemon.home, "config", "providers"), 0o755); err != nil {
		return err
	}
	yaml := "name: fake\ntype: openai-compatible\nbase_url: " + url + "/v1\napi_key: \"\"\n"
	return os.WriteFile(filepath.Join(d.daemon.home, "config", "providers", "fake.yaml"), []byte(yaml), 0o644)
}

// scenarioChatOneSchema (24): the same proof on Quick Chat — under the hand
// build the lean exchange offers exactly one tool definition and its
// karta help round is a tool row; under eino the exchange completes.
func scenarioChatOneSchema(ctx context.Context, d *Driver) error {
	defer func() { _ = os.Remove(filepath.Join(d.daemon.home, "config", "providers", "fake.yaml")) }()
	srv, seen := startOneSchemaModel()
	defer srv.Close()
	if err := oneSchemaProvider(d, srv.URL); err != nil {
		return err
	}
	if err := waitForProvider(ctx, d, "fake", srv.URL); err != nil {
		return err
	}
	r, err := d.Client.SendChatMessageWithResponse(ctx, c.SendChatMessageJSONRequestBody{Model: "fake/m", Text: "list what you can do"})
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}
	if r.JSON200 == nil {
		if r.JSON502 != nil {
			return fmt.Errorf("the chat exchange failed: %s", r.JSON502.Error.Message)
		}
		return fmt.Errorf("status %s", status(r.HTTPResponse))
	}
	counts, bashCalls := seen.snapshot()
	if Target() == "product-hand" {
		if len(counts) == 0 {
			return fmt.Errorf("the hand build's chat exchange never reached the fake model with a bash tool")
		}
		for _, n := range counts {
			if n != 1 {
				return fmt.Errorf("the chat exchange offered %d tool definitions; the hand build must offer exactly one", n)
			}
		}
		toolRows := 0
		for _, m := range r.JSON200.Messages {
			if m.Role == "tool" && m.ToolName != nil && *m.ToolName == "bash" {
				toolRows++
				if !strings.Contains(m.Content, "Karta capabilities") {
					return fmt.Errorf("the bash tool row does not read as karta help's answer: %q", m.Content)
				}
			}
		}
		if bashCalls < 2 || toolRows < 1 {
			return fmt.Errorf("the one-schema chat exchange did not complete its karta help round: %d bash requests, %d tool rows", bashCalls, toolRows)
		}
	}
	return nil
}
