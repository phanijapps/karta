package store

import (
	"fmt"
	"log"
)

// DaemonID identifies one daemon process lifetime. Every execution the
// daemon creates is stamped with it, so a restart can tell "running in
// THIS lifetime" from "running when a PREVIOUS daemon died" — the latter
// is an orphan: its process is gone, no terminal status will ever land,
// and leaving it 'running' makes every reader (roster run flag, state
// surface, the UI's live marker) show a dead run as live.
//
// Stamped at Open from the caller (the daemon mints a UUID per start;
// tests pass a fixed value). Empty disables stamping and sweeping.
type DaemonID string

// daemonID is the lifetime stamp for executions created through this
// Store handle. Set once at Open; read on every insert.
var daemonID DaemonID

// SetDaemonID stamps this handle's lifetime and sweeps orphans from any
// previous lifetime. Called once by the daemon after Open, before any
// run starts. Idempotent within a lifetime (the sweep finds nothing).
func SetDaemonID(id DaemonID) {
	daemonID = id
}

// SweepOrphans closes executions still marked running that belong to a
// PREVIOUS daemon lifetime (or to no lifetime — rows that predate the
// stamp). Returns how many were closed. Rows from the current lifetime
// are untouched: they are live.
func (s *Store) SweepOrphans(reason string) (int, error) {
	if daemonID == "" {
		return 0, nil
	}
	res, err := s.db.Exec(`
		UPDATE executions
		   SET status = 'interrupted',
		       error = COALESCE(NULLIF(error, ''), ?),
		       finished_at = COALESCE(finished_at, strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		 WHERE status = 'running'
		   AND COALESCE(daemon_id, '') <> ?`,
		reason, string(daemonID))
	if err != nil {
		return 0, fmt.Errorf("store: sweep orphans: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("store: sweep orphans: rows: %w", err)
	}
	if n > 0 {
		log.Printf("store: closed %d orphaned execution(s) from a previous daemon lifetime", n)
	}
	return int(n), nil
}

// daemonIDOrNull is the stamp bound into execution inserts.
func daemonIDOrNull() any {
	if daemonID == "" {
		return nil
	}
	return string(daemonID)
}
