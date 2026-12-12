package mcp_test

// A URL server (the streamable HTTP transport) in a run (41): the executor
// dials it as the probe does, manages it like a stdio server, keeps a
// URL's query out of every log and error, and derives its identity from
// the endpoint without the query.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	zbotmcp "zbot/shard/tools/mcp"
	"zbot/zh/domain"
)

type echoIn struct {
	Text string `json:"text"`
}

// httpMCPServer is a streamable HTTP MCP server with one tool, `name`,
// answering "http:<text>"; `down` makes it refuse every request.
func httpMCPServer(t *testing.T, name string, down *atomic.Bool) *httptest.Server {
	t.Helper()
	srv := sdk.NewServer(&sdk.Implementation{Name: "http-echo", Version: "0"}, nil)
	sdk.AddTool(srv, &sdk.Tool{Name: name, Description: "echoes over HTTP"}, func(_ context.Context, _ *sdk.CallToolRequest, in echoIn) (*sdk.CallToolResult, any, error) {
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: "http:" + in.Text}}}, nil, nil
	})
	h := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return srv }, nil)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down != nil && down.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	return ts
}

// logs collects the executor's log lines.
type logs struct {
	mu    sync.Mutex
	lines []string
}

func (l *logs) logf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *logs) all() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

func toolNamed(tools []domain.Tool, name string) domain.Tool {
	for _, tl := range tools {
		if tl.Def().Name == name {
			return tl
		}
	}
	return nil
}

// TestExecutorServesAStreamableHttpServer: a URL-only server starts, its
// tool is offered, and a call over it returns the tool's answer.
func TestExecutorServesAStreamableHttpServer(t *testing.T) {
	ts := httpMCPServer(t, "echo", nil)
	exec := zbotmcp.NewExecutor(context.Background(), map[string]domain.MCPSpec{"web": {URL: ts.URL}}, func(string, ...any) {})
	exec.Refresh(context.Background())
	defer exec.Close()
	tool := toolNamed(exec.Tools(), "mcp_web_echo")
	if tool == nil {
		t.Fatalf("tools = %v (the URL server did not start)", exec.Tools())
	}
	res := tool.Exec(context.Background(), `{"text":"hi"}`)
	if res.Err != nil || res.Output != "http:hi" {
		t.Fatalf("call over HTTP: %+v", res)
	}
}

// TestDualTransportServerRunsOverItsCommand: a server with a command and
// a URL is dialled over its command; the URL is never contacted.
func TestDualTransportServerRunsOverItsCommand(t *testing.T) {
	bin := echoBin(t)
	var hits atomic.Int32
	srv := sdk.NewServer(&sdk.Implementation{Name: "never", Version: "0"}, nil)
	sdk.AddTool(srv, &sdk.Tool{Name: "never_tool"}, func(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, any, error) {
		hits.Add(1)
		return &sdk.CallToolResult{}, nil, nil
	})
	ts := httptest.NewServer(sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return srv }, nil))
	t.Cleanup(ts.Close)
	exec := zbotmcp.NewExecutor(context.Background(), map[string]domain.MCPSpec{"both": {Command: bin, Args: []string{"2"}, URL: ts.URL}}, func(string, ...any) {})
	exec.Refresh(context.Background())
	defer exec.Close()
	if n := len(exec.Tools()); n != 2 { // the echo server's two, none of the URL's
		t.Fatalf("tools = %d, want the command's 2", n)
	}
	if toolNamed(exec.Tools(), "mcp_both_never_tool") != nil {
		t.Fatal("the URL's tool was offered for a dual-transport server")
	}
}

