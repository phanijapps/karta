package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var agentPromptKindRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// AgentSpec is a declarative sub-agent definition loaded from
// ~/.zbot/agents. The system prompt is either literal (SystemPrompt) or a
// reference to a prompt template by name (Prompt).
type AgentSpec struct {
	Name         string   `yaml:"name"`
	SystemPrompt string   `yaml:"system_prompt"`
	Prompt       string   `yaml:"prompt"`
	Model        string   `yaml:"model,omitempty"`
	Tools        []string `yaml:"tools,omitempty"`
	// Description is the when-to-delegate hint surfaced in the delegate
	// tool's description; an agent without one is not offered for
	// delegation (it stays usable via goal requests).
	Description string `yaml:"description,omitempty"`
	// DisplayName is an optional UI label.
	DisplayName string `yaml:"display_name,omitempty"`
	// MaxDepth grants delegation: the agent MAY spawn children while its
	// depth stays below MaxDepth (0 = may not delegate). A config hard cap
	// bounds the tree regardless.
	MaxDepth int `yaml:"max_depth,omitempty"`
	// RequireToolUse nudges a run under this agent once when its FIRST
	// answer carries no tool calls (the guard against narrated tool use —
	// delegation-truthfulness). Off unless declared.
	RequireToolUse bool `yaml:"require_tool_use,omitempty"`
	// RequiredToolGroups lists exact tool names for each required capability.
	// At least one permitted tool in every group must succeed.
	RequiredToolGroups [][]string `yaml:"required_tool_groups,omitempty"`
	// MaxOutputTokens is an opt-in cap for providers that support max_tokens.
	MaxOutputTokens int `yaml:"max_output_tokens,omitempty"`
	// ReasoningEffort is the thinking budget the engine passes to the
	// model for this agent's runs (engine-adk-spine, decision D5): low,
	// medium, high or none — the OpenAI-compatible `reasoning_effort`
	// field, which Ollama ≥ 0.31 translates (`none` → thinking off). Empty
	// = the provider's default. Mechanical agents (builders, the
	// summarizer) declare low/none; judgement agents leave it unset.
	ReasoningEffort string `yaml:"reasoning_effort,omitempty"`

	// Workspace: each agent may own its own ward in the vault OR its own
	// local folder outside ~/.zbot (mutually exclusive). All agents share
	// Karta's common Alaya memory.
	Ward   string `yaml:"ward,omitempty"`
	Folder string `yaml:"folder,omitempty"`

	// Workflow configuration (strictly typed, zero `any`):
	// PromptKind optionally selects a prompt kind under config/prompts/kinds/<name>.yaml.
	PromptKind string `yaml:"prompt_kind,omitempty"`
	// MaxSteps overrides the default step bound for runs of this agent (0 = engine default).
	MaxSteps int `yaml:"max_steps,omitempty"`
	// MaxParallel overrides the subagent parallelism cap (0 = daemon default).
	MaxParallel int `yaml:"max_parallel,omitempty"`
	// AllowedSubagents restricts which agents this agent may delegate to (empty = all delegatable).
	AllowedSubagents []string `yaml:"allowed_subagents,omitempty"`
	// MemoryRecall toggles automatic shared Alaya recall into <context> (nil = true).
	MemoryRecall *bool `yaml:"memory_recall,omitempty"`
	// MemoryRecallLimit bounds recalled shared memory items (0 = default 8).
	MemoryRecallLimit int `yaml:"memory_recall_limit,omitempty"`
	// Skills toggles `karta skill list/search` for this agent (nil = true).
	Skills *bool `yaml:"skills,omitempty"`
	// MCPs restricts which MCP servers this agent may access (empty = all configured).
	MCPs []string `yaml:"mcps,omitempty"`
	// Compaction selects a context policy ("", "default", "none", "clear", "input-guard").
	Compaction string `yaml:"compaction,omitempty"`

	Path string `yaml:"-"`
}

// WantMemoryRecall reports whether shared Alaya recall should run for this agent.
func (a AgentSpec) WantMemoryRecall() bool {
	return a.MemoryRecall == nil || *a.MemoryRecall
}

