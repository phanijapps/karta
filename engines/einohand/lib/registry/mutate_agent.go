package registry

// The agent mutation family: strict validation, canonical YAML marshaling
// preserving tri-state `tools` and `mcps` (`nil` = all, `[]` = none), and
// atomic create / update (immutable name) / delete write paths serialized
// under reloadMu.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// agentFileSpec is the canonical YAML file layout written to
// `~/.zbot/agents/<name>.yaml`. Using `*[]string` for Tools and MCPs ensures
// explicit empty slices (`tools: []`, `mcps: []`) serialize explicitly instead
// of being omitted and widening to "all" on reload.
type agentFileSpec struct {
	Name               string     `yaml:"name"`
	DisplayName        string     `yaml:"display_name,omitempty"`
	Description        string     `yaml:"description,omitempty"`
	Model              string     `yaml:"model,omitempty"`
	Ward               string     `yaml:"ward,omitempty"`
	Folder             string     `yaml:"folder,omitempty"`
	PromptKind         string     `yaml:"prompt_kind,omitempty"`
	Tools              *[]string  `yaml:"tools,omitempty"`
	MCPs               *[]string  `yaml:"mcps,omitempty"`
	Skills             *bool      `yaml:"skills,omitempty"`
	MemoryRecall       *bool      `yaml:"memory_recall,omitempty"`
	MemoryRecallLimit  int        `yaml:"memory_recall_limit,omitempty"`
	Compaction         string     `yaml:"compaction,omitempty"`
	MaxSteps           int        `yaml:"max_steps,omitempty"`
	MaxParallel        int        `yaml:"max_parallel,omitempty"`
	AllowedSubagents   []string   `yaml:"allowed_subagents,omitempty"`
	SystemPrompt       string     `yaml:"system_prompt,omitempty"`
	Prompt             string     `yaml:"prompt,omitempty"`
	MaxDepth           int        `yaml:"max_depth,omitempty"`
	RequireToolUse     bool       `yaml:"require_tool_use,omitempty"`
	RequiredToolGroups [][]string `yaml:"required_tool_groups,omitempty"`
	MaxOutputTokens    int        `yaml:"max_output_tokens,omitempty"`
	ReasoningEffort    string     `yaml:"reasoning_effort,omitempty"`
}

