package artifacts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"zbot/zh/domain"
)

func TestLocalPreviewRuntimes(t *testing.T) {
	runtime := os.Getenv("BOTWORKS_OFFICE_RUNTIME")
	if runtime == "" {
		t.Skip("local Office runtime fixture not configured")
	}
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.officeRoot = runtime
	ctx := context.Background()
	path := os.Getenv("BOTWORKS_OFFICE_FIXTURE")
	source := domain.ArtifactSource{SessionID: "fixture", Title: "Preview", Filename: filepath.Base(path)}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	pending, err := s.Prepare(ctx, source, file)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := pending.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := s.OfficePreview(ctx, receipt.ID, receipt.Revision)
	if err != nil || len(preview) < 5 || string(preview[:5]) != "%PDF-" {
		t.Fatalf("preview failed %v", err)
	}
	t.Logf("Office PDF generated: %d bytes", len(preview))
}

func TestIsolatedInteractiveRuntime(t *testing.T) {
	if os.Getenv("BOTWORKS_INTERACTIVE_TEST") != "1" {
		t.Skip("isolated browser fixture not configured")
	}
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	settings := s.Settings()
	settings.InteractiveHTML = true
	if _, err = s.SetSettings(settings); err != nil {
		t.Fatal(err)
	}
	source := domain.ArtifactSource{SessionID: "fixture", Title: "Preview", Filename: "fixture.html"}
	var requests atomic.Int32
	probe := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1) }))
	defer probe.Close()
	pending, err := s.Prepare(t.Context(), source, strings.NewReader(`<!doctype html><button onclick="this.textContent='Clicked'">Click</button><script>fetch('`+probe.URL+`').catch(()=>{})</script>`))
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := pending.Commit(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	session, err := s.StartInteractive(t.Context(), receipt.ID, receipt.Revision, 800, 500)
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.InteractiveFrame(session.ID, session.Token, nil)
	if err != nil || len(first) < 8 {
		t.Fatalf("frame missing: %v", err)
	}
	next, err := s.InteractiveFrame(session.ID, session.Token, &InteractiveInput{Kind: "click", X: 25, Y: 16})
	if err != nil || len(next) < 8 {
		t.Fatalf("click failed: %v", err)
	}
	if string(first) == string(next) {
		t.Fatal("frame did not change after interaction")
	}
	if requests.Load() != 0 {
		t.Fatal("isolated page reached host listener")
	}
	if err = s.CloseInteractive(session.ID, session.Token); err != nil {
		t.Fatal(err)
	}
}
