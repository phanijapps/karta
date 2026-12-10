package config

import (
	"context"
	"os"

	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"zbot/shard/engine/sysprompt"
)

// TestPromptKindsSeed (27): a fresh home seeds the three kinds and the
// plan protocol, write-once — a later edit or deletion sticks; the seeded
// kinds load and validate.
func TestPromptKindsSeed(t *testing.T) {
	home := t.TempDir()
	paths := NewPaths(home)
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	kinds := filepath.Join(paths.ConfigDir("prompts"), PromptKindsDirName)
	for _, f := range []string{"quick_chat.yaml", "research.yaml", "intent_analysis.yaml"} {
		if _, err := os.Stat(filepath.Join(kinds, f)); err != nil {
			t.Fatalf("kind %s not seeded: %v", f, err)
		}
	}
	plan, err := os.ReadFile(filepath.Join(paths.ConfigDir("prompts"), PlanProtocolPromptName))
	if err != nil || !strings.Contains(string(plan), PlanProtocolBody) {
		t.Fatalf("plan protocol seed: %v %q", err, plan)
	}
	if err := sysprompt.Validate(kinds); err != nil {
		t.Fatalf("seeded kinds do not validate: %v", err)
	}
	research, _ := os.ReadFile(filepath.Join(kinds, "research.yaml"))
	osName, _ := osSectionFor("auto", "linux")
	for _, want := range []string{"- role!: role.md\n", "- soul: soul.md\n", "- os: " + osName + ".md\n", "- method: method.md\n", "- einohand.protocol: " + HandResearchPromptName + "\n", "- einohand.budget: $budget\n", "- context: $recall\n", "- task_analysis: $task_analysis\n", "- eino.ward_step: $ward_step\n", "- einohand.ward_step: $karta_ward_step\n", "- skills: $skills\n", "- eino.tools: tools.md\n", "- eino.roster: $roster\n"} {
		if !strings.Contains(string(research), want) {
			t.Fatalf("research.yaml lacks %q:\n%s", want, research)
		}
	}
	if strings.Index(string(research), "- einohand.protocol: ") > strings.Index(string(research), "- context: $recall") {
		t.Fatalf("the static sections come before the dynamic ones:\n%s", research)
	}
	// the shipped order, pinned whole
	order := []string{"- role!: role.md\n", "- soul: soul.md\n", "- os: " + osName + ".md\n", "- eino.tools: tools.md\n", "- eino.protocol: research-protocol.md\n", "- method: method.md\n", "- einohand.protocol: " + HandResearchPromptName + "\n", "- einohand.budget: $budget\n", "- context: $recall\n", "- task_analysis: $task_analysis\n", "- eino.ward_step: $ward_step\n", "- einohand.ward_step: $karta_ward_step\n", "- skills: $skills\n", "- eino.roster: $roster\n"}
	last := -1
	for _, line := range order {
		i := strings.Index(string(research), line)
		if i < 0 || i < last {
			t.Fatalf("%q missing or out of order in:\n%s", line, research)
		}
		last = i
	}
	qOrder := []string{"- role!: role.md\n", "- soul: soul.md\n", "- os: " + osName + ".md\n", "- method: method.md\n", "- context: $recall\n", "- eino.roster: $roster\n"}
	quickBytes, _ := os.ReadFile(filepath.Join(kinds, "quick_chat.yaml"))
	last = -1
	for _, line := range qOrder {
		i := strings.Index(string(quickBytes), line)
		if i < 0 || i < last {
			t.Fatalf("quick_chat: %q missing or out of order in:\n%s", line, quickBytes)
		}
		last = i
	}
	quick, _ := os.ReadFile(filepath.Join(kinds, "quick_chat.yaml"))
	// Quick Chat advertises the chat plane's tools on eino (15): the
	// roster input is the marker the exchange fills; the hand build skips it
	for _, want := range []string{"- context: $recall\n", "- eino.roster: $roster\n"} {
		if !strings.Contains(string(quick), want) {
			t.Fatalf("quick_chat.yaml lacks %q:\n%s", want, quick)
		}
	}
	for _, no := range []string{"protocol", "task_analysis", "eino.tools"} {
		if strings.Contains(string(quick), no) {
			t.Fatalf("quick_chat.yaml carries %q:\n%s", no, quick)
		}
	}
	// write-once: with the marker present, an edit survives and a deletion
	// stays deleted (the marker is what makes deletions final)
	edited := filepath.Join(kinds, "soul.yaml")
	if err := os.WriteFile(edited, []byte("- role!: role.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rp := filepath.Join(kinds, "research.yaml")
	if err := os.WriteFile(rp, []byte("# mine\n- role!: role.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(kinds, "quick_chat.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(rp); string(again) != "# mine\n- role!: role.md\n" {
		t.Fatalf("an edited kind was overwritten:\n%s", again)
	}
	if _, err := os.Stat(filepath.Join(kinds, "quick_chat.yaml")); !os.IsNotExist(err) {
		t.Fatalf("a deleted kind resurrected (%v)", err)
	}
	// a first run that wrote the files but crashed before its marker: the
	// publish step itself must keep the edit (a deleted file is seeded
	// again — nothing recorded the deletion)
	if err := os.Remove(filepath.Join(home, promptKindsSeedMarker)); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(rp); string(again) != "# mine\n- role!: role.md\n" {
		t.Fatalf("without the marker an edited kind was overwritten:\n%s", again)
	}
	if _, err := os.Stat(filepath.Join(kinds, "quick_chat.yaml")); err != nil {
		t.Fatalf("without the marker a deleted kind is seeded again: %v", err)
	}
}

// TestRetiredSystemPromptKeyTranslated (27): a home whose config.yaml still
// carries a non-default system_prompt selection gets it translated into the
// two kinds once; afterwards the key is ignored and the selection is
// reported as non-default so boot can say so.
func TestRetiredSystemPromptKeyTranslated(t *testing.T) {
	home := t.TempDir()
	paths := NewPaths(home)
	if err := os.MkdirAll(paths.ConfigDir(""), 0o755); err != nil {
		t.Fatal(err)
	}
	cfgFile := paths.ConfigFile
	if err := Bootstrap(context.Background(), paths); err != nil { // writes the default config.yaml, seeds everything once
		t.Fatal(err)
	}
	// a pre-27 home: the kinds are removed and the marker reset, and the
	// retired key carries an operator's selection
	raw, err := os.ReadFile(cfgFile)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["system_prompt"]; ok {
		t.Fatalf("a fresh config.yaml must not carry the retired key:\n%s", raw)
	}
	// a pre-27 home carried it: put an operator's selection back
	doc["system_prompt"] = map[string]any{"role": "my-role", "soul": "", "os": "none", "tools": "", "custom": []string{"alpha", "beta"}}
	edited, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgFile, edited, 0o644); err != nil {
		t.Fatal(err)
	}
	kinds := filepath.Join(paths.ConfigDir("prompts"), PromptKindsDirName)
	for _, f := range []string{"quick_chat.yaml", "research.yaml", "intent_analysis.yaml"} {
		_ = os.Remove(filepath.Join(kinds, f))
	}
	if err := os.Remove(filepath.Join(home, promptKindsSeedMarker)); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	research, _ := os.ReadFile(filepath.Join(kinds, "research.yaml"))
	for _, want := range []string{"- role!: my-role.md\n", "- method: method.md\n", "- alpha: alpha.md\n", "- beta: beta.md\n", "- eino.roster: $roster\n"} {
		if !strings.Contains(string(research), want) {
			t.Fatalf("translated research.yaml lacks %q:\n%s", want, research)
		}
	}
	for _, no := range []string{"- soul:", "- os:", "eino.tools", "research-protocol"} {
		if strings.Contains(string(research), no) {
			t.Fatalf("translated research.yaml must not carry %q:\n%s", no, research)
		}
	}
	quick, _ := os.ReadFile(filepath.Join(kinds, "quick_chat.yaml"))
	if strings.Contains(string(quick), "alpha") || !strings.Contains(string(quick), "- role!: my-role.md") || !strings.Contains(string(quick), "- context: $recall") {
		t.Fatalf("translated quick_chat.yaml:\n%s", quick)
	}
	cfg, err := Load(paths)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SystemPromptIsDefault() {
		t.Fatal("a non-default retired selection must be reported as such")
	}
}

// TestWardStepLineMigrates (20): a home seeded before 20 carries the
// unprefixed ward_step line; bootstrap rewrites exactly that line to the
// two engine-prefixed ones — once, and never an owner's own line.
func TestWardStepLineMigrates(t *testing.T) {
	paths := NewPaths(t.TempDir())
	if err := os.MkdirAll(paths.ConfigDir(""), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	rp := filepath.Join(sysprompt.KindsDir(paths.ConfigDir("prompts")), sysprompt.KindResearch+".yaml")
	seeded, _ := os.ReadFile(rp)
	if !strings.Contains(string(seeded), "- einohand.ward_step: $karta_ward_step") {
		t.Fatalf("a fresh home seeds the engine-prefixed lines:\n%s", seeded)
	}
	// a pre-20 home: the unprefixed line, as 27 shipped it
	old := strings.Replace(string(seeded), "- eino.ward_step: $ward_step\n- einohand.ward_step: $karta_ward_step\n", "- ward_step: $ward_step\n", 1)
	if old == string(seeded) {
		t.Fatal("could not reconstruct the pre-20 line")
	}
	if err := os.WriteFile(rp, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(rp)
	if string(got) != string(seeded) {
		t.Fatalf("the unprefixed line was not carried:\n%s", got)
	}
	if info, _ := os.Stat(rp); info.Mode().Perm() != 0o600 {
		t.Fatalf("the rewrite changed the mode to %v", info.Mode().Perm())
	}
	// an owner's own ward_step line is never touched
	mine := strings.Replace(old, "- ward_step: $ward_step", "- ward_step: $my_step", 1)
	if err := os.WriteFile(rp, []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(rp); string(again) != mine {
		t.Fatalf("an owner's line was rewritten:\n%s", again)
	}
}

// TestRetiredSelectionIsTranslatedValidated (27, review P2-9): a retired
// selection that would translate into a kind the grammar rejects fails
// by name — before the marker drops — and an unknown os mode is an
// error, not a silently dropped section; an absent key is the default
// selection (no notice), and a fresh config.yaml no longer carries it.
func TestRetiredSelectionIsTranslatedValidated(t *testing.T) {
	for name, sp := range map[string]SystemPromptConfig{
		"odd stem":   {Role: "role", Custom: []string{"House Rules"}},
		"clash":      {Role: "role", Custom: []string{"method"}},
		"unknown os": {Role: "role", OS: "plan9"},
		"odd role":   {Role: "Role"},
		"input stem": {Role: "$role"},
	} {
		t.Run(name, func(t *testing.T) {
			paths := NewPaths(t.TempDir())
			if err := os.MkdirAll(paths.ConfigDir(""), 0o755); err != nil {
				t.Fatal(err)
			}
			err := seedPromptKinds(context.Background(), paths, sp)
			if err == nil || !strings.Contains(err.Error(), "system_prompt") {
				t.Fatalf("a retired selection that cannot translate must fail naming system_prompt: %v", err)
			}
			if markerExists(paths.Home, promptKindsSeedMarker) {
				t.Fatal("the marker must not drop on a failed translation")
			}
			// nothing is written on a failed translation: the next boot must
			// not find a hybrid home (a translated chat kind, a shipped research)
			if entries, err := os.ReadDir(sysprompt.KindsDir(paths.ConfigDir("prompts"))); err == nil && len(entries) != 0 {
				t.Fatalf("files written before the failure: %v", entries)
			}
		})
	}
	if !(Config{}).SystemPromptIsDefault() {
		t.Fatal("an absent key is the default selection")
	}
	raw, err := yaml.Marshal(Default())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "system_prompt") {
		t.Fatalf("a fresh config.yaml must not carry the retired key:\n%s", raw)
	}
}

// TestResearchKindSeedsTheHandProtocol (28): the seeded research kind gives
// the hand build its own protocol and the budget input, eino its protocol;
// the guidance file seeds write-once.
func TestResearchKindSeedsTheHandProtocol(t *testing.T) {
	home := t.TempDir()
	paths := NewPaths(home)
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	research, _ := os.ReadFile(filepath.Join(sysprompt.KindsDir(paths.ConfigDir("prompts")), sysprompt.KindResearch+".yaml"))
	for _, want := range []string{"- einohand.protocol: " + HandResearchPromptName + "\n", "- einohand.budget: $budget\n", "- eino.protocol: research-protocol.md\n"} {
		if !strings.Contains(string(research), want) {
			t.Fatalf("research.yaml lacks %q:\n%s", want, research)
		}
	}
	if strings.Contains(string(research), "\n- protocol: ") {
		t.Fatalf("the eino-worded protocol still rides every build:\n%s", research)
	}
	body, err := os.ReadFile(filepath.Join(paths.ConfigDir("prompts"), HandResearchPromptName))
	if err != nil || !strings.Contains(string(body), "`karta ward create NAME") || !strings.Contains(string(body), "Do the work by script") {
		t.Fatalf("hand-research.md = %v %q", err, body)
	}
}

// TestResearchKindMigrates (28): a home seeded before 28 carries eino's
// protocol on every build; bootstrap rewrites exactly the shipped lines
// to the new shipped lines — and never an owner's edit.
func TestResearchKindMigrates(t *testing.T) {
	paths := NewPaths(t.TempDir())
	if err := os.MkdirAll(paths.ConfigDir(""), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	rp := filepath.Join(sysprompt.KindsDir(paths.ConfigDir("prompts")), sysprompt.KindResearch+".yaml")
	seeded, _ := os.ReadFile(rp)
	// a pre-28 home: the lines 27 and 20 shipped
	old := strings.Replace(string(seeded), "- eino.protocol: research-protocol.md\n", "- protocol: research-protocol.md\n", 1)
	old = strings.Replace(old, "- einohand.protocol: "+HandResearchPromptName+"\n- einohand.budget: $budget\n", "", 1)
	if old == string(seeded) || !strings.Contains(old, "- einohand.ward_step: $karta_ward_step") {
		t.Fatalf("could not reconstruct the pre-28 kind:\n%s", old)
	}
	if err := os.WriteFile(rp, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(rp); string(got) != string(seeded) {
		t.Fatalf("the pre-28 lines were not carried:\n%s", got)
	}
	// an owner's own line is never touched
	mine := strings.Replace(old, "- soul: soul.md", "- soul: my-soul.md", 1)
	if err := os.WriteFile(rp, []byte(mine), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(rp); string(again) != mine {
		t.Fatalf("an owner's kind was rewritten:\n%s", again)
	}
}

// TestHandResearchSeedsOnAMarkedHome: a home the 27 build marked never
// enters the seeding loop, so the hand build's guidance seeds under its
// own marker — and the migrated kind renders it (reviewer P1-1).
func TestHandResearchSeedsOnAMarkedHome(t *testing.T) {
	paths := NewPaths(t.TempDir())
	if err := os.MkdirAll(paths.ConfigDir(""), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	prompts := paths.ConfigDir("prompts")
	body := filepath.Join(prompts, HandResearchPromptName)
	rp := filepath.Join(sysprompt.KindsDir(prompts), sysprompt.KindResearch+".yaml")
	seeded, _ := os.ReadFile(rp)
	// a 27 home: marked, the file absent, the kind pre-28, mode 0644
	old := strings.Replace(string(seeded), "- eino.protocol: research-protocol.md\n", "- protocol: research-protocol.md\n", 1)
	old = strings.Replace(old, "- einohand.protocol: "+HandResearchPromptName+"\n- einohand.budget: $budget\n", "", 1)
	if err := os.Remove(body); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(paths.Home, handResearchSeedMarker)); err != nil { // 28 never ran here
		t.Fatal(err)
	}
	if err := os.WriteFile(rp, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(rp, 0o644); err != nil { // WriteFile keeps an existing file's mode
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(body); string(got) != handResearchBody {
		t.Fatalf("a marked home did not seed the hand protocol (%d bytes)", len(got))
	}
	info, err := os.Stat(rp)
	if err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("the carried kind lost its mode: %v %v", info, err)
	}
	// the migrated kind names the seeded file (the rendered prompt is
	// proven end to end by the conformance scenario on the hand build)
	if raw, _ := os.ReadFile(filepath.Join(sysprompt.KindsDir(prompts), sysprompt.KindResearch+".yaml")); !strings.Contains(string(raw), "- einohand.protocol: "+HandResearchPromptName+"\n") {
		t.Fatalf("the carried kind does not name the hand protocol:\n%s", raw)
	}
	// the body is the owner's once written: never rewritten
	mine := handResearchBody + "\n(my line)\n"
	if err := os.WriteFile(body, []byte(mine), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(body); string(got) != mine {
		t.Fatal("the owner's hand protocol was rewritten")
	}
}

// TestResearchKindMigratesWithoutOSLine: a home that shipped `os: none`
// carries too, and a kind without comments gets no leading blank line.
func TestResearchKindMigratesWithoutOSLine(t *testing.T) {
	paths := NewPaths(t.TempDir())
	if err := os.MkdirAll(paths.ConfigDir(""), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	prompts := paths.ConfigDir("prompts")
	rp := filepath.Join(sysprompt.KindsDir(prompts), sysprompt.KindResearch+".yaml")
	seeded, _ := os.ReadFile(rp)
	// the pre-28 kind with no os line and no comments
	var old []string
	for _, l := range strings.Split(string(seeded), "\n") {
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "- os:") || l == "- einohand.protocol: "+HandResearchPromptName || l == "- einohand.budget: $budget" {
			continue
		}
		old = append(old, strings.Replace(l, "- eino.protocol:", "- protocol:", 1))
	}
	if err := os.WriteFile(rp, []byte(strings.Join(old, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Bootstrap(context.Background(), paths); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(rp)
	if strings.HasPrefix(string(got), "\n") {
		t.Fatalf("a kind without comments gained a leading blank line:\n%q", got)
	}
	if !strings.Contains(string(got), "- einohand.budget: $budget") || !strings.Contains(string(got), "- eino.protocol: research-protocol.md") {
		t.Fatalf("a kind without an os line was not carried:\n%s", got)
	}
}
