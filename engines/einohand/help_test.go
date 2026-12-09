package einohand

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"zbot/zh/domain"
)

// realRememberSchema is alaya's memory_remember input schema exactly as the
// engine sees it through Def().ParamsJSON — the tool the owner's session
// (research-1796775990105127492-1) spent ten rounds discovering.
const realRememberSchema = `{"type":"object","additionalProperties":false,"description":"Remember a bounded batch of observations about the user or their world; merges exact duplicates, never resurrects corrections.","properties":{"observations":{"type":"array","items":{"type":"object","additionalProperties":false,"properties":{"kind":{"type":"string","enum":["fact","preference","correction","observation","procedure"]},"content":{"type":"string","description":"the distilled statement"},"subject":{"type":"string","description":"who/what this is about (default: user)"},"tags":{"type":"array","items":{"type":"string","description":"tag"},"description":"optional tags"}},"required":["kind","content"]},"description":"batch, all-or-nothing"}},"required":["observations"]}`

const realRecallSchema = `{"type":"object","additionalProperties":false,"description":"Ranked hybrid retrieval over memory records with lane attribution (keyword/vector/graph).","properties":{"query":{"type":"string","description":"textual query"},"kinds":{"type":"array","items":{"type":"string","enum":["fact","preference","correction","observation","procedure"]},"description":"kind filter"},"limit":{"type":"integer","minimum":1,"maximum":100,"description":"page size"}},"required":["query"]}`

// schemaTool is a fakeTool with a real definition.
type schemaTool struct {
	fakeTool
	description string
	schema      string
}

func (t *schemaTool) Def() domain.Def {
	return domain.Def{Name: t.name, Description: t.description, ParamsJSON: t.schema}
}

// alayaLikeRemember validates the way alaya's tool does: the kernel's
// strict decode, then a missing batch is the typed guidance that names the
// key and the array under it.
type alayaLikeRemember struct{ schemaTool }

func (t *alayaLikeRemember) Exec(ctx context.Context, argsJSON string) domain.Result {
	t.fakeTool.Exec(ctx, argsJSON) // every reach is recorded, failed or not
	var in struct {
		Observations json.RawMessage `json:"observations"`
	}
	if err := domain.DecodeAlayaWrite([]byte(argsJSON), &in); err != nil {
		return domain.Result{Err: err}
	}
	if len(in.Observations) == 0 {
		return domain.Result{Err: errors.New("invalid_input: observations: pass {\"observations\":[{\"kind\":\"fact\",\"content\":\"…\"}]} — an array of {kind, content} objects under observations")}
	}
	return domain.Result{Output: `{"results":[{"disposition":"created"}]}`}
}

func rememberTools() (remember *alayaLikeRemember, recall *schemaTool) {
	remember = &alayaLikeRemember{schemaTool{description: "Remember a bounded batch of observations about the user or their world; merges exact duplicates, never resurrects corrections.", schema: realRememberSchema}}
	remember.name = "memory_remember"
	recall = &schemaTool{description: "Ranked hybrid retrieval over memory records with lane attribution (keyword/vector/graph). Second sentence is not the summary.", schema: realRecallSchema}
	recall.name = "memory_recall"
	return remember, recall
}

const wardMessage = "a plain shell command needs an active ward — `karta ward use NAME` (arrives in change 20); nothing ran"

// run sends one mediated command the way the driver does, minus the record.
func run(t *testing.T, inv []domain.Tool, command string) toolResult {
	t.Helper()
	if !Mediated(command) {
		return refusalResult(ToolName, CodeWardRequired, wardMessage)
	}
	c, err := Parse(command)
	if err != nil {
		return refusalResult(ToolName, CodeInvalidInput, err.Error())
	}
	return (&Engine{}).dispatch(context.Background(), runScope{sessionID: "s"}, inv, nil, c, time.Now())
}

