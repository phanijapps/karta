package boot

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"zbot/shard/engine/registry"
	"zbot/zh/domain"
)

// The skill index (34, the FreeHand way): ~/.zbot/data/indexes/skills.json
// lists every skill — the user's (~/.zbot/skills) and each ward's
// (.agents/skills) — with name, description, location, source and content
// hash; a ward skill named like a user skill is shadowed and said so once
// at boot. A run's prompt lists the rows for the session (the user's and
// the session's active ward's), read fresh per run; the model reads a
// skill's file when a task matches. A ward's directory is reached through
// its host, never by building a path from the vault root.

// SkillIndexPath is the index file under the home.
func SkillIndexPath(home string) string { return filepath.Join(home, "data", "indexes", "skills.json") }

// writeSkillIndex scans the roots and writes the index; it reports the
// shadowed names for the boot log. Without a provider only the user's
// skills are indexed.
func writeSkillIndex(ctx context.Context, home string, provider domain.WardProvider) ([]string, error) {
	user, errs := registry.ScanSkillDir(filepath.Join(home, "skills"), "user")
	for _, e := range errs {
		log.Printf("zbotd: skills: %v", e)
	}
	entries := user
	var shadowed []registry.SkillEntry
	if provider != nil {
		if infos, err := provider.Vault().Index(ctx); err == nil {
			for _, info := range infos {
				ward, werrs := scanWardSkills(ctx, provider, info.Name)
				for _, e := range werrs {
					log.Printf("zbotd: skills: %v", e)
				}
				merged, shadow := registry.WithUserPrecedence(entries, ward)
				entries, shadowed = merged, append(shadowed, shadow...)
			}
		}
	}
	if err := registry.WriteSkillIndex(SkillIndexPath(home), append(entries, shadowed...)); err != nil {
		return nil, fmt.Errorf("skill index: %w", err)
	}
	names := make([]string, 0, len(shadowed))
	for _, s := range shadowed {
		names = append(names, s.Name+" ("+s.Source+")")
	}
	return names, nil
}

// scanWardSkills reads a ward's .agents/skills through a throwaway host
// (no transition hook: nothing is emitted), then leaves it.
func scanWardSkills(ctx context.Context, provider domain.WardProvider, name string) ([]registry.SkillEntry, []error) {
	h := provider.NewHost()
	view, err := h.Reenter(ctx, name)
	if err != nil {
		return nil, []error{fmt.Errorf("skills: ward %s: %w", name, err)}
	}
	dir := view.Dir
	h.Leave()
	return registry.ScanSkillDir(filepath.Join(dir, ".agents", "skills"), "ward:"+name)
}

// skillRowsFor is the wrapper's SkillRows: the session's rows, read fresh —
// the user's skills and the active ward's, the user's winning a collision.
func skillRowsFor(home string, activeWardDir func(sessionID string) string) func(string) []registry.SkillEntry {
	userRoot := filepath.Join(home, "skills")
	return func(sessionID string) []registry.SkillEntry {
		user, _ := registry.ScanSkillDir(userRoot, "user")
		if activeWardDir == nil || activeWardDir(sessionID) == "" {
			return user
		}
		dir := activeWardDir(sessionID)
		ward, _ := registry.ScanSkillDir(filepath.Join(dir, ".agents", "skills"), "ward:"+filepath.Base(dir))
		merged, _ := registry.WithUserPrecedence(user, ward)
		return merged
	}
}
