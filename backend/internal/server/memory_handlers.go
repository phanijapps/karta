package server

// The memory browse surface (memory-browse, contract 0.5.0): four
// read-only GETs over Alaya through a narrow AlayaReader injected from
// the composition root — this package never imports alaya. Loopback-only
// (guardBrowse runs before the generated wrapper), Cache-Control:
// no-store, status+count logging only (never a query or a record).

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/server/apigen"
)

// AlayaReader is the registry of reads the Memory view needs — the agent's
// own reads, minus the daemon-internal kinds. Wired in cmd/zbotd.
type AlayaReader interface {
	Recall(ctx context.Context, req domain.RecallRequest) (domain.Page[domain.RecallHit], error)
	History(ctx context.Context, id string) ([]domain.MemoryRecord, bool, bool, error) // chain, truncated, found
	FindEntities(ctx context.Context, req domain.EntitySearchRequest) (domain.Page[domain.Entity], error)
	About(ctx context.Context, req domain.ExploreRequest) (domain.Dossier, error)
}

// SetAlayaReader registers the reads (nil = the surface answers 503).
func (s *Server) SetAlayaReader(r AlayaReader) { s.alaya = r }

// browsePrefixes are the loopback-only routes (memory-browse D-MB8).
var browsePrefixes = []string{"/api/memory/records", "/api/knowledge/entities"}

// guardBrowse answers 403 loopback_only on an exposed bind and sets
// Cache-Control: no-store BEFORE the generated wrapper binds anything —
// a malformed request on an exposed bind gets the 403, never a 400.
func guardBrowse(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		browse := false
		for _, p := range browsePrefixes {
			if r.URL.Path == p || strings.HasPrefix(r.URL.Path, p+"/") {
				browse = true
				break
			}
		}
		if !browse {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if exposedBind {
			writeError(w, http.StatusForbidden, "loopback_only", "the memory browse routes are loopback-only; rebind the daemon on a loopback address to browse")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// typedBindingError writes the contract's Error envelope for a generated
// binding failure — every route, so a malformed parameter is a typed 400
// naming the parameter instead of plain text (memory-browse D-MB11).
func typedBindingError(w http.ResponseWriter, r *http.Request, err error) {
	var required *apigen.RequiredParamError
	var format *apigen.InvalidParamFormatError
	switch {
	case errors.As(err, &required):
		writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter "+required.ParamName+" is required")
	case errors.As(err, &format):
		writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter "+format.ParamName+" is malformed")
	default:
		writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), err.Error())
	}
}

// SearchMemoryRecords — GET /api/memory/records.
func (s *Server) SearchMemoryRecords(w http.ResponseWriter, r *http.Request, params apigen.SearchMemoryRecordsParams) {
	if s.alaya == nil {
		writeError(w, http.StatusServiceUnavailable, string(domain.ErrUnavailable), "memory is not available")
		return
	}
	q := strings.TrimSpace(params.Q)
	if q == "" || len(q) > 512 {
		writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter q must be 1–512 characters, not blank")
		return
	}
	req := domain.RecallRequest{Query: q, Limit: 10}
	if params.Kinds != nil && *params.Kinds != "" {
		for _, k := range strings.Split(*params.Kinds, ",") {
			kind := domain.MemoryKind(strings.TrimSpace(k))
			if !kind.Valid() {
				writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter kinds: unknown kind "+strconv.Quote(string(kind)))
				return
			}
			req.Kinds = append(req.Kinds, kind)
		}
	}
	if params.Tags != nil {
		req.Tags = splitCSV(*params.Tags)
	}
	if params.Subject != nil {
		req.Subject = strings.TrimSpace(*params.Subject)
	}
	if params.EntityId != nil {
		req.EntityIDs = []string{strings.TrimSpace(*params.EntityId)}
	}
	req.Since, req.Until = params.Since, params.Until
	if params.Limit != nil {
		if *params.Limit < 1 || *params.Limit > domain.RecallMaxLimit {
			writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter limit must be 1–"+strconv.Itoa(domain.RecallMaxLimit))
			return
		}
		req.Limit = *params.Limit
	}
	page, err := s.alaya.Recall(r.Context(), req)
	if err != nil {
		writeAlayaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, apigen.RecallHitPage{Items: toWireHits(page.Items)})
}

// GetMemoryRecordHistory — GET /api/memory/records/{id}/history.
func (s *Server) GetMemoryRecordHistory(w http.ResponseWriter, r *http.Request, id apigen.MemoryRecordId) {
	if s.alaya == nil {
		writeError(w, http.StatusServiceUnavailable, string(domain.ErrUnavailable), "memory is not available")
		return
	}
	chain, truncated, found, err := s.alaya.History(r.Context(), string(id))
	if err != nil {
		writeAlayaError(w, err)
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, string(domain.ErrNotFound), "memory record "+string(id)+" does not exist")
		return
	}
	writeJSON(w, http.StatusOK, apigen.MemoryHistoryPage{Items: toWireRecords(chain), Truncated: truncated})
}

