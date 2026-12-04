package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"zbot/backend/alaya"
	einoengine "zbot/backend/internal/engine/eino"

	"zbot/backend/internal/chat"
	"zbot/backend/internal/config"
	"zbot/backend/internal/domain"
	"zbot/backend/internal/registry"
	zbotstore "zbot/backend/internal/store"
	"zbot/backend/internal/sysprompt"
	"zbot/backend/internal/wards"
)

// wireSessionModel wires the add-chat-modes session plumbing: the
// ward binder (every ward enter in the engine updates the session row
// — the sidebar re-groups; restarts re-enter from the binding) and the
// research path (research sessions run the engine pipeline in their
// own transcript — the chat IS the research surface).
func wireSessionModel(chatSvc *chat.Service, eng *einoengine.Adapter, runEngine domain.AgentEngine, db *zbotstore.Store) {
	eng.SetWardBinder(func(sessionID, ward string) {
		if err := db.SetSessionWard(sessionID, ward); err != nil {
			log.Printf("zbotd: session %s ward binding %q failed: %v", sessionID, ward, err)
		}
	})
	wireResearchPath(chatSvc, eng, runEngine, db)
}

// wardOrchestratorModel is the wrapper's per-ward orchestrator lookup:
// the session's bound ward's .zbot/config.yaml provider/model, or ""
// (inherit the picker default).
func wardOrchestratorModel(vault *wards.Vault, db *zbotstore.Store) func(sessionID string) string {
	return func(sessionID string) string {
		sess, err := db.Session(sessionID)
		if err != nil || sess == nil || sess.Ward == "" {
			return ""
		}
		dir := filepath.Join(vault.Root(), sess.Ward)
		return wards.ReadZbotConfig(dir).OrchestratorModel()
	}
}

func wardLocalOnly(vault *wards.Vault, db *zbotstore.Store, activeWard func(string) string) func(string) (bool, error) {
	return func(sessionID string) (bool, error) {
		if vault == nil || db == nil || sessionID == "" {
			return false, nil
		}
		sess, err := db.Session(sessionID)
		if err != nil {
			return false, err
		}
		actual := ""
		if activeWard != nil {
			actual = activeWard(sessionID)
		}
		if actual != "" && (sess == nil || sess.Ward != actual) {
			return false, fmt.Errorf("active ward does not match session binding")
		}
		if sess == nil {
			return false, nil
		}
		tainted, err := db.SessionLocalOnly(sessionID)
		if err != nil {
			return false, err
		}
		if sess.Ward == "" {
			return tainted, nil
		}
		local, err := wards.ReadLocalOnly(filepath.Join(vault.Root(), sess.Ward))
		if err != nil {
			return false, err
		}
		if local {
			if err := db.MarkSessionLocalOnly(sessionID); err != nil {
				return false, err
			}
		}
		return local || tainted, nil
	}
}

// wireResearchPath routes research-SESSION sends through the engine's
// full pipeline (the session model, add-chat-modes): the wrapped engine
// (intent analysis → composed prompt → bounded run) executes the send
// in the SAME session's transcript; the outcome is every row the run
// appended. The exchange completes as a unit — the engine pipeline is
// not a token stream.
func wireResearchPath(chatSvc *chat.Service, eng *einoengine.Adapter, runEngine domain.AgentEngine, db *zbotstore.Store) {
	chatSvc.SetResearchPath(func(ctx context.Context, sessionID, text, providerName, model string) chat.SendOutcome {
		failBeforeStart := func(err error) chat.SendOutcome {
			_ = db.AbandonExecution("exec-root-"+sessionID, "interrupted: the run could not start: "+err.Error()) //nolint:errcheck // best effort
			return chat.SendOutcome{Err: err}
		}
		before, err := db.LatestSeq(sessionID)
		if err != nil {
			return failBeforeStart(err)
		}
		// Restart recovery: a session whose row carries a ward binding
		// re-enters it on the fresh host BEFORE the run (the binding is
		// durable; the in-memory host is not). A ward that no longer
		// exists self-heals to unbound.
		if sess, serr := db.Session(sessionID); serr == nil && sess != nil && sess.Ward != "" {
			if werr := eng.EnsureWard(ctx, sessionID, sess.Ward); werr != nil {
				log.Printf("zbotd: session %s ward %q unavailable (%v) — unbinding", sessionID, sess.Ward, werr)
				if uerr := db.SetSessionWard(sessionID, ""); uerr != nil {
					log.Printf("zbotd: session %s unbind failed: %v", sessionID, uerr)
				}
			}
		}
		events, err := runEngine.RunGoal(ctx, domain.GoalRequest{
			SessionID: sessionID, Goal: text, Model: providerName + "/" + model,
		})
		if err != nil {
			// The run never started, so the engine never took ownership of
			// the root row SendIn reopened as 'running' (a model that does
			// not resolve, a context already cancelled because the browser
			// closed during analysis). Close it here or it reads as a live
			// run forever — the orphan class of 2026-12-01.
			return failBeforeStart(err)
		}
		for range events { // drain to completion — the transcript is the truth
		}
		// A FAILED run must not surface as a successful exchange with no
		// answer: the root execution carries the terminal status, so a
		// failure propagates as the outcome's typed error (the rows it
		// managed to append still ride along, like the lean path's
		// persisted-user-row semantics). Cancelled runs are deliberate
		// stops — the transcript stands, no error.
		status, errMsg, serr := db.ExecutionResult("exec-root-" + sessionID)
		if serr != nil {
			return chat.SendOutcome{Err: serr}
		}
		rows, err := db.Replay(sessionID, before, 500)
		if err != nil {
			return chat.SendOutcome{Err: err}
		}
		end := before
		for _, r := range rows {
			if r.Seq > end {
				end = r.Seq
			}
		}
		if status == "failed" {
			msg := errMsg
			if msg == "" {
				msg = "research run failed"
			}
			return chat.SendOutcome{Rows: rows, EndCursor: end, Err: fmt.Errorf("research: %s", msg)}
		}
		return chat.SendOutcome{Rows: rows, EndCursor: end}
	})
}

// wireLeanChat wires the quick-chat (chat-type session) composition:
// the LEAN persona drops custom sections (research-protocol et al) —
// a broken composed prompt FAILS the exchange — and memory recall
// (alaya fused recall, minus resource-index records) injects as the
// ## Context section. The session type gates the PIPELINE, never the
// knowledge.
func wireLeanChat(chatSvc *chat.Service, cfg config.Config, reg *registry.Registry, alayaSys *alaya.System) {
	leanCfg := cfg.SystemPrompt
	leanCfg.Custom = nil
	chatSvc.SetPersona(func() (string, error) { return sysprompt.Compose(leanCfg, reg.Snapshot()) })
	chatSvc.SetContext(func(ctx context.Context, text string) []string {
		page, err := alayaSys.Recall(ctx, domain.RecallRequest{Query: text, Limit: 6}, domain.AlayaHostContext{Source: domain.SourceAgent, AgentID: "root"})
		if err != nil {
			return nil
		}
		var hits []string
		for _, h := range page.Items {
			if h.Record.Kind.IsResourceKind() {
				continue
			}
			hits = append(hits, h.Record.Content)
		}
		return hits
	})
}
