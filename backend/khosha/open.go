package khosha

import (
	"fmt"
	"os"
	"path/filepath"

	"zbot/backend/internal/domain"

	// The cgo LadybugDB binding is confined to this subtree (boundary
	// grep: go-ladybug is imported only here and in internal/ladybug).
	"zbot/backend/khosha/internal/ladybug"
)

// SetExtensionDir names the directory that holds the vendored LadybugDB
// extension files (libfts / libvector): a configured directory wins over
// the exe-dir and working-directory walks (daemon-parity-2 D-N2; the
// config key `khosha.extension_dir`). Empty keeps the walks. Call before
// Open.
func SetExtensionDir(dir string) { ladybug.ExtensionDir = dir }

// Options configures Open.
type Options struct {
	// Bus is the optional eventbus; khosha events are best-effort.
	Bus domain.EventBus
	// EmbeddingDim fixes the vector dimension at database creation
	// (default 384). A later open with a different dimension fails with
	// a typed unavailable error — never a silent re-index.
	EmbeddingDim int
}

// DirName is the khosha database directory under the daemon's data
// directory; legacyDirName is what it was called before the rename
// (rename-chitta-khosha D-K3).
const (
	DirName       = "khosha"
	legacyDirName = "chitta"
)

// DataDir resolves the khosha database directory under dataDir and
// performs the one-time legacy rename: when <dataDir>/khosha is absent
// and <dataDir>/chitta exists, the latter is renamed (one rename on the
// same filesystem). The daemon has NO lock — by convention one daemon
// per home: stop every daemon before the first start of the renamed
// build. The legacy path is never re-created.
func DataDir(dataDir string) (string, error) {
	dir := filepath.Join(dataDir, DirName)
	legacy := filepath.Join(dataDir, legacyDirName)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if _, lerr := os.Stat(legacy); lerr == nil {
			if err := os.MkdirAll(dataDir, 0o755); err != nil {
				return "", fmt.Errorf("khosha: ensure %s: %w", dataDir, err)
			}
			if err := os.Rename(legacy, dir); err != nil {
				return "", fmt.Errorf("khosha: rename %s to %s: %w", legacy, dir, err)
			}
		}
	}
	return dir, nil
}

// Open opens (creating if needed) the khosha database at dir and returns
// the System implementing both seams (memory + knowledge). The daemon's
// composition root calls this per the `khosha:` config section — with
// the directory resolved by DataDir, never by filepath.Join(dataDir,
// "khosha"): a second composition root that skipped DataDir would leave
// a pre-rename directory orphaned without a word.
func Open(dir string, opts Options) (*System, error) {
	drv, err := ladybug.Open(dir, opts.EmbeddingDim)
	if err != nil {
		return nil, err
	}
	return &System{store: drv, bus: opts.Bus}, nil
}

// OpenInMemory builds a System over the in-process fake driver —
// test/tooling surface (no cgo, no disk). Production uses Open.
func OpenInMemory(bus domain.EventBus) (*System, error) {
	return newFakeSystem(bus), nil
}
