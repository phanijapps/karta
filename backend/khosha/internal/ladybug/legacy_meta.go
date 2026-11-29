// The v2 → v3 schema migration of rename-chitta-khosha (D-K4): the
// meta table's rename, run BEFORE anything reads meta (see initSchema).
package ladybug

import (
	"context"
	"strings"

	"zbot/backend/internal/domain"
)

// legacyTable is the meta table's name before the rename
// (rename-chitta-khosha D-K4).
const legacyTable = "ChittaMeta"

// legacyMeta reads every row of the pre-rename meta table; nil (and no
// error) when the table does not exist — a fresh database or one
// already at v3.
func (d *Driver) legacyMeta() (legacyRows, error) {
	rows, err := d.queryRows(context.Background(),
		"MATCH (m:"+legacyTable+") RETURN m.key AS k, m.value AS v", nil) // ctx-ok: F-17 schema migration at open
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			return nil, nil // absent: a fresh database, or one already at v3
		}
		return nil, domain.NewKhoshaError(domain.ErrUnavailable, "read legacy meta: %v", err)
	}
	if rows == nil {
		rows = legacyRows{} // present but EMPTY is still present (G2 P2-1): it must be renamed, not orphaned
	}
	return rows, nil
}

type legacyRows = []map[string]any

// renameLegacyMeta is the v2 → v3 migration: one ALTER TABLE … RENAME
// (atomic; verified on the real driver — the engine cannot alter a
// column's type but renames tables). Records, entities, relationships
// and the distilled:* markers are not touched. Only when KhoshaMeta
// already exists too (a state released code cannot produce) does the
// copy-and-drop fallback run; any other failure fails the open (a false
// match cannot drop anything: the fallback's MERGE fails first when the
// target is absent).
func (d *Driver) renameLegacyMeta(ctx context.Context, legacy legacyRows) error {
	if err := d.queryDirect("ALTER TABLE " + legacyTable + " RENAME TO KhoshaMeta"); err == nil {
		return nil
	} else if !strings.Contains(err.Error(), "Table KhoshaMeta already exists") { // the engine's exact words when the target is there too; anything else is a real failure
		return domain.NewKhoshaError(domain.ErrUnavailable, "rename legacy meta: %v", err)
	}
	return d.carryLegacyMeta(ctx, legacy)
}

// carryLegacyMeta is the fallback: every legacy row lands in KhoshaMeta
// (an existing key is kept), then the legacy table is dropped.
func (d *Driver) carryLegacyMeta(ctx context.Context, legacy legacyRows) error {
	for _, row := range legacy {
		key, val := asString(row["k"]), asString(row["v"])
		if key == "" {
			continue
		}
		if err := d.exec(ctx,
			"MERGE (m:KhoshaMeta {key: $k}) ON CREATE SET m.value = $v",
			map[string]any{"k": key, "v": val}); err != nil {
			return domain.NewKhoshaError(domain.ErrUnavailable, "carry meta %q: %v", key, err)
		}
	}
	if err := d.queryDirect("DROP TABLE " + legacyTable); err != nil {
		return domain.NewKhoshaError(domain.ErrUnavailable, "drop legacy meta: %v", err)
	}
	return nil
}
