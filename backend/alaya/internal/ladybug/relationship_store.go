package ladybug

// The relationship evidence (distill-relations, schema v6): the
// contribution ledger beside `Relates`. One corroboration unit per edge
// per session (distilled) or per execution (an agent's connect); the
// identity is checked BEFORE any confidence convergence, so a retry or a
// re-execution never inflates support. Engine facts this file relies on
// (proven 2026-11-30): a contribution is created only through
// `MATCH ()-[r:Relates {id}]->() CREATE (c …)` (a relationship table
// cannot be matched as a node pattern; a missing edge is a silent no-op
// the read-back count detects); a duplicate primary key is a runtime
// error; there is no secondary index — the lookup is the bounded scan.

import (
	"context"
	"sort"
	"strings"
	"time"

	"zbot/backend/internal/domain"
)

// contributionColumns are the ledger row's columns (rel_id is the edge's).
const contributionColumns = "c.id AS id, c.rel_id AS rel_id, c.source AS source, c.session_id AS session_id, c.execution_id AS execution_id, c.agent_id AS agent_id, c.record_ids AS record_ids, c.basis AS basis, c.requested_type AS requested_type, c.asserted_from AS asserted_from, c.asserted_to AS asserted_to, c.created_at AS created_at"

// contributionID derives a unit's id: a distilled unit from the edge and
// the session, an agent's from the edge and the host execution (a call
// without an execution is its own, non-deduplicated unit — its own
// timestamp and a nonce make the id unique).
func contributionID(relID string, c *domain.RelationshipContribution) string {
	switch {
	case c.Provenance.Source == domain.SourceDistiller:
		return "distiller:" + hashHex(relID+"|"+c.Provenance.SessionID, 32)
	case c.Provenance.ExecutionID != "":
		return "agent:" + hashHex(relID+"|"+c.Provenance.ExecutionID, 32)
	default:
		return "agent:" + hashHex(relID+"|"+c.Provenance.ExecutionID+"|"+c.CreatedAt.Format(time.RFC3339Nano), 32)
	}
}

// contributionExistsLocked is the identity check inside a transaction.
func (d *Driver) contributionExistsLocked(ctx context.Context, id string) (bool, error) {
	rows, err := d.queryRowsLocked(ctx, "MATCH (c:RelationshipContribution {id: $id}) RETURN count(c) AS n", map[string]any{"id": id})
	if err != nil {
		return false, err
	}
	return len(rows) == 1 && asInt64(rows[0]["n"]) == 1, nil
}

// addContributionLocked appends a unit to an EXISTING edge (the match is
// the edge; a missing edge would be a silent no-op — the read-back count
// turns that into an error, so an orphan is impossible).
func (d *Driver) addContributionLocked(ctx context.Context, relID string, c *domain.RelationshipContribution, now time.Time) error {
	if c.ID == "" {
		c.ID = contributionID(relID, c)
	}
	c.RelID, c.CreatedAt = relID, now
	// this engine cannot bind an EMPTY list value: a unit without records
	// (an agent's assertion) omits the property (it reads back as no ids)
	args := map[string]any{"rel": relID, "id": c.ID, "source": string(c.Provenance.Source), "session_id": c.Provenance.SessionID,
		"execution_id": c.Provenance.ExecutionID, "agent_id": c.Provenance.AgentID, "basis": c.Basis,
		"requested_type": c.RequestedType, "asserted_from": c.AssertedFrom, "asserted_to": c.AssertedTo, "created_at": now}
	stmt := `
		MATCH ()-[r:Relates {id: $rel}]->()
		CREATE (c:RelationshipContribution {id: $id, rel_id: $rel, source: $source, session_id: $session_id, execution_id: $execution_id,
		                                   agent_id: $agent_id, basis: $basis, requested_type: $requested_type,
		                                   asserted_from: $asserted_from, asserted_to: $asserted_to, created_at: $created_at})`
	if len(c.RecordIDs) > 0 {
		stmt = `
		MATCH ()-[r:Relates {id: $rel}]->()
		CREATE (c:RelationshipContribution {id: $id, rel_id: $rel, source: $source, session_id: $session_id, execution_id: $execution_id,
		                                   agent_id: $agent_id, record_ids: $record_ids, basis: $basis, requested_type: $requested_type,
		                                   asserted_from: $asserted_from, asserted_to: $asserted_to, created_at: $created_at})`
		args["record_ids"] = c.RecordIDs
	}
	if err := d.execLocked(ctx, stmt, args); err != nil {
		return err
	}
	rows, err := d.queryRowsLocked(ctx, "MATCH (c:RelationshipContribution {id: $id}) RETURN count(c) AS n", map[string]any{"id": c.ID})
	if err != nil {
		return err
	}
	if len(rows) == 0 || asInt64(rows[0]["n"]) != 1 {
		return domain.NewAlayaError(domain.ErrInvalidInput, "relationship %s does not exist — no contribution recorded", relID)
	}
	return nil
}

