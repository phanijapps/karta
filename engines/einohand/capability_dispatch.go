package einohand

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"zbot/zh/domain"
)

// The verb table (plan.md §4) and einohand's own tool seam (design D5). A
// verb resolves to an INNER capability name and executes with THAT name, so
// PreToolUse/PostToolUse matchers, the allowlist, the local-only rule and
// the durable rows all see the capability, never the wire word "bash".

// builtin names are never offered under einohand (the owner's decision:
// the model runs `date`).
var builtins = map[string]bool{"clock.now": true, "echo": true}

// positional mappers: verb → (inner name, how the words become arguments).
// Everything else takes `--json` and passes the object through unchanged.
type verbSpec struct {
	inner  string
	mapArg func(args []string) (map[string]any, error)
}

func positional(field string) func([]string) (map[string]any, error) {
	return func(args []string) (map[string]any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("%w: exactly one argument", ErrInvalidInput)
		}
		return map[string]any{field: args[0]}, nil
	}
}

func noArgs([]string) (map[string]any, error) { return map[string]any{}, nil }

var verbTable = map[string]verbSpec{
	"memory recall":           {"memory_recall", positional("query")},
	"memory history":          {"memory_history", noArgs},
	"knowledge about":         {"knowledge_about", positional("target")},
	"knowledge find-entities": {"knowledge_find_entities", positional("prefix")},
	"knowledge schema":        {"knowledge_schema", noArgs},
}

// jsonOnly verbs: a JSON object is required; the words are ignored.
var jsonOnly = map[string]string{
	"memory remember": "memory_remember", "memory revise": "memory_revise", "knowledge connect": "knowledge_connect",
}

// laterVerbs name the grammar whose capability lands in a later change
// (plan.md §10): known, refused with the change that brings them.
var laterVerbs = map[string]string{
	"skill": "20", "mcp": "20", "ward": "20",
	"context":  "21",
	"delegate": "22", "session": "22", "post": "22", "repost": "22", "read-feed": "22", "grant-follow": "22", "pin": "22", "close": "22", "plan": "22",
}

// inventory is what this run may execute: the provider's tools through the
// agent allowlist (nil = all; non-nil empty = none), never the builtins,
// and never a shared-memory write under local-only.
func inventory(tools []domain.Tool, allow []string, localOnly bool) []domain.Tool {
	allowSet := map[string]bool{}
	for _, n := range allow {
		allowSet[n] = true
	}
	var out []domain.Tool
	for _, t := range tools {
		n := t.Def().Name
		if builtins[n] || (localOnly && domain.SharedMemoryWriteTool(n)) {
			continue
		}
		if allow != nil && !allowSet[n] {
			continue
		}
		out = append(out, t)
	}
	return out
}

// helpText lists the verbs this run may actually use, from the live
// inventory (plan.md §4: discovery is the tool description plus this).
func helpText(inv []domain.Tool) string {
	have := map[string]bool{}
	for _, t := range inv {
		have[t.Def().Name] = true
	}
	var lines []string
	for verb, spec := range verbTable {
		if have[spec.inner] {
			lines = append(lines, "karta "+verb+" …")
		}
	}
	for verb, inner := range jsonOnly {
		if have[inner] {
			lines = append(lines, "karta "+verb+" --json {…}")
		}
	}
	sort.Strings(lines)
	head := []string{"Karta capabilities are commands whose first word is karta. This run may use:"}
	if len(lines) == 0 {
		head = append(head, "  (no Karta verbs are offered to this run)")
	}
	return strings.Join(append(head, lines...), "\n")
}

// toolResult is one verb's outcome: what the model reads and what the
// durable row and the tool_call event carry.
type toolResult struct {
	inner  string
	output string
	err    string
}

