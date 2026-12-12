package einohand

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"zbot/shard/engine/modelrouting"
	"zbot/zh/domain"
)

// The verb table (plan.md §4) and einohand's own tool seam (design D5). A
// verb resolves to an INNER capability name and executes with THAT name, so
// PreToolUse/PostToolUse matchers, the allowlist, the local-only rule and
// the durable rows all see the capability, never the wire word "bash".

// builtin names are never offered under einohand (the owner's decision:
// the model runs `date`); the `karta_` prefix is the first engine's
// reserved namespace and never enters this inventory.
var builtins = map[string]bool{"clock.now": true, "echo": true}

const reservedToolPrefix = "karta_"

// hookReview caps what a post-tool hook reads of a result (the first
// engine: 4 KiB).
const hookReviewBytes = 4 << 10

// positional mappers: verb → (inner name, how the words become arguments).
// Everything else takes `--json` and passes the object through unchanged.
type verbSpec struct {
	inner  string
	mapArg func(args []string) (map[string]any, error)
	// usage is the positional word a help text states ("QUERY"); empty =
	// no arguments.
	usage string
	// mergeField lets a verb take one positional word AND --json: the word
	// is merged into the object under this key (`ward write PATH --json
	// {"content":…}` → {"path":PATH,"content":…}); "" = --json takes no words.
	mergeField string
}

func positional(field, usage string) func([]string) (map[string]any, error) {
	return func(args []string) (map[string]any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("%w: exactly one argument", ErrInvalidInput)
		}
		return map[string]any{field: args[0]}, nil
	}
}

// noArgs refuses words: a verb whose help says "none" means it.
func noArgs(args []string) (map[string]any, error) {
	if len(args) != 0 {
		return nil, fmt.Errorf("%w: takes no arguments", ErrInvalidInput)
	}
	return map[string]any{}, nil
}

var verbTable = map[string]verbSpec{
	"memory recall":           {"memory_recall", positional("query", "QUERY"), "QUERY", ""},
	"memory history":          {"memory_history", noArgs, "", ""},
	"knowledge about":         {"knowledge_about", positional("target", "TARGET"), "TARGET", ""},
	"knowledge find-entities": {"knowledge_find_entities", positional("prefix", "PREFIX"), "PREFIX", ""},
	"knowledge schema":        {"knowledge_schema", noArgs, "", ""},
	"ward list":               {"wards", noArgs, "", ""},
	"ward ls":                 {"ward_list", positional("path", "PATH"), "PATH", ""},
	"ward use":                {"ward_use", positional("name", "NAME"), "NAME", ""},
	"ward create":             {"ward_create", positional("name", "NAME"), "NAME", "name"},
	"ward read":               {"read", positional("path", "PATH"), "PATH", ""},
	"ward write":              {"write", positional("path", "PATH"), "PATH", "path"},
	"skill list":              {SkillListName, noArgs, "", ""},
	"skill search":            {SkillSearchName, positional("query", "QUERY"), "QUERY", ""},
}

// ShellInner is the inner capability a plain command runs as (20): the
// product's ward shell, dispatched like any verb — hooks under that name,
// the row and the frame carrying it.
const ShellInner = "shell"

// dynamicVerbs resolve their inner capability from the words: `mcp call
// SERVER TOOL` → the typed MCP tool mcp_<server>_<tool> when the run offers
// it (the daemon's live executor, 20).
var dynamicVerbs = map[string]func(cmd Command, inv []domain.Tool) (inner string, args json.RawMessage, err error){
	"mcp call": func(cmd Command, inv []domain.Tool) (string, json.RawMessage, error) {
		if len(cmd.Args) != 2 {
			return "", nil, fmt.Errorf("%w: `karta mcp call SERVER TOOL` takes exactly the server and the tool", ErrInvalidInput)
		}
		inner := "mcp_" + cmd.Args[0] + "_" + cmd.Args[1]
		if !offered(inv, inner) {
			return "", nil, fmt.Errorf("%w: `%s` is not offered to this run; run `karta help` or `karta mcp tools %s`", errNotOffered, inner, cmd.Args[0])
		}
		payload := json.RawMessage(cmd.JSON)
		if len(payload) == 0 {
			payload = json.RawMessage("{}")
		}
		return inner, payload, nil
	},
}

// errNotOffered marks a dynamic verb's not-offered refusal (its code).
var errNotOffered = errors.New("not offered")

func offered(inv []domain.Tool, inner string) bool {
	for _, t := range inv {
		if t.Def().Name == inner {
			return true
		}
	}
	return false
}

