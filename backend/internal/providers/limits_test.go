package providers

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

// The resolution chain: discovered → table → fallback, with the source
// reported alongside.
func TestResolveWindowChain(t *testing.T) {
	limits := NewLimits(builtinLimits, []limitEntry{{prefix: "deepseek-v4", window: 163840}})
	cases := []struct {
		m    Model
		want int
		src  WindowSource
	}{
		{Model{ID: "glm5:latest", ContextWindow: 1048576}, 1048576, WindowOllama},
		{Model{ID: "glm-5.3-flash"}, 1048576, WindowTable},                    // built-in: Z.ai 1M window (docs.z.ai)
		{Model{ID: "deepseek-v4.1-flash"}, 163840, WindowFile},                // file entry
		{Model{ID: "glm-5.3-flash", ContextWindow: 4096}, 4096, WindowOllama}, // discovered beats table
		{Model{ID: "mystery"}, 128000, WindowFallback},                        // the 128K default
	}
	for _, c := range cases {
		w, src := ResolveWindow(c.m, limits)
		if w != c.want || src != c.src {
			t.Errorf("%+v: got %d/%s want %d/%s", c.m, w, src, c.want, c.src)
		}
	}
	if _, src := ResolveWindow(Model{ID: "x"}, nil); src != WindowFallback {
		t.Fatal("a nil table still resolves to the fallback")
	}
}

