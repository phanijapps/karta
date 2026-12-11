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

// HandResearchPromptName is the one engine's research guidance (28): wards
// are optional, the three verbs, the four-entry layout, work by script.
const HandResearchPromptName = "hand-research.md"

// handResearchBody is that guidance, seeded once.
const handResearchBody = "# Research\n\n" +
	"A ward is for work worth keeping — a domain you will return to. A\n" +
	"one-off answer needs none: work in the run directory and say so.\n\n" +
	"For a durable topic: `karta ward list`. An existing ward fits → `karta ward use NAME`.\n" +
	"None fits → `karta ward create NAME --json '{\"archetype\":\"research\"}'` with a reusable\n" +
	"domain name (kebab-case: " +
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

// PlanProtocolBody is the embedded plan protocol: what the analyst must add
// to its contract for goal execution. The seeded intent-plan.md carries the
// same words, editable.
const PlanProtocolBody = "For goal execution, include plan_steps in the response: an array of up to 64 objects, each with id, task, depends_on (step IDs), acceptance_criteria (specific checkable criteria), and optional agent from Relevant Agents or root. Use [] if a plan is not useful. Dependencies must reference other steps and form an acyclic graph. Do not claim any step is already complete."

const kindsHeader = `# Each line is one section, top to bottom: ` + "`key: file`" + ` renders <key>…</key> with the body of
# config/prompts/<file>.md; ` + "`key: $input`" + ` renders a section the daemon fills at request time (empty → no
# section); ` + "`key!`" + ` must resolve or the run fails.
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
	if err := migrateOneEngine(sysprompt.KindsDir(prompts)); err != nil {
		return err
	}
	// 36: the MCP section joins a research kind that still carries the
	// shipped dynamic tail — a marked home too
	if err := migrateMCPSection(sysprompt.KindsDir(prompts)); err != nil {
		return err
	}
	// 28: the one engine's research guidance seeds under its own marker, on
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
// absent) selection; a non-default retired selection translated as role,
// soul, os, method, protocol, budget, then its custom files (minus eino's
// protocol) and the dynamic sections. (A 27 home with the same selection,
// carried by migrateOneEngine, keeps its custom lines where they were —
// before the method.)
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
	q = append(q, "- method: method.md", "- context: $recall")
	r = append(r, "- method: method.md", // the working method, first of the static sections after the identity
		"- protocol: "+HandResearchPromptName, // the engine's own ward guidance and "work by script" (28; unprefixed, 31)
		"- budget: $budget")                   // the step budget, told
	for _, c := range sp.Custom {
		if stem(c) == "research-protocol" {
			continue // eino's protocol: the engine's own replaced it (28)
		}
		r = append(r, "- "+stem(c)+": "+file(c, c))
	}
	r = append(r, "- context: $recall", "- task_analysis: $task_analysis", "- ward_step: $ward_step", "- skills: $skills",
		"- mcp: $mcp") // the configured MCP servers, one line each (36)
	quick = []byte("# Quick Chat's system prompt.\n" + kindsHeader + "\n" + strings.Join(q, "\n") + "\n")
	research = []byte("# A root goal run's system prompt (agent-named runs get the $ sections alone).\n" + kindsHeader + "\n" + strings.Join(r, "\n") + "\n")
	return quick, research, nil
}

// migrateOneEngine (31) carries a home's kinds from the two-engine grammar
// to the one engine's. The eino-only lines go (typed tools, the roster,
// eino's ward step); the einohand-prefixed ones lose their prefix; eino's
// shipped protocol yields to the engine's own, the budget line beside it
// once; any other engine-prefixed key is left for the parser to refuse by
// name. A file without such a line is never written; a rewritten one keeps
// its mode, crash-atomically.
func migrateOneEngine(kinds string) error {
	for _, name := range []string{sysprompt.KindResearch, sysprompt.KindQuickChat, sysprompt.KindIntentAnalysis} {
		path := filepath.Join(kinds, name+".yaml")
		if err := migrateOneEngineFile(name, path); err != nil {
			return err
		}
	}
	return nil
}

func migrateOneEngineFile(name, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil // absent: seeded below
	}
	out, changed := oneEngineLines(name, string(raw))
	if !changed {
		return nil
	}
	return rewriteKindFile(path, out)
}

// rewriteKindFile writes a carried kind crash-atomically, keeping its mode.
func rewriteKindFile(path, out string) error {
	info, err := os.Stat(path)
	if err != nil {
		return nil // vanished: nothing to carry
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".kind-carry-*.tmp")
	if err != nil {
		return fmt.Errorf("config: %s: %w", path, err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.WriteString(out); err != nil {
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

// mcpTail is the research kind's shipped dynamic tail (27–35), its last
// four section lines. A home whose file ends with them and names no `mcp`
// line gains one (36); a file the owner shaped differently is never
// written — the owner adds the line.
var mcpTail = []string{"- context: $recall", "- task_analysis: $task_analysis", "- ward_step: $ward_step", "- skills: $skills"}

// migrateMCPSection carries a home's research kind to 36's: `- mcp: $mcp`
// after the last section line, once.
func migrateMCPSection(kinds string) error {
	path := filepath.Join(kinds, sysprompt.KindResearch+".yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil // absent: seeded below
	}
	out, changed := mcpSectionLines(string(raw))
	if !changed {
		return nil
	}
	return rewriteKindFile(path, out)
}

// mcpSectionLines is the line-wise carry; it reports whether anything moved.
func mcpSectionLines(raw string) (string, bool) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	tail := make([]string, 0, len(mcpTail))
	last := -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if k, _, ok := strings.Cut(strings.TrimPrefix(t, "- "), ":"); ok && strings.TrimSuffix(k, "!") == "mcp" {
			return raw, false // already there, wherever the owner put it
		}
		last = i
		tail = append(tail, t)
		if len(tail) > len(mcpTail) {
			tail = tail[1:]
		}
	}
	if len(tail) != len(mcpTail) {
		return raw, false
	}
	for i := range mcpTail {
		if tail[i] != mcpTail[i] {
			return raw, false
		}
	}
	return strings.Join(insert(lines, last+1, "- mcp: $mcp"), "\n") + "\n", true
}

// engineClause is the shipped header's engine sentence (27–30), dropped by
// the carry: the key form it describes no longer parses.
const engineClause = "; " + string(rune(96)) + "engine.key:" + string(rune(96)) + " only when that engine runs"

// oneEngineLines is the line-wise carry; it reports whether anything moved.
// Pass one moves lines (and drops the shipped header's engine clause); a
// key lands once — when two lines would share a key (eino's protocol
// beside the hand's, a pre-20 ward step beside the prefixed one) the
// engine's own wins. Pass two — the research kind only — puts the
// engine's protocol and the budget back when the shipped eino ones were
// the only ones: the protocol after the last static section before the
// first dynamic one (a run of comments kept above it), the budget after
// the protocol — or after a protocol the owner kept, wherever it sits.
func oneEngineLines(kind, raw string) (string, bool) {
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	out := make([]string, 0, len(lines)+2)
	changed := false
	keyAt := func(key string) int { // the line already carrying the key, or -1
		for i, o := range out {
			if k, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(o), "- "), ":"); ok && strings.TrimSuffix(k, "!") == key {
				return i
			}
		}
		return -1
	}
	put := func(key, line string, wins bool) {
		if at := keyAt(key); at >= 0 {
			if !wins {
				return // the key is taken: this line goes
			}
			out[at] = line // the engine's own line replaces the other
			return
		}
		out = append(out, line)
	}
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if strings.Contains(t, engineClause) {
			replaced := strings.Replace(t, engineClause, "", 1)
			changed = changed || replaced != t
			out = append(out, replaced)
			continue
		}
		if !strings.HasPrefix(t, "- eino.") && !strings.HasPrefix(t, "- einohand.") && t != "- protocol: research-protocol.md" {
			k, _, _ := strings.Cut(strings.TrimPrefix(t, "- "), ":")
			put(strings.TrimSuffix(k, "!"), l, false) // an owner's line: kept unless its key is already spoken for
			continue
		}
		changed = true
		key, value, _ := strings.Cut(strings.TrimPrefix(t, "- "), ": ")
		switch {
		case key == "eino.tools", key == "eino.roster", key == "eino.ward_step", key == "protocol", key == "eino.protocol" && value == "research-protocol.md":
			// gone with the engine (its shipped protocol comes back as the engine's own, below)
		case key == "einohand.ward_step":
			put("ward_step", "- ward_step: $ward_step", true)
		case key == "einohand.protocol":
			put("protocol", "- protocol: "+value, true)
		case key == "eino.protocol":
			put("protocol", "- protocol: "+value, false)
		case key == "einohand.budget":
			put("budget", "- budget: "+value, true)
		default:
			out = append(out, l) // an unknown engine prefix: left for the parser to refuse by name
		}
	}
	if !changed {
		return raw, false
	}
	if kind != sysprompt.KindResearch {
		return strings.Join(out, "\n") + "\n", true
	}
	at := keyAt("protocol")
	if at < 0 {
		out = insert(out, staticEnd(out), "- protocol: "+HandResearchPromptName)
		at = staticEnd(out) - 1
	}
	if keyAt("budget") < 0 {
		out = insert(out, at+1, "- budget: $budget")
	}
	return strings.Join(out, "\n") + "\n", true
}

// staticEnd is where the static sections end: after the last `- file`
// line before the first `- $input` line, keeping the comments that sit
// right above that boundary above it; with no dynamic section, the end.
func staticEnd(out []string) int {
	firstDynamic := -1
	for i, o := range out {
		if strings.HasPrefix(strings.TrimSpace(o), "- ") && strings.Contains(o, ": $") {
			firstDynamic = i
			break
		}
	}
	if firstDynamic < 0 {
		return len(out)
	}
	at := firstDynamic
	for at > 0 && strings.HasPrefix(strings.TrimSpace(out[at-1]), "#") {
		at--
	}
	return at
}

func insert(lines []string, at int, line string) []string {
	lines = append(lines, "")
	copy(lines[at+1:], lines[at:])
	lines[at] = line
	return lines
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

// intentAnalysisKind is the analyst's kind: the rubric it renders, then
// the plan protocol it supplies (the seeded file, else the embedded text).
func intentAnalysisKind() []byte {
	return []byte("# The intent analyst's prompt: the rubric it renders, then the plan protocol.\n" + kindsHeader + "\n- rubric: $rubric\n- plan_protocol: $plan_protocol\n")
}
