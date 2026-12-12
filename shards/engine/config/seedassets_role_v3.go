package config

// The role seed's third version (40c): the shipped role named the retired
// engines' tools (`delegate_to_agent`, `respond`); the one engine's role
// names `karta delegate`. A home whose copy is still the earlier seed
// byte-for-byte gets the new one ONCE, behind its own marker; a
// user-edited copy is never touched, a deleted one stays deleted, and a
// fresh install never carries the marker.

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"
)

// roleSeedV3Marker gates the one-time role re-seed (40c).
const roleSeedV3Marker = ".role-seeded-v3"

// personaV2RoleFS embeds the role as the v2 operator set shipped it —
// the body the upgrade replaces only when byte-identical.
//
//go:embed seedassets/persona_v2/role.md
var personaV2RoleFS embed.FS

// roleSeedV3FS embeds the current role: what the upgrade writes, and what
// a fresh install seeds.
//
//go:embed seedassets/prompts/role.md
var roleSeedV3FS embed.FS

// The bodies are read at init. An embedded file is always there (go:embed
// fails the build when it is not); a missing one is a build fault, not a
// state to run in — said loudly, once.
var (
	personaV2RoleBody = embeddedBody(personaV2RoleFS, "seedassets/persona_v2/role.md")
	roleSeedV3Body    = embeddedBody(roleSeedV3FS, "seedassets/prompts/role.md")
)

func embeddedBody(fsys embed.FS, path string) string {
	raw, err := fsys.ReadFile(path)
	if err != nil {
		log.Fatalf("config: embedded role %s missing: %v", path, err)
	}
	return string(raw)
}

// upgradeRoleSeedV3 replaces an unmodified earlier role seed with the
// current one, crash-atomically, once per home.
func upgradeRoleSeedV3(_ context.Context, paths Paths) error {
	if markerExists(paths.Home, roleSeedV3Marker) {
		return nil
	}
	dst := filepath.Join(paths.ConfigDir("prompts"), "role.md")
	if raw, err := os.ReadFile(dst); err == nil && string(raw) == personaV2RoleBody {
		tmp := dst + ".upgrade-tmp"
		if err := os.WriteFile(tmp, []byte(roleSeedV3Body), 0o644); err != nil {
			return err
		}
		if err := os.Rename(tmp, dst); err != nil {
			_ = os.Remove(tmp)
			return err
		}
	}
	return dropMarker(filepath.Join(paths.Home, roleSeedV3Marker))
}
