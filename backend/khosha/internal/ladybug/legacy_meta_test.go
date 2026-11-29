package ladybug

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The migration tests need the real driver: opt-in like the khosha E2E
// suite (KHOSHA_DRIVER=ladybug, `task test:khosha:ladybug`), and an open
// failure is a FAILURE there — a green run must mean they ran.
func requireLadybug(t *testing.T) {
	t.Helper()
	if os.Getenv("KHOSHA_DRIVER") != "ladybug" {
		t.Skip("set KHOSHA_DRIVER=ladybug to run the LadybugDB migration tests")
	}
}

// v2 → v3 (rename-chitta-khosha D-K4): a database whose meta table is
// still ChittaMeta opens with every row carried into KhoshaMeta, the old
// table gone and the version at 3; a record written before the rename
// survives; the dimension guard still reads the RECORDED dimension.
func TestLegacyMetaIsRenamedOnOpen(t *testing.T) {
	requireLadybug(t)
	dir := filepath.Join(t.TempDir(), "khosha")
	// 1. A pre-rename database: open with the current code, write a record
	//    and a marker, then reshape the meta table to its v2 form.
	d, err := Open(dir, 0)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	ctx := context.Background()
	if err := d.exec(ctx, `CREATE (m:Memory {id: 'legacy-1', kind: 'preference', content: 'the user prefers neovim', normalized_content: 'the user prefers neovim', confidence: 0.9, subject: 'user', status: 'active', mention_count: 1, created_at: timestamp('2026-11-21 12:00:00'), updated_at: timestamp('2026-11-21 12:00:00')})`, nil); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := d.MarkDistilled(ctx, "sess-1", 1, false); err != nil { // attempts=1: a value the zero marker does not have
		t.Fatalf("mark: %v", err)
	}
	for _, stmt := range []string{
		"CREATE NODE TABLE ChittaMeta(key STRING PRIMARY KEY, value STRING)",
		"MATCH (m:KhoshaMeta) CREATE (c:ChittaMeta {key: m.key, value: m.value})",
		"DROP TABLE KhoshaMeta",
		"MATCH (c:ChittaMeta {key: 'schema_version'}) SET c.value = '2'",
	} {
		if err := d.queryDirect(stmt); err != nil {
			t.Fatalf("reshape (%s): %v", stmt, err)
		}
	}
	if v, ok, _ := d.meta("schema_version"); ok {
		t.Fatalf("the legacy table must not answer meta() before the rename (got %q)", v)
	}
	_ = d.Close()

	// 2. The order is load-bearing (G1 P0): the recorded dimension must be
	//    read from the RENAMED table, so a different configured dimension
	//    is refused with the RECORDED one. (If the rename ran after the
	//    dimension check, the check would see an empty KhoshaMeta, write
	//    768 there and let the open succeed.)
	if _, err := Open(dir, 768); err == nil || !strings.Contains(err.Error(), "created with 384") {
		t.Fatalf("a mismatched dimension must be refused with the RECORDED one (384): %v", err)
	}

	// 3. Reopen: the rename runs before anything reads the meta.
	d, err = Open(dir, 0)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = d.Close() }()
	if v, ok, err := d.meta("schema_version"); err != nil || !ok || v != schemaVersion {
		t.Fatalf("version = %q ok=%v err=%v (want %s)", v, ok, err, schemaVersion)
	}
	if _, ok, _ := d.meta(embeddingDimKey); !ok {
		t.Fatal("the embedding dimension must be carried")
	}
	if rows, err := d.queryRows(ctx, "MATCH (m:ChittaMeta) RETURN m.key", nil); err == nil {
		t.Fatalf("the legacy table must be dropped (rows: %d)", len(rows))
	}
	markers, err := d.DistillationMarkers(ctx)
	if err != nil || markers["sess-1"].Attempts != 1 || markers["sess-1"].DeadLetter {
		t.Fatalf("the distilled marker must survive with its value: %v %+v", err, markers)
	}
	rec, err := d.GetRecord(ctx, "legacy-1")
	if err != nil || rec.Content != "the user prefers neovim" {
		t.Fatalf("the record written before the rename must survive: %+v err=%v", rec, err)
	}
}

