package compaction

import "fmt"

// The clearing policy (39) — the first context policy, and one for both
// planes. The owner's rule: when the context fills with junk it is
// cleared. Junk is a tool result — a shell dump, a file, an MCP answer:
// the model has read it, its own messages around it say what it found,
// and re-reading it costs on every later step. So when the request's
// estimate reaches Threshold of the model's input limit, the OLDEST tool
// results are cleared — their bodies replaced by a stub — until the
// estimate is under Target; the newest Keep stay. The persona, the
// person's words and the model's own are never touched. No model call:
// the policy is arithmetic over sizes, the same on both planes, and the
// clearing is the model's — the stored transcript keeps every byte.

// The defaults; variables so a later change can tune them by measurement.
var (
	ClearThreshold = 0.5 // of the input limit: when the estimate reaches it, clear
	ClearTarget    = 0.3 // clear until the estimate is under this share of the limit
	ClearKeep      = 4   // the newest tool results stay
)

// Message is a message as the policy sees it: its role and its size in
// bytes — the measure the input guard uses, before the token estimate.
type Message struct {
	Role  string // "system", "user", "assistant", "tool"
	Bytes int
}

// ClearingPlan is what one planning pass decided.
type ClearingPlan struct {
	Clear  []int // indexes into the messages, oldest first
	Before int   // the estimate before, in tokens
	After  int   // the estimate once cleared
}

// Cleaner is what a policy that clears looks like to a send.
type Cleaner interface {
	Plan(limit int, msgs []Message) ClearingPlan
}

// Clearing is the policy: Threshold and Target as shares of the input
// limit, Keep as a count; a zero field carries its default.
type Clearing struct {
	Threshold float64
	Target    float64
	Keep      int
}

func (c Clearing) threshold() float64 {
	if c.Threshold > 0 {
		return c.Threshold
	}
	return ClearThreshold
}

func (c Clearing) target() float64 {
	if c.Target > 0 {
		return c.Target
	}
	return ClearTarget
}

func (c Clearing) keep() int {
	if c.Keep > 0 {
		return c.Keep
	}
	return ClearKeep
}

// ClearedPrefix starts every stub; a caller shows the stub verbatim.
const ClearedPrefix = "[cleared: "

// EstimateTokens is the guard's arithmetic: bytes over three, plus the
// framing headroom.
func EstimateTokens(bytes int) int {
	return (bytes+2)/3 + requestHeadroom
}

// Stub is what a cleared tool result becomes.
func Stub(bytes int) string {
	return fmt.Sprintf("%sa tool result of %d bytes — the context was filling; the assistant's messages around it say what it found, and the command can be run again]", ClearedPrefix, bytes)
}

// Plan says which tool results to clear, given the model's input limit
// (0 = unknown: nothing) and the request's messages in order. It never
// clears the newest Keep tool results, and stops once the estimate is
// under Target.
func (c Clearing) Plan(limit int, msgs []Message) ClearingPlan {
	var plan ClearingPlan
	total := 0
	var tools []int // tool-result indexes, oldest first
	for i, m := range msgs {
		total += m.Bytes
		if m.Role == "tool" {
			tools = append(tools, i)
		}
	}
	plan.Before = EstimateTokens(total)
	plan.After = plan.Before
	if limit <= 0 {
		return plan
	}
	if float64(plan.Before) < float64(limit)*c.threshold() {
		return plan
	}
	target := float64(limit) * c.target()
	// newest Keep stay; clear the rest oldest first until under the target
	after := plan.Before
	clearable := len(tools) - c.keep()
	for k, i := range tools {
		if k >= clearable || float64(after) <= target {
			break
		}
		plan.Clear = append(plan.Clear, i)
		after -= EstimateTokens(msgs[i].Bytes)
	}
	plan.After = after
	return plan
}
