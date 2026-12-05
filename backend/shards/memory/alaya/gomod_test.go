package alaya

import (
	"os"
	"testing"

	"golang.org/x/mod/modfile"
)

// TestGoModPinsFixedTokenizer keeps the sugarme/tokenizer pin at a version
// that guards the nil pairEncoding in TruncateEncodings (fixed in v0.3.0).
// fastembed-go v1.0.0 still requires the buggy pseudo-version, so only this
// explicit require keeps `go mod tidy` from silently reverting it — and a
// revert brings back the >= 512-token SIGSEGV that killed the daemon on
// 2026-12-01 (see TestTokenizerTruncatesSingleLongSequence).
func TestGoModPinsFixedTokenizer(t *testing.T) {
	data, err := os.ReadFile("../../../go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	f, err := modfile.Parse("../../../go.mod", data, nil)
	if err != nil {
		t.Fatalf("parse go.mod: %v", err)
	}
	for _, r := range f.Require {
		if r.Mod.Path != "github.com/sugarme/tokenizer" {
			continue
		}
		if r.Mod.Version != "v0.3.0" {
			t.Fatalf("go.mod pins github.com/sugarme/tokenizer %s; v0.3.0 is required (nil pairEncoding crash in TruncateEncodings on any passage >= 512 tokens)", r.Mod.Version)
		}
		return
	}
	t.Fatal("go.mod does not require github.com/sugarme/tokenizer")
}
