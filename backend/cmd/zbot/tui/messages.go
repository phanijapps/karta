package tui

import (
	c "zbot/backend/internal/apiclient"
	"zbot/backend/internal/apiclient/sse"
)

// The messages the model consumes (tui-observe D-T2): results of tea.Cmds
// and the stream readers — never a read inside Update or View.
type (
	// rosterMsg is the sessions list (grouped in the model).
	rosterMsg struct {
		list *c.SessionList
		err  error
	}
	// framesMsg is a batch from the selected session's stream; done means
	// the stream ended (reconnect is a later slice).
	framesMsg struct {
		id     string
		frames []sse.Frame
		done   bool
	}
	// streamErrMsg is the stream's terminal error.
	streamErrMsg struct {
		id  string
		err error
	}
	// sendDoneMsg ends a composer send: the frames (deltas + the exchange)
	// were applied; err is a typed/transport failure.
	sendDoneMsg struct {
		err error
	}
	// sendFramesMsg is a batch of the composer send's frames.
	sendFramesMsg struct {
		frames []sse.Frame
	}
	// modelMsg is the catalog's first model ("" = none: the composer is off).
	modelMsg struct {
		model string
		err   error
	}
	// createdMsg is a new research session.
	createdMsg struct {
		sess *c.Session
		err  error
	}
)
