package mcp

// Test seams (41), in the package so the production API carries none:
// the redactor on its own, and a URL server's network waits.

import (
	"time"

	"zbot/zh/domain"
)

func ScrubEndpoint(spec domain.MCPSpec, err error) error { return scrubEndpoint(spec, err) }

// SetURLTimeouts bounds the dial/handshake and the first-byte waits of
// every URL server dialed afterwards.
func SetURLTimeouts(dial, header time.Duration) {
	urlClientMu.Lock()
	defer urlClientMu.Unlock()
	urlDialTimeout, urlHeadTimeout = dial, header
	urlClientInst = nil // rebuilt on the next dial
}

func URLHeadTimeout() time.Duration {
	urlClientMu.Lock()
	defer urlClientMu.Unlock()
	return urlHeadTimeout
}
