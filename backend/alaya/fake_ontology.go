package alaya

import (
	"context"
	"sort"
	"strings"
	"time"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/textutil"
)

// The fake driver's ontology registry: the same rows the LadybugDB
// driver keeps, in memory, seeded like the real one — so the service
// layer's rules are tested on the fake exactly as they run on the engine.
type fakeOntology struct {
	types     map[string]*domain.OntologyType // by id
	proposals map[string]*domain.TypeProposal // by id (type|session)
}

func newFakeOntology() *fakeOntology {
	o := &fakeOntology{types: map[string]*domain.OntologyType{}, proposals: map[string]*domain.TypeProposal{}}
	now := time.Now().UTC()
	for _, t := range ontologyRoots {
		cp := t
		cp.ID = string(t.Kind) + ":" + t.Key
		cp.Status, cp.Origin, cp.DecidedBy, cp.Revision = domain.TypeAccepted, domain.OriginSeed, "seed", 1
		cp.CreatedAt, cp.UpdatedAt = now, now
		o.types[cp.ID] = &cp
	}
	return o
}

// ontologyRoots mirrors the driver's seed (the same definitions).
var ontologyRoots = []domain.OntologyType{
	{Kind: domain.KindEntity, Key: "person", Name: "person", Definition: "A human being."},
	{Kind: domain.KindEntity, Key: "project", Name: "project", Definition: "A sustained piece of work with a goal — a codebase, a document, a plan."},
	{Kind: domain.KindEntity, Key: "tool", Name: "tool", Definition: "Software or an instrument used to do work."},
	{Kind: domain.KindEntity, Key: "organization", Name: "organization", Definition: "A company, team, institution or other group.", Aliases: []string{"org"}},
	{Kind: domain.KindEntity, Key: "place", Name: "place", Definition: "A location — a city, a country, a building.", Aliases: []string{"location"}},
	{Kind: domain.KindEntity, Key: "concept", Name: "concept", Definition: "An idea, a technology, a topic or a field."},
	{Kind: domain.KindEntity, Key: "other", Name: "other", Definition: "Deliberately unclassified: a file, an event, an artifact, a role."},
	{Kind: domain.KindRelation, Key: "member_of", Name: "member_of", Definition: "X is a member of the group Y."},
	{Kind: domain.KindRelation, Key: "author_of", Name: "author_of", Definition: "X created Y — a work, a commit, a document."},
	{Kind: domain.KindRelation, Key: "located_in", Name: "located_in", Definition: "X is physically or administratively in Y."},
	{Kind: domain.KindRelation, Key: "part_of", Name: "part_of", Definition: "X is a component of Y."},
	{Kind: domain.KindRelation, Key: "uses", Name: "uses", Definition: "X uses Y as a tool or a dependency."},
	{Kind: domain.KindRelation, Key: "created", Name: "created", Definition: "X brought Y into existence."},
	{Kind: domain.KindRelation, Key: "prefers", Name: "prefers", Definition: "X favors Y over the alternatives."},
	{Kind: domain.KindRelation, Key: "works_on", Name: "works_on", Definition: "X actively works on Y."},
	{Kind: domain.KindRelation, Key: "owns", Name: "owns", Definition: "X possesses, or is responsible for, Y."},
	{Kind: domain.KindRelation, Key: "related_to", Name: "related_to", Definition: "An association with no more specific accepted relation."},
}