// SearchKnowledgeEntities — GET /api/knowledge/entities.
func (s *Server) SearchKnowledgeEntities(w http.ResponseWriter, r *http.Request, params apigen.SearchKnowledgeEntitiesParams) {
	if s.alaya == nil {
		writeError(w, http.StatusServiceUnavailable, string(domain.ErrUnavailable), "memory is not available")
		return
	}
	req := domain.EntitySearchRequest{Limit: 20}
	if params.Q != nil {
		req.Prefix = strings.TrimSpace(*params.Q) // blank browses
	}
	if params.Type != nil && *params.Type != "" {
		if !domain.EntityType(*params.Type).Valid() || !domain.EntityType(*params.Type).IsRoot() {
			writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter type must be a root ("+strconv.Quote(*params.Type)+")")
			return
		}
		req.Type = domain.EntityType(*params.Type)
	}
	if params.OntologyType != nil && *params.OntologyType != "" {
		req.OntologyType = domain.EntityType(strings.TrimSpace(*params.OntologyType))
	}
	if params.Limit != nil {
		if *params.Limit < 1 || *params.Limit > domain.RecallMaxLimit {
			writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter limit must be 1–"+strconv.Itoa(domain.RecallMaxLimit))
			return
		}
		req.Limit = *params.Limit
	}
	page, err := s.alaya.FindEntities(r.Context(), req)
	if err != nil {
		writeAlayaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, apigen.EntityPage{Items: toWireEntities(page.Items)})
}

