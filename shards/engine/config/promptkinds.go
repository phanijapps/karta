package config

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"zbot/shard/engine/sysprompt"
)

// Prompt kinds (27): one YAML array per prompt kind under
// config/prompts/kinds/, write-once under .prompt-kinds-seeded, and the
// plan protocol file beside the other prompts. A home that still carries
// the retired `system_prompt:` key gets that selection translated into
// the two kinds before they are written — once; afterwards the key is
// ignored (boot says so).

// promptKindsSeedMarker gates the one-time kinds seeding.
const promptKindsSeedMarker = ".prompt-kinds-seeded"

// PromptKindsDirName is the kinds directory under config/prompts/.
const PromptKindsDirName = sysprompt.KindDirName

// PlanProtocolPromptName is the seeded plan protocol under config/prompts/
// (the analyst appends it to its rubric; the embedded PlanProtocolBody is
// the fallback when the file is absent).
const PlanProtocolPromptName = "intent-plan.md"

// HandResearchPromptName is the hand build's research guidance (28): wards
// are optional, the three verbs, the four-entry layout, work by script.
const HandResearchPromptName = "hand-research.md"

// handResearchBody is that guidance, seeded once.
const handResearchBody = "# Research on the hand build\n\n" +
	"A ward is for work worth keeping — a domain you will return to. A\n" +
	"one-off answer needs none: work in the run directory and say so.\n\n" +
	"For a durable topic: `karta ward list`. An existing ward fits → `karta\n" +
	"ward use NAME`. None fits → `karta ward create NAME --json\n" +
	"{\"archetype\":\"research\"}` with a reusable domain name (kebab-case:\n" +
	"`market-research`, not `amd-q3-earnings`). Enter it before you write.\n\n" +
	"A research ward is four things: `AGENTS.md` (what belongs where — keep\n" +
	"it current), `src/` (sources, copied verbatim), `wiki/` (the deliverable,\n" +
	"linked pages), `.attachments/` (images and files the pages embed).\n" +
	"Append what you did to `AGENTS.md`.\n\n" +
	"Do the work by script. One command that reads, transforms and writes,\n" +
	"printing a summary — never a file at a time; never a document in the\n" +
	"output. Check your work with a script too (links resolve, counts match).\n"

// handResearchSeedMarker gates the one-time seeding of hand-research.md.
const handResearchSeedMarker = ".hand-research-seeded"

// seedHandResearch publishes config/prompts/hand-research.md once per home
// (create-if-absent), whatever marked the kinds before.
func seedHandResearch(ctx context.Context, paths Paths, prompts string) error {
	if prompts == "" || markerExists(paths.Home, handResearchSeedMarker) {
		return nil
	}
	if err := seedBytes(ctx, filepath.Join(prompts, HandResearchPromptName), []byte(handResearchBody)); err != nil {
		return err
	}
	return dropMarker(filepath.Join(paths.Home, handResearchSeedMarker))
}

