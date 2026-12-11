package config

import (
	"time"
)

// The intent-analyst's settings: a daemon-managed file the card writes
// (Settings → Advanced → Intent Analysis) — the model selection plus the
// advanced fields edited there. It lives in config because the server
// reads and exposes it and the harness owns the file; the analyzer (in the
// engine shard) consumes it. No token knobs.

// DefaultIntentDeadline and DefaultIntentAttempts are the shipped bounds.
const (
	DefaultIntentDeadline = time.Duration(0)
	DefaultIntentAttempts = 3
)