// observeLocked is the heart of both write paths: find or create the
// edge, then record the unit — converging the confidence ONLY for a unit
// that is new. A unit that already exists (a retry, a re-execution) writes
// nothing and converges nothing.
func (d *Driver) observeLocked(ctx context.Context, rel *domain.Relationship, unit *domain.RelationshipContribution, now time.Time) (domain.Relationship, bool, error) {
	rows, err := d.queryRowsLocked(ctx, "MATCH (a:Entity {id: $from})-[r:Relates {type: $type}]->(b:Entity {id: $to}) RETURN "+relColumns+" LIMIT 1",
		map[string]any{"from": rel.From, "to": rel.To, "type": rel.Type})
	if err != nil {
		return domain.Relationship{}, false, err
	}
	if len(rows) > 0 {
		existing := rowToRelationship(rows[0])
		if unit != nil {
			if unit.ID == "" {
				unit.ID = contributionID(existing.ID, unit)
			}
			if exists, err := d.contributionExistsLocked(ctx, unit.ID); err != nil {
				return domain.Relationship{}, false, err
			} else if exists {
				return existing, false, nil // the same unit again: no write, no convergence
			}
			existing.Confidence = domain.ConvergeConfidence(existing.Confidence, domain.DefaultConfidenceAlpha)
			if err := d.execLocked(ctx, "MATCH ()-[r:Relates {id: $id}]->() SET r.confidence = $confidence",
				map[string]any{"id": existing.ID, "confidence": existing.Confidence}); err != nil {
				return domain.Relationship{}, false, err
			}
			if err := d.addContributionLocked(ctx, existing.ID, unit, now); err != nil {
				return domain.Relationship{}, false, err
			}
			return existing, true, nil
		}
		existing.Confidence = domain.ConvergeConfidence(existing.Confidence, domain.DefaultConfidenceAlpha)
		if err := d.execLocked(ctx, "MATCH ()-[r:Relates {id: $id}]->() SET r.confidence = $confidence",
			map[string]any{"id": existing.ID, "confidence": existing.Confidence}); err != nil {
			return domain.Relationship{}, false, err
		}
		return existing, true, nil
	}
	// A MATCH that finds nothing makes CREATE a silent no-op in this
	// engine — a dangling endpoint must be an error inside the batch.
	for _, end := range []string{rel.From, rel.To} {
		rows, err := d.queryRowsLocked(ctx, "MATCH (e:Entity {id: $id}) RETURN count(e) AS n", map[string]any{"id": end})
		if err != nil {
			return domain.Relationship{}, false, err
		}
		if len(rows) == 0 || asInt64(rows[0]["n"]) != 1 {
			return domain.Relationship{}, false, domain.NewAlayaError(domain.ErrInvalidInput, "relationship endpoint %s does not exist", end)
		}
	}
	rel.ID = newRelID(rel.From, rel.To, rel.Type)
	rel.CreatedAt = now
	if err := d.execLocked(ctx, `
		MATCH (a:Entity {id: $from}), (b:Entity {id: $to})
		CREATE (a)-[:Relates {id: $id, type: $type, confidence: $confidence, source: $source, session_id: $session_id,
		                      execution_id: $execution_id, agent_id: $agent_id, created_at: $created_at}]->(b)`,
		map[string]any{"from": rel.From, "to": rel.To, "id": rel.ID, "type": rel.Type, "confidence": rel.Confidence,
			"source": string(rel.Provenance.Source), "session_id": rel.Provenance.SessionID,
			"execution_id": rel.Provenance.ExecutionID, "agent_id": rel.Provenance.AgentID, "created_at": now}); err != nil {
		return domain.Relationship{}, false, err
	}
	if unit != nil {
		if err := d.addContributionLocked(ctx, rel.ID, unit, now); err != nil {
			return domain.Relationship{}, false, err
		}
	}
	return *rel, true, nil
}

