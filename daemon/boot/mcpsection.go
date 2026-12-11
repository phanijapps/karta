package boot

// The first prompt's MCP lines (36): the configured, enabled servers in
// name order, each with what it is for — the operator's `description:`
// from its manifest, else a summary of the tools the live roster offers
// under the server (the typed names `mcp_<server>_<tool>` on the research
// plane). A server that is not live yet says so; nothing lies.

import (
	"fmt"
	"sort"
	"strings"

	"zbot/shard/engine/registry"
	"zbot/shard/engine/sysprompt"
	"zbot/zh/domain"
)

func mcpServerLines(snap registry.Snapshot, caps *domain.CapabilityRegistry) []sysprompt.MCPServer {
	names := make([]string, 0, len(snap.MCPs))
	for name, spec := range snap.MCPs {
		if !spec.Disabled {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	sort.Strings(names)
	var roster []domain.Tool
	for _, c := range caps.For(domain.PlaneResearch) { // a nil registry offers nothing
		if c.Name == "mcp" && c.Provider != nil {
			roster = c.Provider.Tools()
			break
		}
	}
	out := make([]sysprompt.MCPServer, 0, len(names))
	for _, name := range names {
		purpose := snap.MCPs[name].Description
		if purpose == "" {
			purpose = mcpToolSummary(roster, name)
		}
		out = append(out, sysprompt.MCPServer{Name: name, Purpose: purpose})
	}
	return out
}

// mcpToolSummary names a server's tools under its typed prefix — the
// first three, then a count — or says the roster does not list them yet.
func mcpToolSummary(roster []domain.Tool, server string) string {
	prefix := "mcp_" + server + "_"
	var tools []string
	for _, t := range roster {
		if rest, ok := strings.CutPrefix(t.Def().Name, prefix); ok && rest != "" {
			tools = append(tools, rest)
		}
	}
	if len(tools) == 0 {
		return "tools not listed yet"
	}
	sort.Strings(tools)
	noun := "tools"
	if len(tools) == 1 {
		noun = "tool"
	}
	if len(tools) > 3 {
		return fmt.Sprintf("%d %s: %s, …", len(tools), noun, strings.Join(tools[:3], ", "))
	}
	return fmt.Sprintf("%d %s: %s", len(tools), noun, strings.Join(tools, ", "))
}