// dispatch resolves one mediated command and executes it on the seam.
// Invalid input is refused before anything resolves; a verb for a
// capability the run lacks is the typed not-offered refusal.
func (e *Engine) dispatch(ctx context.Context, rc runScope, inv []domain.Tool, hooks domain.HookRunner, cmd Command) toolResult {
	started := time.Now()
	if cmd.Verb == "help" {
		return e.finishCall(ctx, rc, started, "karta_help", helpText(inv), "")
	}
	if spec, ok := verbTable[cmd.Verb]; ok {
		if cmd.JSON != "" {
			return e.runInner(ctx, rc, inv, hooks, spec.inner, json.RawMessage(cmd.JSON), started)
		}
		args, err := spec.mapArg(cmd.Args)
		if err != nil {
			return e.finishCall(ctx, rc, started, "bash", "", err.Error())
		}
		return e.runInner(ctx, rc, inv, hooks, spec.inner, mustJSON(args), started)
	}
	if inner, ok := jsonOnly[cmd.Verb]; ok {
		if cmd.JSON == "" {
			return e.finishCall(ctx, rc, started, "bash", "", fmt.Errorf("%w: %s takes --json {…}", ErrInvalidInput, cmd.Verb).Error())
		}
		return e.runInner(ctx, rc, inv, hooks, inner, json.RawMessage(cmd.JSON), started)
	}
	if change, ok := laterVerbs[strings.Fields(cmd.Verb)[0]]; ok {
		return e.finishCall(ctx, rc, started, "bash", refusal(CodeNotAvailable, fmt.Sprintf("`karta %s` arrives in change %s", cmd.Verb, change)), "")
	}
	return e.finishCall(ctx, rc, started, "bash", refusal(CodeNotAvailable, fmt.Sprintf("`karta %s` is not a Karta command; run `karta help`", cmd.Verb)), "")
}

// runInner executes one inner capability through the seam: hooks under the
// inner name, the live inventory as the allowlist, the typed result.
func (e *Engine) runInner(ctx context.Context, rc runScope, inv []domain.Tool, hooks domain.HookRunner, inner string, args json.RawMessage, started time.Time) toolResult {
	var tool domain.Tool
	for _, t := range inv {
		if t.Def().Name == inner {
			tool = t
			break
		}
	}
	if tool == nil {
		return e.finishCall(ctx, rc, started, "bash", refusal(CodeNotOffered, fmt.Sprintf("`%s` is not offered to this run; run `karta help`", inner)), "")
	}
	hookEvent := domain.HookEvent{Event: domain.HookPreToolUse, SessionID: rc.sessionID, ToolName: inner, ToolInput: toolInput(args)}
	if hooks != nil {
		if d, err := hooks.Run(ctx, hookEvent); err != nil {
			return e.finishCall(ctx, rc, started, inner, "", "hook: "+err.Error())
		} else if d.Action == domain.HookBlock {
			e.emitHookDecision(ctx, rc, hookEvent, d)
			return e.finishCall(ctx, rc, started, inner, refusal(CodeDenied, "blocked by a pre-tool hook"+reasonSuffix(d.Reason)), "")
		}
	}
	res := tool.Exec(ctx, string(args))
	if res.Err != nil {
		return e.finishCall(ctx, rc, started, inner, "", res.Err.Error())
	}
	if hooks != nil {
		if d, err := hooks.Run(ctx, domain.HookEvent{Event: domain.HookPostToolUse, SessionID: rc.sessionID, ToolName: inner, ToolInput: toolInput(args), Payload: map[string]any{"output": boundOutput(res.Output)}}); err == nil {
			e.emitHookDecision(ctx, rc, domain.HookEvent{Event: domain.HookPostToolUse, ToolName: inner}, d)
			if d.Action == domain.HookBlock {
				return e.finishCall(ctx, rc, started, inner, refusal(CodeDenied, "suppressed by a post-tool hook"+reasonSuffix(d.Reason)), "")
			}
		}
	}
	return e.finishCall(ctx, rc, started, inner, res.Output, "")
}

// finishCall records and publishes one tool attempt under the inner name
// (or "bash" for a refusal before any capability resolved), then returns
// what the model will read: a refusal it can act on, or the tool's output.
func (e *Engine) finishCall(ctx context.Context, rc runScope, started time.Time, inner, output, errText string) toolResult {
	if errText != "" {
		code := CodeToolFailed
		if inner == "bash" {
			code = codeFor(errText)
		}
		if output == "" {
			output = refusal(code, boundOutput(errText))
		}
	}
	e.emitToolCall(ctx, rc, inner, output, errText, started)
	return toolResult{inner: inner, output: output, err: errText}
}

func codeFor(errText string) string {
	switch {
	case strings.Contains(errText, ErrNotOffered.Error()):
		return CodeNotOffered
	case strings.Contains(errText, ErrNotAvailable.Error()):
		return CodeNotAvailable
	default:
		return CodeInvalidInput
	}
}

func reasonSuffix(reason string) string {
	if reason == "" {
		return ""
	}
	return " — " + reason
}

func toolInput(args json.RawMessage) map[string]any {
	var m map[string]any
	if err := json.Unmarshal(args, &m); err != nil {
		return map[string]any{}
	}
	return m
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
