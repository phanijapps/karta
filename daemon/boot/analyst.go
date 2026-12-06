package boot

// The intent analyst's model caller (the llmCaller the recipe hands the
// intent wrapper) and the analysis window it is given.
// Split from boot.go for the 500-LOC budget; behaviour unchanged.

import (
	"net"
	"zbot/zh/domain"

	"zbot/shard/engine/providers"
)

// analysisWindow is the wrapper's limits seam: the catalog's window for
// the model (Ollama-discovered or persisted), the limits table, then
// the fallback — the one resolution chain, with its source.
func analysisWindow(store *providers.Store, catalog *providers.Catalog) func(provider, model string) (int, domain.IntentWindowSource) {
	return func(provider, model string) (int, domain.IntentWindowSource) {
		window, source := providers.ResolveWindow(catalog.ModelOrID(provider, model), store.Limits())
		return window, domain.IntentWindowSource(source)
	}
}

// exposedBindFor reports whether a bind host puts the daemon beyond the
// loopback — and FAILS CLOSED: a wildcard ("0.0.0.0", "::"), the empty
// host of ":port" (every interface), any non-loopback IP, and anything the
// daemon cannot prove is loopback (a hostname, a scoped IPv6 address) read
// as exposed (memory-browse G1b, G2 P1-1).
func exposedBindFor(host string) bool {
	if host == "localhost" {
		return false
	}
	ip := net.ParseIP(host)
	return ip == nil || !ip.IsLoopback()
}
