package compaction

import (
	"sort"

	"zbot/shard/engine/config"
)

// The context-policy seam (37). Before every send the hand loop asks the
// run's context policy; today the only policy is the input guard, moved
// behind the seam unchanged. The owner's compaction policies — chosen per
// model at runtime — join `KnownPolicies` later; `compaction.freehand_models`
// already names a policy per model and is read now, used when one exists.

// Request is what the engine asks about: the model and the request as the
// guard measures it — the serialized messages plus the tool definitions.
type Request struct {
	Model string
	Limit int // the model's input ceiling; 0 = unknown
	Bytes int
}

// ContextPolicy is consulted before every send. Today it only checks;
// a Compact(history) joins with the first policy that has one.
type ContextPolicy interface {
	Check(Request) error
}

// InputGuard is the guard that was: CheckRequest, unchanged.
type InputGuard struct{}

// Check refuses a request whose estimate exceeds a known limit.
func (InputGuard) Check(r Request) error { return CheckRequest(r.Model, r.Limit, r.Bytes) }

// InputGuardName is the input guard's name in `KnownPolicies`.
const InputGuardName = "input-guard"

// KnownPolicies are the policies `compaction.freehand_models` may name —
// a fresh map each call, so a caller may add its own.
func KnownPolicies() map[string]ContextPolicy {
	return map[string]ContextPolicy{InputGuardName: InputGuard{}}
}

// Policies maps a model ("provider/model-id") to its policy; a model with
// none gets the default. A nil registry is the input guard.
type Policies struct {
	def     ContextPolicy
	byModel map[string]ContextPolicy
}

// NewPolicies returns a registry over the default policy.
func NewPolicies(def ContextPolicy) *Policies {
	if def == nil {
		def = InputGuard{}
	}
	return &Policies{def: def, byModel: map[string]ContextPolicy{}}
}

// Set maps a model to a policy.
func (p *Policies) Set(model string, pol ContextPolicy) {
	if pol != nil {
		p.byModel[model] = pol
	}
}

// For is the policy a send consults.
func (p *Policies) For(provider, modelID string) ContextPolicy {
	if p == nil {
		return InputGuard{}
	}
	if pol, ok := p.byModel[provider+"/"+modelID]; ok {
		return pol
	}
	return p.def
}

// PoliciesFromConfig reads `compaction.freehand_models`: each model gets
// the policy named for it when that policy exists; a name that is no
// policy yet is said once (the input guard applies until it is).
func PoliciesFromConfig(cfg config.CompactionConfig, known map[string]ContextPolicy, logf func(string, ...any)) *Policies {
	p := NewPolicies(InputGuard{})
	names := make([]string, 0, len(cfg.FreehandModels))
	for model := range cfg.FreehandModels {
		names = append(names, model)
	}
	sort.Strings(names)
	for _, model := range names {
		name := cfg.FreehandModels[model]
		if pol := known[name]; pol != nil { // a nil under a name is no policy
			p.Set(model, pol)
			continue
		}
		if logf != nil {
			logf("compaction.freehand_models: %s names policy %q: no such policy yet — the input guard applies", model, name)
		}
	}
	return p
}
