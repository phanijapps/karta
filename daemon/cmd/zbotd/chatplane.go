package main

// The quick-chat tool plane (operator direction, 07): the lean exchange
// offers the live MCP tools with shared-memory writes guarded — the
// builtins (clock, echo) and the alaya tools are OFF this surface (memory
// rides the ## Context section, not tools). The donor also offered the
// WARD plane here (a sticky host, ward tools, ward events, the active-
// ward section); wards are a product concern and this daemon binds no
// vault, so there is no host to wire (08 adds it).

import (
	"zbot/shard/tools/mcp"

	"zbot/daemon/chat"
	"zbot/shard/engine/modelrouting"
	"zbot/shard/engine/providers"
	zbotstore "zbot/shard/engine/store"
	"zbot/zh/domain"
)

// emptyProvider offers nothing (the chat base plane is the ward+MCP
// set below — clock/echo/alaya stay off quick chat).
type emptyProvider struct{}

func (emptyProvider) Tools() []domain.Tool { return nil }

// wireChatToolPlane mounts the ward + MCP planes on the lean exchange.
// wireChatToolPlane is the quick chat's tool plane: the live MCP tools
// (no clock/echo/alaya tools) with shared-memory writes guarded by the
// local-only policy. The donor also wired the WARD plane here (host,
// ward tools, ward events, the active-ward prompt section); wards are a
// product concern (06) and this daemon binds no vault, so there is no
// host to wire — the chat service's ward seams stay unset, which it
// already tolerates (no active ward, no extra ward tools).
func wireChatToolPlane(chatSvc *chat.Service, mcpExec *mcp.Executor, db *zbotstore.Store, catalog *providers.Catalog) {
	chatSvc.SetModelPolicy(modelrouting.ChatLocalModelPolicy(nil, db, catalog))
	chatSvc.SetExtraToolsForModel(func(sessionID string, provider providers.Provider, model string) []domain.Tool {
		if mcpExec == nil {
			return nil
		}
		set := mcpExec.Tools()
		for i, tool := range set {
			if domain.SharedMemoryWriteTool(tool.Def().Name) {
				set[i] = modelrouting.NewMemoryGuard(tool, db, sessionID)
			}
		}
		return set
	})
}
