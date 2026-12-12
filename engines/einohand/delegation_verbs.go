package einohand

// The delegation family's words (40a, 40b): how `karta delegate …` becomes
// the verbs' arguments on the seam. The family is a verb family
// (`karta_command.go`), so `karta delegate run` parses as the verb
// `delegate run` with `--agent NAME` and the task after `--`.

import (
	"fmt"
	"strconv"
	"strings"
)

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
	"delegate read": func(cmd Command) (map[string]any, error) {
		if cmd.JSON != "" || cmd.Task != "" {
			return nil, fmt.Errorf("%w: `karta delegate read ID [--offset BYTES]` takes the child's id", ErrInvalidInput)
		}
		args := map[string]any{}
		switch {
		case len(cmd.Args) == 1:
		case len(cmd.Args) == 3 && cmd.Args[1] == "--offset":
			n, err := strconv.Atoi(cmd.Args[2])
			if err != nil || n < 0 {
				return nil, fmt.Errorf("%w: --offset takes a byte count of 0 or more", ErrInvalidInput)
			}
			args["offset"] = n
		default:
			return nil, fmt.Errorf("%w: `karta delegate read ID [--offset BYTES]` takes the child's id", ErrInvalidInput)
		}
		args["id"] = cmd.Args[0]
		return args, nil
	},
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
