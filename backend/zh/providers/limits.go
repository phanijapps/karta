package providers

// Model-derived limits (intent-analyst-agent S1): the context window of
// a model comes from (1) the provider itself at refresh — Ollama's
// native /api/show reports `<family>.context_length`, one suffix match
// covers every family; (2) the limits table — a small built-in plus the
// user-editable config/providers/model_limits.yaml keyed by model-id
// prefix; (3) the 32,000 fallback. No model reports a separate output
// cap through these paths, so one number — the window — is the model's
// limit. providers.ResolveWindow is the single chain every consumer
// (the intent wrapper's seam, the settings derivation, the test
// endpoint) walks.

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// WindowSource names where a resolved context window came from.
type WindowSource string

const (
	// WindowOllama — discovered from the provider at refresh.
	WindowOllama WindowSource = "ollama"
	// WindowFile — the operator's model_limits.yaml entry.
	WindowFile WindowSource = "file"
	// WindowTable — the built-in, cited limits table.
	WindowTable WindowSource = "table"
	// WindowFallback — nobody declares a window: the 128K default.
	WindowFallback WindowSource = "fallback"
)

// DefaultContextWindow is the window assumed when nothing declares one
// (operator decision 2026-12-01: 128K in / 64K out).
const DefaultContextWindow = 128000

// DefaultReserveTokens is the output reserve subtracted from every window
// to yield the input budget, unless a model_limits.yaml entry overrides it.
const DefaultReserveTokens = 64000

// MinInputTokens is the floor below which a resolved budget is a
// configuration error rather than a usable run: a window that cannot fit
// the reserve plus a real request must fail loudly, not clamp to 1.
const MinInputTokens = 8000

// FallbackContextWindow is kept as an alias for callers that predate the
// rename.
const FallbackContextWindow = DefaultContextWindow

// LimitsFileName is the user-editable table under config/providers/.
const LimitsFileName = "model_limits.yaml"

// LimitsStem is the reserved provider-file stem the table occupies
// (never a provider name).
const LimitsStem = "model_limits"

type limitEntry struct {
	prefix string // match: model id starts with prefix
	window int
	// reserve is the per-model output reserve, 0 = use the default. Only
	// file entries set it.
	reserve int
}

// builtinLimits are the shipped entries (model-id prefix → window).
// Deliberately tiny: numbers are recorded only when verified.
var builtinLimits = []limitEntry{
	// Z.ai GLM family. Exact integers from OpenRouter's provider catalog
	// (https://openrouter.ai/api/v1/models, provider z-ai), cross-checked
	// against Z.ai's own model cards (docs.z.ai/guides/llm/glm-*), which
	// publish the same limits rounded ("1M", "200K", "128K"). Where the two
	// disagree on max output (OpenRouter reports up-to-ceiling figures like
	// 943718 for 5.3/5.2), the provider's documented 128K cap governs — but
	// the WINDOW is what this table records, and that agrees everywhere.
	//
	// "1M" = 1,048,576 (2^20; also AWS Bedrock's model card for zai-glm-5-3).
	// "200K" is TWO exact values: 204,800 (200*1024) for 5/5.1/4.7, and
	// 202,752 (198*1024) for 5-turbo/4.6/5v-turbo. Verified per model.
	{"glm-5.3-flashx-legal", 1048576, 0}, // z-ai/glm-5.3-flashx-legal
	{"glm-5.3-flashx", 1048576, 0},       // z-ai/glm-5.3-flashx (Z.ai: 1M / 128K)
	{"glm-5.3-flash", 1048576, 0},        // z-ai/glm-5.3-flash (Z.ai: 1M / 128K)
	{"glm-5.3", 1048576, 0},              // z-ai/glm-5.3   (Z.ai: 1M / 128K; Bedrock: 1048576)
	{"glm-5.2", 1048576, 0},              // z-ai/glm-5.2   (Z.ai: 1M / 128K)
	{"glm-5.1", 204800, 0},               // z-ai/glm-5.1   (Z.ai: 200K / 128K; exact 204800)
	{"glm-5-turbo", 202752, 0},           // z-ai/glm-5-turbo (Z.ai: 200K; exact 202752)
	{"glm-5", 204800, 0},                 // z-ai/glm-5     (Z.ai: 200K / 128K; exact 204800)
	{"glm-4.7-flash", 131072, 0},         // z-ai/glm-4.7-flash (NOT 200K like its siblings)
	{"glm-4.7", 204800, 0},               // z-ai/glm-4.7   (Z.ai: 200K / 128K; exact 204800)
	{"glm-4.6v", 131072, 0},              // z-ai/glm-4.6v
	{"glm-4.6", 202752, 0},               // z-ai/glm-4.6   (Z.ai: 128K→200K; exact 202752)
	{"glm-4.5v", 65536, 0},               // z-ai/glm-4.5v
	{"glm-4.5-air", 131072, 0},           // z-ai/glm-4.5-air (Z.ai: 128K / 96K)
	{"glm-4.5", 131072, 0},               // z-ai/glm-4.5   (Z.ai: 128K / 96K)
	// Non-Z.ai models that report no window through their provider and
	// were verified against primary sources (2026-12-01):
	{"minimax-m2.7", 204800, 0},                                                                                             // MiniMax M2.7: platform.minimax.io + OpenRouter: 204800 / 131072
	{"qwen3.5:397b", 262144, 0},                                                                                             // Qwen3.5-397B-A17B (Ollama id qwen3.5:397b-cloud): HF card 262,144 native
	{"gemini-3-flash-preview", 1048576, 0},                                                                                  // Google: 1,048,576 input / 65,536 output
	{"gpt-oss", 131072, 0},                                                                                                  // gpt-oss-120b/20b: 131,072 context (OpenAI model card)
	{"llama3.1", 131072, 0},                                                                                                 // Llama 3.1: 128K context
	{"llama3.2", 131072, 0},                                                                                                 // Llama 3.2: 128K context
	{"nemotron-3-super", 262144, 0},                                                                                         // NVIDIA Nemotron-3-Super: 256K
	{"qwen3-vl", 262144, 0},                                                                                                 // Qwen3-VL: 256K native
	{"qwen3:32b", 40960, 0},                                                                                                 // Ollama reports 40960 for the 32b tag specifically
	{"bge-large", 512, 0}, {"mxbai-embed-large", 512, 0}, {"nomic-embed-text", 2048, 0}, {"snowflake-arctic-embed", 512, 0}, // embedding models: tiny windows by design
}