func (f *fakeDriver) ListOntologyTypes(ctx context.Context, kind, status string, limit int, cursor string) (domain.OntologyTypePage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	o := f.ontologyLocked()
	var list []domain.OntologyType
	for _, t := range o.types {
		if (kind == "" || string(t.Kind) == kind) && (status == "" || string(t.Status) == status) {
			cp := *t
			f.fillCountsLocked(&cp)
			list = append(list, cp)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	if cursor != "" {
		for i, t := range list {
			if t.ID > cursor {
				list = list[i:]
				goto cut
			}
		}
		list = nil
	}
cut:
	page := domain.OntologyTypePage{Items: []domain.OntologyType{}}
	for _, t := range list {
		if len(page.Items) == limit {
			page.NextCursor = page.Items[limit-1].ID
			break
		}
		page.Items = append(page.Items, t)
	}
	return page, nil
}

func (f *fakeDriver) GetOntologyType(ctx context.Context, id string) (domain.OntologyType, []domain.TypeProposal, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o := f.ontologyLocked()
	t, ok := o.types[id]
	if !ok {
		return domain.OntologyType{}, nil, false, nil
	}
	cp := *t
	f.fillCountsLocked(&cp)
	var props []domain.TypeProposal
	for _, p := range o.proposals {
		if p.TypeKey == id {
			props = append(props, *p)
		}
	}
	sort.Slice(props, func(i, j int) bool { return props[i].CreatedAt.Before(props[j].CreatedAt) })
	return cp, props, true, nil
}

func (f *fakeDriver) ResolveOntologyType(ctx context.Context, kind domain.OntologyKind, nameOrAlias string) (domain.OntologyType, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.resolveOntologyTypeLocked(kind, nameOrAlias)
}

// resolveOntologyTypeLocked is ResolveOntologyType for a transaction body.
func (f *fakeDriver) resolveOntologyTypeLocked(kind domain.OntologyKind, nameOrAlias string) (domain.OntologyType, bool, error) {
	n := strings.ToLower(textutil.NormalizeText(nameOrAlias))
	if n == "" {
		return domain.OntologyType{}, false, nil
	}
	for _, t := range f.ontologyLocked().types {
		if t.Kind != kind || t.Status != domain.TypeAccepted {
			continue
		}
		if t.Key == n || strings.EqualFold(textutil.NormalizeText(t.Name), n) {
			return *t, true, nil
		}
		for _, a := range t.Aliases {
			if strings.EqualFold(textutil.NormalizeText(a), n) {
				return *t, true, nil
			}
		}
	}
	return domain.OntologyType{}, false, nil
}

func (f *fakeDriver) OntologyAncestors(ctx context.Context, id string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ontologyAncestorsLocked(id)
}

func (f *fakeDriver) ontologyAncestorsLocked(id string) ([]string, error) {
	chain := []string{}
	cur := id
	seen := map[string]bool{}
	for i := 0; i <= domain.MaxTypeDepth+1 && cur != ""; i++ {
		t, ok := f.ontologyLocked().types[cur]
		if !ok {
			return nil, domain.NewAlayaError(domain.ErrInvalidInput, "ontology type %q does not exist", cur)
		}
		if seen[cur] {
			return nil, domain.NewAlayaError(domain.ErrInvalidInput, "ontology hierarchy has a cycle at %q", cur)
		}
		seen[cur] = true
		chain = append(chain, cur)
		cur = ""
		if t.ParentKey != "" { // parent_key is the parent's KEY: qualify it with the kind
			cur = string(t.Kind) + ":" + t.ParentKey
		}
	}
	if cur != "" {
		return nil, domain.NewAlayaError(domain.ErrInvalidInput, "ontology hierarchy under %q is deeper than %d", id, domain.MaxTypeDepth)
	}
	return chain, nil
}

func (f *fakeDriver) CountOntologyTypes(ctx context.Context, status domain.OntologyStatus) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.countOntologyTypesLocked(status), nil
}

func (f *fakeDriver) countOntologyTypesLocked(status domain.OntologyStatus) int {
	n := 0
	for _, t := range f.ontologyLocked().types {
		if t.Status == status {
			n++
		}
	}
	return n
}

// RecordProposalsLocked is RecordProposals for a transaction body (the
// caller holds f.mu).
func (f *fakeDriver) RecordProposalsLocked(ctx context.Context, proposals []domain.TypeProposal) error {
	for i := range proposals {
		f.recordProposalLocked(&proposals[i])
	}
	return nil
}

// InsertProposedTypeLocked is InsertProposedType for a transaction body.
func (f *fakeDriver) InsertProposedTypeLocked(ctx context.Context, t domain.OntologyType) error {
	f.insertProposedTypeLocked(t)
	return nil
}

// SetOntologyStatusLocked is SetOntologyStatus for a transaction body.
func (f *fakeDriver) SetOntologyStatusLocked(ctx context.Context, id string, status domain.OntologyStatus, origin domain.OntologyOrigin, decidedBy string) error {
	return f.setOntologyStatusLocked(id, status, origin, decidedBy)
}

func (f *fakeDriver) RecordProposals(ctx context.Context, proposals []domain.TypeProposal) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range proposals {
		f.recordProposalLocked(&proposals[i])
	}
	return nil
}