// GetKnowledgeEntity — GET /api/knowledge/entities/{id}: the dossier. A
// nil or non-matching anchor is 404 — never a subject fallback mistaken
// for the entity (memory-browse D-MB9).
func (s *Server) GetKnowledgeEntity(w http.ResponseWriter, r *http.Request, id apigen.EntityId, params apigen.GetKnowledgeEntityParams) {
	if s.alaya == nil {
		writeError(w, http.StatusServiceUnavailable, string(domain.ErrUnavailable), "memory is not available")
		return
	}
	req := domain.ExploreRequest{Target: string(id), Depth: 1, Limit: 10}
	if params.Depth != nil {
		if *params.Depth < 1 || *params.Depth > domain.ExploreMaxDepth {
			writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter depth must be 1–"+strconv.Itoa(domain.ExploreMaxDepth))
			return
		}
		req.Depth = *params.Depth
	}
	if params.Limit != nil {
		if *params.Limit < 1 || *params.Limit > domain.RecallMaxLimit {
			writeError(w, http.StatusBadRequest, string(domain.ErrInvalidInput), "parameter limit must be 1–"+strconv.Itoa(domain.RecallMaxLimit))
			return
		}
		req.Limit = *params.Limit
	}
	d, err := s.alaya.About(r.Context(), req)
	if err != nil {
		writeAlayaError(w, err)
		return
	}
	if d.Entity == nil || d.Entity.ID != string(id) {
		writeError(w, http.StatusNotFound, string(domain.ErrNotFound), "entity "+string(id)+" does not exist")
		return
	}
	writeJSON(w, http.StatusOK, toWireDossier(d))
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ---- domain → wire (the contract's shapes; no field is invented) ----

func toWireProvenance(p domain.MemoryProvenance) apigen.MemoryProvenance {
	out := apigen.MemoryProvenance{Source: apigen.MemoryProvenanceSource(p.Source)}
	if p.SessionID != "" {
		v := p.SessionID
		out.SessionId = &v
	}
	if p.ExecutionID != "" {
		v := p.ExecutionID
		out.ExecutionId = &v
	}
	if p.AgentID != "" {
		v := p.AgentID
		out.AgentId = &v
	}
	out.MessageSeq = p.MessageSeq
	return out
}

func toWireRecord(r domain.MemoryRecord) apigen.MemoryRecord {
	out := apigen.MemoryRecord{
		Id: r.ID, Kind: apigen.MemoryKind(r.Kind), Subject: r.Subject, Content: r.Content,
		Confidence: r.Confidence, Status: apigen.MemoryStatus(r.Status), MentionCount: r.MentionCount,
		Provenance: toWireProvenance(r.Provenance), CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	if len(r.Tags) > 0 {
		tags := r.Tags
		out.Tags = &tags
	}
	if len(r.Entities) > 0 {
		ents := r.Entities
		out.Entities = &ents
	}
	if r.Supersedes != "" {
		v := r.Supersedes
		out.Supersedes = &v
	}
	if r.SupersededBy != "" {
		v := r.SupersededBy
		out.SupersededBy = &v
	}
	out.LastConfirmedAt = r.LastConfirmedAt
	return out
}

func toWireHits(hits []domain.RecallHit) []apigen.RecallHit {
	out := make([]apigen.RecallHit, 0, len(hits))
	for _, h := range hits {
		lanes := make([]apigen.RecallLane, 0, len(h.Lanes))
		for _, l := range h.Lanes {
			lanes = append(lanes, apigen.RecallLane(l))
		}
		out = append(out, apigen.RecallHit{Record: toWireRecord(h.Record), Score: h.Score, Lanes: lanes})
	}
	return out
}

func toWireRecords(recs []domain.MemoryRecord) []apigen.MemoryRecord {
	out := make([]apigen.MemoryRecord, 0, len(recs))
	for _, r := range recs {
		out = append(out, toWireRecord(r))
	}
	return out
}

func toWireEntity(e domain.Entity) apigen.Entity {
	out := apigen.Entity{
		Id: e.ID, Type: string(e.Type), Name: e.Name, NormalizedName: e.NormalizedName,
		Confidence: e.Confidence, MentionCount: e.MentionCount, LastMentionedAt: e.LastMentionedAt,
	}
	if e.OntologyType != "" {
		v := string(e.OntologyType)
		out.OntologyType = &v
	}
	if len(e.Aliases) > 0 {
		al := e.Aliases
		out.Aliases = &al
	}
	return out
}

func toWireEntities(ents []domain.Entity) []apigen.Entity {
	out := make([]apigen.Entity, 0, len(ents))
	for _, e := range ents {
		out = append(out, toWireEntity(e))
	}
	return out
}

func toWireRelationship(rel domain.Relationship) apigen.Relationship {
	out := apigen.Relationship{Id: rel.ID, From: rel.From, To: rel.To, Type: rel.Type, Confidence: rel.Confidence}
	if rel.Provenance.Source != "" {
		p := toWireProvenance(rel.Provenance)
		out.Provenance = &p
	}
	if !rel.CreatedAt.IsZero() {
		t := rel.CreatedAt
		out.CreatedAt = &t
	}
	return out
}

func toWireDossier(d domain.Dossier) apigen.Dossier {
	out := apigen.Dossier{Neighborhood: apigen.Subgraph{
		Entities:      toWireEntities(d.Neighborhood.Nodes),
		Relationships: make([]apigen.Relationship, 0, len(d.Neighborhood.Edges)),
	}}
	for _, e := range d.Neighborhood.Edges {
		out.Neighborhood.Relationships = append(out.Neighborhood.Relationships, toWireRelationship(e))
	}
	if d.Entity != nil {
		e := toWireEntity(*d.Entity)
		out.Entity = &e
	}
	if d.Subject != nil {
		s := *d.Subject
		out.Subject = &s
	}
	out.Records.Items = toWireRecords(d.Records.Items)
	return out
}
