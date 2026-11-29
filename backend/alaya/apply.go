package alaya

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/textutil"
)

// The distiller's single transaction at the service layer
// (knowledge-ontology D-O5, D-O9): validate the extraction against the
// registry with READS, prepare every write, then hand ONE batch to the
// driver, which commits it whole — and emit ONE outcome event.

// DistillationExtraction is the distiller's validated JSON, as the
// model produced it: observations, entities (names + the type the model
// used), relationships (names + type) and proposed types.
type DistillationExtraction struct {
	Observations  []domain.Observation
	Entities      []DistillationEntity
	Relationships []DistillationRelationship
	ProposedTypes []proposedType
}

// DistillationEntity is one extracted entity: the type NAME the model
// used (an accepted key, name or alias, or one of the extraction's own
// proposals).
type DistillationEntity struct {
	Name       string
	Type       string
	Aliases    []string
	Confidence *float64
}

// DistillationRelationship is one extracted relationship by entity names.
type DistillationRelationship struct {
	From string
	To   string
	Type string
}

// ApplyDistillation validates and commits one session's extraction in one
// transaction. Before any write it returns *domain.UndeclaredTypes when
// the extraction uses a type that is neither accepted nor proposed in it
// (the distiller runs its correction completion and calls again). A
// session already distilled is an ErrConflict (re-runs cannot double-
// apply). Exactly one AlayaToolInvoked is emitted, after commit or
// rollback.
func (s *System) ApplyDistillation(ctx context.Context, session string, x DistillationExtraction, host domain.AlayaHostContext) (domain.DistillationOutcome, error) {
	if session == "" {
		return domain.DistillationOutcome{}, domain.NewAlayaError(domain.ErrInvalidInput, "session is required")
	}
	host.SessionID = session
	batch, results, report, err := s.prepareDistillation(ctx, session, x, host)
	if err != nil {
		s.emitOutcome(ctx, host, batch, err)
		return domain.DistillationOutcome{}, err
	}
	out, err := s.storeSnapshot().ApplyDistillation(ctx, batch)
	if err == nil {
		out.Results = results
		out.Proposals = s.proposalAccount(x.ProposedTypes, report)
	}
	s.emitOutcome(ctx, host, batch, err)
	return out, err
}

// prepareDistillation does everything with reads: the proposals (votes,
// promotion, usable types), the entity types (accepted, proposed, or
// undeclared → refusal), the entities (with refinement), the observation
// ops (with an overlay of the entities about to exist), the relationship
// endpoints. It holds s.mu throughout so the registry cannot move under
// it; the driver revalidates inside the transaction anyway.
func (s *System) prepareDistillation(ctx context.Context, session string, x DistillationExtraction, host domain.AlayaHostContext) (domain.DistillationBatch, []domain.RememberResult, proposalReport, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	drv := s.store
	if s.closed || drv == nil {
		return domain.DistillationBatch{}, nil, nil, closedErr
	}
	batch := domain.DistillationBatch{Session: session}
	if marked, _, err := drv.DistilledLocked(ctx, session); err != nil {
		return batch, nil, nil, err
	} else if marked {
		return batch, nil, nil, domain.NewAlayaError(domain.ErrConflict, "session %s is already distilled", session)
	}
	// 1. the proposals — evaluated with reads only: their votes, new
	//    pending rows and promotions accumulate into the batch, and the
	//    report says what each proposed name's dependents carry
	report := proposalReport{}
	registryWrites, _, err := s.applyProposalsLocked(ctx, drv, session, host, x.ProposedTypes, report)
	if err != nil {
		return batch, nil, nil, err
	}
	batch.Votes, batch.NewTypes, batch.Accepts = registryWrites.Votes, registryWrites.NewTypes, registryWrites.Accepts
	// 2. the entity types: accepted, or a proposal's usable type, or undeclared
	usable := map[string]domain.OntologyType{} // by the name the model used
	accepted := s.acceptedKeysLocked(ctx, drv, domain.KindEntity)
	var undeclared []string
	for i := range x.Entities {
		name := x.Entities[i].Type
		if name == "" {
			name = "other"
		}
		if t, found, err := drv.ResolveOntologyType(ctx, domain.KindEntity, name); err != nil {
			return batch, nil, nil, err
		} else if found {
			usable[x.Entities[i].Name] = t
			continue
		}
		if out, ok := report[normalizeTypeName(name)+"|"+string(domain.KindEntity)]; ok && out.Usable.ID != "" {
			usable[x.Entities[i].Name] = out.Usable
			continue
		}
		undeclared = append(undeclared, name)
	}
	if len(undeclared) > 0 {
		return batch, nil, nil, &domain.UndeclaredTypes{Names: undeclared, Accepted: accepted}
	}
	// 3. the entities, with refinement against what exists
	pending := map[string]string{} // normalized name → the id a new entity will have
	now := time.Now().UTC()
	seen := map[string]bool{}
	for i := range x.Entities {
		e := x.Entities[i]
		norm := textutil.NormalizeText(e.Name)
		if norm == "" || seen[norm] {
			continue
		}
		seen[norm] = true
		t := usable[e.Name]
		if existing, found, err := drv.ResolveEntity(ctx, norm); err != nil {
			return batch, nil, nil, err
		} else if found {
			current := t
			if existing.OntologyType != "" {
				if cur, ok, err := drv.ResolveOntologyType(ctx, domain.KindEntity, string(existing.OntologyType)); err != nil {
					return batch, nil, nil, err
				} else if ok {
					current = cur
				}
			}
			t = s.refine(ctx, drv, current, t)
		} else {
			pending[norm] = EntityIDForName(norm)
		}
		root := s.rootOfLocked(ctx, drv, t)
		batch.Entities = append(batch.Entities, domain.EntityUpsert{Name: e.Name, Type: root, OntologyType: domain.EntityType(t.Key), Aliases: e.Aliases, Confidence: e.Confidence})
	}
	// 4. the observations, prepared against the store plus the overlay
	var results []domain.RememberResult
	for _, o := range x.Observations {
		p, err := s.validateObservation(o, host)
		if err != nil {
			return batch, nil, nil, err
		}
		res, op, err := s.prepareObservationWith(ctx, drv, p, host, now, pending)
		if err != nil {
			return batch, nil, nil, err
		}
		results = append(results, res)
		if op != nil {
			batch.Observations = append(batch.Observations, *op)
		}
	}
	// 5. the relationships: endpoints by name against the store or the overlay
	for _, r := range x.Relationships {
		from := s.endpointID(ctx, drv, r.From, pending)
		to := s.endpointID(ctx, drv, r.To, pending)
		if from == "" || to == "" || from == to || !validRelType(r.Type) {
			continue // a dangling or malformed relationship is skipped, as before
		}
		batch.Relationships = append(batch.Relationships, domain.Relationship{From: from, To: to, Type: r.Type,
			Confidence: baseConfidence, Provenance: host.Provenance(), CreatedAt: now})
	}
	return batch, results, report, nil
}

