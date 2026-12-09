package sysprompt

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"zbot/shard/engine/registry"
)

// Prompt kinds (27): one YAML array per prompt kind under
// config/prompts/kinds/, each entry `key: value`. The key names the tag
// (`[engine.]name[!]`: an engine prefix includes the section only when
// that engine runs; `!` marks a section that must resolve). The value is
// a prompt file stem (role.md), `$input` (a section the caller fills at
// request time; empty skips the section; `$` needs no quotes in YAML,
// `@` does) or inline text after `|`. A kind
// renders as `<name>…</name>` in array order — one mechanism where there
// were three (a config struct with headings, the analyst's hard-coded
// paragraph, and a marker placed by an option).

// Kind is one prompt kind: its name (the file stem) and its sections.
type Kind struct {
	Name     string
	Sections []Section
}

// Section is one entry of a kind.
type Section struct {
	Engine   string // "" = every engine
	Name     string // the tag
	Required bool   // `!`
	File     string // a prompt file stem (static)
	Input    string // an input name (dynamic)
	Text     string // inline text (static)
}

// Inputs are the dynamic sections' builders by input name: an empty
// result skips the section, an error fails the compose.
type Inputs map[string]func() (string, error)

// KindError is a typed compose failure naming the kind, the section and
// the file or input.
type KindError struct {
	Kind, Section, Detail string
}

func (e *KindError) Error() string {
	return fmt.Sprintf("sysprompt: kind %q section %q: %s", e.Kind, e.Section, e.Detail)
}

var (
	kindNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	keyRe      = regexp.MustCompile(`^(?:([a-z][a-z0-9]*)\.)?([a-z][a-z0-9_-]*)(!?)$`)
	fileStemRe = regexp.MustCompile(`^[a-z0-9_-]+(?:\.md)?$`)
)

// The kinds directory under a prompts directory, and the three kinds the
// product composes (boot requires them; a home may add more).
const (
	KindDirName        = "kinds"
	KindQuickChat      = "quick_chat"
	KindResearch       = "research"
	KindIntentAnalysis = "intent_analysis"
)

// KindsDir is the kinds directory under a prompts directory.
func KindsDir(promptsDir string) string { return filepath.Join(promptsDir, KindDirName) }

// LoadKinds reads every `<kind>.yaml` in dir (none when the directory is
// absent). A malformed file is a typed error.
func LoadKinds(dir string) (map[string]Kind, error) {
	out := map[string]Kind{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".yaml" {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".yaml")
		if !kindNameRe.MatchString(name) {
			return nil, &KindError{Kind: name, Detail: "a kind file is named <kind>.yaml (lowercase letters, digits, _)"}
		}
		k, err := LoadKind(dir, name)
		if err != nil {
			return nil, err
		}
		out[name] = k
	}
	return out, nil
}

// LoadKind reads and validates one kind file.
func LoadKind(dir, name string) (Kind, error) {
	path := filepath.Join(dir, name+".yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return Kind{}, &KindError{Kind: name, Detail: "cannot read " + path + ": " + err.Error()}
	}
	return ParseKind(name, raw)
}

// ParseKind validates a kind's YAML: an array of `key: value` entries
// (the translator of a retired selection checks what it writes with it).
func ParseKind(name string, raw []byte) (Kind, error) {
	path := name + ".yaml"
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return Kind{}, &KindError{Kind: name, Detail: path + ": a kind is a YAML array of `key: value` entries (the file is empty)"}
		}
		return Kind{}, &KindError{Kind: name, Detail: path + ": " + err.Error()}
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Kind{}, &KindError{Kind: name, Detail: path + ": one document per kind file"}
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.SequenceNode {
		return Kind{}, &KindError{Kind: name, Detail: path + ": a kind is a YAML array of `key: value` entries"}
	}
	k := Kind{Name: name}
	for i, item := range doc.Content[0].Content {
		if item.Kind != yaml.MappingNode || len(item.Content) != 2 {
			return Kind{}, &KindError{Kind: name, Detail: fmt.Sprintf("%s: entry %d must be exactly one `key: value`", path, i+1)}
		}
		{
			key, value := item.Content[0].Value, item.Content[1]
			if value.Kind != yaml.ScalarNode || value.Tag != "!!str" { // a bare null/true/123 is not a value
				return Kind{}, &KindError{Kind: name, Section: key, Detail: "needs a value: a prompt file, `$input`, or text after `|` (" + path + ")"}
			}
			literal := value.Style == yaml.LiteralStyle || value.Style == yaml.FoldedStyle
			s, err := parseSection(name, key, strings.TrimSpace(value.Value), path, literal)
			if err != nil {
				return Kind{}, err
			}
			// a tag renders once per engine: two engines may share a name,
			// a bare key and a namespaced one may not (both would render
			// for that engine)
			for _, prev := range k.Sections {
				if prev.Name == s.Name && (prev.Engine == s.Engine || prev.Engine == "" || s.Engine == "") {
					return Kind{}, &KindError{Kind: name, Section: s.Name, Detail: "the key repeats in " + path}
				}
			}
			k.Sections = append(k.Sections, s)
		}
	}
	if len(k.Sections) == 0 {
		return Kind{}, &KindError{Kind: name, Detail: path + " lists no sections"}
	}
	return k, nil
}

