package compaction

import (
	"context"
	"errors"
	"strings"
	"testing"

	"zbot/backend/internal/domain"
)

// cappedFake is a CappedSummarizer that returns a fixed summary and stop
// reason and records the transcript it was shown.
type cappedFake struct {
	summary string
	stop    StopReason
	err     error
	shown   string
}

func (c *cappedFake) Summarize(_ context.Context, transcript string, _ ModelRef) (string, error) {
	c.shown = transcript
	return c.summary, c.err
}
func (c *cappedFake) SummarizeCapped(_ context.Context, transcript string, _ ModelRef, _ int) (string, StopReason, error) {
	c.shown = transcript
	return c.summary, c.stop, c.err
}

func history(n int, filler string) []domain.Message {
	msgs := []domain.Message{{Role: domain.RoleSystem, Content: "You are a research agent."}, {Role: domain.RoleUser, Content: "Reconcile indicator M (ref S-A1 = 401)."}}
	for i := 0; i < n; i++ {
		msgs = append(msgs, domain.Message{Role: domain.RoleAssistant, Content: strings.Repeat(filler, 3)}, domain.Message{Role: domain.RoleTool, Content: "result " + filler})
	}
	msgs = append(msgs, domain.Message{Role: domain.RoleAssistant, Content: "latest step"}, domain.Message{Role: domain.RoleTool, Content: "latest result"})
	return msgs
}

func TestCompactCappedRejectsTruncatedAndUnknown(t *testing.T) {
	for _, stop := range []StopReason{StopTruncated, StopUnknown, ""} {
		s := &Service{Summarizer: &cappedFake{summary: "partial notes", stop: stop}, KeepRecent: 4}
		in := history(10, "older material ")
		out, stats, err := s.CompactCapped(context.Background(), in, domain.TokenBudget{MaxTotalTokens: 1000}, 200)
		if !errors.Is(err, ErrSummaryRejected) {
			t.Fatalf("stop=%q: want ErrSummaryRejected, got %v", stop, err)
		}
		if len(out) != len(in) || stats.Strategy != "error" {
			t.Fatalf("stop=%q: history changed on rejection: %d -> %d (%s)", stop, len(in), len(out), stats.Strategy)
		}
	}
}

func TestCompactCappedAdoptsCompleteSummaryAndStripsInventedLiterals(t *testing.T) {
	f := &cappedFake{summary: "Original 401 (S-A1); revised 417 (S-A2); timeout service Boreal.", stop: StopComplete}
	s := &Service{Summarizer: f, KeepRecent: 4}
	in := history(10, "older material ")
	// Seed the approved input with the literals the summary may carry.
	in[1].Content = "Reconcile indicator M (ref S-A1 = 401). Revised figure S-A2 = 417. Service Boreal timed out."
	out, stats, err := s.CompactCapped(context.Background(), in, domain.TokenBudget{MaxTotalTokens: 1000}, 200)
	if err != nil {
		t.Fatalf("complete summary rejected: %v", err)
	}
	if stats.Strategy != "summarize" || stats.LiteralsStripped != 0 {
		for _, m := range out {
			if strings.HasPrefix(m.Content, SummaryHeader) {
				t.Logf("summary after strip: %q", m.Content)
			}
		}
		t.Fatalf("stats: %+v", stats)
	}
	// The summary is an assistant-role historical block, never system.
	var summary domain.Message
	for _, m := range out {
		if strings.HasPrefix(m.Content, SummaryHeader) {
			summary = m
		}
	}
	if summary.Role != domain.RoleAssistant || !strings.Contains(summary.Content, "Historical notes") {
		t.Fatalf("summary role/footer wrong: %+v", summary)
	}
	// Instruction prefix and the kept tail are verbatim.
	if out[0].Content != in[0].Content || out[1].Content != in[1].Content {
		t.Fatal("instruction prefix altered")
	}
	tail := out[len(out)-2:]
	if tail[0].Content != "latest step" || tail[1].Content != "latest result" || tail[1].Role != domain.RoleTool {
		t.Fatalf("newest exchange not preserved verbatim: %+v", tail)
	}
	// Now an invented literal: 999 is not in the approved input.
	f.summary = "Original 401 (S-A1); revised 999 (S-A2)."
	out, stats, err = s.CompactCapped(context.Background(), in, domain.TokenBudget{MaxTotalTokens: 1000}, 200)
	if err != nil {
		t.Fatalf("summary with invented literal rejected outright: %v", err)
	}
	if stats.LiteralsStripped == 0 {
		t.Fatal("invented literal 999 was not stripped")
	}
	for _, m := range out {
		if strings.Contains(m.Content, "999") {
			t.Fatalf("invented literal survived into adopted context: %q", m.Content)
		}
	}
	// The omission is visible as an ellipsis, not silently dropped.
	for _, m := range out {
		if strings.HasPrefix(m.Content, SummaryHeader) && !strings.Contains(m.Content, "…") {
			t.Fatalf("stripped literal left no visible marker: %q", m.Content)
		}
	}
}

