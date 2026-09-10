// Package site resolves the public origin the app is being served from, which
// canonical URLs, Open Graph tags, robots.txt and the sitemap all need.
package site

import (
	"net/http"
	"net/url"
	"os"
	"strings"
)

// BaseURL returns the origin with no trailing slash, e.g. "https://spyal.al".
//
// SITE_URL wins when it is set, since that is the only value that survives a
// reverse proxy rewriting Host. DOMAIN is the historical fallback, and the
// request itself is the last resort so development just works.
func BaseURL(r *http.Request) string {
	if raw := strings.TrimSpace(os.Getenv("SITE_URL")); raw != "" {
		return strings.TrimSuffix(raw, "/")
	}

	host := strings.TrimSpace(os.Getenv("DOMAIN"))
	if host == "" && r != nil {
		host = r.Host
	}
	if host == "" {
		return ""
	}

	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		return strings.TrimSuffix(host, "/")
	}

	return scheme(r) + "://" + strings.TrimSuffix(host, "/")
}

// CanonicalURL is the base URL joined with the request path, query stripped.
// Query strings on these pages are filters and pagination, never new content.
func CanonicalURL(r *http.Request) string {
	base := BaseURL(r)
	if r == nil {
		return base
	}

	path := r.URL.EscapedPath()
	if path == "" {
		path = "/"
	}

	return base + path
}

func scheme(r *http.Request) string {
	if r == nil {
		return "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		return strings.Split(proto, ",")[0]
	}
	if r.TLS != nil {
		return "https"
	}
	if isLoopback(r.Host) {
		return "http"
	}
	return "https"
}

func isLoopback(host string) bool {
	h := host
	if u, err := url.Parse("//" + host); err == nil && u.Hostname() != "" {
		h = u.Hostname()
	}
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}
