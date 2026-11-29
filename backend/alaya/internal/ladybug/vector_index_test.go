package ladybug

import (
	"context"
	"fmt"
	"testing"

	"zbot/backend/internal/domain"
)

// The vector index ranks by distance, not insertion (memory-recall-
// embeddings): the nearest record comes first whatever the insertion
// order, and a stored embedding reads back intact (FLOAT[E] → float32).
func TestVectorSearchRanksByDistance(t *testing.T) {
	requireLadybug(t) // the real driver, outside the budget run (task test:alaya:ladybug)
	d, err := Open(t.TempDir(), 384)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = d.Close() }()
	ctx := context.Background()
	ids := []string{"a", "b", "c"}
	for _, id := range ids {
		if err := d.exec(ctx, fmt.Sprintf(`CREATE (m:Memory {id: '%s', kind: 'fact', content: '%s', normalized_content: '%s', confidence: 0.5, subject: 'user', status: 'active', mention_count: 1, created_at: timestamp('2026-11-21 12:00:00'), updated_at: timestamp('2026-11-21 12:00:00')})`, id, id, id), nil); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range ids {
		v := make([]float64, 384)
		v[i*100] = 1
		if err := d.SetEmbeddings(ctx, []domain.RecordEmbedding{{RecordID: id, Embedding: v}}); err != nil {
			t.Fatal(err)
		}
	}
	for i, want := range ids {
		q := make([]float64, 384)
		q[i*100] = 1
		hits, err := d.VectorSearch(ctx, q, 3)
		if err != nil || len(hits) != 3 || hits[0].RecordID != want || hits[0].Score < 0.99 {
			t.Fatalf("query e_%d: nearest must be %s first: %+v err=%v", i, want, hits, err)
		}
	}
	got, err := d.EmbeddingsFor(ctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range ids {
		if len(got[id]) != 384 || got[id][i*100] != 1 {
			t.Fatalf("the stored vector must read back intact: %s → len %d", id, len(got[id]))
		}
	}
}
