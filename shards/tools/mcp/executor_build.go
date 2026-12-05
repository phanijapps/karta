package mcp

import (
	"context"

	"zbot/zh/domain"
)

// NewExecutor builds the MCP tool executor over the live manifests. The
// BaseCtx is the caller's lifetime context (the plate cancels a piece's
// at unload, which is what stops reconciliation); Close is the caller's
// to run as the piece's undo — it terminates every session and child.
//
// Only stdio servers with a command are managed (http transports and
// disabled servers stay off v1).
func NewExecutor(baseCtx context.Context, specs map[string]domain.MCPSpec, log func(string, ...any)) *Executor {
	e := &Executor{
		Specs: func() []ServerSpec {
			var out []ServerSpec
			for name, spec := range specs {
				if spec.Disabled || spec.Command == "" {
					continue
				}
				out = append(out, ServerSpec{Name: name, Spec: spec})
			}
			return out
		},
		Log:     log,
		BaseCtx: baseCtx,
	}
	if e.BaseCtx == nil {
		e.BaseCtx = context.Background() // ctx-ok: a bare executor with no owner; tests and ad-hoc use
	}
	return e
}
