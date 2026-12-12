package einohand

// The delegation verbs on the seam (40a): each is a capability like any
// other — hooks run under its inner name, an agent's `tools` allowlist
// may exclude it, the rows and frames carry it.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"zbot/zh/domain"
)

type delegateRunTool struct{ d *delegator }

func (*delegateRunTool) Name() string { return DelegationRunName }

func (*delegateRunTool) Def() domain.Def {
	return domain.Def{Name: DelegationRunName,
		Description: "Start a specialist agent on a self-contained task — a child run in this session with its own context; returns its id (`karta delegate wait ID` returns its answer)",
		ParamsJSON:  `{"type":"object","properties":{"agent":{"type":"string"},"task":{"type":"string"}},"required":["agent","task"]}`}
}

func (t *delegateRunTool) Exec(ctx context.Context, argsJSON string) domain.Result {
	var a struct {
		Agent string `json:"agent"`
		Task  string `json:"task"`
	}
	if json.Unmarshal([]byte(argsJSON), &a) != nil {
		return refusalText(CodeInvalidInput, "`karta delegate run --agent NAME -- TASK` takes an agent and a task")
	}
	return t.d.start(ctx, a.Agent, a.Task, callIDFrom(ctx))
}

type delegateWaitTool struct{ d *delegator }

func (*delegateWaitTool) Name() string { return DelegationWaitName }

func (*delegateWaitTool) Def() domain.Def {
	return domain.Def{Name: DelegationWaitName, Description: "Wait for a child this run started and return its answer (`karta delegate wait ID [--timeout SECONDS]`)",
		ParamsJSON: `{"type":"object","properties":{"id":{"type":"string"},"timeout_seconds":{"type":"integer"}},"required":["id"]}`}
}

func (t *delegateWaitTool) Exec(ctx context.Context, argsJSON string) domain.Result {
	var a struct {
		ID            string `json:"id"`
		TimeoutSecond int    `json:"timeout_seconds"`
	}
	if json.Unmarshal([]byte(argsJSON), &a) != nil || strings.TrimSpace(a.ID) == "" {
		return refusalText(CodeInvalidInput, "`karta delegate wait ID [--timeout SECONDS]` takes the child's id")
	}
	secs := a.TimeoutSecond
	if secs <= 0 {
		secs = waitDefaultSecs
	}
	if secs > waitMaxSecs {
		secs = waitMaxSecs
	}
	return t.d.wait(ctx, strings.TrimSpace(a.ID), time.Duration(secs)*time.Second)
}

type delegateStatusTool struct{ d *delegator }

func (*delegateStatusTool) Name() string { return DelegationStatusName }

func (*delegateStatusTool) Def() domain.Def {
	return domain.Def{Name: DelegationStatusName, Description: "A child's state: running (its step) or how it ended",
		ParamsJSON: `{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`}
}

func (t *delegateStatusTool) Exec(_ context.Context, argsJSON string) domain.Result {
	var a struct {
		ID string `json:"id"`
	}
	if json.Unmarshal([]byte(argsJSON), &a) != nil || strings.TrimSpace(a.ID) == "" {
		return refusalText(CodeInvalidInput, "`karta delegate status ID` takes the child's id")
	}
	return t.d.status(strings.TrimSpace(a.ID))
}

type delegateCancelTool struct{ d *delegator }

func (*delegateCancelTool) Name() string { return DelegationCancelName }

func (*delegateCancelTool) Def() domain.Def {
	return domain.Def{Name: DelegationCancelName, Description: "End a child this run started (idempotent)",
		ParamsJSON: `{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`}
}

func (t *delegateCancelTool) Exec(ctx context.Context, argsJSON string) domain.Result {
	var a struct {
		ID string `json:"id"`
	}
	if json.Unmarshal([]byte(argsJSON), &a) != nil || strings.TrimSpace(a.ID) == "" {
		return refusalText(CodeInvalidInput, "`karta delegate cancel ID` takes the child's id")
	}
	return t.d.cancel(ctx, strings.TrimSpace(a.ID))
}

// withCallID lets the delegation name the tool call that started a child
// ("" from a script's bridged call).
func withCallID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, delegationCallKey{}, id)
}

func callIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(delegationCallKey{}).(string)
	return id
}

type delegationCallKey struct{}

