package alaya

// The read surface of the Memory view (memory-browse): the agent's own
// reads, minus what an operator must never see by accident. Everything
// here is BELOW Dispatch — no tool event, no agent provenance, no host
// embedding (the producer embeds the query itself when one is attached).
// Read-only: nothing in this file writes.

import (
	"context"

	"zbot/backend/internal/domain"
)

// BrowseHistoryMax bounds the revision chain the browse surface walks.
const BrowseHistoryMax = 20

// BrowseRecall is the agent's recall for the same arguments — the same
// pipeline, filters and ranking — with the daemon-internal resource-index
// kinds dropped (the tool path's drop, after ranking).
func (s *System) BrowseRecall(ctx context.Context, req domain.RecallRequest) (domain.Page[domain.RecallHit], error) {
	page, err := s.Recall(ctx, req, domain.AlayaHostContext{})
	if err != nil {
		return page, err
	}
	page.Items = dropResourceHits(page.Items)
	return page, nil
}

// BrowseAbout is About with the resource-index kinds dropped from the
// records. The entity resolution (and its subject fallback) is unchanged:
// the server decides what a nil or non-matching anchor means.
func (s *System) BrowseAbout(ctx context.Context, req domain.ExploreRequest) (domain.Dossier, error) {
	d, err := s.About(ctx, req)
	if err != nil {
		return d, err
	}
	out := d.Records.Items[:0:0]
	for _, r := range d.Records.Items {
		if !r.Kind.IsResourceKind() {
			out = append(out, r)
		}
	}
	d.Records.Items = out
	return d, nil
}

// BrowseHistory walks a record's revision chain from the anchor BOTH ways
// — `supersedes` backwards to the original, `superseded_by` forwards to
// the latest correction — and returns it oldest first, bounded at
// BrowseHistoryMax. found is false for an unknown id or a resource-index
// anchor (the operator may not read the daemon's index through it).
// Normal writes never fork or cycle (a record is superseded once); the
// visited set is defense against malformed data.
func (s *System) BrowseHistory(ctx context.Context, id string) (chain []domain.MemoryRecord, truncated bool, found bool, err error) {
	drv := s.storeSnapshot()
	if drv == nil {
		return nil, false, false, closedErr
	}
	anchor, ok, err := browseRecord(ctx, drv, id)
	if err != nil || !ok {
		return nil, false, false, err
	}
	// backwards: the records this one superseded
	back := []domain.MemoryRecord{anchor}
	seen := map[string]bool{anchor.ID: true}
	for cur := anchor; cur.Supersedes != "" && len(back) < BrowseHistoryMax; {
		prev, ok, err := browseRecord(ctx, drv, cur.Supersedes)
		if err != nil {
			return nil, false, false, err
		}
		if !ok || seen[prev.ID] {
			break
		}
		seen[prev.ID] = true
		back = append(back, prev)
		cur = prev
	}
	truncated = len(back) == BrowseHistoryMax && back[len(back)-1].Supersedes != ""
	// forwards: the corrections, from the anchor
	fwd := []domain.MemoryRecord{}
	for cur := anchor; cur.SupersededBy != "" && len(back)+len(fwd) < BrowseHistoryMax; {
		next, ok, err := browseRecord(ctx, drv, cur.SupersededBy)
		if err != nil {
			return nil, false, false, err
		}
		if !ok || seen[next.ID] {
			break
		}
		seen[next.ID] = true
		fwd = append(fwd, next)
		cur = next
	}
	if cur := anchor; cur.SupersededBy != "" && len(back)+len(fwd) == BrowseHistoryMax {
		truncated = true
	}
	// oldest first: reverse the backward walk, then the forward corrections
	chain = make([]domain.MemoryRecord, 0, len(back)+len(fwd))
	for i := len(back) - 1; i >= 0; i-- {
		chain = append(chain, back[i])
	}
	chain = append(chain, fwd...)
	return chain, truncated, true, nil
}

// browseRecord reads one record by id through the history read; a
// resource-index record reads as unknown.
func browseRecord(ctx context.Context, drv driver, id string) (domain.MemoryRecord, bool, error) {
	page, err := drv.ListRecords(ctx, domain.HistoryRequest{IDs: []string{id}, Limit: 1})
	if err != nil {
		return domain.MemoryRecord{}, false, err
	}
	if len(page.Items) == 0 || page.Items[0].Kind.IsResourceKind() {
		return domain.MemoryRecord{}, false, nil
	}
	return page.Items[0], true, nil
}
