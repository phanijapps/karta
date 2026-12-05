package domain

import (
	"fmt"
	"strings"
)

// IntentModelProposal is untrusted analyst advice, never a routing grant.
type IntentModelProposal struct {
	Agent  string `json:"agent"`
	StepID string `json:"step_id,omitempty"`
	Model  string `json:"model"`
	Reason string `json:"reason"`
}

// ValidateIntentModelProposals rejects ambiguous or unbounded assignments.
func ValidateIntentModelProposals(proposals []IntentModelProposal, steps []IntentPlanStep) error {
	if len(proposals) > 64 {
		return fmt.Errorf("too many model proposals")
	}
	ids := make(map[string]bool, len(steps))
	for _, step := range steps {
		ids[step.ID] = true
	}
	seen := make(map[string]bool, len(proposals))
	for _, p := range proposals {
		if strings.TrimSpace(p.Agent) == "" || len(p.Agent) > 128 || len(p.StepID) > 128 || strings.TrimSpace(p.Model) == "" || len(p.Model) > 384 || strings.TrimSpace(p.Reason) == "" || len(p.Reason) > 512 {
			return fmt.Errorf("invalid model proposal")
		}
		if p.StepID != "" && !ids[p.StepID] {
			return fmt.Errorf("unknown step %q", p.StepID)
		}
		key := p.Agent + "\x00" + p.StepID
		if seen[key] {
			return fmt.Errorf("duplicate model assignment")
		}
		seen[key] = true
	}
	return nil
}
