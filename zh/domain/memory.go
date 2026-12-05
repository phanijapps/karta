// The memory contract's defaults and seams. The memory shard (04)
// implements MemoryStore and KnowledgeGraph and reads the embedding
// model default; the harness's settings name the same default. Neither
// may depend on the other, so both live here.

package domain

// DefaultMemoryEmbeddingModel is the embedding model memory uses when
// none is configured — the fastembed BGE small English model (384-dim).
const DefaultMemoryEmbeddingModel = "BAAI/bge-small-en-v1.5"