// connectRelationshipLocked is the distillation batch's edge write with its
// unit (same index in the batch).
func (d *Driver) connectRelationshipLocked(ctx context.Context, rel *domain.Relationship, unit *domain.RelationshipContribution, now time.Time) (domain.Relationship, error) {
	got, _, err := d.observeLocked(ctx, rel, unit, now)
	return got, err
}

// ConnectObserved is the agent's `knowledge_connect` in ONE transaction
// (distill-relations D-R2, D-R5): the verb must be an accepted relation
// type (typed refusal with the accepted list), an `ent_…` reference must
// resolve (never a new entity named by an id), a NAME miss creates the
// endpoint under `other`; then the edge and the unit. The committed
// endpoint ids are returned (the event's affected ids).
func (d *Driver) ConnectObserved(ctx context.Context, req domain.ConnectRequest, host domain.AlayaHostContext) (domain.Relationship, []string, error) {
	var rel domain.Relationship
	var created []string
	err := d.withTx(ctx, func() error {
		created = created[:0]
		// the verb: accepted relation keys, names or aliases only
		typ, found, err := d.resolveOntologyTypeLocked(ctx, domain.KindRelation, req.Type)
		if err != nil {
			return err
		}
		if !found {
			return domain.NewAlayaError(domain.ErrInvalidInput, "relation type %q is not accepted; accepted: %s", req.Type, strings.Join(d.relationKeysLocked(ctx), ", "))
		}
		from, err := d.endpointForConnectLocked(ctx, req.From, host, &created)
		if err != nil {
			return err
		}
		to, err := d.endpointForConnectLocked(ctx, req.To, host, &created)
		if err != nil {
			return err
		}
		rel = domain.Relationship{From: from, To: to, Type: typ.Key, Confidence: domain.BasisConfidence(domain.BasisAgentAssertion), Provenance: host.Provenance()}
		unit := &domain.RelationshipContribution{Provenance: host.Provenance(), Basis: domain.BasisAgentAssertion, AssertedFrom: from, AssertedTo: to}
		got, _, err := d.observeLocked(ctx, &rel, unit, time.Now().UTC())
		rel = got
		return err
	})
	if err != nil {
		return domain.Relationship{}, nil, err
	}
	return rel, created, nil
}

// relationKeysLocked lists the accepted relation keys (the refusal's list).
func (d *Driver) relationKeysLocked(ctx context.Context) []string {
	rows, err := d.queryRowsLocked(ctx, "MATCH (t:OntologyType) WHERE t.kind = $kind AND t.status = $status RETURN t.key AS key ORDER BY t.key", map[string]any{"kind": string(domain.KindRelation), "status": string(domain.TypeAccepted)})
	if err != nil {
		return nil
	}
	keys := []string{}
	for _, r := range rows {
		keys = append(keys, asString(r["key"]))
	}
	return keys
}

// endpointForConnectLocked resolves an endpoint: an id must resolve (a
// dangling reference is an error, never a new entity named by an id); a
// name or alias resolves or is created under `other` (compatibility).
func (d *Driver) endpointForConnectLocked(ctx context.Context, ref string, host domain.AlayaHostContext, created *[]string) (string, error) {
	e, found, err := d.resolveEntityLocked(ctx, ref)
	if err != nil {
		return "", err
	}
	if found {
		return e.ID, nil
	}
	if strings.HasPrefix(ref, "ent_") {
		return "", domain.NewAlayaError(domain.ErrInvalidInput, "entity %s does not exist (an id is never created as a name)", ref)
	}
	now := time.Now().UTC()
	got, err := d.upsertEntityLocked(ctx, domain.EntityUpsert{Name: ref, Type: domain.EntityOther, OntologyType: domain.EntityOther}, now)
	if err != nil {
		return "", err
	}
	*created = append(*created, got.ID)
	return got.ID, nil
}