// EffectiveMemoryRecallLimit returns the recall limit (default 8).
func (a AgentSpec) EffectiveMemoryRecallLimit() int {
	if a.MemoryRecallLimit > 0 {
		return a.MemoryRecallLimit
	}
	return 8
}

// WantSkills reports whether `karta skill` verbs are offered to this agent.
func (a AgentSpec) WantSkills() bool {
	return a.Skills == nil || *a.Skills
}

func validAgentCompaction(v string) bool {
	switch v {
	case "", "default", "none", "clear", "input-guard":
		return true
	}
	return false
}

// resolveAgentFolder expands a leading ~/ and verifies the folder is an
// absolute path strictly outside the daemon's home directory (Rule 1),
// resolving symlinks through existing ancestors so a symlink outside ~/.zbot
// pointing into ~/.zbot cannot bypass containment.
func resolveAgentFolder(raw, homeDir string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", nil
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		uh, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("folder: cannot resolve home directory: %w", err)
		}
		if p == "~" {
			p = uh
		} else {
			p = filepath.Join(uh, p[2:])
		}
	}
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("folder must be an absolute path or start with ~/ (got %q)", raw)
	}
	clean := filepath.Clean(p)
	if homeDir != "" {
		cleanHome := filepath.Clean(homeDir)
		if insideDir(cleanHome, clean) {
			return "", fmt.Errorf("folder %q must be outside Karta home %q", raw, cleanHome)
		}
		realHome, errH := resolveExistingAncestors(cleanHome)
		realTarget, errT := resolveExistingAncestors(clean)
		if errH == nil && errT == nil && insideDir(realHome, realTarget) {
			return "", fmt.Errorf("folder %q resolves inside Karta home %q", raw, cleanHome)
		}
	}
	return clean, nil
}

func insideDir(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != "..")
}

// resolveExistingAncestors resolves symlinks (including dangling symlinks
// whose target does not exist yet) for the deepest existing ancestor of path
// and reattaches any non-existent trailing segments.
func resolveExistingAncestors(p string) (string, error) {
	cur := filepath.Clean(p)
	var tail []string
	for hops := 0; hops < 40; hops++ {
		realPath, err := filepath.EvalSymlinks(cur)
		if err == nil {
			for i := len(tail) - 1; i >= 0; i-- {
				realPath = filepath.Join(realPath, tail[i])
			}
			return filepath.Clean(realPath), nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		// Handle dangling symlinks (EvalSymlinks returns ErrNotExist when the
		// symlink's target does not exist yet, even though the link itself does).
		if target, lerr := os.Readlink(cur); lerr == nil {
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(cur), target)
			}
			cur = filepath.Clean(target)
			continue
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return filepath.Clean(p), nil
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
	}
	return "", fmt.Errorf("folder: too many symlink hops resolving %q", p)
}

// Reasoning effort levels an agent may declare.
const (
	EffortLow    = "low"
	EffortMedium = "medium"
	EffortHigh   = "high"
	EffortNone   = "none"
)

func validEffort(v string) bool {
	switch v {
	case "", EffortLow, EffortMedium, EffortHigh, EffortNone:
		return true
	}
	return false
}