// TestHelpCarriesTheArguments (26): discovery reaches a verb's arguments.
func TestHelpCarriesTheArguments(t *testing.T) {
	remember, recall := rememberTools()
	inv := inventory([]domain.Tool{remember, recall, &fakeTool{name: "clock.now"}}, nil, false)
	const footer = "Run `karta help VERB` for a verb's arguments."

	t.Run("help lists a summary per verb and the footer", func(t *testing.T) {
		res := run(t, inv, "karta help")
		if res.code != "" || !strings.HasPrefix(res.output, "Karta capabilities") {
			t.Fatalf("help = %+v", res)
		}
		for _, want := range []string{"karta memory recall QUERY — Ranked hybrid retrieval over memory records with lane attribution (keyword/vector/graph).",
			"karta memory remember --json {…} — Remember a bounded batch of observations about the user or their world; merges exact duplicates, never resurrects corrections.", footer} {
			if !strings.Contains(res.output, want) {
				t.Fatalf("help lacks %q:\n%s", want, res.output)
			}
		}
		for _, no := range []string{"Second sentence", "clock"} {
			if strings.Contains(res.output, no) {
				t.Fatalf("help names %q:\n%s", no, res.output)
			}
		}
		if len(remember.calls()) != 0 {
			t.Fatal("help ran a capability")
		}
	})

	t.Run("a verb's help is its schema", func(t *testing.T) {
		for _, command := range []string{"karta help memory remember", "karta memory remember --help"} {
			res := run(t, inv, command)
			if res.code != "" {
				t.Fatalf("%s: %+v", command, res)
			}
			for _, want := range []string{"karta memory remember --json {…}", "Remember a bounded batch of observations",
				`"observations": {`, `"kind": {"enum":["fact","preference","correction","observation","procedure"],"type":"string"}`, `"content": {"description":"the distilled statement","type":"string"}`,
				`"required": ["kind","content"]`,
				`Example: karta memory remember --json '{"observations":[{"kind":"fact","content":"…"}]}'`} {
				if !strings.Contains(res.output, want) {
					t.Fatalf("%s: help lacks %q:\n%s", command, want, res.output)
				}
			}
		}
		if len(remember.calls()) != 0 {
			t.Fatal("a verb's help ran the capability")
		}
	})

	t.Run("help about help is help", func(t *testing.T) {
		for _, command := range []string{"karta help --help", "karta --help"} {
			if res := run(t, inv, command); res.code != "" || !strings.HasPrefix(res.output, "Karta capabilities") {
				t.Fatalf("%s = %+v", command, res)
			}
		}
	})

	t.Run("a positional verb's help states its word", func(t *testing.T) {
		res := run(t, inv, "karta help memory recall")
		if res.code != "" || !strings.Contains(res.output, "QUERY") || !strings.Contains(res.output, `{"query": QUERY}`) ||
			!strings.Contains(res.output, `Example: karta memory recall QUERY "…"`) || !strings.Contains(res.output, `"query": {"description":"textual query","type":"string"}`) {
			t.Fatalf("recall help = %+v", res)
		}
	})

	t.Run("a family lists its verbs", func(t *testing.T) {
		for _, command := range []string{"karta help memory", "karta memory --help"} {
			res := run(t, inv, command)
			if res.code != "" || !strings.Contains(res.output, "karta memory recall QUERY —") || !strings.Contains(res.output, "karta memory remember --json {…} —") || !strings.Contains(res.output, footer) {
				t.Fatalf("%s = %+v", command, res)
			}
		}
	})

	t.Run("later, unoffered and unknown verbs answer typed", func(t *testing.T) {
		if res := run(t, inv, "karta help skill"); res.code != CodeNotAvailable || !strings.Contains(res.output, "change 20") {
			t.Fatalf("later verb = %+v", res)
		}
		if res := run(t, inv, "karta help memory revise"); res.code != CodeNotOffered || !strings.Contains(res.output, "memory revise") || !strings.Contains(res.output, "karta help") {
			t.Fatalf("unoffered verb = %+v", res)
		}
		if res := run(t, inv, "karta help nosuch"); res.code != CodeNotAvailable || !strings.Contains(res.output, "not a Karta command") {
			t.Fatalf("unknown verb = %+v", res)
		}
		if res := run(t, inv, "karta memory"); res.code != CodeNotAvailable || !strings.Contains(res.output, "`karta help memory`") {
			t.Fatalf("a family alone = %+v", res)
		}
	})

	t.Run("help with anything else is refused", func(t *testing.T) {
		for _, command := range []string{"karta memory remember --help --json {}", "karta memory recall x --help", "karta help memory remember --json {}"} {
			if res := run(t, inv, command); res.code != CodeInvalidInput || len(remember.calls()) != 0 {
				t.Fatalf("%s = %+v", command, res)
			}
		}
	})

	t.Run("a refusal says where the arguments are", func(t *testing.T) {
		if res := run(t, inv, "karta memory remember"); res.code != CodeInvalidInput || !strings.Contains(res.output, "`karta help memory remember`") {
			t.Fatalf("no --json = %+v", res)
		}
		res := run(t, inv, "karta memory remember --json [1]")
		if res.code != CodeInvalidInput || !strings.Contains(res.output, "not a JSON object") || !strings.Contains(res.output, "`karta help memory remember`") {
			t.Fatalf("an array = %+v", res)
		}
	})

	t.Run("the bash description says it", func(t *testing.T) {
		if !strings.Contains(toolDescription, "`karta help VERB`") || !strings.Contains(toolDescription, "--help") {
			t.Fatalf("description = %q", toolDescription)
		}
	})
}