func TestCompactCappedExcludesPeerPostBodiesFromSummarizerInput(t *testing.T) {
	// A tiny summary guarantees adoption; the assertion is about the INPUT.
	f := &cappedFake{summary: "n", stop: StopComplete}
	s := &Service{Summarizer: f, KeepRecent: 4}
	in := history(6, "older material ")
	// One older tool result is a peer's post body that arrived via
	// read_feed (that is how a feed read enters history: as a tool result).
	in[5] = domain.Message{Role: domain.RoleTool, Content: "PEER-BODY-SECRET other agent's working note", Provenance: domain.ProvenancePeerPost}
	_, _, err := s.CompactCapped(context.Background(), in, domain.TokenBudget{MaxTotalTokens: 1000}, 200)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(f.shown, "PEER-BODY-SECRET") {
		t.Fatalf("peer post body fed to summarizer: %q", f.shown)
	}
	if !strings.Contains(f.shown, "older material") {
		t.Fatal("own history not fed to summarizer")
	}
}

func TestCompactCappedRejectsNonShrinkingSummary(t *testing.T) {
	f := &cappedFake{summary: strings.Repeat("x", 20000), stop: StopComplete}
	s := &Service{Summarizer: f, KeepRecent: 4}
	in := history(3, "ab ")
	_, _, err := s.CompactCapped(context.Background(), in, domain.TokenBudget{MaxTotalTokens: 100000}, 20000)
	if !errors.Is(err, ErrSummaryRejected) {
		t.Fatalf("oversized summary adopted: %v", err)
	}
}

func TestCompactCappedFallsBackToClassicForUncappedBackend(t *testing.T) {
	inner := &cappedFake{summary: "Original 401 (S-A1); invented 999.", stop: StopComplete}
	s := &Service{Summarizer: plainOnly{inner: inner}, KeepRecent: 4}
	in := history(6, "older material ")
	in[1].Content = "Reconcile indicator M (ref S-A1 = 401)."
	// The classic fallback still compacts and still runs the fidelity pass;
	// it just cannot gate on a stop reason (documented weaker gate).
	out, stats, err := s.CompactCapped(context.Background(), in, domain.TokenBudget{MaxTotalTokens: 1000}, 200)
	if err != nil {
		t.Fatalf("classic fallback failed: %v", err)
	}
	// The fallback is the documented weaker gate: it adopts with the
	// "summarize-uncapped" strategy so the Timeline shows no stop-reason check ran.
	if stats.Strategy != "summarize-uncapped" || stats.LiteralsStripped == 0 {
		t.Fatalf("fallback did not compact or did not strip: %+v", stats)
	}
	for _, m := range out {
		if strings.Contains(m.Content, "999") {
			t.Fatal("invented literal survived the fallback fidelity pass")
		}
		if strings.HasPrefix(m.Content, SummaryHeader) && m.Role != domain.RoleAssistant {
			t.Fatalf("fallback summary role = %s, want assistant", m.Role)
		}
	}
}

type plainOnly struct{ inner Summarizer }

func (p plainOnly) Summarize(ctx context.Context, t string, r ModelRef) (string, error) {
	return p.inner.Summarize(ctx, t, r)
}

func TestClassifyStop(t *testing.T) {
	cases := map[string]StopReason{"stop": StopComplete, "end_turn": StopComplete, "length": StopTruncated, "MAX_TOKENS": StopTruncated, "": StopUnknown, "content_filter": StopUnknown}
	for in, want := range cases {
		if got := ClassifyStop(in); got != want {
			t.Errorf("ClassifyStop(%q) = %q, want %q", in, got, want)
		}
	}
}