// The file is strict, overrides the built-in table, and accepts the
// documented glob form; an absent file is an empty table.
func TestLimitsFileOverridesBuiltIn(t *testing.T) {
	dir := t.TempDir()
	if entries, err := LoadLimitsFile(dir); err != nil || entries != nil {
		t.Fatalf("absent file: %v %v", entries, err)
	}
	file := filepath.Join(dir, LimitsFileName)
	raw := "models:\n  \"glm-5.3*\": 200000\n  \"gpt-x*\": 400000\n  \"bad\": 0\n"
	if err := os.WriteFile(file, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := LoadLimitsFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	limits := NewLimits(builtinLimits, entries)
	if w, ok := limits.Lookup("glm-5.3-flash"); !ok || w != 200000 {
		t.Fatalf("file must override built-in: %d %v", w, ok)
	}
	if w, ok := limits.Lookup("gpt-x-1"); !ok || w != 400000 {
		t.Fatalf("glob form matches as a prefix: %d %v", w, ok)
	}
	if _, ok := limits.Lookup("bad"); ok {
		t.Fatal("a non-positive window is dropped")
	}
	// Unknown key → strict error (the table is user-edited; silent
	// typos would hide a mistyped prefix).
	if err := os.WriteFile(file, []byte("modelz:\n  a: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadLimitsFile(dir); err == nil {
		t.Fatal("unknown key must fail strictly")
	}
	// Longest prefix wins when two entries overlap.
	l2 := NewLimits([]limitEntry{{prefix: "glm", window: 1000}, {prefix: "glm-5", window: 2000}}, nil)
	if w, _ := l2.Lookup("glm-5.3"); w != 2000 {
		t.Fatalf("longest prefix wins: %d", w)
	}
	// The YAML glob form decodes as written.
	var f limitsFile
	if err := yaml.Unmarshal([]byte(raw), &f); err != nil || f.Models["glm-5.3*"].window != 200000 {
		t.Fatalf("yaml shape: %v %v", f, err)
	}
}

// The limits table shares config/providers/ without entering the
// provider namespace: its stem is reserved and its file is skipped by
// the provider loader; the store serves the merged table.
func TestModelLimitsStemReserved(t *testing.T) {
	if ValidManagedName(LimitsStem) {
		t.Fatal("model_limits must not be a valid provider name")
	}
	s, _, paths := newTestStore(t)
	if err := os.WriteFile(filepath.Join(paths.ProvidersDir, LimitsFileName), []byte("models:\n  \"zz-*\": 123000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Reload(); err != nil {
		t.Fatalf("the limits file must not break the provider reload: %v", err)
	}
	if files, errs := loadProviderFiles(paths.ProvidersDir); len(errs) != 0 || len(files) != 0 {
		t.Fatalf("limits file leaked into the provider set: %v %v", files, errs)
	}
	if w, ok := s.Limits().Lookup("zz-1"); !ok || w != 123000 {
		t.Fatalf("store serves the file table: %d %v", w, ok)
	}
	// A broken table keeps the last good one serving.
	if err := os.WriteFile(filepath.Join(paths.ProvidersDir, LimitsFileName), []byte("nope: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = s.Reload()
	if w, ok := s.Limits().Lookup("zz-1"); !ok || w != 123000 {
		t.Fatalf("last good table must keep serving after a broken edit: %d %v", w, ok)
	}
}

// TestBuiltinLimitsPerModel pins every catalogued model to its verified
// window. Each row names the source the number came from (2026-12-01):
// OpenRouter's z-ai provider catalog cross-checked with docs.z.ai model
// cards (Z.ai publishes "1M"/"200K"/"128K" rounded; the integers here are
// the provider's exact figures). If a number here changes, change it with a
// citation, not from memory — a wrong window silently breaks the budget.
func TestBuiltinLimitsPerModel(t *testing.T) {
	cases := []struct {
		model  string
		window int
		source string
	}{
		{"glm-5.3", 1048576, "openrouter z-ai + docs.z.ai 1M + AWS bedrock 1048576"},
		{"glm-5.3-flash", 1048576, "openrouter z-ai + docs.z.ai 1M"},
		{"glm-5.3-flashx", 1048576, "openrouter z-ai + docs.z.ai 1M"},
		{"glm-5.3-flashx-legal", 1048576, "openrouter z-ai"},
		{"glm-5.2", 1048576, "openrouter z-ai + docs.z.ai 1M"},
		{"glm-5.1", 204800, "openrouter z-ai exact 204800 (docs: 200K)"},
		{"glm-5-turbo", 202752, "openrouter z-ai exact 202752 (docs: 200K)"},
		{"glm-5", 204800, "openrouter z-ai exact 204800 (docs: 200K)"},
		{"glm-4.7", 204800, "openrouter z-ai exact 204800 (docs: 200K)"},
		{"glm-4.7-flash", 131072, "openrouter z-ai: NOT 200K like its siblings"},
		{"glm-4.6v", 131072, "openrouter z-ai"},
		{"glm-4.6", 202752, "openrouter z-ai exact 202752 (docs: 200K)"},
		{"glm-4.5v", 65536, "openrouter z-ai"},
		{"glm-4.5-air", 131072, "openrouter z-ai + docs.z.ai 128K/96K"},
		{"glm-4.5", 131072, "openrouter z-ai + docs.z.ai 128K/96K"},
		{"minimax-m2.7:cloud", 204800, "platform.minimax.io + openrouter 204800/131072"},
		{"qwen3.5:397b-cloud", 262144, "HF Qwen3.5-397B-A17B card: 262144 native"},
		{"gemini-3-flash-preview:cloud", 1048576, "Google: 1048576 in / 65536 out"},
		{"gpt-oss:latest", 131072, "OpenAI gpt-oss model card 131072"},
		{"llama3.1:8b", 131072, "Meta Llama 3.1 128K"},
		{"llama3.2:3b", 131072, "Meta Llama 3.2 128K"},
		{"nemotron-3-super:cloud", 262144, "NVIDIA Nemotron-3-Super 256K"},
		{"qwen3-vl:30b", 262144, "Qwen3-VL 256K native"},
		{"qwen3:32b", 40960, "Ollama tag metadata"},
	}
	l := BuiltinLimits()
	for _, c := range cases {
		w, ok := l.Lookup(c.model)
		if !ok || w != c.window {
			t.Errorf("%s: got %d (found=%v), want %d [%s]", c.model, w, ok, c.window, c.source)
		}
	}
	// Ollama-discovered windows still beat the table for the same model.
	if m := (Model{ID: "glm-5.3:cloud", ContextWindow: 1048576}); true {
		if w, src := ResolveWindow(m, l); w != 1048576 || src != WindowOllama {
			t.Fatalf("discovered window must win: %d %v", w, src)
		}
	}
	// A user file override beats a MORE SPECIFIC built-in entry.
	file := []limitEntry{{prefix: "glm-5.3", window: 123456}}
	if w, ok := NewLimits(builtinLimits, file).Lookup("glm-5.3-flash"); !ok || w != 123456 {
		t.Fatalf("user override did not shadow the specific built-in entry: %d %v", w, ok)
	}
}

// TestLimitsFileStructuredEntry: a file entry may be a bare window or carry
// its own output reserve; the glob form and the bare-prefix form both match.
func TestLimitsFileStructuredEntry(t *testing.T) {
	dir := t.TempDir()
	raw := "models:\n  \"glm-5.3*\": {window: 1048576, reserve_output: 32000}\n  \"qwen3:32b\": 40960\n"
	if err := os.WriteFile(filepath.Join(dir, LimitsFileName), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := LoadLimitsFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	l := NewLimits(builtinLimits, entries)
	if w, r, fromFile := l.lookupEntry("glm-5.3-flash"); w != 1048576 || r != 32000 || !fromFile {
		t.Fatalf("structured entry: %d %d %v", w, r, fromFile)
	}
	if w, r, fromFile := l.lookupEntry("qwen3:32b"); w != 40960 || r != 0 || !fromFile {
		t.Fatalf("bare entry: %d %d %v", w, r, fromFile)
	}
}

// TestResolveOrderIsFileProviderTableDefault pins the single chain.
func TestResolveOrderIsFileProviderTableDefault(t *testing.T) {
	file := []limitEntry{{prefix: "glm-5.3", window: 999999, reserve: 11111}}
	l := NewLimits(builtinLimits, file)
	// 1. file wins, and carries its reserve.
	if w, r, src := Resolve(Model{ID: "glm-5.3-flash", ContextWindow: 1048576}, l); w != 999999 || r != 11111 || src != WindowFile {
		t.Fatalf("file: %d %d %v", w, r, src)
	}
	// 2. provider-reported beats table (ollama-only model not in file).
	if w, r, src := Resolve(Model{ID: "llama3.1:8b", ContextWindow: 131072}, l); w != 131072 || r != 0 || src != WindowOllama {
		t.Fatalf("provider: %d %d %v", w, r, src)
	}
	// 3. built-in table for a Z.ai model with no file entry.
	if w, _, src := Resolve(Model{ID: "glm-5.1"}, l); w != 204800 || src != WindowTable {
		t.Fatalf("table: %d %v", w, src)
	}
	// 4. the 128K default.
	if w, _, src := Resolve(Model{ID: "totally-unknown"}, l); w != DefaultContextWindow || src != WindowFallback {
		t.Fatalf("default: %d %v", w, src)
	}
	if DefaultContextWindow != 128000 || DefaultReserveTokens != 64000 {
		t.Fatalf("defaults drifted: %d %d", DefaultContextWindow, DefaultReserveTokens)
	}
}
