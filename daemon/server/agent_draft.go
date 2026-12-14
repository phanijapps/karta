package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"zbot/daemon/server/apigen"
	"zbot/engine/einohand/lib/modelrouting"
	"zbot/engine/einohand/lib/providers"
	"zbot/zh/domain"
)

// DraftAgentInstructions asks the default model for editable sections, without saving anything.
func (s *Server) DraftAgentInstructions(w http.ResponseWriter, r *http.Request) {
	var req apigen.AgentDraftRequest
	if !decodeBoundedJSON(w, r, 64<<10, &req) {
		return
	}
	req.Goal = strings.TrimSpace(req.Goal)
	if req.Goal == "" || len(req.Goal) > 2048 || len(derefStr(req.Notes)) > 8192 {
		writeError(w, http.StatusBadRequest, "invalid_draft_input", "Enter a goal of up to 2,048 bytes and notes of up to 8,192 bytes.")
		return
	}
	if s.db == nil || s.store == nil {
		writeError(w, http.StatusConflict, "default_model_unavailable", "Choose a default model or write the instructions yourself.")
		return
	}
	ref, err := s.db.DefaultModel()
	provider, model, found := strings.Cut(ref, "/")
	if err != nil || !found || provider == "" || model == "" {
		writeError(w, http.StatusConflict, "default_model_unavailable", "Choose a default model or write the instructions yourself.")
		return
	}
	localRequired, err := s.setupDraftLocality(r, req)
	if err != nil {
		writeError(w, http.StatusConflict, "ward_model_policy", err.Error())
		return
	}
	if ward := derefStr(req.Ward); ward != "" {
		if s.wards == nil {
			writeError(w, http.StatusBadRequest, "ward_unavailable", "Ward storage is unavailable.")
			return
		}
		detail, err := s.wards.Detail(r.Context(), ward)
		if err != nil || (detail.Info.Location != nil && detail.Info.Location.Orphaned) {
			writeError(w, http.StatusConflict, "ward_unavailable", "Link this ward before drafting instructions.")
			return
		}
		local, err := s.wards.LocalOnlyWard(ward)
		if err != nil {
			writeError(w, http.StatusConflict, "ward_model_policy", "Karta could not read this ward’s model policy.")
			return
		}
		localRequired = localRequired || local
	}
	if path := derefStr(req.AdoptPath); path != "" {
		policy, ok := s.wards.(domain.WardLinkPolicy)
		if !ok || len(path) > 4096 {
			writeError(w, http.StatusBadRequest, "ward_unavailable", "Enter an existing folder to check its model policy.")
			return
		}
		local, err := policy.LocalOnlyFolder(path)
		if err != nil {
			writeError(w, http.StatusConflict, "ward_model_policy", "Karta could not read the folder’s model policy.")
			return
		}
		localRequired = localRequired || local
	}
	ctx, cancel := context.WithTimeout(r.Context(), 50*time.Second)
	defer cancel()
	cfg, token, err := s.store.ResolvedLookup(ctx, provider)
	if err != nil {
		writeError(w, http.StatusConflict, "default_model_unavailable", "The default model is unavailable. You can write the instructions yourself.")
		return
	}
	if localRequired && modelrouting.ResolvedModelTier(s.catalog, cfg, model) != "local" {
		writeError(w, http.StatusConflict, "ward_model_policy", "This ward requires a local model to draft instructions.")
		return
	}
	input, _ := json.Marshal(struct {
		Goal  string `json:"goal"`
		Notes string `json:"notes"`
	}{req.Goal, derefStr(req.Notes)})
	msgs := []providers.ChatMessage{
		{Role: "system", Content: "Draft concise, editable instructions for a local work agent based on the supplied goal and notes. Return a JSON object with three nonempty strings: procedures (standing rules), workflow (ordered steps), and error_handling (recovery and escalation). Use Markdown inside each string. Do not make assumptions about available tools or permissions."},
		{Role: "user", Content: string(input)},
	}
	client := providers.NewChatClient()
	if localRequired {
		client.HTTP.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	}
	res, err := client.ChatCompletion(ctx, cfg, model, token, msgs, nil)
	var draft apigen.AgentDraft
	if err != nil || !parseAgentDraft(res.Message.Content, &draft) {
		writeError(w, http.StatusBadGateway, "draft_unavailable", "The model did not return a usable draft. Retry or continue writing manually.")
		return
	}
	writeJSON(w, http.StatusOK, draft)
}

func parseAgentDraft(content string, draft *apigen.AgentDraft) bool {
	content = strings.TrimSpace(content)
	if strings.HasSuffix(content, "```") {
		for _, prefix := range []string{"```json", "```"} {
			if rest, ok := strings.CutPrefix(content, prefix); ok {
				content = strings.TrimSpace(strings.TrimSuffix(rest, "```"))
				break
			}
		}
	}
	if json.Unmarshal([]byte(content), draft) != nil {
		return false
	}
	for _, section := range []*string{&draft.Procedures, &draft.Workflow, &draft.ErrorHandling} {
		*section = strings.TrimSpace(*section)
		if *section == "" || len(*section) > 8192 {
			return false
		}
	}
	return true
}