// A crashed carry (both tables present, the new one already holding the
// version) re-runs cleanly and never overwrites a newer value.
func TestLegacyMetaCarryKeepsExistingKeys(t *testing.T) {
	requireLadybug(t)
	dir := filepath.Join(t.TempDir(), "khosha")
	d, err := Open(dir, 0)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	ctx := context.Background()
	for _, stmt := range []string{
		"CREATE NODE TABLE ChittaMeta(key STRING PRIMARY KEY, value STRING)",
		`CREATE (c:ChittaMeta {key: 'schema_version', value: '2'})`,
		`CREATE (c:ChittaMeta {key: 'distilled:old', value: '{"attempts":3,"dead":true}'})`,
	} {
		if err := d.queryDirect(stmt); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	_ = d.Close()
	d, err = Open(dir, 0)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = d.Close() }()
	if v, _, _ := d.meta("schema_version"); v != "3" {
		t.Fatalf("an existing version must not be overwritten by the legacy one (got %q)", v)
	}
	markers, err := d.DistillationMarkers(ctx)
	if err != nil || !markers["old"].DeadLetter {
		t.Fatalf("the legacy marker must be added: %v %+v", err, markers)
	}
}

// The composed proof (G1): a REAL LadybugDB directory laid out as the
// pre-rename home had it (<home>/chitta/db, v2 meta, a marker, a record)
// is renamed the way khosha.DataDir renames it (os.Rename of the
// directory — DataDir's own unit test covers the decision) and then
// opened: version 3, the marker and the record intact, the WAL sidecar
// moved with the directory.
func TestLegacyDirectoryRenamedThenOpened(t *testing.T) {
	requireLadybug(t)
	home := t.TempDir()
	legacy := filepath.Join(home, "chitta")
	d, err := Open(legacy, 0)
	if err != nil {
		t.Fatalf("open legacy: %v", err)
	}
	ctx := context.Background()
	if err := d.exec(ctx, `CREATE (m:Memory {id: 'rec-1', kind: 'fact', content: 'written before the rename', normalized_content: 'written before the rename', confidence: 0.8, subject: 'user', status: 'active', mention_count: 1, created_at: timestamp('2026-11-21 12:00:00'), updated_at: timestamp('2026-11-21 12:00:00')})`, nil); err != nil {
		t.Fatalf("record: %v", err)
	}
	if err := d.MarkDistilled(ctx, "sess-9", 1, false); err != nil {
		t.Fatalf("mark: %v", err)
	}
	for _, stmt := range []string{
		"CREATE NODE TABLE ChittaMeta(key STRING PRIMARY KEY, value STRING)",
		"MATCH (m:KhoshaMeta) CREATE (c:ChittaMeta {key: m.key, value: m.value})",
		"DROP TABLE KhoshaMeta",
		"MATCH (c:ChittaMeta {key: 'schema_version'}) SET c.value = '2'",
	} {
		if err := d.queryDirect(stmt); err != nil {
			t.Fatalf("reshape: %v", err)
		}
	}
	_ = d.Close()
	if _, err := os.Stat(filepath.Join(legacy, "db")); err != nil {
		t.Fatalf("the legacy layout: %v", err)
	}
	// what khosha.DataDir does (its unit test covers the decision)
	dir := filepath.Join(home, "khosha")
	if err := os.Rename(legacy, dir); err != nil {
		t.Fatalf("rename: %v", err)
	}
	d, err = Open(dir, 0)
	if err != nil {
		t.Fatalf("open after the rename: %v", err)
	}
	defer func() { _ = d.Close() }()
	if v, ok, _ := d.meta("schema_version"); !ok || v != schemaVersion {
		t.Fatalf("version = %q ok=%v", v, ok)
	}
	if v, ok, _ := d.meta(embeddingDimKey); !ok || v != "384" {
		t.Fatalf("the recorded dimension must survive: %q ok=%v", v, ok)
	}
	markers, err := d.DistillationMarkers(ctx)
	if err != nil || markers["sess-9"].Attempts != 1 {
		t.Fatalf("the marker must survive the rename: %v %+v", err, markers)
	}
	if rec, err := d.GetRecord(ctx, "rec-1"); err != nil || rec.Content != "written before the rename" {
		t.Fatalf("the record must survive: %+v err=%v", rec, err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("the legacy directory must be gone: %v", err)
	}
}
