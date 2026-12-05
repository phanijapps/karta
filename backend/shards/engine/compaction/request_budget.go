package compaction

import "fmt"

const requestHeadroom = 32

// CompactTrigger sets a proactive threshold in the compactor's byte/4
// units, before the stricter request estimate can reject the context.
func CompactTrigger(configured, inputLimit int) int {
	if configured > 0 && inputLimit > 0 {
		return min(configured, max(1, (inputLimit-requestHeadroom)*3/4))
	}
	return configured
}

// CheckRequest checks a serialized approximation of the prepared request.
// Byte/3 with framing headroom is intentionally more conservative than
// the byte/4 compaction trigger, not an exact provider tokenizer.
func CheckRequest(model string, limit, inputBytes int) error {
	if limit <= 0 {
		return nil
	}
	estimate := (inputBytes+2)/3 + requestHeadroom
	if estimate > limit {
		return fmt.Errorf("model input budget exceeded for %s: estimated %d tokens, limit %d", model, estimate, limit)
	}
	return nil
}
