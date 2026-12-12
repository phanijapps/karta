package mcp

// A server's dial (41): stdio commands as before, and URL servers over
// the streamable HTTP transport — with a URL's query kept out of every
// error text and identity, since a credential may ride it.

import (
	"errors"
	"net/url"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"zbot/zh/domain"
)

// transportFor is a server's dial (41): its command when it declares one
// (a dual-transport server's command is the one the operator named), else
// its URL over the streamable HTTP transport — the dial the settings
// probe makes.
func transportFor(spec domain.MCPSpec) (mcp.Transport, error) {
	if spec.Command != "" {
		cmd := exec.Command(resolveBinary(spec.Command), spec.Args...)
		cmd.Env = append(cmd.Environ(), envPairs(spec.Env)...)
		return &mcp.CommandTransport{Command: cmd}, nil
	}
	if spec.URL != "" {
		return &mcp.StreamableClientTransport{Endpoint: spec.URL}, nil
	}
	return nil, errors.New("no transport: the server declares neither a command nor a URL")
}

// endpointLabel is a URL without its query and userinfo — what a log or
// an identity may name (41).
func endpointLabel(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "<url>"
	}
	u.RawQuery, u.User = "", nil
	return u.String()
}

// scrubEndpoint keeps a URL's query out of an error's text: a credential
// may ride it (Tavily's key does), and an HTTP transport echoes its
// endpoint in connect and listing failures.
func scrubEndpoint(spec domain.MCPSpec, err error) error {
	if err == nil || spec.URL == "" {
		return err
	}
	text, original := err.Error(), err.Error()
	text = strings.ReplaceAll(text, spec.URL, endpointLabel(spec.URL))
	if u, perr := url.Parse(spec.URL); perr == nil {
		for _, pair := range strings.Split(u.RawQuery, "&") {
			if _, value, ok := strings.Cut(pair, "="); ok && value != "" {
				text = strings.ReplaceAll(text, value, "<redacted>")
			}
		}
	}
	if text == original {
		return err
	}
	return errors.New(text)
}
