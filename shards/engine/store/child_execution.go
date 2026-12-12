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
