package main

import (
	"context"
	"runtime"
	"sync"
	"time"

	"zbot/backend/alaya"
	"zbot/backend/internal/config"
	"zbot/backend/internal/server"
)

// wireEmbeddingProducer attaches the memory embeddings producer when —
// and only when — the whole pipeline is proven on this machine
// (memory-recall-embeddings D-E3): the configured model maps to an
// artifact, the ONNX runtime is installed under the home, the artifact is
// complete, the embedder initializes and a smoke embedding succeeds. Any
// miss leaves the producer off with the contract's reason code; the
// daemon never downloads. On success the worker drains the backlog.
func wireEmbeddingProducer(ctx context.Context, cfg config.Config, home string, sys *alaya.System, logf func(string, ...any)) alaya.EmbeddingStatus {
	// The tokenizer cache lives under the home by Karta's own act, not a
	// dependency's package init (see alaya.EnsureTokenizerCache).
	if err := alaya.EnsureTokenizerCache(home); err != nil {
		logf("zbotd: %v", err)
	}
	model := cfg.Alaya.Embedding.Model
	status := alaya.EmbeddingStatus{Producer: alaya.EmbeddingsOff, Model: model}
	_, modelErr := alaya.ArtifactFor(model)
	switch {
	case modelErr != nil:
		status.Reason = alaya.EmbeddingsNoModel
		logf("zbotd: alaya embedding producer off: %v", modelErr)
	case !alaya.EmbedModelCacheWarm(model, alaya.EmbedModelDir(home)):
		// a fresh or partially set-up home: the canonical "run setup" code
		status.Reason = alaya.EmbeddingsColdCache
		logf("zbotd: alaya embedding producer off (cold cache — run `zbot daemon setup`; keyword+graph recall)")
	case alaya.ORTLibraryPath(home) == "":
		status.Reason = alaya.EmbeddingsInitFailed
		logf("zbotd: alaya embedding producer off (the ONNX runtime is not provisioned for %s/%s by the setup — install onnxruntime on the loader path)", runtime.GOOS, runtime.GOARCH)
	case !alaya.ORTInstalled(home):
		status.Reason = alaya.EmbeddingsInitFailed
		logf("zbotd: alaya embedding producer off (no ONNX runtime under the home — run `zbot daemon setup`)")
	default:
		alaya.UseORTLibrary(home) // the provisioned runtime, before the embedder dlopens
		embedder, err := alaya.NewFastEmbedder(model, alaya.EmbedModelDir(home))
		if err == nil {
			err = alaya.Smoke(ctx, embedder) // a pipeline that cannot embed is "off", never a false "on"
		}
		if err != nil {
			status.Reason = alaya.EmbeddingsInitFailed
			logf("zbotd: alaya embedding producer off: %v", err)
		} else {
			sys.SetEmbedder(embedder)
			pending, perr := sys.PendingEmbeddings(ctx)
			if perr != nil {
				logf("zbotd: alaya embedding producer: pending count: %v", perr)
			}
			sys.StartEmbedWorker(embedder, 30*time.Second, func(format string, args ...any) {
				logf("zbotd: "+format, args...)
			})
			status = alaya.EmbeddingStatus{Producer: alaya.EmbeddingsOn, Model: model, Pending: pending}
			logf("zbotd: alaya embedding producer active (%s; %d records awaiting embeddings)", model, pending)
		}
	}
	return status
}

// memoryStatusProvider feeds /healthz: the producer's state and the
// pending count, memoized for 5 s (a Cypher count per probe would be
// waste; the last value survives a transient error).
func memoryStatusProvider(sys *alaya.System, status alaya.EmbeddingStatus) func() server.MemoryStatus {
	cache := struct {
		sync.Mutex
		value   int
		fetched time.Time
	}{}
	return func() server.MemoryStatus {
		pending := 0
		if status.Producer == alaya.EmbeddingsOn {
			cache.Lock()
			if time.Since(cache.fetched) > 5*time.Second {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second) // ctx-ok: health probe root
				if n, err := sys.PendingEmbeddings(ctx); err == nil {
					cache.value, cache.fetched = n, time.Now()
				}
				cancel()
			}
			pending = cache.value
			cache.Unlock()
		}
		return server.MemoryStatus{Producer: status.Producer, Reason: status.Reason, Model: status.Model, Pending: pending}
	}
}