// mcpToolsText lists a server's tools the run may use: the tool name
// without its prefix, and the description's first sentence — help's shape.
func mcpToolsText(inv []domain.Tool, server string) string {
	prefix := "mcp_" + server + "_"
	var lines []string
	for _, t := range inv {
		name := t.Def().Name
		if strings.HasPrefix(name, prefix) {
			lines = append(lines, "karta mcp call "+server+" "+strings.TrimPrefix(name, prefix)+" — "+summary(t.Def().Description))
		}
	}
	sort.Strings(lines)
	head := []string{"Tools the " + server + " MCP server offers this run:"}
	if len(lines) == 0 {
		head = append(head, "  (none — the server is not configured, or not offered to this run)")
	}
	return strings.Join(append(head, lines...), "\n")
}

// jsonOnly verbs: a JSON object is required; the words are ignored.
var jsonOnly = map[string]string{
	"memory remember": "memory_remember", "memory revise": "memory_revise", "knowledge connect": "knowledge_connect",
}

// laterVerbs are the families this build does not offer (the context view
// and threads): known words, refused in the present tense — never a
// change number (20).
var laterVerbs = map[string]bool{
	"skill": true, "context": true, "plan": true, "goal": true, "status": true,
	"session": true, "post": true, "repost": true, "read-feed": true, "grant-follow": true, "pin": true, "close": true,
}

// delegateVerbs are the delegation family (40): the words become the
// verbs' arguments on the seam; the inner name is the verb with an
// underscore. The verbs are capabilities — hooks see them, an agent's
// allowlist may exclude them — offered only to a run with a delegator.
var delegateVerbs = map[string]func(cmd Command) (map[string]any, error){
	"delegate run": func(cmd Command) (map[string]any, error) {
		if cmd.JSON != "" {
			return nil, fmt.Errorf("%w: `karta delegate run` takes no --json — the task goes after `--`", ErrInvalidInput)
		}
		if len(cmd.Args) != 2 || cmd.Args[0] != "--agent" {
			return nil, fmt.Errorf("%w: `karta delegate run --agent NAME -- TASK` takes --agent NAME, then the task after `--`", ErrInvalidInput)
		}
		if strings.TrimSpace(cmd.Task) == "" {
			return nil, fmt.Errorf("%w: `karta delegate run --agent NAME -- TASK` takes the task after `--`", ErrInvalidInput)
		}
		return map[string]any{"agent": cmd.Args[1], "task": strings.TrimSpace(cmd.Task)}, nil
	},
	"delegate wait": func(cmd Command) (map[string]any, error) {
		args := map[string]any{}
		if cmd.JSON != "" || cmd.Task != "" {
			return nil, fmt.Errorf("%w: `karta delegate wait ID [--timeout SECONDS]` takes the child's id", ErrInvalidInput)
		}
		switch {
		case len(cmd.Args) == 1:
		case len(cmd.Args) == 3 && cmd.Args[1] == "--timeout":
			n, err := strconv.Atoi(cmd.Args[2])
			if err != nil || n < 1 || n > waitMaxSecs {
				return nil, fmt.Errorf("%w: --timeout takes 1 to %d seconds", ErrInvalidInput, waitMaxSecs)
			}
			args["timeout_seconds"] = n
		default:
			return nil, fmt.Errorf("%w: `karta delegate wait ID [--timeout SECONDS]` takes the child's id", ErrInvalidInput)
		}
		args["id"] = cmd.Args[0]
		return args, nil
	},
	"delegate status": delegateIDVerb,
	"delegate cancel": delegateIDVerb,
}

// delegateIDVerb is `karta delegate STATUS|cancel ID`.
func delegateIDVerb(cmd Command) (map[string]any, error) {
	if cmd.JSON != "" || cmd.Task != "" {
		return nil, fmt.Errorf("%w: `karta delegate %s ID` takes the child's id", ErrInvalidInput, strings.TrimPrefix(cmd.Verb, "delegate "))
	}
	if len(cmd.Args) != 1 {
		return nil, fmt.Errorf("%w: `karta delegate %s ID` takes the child's id", ErrInvalidInput, strings.TrimPrefix(cmd.Verb, "delegate "))
	}
	return map[string]any{"id": cmd.Args[0]}, nil
}