// Limits is an immutable prefix → window table (longest match wins).
type Limits struct {
	entries []limitEntry
	// filePrefixes marks entries that came from model_limits.yaml, so
	// resolution can name the source ("file" vs "table").
	filePrefixes map[string]bool
}

// NewLimits merges entries into one table; later entries with the same
// prefix override earlier ones (file over built-in).
func NewLimits(builtin, file []limitEntry) *Limits {
	// A user's model_limits.yaml entry beats the built-in table even when a
	// built-in entry is MORE specific: an operator override of "glm-5.3*"
	// must take effect for glm-5.3-flash too. So file entries shadow every
	// built-in entry they are a prefix of.
	var kept []limitEntry
	for _, b := range builtin {
		shadowed := false
		for _, f := range file {
			if strings.HasPrefix(b.prefix, f.prefix) {
				shadowed = true
				break
			}
		}
		if !shadowed {
			kept = append(kept, b)
		}
	}
	entries := append([]limitEntry{}, file...)
	entries = append(entries, kept...)
	// Longest prefix first so the most specific match wins among equals.
	sort.Slice(entries, func(i, j int) bool {
		if len(entries[i].prefix) != len(entries[j].prefix) {
			return len(entries[i].prefix) > len(entries[j].prefix)
		}
		return entries[i].prefix < entries[j].prefix
	})
	fp := make(map[string]bool, len(file))
	for _, e := range file {
		fp[e.prefix] = true
	}
	return &Limits{entries: entries, filePrefixes: fp}
}

// lookupEntry finds the longest matching entry and reports whether it came
// from the operator's file.
func (l *Limits) lookupEntry(modelID string) (window, reserve int, fromFile bool) {
	if l == nil {
		return 0, 0, false
	}
	for _, e := range l.entries {
		if e.window > 0 && len(e.prefix) > 0 && len(modelID) >= len(e.prefix) && modelID[:len(e.prefix)] == e.prefix {
			return e.window, e.reserve, l.filePrefixes[e.prefix]
		}
	}
	return 0, 0, false
}

// BuiltinLimits returns the shipped table.
func BuiltinLimits() *Limits { return NewLimits(builtinLimits, nil) }

// Lookup resolves a model id against the table.
func (l *Limits) Lookup(modelID string) (int, bool) {
	w, _, _ := l.lookupEntry(modelID)
	return w, w > 0
}

