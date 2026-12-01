package eino

import (
	"context"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/middlewares/reduction"
)

// reductionMW preserves bounded delegation envelopes independently of the
// live roster. The Eino reducer's exclusions are exact names, so the clear
// phase derives them from the assistant calls in the actual history.
type reductionMW struct {
	adk.ChatModelAgentMiddleware
	config reduction.Config
}

func newReduction(ctx context.Context, config reduction.Config) (*reductionMW, error) {
	m, err := reduction.New(ctx, &config)
	if err != nil {
		return nil, err
	}
	return &reductionMW{ChatModelAgentMiddleware: m, config: config}, nil
}

func (m *reductionMW) WrapInvokableToolCall(ctx context.Context, endpoint adk.InvokableToolCallEndpoint, tc *adk.ToolContext) (adk.InvokableToolCallEndpoint, error) {
	// All engine delegation tools (including the range reader) are
	// InvokableTool, not streaming tools. Their envelope is already bounded.
	if hasDelegationView(tc.Name) {
		return endpoint, nil
	}
	return m.ChatModelAgentMiddleware.WrapInvokableToolCall(ctx, endpoint, tc)
}

func (m *reductionMW) BeforeModelRewriteState(ctx context.Context, state *adk.ChatModelAgentState, mc *adk.ModelContext) (context.Context, *adk.ChatModelAgentState, error) {
	var names []string
	seen := map[string]bool{}
	for _, msg := range state.Messages {
		for _, call := range msg.ToolCalls {
			name := call.Function.Name
			if hasDelegationView(name) && !seen[name] {
				names = append(names, name)
				seen[name] = true
			}
		}
	}
	if len(names) == 0 {
		return m.ChatModelAgentMiddleware.BeforeModelRewriteState(ctx, state, mc)
	}
	cfg := m.config
	cfg.ClearExcludeTools = append(names, cfg.ClearExcludeTools...)
	clear, err := reduction.New(ctx, &cfg)
	if err != nil {
		return ctx, state, err
	}
	return clear.BeforeModelRewriteState(ctx, state, mc)
}
