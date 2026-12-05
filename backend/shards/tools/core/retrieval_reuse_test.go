package tools

import (
	"net/http"
	"testing"
	"time"
)

// The reuse window is short; the response's own directives decide whether the
// same client may reuse the representation within it. An explicit max-age or
// Expires permits reuse for that long -- only a lifetime shorter than the
// window disqualifies -- while directives that forbid storage or tie the body
// to this exchange always do.
func TestSourceReusableFollowsResponseDirectives(t *testing.T) {
	t.Parallel()
	future := time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)
	past := time.Now().Add(-time.Hour).UTC().Format(http.TimeFormat)
	for _, tc := range []struct {
		name    string
		headers map[string]string
		want    bool
	}{
		{"no directives", nil, true},
		{"explicit max-age permits reuse", map[string]string{"Cache-Control": "max-age=300"}, true},
		{"max-age shorter than the window", map[string]string{"Cache-Control": "max-age=5"}, false},
		{"future Expires permits reuse", map[string]string{"Expires": future}, true},
		{"past Expires", map[string]string{"Expires": past}, false},
		{"no-store", map[string]string{"Cache-Control": "no-store"}, false},
		{"no-cache", map[string]string{"Cache-Control": "no-cache"}, false},
		{"pragma no-cache", map[string]string{"Pragma": "no-cache"}, false},
		{"session-bound body", map[string]string{"Set-Cookie": "sid=1"}, false},
		{"vary concerns other clients", map[string]string{"Vary": "Accept-Encoding"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := http.Header{}
			for k, v := range tc.headers {
				h.Set(k, v)
			}
			if got := sourceReusable(&http.Response{Header: h}); got != tc.want {
				t.Fatalf("sourceReusable = %v; want %v", got, tc.want)
			}
		})
	}
}
