// Package tools defines Karta's tool seam: small named units with a
// description, a parameters schema, and an exec function. The chat and
// engine layers consume tools exclusively through Provider
// implementations; skills, MCP servers, and subagent tools register
// additional providers later without consumer changes. This package
// ships the two builtins (clock.now, echo) — primitive functions of the
// daemon, not registry content.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"zbot/backend/zh/domain"
)

// The tool contract lives in zh/domain (see domain/tool.go). These
// aliases keep `tools.Tool` &c. valid for the many existing callers;
// this package is a PROVIDER of the contract — the builtins and the
// composition helpers — not its home.
type (
	// Def is one tool's static description (alias of the domain contract).
	Def = domain.Def
	// MCPOrigin is a host-only capability identity stamp (alias).
	MCPOrigin = domain.MCPOrigin
	// Result is a tool execution's outcome (alias).
	Result = domain.Result
	// DelegationResult is set only by the engine's delegate tools (alias).
	DelegationResult = domain.DelegationResult
	// Tool is a model-facing tool (alias).
	Tool = domain.Tool
	// Provider supplies tools (alias).
	Provider = domain.Provider
)

// BuiltinProvider serves the compiled-in tools.
type BuiltinProvider struct{}

// Tools — Tools lists the builtin tools (clock_now, echo).
func (BuiltinProvider) Tools() []Tool { return []Tool{ClockNow{}, Echo{}} }

// ClockNow reports the current UTC time.
type ClockNow struct{}

// Def — Def describes the clock_now tool.
func (ClockNow) Def() Def {
	return Def{Name: "clock.now", Description: "Returns the current UTC time as RFC3339.",
		ParamsJSON: `{"type":"object","properties":{}}`}
}

// Exec — Exec returns the current wall-clock time.
func (ClockNow) Exec(_ context.Context, _ string) Result {
	return Result{Output: time.Now().UTC().Format(time.RFC3339)}
}

// Echo returns its input (bounded).
type Echo struct{}

// Def — Def describes the echo tool.
func (Echo) Def() Def {
	return Def{Name: "echo", Description: "Returns the provided text (bounded length).",
		ParamsJSON: `{"type":"object","properties":{"text":{"type":"string","maxLength":4096}},"required":["text"]}`}
}

// Exec — Exec returns the input arguments unchanged.
func (Echo) Exec(_ context.Context, argsJSON string) Result {
	var args struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return Result{Err: fmt.Errorf("echo: invalid args: %w", err)}
	}
	if args.Text == "" {
		return Result{Err: fmt.Errorf("echo: args require text")}
	}
	if len(args.Text) > 4096 {
		args.Text = args.Text[:4096]
	}
	return Result{Output: args.Text}
}

// Execute runs the named tool across a provider; the operation lives in
// zh/domain beside Provider. This name keeps the many existing callers
// (tools.Execute) working.
func Execute(ctx context.Context, p Provider, name, argsJSON string) Result {
	return domain.Execute(ctx, p, name, argsJSON)
}

// Lookup finds a tool def by name (nil when absent); see domain.Lookup.
func Lookup(p Provider, name string) *Def { return domain.Lookup(p, name) }

// Multi composes providers into one tool surface; see domain.Multi.
func Multi(providers ...Provider) Provider { return domain.Multi(providers...) }