// inventory is what this run may execute: the provider's tools through the
// agent allowlist (nil = all; non-nil empty = none), never the builtins,
// never a reserved engine name, and never a shared-memory write under
// local-only.
func inventory(tools []domain.Tool, allow []string, localOnly bool) []domain.Tool {
	allowSet := map[string]bool{}
	for _, n := range allow {
		allowSet[n] = true
	}
	var out []domain.Tool
	for _, t := range tools {
		n := t.Def().Name
		if builtins[n] || strings.HasPrefix(n, reservedToolPrefix) || (localOnly && domain.SharedMemoryWriteTool(n)) {
			continue
		}
		if allow != nil && !allowSet[n] {
			continue
		}
		out = append(out, t)
	}
	return out
}

// toolResult is one call's outcome: what the model reads, the inner name
// on the record, the refusal code ("" for a real result), the error text.
type toolResult struct {
	inner   string
	output  string
	err     string
	code    string
	started time.Time
	// eventID, when set, is the frame's id: the shell step's, so the calls
	// a script made nest under it (20).
	eventID string
}

// refusalResult is a typed refusal the model can read and the record can
// distinguish: `[code] text`, with the code as the frame's error.
func refusalResult(inner, code, text string) toolResult {
	return toolResult{inner: inner, output: refusal(code, text), err: code, code: code, started: time.Now()}
}

// dispatch resolves one mediated command and executes it on the seam.
// Invalid input is refused before anything resolves; a verb for a
// capability the run lacks is the typed not-offered refusal. It never
// emits: the caller writes the row, then the frame (durable-first).
func (e *Engine) dispatch(ctx context.Context, rc runScope, inv []domain.Tool, hooks domain.HookRunner, cmd Command, started time.Time) toolResult {
	if cmd.Help {
		return helpForVerb(inv, rc.delegator, cmd.Verb)
	}
	if cmd.Verb == "help" {
		verb := strings.Join(cmd.Args, " ")
		if cmd.JSON != "" || cmd.Task != "" || (len(cmd.Args) > 0 && printable(verb, 60) == "") {
			return refusalResult(ToolName, CodeInvalidInput, "`karta help` takes a verb, nothing else — run `karta help` or `karta help VERB`")
		}
		return helpForVerb(inv, rc.delegator, verb)
	}
	verb := printable(cmd.Verb, 120)
	if words, ok := delegateVerbs[cmd.Verb]; ok {
		if rc.delegator == nil { // a run that may not delegate is told that, never the syntax
			return refusalResult(ToolName, CodeNotAvailable, "`karta "+verb+"` is not offered to this run — a research run may delegate; run `karta help`")
		}
		args, err := words(cmd)
		if err != nil {
			return refusalResult(ToolName, CodeInvalidInput, boundTo(err.Error(), 512))
		}
		return e.runInner(ctx, rc, inv, hooks, strings.ReplaceAll(cmd.Verb, " ", "_"), mustJSON(args), started)
	}
	if spec, ok := verbTable[cmd.Verb]; ok {
		if cmd.JSON != "" {
			payload := json.RawMessage(cmd.JSON)
			switch {
			case len(cmd.Args) == 1 && spec.mergeField != "":
				// one positional word joins the object (`ward write PATH --json {…}`)
				var obj map[string]any
				if json.Unmarshal(payload, &obj) != nil || obj == nil {
					return refusalResult(ToolName, CodeInvalidInput, fmt.Sprintf("`karta %s --json {…}` takes one JSON object", verb))
				}
				obj[spec.mergeField] = cmd.Args[0]
				payload = mustJSON(obj)
			case len(cmd.Args) != 0:
				return refusalResult(ToolName, CodeInvalidInput, fmt.Sprintf("`karta %s --json {…}` takes no positional words; received %d", verb, len(cmd.Args)))
			}
			return e.runInner(ctx, rc, inv, hooks, spec.inner, payload, started)
		}
		args, err := spec.mapArg(cmd.Args)
		if err != nil {
			return refusalResult(ToolName, CodeInvalidInput, boundTo(err.Error(), 512))
		}
		return e.runInner(ctx, rc, inv, hooks, spec.inner, mustJSON(args), started)
	}
	if inner, ok := jsonOnly[cmd.Verb]; ok {
		if cmd.JSON == "" {
			return refusalResult(ToolName, CodeInvalidInput, fmt.Sprintf("`karta %s` takes --json {…}", verb))
		}
		return e.runInner(ctx, rc, inv, hooks, inner, json.RawMessage(cmd.JSON), started)
	}
	if resolve, ok := dynamicVerbs[cmd.Verb]; ok {
		inner, payload, err := resolve(cmd, inv)
		if err != nil {
			if errors.Is(err, errNotOffered) {
				return refusalResult(ToolName, CodeNotOffered, boundTo(strings.TrimPrefix(err.Error(), errNotOffered.Error()+": "), 512))
			}
			return refusalResult(ToolName, CodeInvalidInput, boundTo(err.Error(), 512))
		}
		return e.runInner(ctx, rc, inv, hooks, inner, payload, started)
	}
	if cmd.Verb == "mcp tools" {
		if len(cmd.Args) != 1 {
			return refusalResult(ToolName, CodeInvalidInput, "`karta mcp tools SERVER` takes exactly the server")
		}
		return toolResult{inner: ToolName, output: mcpToolsText(inv, printable(cmd.Args[0], 60)), started: started}
	}
	if _, later := laterVerbs[firstWord(verb)]; later && len(verbLines(inv, firstWord(verb), rc.delegator)) == 0 {
		return refusalResult(ToolName, CodeNotAvailable, fmt.Sprintf("`karta %s` is not available in this build; run `karta help`", verb))
	}
	if verbFamilies[cmd.Verb] {
		return refusalResult(ToolName, CodeNotAvailable, fmt.Sprintf("`karta %s` needs a verb — run `karta help %s`", verb, verb))
	}
	if firstWord(verb) == "delegate" {
		return refusalResult(ToolName, CodeNotAvailable, fmt.Sprintf("`karta %s` is not a delegate verb — run `karta help delegate` (run, status, wait, cancel)", verb))
	}
	return refusalResult(ToolName, CodeNotAvailable, fmt.Sprintf("`karta %s` is not a Karta command; run `karta help`", verb))
}