// readPageSize is one page of a child's answer (`karta delegate read`).
var readPageSize = 4 << 10

// read pages a child's answer: this run's child, or a child of this
// session an earlier run started — never one of another session. A page
// ends on a character boundary and says where the next begins.
func (d *delegator) read(id string, offset int) domain.Result {
	sessionID := d.parent.sessionID
	if c, ok := d.own(id); ok && c.getState() == "running" {
		return c.progress("still running — its answer lands when it completes")
	}
	child, ok, err := d.e.deps.Store.ChildExecution(sessionID, id)
	if err != nil {
		return refusalText(CodeToolFailed, "the child could not be read: "+boundTo(err.Error(), 512))
	}
	if !ok {
		return refusalText(CodeInvalidInput, fmt.Sprintf("no child %q in this session — `karta delegate run --agent NAME -- TASK` starts one", id))
	}
	if child.Status == "running" {
		return domain.Result{Output: fmt.Sprintf("%s %s: running (another run of this session started it) — its answer lands when it completes", id, child.Agent)}
	}
	if child.Status != "completed" {
		return domain.Result{Output: fmt.Sprintf("%s %s %s%s — no answer to read", id, child.Agent, child.Status, reasonSuffix(child.Error))}
	}
	answer, err := d.e.deps.Store.ChildAnswer(sessionID, id)
	if err != nil {
		return refusalText(CodeToolFailed, "the child's answer could not be read: "+boundTo(err.Error(), 512))
	}
	return pagedAnswer(id, answer, offset)
}

// pagedAnswer is one page of an answer under a header that names the
// bytes and the next page.
func pagedAnswer(id, answer string, offset int) domain.Result {
	if offset < 0 {
		offset = 0
	}
	if backed := runeStart(answer, offset); offset-backed < utf8.UTFMax { // an offset the model picks may land inside a character: back up to its start — but never across a run of bytes no character starts on (that would point back at the same page forever)
		offset = backed
	}
	total := len(answer)
	if total == 0 {
		return domain.Result{Output: fmt.Sprintf("[delegate read %s bytes 0–0 of 0] (the agent wrote no final answer)", id)}
	}
	if offset >= total {
		return domain.Result{Output: fmt.Sprintf("[delegate read %s bytes %d–%d of %d] (the end — nothing more to read)", id, total, total, total)}
	}
	end := runeStart(answer, min(offset+readPageSize, total))
	if end <= offset { // never a page that loops back on itself (a run of continuation bytes): the raw cut then
		end = min(offset+readPageSize, total)
	}
	header := fmt.Sprintf("[delegate read %s bytes %d–%d of %d]", id, offset, end, total)
	if end < total {
		header += fmt.Sprintf(" (next: karta delegate read %s --offset %d)", id, end)
	} else {
		header += " (the end of the answer)"
	}
	return domain.Result{Output: header + "\n" + answer[offset:end]}
}

// answerHead is what `wait` returns of a long answer: its first bytes on
// a character boundary, and where to read on.
func answerHead(id, answer string) string {
	if len(answer) <= maxChildAnswer {
		return answer
	}
	head := answer[:runeStart(answer, maxChildAnswer)]
	return fmt.Sprintf("%s\n\n[the first %d of %d bytes — `karta delegate read %s --offset %d` for the rest]", head, len(head), len(answer), id, len(head))
}

type delegateReadTool struct{ d *delegator }

func (*delegateReadTool) Name() string { return DelegationReadName }

func (*delegateReadTool) Def() domain.Def {
	return domain.Def{Name: DelegationReadName, Description: "Read a child's answer in pages (`karta delegate read ID [--offset BYTES]`)",
		ParamsJSON: `{"type":"object","properties":{"id":{"type":"string"},"offset":{"type":"integer"}},"required":["id"]}`}
}

func (t *delegateReadTool) Exec(_ context.Context, argsJSON string) domain.Result {
	var a struct {
		ID     string `json:"id"`
		Offset int    `json:"offset"`
	}
	if json.Unmarshal([]byte(argsJSON), &a) != nil || strings.TrimSpace(a.ID) == "" {
		return refusalText(CodeInvalidInput, "`karta delegate read ID [--offset BYTES]` takes the child's id")
	}
	return t.d.read(strings.TrimSpace(a.ID), a.Offset)
}
