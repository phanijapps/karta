package einohand

// The delegation verbs on the seam (40a): each is a capability like any
// other — hooks run under its inner name, an agent's `tools` allowlist
// may exclude it, the rows and frames carry it.

import (
	"context"
	"encoding/json"
	"strings"
	"time"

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
