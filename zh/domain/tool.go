// Copied by reference from the donor's domain/tool.go — the memory
// contract: what shards/memory and zh/eventbus name, and what those names
// reference. Nothing here is copied ahead of a caller.

package domain

import (
	"context"
	"fmt"
	"time"
)

type Tool interface {
	Def() Def
	Exec(ctx context.Context, argsJSON string) Result
}

type Def struct {
	Name        string
	Description string
	// ParamsJSON is an OpenAI-style JSON-schema object for arguments.
	ParamsJSON string
}

type MCPOrigin struct {
	Server, Tool, ExternalName, Generation string
}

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

type Provider interface {
	Tools() []Tool
}

func Execute(ctx context.Context, p Provider, name, argsJSON string) Result {
	for _, tool := range p.Tools() {
		if tool.Def().Name == name {
			return tool.Exec(ctx, argsJSON)
		}
	}
	return Result{Err: fmt.Errorf("unknown tool %q", name)}
}

func Lookup(p Provider, name string) *Def {
	for _, tool := range p.Tools() {
		if tool.Def().Name == name {
			d := tool.Def()
			return &d
		}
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

func Multi(providers ...Provider) Provider {
	m := multiProvider{providers: append([]Provider(nil), providers...)}
	_ = m.Tools() // eager duplicate-name validation
	return m
}

func Children(p Provider) []Provider {
	if m, ok := p.(multiProvider); ok {
		return m.providers
	}
	return nil
}

// StableBuiltinClass is implemented by a tool whose capability is an
// immutable daemon builtin. It returns the versioned class name the
// engine stamps on results ("builtin.echo.v1", "builtin.clock.v1") so a
// later policy check can trust the origin — a tool merely NAMED like a
// builtin cannot claim it, because it does not implement this with the
// right class. The engine reads the class through this interface and
// never names the builtin's Go type (rule 6.2: the engine may not import
// the tools shard).
type StableBuiltinClass interface {
	BuiltinClass() string
}

// BuiltinClassOf returns a tool's stable builtin class, or "" when the
// tool is not a daemon builtin.
func BuiltinClassOf(t Tool) string {
	if b, ok := t.(StableBuiltinClass); ok {
		return b.BuiltinClass()
	}
	return ""
}

// HasStableBuiltin reports whether a provider supplies the builtin class,
// directly or through an immutable composition containing it.
func HasStableBuiltin(p Provider, class string) bool {
	for _, t := range p.Tools() {
		if BuiltinClassOf(t) == class {
			return true
		}
	}
	return false
}