// runInner executes one inner capability through the seam: hooks under the
// inner name (every decision emitted; a runner error is a visible warn and
// refuses the call), the live inventory as the allowlist, the typed result.
func (e *Engine) runInner(ctx context.Context, rc runScope, inv []domain.Tool, hooks domain.HookRunner, inner string, args json.RawMessage, started time.Time) toolResult {
	var tool domain.Tool
	for _, t := range inv {
		if t.Def().Name == inner {
			tool = t
			break
		}
	}
	if tool == nil {
		return refusalResult(ToolName, CodeNotOffered, fmt.Sprintf("`%s` is not offered to this run; run `karta help`", inner))
	}
	if (inner == "ward_use" || inner == "ward_create") && e.deps.WardHost != nil && e.deps.Store != nil {
		// the local-only policy, as the first engine and the chat plane apply
		// it: a run that did not start local-only may not enter a local-only
		// ward — the guard runs inside the hooks, around the tool (20)
		tool = modelrouting.NewWardGuard(tool, e.deps.WardHost(rc.sessionID), e.deps.Store, rc.sessionID, rc.localOnly, inner == "ward_create")
	}
	if inner == ShellInner {
		// the shell step: the run's bridge opens (lazily), its id becomes
		// the step's frame id, and the call's context tells the shell tool
		// which run and which socket (20)
		sctx := domain.WithRunScope(ctx, domain.RunScope{SessionID: rc.sessionID, ExecutionID: rc.execID, Agent: rc.agent})
		if rc.events == nil {
			// a plane's call (Quick Chat): no run, no bridge, no shim — the
			// shell runs in the plane's working directory alone
			return e.execInner(sctx, rc, inv, hooks, inner, tool, args, started)
		}
		b, err := e.bridgeFor(ctx, rc, inv, hooks)
		if err != nil {
			return toolResult{inner: inner, output: refusal(CodeToolFailed, "the karta bridge did not start: "+boundTo(err.Error(), 512)), err: CodeToolFailed, code: CodeToolFailed, started: started}
		}
		step := newEventID()
		b.setStep(step)
		defer b.setStep("")
		sctx = domain.WithRunBridge(sctx, domain.RunBridge{Socket: b.sock})
		res := e.execInner(sctx, rc, inv, hooks, inner, tool, args, started)
		res.eventID = step
		return res
	}
	return e.execInner(ctx, rc, inv, hooks, inner, tool, args, started)
}

