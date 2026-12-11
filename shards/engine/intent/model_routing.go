package intent

import (
	"context"
	"fmt"

	"zbot/zh/domain"
)

// applyOrchestrator applies the bound ward's model pin when present.
func (w *Wrapper) applyOrchestrator(req *domain.GoalRequest) string {
	if w.Cfg.OrchestratorModel == nil || req.SessionID == "" {
		return ""
	}
	m := w.Cfg.OrchestratorModel(req.SessionID)
	if m != "" && req.Model == "" {
		req.Model = m
		req.ModelSource = "ward"
	}
	return m
}

// bindRootSelection settles the run's model: the ward's orchestrator pin,
// an agent-named run's pinned model (frozen), the session's local-only
// policy, then the routing fingerprint and tier of the model chosen.
func (w *Wrapper) bindRootSelection(ctx context.Context, req *domain.GoalRequest) error {
	w.applyOrchestrator(req)
	if req.Agent != "" {
		spec, ok := w.snapshot().Agents[req.Agent]
		if !ok {
			return fmt.Errorf("intent: unknown agent %q", req.Agent)
		}
		req.FreezeAgentModel = true
		if req.Model == "" && spec.Model != "" {
			req.Model, req.ModelSource = spec.Model, "agent_pin"
		}
	}
	if err := w.applyLocalPolicy(req); err != nil {
		return err
	}
	if req.Model != "" && w.Cfg.BindModel != nil {
		fingerprint, tier, err := w.Cfg.BindModel(ctx, req.Model)
		if err != nil {
			return fmt.Errorf("intent: bind selected model: %w", err)
		}
		req.ProviderFingerprint = fingerprint
		req.BoundModelTier = tier
	}
	return nil
}

// applyLocalPolicy applies the session's local-only rule: a local-only
// history requires a known local model.
func (w *Wrapper) applyLocalPolicy(req *domain.GoalRequest) error {
	if w.Cfg.LocalOnly == nil {
		return nil
	}
	local, err := w.Cfg.LocalOnly(req.SessionID)
	if err != nil {
		return err
	}
	req.LocalOnly = local
	selected := req.Model
	if selected == "" && req.Agent != "" {
		selected = w.snapshot().Agents[req.Agent].Model
	}
	if local && selected != "" && (w.Cfg.ModelIsLocal == nil || !w.Cfg.ModelIsLocal(selected)) {
		return fmt.Errorf("session's local-only history requires a known local model; clear the session before using a cloud model")
	}
	return nil
}
