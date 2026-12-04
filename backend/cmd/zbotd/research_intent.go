package main

import (
	"encoding/json"
	"fmt"
	"log"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/store"
)

// prepareResearchIntent runs on the common goal admission path so chat and
// direct engine requests share the same session semantics.
func prepareResearchIntent(db *store.Store, sessionID, goal string) (_ bool, _ bool, _ string, _ *domain.IntentAnalysisPayload, retErr error) {
	created, claimed := false, false
	defer func() {
		if retErr == nil {
			return
		}
		if claimed {
			if err := db.DiscardUnstartedResearchClaim(sessionID, goal); err != nil {
				log.Printf("zbotd: discard failed research claim: %v", err)
			}
		}
		if created || claimed {
			if err := db.AbandonExecution("exec-root-"+sessionID, "interrupted: research preparation failed"); err != nil {
				log.Printf("zbotd: abandon failed research preparation: %v", err)
			}
		}
	}()
	session, err := db.Session(sessionID)
	if err != nil {
		return false, false, "", nil, err
	}
	if session == nil {
		if _, err = db.EnsureSession(sessionID, string(domain.SessionTypeResearch)); err != nil {
			return false, false, "", nil, err
		}
		created = true
	} else if session.Type != string(domain.SessionTypeResearch) {
		return false, false, "", nil, nil
	}
	if err = db.RecoverLegacyResearchIntent(sessionID); err != nil {
		return false, false, "", nil, err
	}
	claimed, err = db.ClaimResearchIntent(sessionID, goal)
	if err != nil {
		return false, false, "", nil, err
	}
	original, err := db.ResearchIntent(sessionID)
	if err != nil {
		return false, false, "", nil, err
	}
	if original == nil {
		return false, false, "", nil, fmt.Errorf("original research intent unavailable")
	}
	if len(original.Goal) > 64*1024 {
		return false, false, "", nil, fmt.Errorf("original research goal exceeds the context limit; use a larger context or narrower task")
	}
	var analysis *domain.IntentAnalysisPayload
	if original.Availability == "available" && original.AnalysisJSON != "" {
		var saved domain.IntentAnalysisPayload
		if err = json.Unmarshal([]byte(original.AnalysisJSON), &saved); err != nil {
			return false, false, "", nil, fmt.Errorf("original research analysis is invalid: %w", err)
		}
		analysis = &saved
	}
	return true, claimed, original.Goal, analysis, nil
}
