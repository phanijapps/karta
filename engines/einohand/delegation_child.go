package einohand

import (
	"context"
	"fmt"
	"strings"

	"zbot/shard/engine/registry"
	"zbot/zh/domain"
)

// startChild binds the child's model — the parent's binding: the same
// provider and model id, a model of its own — and starts its loop. The
// child's request is its agent's body and the task (plus the footer that
// says what its words become); its inventory is the parent's effective one
// through the agent's own `tools` allowlist, and never a delegate verb.
func (e *Engine) startChild(ctx context.Context, scope runScope, run *liveRun, parent driveInput, spec registry.AgentSpec, task string) error {
	prov, token, err := e.deps.Providers.ResolvedLookup(ctx, parent.provider.Name)
	if err != nil {
		return fmt.Errorf("provider %q: %w", parent.provider.Name, err)
	}
	chat, err := e.deps.NewModel(ctx, prov, token, parent.req.modelID)
	if err != nil {
		return fmt.Errorf("chat model: %w", err)
	}
	info, err := (bashTool{}).Info(ctx)
	if err != nil {
		return err
	}
	bound, err := bindTools(chat, info)
	if err != nil {
		return fmt.Errorf("bind the bash tool: %w", err)
	}
	system := strings.TrimSpace(spec.SystemPrompt)
	if system == "" {
		system = "You are " + spec.Name + "."
	}
	steps := childSteps
	if spec.MaxSteps > 0 && spec.MaxSteps < steps {
		steps = spec.MaxSteps
	}
	if spec.Folder != "" {
		scope.workDir = spec.Folder
	}
	req := resolvedRequest{
		sessionID: run.sessionID, goal: task, system: system + childFooter,
		provider: parent.req.provider, modelID: parent.req.modelID, agent: spec.Name, allow: spec.Tools,
		localOnly: parent.req.localOnly, maxSteps: steps, maxCalls: childCalls,
		modelTimeout: parent.req.modelTimeout, workDir: spec.Folder, compaction: spec.Compaction, child: true,
	}
	in := driveInput{scope: scope, req: req, chat: bound, chatFree: chat, provider: prov,
		tools: inventory(withoutDelegation(parent.tools), spec.Tools, parent.req.localOnly)}
	go e.drive(run.ctx, in, run)
	return nil
}

// withoutDelegation removes the delegate verbs from an inventory: a child
// is never offered them.
func withoutDelegation(tools []domain.Tool) []domain.Tool {
	var out []domain.Tool
	for _, t := range tools {
		if !isDelegationTool(t.Def().Name) {
			out = append(out, t)
		}
	}
	return out
}
