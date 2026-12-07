package config

import (
	"context"
	_ "embed"
	"os"
	"path/filepath"
)

// toolsPromptPre15 is the tools.md every home seeded before 15: a hand-kept
// list of the tools (memory, knowledge, builtins) and a "Coming (not yet
// available)" paragraph. 15 renders the roster per exchange from the
// capabilities the pieces publish; an unedited copy is upgraded once under
// its marker (upgradeToolsPrompt), an edited one is the operator's to keep.
//
//go:embed seedassets/upgrades/tools-pre15.md
var toolsPromptPre15 string

// toolsRosterSeedMarker gates the one-time tools.md upgrade of 15.
const toolsRosterSeedMarker = ".tools-roster-v15"

// upgradeToolsPrompt replaces config/prompts/tools.md with the current
// seed when the installed copy still is the pre-15 seed (user-edited
// copies are untouched), then drops the marker — once per home. Without
// it every upgraded home would tell the model its old hand-kept list and
// the "Coming" paragraph beside the rendered roster, twice and possibly
// contradicting.
func upgradeToolsPrompt(ctx context.Context, paths Paths) error {
	if paths.Home == "" {
		return nil // no destination wired (unit helpers)
	}
	dst := filepath.Join(paths.ConfigDir("prompts"), "tools.md")
	raw, err := os.ReadFile(dst)
	if os.IsNotExist(err) {
		return dropMarker(filepath.Join(paths.Home, toolsRosterSeedMarker)) // absent (user deleted it): untouched
	}
	if err != nil {
		return err // unreadable ≠ absent: no marker, retry next bootstrap
	}
	if string(raw) != toolsPromptPre15 {
		return dropMarker(filepath.Join(paths.Home, toolsRosterSeedMarker)) // user-modified: untouched
	}
	newBody, rerr := seedAssetFSRead(ctx, "seedassets/prompts/tools.md")
	if rerr != nil {
		return rerr
	}
	if err := replaceFileAtomically(dst, []byte(newBody)); err != nil {
		return err
	}
	return dropMarker(filepath.Join(paths.Home, toolsRosterSeedMarker))
}
