package store

import (
	"database/sql"
	"fmt"
	"sync/atomic"
	"time"
)

// A delegated child (40): a separate execution in the PARENT's session —
// same session row, `parent_id` = the parent's execution, the agent it ran
// under — so one session's Timeline holds the whole run. Stamped with this
// daemon's lifetime: a restart marks an unfinished child `interrupted`
// (SweepOrphans), it is never rerun.

// StartChildExecution records a child about to run, in one statement that
// holds only when the parent is a RUNNING execution of that session.
func (s *Store) StartChildExecution(sessionID, parentExecID, agentName, task string) (string, error) {
	if sessionID == "" || parentExecID == "" || agentName == "" {
		return "", fmt.Errorf("store: child identity is incomplete")
	}
	id := fmt.Sprintf("exec-child-%s-%d-%d", agentName, time.Now().UnixNano(), childSeq.Add(1))
	res, err := s.db.Exec(`INSERT INTO executions (id, session_id, parent_id, agent, task, status, delegation, created_at, daemon_id)
		SELECT ?, session_id, id, ?, ?, 'running', ?, ?, ? FROM executions WHERE id = ? AND session_id = ? AND status = 'running'`,
		id, agentName, task, agentName, now(), daemonIDOrNull(), parentExecID, sessionID)
	if err != nil {
		return "", fmt.Errorf("store: start child execution: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("store: start child execution: rows: %w", err)
	}
	if n != 1 {
		return "", fmt.Errorf("store: the parent %s is not a running execution of session %s", parentExecID, sessionID)
	}
	return id, nil
}

// ChildAnswer is the child's last tool-free answer: the final row it
// wrote ("" when it wrote none).
func (s *Store) ChildAnswer(sessionID, execID string) (string, error) {
	var answer string
	err := s.db.QueryRow(`SELECT content FROM messages
		WHERE session_id = ? AND execution_id = ? AND role = 'assistant' AND (tool_calls IS NULL OR tool_calls = '' OR tool_calls = '[]')
		ORDER BY seq DESC LIMIT 1`, sessionID, execID).Scan(&answer)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("store: child answer: %w", err)
	}
	return answer, nil
}

// ChildExecution is a child's row as the delegation verbs report it.
type ChildExecution struct {
	ID       string
	ParentID string
	Agent    string
	Task     string
	Status   string
	Error    string
}

// ChildExecutions lists a parent's children in creation order.
func (s *Store) ChildExecutions(sessionID, parentExecID string) ([]ChildExecution, error) {
	rows, err := s.db.Query(`SELECT id, COALESCE(parent_id, ''), agent, COALESCE(task, ''), status, COALESCE(error, '')
		FROM executions WHERE session_id = ? AND parent_id = ? ORDER BY created_at, id`, sessionID, parentExecID)
	if err != nil {
		return nil, fmt.Errorf("store: child executions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ChildExecution
	for rows.Next() {
		var c ChildExecution
		if err := rows.Scan(&c.ID, &c.ParentID, &c.Agent, &c.Task, &c.Status, &c.Error); err != nil {
			return nil, fmt.Errorf("store: child executions: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// childSeq keeps two children of one agent started in one nanosecond apart.
var childSeq atomic.Int64

// ChildExecution is one child of a session by id (ok false when the id is
// no child of that session).
func (s *Store) ChildExecution(sessionID, id string) (ChildExecution, bool, error) {
	var c ChildExecution
	err := s.db.QueryRow(`SELECT id, COALESCE(parent_id, ''), agent, COALESCE(task, ''), status, COALESCE(error, '')
		FROM executions WHERE session_id = ? AND id = ? AND parent_id IS NOT NULL`, sessionID, id).
		Scan(&c.ID, &c.ParentID, &c.Agent, &c.Task, &c.Status, &c.Error)
	if err == sql.ErrNoRows {
		return c, false, nil
	}
	if err != nil {
		return c, false, fmt.Errorf("store: child execution: %w", err)
	}
	return c, true, nil
}

// InterruptedDelegation is a child a restart closed (status `interrupted`)
// whose record has no `delegation_completed` naming it — the daemon writes
// that one completion at boot (40b), once.
type InterruptedDelegation struct {
	SessionID, ChildID, ParentID, Agent, Task string
	StartedEventID                            string // the `delegation_started` frame ("" when none was recorded): the completion nests under it
}

// InterruptedDelegations lists them, oldest first.
func (s *Store) InterruptedDelegations() ([]InterruptedDelegation, error) {
	rows, err := s.db.Query(`SELECT e.session_id, e.id, COALESCE(e.parent_id, ''), COALESCE(e.agent, ''), COALESCE(e.task, ''),
		COALESCE((SELECT t.id FROM timeline_events t WHERE t.session_id = e.session_id AND t.kind = 'delegation_started' AND instr(t.payload, e.id) > 0 ORDER BY t.rowid LIMIT 1), '')
		FROM executions e
		WHERE e.status = 'interrupted' AND e.parent_id IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM timeline_events t WHERE t.session_id = e.session_id AND t.kind = 'delegation_completed' AND instr(t.payload, e.id) > 0)
		ORDER BY e.created_at, e.id`)
	if err != nil {
		return nil, fmt.Errorf("store: interrupted delegations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []InterruptedDelegation
	for rows.Next() {
		var d InterruptedDelegation
		if err := rows.Scan(&d.SessionID, &d.ChildID, &d.ParentID, &d.Agent, &d.Task, &d.StartedEventID); err != nil {
			return nil, fmt.Errorf("store: interrupted delegations: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
