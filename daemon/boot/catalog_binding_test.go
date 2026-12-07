package boot

import (
	"strings"
	"testing"

	"zbot/shard/engine/modelsdev"
	"zbot/shard/engine/providers"
)

// A `catalog:` that names no vendor is a warning naming the provider;
// a real one, or none, says nothing.
func TestUnknownCatalogBindingWarnsAtBoot(t *testing.T) {
	ix, err := modelsdev.Bundled()
	if err != nil {
		t.Fatal(err)
	}
	list := []providers.Provider{
		{Name: "zai", Type: "openai-compatible", BaseURL: "https://api.z.ai/api/coding/paas/v4", Catalog: "zai-coding-plan"},
		{Name: "gateway", Type: "openai-compatible", BaseURL: "https://gw.internal/v1", Catalog: "no-such-vendor"},
		{Name: "ollama", Type: "openai-compatible", BaseURL: "http://localhost:11434/v1"},
		{Name: "caps", Type: "openai-compatible", BaseURL: "https://x.example/v1", Catalog: "ZAI"}, // exact: the catalog's ids are case-sensitive
	}
	warnings := catalogBindingWarnings(list, ix)
	if len(warnings) != 2 {
		t.Fatalf("warnings = %q", warnings)
	}
	if !strings.Contains(warnings[0], `provider gateway: catalog: "no-such-vendor"`) || !strings.Contains(warnings[0], "qualify by address") {
		t.Fatalf("warning = %q", warnings[0])
	}
	if !strings.Contains(warnings[1], "provider caps") {
		t.Fatalf("warning = %q", warnings[1])
	}
	if got := catalogBindingWarnings(list, nil); len(got) != 3 {
		t.Fatalf("with no snapshot every declaration is unknown: %q", got)
	}
	if got := catalogBindingWarnings(nil, ix); got != nil {
		t.Fatalf("no providers, no warnings: %q", got)
	}
}
