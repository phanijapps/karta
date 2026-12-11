package boot

import (
	"fmt"
	"strings"
	"testing"
)

// TestRetiredKeysNotice (38d): a home that still names a retired key hears
// it once, naming every key present; a clean home hears nothing.
func TestRetiredKeysNotice(t *testing.T) {
	var lines []string
	logf := func(format string, args ...any) {
		lines = append(lines, strings.TrimSpace(fmt.Sprintf(format, args...)))
	}
	retiredKeysNotice(nil, logf)
	if len(lines) != 0 {
		t.Fatalf("a clean home heard: %q", lines)
	}
	retiredKeysNotice([]string{"engine", "intent_analysis", "skills.injection"}, logf)
	if len(lines) != 1 || !strings.Contains(lines[0], "engine, intent_analysis, skills.injection: retired — remove them") {
		t.Fatalf("the notice: %q", lines)
	}
	retiredKeysNotice([]string{"skills.injection"}, logf)
	if len(lines) != 2 || !strings.HasSuffix(lines[1], "remove it") {
		t.Fatalf("one key: %q", lines[1])
	}
}
