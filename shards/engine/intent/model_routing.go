package intent

import (
	"context"
	"fmt"

	"zbot/zh/domain"
)

// applyOrchestrator applies the bound ward's model pin when present.
func (w *Wrapper) applyOrchestrator(req *domain.GoalRequest) {
	if w.Cfg.OrchestratorModel == nil || req.SessionID == "" {
		return
	}
	if m := w.Cfg.OrchestratorModel(req.SessionID); m != "" && req.Model == "" {
		req.Model = m
		req.ModelSource = "ward"
	}
}

// bindRootSelectionForWard settles the run's model taking into account an
// agent's target ward (if any) BEFORE that ward is entered on the host.
func (w *Wrapper) bindRootSelectionForWard(ctx context.Context, req *domain.GoalRequest, targetWard string) error {
	if targetWard != "" && req.Model == "" && w.Cfg.WardOrchestratorModel != nil {
		if m := w.Cfg.WardOrchestratorModel(targetWard); m != "" {
			req.Model = m
			req.ModelSource = "ward"
		}
	}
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
	if err := w.applyLocalPolicyForWard(req, targetWard); err != nil {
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

// applyLocalPolicyForWard enforces local-only policy for both the session's
// history and an agent's target ward before any ward mutation occurs.
func (w *Wrapper) applyLocalPolicyForWard(req *domain.GoalRequest, targetWard string) error {
	local := false
	if w.Cfg.LocalOnly != nil {
		v, err := w.Cfg.LocalOnly(req.SessionID)
		if err != nil {
			return err
		}
		local = v
	}
	if !local && targetWard != "" && w.Cfg.WardLocalOnly != nil {
		v, err := w.Cfg.WardLocalOnly(targetWard)
		if err != nil {
			return err
		}
		local = v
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