func (f *fakeDriver) recordProposalLocked(p *domain.TypeProposal) {
	o := f.ontologyLocked()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	id := p.TypeKey + "|" + p.SessionID
	cp := *p // a session's latest proposal wins
	if old, exists := o.proposals[id]; exists {
		cp.CreatedAt = old.CreatedAt
	}
	o.proposals[id] = &cp
}

func (f *fakeDriver) InsertProposedType(ctx context.Context, t domain.OntologyType) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.insertProposedTypeLocked(t)
	return nil
}

func (f *fakeDriver) insertProposedTypeLocked(t domain.OntologyType) {
	o := f.ontologyLocked()
	if _, exists := o.types[t.ID]; exists {
		return
	}
	now := time.Now().UTC()
	cp := t
	cp.Name = t.Key
	cp.Aliases = nil
	cp.Status, cp.Origin, cp.Revision = domain.TypeProposed, domain.OriginProposal, 1
	cp.CreatedAt, cp.UpdatedAt = now, now
	o.types[cp.ID] = &cp
}

func (f *fakeDriver) SetOntologyStatus(ctx context.Context, id string, status domain.OntologyStatus, origin domain.OntologyOrigin, decidedBy string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.setOntologyStatusLocked(id, status, origin, decidedBy)
}

func (f *fakeDriver) setOntologyStatusLocked(id string, status domain.OntologyStatus, origin domain.OntologyOrigin, decidedBy string) error {
	o := f.ontologyLocked()
	t, ok := o.types[id]
	if !ok {
		return domain.NewAlayaError(domain.ErrUnavailable, "ontology type %q does not exist", id)
	}
	now := time.Now().UTC()
	t.Status, t.Origin, t.DecidedBy, t.DecidedAt, t.Revision, t.UpdatedAt = status, origin, decidedBy, &now, t.Revision+1, now
	return nil
}

// fillCountsLocked derives support and usage (the same queries as the
// real driver, in memory).
func (f *fakeDriver) fillCountsLocked(t *domain.OntologyType) {
	o := f.ontologyLocked()
	sessions := map[string]bool{}
	for _, p := range o.proposals {
		if p.TypeKey == t.ID && p.Valid {
			sessions[p.SessionID] = true
		}
	}
	t.Support = len(sessions)
	n := 0
	if t.Kind == domain.KindEntity {
		for _, e := range f.entities {
			if e.OntologyType == domain.EntityType(t.Key) || (e.OntologyType == "" && e.Type == domain.EntityType(t.Key)) {
				n++
			}
		}
	} else {
		for _, r := range f.relationships {
			if r.Type == t.Key {
				n++
			}
		}
	}
	t.Usage = n
}

func (f *fakeDriver) ontologyLocked() *fakeOntology {
	if f.onto == nil {
		f.onto = newFakeOntology()
	}
	return f.onto
}

// MarkDistilledLocked is MarkDistilled for a transaction body (the
// caller holds f.mu — never re-lock here).
func (f *fakeDriver) MarkDistilledLocked(ctx context.Context, sessionID string, attempts int, deadLetter bool) error {
	f.markers[sessionID] = markerTuple{attempts, deadLetter, time.Now().UTC()}
	return nil
}

// DistilledLocked reports a session's marker for a transaction body
// (the caller holds f.mu).
func (f *fakeDriver) DistilledLocked(ctx context.Context, sessionID string) (bool, int, error) {
	m, ok := f.markers[sessionID]
	if !ok {
		return false, 0, nil
	}
	return true, m.attempts, nil
}