// resolveEntityLocked is ResolveEntity for a transaction body.
func (d *Driver) resolveEntityLocked(ctx context.Context, ref string) (domain.Entity, bool, error) {
	rows, err := d.queryRowsLocked(ctx, "MATCH (e:Entity {id: $id}) RETURN "+entityColumns+" LIMIT 1", map[string]any{"id": ref})
	if err != nil {
		return domain.Entity{}, false, err
	}
	if len(rows) == 0 {
		rows, err = d.queryRowsLocked(ctx, "MATCH (e:Entity {normalized_name: $n}) RETURN "+entityColumns+" LIMIT 1", map[string]any{"n": strings.ToLower(strings.TrimSpace(ref))})
		if err != nil {
			return domain.Entity{}, false, err
		}
	}
	if len(rows) == 0 {
		rows, err = d.queryRowsLocked(ctx, "MATCH (e:Entity) WHERE $ref IN e.aliases RETURN "+entityColumns+" LIMIT 1", map[string]any{"ref": strings.ToLower(strings.TrimSpace(ref))})
		if err != nil {
			return domain.Entity{}, false, err
		}
	}
	if len(rows) == 0 {
		return domain.Entity{}, false, nil
	}
	return rowToEntity(rows[0]), true, nil
}

// GetRelationship reads one edge by id.
func (d *Driver) GetRelationship(ctx context.Context, id string) (domain.Relationship, bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.getRelationshipLocked(ctx, id)
}

func (d *Driver) getRelationshipLocked(ctx context.Context, id string) (domain.Relationship, bool, error) {
	rows, err := d.queryRowsLocked(ctx, "MATCH (a:Entity)-[r:Relates {id: $id}]->(b:Entity) RETURN "+relColumns+" LIMIT 1", map[string]any{"id": id})
	if err != nil || len(rows) == 0 {
		return domain.Relationship{}, false, err
	}
	return rowToRelationship(rows[0]), true, nil
}

// ListRelationshipContributions pages a relationship's units, newest first
// (ties by id), `limit+1` fetched to learn `truncated` (the bounded scan —
// there is no secondary index in this engine).
func (d *Driver) ListRelationshipContributions(ctx context.Context, relID string, limit int) ([]domain.RelationshipContribution, bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.listContributionsLocked(ctx, relID, limit)
}

func (d *Driver) listContributionsLocked(ctx context.Context, relID string, limit int) ([]domain.RelationshipContribution, bool, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := d.queryRowsLocked(ctx, "MATCH (c:RelationshipContribution {rel_id: $rel}) RETURN "+contributionColumns+" ORDER BY c.created_at DESC, c.id LIMIT $lim",
		map[string]any{"rel": relID, "lim": limit + 1})
	if err != nil {
		return nil, false, err
	}
	truncated := len(rows) > limit
	if truncated {
		rows = rows[:limit]
	}
	out := make([]domain.RelationshipContribution, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToContribution(r))
	}
	return out, truncated, nil
}

