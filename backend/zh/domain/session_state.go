package domain

import "context"

// SessionState is the seam between agents and the session's shared record.
// Every agent writes only its own feed; reading another agent's feed needs a
// follow the owner grants; the shared feed is readable by all and receives
// only reposts. The engine consumes this interface and never a driver, so
// the SQLite implementation is swappable. Authority (who the caller is,
// whether it is the orchestrator) comes from trusted runtime context, never
// from tool arguments — implementations must ignore any actor named in a
// request body and trust only the Actor in the call.
type SessionState interface {
	// Post writes a structured post to the actor's own feed. Excerpts must be
	// substrings of the approved views they cite or the post is refused.
	Post(ctx context.Context, actor Actor, p PostRequest) (Post, error)
	// Repost promotes a post into the shared feed. Only the source post's
	// author or the orchestrator may repost; a follower cannot.
	Repost(ctx context.Context, actor Actor, sourcePostID, note string) (Post, error)
	// GrantFollow lets a feed's owner admit a follower. The owner is always
	// the actor; the recipient must be an existing execution in the session.
	GrantFollow(ctx context.Context, owner Actor, followerExecID string) error
	// Pin and Close curate the shared feed; orchestrator only.
	Pin(ctx context.Context, actor Actor, postID string) error
	Close(ctx context.Context, actor Actor, postID string, supersededBy string) error
	// ReadFeed returns one bounded page, newest first, when the actor may
	// read the feed: it owns it, follows it, is the orchestrator, or the
	// feed is shared.
	ReadFeed(ctx context.Context, actor Actor, feed string, before string, limit int) (FeedPage, error)
	// DeleteSessionState removes every row for a session, in the caller's
	// transaction, and is invoked by the store's session-delete path.
	DeleteSessionState(ctx context.Context, sessionID string) error
}

// EventCommitter is implemented by session-state backends that can report
// the timeline event committed by the most recent write, so the engine can
// stream the identical frame after the transaction succeeds (the row is
// already durable; the bus is fire-and-forget). Optional: a backend without
// it simply does not stream live mutations.
type EventCommitter interface {
	// LastEvent returns the event a backend just committed — its session,
	// ID, kind, execution attribution and session-state payload — so the
	// engine can publish the IDENTICAL frame live. Live and replayed frames
	// must match byte for byte in their metadata.
	LastEvent() (ev TimelineEvent, ok bool)
}

// Actor is the trusted identity of a caller, derived from the execution
// tree by the host — never from model-supplied arguments.
type Actor struct {
	SessionID    string
	ExecutionID  string // "" means the orchestrator acting on the session
	Agent        string
	Orchestrator bool
}

// PostRequest is a structured post. Claim is short free text and carries no
// denied-byte guarantee; Refs cite approved result references or post IDs;
// Excerpts are verified against the approved view each one cites.
type PostRequest struct {
	Claim    string        `json:"claim"`
	Refs     []string      `json:"refs,omitempty"`
	Excerpts []PostExcerpt `json:"excerpts,omitempty"`
}

// PostExcerpt quotes an approved view. Text must appear verbatim in the
// approved view named by Ref, or the post is refused.
type PostExcerpt struct {
	Ref  string `json:"ref"`
	Text string `json:"text"`
}

// Post is one append-only row. Feed is the author's execution ID or
// "shared". A correction is a new post citing the one it corrects.
type Post struct {
	ID        string      `json:"id"`
	SessionID string      `json:"session_id"`
	Author    string      `json:"author"` // execution ID; "orchestrator" for the root
	Feed      string      `json:"feed"`
	Body      PostRequest `json:"body"`
	CreatedAt string      `json:"created_at"`
	RepostOf  string      `json:"repost_of,omitempty"`
	Pinned    bool        `json:"pinned"`
	ClosedBy  string      `json:"closed_by,omitempty"`
	ClosedAt  string      `json:"closed_at,omitempty"`
}

// FeedPage is one page of a feed, newest first. NextBefore is the cursor
// for the next older page, empty when the feed is exhausted.
type FeedPage struct {
	Posts      []Post `json:"posts"`
	NextBefore string `json:"next_before,omitempty"`
}

const (
	// SharedFeed is the session-wide feed every agent reads from birth.
	SharedFeed = "shared"
	// OrchestratorFeed is the root agent's feed.
	OrchestratorFeed = "orchestrator"
)

// Session-state errors. Callers compare with errors.Is.
var (
	ErrStateForbidden      = errStr("session state: forbidden")
	ErrStateNotFound       = errStr("session state: not found")
	ErrStateBadExcerpt     = errStr("session state: excerpt does not match approved view")
	ErrStateNotSameSession = errStr("session state: recipient not in session")
)

type errStr string

func (e errStr) Error() string { return string(e) }

// ExcerptVerifier proves an excerpt is a substring of the approved view it
// cites, and that the actor may read that view. The host supplies it; a
// store never guesses. nil disables excerpts (every excerpt refused).
type ExcerptVerifier interface {
	VerifyExcerpt(ctx context.Context, a Actor, ref, text string) (ok bool, err error)
}
