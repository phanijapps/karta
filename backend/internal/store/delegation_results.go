package store

import (
	"database/sql"
	"errors"
	"fmt"
)

const delegationResultSQL = `
CREATE TABLE IF NOT EXISTS delegation_result_views (
    message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
    view TEXT NOT NULL,
    readable INTEGER NOT NULL CHECK (readable IN (0, 1))
);`

// SaveDelegationView records the model projection only after PostToolUse.
// An absent row never authorizes a read of the underlying result.
func (s *Store) SaveDelegationView(id, view string, readable bool) error {
	return saveDelegationView(s.db, id, view, readable)
}

// SaveDelegationHandoff commits the approved model projection and its Timeline
// receipt together, so neither is visible on its own after a failed write.
func (s *Store) SaveDelegationHandoff(id, view string, readable bool, completion Event) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("store: begin delegation handoff: %w", err)
	}
	defer func() {
		_ = tx.Rollback() //nolint:errcheck // preserve the first error; ErrTxDone after commit is expected
	}()
	if err := saveDelegationView(tx, id, view, readable); err != nil {
		return err
	}
	if err := appendEvent(tx, completion); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit delegation handoff: %w", err)
	}
	return nil
}

func saveDelegationView(db timelineInserter, id, view string, readable bool) error {
	if _, err := db.Exec(`INSERT INTO delegation_result_views (message_id, view, readable) VALUES (?, ?, ?)`, id, view, readable); err != nil {
		return fmt.Errorf("store: save delegation view: %w", err)
	}
	return nil
}

// DelegationView fetches only the bounded model view for one occurrence.
func (s *Store) DelegationView(id string) (view string, found bool, err error) {
	err = s.db.QueryRow(`SELECT view FROM delegation_result_views WHERE message_id = ?`, id).Scan(&view)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store: delegation view: %w", err)
	}
	return view, true, nil
}

// ReadDelegationRange returns raw bytes only for an authorized tool-result
// occurrence in the caller's session and execution. The engine caps limit.
func (s *Store) ReadDelegationRange(sessionID, executionID, id string, offset, limit int) ([]byte, int, error) {
	var chunk []byte
	var size int
	err := s.db.QueryRow(`SELECT substr(CAST(m.content AS BLOB), ?, ?), length(CAST(m.content AS BLOB))
		FROM messages m JOIN delegation_result_views v ON v.message_id = m.id
		WHERE m.id = ? AND m.session_id = ? AND m.execution_id = ? AND m.role = 'tool' AND v.readable = 1`,
		offset+1, limit, id, sessionID, executionID).Scan(&chunk, &size)
	if err != nil {
		return nil, 0, fmt.Errorf("store: read delegation range: %w", err)
	}
	return chunk, size, nil
}