// TestDiscoveryReplayOfTheQuizSession (26): the owner's ten commands from
// research-1796775990105127492-1, in order. "Then" is what the session's
// rows hold; "now" is what the same command reads on this engine.
func TestDiscoveryReplayOfTheQuizSession(t *testing.T) {
	remember, recall := rememberTools()
	inv := inventory([]domain.Tool{remember, recall}, nil, false)
	type step struct {
		command string
		code    string
		has     []string
	}
	steps := []step{
		// then: the eight verbs, no arguments
		{"karta help", "", []string{"karta memory remember --json {…} —", "Run `karta help VERB`"}},
		// then and now: a plain command needs a ward
		{`ls -la "/home/videogamer/Downloads/ES UA2 Plate Tectonics Review.pptx"`, CodeWardRequired, nil},
		// then and now
		{"karta ward use homework", CodeNotAvailable, []string{"change 20"}},
		// then and now
		{"karta delegate scout -- echo delegate-test", CodeNotAvailable, []string{"change 22"}},
		// then and now: recall works
		{`karta memory recall "plate tectonics study guide"`, "", []string{"ok:memory_recall"}},
		// then and now
		{`python3 -c "print('shell test')"`, CodeWardRequired, nil},
		// then: "unknown field \"kind\"" — now the error names the payload's fields
		{`karta memory remember --json '{"kind":"observation","subject":"user","content":"Pending study-prep task (requested 2026-12-08): build a self-contained interactive HTML plate-tectonics quiz from two guides"}'`,
			"", []string{"[tool_failed] alaya invalid_input", `unknown field "kind"`, "this payload takes: observations"}},
		// then: "[invalid_input] memory remember takes --json {…}" — now the schema
		{"karta memory remember --help", "", []string{`"observations": {`, `Example: karta memory remember --json '{"observations":[{"kind":"fact","content":"…"}]}'`}},
		// then: "[invalid_input] --json payload is not a JSON object" — now it says where the arguments are
		{`karta memory remember --json '[{"kind":"observation","content":"Pending study-prep task (requested 2026-12-08): build a self-contained interactive HTML plate-tectonics quiz from two guides"}]'`,
			CodeInvalidInput, []string{"not a JSON object", "`karta help memory remember`"}},
		// then and now: the documented shape is accepted — now on its first use
		{`karta memory remember --json '{"observations":[{"kind":"observation","content":"Pending study-prep task (requested 2026-12-08): build a self-contained interactive HTML plate-tectonics quiz from two guides"}]}'`,
			"", []string{`"disposition":"created"`}},
	}
	for i, s := range steps {
		res := run(t, inv, s.command)
		if res.code != s.code {
			t.Fatalf("step %d %q: code %q, want %q (%s)", i+1, s.command, res.code, s.code, res.output)
		}
		for _, want := range s.has {
			if !strings.Contains(res.output, want) {
				t.Fatalf("step %d %q: output lacks %q:\n%s", i+1, s.command, want, res.output)
			}
		}
	}
	// the session's seven blind probes have no reason to happen: the first
	// error names the key, and help shows the shape
	calls := remember.calls()
	if len(calls) != 2 || !strings.Contains(calls[1], `"observations":[`) || strings.Contains(calls[1], `"kind":"observation","subject"`) {
		t.Fatalf("the tool ran %d time(s): %v", len(calls), calls)
	}
}