// execInner is the seam under an inner name: hooks before and after, the
// typed result (every hook decision emitted; a runner error is a visible
// warn and refuses the call).
func (e *Engine) execInner(ctx context.Context, rc runScope, inv []domain.Tool, hooks domain.HookRunner, inner string, tool domain.Tool, args json.RawMessage, started time.Time) toolResult {
	hookEvent := domain.HookEvent{Event: domain.HookPreToolUse, SessionID: rc.sessionID, ToolName: inner, ToolInput: toolInput(args)}
	if hooks != nil {
		d, err := hooks.Run(ctx, hookEvent)
		if err != nil {
			e.emitHookDecision(ctx, rc, hookEvent, domain.HookDecision{Action: domain.HookWarn, Reason: "hook runner error: " + boundTo(err.Error(), 512)})
			return toolResult{inner: inner, output: refusal(CodeToolFailed, "the pre-tool hook did not run: "+boundTo(err.Error(), 512)), err: CodeToolFailed, code: CodeToolFailed, started: started}
		}
		e.emitHookDecision(ctx, rc, hookEvent, d)
		if d.Action == domain.HookBlock {
			return refusalResult(inner, CodeDenied, "blocked by a pre-tool hook"+reasonSuffix(boundTo(d.Reason, 1024)))
		}
	}
	if ctx.Err() != nil {
		// the run ended between the pre-hook and the tool: nothing starts
		return toolResult{inner: inner, output: refusal(CodeToolFailed, "the run ended before the call ran"), err: CodeToolFailed, code: CodeToolFailed, started: started}
	}
	res := tool.Exec(ctx, string(args))
	result := toolResult{inner: inner, output: boundOutput(res.Output), started: started}
	switch {
	case res.Err != nil:
		result.err = boundTo(res.Err.Error(), maxEventError)
		result.code = typedRefusalCode(result.output) // a capability's own typed refusal (`[code] text`) keeps its code — a script reads exit 3, not 1
		if strings.TrimSpace(result.output) == "" {
			result.output = refusal(CodeToolFailed, boundTo(res.Err.Error(), 512))
		}
	case res.Failed:
		result.err = "tool operation did not succeed"
		if strings.TrimSpace(result.output) == "" {
			result.output = refusal(CodeToolFailed, "tool operation did not succeed")
		}
	}
	if hooks != nil && ctx.Err() == nil { // no post-hook frame after the run ended
		post := domain.HookEvent{Event: domain.HookPostToolUse, SessionID: rc.sessionID, ToolName: inner, ToolInput: toolInput(args),
			Payload: map[string]any{"output": boundTo(res.Output, hookReviewBytes), "failed": res.Failed || res.Err != nil, "error": boundTo(errText(res), 1024)}}
		d, err := hooks.Run(ctx, post)
		if err != nil {
			d = domain.HookDecision{Action: domain.HookWarn, Reason: "hook runner error: " + boundTo(err.Error(), 512)}
		}
		e.emitHookDecision(ctx, rc, domain.HookEvent{Event: domain.HookPostToolUse, ToolName: inner}, sanitisePost(d))
		if d.Action == domain.HookBlock {
			return refusalResult(inner, CodeDenied, "suppressed by a post-tool hook — tool result not approved")
		}
	}
	return result
}

// typedRefusalCode reads a typed refusal's code off a result that begins
// with one (`[not_offered] …`); "" when the output is not one.
func typedRefusalCode(output string) string {
	if len(output) < 2 || output[0] != '[' {
		return ""
	}
	end := strings.IndexByte(output, ']')
	if end < 0 {
		return ""
	}
	switch code := output[1:end]; code {
	case CodeInvalidInput, CodeNotAvailable, CodeNotOffered, CodeDenied, CodeTimeout, CodeCancelled, CodeExitNonzero:
		return code
	}
	return ""
}

// sanitisePost is what the person reads of a post-tool decision (the first
// engine never shows a post hook's own words).
func sanitisePost(d domain.HookDecision) domain.HookDecision {
	safe := d
	safe.Context = map[string]any{"result_saved_locally": true}
	switch {
	case d.Action == domain.HookBlock:
		safe.Reason = "tool result not approved"
	case d.Reason != "":
		safe.Reason = "tool review requires attention"
	}
	return safe
}

func errText(res domain.Result) string {
	if res.Err != nil {
		return res.Err.Error()
	}
	return ""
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

var unprintable = regexp.MustCompile(`[^\P{C}\t]+`)

// firstWord is a verb's family word ("" when there is none).
func firstWord(verb string) string {
	if f := strings.Fields(verb); len(f) > 0 {
		return f[0]
	}
	return ""
}

// printable bounds model-authored text that a refusal echoes (a verb, a
// name) and drops control characters.
func printable(s string, max int) string {
	return boundTo(strings.TrimSpace(unprintable.ReplaceAllString(s, " ")), max)
}
