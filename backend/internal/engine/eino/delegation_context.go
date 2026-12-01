package eino

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/cloudwego/eino/schema"

	"zbot/backend/internal/config"
	"zbot/backend/internal/store"
	"zbot/backend/internal/tools"
)

const readDelegationName = "karta_read_delegation"

func delegationToolName(name string) bool { return strings.HasPrefix(name, "delegate_") }

func hasDelegationView(name string) bool {
	return delegationToolName(name) || name == readDelegationName
}

func (a *Adapter) delegationCap() int {
	if a.opts.ToolResultCap > 0 {
		return min(a.opts.ToolResultCap, config.DefaultToolResultCap)
	}
	return config.DefaultToolResultCap
}

func (a *Adapter) rememberDelegation(id, view string, readable bool) string {
	if id == "" || a.st.SaveDelegationView(id, view, readable) != nil {
		return "error: could not persist the delegation result view"
	}
	return view
}

// replayDelegations projects only copies for the model; immutable durable
// rows continue to carry the audit record. Missing authorization is never
// interpreted as permission to replay a raw delegation result.
func (a *Adapter) replayDelegations(rows []store.Message) error {
	for i := range rows {
		row := &rows[i]
		if row.Role != "tool" {
			continue
		}
		// Every tool result now carries an approved projection written after
		// PostToolUse settled. A row with NO projection is denied or legacy,
		// and an absent projection is never permission to reload raw bytes:
		// it reads as the omission notice. (Rows that predate this change
		// were never redacted, so their omission is a loss of convenience,
		// never a leak — and get_message_by_id refuses them the same way.)
		view, found, err := a.st.DelegationView(row.ID)
		if err != nil {
			return err
		}
		if !found || view == "" {
			if hasDelegationView(row.ToolName) {
				view = "[Historical delegation result omitted; see the Timeline for the original.]"
			} else {
				view = "[Historical result omitted; see the Timeline for the original.]"
			}
		}
		row.Content = view
	}
	return nil
}

func (a *Adapter) needsDelegationReader(in runInput, input []*schema.Message) bool {
	if a.delegationGranted(in) {
		return true // plumbing, even for a pure orchestrator with no work tools
	}
	if in.toolAllow != nil && len(in.toolAllow) == 0 {
		return false
	}
	for _, msg := range input {
		if msg.Role == schema.Tool && delegationToolName(msg.ToolName) {
			return true
		}
	}
	return false
}

type delegationReader struct {
	st *store.Store
	in runInput
}

const delegationReadChunkBytes = 4096

func (delegationReader) Def() tools.Def {
	return tools.Def{Name: readDelegationName, Description: "Read up to 4096 bytes of an authorized delegation result. Limit defaults to 4096 and larger requests are capped. Offset defaults to 0; use next_offset to continue.",
		ParamsJSON: `{"type":"object","properties":{"id":{"type":"string"},"offset":{"type":"integer","minimum":0},"limit":{"type":"integer","minimum":0}},"required":["id"],"additionalProperties":false}`}
}

func (r delegationReader) Exec(_ context.Context, args string) tools.Result {
	var req struct {
		ID     string `json:"id"`
		Offset int    `json:"offset"`
		Limit  int    `json:"limit"`
	}
	if err := json.Unmarshal([]byte(args), &req); err != nil || req.ID == "" || req.Offset < 0 || req.Offset > 1<<31-1 || req.Limit < 0 {
		return tools.Result{Err: errors.New("read delegation: invalid id, offset, or limit")}
	}
	if req.Limit == 0 || req.Limit > delegationReadChunkBytes {
		req.Limit = delegationReadChunkBytes
	}
	chunk, total, err := r.st.ReadDelegationRange(r.in.sessionID, r.in.execID, req.ID, req.Offset, req.Limit)
	if err != nil || req.Offset > total {
		return tools.Result{Err: errors.New("read delegation: result or range unavailable")}
	}
	// Prefer a readable UTF-8 chunk; keep whole runes at normal chunk
	// boundaries. Explicit mid-rune offsets or binary data use base64.
	if req.Offset+len(chunk) < total && len(chunk) > 0 {
		last := len(chunk) - 1
		for last > 0 && !utf8.RuneStart(chunk[last]) {
			last--
		}
		if last > 0 && !utf8.FullRune(chunk[last:]) {
			chunk = chunk[:last]
		}
	}
	text, encoding := string(chunk), "utf-8"
	if !utf8.Valid(chunk) {
		text, encoding = base64.StdEncoding.EncodeToString(chunk), "base64"
	}
	next := req.Offset + len(chunk)
	out, err := json.Marshal(struct {
		Text       string `json:"text"`
		Encoding   string `json:"encoding"`
		NextOffset int    `json:"next_offset"`
		EOF        bool   `json:"eof"`
	}{text, encoding, next, next >= total})
	return tools.Result{Output: string(out), Err: err}
}