// proposalAccount renders the report as "name: refusal-or-note" lines.
func (s *System) proposalAccount(proposals []proposedType, report proposalReport) []string {
	var lines []string
	for _, p := range proposals {
		out, ok := report[normalizeTypeName(p.Name)+"|"+strings.ToLower(strings.TrimSpace(p.Kind))]
		if !ok {
			continue
		}
		switch {
		case out.Refusal != "":
			lines = append(lines, normalizeTypeName(p.Name)+": "+out.Refusal)
		case len(out.Notes) > 0:
			lines = append(lines, normalizeTypeName(p.Name)+": "+strings.Join(out.Notes, ", "))
		}
	}
	return lines
}

// validateObservation is Remember's validation (one observation).
func (s *System) validateObservation(o domain.Observation, host domain.AlayaHostContext) (preparedObservation, error) {
	if !o.Kind.Valid() {
		return preparedObservation{}, domain.NewAlayaError(domain.ErrInvalidInput, "unknown kind %q", o.Kind)
	}
	if strings.TrimSpace(o.Content) == "" {
		return preparedObservation{}, domain.NewAlayaError(domain.ErrInvalidInput, "observation content must not be empty")
	}
	conf := baseConfidence
	if o.Confidence != nil {
		conf = domain.Clamp01(*o.Confidence)
	}
	subject := o.Subject
	if subject == "" {
		subject = defaultSubject
	}
	norm := textutil.NormalizeText(o.Content)
	return preparedObservation{obs: o, subject: subject, conf: conf, norm: norm,
		identity: domain.ContributionIdentity(host.Source, host.SessionID, host.ExecutionID, host.MessageSeq, subject, o.Kind, norm)}, nil
}

func (s *System) endpointID(ctx context.Context, drv driver, name string, pending map[string]string) string {
	if e, found, err := drv.ResolveEntity(ctx, name); err == nil && found {
		return e.ID
	}
	return pending[textutil.NormalizeText(name)]
}

// acceptedKeysLocked lists the accepted keys of a kind (the refusal's
// "accepted:" list and the correction's choices).
func (s *System) acceptedKeysLocked(ctx context.Context, drv driver, kind domain.OntologyKind) []string {
	page, err := drv.ListOntologyTypes(ctx, string(kind), string(domain.TypeAccepted), 500, "")
	if err != nil {
		return nil
	}
	keys := []string{}
	for _, t := range page.Items {
		keys = append(keys, t.Key)
	}
	return keys
}

// rootOfLocked walks a type's ancestors to its root.
func (s *System) rootOfLocked(ctx context.Context, drv driver, t domain.OntologyType) domain.EntityType {
	chain, err := drv.OntologyAncestors(ctx, t.ID)
	if err != nil || len(chain) == 0 {
		return domain.EntityOther
	}
	root := chain[len(chain)-1]
	if r, _, found, err := drv.GetOntologyType(ctx, root); err == nil && found {
		return domain.EntityType(r.Key)
	}
	return domain.EntityOther
}

// emitOutcome publishes the batch's ONE event (best-effort): the logical
// operation `apply_distillation`, its outcome, the affected ids.
func (s *System) emitOutcome(ctx context.Context, host domain.AlayaHostContext, batch domain.DistillationBatch, err error) {
	ids := []string{}
	for _, e := range batch.Entities {
		ids = append(ids, e.Name)
	}
	for _, op := range batch.Observations {
		if op.Create != nil {
			ids = append(ids, op.Create.ID)
		}
	}
	for _, r := range batch.Relationships {
		ids = append(ids, r.Type)
	}
	outcome, code := "success", ""
	if err != nil {
		outcome = "error"
		var ce *domain.AlayaError
		if errors.As(err, &ce) {
			code = string(ce.Code)
		}
	}
	s.emit(ctx, "apply_distillation", outcome, code, ids, host)
}

// EntityIDForName is the deterministic id an entity with this normalized
// name gets (the driver's formula; the batch's overlay uses it).
func EntityIDForName(norm string) string {
	sum := sha256.Sum256([]byte(norm))
	return "ent_" + hex.EncodeToString(sum[:])[:20]
}
