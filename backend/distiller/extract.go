package distiller

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"zbot/backend/alaya"
	"zbot/backend/internal/domain"
)

// The extraction contract's parsing and bounds (knowledge-ontology
// D-O5): four arrays — observations, entities, relationships and
// proposed_types — validated here for shape and count; the ontology
// validates the types (alaya), never this file.

// extraction is the model's JSON.
type extraction struct {
	Observations []domain.Observation `json:"observations"`
	Entities     []struct {
		Name    string   `json:"name"`
		Type    string   `json:"type"`
		Aliases []string `json:"aliases"`
	} `json:"entities"`
	Relationships []struct {
		From string `json:"from"`
		To   string `json:"to"`
		Type string `json:"type"`
	} `json:"relationships"`
	// ProposedTypes is the fourth array (an omitted array reads as empty).
	ProposedTypes []alaya.ProposedType `json:"proposed_types"`
}

// toExtraction maps the JSON onto alaya's DistillationExtraction: entity
// types are the NAMES the model used (alaya resolves them against the
// registry — never a collapse here); relationships keep their names.
func (x *extraction) toExtraction(sess Session) alaya.DistillationExtraction {
	out := alaya.DistillationExtraction{Observations: x.Observations, ProposedTypes: x.ProposedTypes}
	for _, e := range x.Entities {
		out.Entities = append(out.Entities, alaya.DistillationEntity{Name: e.Name, Type: e.Type, Aliases: e.Aliases})
	}
	for _, r := range x.Relationships {
		out.Relationships = append(out.Relationships, alaya.DistillationRelationship{From: r.From, To: r.To, Type: r.Type})
	}
	return out
}

// proposalNotes lists the proposals the registry refused or capped, for
// the pass log (read from the correction path; the outcome carries the
// full account).
func (x *extraction) proposalNotes() []string {
	var notes []string
	for _, p := range x.ProposedTypes {
		if p.Definition == "" {
			notes = append(notes, p.Name+": no definition")
		}
	}
	return notes
}

// extract runs one completion and bounds the output. A malformed object
// fails the attempt; dropping more than half the observations means the
// extraction is garbage.
func (d *Distiller) extract(ctx context.Context, settings Settings, prompt, input string) (*extraction, error) {
	raw, err := d.llm.Complete(ctx, settings.Provider, settings.Model, prompt, input)
	if err != nil {
		return nil, fmt.Errorf("llm: %w", err)
	}
	jsonStr := strings.TrimSpace(raw)
	if idx := strings.Index(jsonStr, "{"); idx > 0 {
		jsonStr = jsonStr[idx:]
	}
	if idx := strings.LastIndex(jsonStr, "}"); idx >= 0 {
		jsonStr = jsonStr[:idx+1]
	}
	var out extraction
	if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	if len(out.Observations) > 20 {
		out.Observations = out.Observations[:20]
	}
	valid := out.Observations[:0]
	dropped := 0
	for _, o := range out.Observations {
		if !o.Kind.Valid() || strings.TrimSpace(o.Content) == "" {
			dropped++
			continue
		}
		if len(o.Tags) > 8 {
			o.Tags = o.Tags[:8]
		}
		valid = append(valid, o)
	}
	if len(out.Observations) > 0 && dropped*2 > len(out.Observations) {
		return nil, fmt.Errorf("extraction invalid: %d/%d observations failed schema validation", dropped, len(out.Observations))
	}
	out.Observations = valid
	if len(out.Entities) > 20 {
		out.Entities = out.Entities[:20]
	}
	if len(out.Relationships) > 20 {
		out.Relationships = out.Relationships[:20]
	}
	if len(out.ProposedTypes) > domain.MaxProposalsPerSession {
		out.ProposedTypes = out.ProposedTypes[:domain.MaxProposalsPerSession]
	}
	return &out, nil
}

// renderTranscript renders the newest N messages as role: content lines.
func renderTranscript(msgs []SessionMessage, newest int) string {
	if len(msgs) > newest {
		msgs = msgs[len(msgs)-newest:]
	}
	var b strings.Builder
	for _, m := range msgs {
		fmt.Fprintf(&b, "%s: %s\n", strings.ToUpper(m.Role), m.Content)
	}
	if b.Len() == 0 {
		b.WriteString("(empty session)")
	}
	return b.String()
}
