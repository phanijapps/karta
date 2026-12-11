package config

import (
	"reflect"
	"strings"
	"testing"
)

// TestAnalystAndSkillsKnobsAreRetired (38d): `intent_analysis:` and
// `skills.injection` are retired — a home that still carries them loads
// (whatever the old value said), the keys are named for the boot notice,
// and nothing reads them; `skills.semantic_model` (35b) stays live.
func TestAnalystAndSkillsKnobsAreRetired(t *testing.T) {
	paths := NewPaths(t.TempDir())
	writeConfig(t, paths, "server:\n    address: 127.0.0.1:9999\nintent_analysis:\n    enabled: false\n    model: p/m\nskills:\n    injection: inline\n    semantic_model: q/n\n")
	cfg, err := Load(paths)
	if err != nil {
		t.Fatalf("a home with the retired knobs must load: %v", err)
	}
	if got := cfg.RetiredConfigKeys(); !reflect.DeepEqual(got, []string{"intent_analysis", "skills.injection"}) {
		t.Fatalf("retired keys = %q", got)
	}
	if cfg.Skills.SemanticModel != "q/n" {
		t.Fatalf("the live key beside them: %q", cfg.Skills.SemanticModel)
	}
	// the engine keys (30) are named the same way; a clean home names none
	writeConfig(t, paths, "server:\n    address: 127.0.0.1:9999\nengine: eino\n")
	if cfg, err = Load(paths); err != nil || !reflect.DeepEqual(cfg.RetiredConfigKeys(), []string{"engine"}) {
		t.Fatalf("engine keys: %q %v", cfg.RetiredConfigKeys(), err)
	}
	writeConfig(t, paths, "server:\n    address: 127.0.0.1:9999\n")
	if cfg, err = Load(paths); err != nil || len(cfg.RetiredConfigKeys()) != 0 {
		t.Fatalf("a clean home: %q %v", cfg.RetiredConfigKeys(), err)
	}
	_ = strings.TrimSpace
}
