// Package bashtool defines einohand's single model-facing `bash` tool schema,
// strict argument validation, and typed refusal codes.
package bashtool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
)

// ToolName and strict bounds for the FreeHand `bash` schema.
const (
	ToolName            = "bash"
	MaxScriptBytes      = 64 << 10
	MaxDescriptionRunes = 160
	MaxTimeoutSeconds   = 300
	MinTimeoutSeconds   = 1
)

// Stable result codes: a refusal never echoes raw arguments.
const (
	CodeInvalidInput = "invalid_input"
	CodeNotAvailable = "not_available"
	CodeNotOffered   = "not_offered"
	CodeDenied       = "denied"
	CodeTimeout      = "timeout"
	CodeCancelled    = "cancelled"
	CodeExitNonzero  = "exit_nonzero"
	CodeToolFailed   = "tool_failed"
)

// Sentinel errors for malformed or unavailable bash/karta commands.
var (
	ErrInvalidInput = errors.New("einohand: invalid command")
	ErrNotAvailable = errors.New("einohand: not available")
	ErrNotOffered   = errors.New("einohand: not offered")
)

// Args is one validated `bash` tool call payload.
type Args struct {
	Command     string `json:"command"`
	TimeoutS    *int   `json:"timeout_s,omitempty"`
	Description string `json:"description"`
}

// ParseArgs decodes and validates the model's `bash` arguments strictly.
func ParseArgs(argsJSON string) (Args, error) {
	var a Args
	var raw map[string]json.RawMessage
	dec := json.NewDecoder(strings.NewReader(argsJSON))
	if err := dec.Decode(&raw); err != nil || raw == nil {
		return a, fmt.Errorf("%w: arguments must be a JSON object", ErrInvalidInput)
	}
	if dec.More() {
		return a, fmt.Errorf("%w: trailing JSON after the arguments", ErrInvalidInput)
	}
	if jsonKeys(argsJSON) != len(raw) {
		return a, fmt.Errorf("%w: a duplicate key in the arguments", ErrInvalidInput)
	}
	for k := range raw {
		switch k {
		case "command", "timeout_s", "description":
		default:
			return a, fmt.Errorf("%w: %q is not an argument of bash (command, timeout_s, description)", ErrInvalidInput, k)
		}
	}
	if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
		return a, fmt.Errorf("%w: arguments must be a JSON object with command, timeout_s and description only", ErrInvalidInput)
	}
	a.Command = strings.TrimSpace(a.Command)
	a.Description = strings.TrimSpace(a.Description)
	switch {
	case a.Command == "":
		return a, fmt.Errorf("%w: command is required", ErrInvalidInput)
	case len(a.Command) > MaxScriptBytes || !utf8.ValidString(a.Command):
		return a, fmt.Errorf("%w: command too long or not UTF-8", ErrInvalidInput)
	case a.Description == "" || strings.ContainsAny(a.Description, "\n\r") || utf8.RuneCountInString(a.Description) > MaxDescriptionRunes:
		return a, fmt.Errorf("%w: description is required, one line, at most %d characters", ErrInvalidInput, MaxDescriptionRunes)
	}
	if a.TimeoutS != nil && (*a.TimeoutS < MinTimeoutSeconds || *a.TimeoutS > MaxTimeoutSeconds) {
		return a, fmt.Errorf("%w: timeout_s must be between %d and %d", ErrInvalidInput, MinTimeoutSeconds, MaxTimeoutSeconds)
	}
	return a, nil
}

// DefaultDescription describes the single model-facing `bash` tool.
const DefaultDescription = "Run a bash command (bash -lc) in the working directory — the active ward's, the agent's folder, or the run's own " +
	"directory when no ward is entered (`karta ward list` / `karta ward use NAME` to work inside one). Output is " +
	"bounded and the full text is kept: print what you need (wc -l, head -c 300, a summary), never a whole file. " +
	"A command may be a script; inside it `karta …` reaches Karta's own capabilities (every call recorded; only " +
	"what the script prints returns), and `karta help` lists them, `karta help VERB` (or `karta VERB --help`) a verb's arguments. " +
	"`karta` is Karta's only when it is the FIRST word — `ls | karta …`, `sudo karta`, `$(karta …)` are plain shell. " +
	"Returns combined " +
	"stdout+stderr (or the command's result) and an exit status; the process group is killed after timeout_s " +
	"seconds (default 120). Detached jobs are not supported: a command ends when its process group ends."

// SchemaJSON is the wire JSON Schema for the `bash` tool.
const SchemaJSON = `{
  "type": "object",
  "properties": {
    "command":     {"type": "string", "description": "the command line"},
    "timeout_s":   {"type": "integer", "description": "seconds before the process group is killed (1-300)"},
    "description": {"type": "string", "description": "required: a one-line label for the person, in their language, never the command text"}
  },
  "required": ["command", "description"],
  "additionalProperties": false
}`

// Tool is the single Eino tool definition bound to the chat model.
// InvokableRun refuses because einohand executes through its own inner seam.
type Tool struct{}

var _ tool.BaseTool = Tool{}

// Info builds the Eino ToolInfo for `bash`.
func (Tool) Info(_ context.Context) (*schema.ToolInfo, error) {
	var wire jsonschema.Schema
	if err := json.Unmarshal([]byte(SchemaJSON), &wire); err != nil {
		return nil, fmt.Errorf("einohand: bash schema: %w", err)
	}
	return &schema.ToolInfo{Name: ToolName, Desc: DefaultDescription, ParamsOneOf: schema.NewParamsOneOfByJSONSchema(&wire)}, nil
}

// InvokableRun always fails: einohand dispatches bash calls on its own seam.
func (Tool) InvokableRun(context.Context, string, ...tool.Option) (string, error) {
	return "", errors.New("einohand: the driver executes the bash tool through its own seam")
}

// Refusal formats a typed refusal line the model can read.
func Refusal(code, text string) string {
	return fmt.Sprintf("[%s] %s", code, text)
}

func jsonKeys(obj string) int {
	dec := json.NewDecoder(strings.NewReader(obj))
	tok, err := dec.Token()
	if err != nil {
		return -1
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return -1
	}
	n, depth := 0, 1
	inKey := true
	for depth > 0 {
		tok, err := dec.Token()
		if err != nil {
			return -1
		}
		switch t := tok.(type) {
		case json.Delim:
			switch t {
			case '{', '[':
				depth++
			case '}', ']':
				depth--
				if depth == 1 {
					inKey = true
				}
			}
		case string:
			if depth == 1 && inKey {
				n++
				inKey = false
			} else if depth == 1 {
				inKey = true
			}
		default:
			if depth == 1 {
				inKey = true
			}
		}
	}
	return n
}
