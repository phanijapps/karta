package mcpclient

import (
	"errors"
	"reflect"
	"sync/atomic"

	"zbot/backend/internal/registry"
	"zbot/backend/internal/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// invalidate drops one exact generation. Closing outside the mutex avoids
// holding the registry admission barrier across process or transport I/O.
func (e *Executor) invalidate(name, generation string, invalid *atomic.Bool) {
	e.mu.Lock()
	invalid.Store(true)
	var session *mcp.ClientSession
	if current := e.servers[name]; current != nil && current.generation == generation {
		session = current.session
		delete(e.servers, name)
	}
	e.mu.Unlock()
	if session != nil {
		go func() { _ = session.Close() }()
	}
}

func (e *Executor) matchesLiveTool(server *managedServer, expected *mcpTool) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.servers[expected.server] != server || server.invalid == nil || server.invalid.Load() {
		return false
	}
	for _, candidate := range e.liveToolsLocked() {
		actual := candidate.(*mcpTool)
		if actual.server == expected.server && actual.extName == expected.extName && reflect.DeepEqual(actual.tool, expected.tool) {
			return true
		}
	}
	return false
}

// WithCapabilities holds live process identities stable until bind returns.
// The supplied registry snapshot is already leased by the caller. This method
// performs no process, transport or network operations under either lock.
func (e *Executor) WithCapabilities(snapshot registry.Snapshot, origins []tools.MCPOrigin, bind func() error) error {
	if len(origins) > 128 {
		return errors.New("MCP source dependency limit exceeded")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	live := e.liveToolsLocked()
	for _, origin := range origins {
		current := e.servers[origin.Server]
		spec, found := snapshot.MCPs[origin.Server]
		if !found || spec.Disabled || spec.Command == "" || current == nil || current.session == nil || current.invalid == nil || current.invalid.Load() || origin.Generation == "" || current.generation != origin.Generation || !sameServerSpec(current.spec, ServerSpec{Name: origin.Server, Spec: spec}) {
			return errors.New("MCP source server is unavailable or changed")
		}
		matched := false
		for _, item := range live {
			candidate := item.(*mcpTool)
			if candidate.server == origin.Server && candidate.tool.Name == origin.Tool && candidate.extName == origin.ExternalName {
				matched = true
				break
			}
		}
		if !matched {
			return errors.New("MCP source tool is unavailable or changed")
		}
	}
	return bind()
}
