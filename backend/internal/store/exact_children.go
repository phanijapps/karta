package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

const descendantCTE = `WITH RECURSIVE descendants(id) AS (
 SELECT e.id FROM executions e WHERE e.session_id=? AND e.parent_id=? AND NOT EXISTS(SELECT 1 FROM retired_session_children_v1 r WHERE r.session_id=e.session_id AND r.execution_id=e.id)
 UNION SELECT e.id FROM executions e JOIN descendants d ON e.parent_id=d.id WHERE e.session_id=? AND NOT EXISTS(SELECT 1 FROM retired_session_children_v1 r WHERE r.session_id=e.session_id AND r.execution_id=e.id)
 ) `

// firstChildToolSequences bounds and structurally inspects child tool history. It
// returns only an ordinal, never a child transcript or feed body.
func firstChildToolSequences(ctx context.Context, tx *sql.Tx, sessionID, rootID string, maxRows, maxBytes int) (feed, mcp int64, needsScan bool, err error) {
	var executionCount, rootExists int
	if err := tx.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM (SELECT 1 FROM executions e WHERE e.session_id=? AND NOT EXISTS(SELECT 1 FROM retired_session_children_v1 r WHERE r.session_id=e.session_id AND r.execution_id=e.id) LIMIT ?)), EXISTS(SELECT 1 FROM executions e WHERE e.session_id=? AND e.id=? AND e.parent_id IS NULL AND e.delegation='root' AND NOT EXISTS(SELECT 1 FROM retired_session_children_v1 r WHERE r.session_id=e.session_id AND r.execution_id=e.id))`, sessionID, maxRows+1, sessionID, rootID).Scan(&executionCount, &rootExists); err != nil {
		return 0, 0, false, err
	}
	if executionCount > maxRows {
		return 0, 0, false, fmt.Errorf("research execution history exceeds the safe reconstruction limit")
	}
	if rootExists != 1 {
		return 0, 0, false, fmt.Errorf("research execution ancestry is incomplete; review the saved work before continuing")
	}
	if executionCount == 1 {
		needs, err := hasRetainedChildArtifacts(ctx, tx, sessionID, rootID)
		if err != nil {
			return 0, 0, false, err
		}
		if !needs {
			return 0, 0, false, nil
		}
	}
	var rootCount, detached int
	err = tx.QueryRowContext(ctx, `WITH RECURSIVE tree(id) AS (
 SELECT id FROM executions WHERE session_id=? AND id=? AND parent_id IS NULL AND delegation='root'
 UNION SELECT e.id FROM executions e JOIN tree t ON e.parent_id=t.id WHERE e.session_id=? AND NOT EXISTS(SELECT 1 FROM retired_session_children_v1 r WHERE r.session_id=e.session_id AND r.execution_id=e.id)
 ) SELECT (SELECT COUNT(*) FROM tree WHERE id=?), (SELECT COUNT(*) FROM executions e WHERE e.session_id=? AND NOT EXISTS(SELECT 1 FROM retired_session_children_v1 r WHERE r.session_id=e.session_id AND r.execution_id=e.id) AND e.id NOT IN (SELECT id FROM tree))`, sessionID, rootID, sessionID, rootID, sessionID).Scan(&rootCount, &detached)
	if err != nil {
		return 0, 0, false, err
	}
	if rootCount != 1 || detached != 0 {
		return 0, 0, false, fmt.Errorf("research execution ancestry is incomplete; review the saved work before continuing")
	}
	args := []any{sessionID, rootID, sessionID, sessionID, maxRows + 1}
	var count, bytes int64
	err = tx.QueryRowContext(ctx, descendantCTE+`SELECT COUNT(*),COALESCE(SUM(n),0) FROM (
 SELECT length(CAST(COALESCE(m.tool_calls,'') AS BLOB)) AS n FROM messages m JOIN descendants d ON d.id=m.execution_id
 WHERE m.session_id=? LIMIT ?)`, args...).Scan(&count, &bytes)
	if err != nil {
		return 0, 0, false, err
	}
	if count > int64(maxRows) || bytes > int64(maxBytes) {
		return 0, 0, false, fmt.Errorf("research child history exceeds the safe reconstruction limit")
	}
	rows, err := tx.QueryContext(ctx, descendantCTE+`SELECT m.seq,m.role,CASE WHEN m.role='tool' THEN m.tool_name ELSE '' END,COALESCE(m.tool_calls,'')
 FROM messages m JOIN descendants d ON d.id=m.execution_id WHERE m.session_id=?
 AND ((m.role='tool' AND (m.tool_name='karta_read_feed' OR m.tool_name LIKE 'mcp\_%' ESCAPE '\')) OR (m.role='assistant' AND COALESCE(m.tool_calls,'')!='')) ORDER BY m.seq`, sessionID, rootID, sessionID, sessionID)
	if err != nil {
		return 0, 0, false, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var seq int64
		var role, name, raw string
		if err := rows.Scan(&seq, &role, &name, &raw); err != nil {
			return 0, 0, false, err
		}
		if seq <= 0 {
			return 0, 0, false, fmt.Errorf("research child history has an invalid sequence")
		}
		if role == "tool" {
			if name == "karta_read_feed" && feed == 0 {
				feed = seq
			}
			if strings.HasPrefix(name, "mcp_") && mcp == 0 {
				mcp = seq
			}
			continue
		}
		var calls []struct {
			Function *struct {
				Name string `json:"name"`
			} `json:"function"`
		}
		if err := json.Unmarshal([]byte(raw), &calls); err != nil || calls == nil {
			return 0, 0, false, fmt.Errorf("research child tool history is malformed")
		}
		for _, call := range calls {
			if call.Function == nil || call.Function.Name == "" {
				return 0, 0, false, fmt.Errorf("research child tool history is ambiguous")
			}
			if call.Function.Name == "karta_read_feed" && feed == 0 {
				feed = seq
			}
			if strings.HasPrefix(call.Function.Name, "mcp_") && mcp == 0 {
				mcp = seq
			}
		}
	}
	return feed, mcp, true, rows.Err()
}