func parseSection(kind, key, value, path string, literal bool) (Section, error) {
	m := keyRe.FindStringSubmatch(key)
	if m == nil {
		return Section{}, &KindError{Kind: kind, Section: key, Detail: "a key is `[engine.]name[!]` (lowercase; `!` = required) in " + path}
	}
	if value == "" {
		return Section{}, &KindError{Kind: kind, Section: key, Detail: "needs a value: a prompt file, `$input`, or text after `|` (" + path + ")"}
	}
	s := Section{Engine: m[1], Name: m[2], Required: m[3] == "!"}
	switch {
	case strings.HasPrefix(value, "$"):
		s.Input = value[1:]
		if !kindNameRe.MatchString(s.Input) {
			return Section{}, &KindError{Kind: kind, Section: key, Detail: "an input name is `$lowercase_name` (" + path + ")"}
		}
		if s.Required {
			return Section{}, &KindError{Kind: kind, Section: key, Detail: "a required (`!`) section must name a prompt file, not an input (" + path + ")"}
		}
	case literal:
		s.Text = value // inline text, written after `|` — never a stem, even as one word
	case !strings.ContainsAny(value, " \n\t"):
		// one word: a prompt file stem — never text (text is written after `|`)
		if !fileStemRe.MatchString(value) {
			return Section{}, &KindError{Kind: kind, Section: key, Detail: fmt.Sprintf("%q is not a prompt file stem (lowercase letters, digits, _ and -, one optional .md; an input is `$name`; text goes after `|`) (%s)", value, path)}
		}
		s.File = strings.TrimSuffix(value, ".md")
	default:
		return Section{}, &KindError{Kind: kind, Section: key, Detail: fmt.Sprintf("%q is neither a prompt file stem nor `$input`; text goes after `|` (%s)", value, path)}
	}
	return s, nil
}

// RenderOption tunes Render.
type RenderOption func(*renderOptions)

type renderOptions struct{ dynamicOnly bool }

// DynamicOnly renders only the dynamic sections — agent-named runs (the
// engine appends them to the agent's own body).
func DynamicOnly() RenderOption { return func(o *renderOptions) { o.dynamicOnly = true } }

// Render composes the kind for one engine: sections in array order, a
// section for another engine skipped, an empty dynamic result skipped, a
// required section that does not resolve and a listed input nobody
// supplies typed errors. A kind that renders nothing (not dynamic-only)
// is an error: no run starts on an empty prompt.
func (k Kind) Render(engine string, snap registry.Snapshot, inputs Inputs, opts ...RenderOption) (string, error) {
	var o renderOptions
	for _, opt := range opts {
		opt(&o)
	}
	var out []string
	for _, s := range k.Sections {
		if s.Engine != "" && s.Engine != engine {
			continue
		}
		var body string
		switch {
		case s.Input != "":
			fn, ok := inputs[s.Input]
			if !ok {
				return "", &KindError{Kind: k.Name, Section: s.Name, Detail: "input $" + s.Input + " has no supplier"}
			}
			text, err := fn()
			if err != nil {
				return "", &KindError{Kind: k.Name, Section: s.Name, Detail: "input $" + s.Input + ": " + err.Error()}
			}
			body = strings.TrimSpace(text)
		case o.dynamicOnly:
			continue
		case s.File != "":
			p, ok := snap.Prompts[s.File]
			if !ok {
				if s.Required {
					return "", &KindError{Kind: k.Name, Section: s.Name, Detail: "required file config/prompts/" + s.File + ".md is missing"}
				}
				continue
			}
			body = strings.TrimSpace(p.Raw)
		default:
			body = strings.TrimSpace(s.Text)
		}
		if body == "" {
			if s.Required {
				return "", &KindError{Kind: k.Name, Section: s.Name, Detail: "required section is empty (config/prompts/" + s.File + ".md)"}
			}
			continue
		}
		out = append(out, "<"+s.Name+">\n"+body+"\n</"+s.Name+">")
	}
	if len(out) == 0 && !o.dynamicOnly {
		return "", &KindError{Kind: k.Name, Detail: "rendered nothing"}
	}
	return strings.Join(out, "\n\n"), nil
}

// Renderer composes kinds for one engine: the kinds are re-read on every
// render (an edit applies to the next exchange; a broken edit fails that
// exchange with the typed error), the base inputs (the engine's own, e.g.
// the roster marker) joined with each call's.
type Renderer struct {
	Dir    string
	Engine string
	Snap   func() registry.Snapshot
	Base   Inputs
}

// NewRenderer builds a Renderer over a kinds directory.
func NewRenderer(dir, engine string, snap func() registry.Snapshot, base Inputs) *Renderer {
	if snap == nil {
		snap = func() registry.Snapshot { return registry.Snapshot{} }
	}
	return &Renderer{Dir: dir, Engine: engine, Snap: snap, Base: base}
}

// Render loads the kind fresh and renders it.
func (r *Renderer) Render(kind string, inputs Inputs, dynamicOnly bool) (string, error) {
	k, err := LoadKind(r.Dir, kind)
	if err != nil {
		return "", err
	}
	merged := Inputs{}
	for name, fn := range r.Base {
		merged[name] = fn
	}
	for name, fn := range inputs {
		merged[name] = fn
	}
	opts := []RenderOption{}
	if dynamicOnly {
		opts = append(opts, DynamicOnly())
	}
	return k.Render(r.Engine, r.Snap(), merged, opts...)
}

// Validate loads every kind under dir (each must parse — the grammar is
// enforced at parse) and requires the named kinds to exist: boot calls
// it once so a broken install never starts. Files themselves resolve
// against a snapshot at render time.
func Validate(dir string, required ...string) error {
	kinds, err := LoadKinds(dir)
	if err != nil {
		return err
	}
	for _, name := range required {
		if _, ok := kinds[name]; !ok {
			return &KindError{Kind: name, Detail: "kind " + filepath.Join(dir, name+".yaml") + " is missing"}
		}
	}
	return nil
}