// migrateResearchKind carries a seeded research kind forward (28): the
// shipped lines move — `protocol` becomes eino's, the hand build's
// protocol and budget lines join — only while the file's lines are still
// exactly the previously shipped ones; an owner's edit leaves it alone.
func migrateResearchKind(kinds string, goos string) error {
	path := filepath.Join(kinds, sysprompt.KindResearch+".yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	osName, err := osSectionFor("auto", goos)
	if err != nil {
		osName = "" // an unknown platform: the kinds shipped without an os line
	}
	rest := []string{"- eino.tools: tools.md", "- protocol: research-protocol.md",
		"- method: method.md", "- context: $recall", "- task_analysis: $task_analysis", "- eino.ward_step: $ward_step", "- einohand.ward_step: $karta_ward_step",
		"- skills: $skills", "- eino.roster: $roster"}
	hand := []string{"- einohand.protocol: " + HandResearchPromptName, "- einohand.budget: $budget"}
	// the os line as the home shipped it: auto → os-<goos>; none → no line
	// (an explicit other platform never carried a home on this machine)
	variants := [][]string{withOS(osName, rest), withoutOS(rest)}
	var head, have []string // the shipped comment header stays
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			head = append(head, l)
			continue
		}
		have = append(have, l)
	}
	joined := strings.Join(have, "\n")
	matched := -1
	for i, v := range variants {
		if joined == strings.Join(v, "\n") {
			matched = i
			break
		}
	}
	if matched < 0 {
		return nil // already carried, or the owner's
	}
	old := variants[matched]
	// the new lines: eino's protocol, the hand lines after method
	new := make([]string, 0, len(old)+len(hand))
	for _, l := range old {
		if l == "- protocol: research-protocol.md" {
			l = "- eino.protocol: research-protocol.md"
		}
		new = append(new, l)
		if l == "- method: method.md" {
			new = append(new, hand...)
		}
	}
	info, err := os.Stat(path) // the rewritten file keeps the owner's mode
	if err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	out := strings.Join(new, "\n") + "\n"
	if h := strings.TrimRight(strings.Join(head, "\n"), "\n"); h != "" {
		out = h + "\n" + out
	}
	tmp, err := os.CreateTemp(kinds, ".research-*.tmp")
	if err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.Write([]byte(out)); err != nil {
		tmp.Close()
		return fmt.Errorf("config: %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	if err := os.Chmod(tmpName, info.Mode().Perm()); err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	return nil
}

// withOS / withoutOS are the shipped research kinds around the os line.
func withOS(osName string, rest []string) []string {
	head := []string{"- role!: role.md", "- soul: soul.md"}
	if osName != "" {
		head = append(head, "- os: "+osName+".md")
	}
	return append(head, rest...)
}

func withoutOS(rest []string) []string { return withOS("", rest) }

// PlanProtocolBody is the embedded plan protocol: what the analyst must add
// to its contract for goal execution. The seeded intent-plan.md carries the
// same words, editable.
const PlanProtocolBody = "For goal execution, include plan_steps in the response: an array of up to 64 objects, each with id, task, depends_on (step IDs), acceptance_criteria (specific checkable criteria), and optional agent from Relevant Agents or root. Use [] if a plan is not useful. Dependencies must reference other steps and form an acyclic graph. Do not claim any step is already complete."

const kindsHeader = `# Each line is one section, top to bottom: ` + "`key: file`" + ` renders <key>…</key> with the body of
# config/prompts/<file>.md; ` + "`key: $input`" + ` renders a section the daemon fills at request time (empty → no
# section); ` + "`engine.key:`" + ` only when that engine runs; ` + "`key!`" + ` must resolve or the run fails.
# Delete a line to drop the section. Edits apply to the next request.`

// shippedSelection is the selection the kinds are seeded with: the
// retired key's shipped values (Default no longer writes the key).
var shippedSelection = SystemPromptConfig{Role: "role", Soul: "soul", OS: "auto", Tools: "tools", Custom: []string{"research-protocol"}}

// SystemPromptIsDefault reports whether the retired system_prompt key is
// absent or carries the shipped selection: such a home seeds the kinds as
// shipped and hears nothing at boot.
func (c Config) SystemPromptIsDefault() bool {
	return sameSelection(c.SystemPrompt, SystemPromptConfig{}) || sameSelection(c.SystemPrompt, shippedSelection)
}

// sameSelection compares two retired selections field by field (the struct
// carries a slice, so == does not apply).
func sameSelection(a, b SystemPromptConfig) bool {
	return a.Role == b.Role && a.Soul == b.Soul && a.OS == b.OS && a.Tools == b.Tools && slices.Equal(a.Custom, b.Custom)
}

// seedPromptKinds publishes the three kinds and the plan protocol once per
// home (create-if-absent, crash-atomic), translating a non-default retired
// system_prompt selection into the two kinds first.
func seedPromptKinds(ctx context.Context, paths Paths, sp SystemPromptConfig) error {
	prompts := paths.ConfigDir("prompts")
	if prompts == "" {
		return nil
	}
	if err := migrateWardStep(sysprompt.KindsDir(prompts)); err != nil {
		return err
	}
	if err := migrateResearchKind(sysprompt.KindsDir(prompts), runtime.GOOS); err != nil {
		return err
	}
	// 28: the hand build's research guidance seeds under its own marker, on
	// every kind of home (a home marked by 27 never sees the loop below)
	if err := seedHandResearch(ctx, paths, prompts); err != nil {
		return err
	}
	if markerExists(paths.Home, promptKindsSeedMarker) {
		return nil
	}
	quick, research, err := seededKinds(sp, runtime.GOOS)
	if err != nil {
		return fmt.Errorf("config: %s: system_prompt: %w", paths.ConfigFile, err)
	}
	// both translated kinds must parse before anything is written: a
	// selection that cannot translate leaves no hybrid home behind
	for name, body := range map[string][]byte{sysprompt.KindQuickChat: quick, sysprompt.KindResearch: research} {
		if _, err := sysprompt.ParseKind(name, body); err != nil {
			return fmt.Errorf("config: %s: system_prompt: %w", paths.ConfigFile, err)
		}
	}
	kinds := sysprompt.KindsDir(prompts)
	for file, body := range map[string][]byte{
		filepath.Join(kinds, "quick_chat.yaml"):        quick,
		filepath.Join(kinds, "research.yaml"):          research,
		filepath.Join(kinds, "intent_analysis.yaml"):   intentAnalysisKind(),
		filepath.Join(prompts, PlanProtocolPromptName): []byte("# Plan protocol\n\n" + PlanProtocolBody + "\n"),
		filepath.Join(prompts, HandResearchPromptName): []byte(handResearchBody),
	} {
		if err := seedBytes(ctx, file, body); err != nil {
			return err
		}
	}
	return dropMarker(filepath.Join(paths.Home, promptKindsSeedMarker))
}

// seededKinds builds the two kinds: the shipped arrays for a default (or
// absent) selection; a non-default retired selection translated in the
// retired order — role, soul, os, tools (eino-only), custom — then the
// method and the dynamic sections.
func seededKinds(sp SystemPromptConfig, goos string) (quick, research []byte, err error) {
	if len(sp.Custom) == 0 && sp.Role == "" && sp.Soul == "" && sp.OS == "" && sp.Tools == "" {
		sp = shippedSelection // a home that never set the key
	}
	osName, err := osSectionFor(sp.OS, goos)
	if err != nil {
		return nil, nil, err
	}
	var q, r []string
	add := func(key, value string) { q = append(q, "- "+key+": "+value); r = append(r, "- "+key+": "+value) }
	add("role!", file(sp.Role, "role"))
	if sp.Soul != "" {
		add("soul", file(sp.Soul, "soul"))
	}
	if osName != "" {
		add("os", osName+".md")
	}
	if sp.Tools != "" {
		r = append(r, "- eino.tools: "+file(sp.Tools, "tools"))
	}
	for _, c := range sp.Custom {
		key := stem(c)
		if key == "research-protocol" {
			key = "eino.protocol" // the shipped protocol reads as <protocol>, on eino (28: the hand build has its own)
		}
		r = append(r, "- "+key+": "+file(c, c))
	}
	r = append(r, "- method: method.md", // the working method, last of the static sections, as before
		"- einohand.protocol: "+HandResearchPromptName, // 28: the hand build's ward guidance and "work by script"
		"- einohand.budget: $budget")                   // 28: the step budget, told
	q = append(q, "- method: method.md", "- context: $recall", "- eino.roster: $roster")
	r = append(r, "- context: $recall", "- task_analysis: $task_analysis", "- eino.ward_step: $ward_step", "- einohand.ward_step: $karta_ward_step", "- skills: $skills", "- eino.roster: $roster")
	quick = []byte("# Quick Chat's system prompt.\n" + kindsHeader + "\n" + strings.Join(q, "\n") + "\n")
	research = []byte("# A root goal run's system prompt (agent-named runs get the $ sections alone).\n" + kindsHeader + "\n" + strings.Join(r, "\n") + "\n")
	return quick, research, nil
}

// osSectionFor resolves the retired os mode to a section file ("" = none);
// an unknown mode is an error, as the retired validation made it.
func osSectionFor(mode, goos string) (string, error) {
	switch mode {
	case "", "auto":
		if goos == "linux" || goos == "windows" || goos == "darwin" {
			return "os-" + goos, nil
		}
		return "", nil
	case "none":
		return "", nil
	case "linux", "windows", "darwin":
		return "os-" + mode, nil
	}
	return "", fmt.Errorf("os must be auto, none, linux, windows, or darwin (got %q)", mode)
}

func file(name, fallback string) string {
	if name == "" {
		name = fallback
	}
	return strings.TrimSuffix(name, ".md") + ".md"
}

func stem(name string) string {
	return strings.TrimSuffix(name, ".md")
}

// seedBytes publishes content at dest only when dest does not exist:
// content is written to a temporary dotfile in the destination directory
// and published with os.Link (link(2) never replaces an existing file), so
// an interrupted process can never strand a partial destination that later
// runs would treat as user-owned.
func seedBytes(ctx context.Context, dest string, content []byte) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("config: seed %s: %w", dest, err)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("config: seed %s: %w", dest, err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".seed-*.tmp")
	if err != nil {
		return fmt.Errorf("config: seed %s: %w", dest, err)
	}
	tmpName := tmp.Name()
	published := false
	defer func() {
		if !published {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		return fmt.Errorf("config: seed %s: %w", dest, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config: seed %s: %w", dest, err)
	}
	if err := os.Link(tmpName, dest); err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil // user-owned after first write — never overwrite
		}
		return fmt.Errorf("config: seed %s: %w", dest, err)
	}
	published = true
	_ = os.Remove(tmpName) // the content lives at dest now
	return nil
}

