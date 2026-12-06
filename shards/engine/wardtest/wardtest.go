// Package wardtest is the engine's REFERENCE domain.WardProvider: a real,
// file-backed host over a temp vault that honours the on-disk markers the
// product honours — a ward's AGENTS.md, ward-conf.yaml and .zbot/config.yaml
// (local_only, provider, model), archetype templates under .templates/.
// It exists so the engine's tests exercise ward behaviour against the
// CONTRACT (sticky hosts, the source guards, local-only policy, the tool
// plane) without importing a product (rule 6.2), and so a test that passes
// here would pass against the product: where the product refuses, this
// host refuses (an unknown ward on ward_use, an existing name on
// ward_create, an unknown archetype).
//
// It is deliberately small and file-backed: a fake that ignored the
// filesystem would test nothing the engine relies on.
package wardtest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"zbot/zh/domain"
)

const (
	templatesDir = ".templates"
	zbotDir      = ".zbot"
	configName   = "config.yaml"
	// archetypes the seeded vault knows — the product's Bootstrap seeds
	// the same two.
	archGeneric  = "generic"
	archResearch = "research"
)

// Provider is the product's vault + host factory for one test vault.
type Provider struct{ root string }

// New returns a provider over root (created if absent), with the two
// archetype templates seeded the way the product's Bootstrap seeds them.
func New(root string) (*Provider, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	p := &Provider{root: root}
	for _, arch := range []string{archGeneric, archResearch} {
		if err := p.seedTemplate(arch); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// Vault is the provider itself (it owns the vault root).
func (p *Provider) Vault() domain.WardVault { return p }

// Root is the vault root — a FIXTURE convenience for tests that play the
// product's own file touches (e.g. touching last_used on ward entry). It
// is deliberately NOT on the domain.WardVault seam: the engine never
// computes vault paths.
func (p *Provider) Root() string { return p.root }

// NewHost returns a fresh per-session host over the vault.
func (p *Provider) NewHost() domain.WardHost { return &host{p: p} }

// LocalOnlyWard reports the named ward's local_only flag. An unknown ward
// reads as not local-only: the tool that would enter it refuses first.
func (p *Provider) LocalOnlyWard(name string) (bool, error) {
	cfg, err := readWardConfig(p.wardDir(name))
	if err != nil {
		return false, err
	}
	return cfg.LocalOnly, nil
}

// OrchestratorModel is the named ward's "provider/model" override, or ""
// when either half is unset — the product's composition.
func (p *Provider) OrchestratorModel(name string) string {
	cfg, err := readWardConfig(p.wardDir(name))
	if err != nil { // unreadable = defaults (the product's posture)
		cfg = wardConfig{}
	}
	if cfg.Provider == "" || cfg.Model == "" {
		return ""
	}
	return cfg.Provider + "/" + cfg.Model
}

func (p *Provider) wardDir(name string) string     { return filepath.Join(p.root, name) }
func (p *Provider) templateDir(arch string) string { return filepath.Join(p.root, templatesDir, arch) }

// seedTemplate writes a minimal archetype template: the directory plus the
// hashed config starter, so ward_create has something to copy.
func (p *Provider) seedTemplate(arch string) error {
	dir := p.templateDir(arch)
	if err := os.MkdirAll(filepath.Join(dir, zbotDir), 0o755); err != nil {
		return err
	}
	cfg := filepath.Join(dir, zbotDir, configName)
	if _, err := os.Stat(cfg); os.IsNotExist(err) {
		return os.WriteFile(cfg, []byte(zbotConfigStarter), 0o644)
	}
	return nil
}

// zbotConfigStarter is the product's seeded ward config (the text the real
// Bootstrap writes), so a test that touches last_used finds the key.
const zbotConfigStarter = `# Ward identity + state. USER-OWNED: Karta touches only last_used
# (on ward entry); everything else is yours.
name: ""            # defaults to the ward directory name
description: ""     # one line: what this ward is for
last_used: ""       # RFC3339, touched by Karta on ward entry
agents: []          # ward-scoped agent seeds (future surface)
skills: []          # ward-scoped skill seeds (future surface)
provider: ""        # orchestrator override ("zai"); empty = inherit
model: ""           # orchestrator override ("glm-5.3"); empty = inherit
local_only: false   # require local models for analysis, workers and compaction
`

// wardConfig is the subset of the hashed config the engine's policy reads.
type wardConfig struct {
	LocalOnly   bool   `yaml:"local_only"`
	Description string `yaml:"description"`
	Provider    string `yaml:"provider"`
	Model       string `yaml:"model"`
}

// readWardConfig reads a ward directory's hashed config; absent or
// unparsable is the zero value (the product's posture: optional is optional).
func readWardConfig(dir string) (wardConfig, error) {
	var cfg wardConfig
	body, err := os.ReadFile(filepath.Join(dir, zbotDir, configName))
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(body, &cfg); err != nil {
		return wardConfig{}, nil
	}
	return cfg, nil
}

// wardState is the reference host's PRIVATE read of the active ward —
// everything the product knows about a ward and the engine does not. The
// engine sees only WardView{Name}.
type wardState struct {
	Name, Dir, Archetype, Digest, Constitution, OrchestratorModel string
}

// host is the per-session sticky host.
type host struct {
	p     *Provider
	mu    sync.Mutex
	view  *wardState
	epoch uint64
	onTr  func(domain.WardTransition)
}

// Active is the engine's name-only view, or nil when unhosted.
func (h *host) Active() *domain.WardView {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.view == nil {
		return nil
	}
	return &domain.WardView{Name: h.view.Name}
}

// Leave clears the active ward and bumps the epoch, as the product does:
// an unhosted identity minted after a leave carries the new epoch.
func (h *host) Leave() { h.mu.Lock(); h.epoch++; h.view = nil; h.mu.Unlock() }

func (h *host) SetOnTransition(fn func(domain.WardTransition)) {
	h.mu.Lock()
	h.onTr = fn
	h.mu.Unlock()
}

// Reenter makes an EXISTING ward active. Like the product's vault.Detail,
// it refuses a name that is not a ward — creation is ward_create's job
// (Create), never a side effect of entering (reviewer P2-8a).
func (h *host) Reenter(_ context.Context, name string) (*domain.WardView, error) {
	if !validWardName(name) {
		return nil, os.ErrInvalid
	}
	if _, err := os.Stat(h.p.wardDir(name)); err != nil {
		return nil, domain.NewAlayaError(domain.ErrNotFound, "wardtest: no ward %q", name)
	}
	return h.enter(name, false)
}

// Create makes a new ward from the archetype template and enters it. It
// refuses an existing name (the product does) and an unknown archetype.
func (h *host) Create(ctx context.Context, name, archetype string) (*domain.WardView, error) {
	if !validWardName(name) {
		return nil, os.ErrInvalid
	}
	if archetype == "" {
		archetype = archGeneric
	}
	tmpl := h.p.templateDir(archetype)
	if _, err := os.Stat(tmpl); err != nil {
		return nil, domain.ErrUnknownWardArchetype
	}
	dir := h.p.wardDir(name)
	if _, err := os.Stat(dir); err == nil {
		return nil, domain.NewAlayaError(domain.ErrConflict, "wardtest: ward %q already exists", name)
	}
	if err := copyTree(tmpl, dir); err != nil {
		return nil, err
	}
	return h.enter(name, true)
}

// enter is the shared state machine: read the ward, swap it in, bump the
// epoch, fire the transition hook.
func (h *host) enter(name string, created bool) (*domain.WardView, error) {
	dir := h.p.wardDir(name)
	// The product's TouchLastUsed creates the ward's hashed config on
	// first entry; the reference host seeds the same starter.
	cfgPath := filepath.Join(dir, zbotDir, configName)
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(cfgPath, []byte(zbotConfigStarter), 0o644); err != nil {
			return nil, err
		}
	}
	constitution := readWardFile(dir, "AGENTS.md")
	conf := readWardFile(dir, "ward-conf.yaml")
	zc, zcErr := readWardConfig(dir)
	if zcErr != nil {
		zc = wardConfig{}
	}
	orchModel := ""
	if zc.Provider != "" && zc.Model != "" {
		orchModel = zc.Provider + "/" + zc.Model
	}
	// The archetype is the conf's top-level key.
	archetype := ""
	for _, line := range strings.Split(conf, "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "archetype" {
			archetype = strings.TrimSpace(v)
		}
	}
	// Digest: a content hash of what was read — the concurrent-
	// modification detector the model is told to verify against.
	sum := sha256.Sum256(append(append([]byte{}, constitution...), conf...))
	digest := hex.EncodeToString(sum[:8])
	h.mu.Lock()
	prev := ""
	if h.view != nil {
		prev = h.view.Name
	}
	h.epoch++
	h.view = &wardState{Name: name, Dir: dir, Archetype: archetype, Digest: digest, Constitution: constitution, OrchestratorModel: orchModel}
	tr := h.onTr
	h.mu.Unlock()
	if tr != nil {
		tr(domain.WardTransition{Ward: name, Previous: prev, Created: created, Archetype: archetype, Digest: digest})
	}
	return &domain.WardView{Name: name}, nil
}

