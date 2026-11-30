package alaya

// BrowseRelationship is the relationship inspector's read (distill-relations
// D-R7): the edge with its derived summary and its type's definition and
// status, then its contributions — bounded, newest first — with the
// supporting records hydrated (the first 50 distinct ids of the page; the
// daemon-internal resource-index kinds never surface). Read-only.

import (
	"context"

	"zbot/backend/internal/domain"
)

// RelationshipDetail is what the inspector shows.
type RelationshipDetail struct {
	Relationship   domain.Relationship               `json:"relationship"`
	TypeDefinition string                            `json:"type_definition"`
	Contributions  []domain.RelationshipContribution `json:"contributions"`
	Truncated      bool                              `json:"truncated"`
}

const relationshipRecordsMax = 50

// BrowseRelationship reads one relationship with its evidence.
func (s *System) BrowseRelationship(ctx context.Context, id string, limit int) (RelationshipDetail, error) {
	drv := s.storeSnapshot()
	if drv == nil {
		return RelationshipDetail{}, closedErr
	}
	rel, found, err := drv.GetRelationship(ctx, id)
	if err != nil {
		return RelationshipDetail{}, err
	}
	if !found {
		return RelationshipDetail{}, domain.NewAlayaError(domain.ErrNotFound, "relationship %s does not exist", id)
	}
	one := []domain.Relationship{rel}
	if err := drv.FillRelationshipSummary(ctx, one); err != nil {
		return RelationshipDetail{}, err
	}
	rel = one[0]
	units, truncated, err := drv.ListRelationshipContributions(ctx, id, limit)
	if err != nil {
		return RelationshipDetail{}, err
	}
	records, err := drv.RecordsFor(ctx, units, relationshipRecordsMax)
	if err != nil {
		return RelationshipDetail{}, err
	}
	for i := range units {
		for _, rid := range units[i].RecordIDs {
			if r, ok := records[rid]; ok && !r.Kind.IsResourceKind() {
				units[i].Records = append(units[i].Records, r)
			}
		}
	}
	return RelationshipDetail{Relationship: rel, TypeDefinition: rel.TypeDefinition, Contributions: units, Truncated: truncated}, nil
}

// RelationshipContributions pages a relationship's units (the inspector's
// evidence list and the governance harness's assertion surface).
func (s *System) RelationshipContributions(ctx context.Context, relID string, limit int) ([]domain.RelationshipContribution, bool, error) {
	drv := s.storeSnapshot()
	if drv == nil {
		return nil, false, closedErr
	}
	return drv.ListRelationshipContributions(ctx, relID, limit)
}

// GraphEdges lists the graph's edges (bounded) with their summaries.
func (s *System) GraphEdges(ctx context.Context, limit int) ([]domain.Relationship, error) {
	drv := s.storeSnapshot()
	if drv == nil {
		return nil, closedErr
	}
	return drv.ListRelationships(ctx, limit)
}

// EntityByReference resolves an entity reference (name, alias or id) — a
// read for callers outside the tool plane.
func (s *System) EntityByReference(ctx context.Context, ref string) (domain.Entity, bool, error) {
	drv := s.storeSnapshot()
	if drv == nil {
		return domain.Entity{}, false, closedErr
	}
	return drv.ResolveEntity(ctx, ref)
}
