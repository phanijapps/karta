package wardtest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"zbot/zh/domain"
)

// (domain.WardProvider) over a real directory — the minimal honest
// product. It exists so the engine's tests exercise ward behaviour
// against the CONTRACT (sticky hosts, local-only policy, the ward tool
// plane) without importing a product (rule 6.2), while still reading
// the on-disk markers the real product honours: a ward's
// .zbot/config.yaml carries local_only and the orchestrator model.
//
// It is deliberately small and file-backed: a fake that ignored the
// filesystem would test nothing the engine relies on.

// Provider implements domain.WardProvider over a vault root.
type Provider struct{ root string }

// New returns a provider over root (created if absent).
func New(root string) (*Provider, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &Provider{root: root}, nil
}

// Vault is the provider itself (it owns the vault root).
func (p *Provider) Vault() domain.WardVault { return p }

// NewHost returns a fresh per-session host over the vault.
func (p *Provider) NewHost() domain.WardHost { return &host{p: p} }

// Root is the vault root.
func (p *Provider) Root() string { return p.root }

// LocalOnly reads the ward's hashed config for local_only.
func (p *Provider) LocalOnly(dir string) (bool, error) {
	cfg, err := readWardConfig(dir)
	if err != nil {
		return false, err
	}
	return cfg.LocalOnly, nil
}

// OrchestratorModel is the ward's provider/model override ("" = inherit).
func (p *Provider) OrchestratorModel(dir string) string {
	cfg, err := readWardConfig(dir) // a missing/unreadable config = defaults
	if err != nil {
		cfg = wardConfig{}
	}
	return cfg.OrchestratorModel
}

type wardConfig struct {
	LocalOnly         bool   `yaml:"local_only"`
	OrchestratorModel string `yaml:"orchestrator_model"`
}

func readWardConfig(dir string) (wardConfig, error) {
	var cfg wardConfig
	body, err := os.ReadFile(filepath.Join(dir, ".zbot", "config.yaml"))
	if errors_Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(body, &cfg); err != nil { // unparsable = defaults, the product's posture
		cfg = wardConfig{}
	}
	return cfg, nil
}

func errors_Is(err, target error) bool { return err != nil && os.IsNotExist(err) }

// host is the per-session sticky host.
type host struct {
	p     *Provider
	mu    sync.Mutex
	view  *domain.WardView
	epoch uint64
	onTr  func(domain.WardTransition)
}

func (h *host) Active() *domain.WardView           { h.mu.Lock(); defer h.mu.Unlock(); return h.view }
func (h *host) Leave()                             { h.mu.Lock(); h.view = nil; h.mu.Unlock() }
func (h *host) Root() string                       { return h.p.root }
func (h *host) LocalOnly(dir string) (bool, error) { return h.p.LocalOnly(dir) }
func (h *host) SetOnTransition(fn func(domain.WardTransition)) {
	h.mu.Lock()
	h.onTr = fn
	h.mu.Unlock()
}

func (h *host) Reenter(_ context.Context, name string) (*domain.WardView, error) {
	if name == "" || strings.ContainsAny(name, "/\\") || name != filepath.Base(name) {
		return nil, os.ErrInvalid
	}
	dir := filepath.Join(h.p.root, name)
	created := false
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Join(dir, ".zbot"), 0o755); err != nil {
			return nil, err
		}
		created = true
	}
	// The product's TouchLastUsed creates the ward's hashed config on
	// first entry; the reference host seeds the same starter so a test
	// that reads or touches it finds a file.
	cfgPath := filepath.Join(dir, ".zbot", "config.yaml")
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err == nil {
			if werr := os.WriteFile(cfgPath, []byte(zbotConfigStarter), 0o644); werr != nil {
				return nil, werr //nolint:errcheck // best-effort is the product's; here the fixture must have it
			}
		}
	}
	// The product reads two files on enter: the ward's constitution
	// (AGENTS.md) and its layout conf. The reference host reads the
	// same two so the engine's prompt-composition tests see real text.
	constitution := readWardFile(dir, "AGENTS.md")
	conf := readWardFile(dir, "ward-conf.yaml")
	zc, zcErr := readWardConfig(dir)
	if zcErr != nil {
		zc = wardConfig{} // a missing/unreadable config = defaults
	}
	// The archetype is the conf's top-level key (the product parses the
	// full layout conf; the reference host needs only this).
	archetype := ""
	for _, line := range strings.Split(string(conf), "\n") {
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
	h.view = &domain.WardView{
		Name: name, Dir: dir, CanonicalTitle: name, Archetype: archetype, Digest: digest,
		Constitution: string(constitution), OrchestratorModel: zc.OrchestratorModel,
	}
	tr := h.onTr
	h.mu.Unlock()
	if tr != nil {
		tr(domain.WardTransition{Ward: name, Previous: prev, Created: created, Archetype: archetype, Digest: digest})
	}
	return h.view, nil
}

// RefreshDigest re-reads the ward's files and reports whether the digest
// moved (concurrent ward modification detection).
func (h *host) RefreshDigest() bool {
	h.mu.Lock()
	v := h.view
	h.mu.Unlock()
	if v == nil {
		return false
	}
	constitution := readWardFile(v.Dir, "AGENTS.md")
	conf := readWardFile(v.Dir, "ward-conf.yaml")
	sum := sha256.Sum256(append(append([]byte{}, constitution...), conf...))
	return hex.EncodeToString(sum[:8]) != v.Digest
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
// host's state machine (Reenter — firing the transition hook the engine
// binds), so the engine's ward-hosting tests exercise the actual
// contract. The file and shell tools are named stand-ins: the engine
// places them in the offered inventory and never executes them itself.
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
