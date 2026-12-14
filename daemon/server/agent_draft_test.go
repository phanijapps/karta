package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"zbot/engine/einohand/lib/providers"
	"zbot/engine/einohand/lib/store"
	"zbot/engine/einohand/lib/wardtest"
)

type draftPolicyVault struct {
	*wardtest.Provider
	localFolder bool
}

func (v draftPolicyVault) LocalOnlyFolder(string) (bool, error) {
	return v.localFolder, nil
}

func TestDraftAgentInstructionsChecksProspectiveWardBeforeModelCall(t *testing.T) {
	var requests atomic.Int32
	_, providerStore, harness := newTestDaemon(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		var input struct {
			Model    string                  `json:"model"`
			Messages []providers.ChatMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if r.URL.Path != "/v1/chat/completions" || input.Model != "draft-model" ||
			len(input.Messages) != 2 || !strings.Contains(input.Messages[1].Content, "Organize notes") {
			t.Errorf("unexpected model request: %s %+v", r.URL.Path, input)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": providers.ChatMessage{
				Role: "assistant", Content: `{"procedures":"Keep links.","workflow":"Sort by topic.","error_handling":"Ask before deleting."}`,
			}, "finish_reason": "stop"}},
		}); err != nil {
			t.Error(err)
		}
	}, nil)
	db, err := store.Open(filepath.Join(t.TempDir(), "draft.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	vault, err := wardtest.New(filepath.Join(t.TempDir(), "vault"))
	if err != nil {
		t.Fatal(err)
	}
	s := New(providerStore, nil, harness.catalog, nil, nil, nil, db, nil, nil, nil, draftPolicyVault{vault, true}, "test")
	h := s.Routes()
	post := func(body string) *httptest.ResponseRecorder {
		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "http://localhost/api/agents/draft", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(res, req)
		return res
	}
	goal := `{"goal":"Organize notes","notes":"Keep links"}`
	if noModel := post(goal); noModel.Code != http.StatusConflict || requests.Load() != 0 {
		t.Fatalf("without default: %d %s", noModel.Code, noModel.Body)
	}
	if err := db.SetDefaultModel("ollama/draft-model"); err != nil {
		t.Fatal(err)
	}
	blocked := post(`{"goal":"Organize notes","adopt_path":"/work/notes"}`)
	if blocked.Code != http.StatusConflict || requests.Load() != 0 {
		t.Fatalf("unverified local model should be blocked: %d %s, requests %d", blocked.Code, blocked.Body, requests.Load())
	}
	if draft := post(goal); draft.Code != http.StatusOK || requests.Load() != 1 || !strings.Contains(draft.Body.String(), "Sort by topic.") {
		t.Fatalf("draft: %d %s, requests %d", draft.Code, draft.Body, requests.Load())
	}
}
