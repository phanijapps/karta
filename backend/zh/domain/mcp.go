package domain

import "context"

// The MCP probe contract: how the harness verifies a configured MCP
// server (initialize → tools/list → shutdown) without owning an MCP
// client. The mcp-bridge shard implements Prober; the server consumes
// ProbeResult; the registry stores MCPSpec. It lives in domain so none of
// the three depends on another.

// MCPSpec is one MCP server manifest's spec (registry.MCPSpec aliases it).
type MCPSpec struct {
	Command  string            `yaml:"command,omitempty"`
	Args     []string          `yaml:"args,omitempty"`
	Env      map[string]string `yaml:"env,omitempty"`
	URL      string            `yaml:"url,omitempty"`
	Disabled bool              `yaml:"-"`

	Path string `yaml:"-"`
}

// Probe failure reasons and statuses — stable API surface (contract enum).
const (
	ReasonSpawnFailed   = "spawn_failed"
	ReasonConnectFailed = "connect_failed"
	ReasonTimeout       = "timeout"
	ReasonProtocolError = "protocol_error"
	StatusOK            = "ok"
	StatusFailed        = "failed"
	TransportStdio      = "stdio"
	TransportHTTP       = "http"
)

// MCPTool is one discovered tool's static description. (Named MCPTool to
// distinguish it from Tool, the model-facing tool contract in tool.go.)
type MCPTool struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Failure is a typed probe failure for one transport.
type Failure struct {
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

// String keeps Failure readable in logs.
func (f *Failure) String() string { return f.Reason + ": " + f.Message }

// TransportResult is the probe outcome for one declared transport.
type TransportResult struct {
	Transport string    `json:"transport"`
	Status    string    `json:"status"`
	Tools     []MCPTool `json:"tools,omitempty"`
	Truncated bool      `json:"truncated,omitempty"`
	Failure   *Failure  `json:"failure,omitempty"`
}

// ProbeResult carries one result per declared transport (stdio first).
type ProbeResult struct {
	Results []TransportResult
}

// Prober verifies MCP server manifests. Server handlers take this seam;
// tests inject fakes (zero processes, zero network).
type Prober interface {
	Test(ctx context.Context, spec MCPSpec) ProbeResult
}
