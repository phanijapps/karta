package mcp

// A server's dial (41): stdio commands as before, and URL servers over
// the streamable HTTP transport — with a URL's query kept out of every
// error text and identity, since a credential may ride it, and with the
// network's waits bounded.

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"zbot/zh/domain"
)

// urlHeaderTimeout bounds a URL server's wait for a response's first
// byte. The SDK detaches the dial's context, so without it a stalled
// endpoint would hold a start — and with it a Settings mutation, or a
// run's Tools() — for as long as it likes (review round 1, P1-3). It is
// never http.Client.Timeout: that would cut a long tool call. A variable
// so a test can shrink it.
var urlHeaderTimeout = DefaultDeadline

var (
	urlClientOnce sync.Once
	urlClientInst *http.Client
)

// urlClient is the HTTP client URL servers are dialled with: the default
// transport, its dial, handshake and header waits bounded.
func urlClient() *http.Client {
	urlClientOnce.Do(func() {
		tr := &http.Transport{Proxy: http.ProxyFromEnvironment}
		if base, ok := http.DefaultTransport.(*http.Transport); ok {
			tr = base.Clone()
		}
		tr.DialContext = (&net.Dialer{Timeout: urlHeaderTimeout}).DialContext
		tr.TLSHandshakeTimeout = urlHeaderTimeout
		tr.ResponseHeaderTimeout = urlHeaderTimeout
		urlClientInst = &http.Client{Transport: tr}
	})
	return urlClientInst
}

// transportFor is a server's dial (41): its command when it declares one
// (a dual-transport server's command is the one the operator named), else
// its URL over the streamable HTTP transport — the dial the settings
// probe makes. A URL server gets no standalone SSE stream and no
// SDK-internal retries: server-initiated notices are not relied on (the
// next call is the probe, as for stdio), the executor owns the backoff,
// and neither may outlive the start's deadline.
func transportFor(spec domain.MCPSpec) (mcp.Transport, error) {
	if spec.Command != "" {
		cmd := exec.Command(resolveBinary(spec.Command), spec.Args...)
		cmd.Env = append(cmd.Environ(), envPairs(spec.Env)...)
		return &mcp.CommandTransport{Command: cmd}, nil
	}
	if spec.URL != "" {
		return &mcp.StreamableClientTransport{Endpoint: spec.URL, HTTPClient: urlClient(), MaxRetries: -1, DisableStandaloneSSE: true}, nil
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
	u.RawQuery, u.User, u.Fragment, u.ForceQuery = "", nil, "", false
	return u.String()
}

// scrubEndpoint keeps a URL's query out of an error's text: a credential
// may ride it (Tavily's key does), and an HTTP transport echoes its
// endpoint in connect and listing failures. Only a URL-dialled server's
// errors carry an endpoint.
func scrubEndpoint(spec domain.MCPSpec, err error) error {
	if err == nil || spec.URL == "" || spec.Command != "" {
		return err
	}
	text, original := redactorFor(spec.URL).Replace(err.Error()), err.Error()
	if text == original {
		return err
	}
	return errors.New(text)
}

// redactorFor is the single-pass scrub of one endpoint: every form an
// error may echo it in — as configured, or quoted — becomes its label;
// its query and userinfo go wherever they appear (a redirect may carry
// them to another host); a long query value, or a password, is redacted
// on its own. One pass, most specific first: nothing is
// re-matched inside a replacement, and a short value (`v=1`) never
// rewrites the text around it.
func redactorFor(raw string) *strings.Replacer {
	label := endpointLabel(raw)
	var pairs []string
	add := func(old, new string) {
		if old != "" {
			pairs = append(pairs, old, new)
		}
	}
	add(raw, label)
	if quoted := strconv.Quote(raw); quoted != `"`+raw+`"` {
		add(quoted, `"<url>"`)
	}
	if u, err := url.Parse(raw); err == nil {
		add("?"+u.RawQuery, "")
		if u.User != nil {
			add(u.User.String()+"@", "")
			if pw, ok := u.User.Password(); ok && len(pw) >= 4 {
				add(pw, "<redacted>")
			}
		}
		for _, pair := range strings.Split(u.RawQuery, "&") {
			_, value, _ := strings.Cut(pair, "=")
			if len(value) < 4 {
				continue
			}
			add(value, "<redacted>")
			if unescaped, err := url.QueryUnescape(value); err == nil {
				add(unescaped, "<redacted>")
			}
		}
	}
	return strings.NewReplacer(pairs...)
}

// ScrubEndpoint is scrubEndpoint for a caller outside the package (tests
// of the redaction itself).
func ScrubEndpoint(spec domain.MCPSpec, err error) error { return scrubEndpoint(spec, err) }

// URLHeaderTimeout reports the current bound on a URL server's first byte.
func URLHeaderTimeout() time.Duration { return urlHeaderTimeout }

// SetURLHeaderTimeout sets it; the next server dialed uses the new bound.
func SetURLHeaderTimeout(d time.Duration) {
	urlHeaderTimeout = d
	urlClientOnce = sync.Once{} // rebuilt on the next dial
}
