package distiller

// The relation governance harness (distill-relations D-R9): frozen model
// outputs — `testdata/relation-governance.json`, frozen BEFORE the prompt
// changes — replayed through the real parse and the real commit on the
// fake driver, with hand-adjudicated expectations. STRUCTURAL: the host
// proves each (edges, units, support, basis, type status, reported lines
// equal the expectation); the adversarial semantics cases pin the SHAPE a
// well-behaved model produces for negation/hypothetical (no affirmative
// edge) — the host cannot judge entailment. No live model.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"zbot/backend/internal/domain"
)

type relationCase struct {
	ID       string `json:"id"`
	Sessions []struct {
		ID     string          `json:"id"`
		Output json.RawMessage `json:"output"`
	} `json:"sessions"`
	Expect struct {
		Edges []struct {
			From       string         `json:"from"`
			To         string         `json:"to"`
			Type       string         `json:"type"`
			Requested  string         `json:"requested"`
			Basis      map[string]int `json:"basis"`
			Support    int            `json:"support"`
			TypeStatus string         `json:"type_status"`
		} `json:"edges"`
		Units        int      `json:"units"`
		RecordsCited int      `json:"records_cited"`
		Reported     []string `json:"reported"`
		Type         *struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Support int    `json:"support"`
		} `json:"type"`
	} `json:"expect"`
}

func TestRelationGovernance(t *testing.T) {
	raw, err := os.ReadFile("testdata/relation-governance.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []relationCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var outputs []string
			var sessions []Session
			for i, s := range tc.Sessions {
				outputs = append(outputs, string(s.Output))
				sessions = append(sessions, Session{ID: s.ID, ExecutionID: fmt.Sprintf("e-%s-%d", s.ID, i), Finished: true, Messages: []SessionMessage{{Role: "user", Content: "transcript"}}})
			}
			llm := &scriptedLLM{responses: outputs}
			d, sys, _ := newDistillerForTest(t, llm, sessions)
			var lines []string
			d.log = func(format string, args ...any) { lines = append(lines, fmt.Sprintf(format, args...)) }
			d.Pass(context.Background()) // one pass drains every finished session
			if os.Getenv("RELGOV_DEBUG") != "" {
				mk, _ := sys.DistillationMarkers(context.Background())
				for id, m := range mk {
					t.Logf("marker %s: %+v", id, m)
				}
				t.Logf("log:\n%s", strings.Join(lines, "\n"))
			}
			joined := strings.Join(lines, "\n")
			// the expectations: every edge named, with its summary; the units; the type
			ctx := context.Background()
			for i, want := range tc.Expect.Edges {
				from, found, _ := sys.EntityByReference(ctx, want.From)
				to, found2, _ := sys.EntityByReference(ctx, want.To)
				if !found || !found2 {
					t.Fatalf("edge %d: endpoints %s/%s must exist", i, want.From, want.To)
				}
				all, err := sys.GraphEdges(ctx, 500)
				if err != nil {
					t.Fatal(err)
				}
				var got *domain.Relationship
				for j := range all {
					if all[j].From == from.ID && all[j].To == to.ID && all[j].Type == want.Type {
						got = &all[j]
					}
				}
				if got == nil {
					t.Fatalf("edge %d (%s -%s-> %s) must exist: %+v", i, want.From, want.Type, want.To, all)
				}
				if got.Support != want.Support || got.TypeStatus != want.TypeStatus || !basisEqual(got.Basis, want.Basis) {
					t.Fatalf("edge %d: support %d (want %d), status %s (want %s), basis %v (want %v)", i, got.Support, want.Support, got.TypeStatus, want.TypeStatus, got.Basis, want.Basis)
				}
				if want.Requested != "" {
					units, _, _ := sys.RelationshipContributions(ctx, got.ID, 20)
					if len(units) == 0 || units[0].RequestedType != want.Requested {
						t.Fatalf("edge %d: the unit records the requested type %q: %+v", i, want.Requested, units)
					}
				}
			}
			for _, want := range tc.Expect.Reported {
				if !strings.Contains(joined, want) {
					t.Fatalf("reported (missing %q):\n%s", want, joined)
				}
			}
			if tc.Expect.Type != nil {
				ty, props, _ := sys.GetOntologyType(ctx, tc.Expect.Type.ID)
				if string(ty.Status) != tc.Expect.Type.Status || ty.Support != tc.Expect.Type.Support {
					t.Fatalf("type %s: %+v (want %s support %d; %d proposals)", tc.Expect.Type.ID, ty, tc.Expect.Type.Status, tc.Expect.Type.Support, len(props))
				}
			}
			// nothing beyond the expected edges was written
			all, _ := sys.GraphEdges(ctx, 500)
			if len(all) != len(tc.Expect.Edges) {
				t.Fatalf("%d edges written, %d expected: %+v", len(all), len(tc.Expect.Edges), all)
			}
			u := 0
			for _, e := range all {
				units, _, _ := sys.RelationshipContributions(ctx, e.ID, 100)
				u += len(units)
			}
			if u != tc.Expect.Units {
				t.Fatalf("%d units written, %d expected", u, tc.Expect.Units)
			}
		})
	}
}

func basisEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