// LocalOnlyWard asks the vault for a ward the session may be about to enter.
func (h *host) LocalOnlyWard(name string) (bool, error) {
	if !validWardName(name) {
		return false, os.ErrInvalid
	}
	return h.p.LocalOnlyWard(name)
}

// LocalOnlyTemplate asks for a ward about to be created from an archetype.
func (h *host) LocalOnlyTemplate(archetype string) (bool, error) {
	if archetype == "" {
		archetype = archGeneric
	}
	if _, err := os.Stat(h.p.templateDir(archetype)); err != nil {
		return false, domain.ErrUnknownWardArchetype
	}
	cfg, err := readWardConfig(h.p.templateDir(archetype))
	if err != nil {
		return false, err
	}
	return cfg.LocalOnly, nil
}

func (h *host) Exists(rel string) (bool, error) {
	h.mu.Lock()
	v := h.view
	h.mu.Unlock()
	if v == nil {
		return false, nil
	}
	abs, err := resolveWardPath(v.Dir, rel)
	if err != nil {
		return false, err
	}
	fi, err := os.Lstat(abs)
	if err != nil || fi == nil {
		return false, nil // absent — the handoff's "✗ not on disk"
	}
	// A symlinked leaf must resolve INSIDE the ward: a link pointing
	// outside reads as not-on-disk (the product's containment rule).
	if fi.Mode()&os.ModeSymlink != 0 {
		target, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return false, nil
		}
		if !strings.HasPrefix(target, v.Dir+string(filepath.Separator)) && target != v.Dir {
			return false, nil
		}
	}
	return true, nil
}

