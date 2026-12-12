// Package agents handles declarative agent definitions for einohand:
// `$<agent> <prompt>` command parsing, agent lookup, and `karta agent`
// discovery capabilities (`agent_list`, `agent_show`).
package agents

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"zbot/shard/engine/registry"
)

// Sentinel errors for `$<agent>` command parsing and resolution.
var (
	ErrMissingPrompt = errors.New("agent command requires a prompt")
	ErrUnknownAgent  = errors.New("unknown agent")
)

// ParseCommand checks whether text starts with a `$<agent>` trigger (e.g.
// `$coder fix auth.go`). Agent names must begin with an ASCII letter so
// currency values like `$100` are never misparsed as agent commands.
func ParseCommand(text string) (agentName, prompt string, ok bool, err error) {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "$") || len(trimmed) < 2 {
		return "", text, false, nil
	}
	rest := trimmed[1:]
	if !isASCIIAlpha(rune(rest[0])) {
		return "", text, false, nil
	}
	end := 1
	for end < len(rest) && isAgentNameChar(rune(rest[end])) {
		end++
	}
	// If the token continues with punctuation other than whitespace (e.g. `$USD/EUR`),
	// treat it as ordinary text rather than a command.
	if end < len(rest) && !unicode.IsSpace(rune(rest[end])) {
		return "", text, false, nil
	}
	name := rest[:end]
	body := strings.TrimSpace(rest[end:])
	if body == "" {
		return name, "", true, fmt.Errorf("%w: `$%s` needs a message after it", ErrMissingPrompt, name)
	}
	return name, body, true, nil
}

// Resolve looks up name in snap.Agents; if absent it returns ErrUnknownAgent
// naming the currently available agents.
func Resolve(snap registry.Snapshot, name string) (registry.AgentSpec, error) {
	if spec, ok := snap.Agents[name]; ok {
		return spec, nil
	}
	avail := Names(snap)
	if len(avail) == 0 {
		return registry.AgentSpec{}, fmt.Errorf("%w %q (no agents are configured)", ErrUnknownAgent, name)
	}
	return registry.AgentSpec{}, fmt.Errorf("%w %q; available agents: %s", ErrUnknownAgent, name, strings.Join(avail, ", "))
}

// Names returns all configured agent names in sorted order.
func Names(snap registry.Snapshot) []string {
	out := make([]string, 0, len(snap.Agents))
	for name := range snap.Agents {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func isASCIIAlpha(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isAgentNameChar(r rune) bool {
	return isASCIIAlpha(r) || (r >= '0' && r <= '9') || r == '-' || r == '_'
}
