package main

// `zbotd --home <fresh> --seed-memory <file>` — the fixture seed for the
// client conformance suite (memory-browse): a JSON file of sessions with
// observations, entities and relationships, written through the REAL
// distillation path (ApplyDistillation) so the fixture's memory looks
// exactly like a distilled one. Composition-side only (cmd/zbotd may
// import alaya); refuses a home that already has an alaya database.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"zbot/backend/alaya"
	"zbot/backend/internal/domain"
)

type seedFile struct {
	Sessions []seedSession `json:"sessions"`
}

type seedSession struct {
	ID            string               `json:"id"`
	Observations  []domain.Observation `json:"observations"`
	Entities      []seedEntity         `json:"entities"`
	Relationships []seedRelationship   `json:"relationships"`
	CreatedAt     *time.Time           `json:"created_at,omitempty"`
}

type seedEntity struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Aliases []string `json:"aliases,omitempty"`
}

type seedRelationship struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"`
}

// seedMemory writes the seed and returns nil (the caller exits 0). It
// refuses a home whose alaya database already has records — a seed is
// for a fresh fixture home, never an operator's.
func seedMemory(ctx context.Context, sys *alaya.System, alayaDir, file string) error {
	if entries, err := os.ReadDir(filepath.Join(alayaDir, "db")); err == nil && len(entries) > 0 { // alaya's database is the db/ directory
		return fmt.Errorf("--seed-memory: %s already has an alaya database (the seed is for a fresh fixture home)", alayaDir)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("--seed-memory: %w", err)
	}
	var sf seedFile
	if err := json.Unmarshal(raw, &sf); err != nil {
		return fmt.Errorf("--seed-memory: %s: %w", file, err)
	}
	for _, s := range sf.Sessions {
		if s.ID == "" {
			return fmt.Errorf("--seed-memory: a session without an id")
		}
		x := alaya.DistillationExtraction{Observations: s.Observations}
		for _, e := range s.Entities {
			x.Entities = append(x.Entities, alaya.DistillationEntity{Name: e.Name, Type: e.Type, Aliases: e.Aliases})
		}
		for _, r := range s.Relationships {
			x.Relationships = append(x.Relationships, alaya.DistillationRelationship{From: r.From, To: r.To, Type: r.Type})
		}
		host := domain.AlayaHostContext{Source: domain.SourceDistiller, SessionID: s.ID, AgentID: "distiller"}
		if _, err := sys.ApplyDistillation(ctx, s.ID, x, host); err != nil {
			return fmt.Errorf("--seed-memory: session %s: %w", s.ID, err)
		}
	}
	return nil
}
