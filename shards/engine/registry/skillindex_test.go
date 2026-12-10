package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSkill(t *testing.T, dir, name, front string) string {
	t.Helper()
	p := filepath.Join(dir, name, "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("---\n"+front+"---\n\n# "+name+"\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestScanSkillDir (34): a directory of skill directories — every SKILL.md
// with Agent Skills frontmatter is an entry with its location, source and
// content hash; a skill marked disable-model-invocation is person-only;
// a directory without a SKILL.md is not a skill; a malformed one is
// reported, not loaded.
func TestScanSkillDir(t *testing.T) {
	dir := t.TempDir()
	a := writeSkill(t, dir, "alpha", "name: alpha\ndescription: Does alpha things.\n")
	writeSkill(t, dir, "hidden", "name: hidden\ndescription: Person-only.\ndisable-model-invocation: true\n")
	writeSkill(t, dir, "broken", "title: no name or description\n")
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "x.md"), []byte("not a skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, errs := ScanSkillDir(dir, "user")
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "broken") {
		t.Fatalf("errs = %v, want the malformed one named", errs)
	}
	if len(entries) != 2 || entries[0].Name != "alpha" || entries[1].Name != "hidden" {
		t.Fatalf("entries = %+v", entries)
	}
	if entries[0].Location != a || entries[0].Source != "user" || len(entries[0].ContentHash) != 64 || entries[0].Disabled {
		t.Fatalf("alpha = %+v", entries[0])
	}
	if !entries[1].Disabled {
		t.Fatalf("disable-model-invocation must mark the skill person-only: %+v", entries[1])
	}
	if got := entries[0].Row(); got != "- alpha: Does alpha things. ("+a+")" {
		t.Fatalf("row = %q", got)
	}
}

// TestSkillRows (34): the FreeHand block — one line per skill the model may
// read, none for a person-only one, nothing at all for none.
func TestSkillRows(t *testing.T) {
	if Rows(nil) != "" {
		t.Fatalf("no skills, no block: %q", Rows(nil))
	}
	entries := []SkillEntry{{Name: "alpha", Description: "Does alpha.", Location: "/s/alpha/SKILL.md"}, {Name: "hidden", Description: "Person-only.", Location: "/s/hidden/SKILL.md", Disabled: true}}
	got := Rows(entries)
	if !strings.HasPrefix(got, "Instructions the person keeps for particular kinds of task, one file each.") || strings.Contains(got, "hidden") || !strings.HasSuffix(got, "\n- alpha: Does alpha. (/s/alpha/SKILL.md)\n") {
		t.Fatalf("rows = %q", got)
	}
}

// TestSkillIndexPrecedence (34): a ward skill named like a user skill is
// shadowed — the user's wins, the other is marked and not listed.
func TestSkillIndexPrecedence(t *testing.T) {
	user := []SkillEntry{{Name: "alpha", Description: "user", Location: "/u/alpha/SKILL.md", Source: "user"}}
	ward := []SkillEntry{{Name: "alpha", Description: "ward", Location: "/w/alpha/SKILL.md", Source: "ward:thesis"}, {Name: "beta", Description: "ward", Location: "/w/beta/SKILL.md", Source: "ward:thesis"}}
	merged, shadowed := WithUserPrecedence(user, ward)
	if len(merged) != 2 || merged[0].Source != "user" || merged[1].Name != "beta" || len(shadowed) != 1 || shadowed[0].Name != "alpha" {
		t.Fatalf("merged = %+v, shadowed = %+v", merged, shadowed)
	}
	// the index file carries every field, shadowed ones marked
	path := filepath.Join(t.TempDir(), "idx", "skills.json")
	all := append(merged, SkillEntry{Name: "alpha", Description: "ward", Location: "/w/alpha/SKILL.md", Source: "ward:thesis", ShadowedBy: "user"})
	if err := WriteSkillIndex(path, all); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	var back []SkillEntry
	if err := json.Unmarshal(raw, &back); err != nil || len(back) != 3 || back[2].ShadowedBy != "user" || back[0].ContentHash != "" {
		t.Fatalf("index = %s (%v)", raw, err)
	}
	for _, k := range []string{"name", "description", "location", "source", "content_hash", "semantic_meaning", "usecases"} {
		if !strings.Contains(string(raw), `"`+k+`"`) {
			t.Fatalf("the index lacks the %q key: %s", k, raw)
		}
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("index mode = %v", info.Mode())
	}
}

// TestSkillIsPersonOnly (34): the loader keeps a skill that carries the
// Agent Skills flag, and the spec records it.
func TestSkillIsPersonOnly(t *testing.T) {
	raw := "---\nname: s\ndescription: d\ndisable-model-invocation: yes\n---\nbody\n"
	name, desc, body, err := ParseSkillMD(raw)
	if err != nil || name != "s" || desc != "d" || body != "body\n" {
		t.Fatalf("parse = %q %q %q %v", name, desc, body, err)
	}
	if !SkillIsPersonOnly(raw) || SkillIsPersonOnly("---\nname: s\ndescription: d\n---\nb") {
		t.Fatal("the flag is read as the Agent Skills format defines it")
	}
}

// TestScanSkillDirEdges (34, round 1): a symlinked skill directory is a
// skill; a second directory with the same frontmatter name is reported
// and the first kept; a multi-line description is one row.
func TestScanSkillDirEdges(t *testing.T) {
	dir := t.TempDir()
	writeSkill(t, dir, "alpha", "name: alpha\ndescription: >\n  Does alpha\n  across lines.\n")
	writeSkill(t, dir, "alpha-copy", "name: alpha\ndescription: A copy.\n")
	if err := os.Symlink(filepath.Join(dir, "alpha"), filepath.Join(dir, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	entries, errs := ScanSkillDir(dir, "user")
	// the copy and the link both carry the name "alpha": two reports, one kept
	if len(errs) != 2 || !strings.Contains(errs[0].Error(), "duplicate skill name") || !strings.Contains(errs[1].Error(), "duplicate skill name") {
		t.Fatalf("errs = %v", errs)
	}
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name] = true
	}
	if !names["alpha"] || len(entries) != 1 || entries[0].Row() != "- alpha: Does alpha across lines. ("+filepath.Join(dir, "alpha", "SKILL.md")+")" {
		t.Fatalf("entries = %+v", entries)
	}
}

// TestSkillFrontmatterSinks (34, round 2): the Agent Skills packaging keys
// decode in any shape — compatibility as a mapping, a scalar, a sequence —
// and the skill loads.
func TestSkillFrontmatterSinks(t *testing.T) {
	for name, compat := range map[string]string{"mapping": "compatibility:\n  requires: x\n", "scalar": "compatibility: none\n", "sequence": "compatibility:\n  - a\n  - b\n"} {
		raw := "---\nname: s\ndescription: d\n" + compat + "license: MIT\nmetadata:\n  version: \"1\"\n---\nbody\n"
		if n, _, _, err := ParseSkillMD(raw); err != nil || n != "s" {
			t.Fatalf("%s: %q %v", name, n, err)
		}
	}
}

// TestScanSkillDirWardSourceRefusesLinks (34, round 2): a ward's skills are
// read with containment — a symlinked skill directory is skipped for a
// ward source, followed for the user's.
func TestScanSkillDirWardSourceRefusesLinks(t *testing.T) {
	dir := t.TempDir()
	writeSkill(t, dir, "alpha", "name: alpha\ndescription: a\n")
	if err := os.Symlink(filepath.Join(dir, "alpha"), filepath.Join(dir, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	user, uerrs := ScanSkillDir(dir, "user")
	ward, werrs := ScanSkillDir(dir, "ward:thesis")
	// the user's scan follows the link: the duplicate is reported; the ward's never sees it
	if len(user) != 1 || len(uerrs) != 1 || len(ward) != 1 || len(werrs) != 0 || ward[0].Location != filepath.Join(dir, "alpha", "SKILL.md") {
		t.Fatalf("user = %+v %v, ward = %+v %v", user, uerrs, ward, werrs)
	}
}

// TestLoaderFollowsASymlinkedSkillDir (34, round 2): the loader and the
// index agree — a symlinked skill directory is a skill.
func TestLoaderFollowsASymlinkedSkillDir(t *testing.T) {
	root := t.TempDir()
	skills := filepath.Join(root, "skills")
	writeSkill(t, skills, "beta", "name: beta\ndescription: b\n")
	if err := os.Symlink(filepath.Join(skills, "beta"), filepath.Join(skills, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	snap, errs := New().LoadAll(Dirs{Skills: skills})
	if len(errs) == 0 {
		t.Fatalf("the second directory with one name must be reported: %v", errs)
	}
	if len(snap.Skills) != 1 || snap.Skills["beta"].Path != filepath.Join(skills, "beta") {
		t.Fatalf("skills = %+v", snap.Skills)
	}
}
