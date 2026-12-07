package alaya

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	ort "github.com/yalue/onnxruntime_go"
)

// TestORTPinFollowsTheBinding fails when ORTVersion is not the ONNX Runtime
// the SELECTED binding targets. It reads the binding's own words — its
// README ("uses version X of the onnxruntime C API headers") and its
// header's ORT_API_VERSION — from the module the shard compiles against, so
// a binding upgrade without a pin bump cannot pass `task test:shards`.
func TestORTPinFollowsTheBinding(t *testing.T) {
	dir, version := bindingDir(t)
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`uses version (\d+\.\d+\.\d+) of the onnxruntime\s+C API headers`).FindSubmatch(readme)
	if m == nil {
		t.Fatalf("the binding's README no longer states the runtime version it targets (onnxruntime_go %s at %s) — read it by hand and adjust this test", version, dir)
	}
	targets := string(m[1])
	header, err := os.ReadFile(filepath.Join(dir, "onnxruntime_c_api.h"))
	if err != nil {
		t.Fatal(err)
	}
	h := regexp.MustCompile(`#define ORT_API_VERSION (\d+)`).FindSubmatch(header)
	if h == nil {
		t.Fatalf("ORT_API_VERSION not found in %s", filepath.Join(dir, "onnxruntime_c_api.h"))
	}
	api, _ := strconv.Atoi(string(h[1]))
	if ORTVersion != targets {
		t.Fatalf("ORTVersion is %s but the selected binding (onnxruntime_go %s) targets %s (ORT_API_VERSION %d): a runtime speaking an older API fails at Initialize with \"Error setting ORT API base\" — set ORTVersion to %s in ort.go, re-record ortPkgSHA/ortLibSHA from the download (ALAYA_ORT_FETCH=1 go test -run TestORTFetchMatchesPinnedDigests), and run `task setup:alaya`",
			ORTVersion, version, targets, api, targets)
	}
	// The runtime's minor is its C API version on every ORT release ≥ 1.20
	// (1.31.0 → 31); anything smaller cannot speak the binding's API.
	minor, err := strconv.Atoi(strings.SplitN(ORTVersion, ".", 3)[1])
	if err != nil || minor < api {
		t.Fatalf("ORTVersion %s cannot provide ORT_API_VERSION %d (the binding %s needs)", ORTVersion, api, version)
	}
	t.Logf("ORTVersion %s = the binding onnxruntime_go %s's target (ORT_API_VERSION %d)", ORTVersion, version, api)
}

// bindingDir locates the selected binding in the module cache the way the
// shard's own build selects it (GOWORK=off: the module's go.mod decides).
func bindingDir(t *testing.T) (dir, version string) {
	t.Helper()
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}} {{.Version}}", "github.com/yalue/onnxruntime_go")
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("cannot locate the binding (no module cache / network here?): %v", err)
	}
	parts := strings.Fields(string(out))
	if len(parts) != 2 {
		t.Fatalf("go list -m output: %q", out)
	}
	return parts[0], parts[1]
}

// TestProvisionedORTRuntimeInitializes performs the exact call that fails
// on a skew — the binding's InitializeEnvironment against the runtime the
// setup provisioned under the operator's home. Presence-gated like the
// real-LadybugDB suite: it runs wherever `task setup:alaya` has run, and
// skips (saying so) where it has not — except with ALAYA_ORT_PROVISIONED=1,
// where an absent runtime is a FAILURE, so the acceptance can insist it ran.
func TestProvisionedORTRuntimeInitializes(t *testing.T) {
	home := daemonHome(t) // the daemon's home (~/.zbot), where the setup provisions the runtime — not the OS home
	if !ORTInstalled(home) {
		if os.Getenv("ALAYA_ORT_PROVISIONED") == "1" {
			t.Fatalf("ALAYA_ORT_PROVISIONED=1 but no runtime is provisioned at %s — run `task setup:alaya`", ORTLibraryPath(home))
		}
		t.Skipf("no ONNX runtime provisioned at %s (task setup:alaya fetches it)", ORTLibraryPath(home))
	}
	ort.SetSharedLibraryPath(ORTLibraryPath(home))
	if err := ort.InitializeEnvironment(); err != nil {
		t.Fatalf("the provisioned runtime %s does not initialize through the binding: %v (the pin and the binding have drifted — see TestORTPinFollowsTheBinding)", ORTLibraryPath(home), err)
	}
	t.Logf("the provisioned runtime %s initializes through the binding (ORT API %s)", ORTLibraryPath(home), ort.GetVersion())
	_ = ort.DestroyEnvironment()
}

// daemonHome mirrors the daemon's default: ZBOT_HOME, else <OS home>/.zbot.
func daemonHome(t *testing.T) string {
	t.Helper()
	if h := os.Getenv("ZBOT_HOME"); h != "" {
		return h
	}
	h, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("no home directory: %v", err)
	}
	return filepath.Join(h, ".zbot")
}

// TestORTFetchMatchesPinnedDigests is the fetch, for real: it downloads the
// pinned package, verifies both digests and extracts the library — proving
// the pins are the artifacts' and not a paste. Network, so opt-in.
func TestORTFetchMatchesPinnedDigests(t *testing.T) {
	if os.Getenv("ALAYA_ORT_FETCH") != "1" {
		t.Skip("ALAYA_ORT_FETCH=1 downloads the pinned runtime package (≈150 MB)")
	}
	home := t.TempDir()
	lib, err := FetchORT(t.Context(), home)
	if err != nil {
		t.Fatalf("FetchORT: %v", err)
	}
	if lib != ORTLibraryPath(home) || !ORTInstalled(home) {
		t.Fatalf("FetchORT returned %q; expected the provisioned %q", lib, ORTLibraryPath(home))
	}
	info, _ := os.Stat(lib)
	t.Logf("fetched %s: package %s, library %s (%d bytes)", ORTVersion, ortPkgSHA[:12], ortLibSHA[:12], info.Size())
	fmt.Fprintln(os.Stderr, "ORT fetch: digests verified against the pinned package and library")
}
