package modelsdev

import (
	"net/url"
	"strings"
)

// hostOf returns a URL's hostname, lowercased and without its port, or
// "" when the string does not parse as an address. A string without a
// scheme is read as a host.
func hostOf(raw string) string {
	h := strings.TrimSpace(raw)
	if h == "" {
		return ""
	}
	if !strings.Contains(h, "://") {
		h = "//" + h
	}
	u, err := url.Parse(h)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	return strings.ToLower(u.Hostname())
}