func marshalAgentYAML(spec AgentSpec) ([]byte, error) {
	f := agentFileSpec{
		Name:               spec.Name,
		DisplayName:        spec.DisplayName,
		Description:        spec.Description,
		Model:              spec.Model,
		Ward:               spec.Ward,
		Folder:             spec.Folder,
		PromptKind:         spec.PromptKind,
		Skills:             spec.Skills,
		MemoryRecall:       spec.MemoryRecall,
		MemoryRecallLimit:  spec.MemoryRecallLimit,
		Compaction:         spec.Compaction,
		MaxSteps:           spec.MaxSteps,
		MaxParallel:        spec.MaxParallel,
		AllowedSubagents:   spec.AllowedSubagents,
		SystemPrompt:       spec.SystemPrompt,
		Prompt:             spec.Prompt,
		MaxDepth:           spec.MaxDepth,
		RequireToolUse:     spec.RequireToolUse,
		RequiredToolGroups: spec.RequiredToolGroups,
		MaxOutputTokens:    spec.MaxOutputTokens,
		ReasoningEffort:    spec.ReasoningEffort,
	}
	if spec.Tools != nil {
		cp := make([]string, len(spec.Tools))
		copy(cp, spec.Tools)
		f.Tools = &cp
	}
	if spec.MCPs != nil {
		cp := make([]string, len(spec.MCPs))
		copy(cp, spec.MCPs)
		f.MCPs = &cp
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&f); err != nil {
		_ = enc.Close()
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	raw := buf.Bytes()
	if len(raw) > agentFileLimit {
		return nil, mutationErr(ErrInvalidManifest, "rendered agent YAML exceeds %d bytes", agentFileLimit)
	}
	return raw, nil
}

// CreateAgent writes ~/.zbot/agents/<name>.yaml atomically with no-clobber
// semantics and publishes it immediately to the registry snapshot.
func (r *Registry) CreateAgent(spec AgentSpec) (AgentSpec, error) {
	if IsSystemAgent(spec.Name) {
		return AgentSpec{}, mutationErr(ErrProtected, "agent %q is a reserved system agent", spec.Name)
	}
	if !validManagedAgentName(spec.Name) {
		return AgentSpec{}, mutationErr(ErrInvalidName, "agent name %q must start with a lowercase letter and use only [a-z0-9-] (1-64 chars, not reserved)", spec.Name)
	}

	r.reloadMu.Lock()
	defer r.reloadMu.Unlock()
	dir, err := r.kindDirLocked(KindAgent)
	if err != nil {
		return AgentSpec{}, err
	}
	if err := validateAgentSpec(&spec, filepath.Dir(dir)); err != nil {
		return AgentSpec{}, mutationErr(ErrInvalidManifest, "%v", err)
	}
	raw, err := marshalAgentYAML(spec)
	if err != nil {
		var me *MutationError
		if errors.As(err, &me) {
			return AgentSpec{}, me
		}
		return AgentSpec{}, mutationErr(ErrInvalidManifest, "encode: %v", err)
	}
	curSnap := r.snap.Load()
	if len(curSnap.Agents) >= agentCapacity {
		return AgentSpec{}, mutationErr(ErrCapacity, "the agent list is full (%d)", agentCapacity)
	}
	if _, dup := curSnap.Agents[spec.Name]; dup {
		return AgentSpec{}, mutationErr(ErrDuplicateName, "an agent named %q already exists", spec.Name)
	}
	if paths := curSnap.AgentConflicts[spec.Name]; len(paths) > 0 {
		return AgentSpec{}, mutationErr(ErrDuplicateName, "agent %q has conflicting definitions on disk (%s)", spec.Name, strings.Join(paths, ", "))
	}
	target, err := installNoClobber(dir, spec.Name+".yaml", raw)
	if err != nil {
		if errors.Is(err, errFileExists) {
			return AgentSpec{}, mutationErr(ErrDuplicateName, "the target file %s already exists", target)
		}
		return AgentSpec{}, r.ioFail(KindAgent, err)
	}
	newSnap := r.reloadKindLocked(KindAgent)
	created, ok := newSnap.Agents[spec.Name]
	if !ok {
		return AgentSpec{}, mutationErr(ErrIO, "agent written but did not load (see registry errors)")
	}
	return created, nil
}

// UpdateAgent replaces the named agent's runtime-enforced fields wholesale at
// its existing YAML path while preserving any legacy read-only keys on disk.
// Agent names are immutable.
func (r *Registry) UpdateAgent(name string, next AgentSpec) (AgentSpec, error) {
	if IsSystemAgent(name) {
		return AgentSpec{}, mutationErr(ErrProtected, "agent %q is a protected system agent", name)
	}

	r.reloadMu.Lock()
	defer r.reloadMu.Unlock()
	dir, err := r.kindDirLocked(KindAgent)
	if err != nil {
		return AgentSpec{}, err
	}
	curSnap := r.snap.Load()
	if paths := curSnap.AgentConflicts[name]; len(paths) > 0 {
		return AgentSpec{}, mutationErr(ErrDuplicateName, "agent %q is declared in multiple files (%s); resolve the duplicate on disk before updating", name, strings.Join(paths, ", "))
	}
	cur, ok := curSnap.Agents[name]
	if !ok {
		return AgentSpec{}, mutationErr(ErrNotFound, "agent %q does not exist", name)
	}
	// Preserve immutable name and any legacy read-only keys not exposed on AgentUpdate.
	next.Name = cur.Name
	next.Prompt = cur.Prompt
	next.MaxDepth = cur.MaxDepth
	next.RequireToolUse = cur.RequireToolUse
	next.RequiredToolGroups = cur.RequiredToolGroups
	next.MaxOutputTokens = cur.MaxOutputTokens
	next.ReasoningEffort = cur.ReasoningEffort

	if err := validateAgentSpec(&next, filepath.Dir(dir)); err != nil {
		return AgentSpec{}, mutationErr(ErrInvalidManifest, "%v", err)
	}
	raw, err := marshalAgentYAML(next)
	if err != nil {
		var me *MutationError
		if errors.As(err, &me) {
			return AgentSpec{}, me
		}
		return AgentSpec{}, mutationErr(ErrInvalidManifest, "encode: %v", err)
	}
	if err := replaceFile(cur.Path, raw); err != nil {
		return AgentSpec{}, r.ioFail(KindAgent, err)
	}
	newSnap := r.reloadKindLocked(KindAgent)
	updated, ok := newSnap.Agents[name]
	if !ok {
		return AgentSpec{}, mutationErr(ErrIO, "agent updated but did not load (see registry errors)")
	}
	return updated, nil
}

// DeleteAgent removes the named agent's YAML file on disk and publishes
// immediately. Refuses system agents and ambiguous duplicate declarations.
func (r *Registry) DeleteAgent(name string) error {
	if IsSystemAgent(name) {
		return mutationErr(ErrProtected, "agent %q is a protected system agent", name)
	}

	r.reloadMu.Lock()
	defer r.reloadMu.Unlock()
	if _, err := r.kindDirLocked(KindAgent); err != nil {
		return err
	}
	curSnap := r.snap.Load()
	if paths := curSnap.AgentConflicts[name]; len(paths) > 0 {
		return mutationErr(ErrDuplicateName, "agent %q is declared in multiple files (%s); resolve the duplicate on disk before deleting", name, strings.Join(paths, ", "))
	}
	cur, ok := curSnap.Agents[name]
	if !ok {
		return mutationErr(ErrNotFound, "agent %q does not exist", name)
	}
	if err := os.Remove(cur.Path); err != nil {
		if os.IsNotExist(err) {
			r.reloadKindLocked(KindAgent)
			return mutationErr(ErrNotFound, "agent %q was already removed on disk", name)
		}
		return r.ioFail(KindAgent, fmt.Errorf("remove %s: %w", cur.Path, err))
	}
	r.reloadKindLocked(KindAgent)
	return nil
}