// migrateWardStep carries a seeded research kind forward (20): the
// unprefixed `ward_step` line, which told the hand build to call eino's
// `ward_use(...)`, becomes the two engine-prefixed lines — only while the
// line is byte-identical to the shipped one (an owner's edit is never
// touched). Runs on every bootstrap; a rewritten file is left alone after.
func migrateWardStep(kinds string) error {
	path := filepath.Join(kinds, sysprompt.KindResearch+".yaml")
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), "\n- ward_step: $ward_step\n") {
		return nil // absent, or already carried, or the owner's own line
	}
	out := strings.Replace(string(raw), "\n- ward_step: $ward_step\n", "\n- eino.ward_step: $ward_step\n- einohand.ward_step: $karta_ward_step\n", 1)
	info, err := os.Stat(path) // the rewritten file keeps the owner's mode
	if err != nil {
		return nil
	}
	mode := info.Mode().Perm()
	tmp, err := os.CreateTemp(kinds, ".wardstep-*.tmp")
	if err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }() // ours; inert after a crash
	if _, err := tmp.Write([]byte(out)); err != nil {
		tmp.Close()
		return fmt.Errorf("config: %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	return nil
}

// intentAnalysisKind is the analyst's kind: the rubric it renders, then
// the plan protocol it supplies (the seeded file, else the embedded text).
func intentAnalysisKind() []byte {
	return []byte("# The intent analyst's prompt: the rubric it renders, then the plan protocol.\n" + kindsHeader + "\n- rubric: $rubric\n- plan_protocol: $plan_protocol\n")
}
