package domain

import (
	"context"
	"fmt"
	"time"
)

// The tool contract: what a model-facing tool IS, independent of who
// provides it. It lives in domain because the harness (chat, the engine
// seam, the server) and every shard (tools, mcp-bridge, memory) speak it,
// and nothing here may depend on a shard. The built-in tools, MCP tools and
// ward tools are PROVIDERS of this contract, not its home.
//
// shards/tools/core aliases these types (type Tool = domain.Tool) so the
// ~90 files that name tools.Tool keep compiling; new code may name either.

// Def is one tool's static description (offered to models).
type Def struct {
	Name        string
	Description string
	// ParamsJSON is an OpenAI-style JSON-schema object for arguments.
	ParamsJSON string
}

// MCPOrigin identifies the actual live server process and tool that returned a result.
// It is host metadata, never sent to a model.
type MCPOrigin struct {
	Server, Tool, ExternalName, Generation string
}

// Result is one tool execution outcome; Err carries a typed failure the
// model can see (never panic, never secrets).
type Result struct {
	Output           string
	MCPOrigin        *MCPOrigin `json:"-"` // host-only capability identity
	Err              error
	Failed           bool                   // The tool ran and returned output, but its operation did not succeed.
	WardWrite        string                 // Host-observed ward-relative write; empty for ordinary results.
	SourceCacheable  bool                   // An HTTP response permits session-local reuse.
	SourceCached     bool                   // A prior approved source was reused; do not refresh its age.
	SourceFetchedAt  time.Time              // Actual HTTP completion time, not approval time.
	NativeFetch      bool                   `json:"-"` // Set by the engine only after dispatching its run-owned retriever.
	ControlOrigin    string                 `json:"-"` // Host-stamped builtin class; tool-supplied claims are discarded.
	WardRead         bool                   `json:"-"` // Host-stamped read from this run's ward; not itself authorization.
	WardReadIdentity *WardSourceIdentity    `json:"-"` // Ward identity captured before the dispatched read.
	Delegation       *DelegationResult      // set only by the engine's delegate tools
	AfterApproval    func() (string, error) `json:"-"` // host-only staged mutation; never serialized
}

// DelegationResult separates the answer from trusted handoff metadata.
// BodyBytes is the length of the free-text prefix of the rendered result.
type DelegationResult struct {
	BodyBytes    int
	Status       string
	Outcome      string
	Receipts     string
	Advisory     string
	Summary      string
	Model        *string
	FinishReason string
	ModelSource  string
	ModelReason  string
	NextSteps    []DelegationHandoffStep
	Artifacts    []DelegationHandoffArtifact
	Completion   *DelegationPayload
	FinalizePlan func(bool) `json:"-"` // host-only: settle plan after handoff approval
}

// Tool is one executable unit.
type Tool interface {
	Def() Def
	Exec(ctx context.Context, argsJSON string) Result
}

// Provider assembles the tools a consumer may offer and executes them
// by name. Unknown names return a typed error result.
type Provider interface {
	Tools() []Tool
}

// Execute runs the named tool across a provider; unknown tools return a
// typed error result the model can see.
func Execute(ctx context.Context, p Provider, name, argsJSON string) Result {
	for _, tool := range p.Tools() {
		if tool.Def().Name == name {
			return tool.Exec(ctx, argsJSON)
		}
	}
	return Result{Err: fmt.Errorf("unknown tool %q", name)}
}

// Lookup finds a tool def by name (nil when absent).
func Lookup(p Provider, name string) *Def {
	for _, tool := range p.Tools() {
		if tool.Def().Name == name {
			d := tool.Def()
			return &d
		}
	}
	return nil
}

type multiProvider struct{ providers []Provider }

// Multi returns a Provider serving every tool of every provider. Duplicate
// names panic HERE — at composition time (startup), never mid-run (the
// panic must not lurk in Tools()).
func Multi(providers ...Provider) Provider {
	m := multiProvider{providers: append([]Provider(nil), providers...)}
	_ = m.Tools() // eager duplicate-name validation
	return m
}

// Children returns the providers a composed Provider merges, or nil for
// an atomic one — the contract's way to inspect a Multi without knowing
// its type.
func Children(p Provider) []Provider {
	if m, ok := p.(multiProvider); ok {
		return m.providers
	}
	return nil
}

func (m multiProvider) Tools() []Tool {
	seen := map[string]bool{}
	var out []Tool
	for _, p := range m.providers {
		for _, t := range p.Tools() {
			name := t.Def().Name
			if seen[name] {
				panic("tools: duplicate tool name in Multi: " + name)
			}
			seen[name] = true
			out = append(out, t)
		}
	}
	return out
}