// ListRelationships returns up to `limit` edges (bounded, deterministic
// order: created_at then id) with their summaries filled — the graph's
// edge list for reads that need every edge (counts, exports).
func (d *Driver) ListRelationships(ctx context.Context, limit int) ([]domain.Relationship, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	rows, err := d.queryRowsLocked(ctx, "MATCH (a:Entity)-[r:Relates]->(b:Entity) RETURN "+relColumns+" ORDER BY r.created_at, r.id LIMIT $lim", map[string]any{"lim": limit})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Relationship, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToRelationship(r))
	}
	if err := d.fillRelationshipSummaryLocked(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// FillRelationshipSummary completes relationships with their derived
// summary: distinct non-empty sessions over the contributions and the
// creating provenance, the basis mix (`unrecorded` for a legacy edge),
// first/last support, and the type's registry status by the STORED key —
// ONE contributions query and ONE registry read for the whole set.
func (d *Driver) FillRelationshipSummary(ctx context.Context, rels []domain.Relationship) error {
	if len(rels) == 0 {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.fillRelationshipSummaryLocked(ctx, rels)
}

func (d *Driver) fillRelationshipSummaryLocked(ctx context.Context, rels []domain.Relationship) error {
	ids := make([]string, 0, len(rels))
	for _, r := range rels {
		ids = append(ids, r.ID)
	}
	crows, err := d.queryRowsLocked(ctx, "MATCH (c:RelationshipContribution) WHERE c.rel_id IN $ids RETURN c.rel_id AS rel_id, c.session_id AS session_id, c.basis AS basis, c.created_at AS created_at", map[string]any{"ids": ids})
	if err != nil {
		return err
	}
	trows, err := d.queryRowsLocked(ctx, "MATCH (t:OntologyType) WHERE t.kind = $kind RETURN t.key AS key, t.status AS status, t.definition AS def", map[string]any{"kind": string(domain.KindRelation)})
	if err != nil {
		return err
	}
	statusByKey := map[string]domain.OntologyType{}
	for _, r := range trows {
		statusByKey[asString(r["key"])] = domain.OntologyType{Status: domain.OntologyStatus(asString(r["status"])), Definition: asString(r["def"])}
	}
	byRel := map[string][]map[string]any{}
	for _, r := range crows {
		byRel[asString(r["rel_id"])] = append(byRel[asString(r["rel_id"])], r)
	}
	for i := range rels {
		r := &rels[i]
		sessions := map[string]bool{}
		basis := map[string]int{}
		first, last := r.CreatedAt, r.CreatedAt
		if r.Provenance.SessionID != "" {
			sessions[r.Provenance.SessionID] = true
		}
		units := byRel[r.ID]
		if len(units) == 0 {
			basis[domain.BasisUnrecorded] = 1
		}
		for _, u := range units {
			if s := asString(u["session_id"]); s != "" {
				sessions[s] = true
			}
			basis[asString(u["basis"])]++
			if t, _ := asTime(u["created_at"]); !t.IsZero() && (first.IsZero() || t.Before(first)) {
				first = t
			}
			if t, _ := asTime(u["created_at"]); !t.IsZero() && t.After(last) {
				last = t
			}
		}
		r.Support = len(sessions)
		r.Basis = basis
		r.FirstSupportedAt, r.LastSupportedAt = first, last
		if t, ok := statusByKey[r.Type]; ok {
			r.TypeStatus, r.TypeDefinition = string(t.Status), t.Definition
		} else {
			r.TypeStatus = domain.TypeStatusUnregistered
		}
	}
	return nil
}

// RecordsFor hydrates the first `max` DISTINCT record ids in page order
// (each contribution's ids sorted), by one query.
func (d *Driver) RecordsFor(ctx context.Context, units []domain.RelationshipContribution, max int) (map[string]domain.MemoryRecord, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	seen := map[string]bool{}
	var ids []string
	for i := range units {
		sorted := append([]string(nil), units[i].RecordIDs...)
		sort.Strings(sorted)
		units[i].RecordIDs = sorted
		for _, id := range sorted {
			if !seen[id] && len(ids) < max {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	out := map[string]domain.MemoryRecord{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := d.queryRowsLocked(ctx, "MATCH (m:Memory) WHERE m.id IN $ids RETURN "+memoryColumns+" ORDER BY m.id", map[string]any{"ids": ids})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		rec := rowToRecord(r)
		out[rec.ID] = rec
	}
	return out, nil
}

// EntityClaimants lists the DISTINCT stored entity ids a spelling claims —
// by canonical name first, then by alias across ALL rows (the read-path
// resolver returns the first hit; the declaration resolver needs every
// claimant to refuse ambiguity).
func (d *Driver) EntityClaimants(ctx context.Context, spellings []string) (map[string]domain.EntityClaims, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := map[string]domain.EntityClaims{}
	for _, s := range spellings {
		n := strings.ToLower(strings.TrimSpace(s))
		if n == "" {
			continue
		}
		c := domain.EntityClaims{}
		rows, err := d.queryRowsLocked(ctx, "MATCH (e:Entity {normalized_name: $n}) RETURN e.id AS id", map[string]any{"n": n})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			c.Canonical = append(c.Canonical, asString(r["id"]))
		}
		rows, err = d.queryRowsLocked(ctx, "MATCH (e:Entity) WHERE $n IN e.aliases RETURN e.id AS id", map[string]any{"n": n})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			c.Aliases = append(c.Aliases, asString(r["id"]))
		}
		out[s] = c
	}
	return out, nil
}

func rowToContribution(row map[string]any) domain.RelationshipContribution {
	c := domain.RelationshipContribution{
		ID: asString(row["id"]), RelID: asString(row["rel_id"]),
		Provenance: domain.MemoryProvenance{Source: domain.MemorySource(asString(row["source"])), SessionID: asString(row["session_id"]), ExecutionID: asString(row["execution_id"]), AgentID: asString(row["agent_id"])},
		RecordIDs:  asStrings(row["record_ids"]), Basis: asString(row["basis"]), RequestedType: asString(row["requested_type"]),
		AssertedFrom: asString(row["asserted_from"]), AssertedTo: asString(row["asserted_to"]),
	}
	c.CreatedAt, _ = asTime(row["created_at"])
	return c
}