// loadAgents loads ~/.zbot/agents/*.yaml plus *.md files whose YAML
// frontmatter carries the spec (the markdown body becomes the system
// prompt). The first spec (lexicographic file order) wins a duplicate-name
// conflict; the conflict is reported with both paths.
func loadAgents(snap *Snapshot, dir string, errs *[]LoadError) {
	for _, e := range readKindDir(dir, KindAgent, errs) {
		if e.IsDir() || skipEntry(e.Name()) {
			continue
		}
		path := filepath.Join(dir, e.Name())
		var spec AgentSpec
		switch {
		case isYAML(e.Name()):
			raw, err := os.ReadFile(path)
			if err != nil {
				addErr(errs, path, KindAgent, err)
				continue
			}
			dec := yaml.NewDecoder(strings.NewReader(string(raw)))
			dec.KnownFields(true)
			if err := dec.Decode(&spec); err != nil {
				addErr(errs, path, KindAgent, fmt.Errorf("decode: %w", err))
				continue
			}
		case filepath.Ext(e.Name()) == ".md":
			raw, err := os.ReadFile(path)
			if err != nil {
				addErr(errs, path, KindAgent, err)
				continue
			}
			fm, body, ok := splitFrontmatter(string(raw))
			if !ok {
				addErr(errs, path, KindAgent, fmt.Errorf("no YAML frontmatter"))
				continue
			}
			if err := decodeFrontmatter(fm, &spec); err != nil {
				addErr(errs, path, KindAgent, fmt.Errorf("frontmatter decode: %w", err))
				continue
			}
			if spec.SystemPrompt == "" {
				spec.SystemPrompt = strings.TrimSpace(body)
			}
		default:
			continue
		}
		if spec.Name == "" {
			addErr(errs, path, KindAgent, fmt.Errorf("agent name is required"))
			continue
		}
		if !validEffort(spec.ReasoningEffort) {
			addErr(errs, path, KindAgent, fmt.Errorf("reasoning_effort must be one of %s, %s, %s, %s (got %q)", EffortLow, EffortMedium, EffortHigh, EffortNone, spec.ReasoningEffort))
			continue
		}
		validGroups := true
		for _, group := range spec.RequiredToolGroups {
			if len(group) == 0 {
				validGroups = false
			}
			for _, name := range group {
				if strings.TrimSpace(name) == "" {
					validGroups = false
				}
			}
		}
		if !validGroups {
			addErr(errs, path, KindAgent, fmt.Errorf("required_tool_groups must contain nonempty groups of tool names"))
			continue
		}
		if spec.MaxOutputTokens < 0 || spec.MaxOutputTokens > 131072 {
			addErr(errs, path, KindAgent, fmt.Errorf("max_output_tokens must be between 0 and 131072"))
			continue
		}
		if strings.TrimSpace(spec.Ward) != "" && strings.TrimSpace(spec.Folder) != "" {
			addErr(errs, path, KindAgent, fmt.Errorf("ward and folder are mutually exclusive"))
			continue
		}
		spec.Ward = strings.TrimSpace(spec.Ward)
		if spec.Folder != "" {
			resolved, ferr := resolveAgentFolder(spec.Folder, filepath.Dir(dir))
			if ferr != nil {
				addErr(errs, path, KindAgent, ferr)
				continue
			}
			spec.Folder = resolved
		}
		if spec.MaxSteps < 0 || spec.MaxSteps > 96 {
			addErr(errs, path, KindAgent, fmt.Errorf("max_steps must be between 0 and 96"))
			continue
		}
		if spec.MaxParallel < 0 || spec.MaxParallel > 32 {
			addErr(errs, path, KindAgent, fmt.Errorf("max_parallel must be between 0 and 32"))
			continue
		}
		if spec.MemoryRecallLimit < 0 || spec.MemoryRecallLimit > 64 {
			addErr(errs, path, KindAgent, fmt.Errorf("memory_recall_limit must be between 0 and 64"))
			continue
		}
		if !validAgentCompaction(spec.Compaction) {
			addErr(errs, path, KindAgent, fmt.Errorf("compaction must be one of default, none, clear, input-guard (got %q)", spec.Compaction))
			continue
		}
		spec.PromptKind = strings.TrimSpace(spec.PromptKind)
		if spec.PromptKind != "" && !agentPromptKindRe.MatchString(spec.PromptKind) {
			addErr(errs, path, KindAgent, fmt.Errorf("prompt_kind must match [a-z][a-z0-9_]* (got %q)", spec.PromptKind))
			continue
		}
		spec.Path = path
		if existing, dup := snap.Agents[spec.Name]; dup {
			addErr(errs, path, KindAgent, fmt.Errorf("duplicate agent name %q (keeping %s)", spec.Name, existing.Path))
			continue
		}
		snap.Agents[spec.Name] = spec
	}
}
