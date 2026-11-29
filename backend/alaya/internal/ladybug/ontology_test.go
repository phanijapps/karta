package ladybug

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"zbot/backend/internal/domain"
)

// Schema v5 (knowledge-ontology D-O1–D-O3): a fresh database seeds the
// 17 roots with definitions; an older database with typed entities and
// relationships gets every stored name registered verbatim as an
// accepted legacy entry (a relation name as a root, an unknown entity
// name under `other`) — no row rewritten; a second open changes nothing.
func TestOntologyV5(t *testing.T) {
	requireLadybug(t)
	ctx := context.Background()
	t.Run("fresh database seeds the roots", func(t *testing.T) {
		d, err := Open(t.TempDir(), 0)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer func() { _ = d.Close() }()
		if v, ok, _ := d.meta("schema_version"); !ok || v != "5" {
			t.Fatalf("version = %q ok=%v (want 5)", v, ok)
		}
		page, err := d.ListOntologyTypes(ctx, "", "", 100, "")
		if err != nil || len(page.Items) != len(ontologyRoots) {
			t.Fatalf("types = %d err=%v (want %d roots)", len(page.Items), err, len(ontologyRoots))
		}
		for _, want := range []string{"person", "other", "related_to", "uses"} {
			kind := domain.KindEntity
			if want == "related_to" || want == "uses" {
				kind = domain.KindRelation
			}
			ty, _, found, err := d.GetOntologyType(ctx, string(kind)+":"+want)
			if err != nil || !found || ty.Status != domain.TypeAccepted || ty.Origin != domain.OriginSeed || ty.Definition == "" {
				t.Fatalf("root %s: %+v found=%v err=%v", want, ty, found, err)
			}
		}
		if ty, found, err := d.ResolveOntologyType(ctx, domain.KindEntity, "Org"); err != nil || !found || ty.Key != "organization" {
			t.Fatalf("the seed alias org must resolve: %+v %v %v", ty, found, err)
		}
		chain, err := d.OntologyAncestors(ctx, "entity:person")
		if err != nil || len(chain) != 1 {
			t.Fatalf("a root's ancestor chain is itself: %v %v", chain, err)
		}
	})
	t.Run("an older database registers its names verbatim", func(t *testing.T) {
		dir := t.TempDir()
		d, err := Open(dir, 0)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		ctx := context.Background()
		if _, err := d.UpsertEntityByName(ctx, "neovim", domain.EntityTool, domain.EntityTool, nil, nil, time.Now().UTC()); err != nil {
			t.Fatal(err)
		}
		if _, err := d.UpsertEntityByName(ctx, "notes.md", domain.EntityOther, domain.EntityOther, nil, nil, time.Now().UTC()); err != nil {
			t.Fatal(err)
		}
		if err := d.exec(ctx, `CREATE (a:Entity {id: 'ent_x', type: 'widget', name: 'x', normalized_name: 'x', aliases: [], confidence: 0.5, mention_count: 1})`, nil); err != nil {
			t.Fatal(err)
		}
		if err := d.exec(ctx, `CREATE (b:Entity {id: 'ent_y', type: 'tool', name: 'y', normalized_name: 'y', aliases: [], confidence: 0.5, mention_count: 1})`, nil); err != nil {
			t.Fatal(err)
		}
		if err := d.exec(ctx, `MATCH (a:Entity {id: 'ent_x'}), (b:Entity {id: 'ent_y'}) CREATE (a)-[:Relates {id: 'rel_1', type: 'custom_verb', confidence: 0.5, created_at: timestamp('2026-11-21 12:00:00')}]->(b)`, nil); err != nil {
			t.Fatal(err)
		}
		if err := d.exec(ctx, "MATCH (t:OntologyType) DETACH DELETE t", nil); err != nil { // pretend the registry never existed
			t.Fatal(err)
		}
		if err := d.setMeta("schema_version", "4"); err != nil { // and the database is at v4
			t.Fatal(err)
		}
		_ = d.Close()
		d, err = Open(dir, 0)
		if err != nil {
			t.Fatalf("reopen: %v", err)
		}
		defer func() { _ = d.Close() }()
		for key, kind := range map[string]domain.OntologyKind{"widget": domain.KindEntity, "custom_verb": domain.KindRelation} {
			ty, _, found, err := d.GetOntologyType(ctx, string(kind)+":"+key)
			if err != nil || !found || ty.Status != domain.TypeRetired || ty.Origin != domain.OriginLegacy || ty.Kind != kind || ty.Definition == "" {
				t.Fatalf("legacy %s must be a readable, non-assignable entry: %+v found=%v err=%v", key, ty, found, err)
			}
			if _, resolvable, _ := d.ResolveOntologyType(ctx, kind, key); resolvable {
				t.Fatalf("a retired legacy name must not resolve for assignment: %s", key)
			}
			if kind == domain.KindEntity && ty.ParentKey != "other" {
				t.Fatalf("a legacy entity type goes under other: parent %q", ty.ParentKey)
			}
			if ty.Usage != 1 {
				t.Fatalf("legacy %s usage = %d (want 1)", key, ty.Usage)
			}
		}
		page, _ := d.ListOntologyTypes(ctx, "", "", 200, "")
		if len(page.Items) != len(ontologyRoots)+2 {
			t.Fatalf("registry = %d (want %d)", len(page.Items), len(ontologyRoots)+2)
		}
		// no row rewritten: the entities still carry their stored strings
		rows, err := d.queryRows(ctx, "MATCH (e:Entity) RETURN e.type AS type ORDER BY e.type", nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range rows {
			got = append(got, asString(r["type"]))
		}
		if len(got) != 4 || got[0] != "other" || got[3] != "widget" {
			t.Fatalf("entity types rewritten: %v", got)
		}
		// a second open is a no-op
		_ = d.Close()
		d2, err := Open(dir, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = d2.Close() }()
		page2, _ := d2.ListOntologyTypes(ctx, "", "", 200, "")
		if len(page2.Items) != len(page.Items) {
			t.Fatalf("a second open changed the registry: %d → %d", len(page.Items), len(page2.Items))
		}
	})
}

// TestOntologyOperatorCopy proves the v4 → v5 step on a COPY of the
// operator's real database (opt-in: ALAYA_MIGRATION_COPY=<dir>, a copy
// of ~/.zbot/data/alaya made with the daemon stopped): counts of records,
// entities and relationships and their sorted field digests are identical
// before and after; every stored type name is registered; reopen twice.
func TestOntologyOperatorCopy(t *testing.T) {
	src := os.Getenv("ALAYA_MIGRATION_COPY")
	if src == "" {
		t.Skip("set ALAYA_MIGRATION_COPY to an absolute path to a stopped-daemon copy of the alaya dir (db + sidecars)")
	}
	requireLadybug(t)
	if !filepath.IsAbs(src) {
		t.Fatalf("ALAYA_MIGRATION_COPY must be absolute (got %q)", src)
	}
	// never the supplied copy itself: clone it, migrate the clone
	clone := filepath.Join(t.TempDir(), "alaya")
	if err := copyDir(src, clone); err != nil {
		t.Fatalf("clone: %v", err)
	}
	ctx := context.Background()
	before, err := graphDigest(ctx, clone)
	if err != nil {
		t.Fatalf("before: %v", err)
	}
	{
		rd, err := openDriver(clone, 384, true)
		if err != nil {
			t.Fatal(err)
		}
		hist, _ := rd.LegacyTypeHistogram(ctx)
		for _, kind := range []domain.OntologyKind{domain.KindEntity, domain.KindRelation} {
			for name, n := range hist[kind] {
				t.Logf("stored %s label %q ×%d", kind, name, n)
			}
		}
		_ = rd.Close()
	}
	var inventory []string
	for i := 0; i < 2; i++ {
		d, err := Open(clone, 384)
		if err != nil {
			t.Fatalf("open %d: %v", i+1, err)
		}
		page, err := d.ListOntologyTypes(ctx, "", "", 500, "")
		if err != nil {
			t.Fatal(err)
		}
		inv := make([]string, 0, len(page.Items))
		for _, ty := range page.Items {
			inv = append(inv, ty.ID)
		}
		sort.Strings(inv)
		if i == 0 {
			inventory = inv
		} else if strings.Join(inv, ",") != strings.Join(inventory, ",") {
			t.Fatalf("the second open changed the registry:\n%s\n%s", strings.Join(inventory, "\n"), strings.Join(inv, "\n"))
		}
		// every stored name is registered, kind-qualified
		for kind, names := range before.types {
			for name := range names {
				ty, _, found, err := d.GetOntologyType(ctx, string(kind)+":"+name)
				if err != nil || !found {
					t.Fatalf("stored %s type %q is not registered (found=%v err=%v)", kind, name, found, err)
				}
				if ty.Kind != kind {
					t.Fatalf("stored %s type %q registered under %s", kind, name, ty.Kind)
				}
			}
		}
		// the registry holds exactly the roots plus the legacy names (per kind)
		legacy := 0
		for _, ty := range page.Items {
			if ty.Origin == domain.OriginLegacy {
				legacy++
				if ty.Status != domain.TypeRetired || ty.Definition != legacyDefinition {
					t.Fatalf("legacy %s must be retired with the review sentence: %+v", ty.ID, ty)
				}
			}
		}
		want := len(ontologyRoots) + legacyRelationLabels(before.types) + legacyEntityLabels(before.types)
		if len(page.Items) != want {
			t.Fatalf("registry = %d (want %d = %d roots + %d legacy)", len(page.Items), want, len(ontologyRoots), want-len(ontologyRoots))
		}
		if v, _, _ := d.meta("schema_version"); v != "5" {
			t.Fatalf("version = %q", v)
		}
		_ = d.Close()
		t.Logf("open %d: %d types in the registry (%d legacy)", i+1, len(page.Items), legacy)
	}
	after, err := graphDigest(ctx, clone)
	if err != nil {
		t.Fatalf("after: %v", err)
	}
	if before.digest != after.digest {
		t.Fatalf("the graph changed across the migration:\nbefore %s\nafter  %s", before.digest, after.digest)
	}
	// the one field the migration writes: every entity's precise type = its root
	d, err := openDriver(clone, 384, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	rows, err := d.queryRows(ctx, "MATCH (e:Entity) WHERE e.ontology_type IS NULL OR e.ontology_type <> e.type RETURN count(e) AS n", nil)
	if err != nil || len(rows) != 1 || asInt64(rows[0]["n"]) != 0 {
		t.Fatalf("ontology_type must be backfilled from the root everywhere: %v %v", rows, err)
	}
	t.Logf("records=%d entities=%d relationships=%d contributions=%d markers=%d digest=%s", before.records, before.entities, before.relationships, before.contributions, before.markers, before.digest[:16])
}

// legacyRelationLabels counts the stored relation labels that are not
// seed keys; legacyEntityLabels the stored entity labels that are not.
func legacyRelationLabels(types map[domain.OntologyKind]map[string]int) int {
	n := 0
	for name := range types[domain.KindRelation] {
		if !seedKey(domain.KindRelation, name) {
			n++
		}
	}
	return n
}

func legacyEntityLabels(types map[domain.OntologyKind]map[string]int) int {
	n := 0
	for name := range types[domain.KindEntity] {
		if !seedKey(domain.KindEntity, name) {
			n++
		}
	}
	return n
}

func seedKey(kind domain.OntologyKind, name string) bool {
	for _, t := range ontologyRoots {
		if t.Kind == kind && t.Key == name {
			return true
		}
	}
	return false
}

// copyDir copies a database directory's files (db + its sidecars) into dst.
func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, e.Name()), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// A database from a NEWER daemon is refused before any write — "10" is
// not allowed to sort below "5"; the intermediate v5 shape (a registry
// keyed by `key`) is detected and recreated with the seed.
func TestOntologyVersionGuardAndIntermediateShape(t *testing.T) {
	requireLadybug(t)
	dir := t.TempDir()
	d, err := Open(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.setMeta("schema_version", "10"); err != nil {
		t.Fatal(err)
	}
	_ = d.Close()
	if _, err := Open(dir, 0); err == nil || !strings.Contains(err.Error(), "newer than this daemon's") {
		t.Fatalf("a newer schema is refused: %v", err)
	}
	// the intermediate shape: OntologyType keyed by `key`, no `id` column —
	// built with the RAW driver (no schema step), version back to 5
	d, err = openDriver(dir, 384, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.setMeta("schema_version", "5"); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{"DROP TABLE TypeProposal", "DROP TABLE OntologyType",
		"CREATE NODE TABLE OntologyType(key STRING PRIMARY KEY, kind STRING, name STRING, definition STRING, aliases STRING[], parent_key STRING, status STRING, origin STRING, decided_by STRING, decided_at TIMESTAMP, revision INT64, created_at TIMESTAMP, updated_at TIMESTAMP)"} {
		if err := d.queryDirect(stmt); err != nil {
			t.Fatal(err)
		}
	}
	_ = d.Close()
	d3, err := Open(dir, 0)
	if err != nil {
		t.Fatalf("open with the intermediate shape: %v", err)
	}
	defer func() { _ = d3.Close() }()
	if ty, _, found, _ := d3.GetOntologyType(context.Background(), "entity:tool"); !found || ty.Definition == "" {
		t.Fatalf("the registry was recreated and seeded: %+v %v", ty, found)
	}
}

type graphSummary struct {
	records, entities, relationships, contributions, markers int
	types                                                    map[domain.OntologyKind]map[string]int
	digest                                                   string
}

// graphDigest opens the database RAW (no schema step, no migration) and
// digests every row's fields in a stable order.
func graphDigest(ctx context.Context, dir string) (graphSummary, error) {
	d, err := openDriver(dir, 384, true)
	if err != nil {
		return graphSummary{}, err
	}
	defer func() { _ = d.Close() }()
	s := graphSummary{types: map[domain.OntologyKind]map[string]int{}}
	var parts []string
	count := func(q string) (int, error) {
		rows, err := d.queryRows(ctx, q, nil)
		if err != nil {
			return 0, err
		}
		return int(asInt64(rows[0]["n"])), nil
	}
	if s.records, err = count("MATCH (m:Memory) RETURN count(m) AS n"); err != nil {
		return s, err
	}
	if s.entities, err = count("MATCH (e:Entity) RETURN count(e) AS n"); err != nil {
		return s, err
	}
	if s.relationships, err = count("MATCH ()-[r:Relates]->() RETURN count(r) AS n"); err != nil {
		return s, err
	}
	if s.contributions, err = count("MATCH (c:Contribution) RETURN count(c) AS n"); err != nil {
		return s, err
	}
	if s.markers, err = count("MATCH (m:AlayaMeta) WHERE m.key STARTS WITH 'distilled:' RETURN count(m) AS n"); err != nil {
		return s, err
	}
	// markers (attempts, dead-letter) and contributions are part of the digest
	mrows, merr := d.queryRows(ctx, "MATCH (m:AlayaMeta) RETURN m.key AS key, m.value AS value ORDER BY m.key", nil)
	if merr != nil {
		return s, merr
	}
	for _, r := range mrows {
		parts = append(parts, "META|"+asString(r["key"])+"|"+asString(r["value"]))
	}
	crows, cerr := d.queryRows(ctx, "MATCH (c:Contribution) RETURN c.id AS id ORDER BY c.id", nil)
	if cerr != nil {
		return s, cerr
	}
	for _, r := range crows {
		parts = append(parts, "C|"+asString(r["id"]))
	}
	rows, err := d.queryRows(ctx, "MATCH (e:Entity) RETURN e.id AS id, e.type AS type, e.name AS name, e.normalized_name AS nn, e.aliases AS al, e.confidence AS c, e.mention_count AS mc ORDER BY e.id", nil)
	if err != nil {
		return s, err
	}
	for _, r := range rows {
		parts = append(parts, "E|"+asString(r["id"])+"|"+asString(r["type"])+"|"+asString(r["name"])+"|"+asString(r["nn"])+"|"+strings.Join(asStrings(r["al"]), ",")+"|"+fmt.Sprint(asFloat(r["c"]))+"|"+fmt.Sprint(asInt64(r["mc"])))
		if s.types[domain.KindEntity] == nil {
			s.types[domain.KindEntity] = map[string]int{}
		}
		s.types[domain.KindEntity][asString(r["type"])]++
	}
	rows, err = d.queryRows(ctx, "MATCH ()-[r:Relates]->() RETURN r.id AS id, r.type AS type, r.confidence AS c ORDER BY r.id", nil)
	if err != nil {
		return s, err
	}
	for _, r := range rows {
		parts = append(parts, "R|"+asString(r["id"])+"|"+asString(r["type"])+"|"+fmt.Sprint(asFloat(r["c"])))
		if s.types[domain.KindRelation] == nil {
			s.types[domain.KindRelation] = map[string]int{}
		}
		s.types[domain.KindRelation][asString(r["type"])]++
	}
	rows, err = d.queryRows(ctx, "MATCH (m:Memory) RETURN m.id AS id, m.kind AS kind, m.content AS content, m.confidence AS c, m.status AS status ORDER BY m.id", nil)
	if err != nil {
		return s, err
	}
	for _, r := range rows {
		parts = append(parts, "M|"+asString(r["id"])+"|"+asString(r["kind"])+"|"+asString(r["content"])+"|"+fmt.Sprint(asFloat(r["c"]))+"|"+asString(r["status"]))
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	s.digest = hex.EncodeToString(sum[:])
	return s, nil
}