// Tools returns the ward plane. Use and Create are real: they drive the
// host's state machine (Reenter/Create — firing the transition hook the
// engine binds), so the engine's ward-hosting tests exercise the actual
// contract. The file and shell tools are real too (write/read/shell).
func (h *host) Tools() domain.WardTools {
	return domain.WardTools{
		Use:    wardUseTool{h},
		Create: wardCreateTool{h},
		List:   tool("ward_list", "list wards"),
		Read:   []domain.Tool{wardFileTool{h, "read"}},
		Write:  wardFileTool{h, "write"},
		Shell:  wardShellTool{h},
	}
}

// validWardName is the product's lexical rule (domain.ValidWardName).
func validWardName(name string) bool { return domain.ValidWardName(name) }

// readWardFile reads a ward-relative file; absent or unreadable is empty
// (the product's readFileIfExists posture — an optional file is optional).
func readWardFile(dir, name string) string {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return string(b)
}

// copyTree copies a template directory tree (files only, no symlinks).
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
}

// Index is the roster: every ward directory under the root except the
// archetype templates and hidden entries. The reference host does not
// lint, so FindingCount is 0; archetype and description come from the
// ward's conf and hashed config as the product reads them.
func (p *Provider) Index(context.Context) ([]domain.WardInfo, error) {
	ents, err := os.ReadDir(p.root)
	if err != nil {
		return nil, err
	}
	var out []domain.WardInfo
	for _, e := range ents {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, ".") || name == templatesDir {
			continue
		}
		dir := p.wardDir(name)
		conf := readWardFile(dir, "ward-conf.yaml")
		archetype := ""
		for _, line := range strings.Split(conf, "\n") {
			if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "archetype" {
				archetype = strings.TrimSpace(v)
			}
		}
		if archetype == "" {
			archetype = archGeneric
		}
		cfg, _ := readWardConfig(dir)
		findings, layout := p.lint(name)
		out = append(out, domain.WardInfo{Name: name, Archetype: archetype, HasConf: conf != "", FindingCount: len(findings), CanonicalTitle: canonicalTitle(dir, name, layout), Description: cfg.Description, Orchestrator: p.OrchestratorModel(name)})
	}
	return out, nil
}