// limitsFile is the on-disk shape (strict: unknown keys rejected).
// limitsFile is model_limits.yaml. Each model key maps either to a bare
// window (int) or to a structured entry with an optional output reserve:
//
//	models:
//	  "glm-5.3*": 1048576
//	  "qwen3:32b": {window: 40960, reserve_output: 8192}
type limitsFile struct {
	Models map[string]limitsValue `yaml:"models"`
}

type limitsValue struct {
	window        int
	reserveOutput int
}

func (v *limitsValue) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		var w int
		if err := node.Decode(&w); err != nil {
			return fmt.Errorf("model_limits: want an integer window or {window, reserve_output}: %w", err)
		}
		v.window = w
		return nil
	}
	var raw struct {
		Window        int `yaml:"window"`
		ReserveOutput int `yaml:"reserve_output"`
	}
	if err := node.Decode(&raw); err != nil {
		return err
	}
	if raw.Window <= 0 {
		return fmt.Errorf("model_limits: structured entry needs a positive window")
	}
	v.window, v.reserveOutput = raw.Window, raw.ReserveOutput
	return nil
}

// LoadLimitsFile reads config/providers/model_limits.yaml. An absent
// file is an empty table; a present file must decode strictly.
func LoadLimitsFile(dir string) ([]limitEntry, error) {
	raw, err := os.ReadFile(filepath.Join(dir, LimitsFileName))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var f limitsFile
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	entries := make([]limitEntry, 0, len(f.Models))
	for pattern, v := range f.Models {
		// A trailing `*` is the documented glob form; both it and the
		// bare prefix match the same way.
		prefix := strings.TrimSuffix(pattern, "*")
		if prefix == "" || v.window <= 0 {
			continue
		}
		if v.reserveOutput < 0 {
			v.reserveOutput = 0
		}
		entries = append(entries, limitEntry{prefix: prefix, window: v.window, reserve: v.reserveOutput})
	}
	return entries, nil
}

// reloadLimitsLocked re-reads the limits table (hot-reloaded with the
// directory). A broken table keeps the last good one serving and is
// logged — unlike a broken provider file it never blocks the set.
func (s *Store) reloadLimitsLocked() {
	file, err := LoadLimitsFile(s.dir)
	if err != nil {
		log.Printf("providers: %s: %v (last good limits table serving)", LimitsFileName, err)
		return
	}
	s.limits.Store(NewLimits(builtinLimits, file))
}

// Limits returns the current model-limits table (never nil).
func (s *Store) Limits() *Limits {
	if l := s.limits.Load(); l != nil {
		return l
	}
	return BuiltinLimits()
}

// ResolveWindow walks the chain for one catalog model: discovered →
// table → fallback.
func ResolveWindow(m Model, limits *Limits) (int, WindowSource) {
	window, _, src := Resolve(m, limits)
	return window, src
}

// Resolve returns the model's window, the output reserve that applies to
// it, and where the window came from. The reserve is non-zero only when a
// file entry declared one; callers apply DefaultReserveTokens otherwise.
func Resolve(m Model, limits *Limits) (window, reserve int, src WindowSource) {
	// The operator's file is the first word on a model's window; the
	// provider's own report is next (it is the running model's metadata,
	// but a tag can under- or over-report and the operator may know
	// better); then the cited table; then the default.
	if w, r, fromFile := limits.lookupEntry(m.ID); w > 0 && fromFile {
		return w, r, WindowFile
	}
	if m.ContextWindow > 0 {
		return m.ContextWindow, 0, WindowOllama
	}
	if w, r, _ := limits.lookupEntry(m.ID); w > 0 {
		return w, r, WindowTable
	}
	return DefaultContextWindow, 0, WindowFallback
}

// WriteLimitsFile writes a model_limits.yaml for tests and tooling. Each
// entry becomes a structured model key; reserve 0 omits the reserve.
func WriteLimitsFile(dir string, entries map[string]LimitEntry) error {
	var b strings.Builder
	b.WriteString("models:\n")
	for pattern, e := range entries {
		if e.Reserve > 0 {
			fmt.Fprintf(&b, "  %q: {window: %d, reserve_output: %d}\n", pattern, e.Window, e.Reserve)
		} else {
			fmt.Fprintf(&b, "  %q: %d\n", pattern, e.Window)
		}
	}
	return os.WriteFile(filepath.Join(dir, LimitsFileName), []byte(b.String()), 0o644)
}

// LimitEntry is one model_limits.yaml entry: a window and an optional reserve.
type LimitEntry struct {
	Window  int
	Reserve int
}
