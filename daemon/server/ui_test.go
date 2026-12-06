package server

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// The product's UI (09): served from the root after the contract, with
// the contract keeping precedence — an /api/* path the contract does not
// know stays the API's own 404 and never becomes the app shell.
// uiFS is a built SPA's dist root: index.html at its top.
func uiFS() fs.FS {
	return fstest.MapFS{
		"index.html":           {Data: []byte("<!doctype html><title>Karta</title><script src=\"/assets/app-abc.js\"></script>")},
		"assets/app-abc.js":    {Data: []byte("console.log('karta')")},
		"icon-192.png":         {Data: []byte("\x89PNG")},
		"manifest.webmanifest": {Data: []byte(`{"name":"Karta"}`)},
	}
}

// get probes a running daemon over the loopback (the request guard
// rejects a non-loopback Host, as it should).
func get(t *testing.T, h http.Handler, path string) *http.Response {
	t.Helper()
	daemon := httptest.NewServer(h)
	t.Cleanup(daemon.Close)
	res, err := http.Get(daemon.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func TestMountUIServesTheSPAAfterTheContract(t *testing.T) {
	t.Parallel()
	srv := &Server{version: "test"}
	srv.MountUI(uiFS())
	h := srv.Routes()

	if res := get(t, h, "/"); res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("GET /: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	} else if cc := res.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("index.html must never be cached: %q", cc)
	}
	res := get(t, h, "/assets/app-abc.js")
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("hashed asset: %d %q", res.StatusCode, res.Header.Get("Cache-Control"))
	}
	// A real file is served as itself (its own content type); only a
	// MISSING non-API path falls back to the shell.
	for real, want := range map[string]string{"/icon-192.png": "image/png", "/manifest.webmanifest": "application/manifest+json"} {
		if r := get(t, h, real); r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), want) {
			t.Fatalf("%s: want %s, got %d %q", real, want, r.StatusCode, r.Header.Get("Content-Type"))
		}
	}
	if res := get(t, h, "/sessions/anything"); res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("a client-side route must serve the app shell: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if res := get(t, h, "/api/nope"); res.StatusCode != 404 || strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("an unknown API path must stay the API's 404, never the shell: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if res := get(t, h, "/healthz"); res.StatusCode != 200 || strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("the contract's own routes keep precedence: /healthz %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if res := get(t, h, "/api/wards"); res.StatusCode != 404 || strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("the unmounted ward route (no vault here) must stay a plain 404: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
}

func TestNoUIMeansHeadless(t *testing.T) {
	t.Parallel()
	srv := &Server{version: "test"}
	if res := get(t, srv.Routes(), "/"); res.StatusCode != 404 {
		t.Fatalf("without a UI the root is 404: %d", res.StatusCode)
	}
}