// Detail is one ward's info, lint findings (two rules, see lint) and layout.
func (p *Provider) Detail(_ context.Context, name string) (domain.WardDetail, error) {
	if !validWardName(name) {
		return domain.WardDetail{}, domain.ErrUnknownWard
	}
	if _, err := os.Stat(p.wardDir(name)); err != nil {
		return domain.WardDetail{}, domain.ErrUnknownWard
	}
	infos, err := p.Index(context.Background())
	if err != nil {
		return domain.WardDetail{}, err
	}
	for _, info := range infos {
		if info.Name == name {
			findings, layout := p.lint(name)
			return domain.WardDetail{Info: info, Findings: findings, Layout: layout}, nil
		}
	}
	return domain.WardDetail{}, domain.ErrUnknownWard
}

// lint is the reference host's lint: TWO of the product's four rules, the
// ones the daemon's handler fixtures exercise — a required layout file
// that is missing, and an entry no layout node declares. Format and conf
// validation are the product's and are not reproduced. The layout is the
// conf's `layout:` subtree, parsed straight onto domain.Node (its yaml
// tags are the contract's); the product's ParseConf adds validation.
func (p *Provider) lint(name string) (findings []domain.Finding, layout *domain.Node) {
	var conf struct {
		Layout *domain.Node `yaml:"layout"`
	}
	if raw := readWardFile(p.wardDir(name), "ward-conf.yaml"); raw != "" {
		_ = yaml.Unmarshal([]byte(raw), &conf)
	}
	if conf.Layout == nil {
		return nil, nil
	}
	lintDir(p.wardDir(name), name, conf.Layout.Children, &findings)
	return findings, conf.Layout
}

func lintDir(dir, ward string, nodes []domain.Node, out *[]domain.Finding) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	declared := map[string]bool{}
	for _, n := range nodes {
		if n.Ref != "" {
			continue // a $ref node: the product resolves it; the reference host does not
		}
		var matched []string
		for _, e := range ents {
			if ok, _ := path.Match(expandWard(n.Match, ward), e.Name()); ok {
				matched = append(matched, e.Name())
				declared[e.Name()] = true
			}
		}
		if len(matched) == 0 && n.IsRequired() {
			want := expandWard(n.Match, ward)
			*out = append(*out, domain.Finding{NodeID: n.ID, Kind: domain.FindingMissingRequired, Path: want, Message: "required " + string(n.Kind) + " " + want + " is missing"})
		}
		if n.Kind == domain.KindDirectory {
			for _, m := range matched {
				lintDir(filepath.Join(dir, m), ward, n.Children, out)
			}
		}
	}
	for _, e := range ents {
		if declared[e.Name()] || e.Name() == "ward-conf.yaml" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		*out = append(*out, domain.Finding{Kind: domain.FindingUnexpectedEntry, Path: e.Name(), Message: e.Name() + " is not declared by the layout"})
	}
}

// expandWard replaces the {ward} placeholder in a layout pattern.
func expandWard(pattern, ward string) string { return strings.ReplaceAll(pattern, "{ward}", ward) }

// canonicalTitle is the first "# " heading of the layout's canonical page
// (the node whose id is "canonical", or failing that the first file node),
// as the product derives CanonicalTitle. "" when there is no such page.
func canonicalTitle(dir, ward string, layout *domain.Node) string {
	page := ""
	var find func(ns []domain.Node)
	find = func(ns []domain.Node) {
		for _, n := range ns {
			if n.Kind == domain.KindFile && (n.ID == "canonical" || page == "") && n.Match != "" {
				if page == "" || n.ID == "canonical" {
					page = expandWard(n.Match, ward)
				}
			}
			find(n.Children)
		}
	}
	if layout != nil {
		find(layout.Children)
	}
	if page == "" {
		return ""
	}
	for _, line := range strings.Split(readWardFile(dir, page), "\n") {
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(t, "# "))
		}
	}
	return ""
}