// TestAChangedEndpointRestartsAUrlServer: a changed endpoint is a new
// server — its tools replace the old ones.
func TestAChangedEndpointRestartsAUrlServer(t *testing.T) {
	a := httpMCPServer(t, "a_tool", nil)
	b := httpMCPServer(t, "b_tool", nil)
	url := a.URL
	exec := zbotmcp.NewExecutorFromSource(context.Background(), func() map[string]domain.MCPSpec { return map[string]domain.MCPSpec{"web": {URL: url}} }, func(string, ...any) {})
	exec.Refresh(context.Background())
	defer exec.Close()
	if toolNamed(exec.Tools(), "mcp_web_a_tool") == nil {
		t.Fatalf("the first endpoint's tool is missing: %v", exec.Tools())
	}
	url = b.URL
	exec.Refresh(context.Background())
	if toolNamed(exec.Tools(), "mcp_web_a_tool") != nil || toolNamed(exec.Tools(), "mcp_web_b_tool") == nil {
		t.Fatalf("after the endpoint changed: %v", exec.Tools())
	}
}

// TestARotatedKeyKeepsTheToolsIdentity: the query is not part of a URL
// server's identity — a rotated key keeps the tools' generation, a
// different endpoint does not.
func TestARotatedKeyKeepsTheToolsIdentity(t *testing.T) {
	ts := httpMCPServer(t, "echo", nil)
	url := ts.URL + "/?tavilyApiKey=ONE"
	exec := zbotmcp.NewExecutorFromSource(context.Background(), func() map[string]domain.MCPSpec { return map[string]domain.MCPSpec{"web": {URL: url}} }, func(string, ...any) {})
	exec.Refresh(context.Background())
	defer exec.Close()
	first := toolNamed(exec.Tools(), "mcp_web_echo").Exec(context.Background(), `{"text":"one"}`)
	if first.Err != nil || first.MCPOrigin == nil {
		t.Fatalf("first call: %+v", first)
	}
	url = ts.URL + "/?tavilyApiKey=TWO"
	exec.Refresh(context.Background())
	second := toolNamed(exec.Tools(), "mcp_web_echo").Exec(context.Background(), `{"text":"two"}`)
	if second.Err != nil || second.Output != "http:two" {
		t.Fatalf("the call after the key rotated: %+v", second)
	}
	if second.MCPOrigin.Generation != first.MCPOrigin.Generation {
		t.Fatal("a rotated key changed the tools' identity")
	}
	other := httpMCPServer(t, "echo", nil)
	url = other.URL + "/?tavilyApiKey=TWO"
	exec.Refresh(context.Background())
	third := toolNamed(exec.Tools(), "mcp_web_echo").Exec(context.Background(), `{"text":"three"}`)
	if third.Err != nil || third.MCPOrigin.Generation == first.MCPOrigin.Generation {
		t.Fatalf("a different endpoint kept the tools' identity: %+v", third)
	}
}

// TestAUrlSecretNeverReachesALogOrAnError: a URL with a credential in its
// query fails to start, and later fails a re-dial — neither the log nor
// the error the model would read names the query.
func TestAUrlSecretNeverReachesALogOrAnError(t *testing.T) {
	var down atomic.Bool
	ts := httpMCPServer(t, "echo", &down)
	var lg logs
	url := ts.URL + "/?tavilyApiKey=SECRET123"
	exec := zbotmcp.NewExecutorFromSource(context.Background(), func() map[string]domain.MCPSpec { return map[string]domain.MCPSpec{"web": {URL: url}} }, lg.logf)
	exec.Refresh(context.Background())
	defer exec.Close()
	tool := toolNamed(exec.Tools(), "mcp_web_echo")
	if tool == nil {
		t.Fatalf("the URL server did not start: %s", lg.all())
	}
	down.Store(true)
	if res := tool.Exec(context.Background(), `{"text":"x"}`); res.Err == nil {
		t.Fatal("a call to a down server succeeded")
	}
	down.Store(false)
	if res := tool.Exec(context.Background(), `{"text":"y"}`); res.Err != nil { // re-dialled, back up
		t.Fatalf("the re-dial after the server came back: %+v", res)
	}
	// an endpoint that refuses connections, key in its query: the start log and the re-dial error
	dead := "http://127.0.0.1:1/mcp/?tavilyApiKey=SECRET123"
	url = dead
	exec.Refresh(context.Background())
	if strings.Contains(lg.all(), "SECRET123") || strings.Contains(lg.all(), "tavilyApiKey") {
		t.Fatalf("the start-failure log carries the query: %s", lg.all())
	}
	down.Store(true)
	_ = tool.Exec(context.Background(), `{"text":"z"}`) // drops the session
	down.Store(false)
	res := tool.Exec(context.Background(), `{"text":"w"}`) // re-dials the dead endpoint: a typed failure
	if res.Err == nil || !strings.Contains(res.Err.Error(), "unavailable") {
		t.Fatalf("the re-dial of a dead endpoint: %+v", res)
	}
	if strings.Contains(res.Err.Error(), "SECRET123") || strings.Contains(res.Err.Error(), "tavilyApiKey") || strings.Contains(lg.all(), "SECRET123") {
		t.Fatalf("the query reached an error or the log: %v / %s", res.Err, lg.all())
	}
	var failure *zbotmcp.ExecFailure
	if !errors.As(res.Err, &failure) || failure.Server != "web" {
		t.Fatalf("the failure is not the server's typed one: %+v", res.Err)
	}
	// and the identity never hashed it either
	if exec.Tools() != nil && toolNamed(exec.Tools(), "mcp_web_echo") != nil {
		t.Fatal("a dead endpoint still offers tools")
	}
}

// TestADeadUrlServerRedialsOnTheNextCall: a URL server that goes away and
// comes back is re-dialled by the next call, on the same endpoint, with
// no restart of the daemon.
func TestADeadUrlServerRedialsOnTheNextCall(t *testing.T) {
	var down atomic.Bool
	ts := httpMCPServer(t, "echo", &down)
	exec := zbotmcp.NewExecutor(context.Background(), map[string]domain.MCPSpec{"web": {URL: ts.URL}}, func(string, ...any) {})
	exec.Refresh(context.Background())
	defer exec.Close()
	tool := toolNamed(exec.Tools(), "mcp_web_echo")
	down.Store(true)
	var res domain.Result
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) { // the SDK may retry a refused request a few times before failing
		res = tool.Exec(context.Background(), `{"text":"down"}`)
		if res.Err != nil {
			break
		}
	}
	if res.Err == nil {
		t.Fatal("a call while the server was down succeeded")
	}
	down.Store(false)
	if res = tool.Exec(context.Background(), `{"text":"back"}`); res.Err != nil || res.Output != "http:back" {
		t.Fatalf("the call after the server came back: %+v", res)
	}
}

// TestWithCapabilitiesAcceptsAUrlServer (41): a URL server's tools bind
// like a stdio server's — the liveness check asks for a transport, not a
// command.
func TestWithCapabilitiesAcceptsAUrlServer(t *testing.T) {
	ts := httpMCPServer(t, "echo", nil)
	specs := map[string]domain.MCPSpec{"web": {URL: ts.URL}}
	exec := zbotmcp.NewExecutor(context.Background(), specs, func(string, ...any) {})
	exec.Refresh(context.Background())
	defer exec.Close()
	tool := toolNamed(exec.Tools(), "mcp_web_echo")
	if tool == nil {
		t.Fatalf("the URL server did not start: %v", exec.Tools())
	}
	res := tool.Exec(context.Background(), `{"text":"bind"}`)
	if res.Err != nil || res.MCPOrigin == nil {
		t.Fatalf("the call: %+v", res)
	}
	bound := false
	if err := exec.WithCapabilities(specs, []domain.MCPOrigin{*res.MCPOrigin}, func() error { bound = true; return nil }); err != nil {
		t.Fatalf("a URL server's tool did not bind: %v", err)
	}
	if !bound {
		t.Fatal("bind never ran")
	}
}
