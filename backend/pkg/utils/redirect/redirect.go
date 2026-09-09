// Package redirect keeps untrusted redirect targets pointed back at this app.
package redirect

import (
	"net/url"
	"strings"
)

const fallback = "/"

// Safe normalises an untrusted redirect target (such as the post-login "next"
// parameter) to a path inside this application. Anything that could leave the
// origin collapses to "/".
//
// Checking for a leading slash is not enough on its own: browsers read
// "//evil.com" and "/\evil.com" as scheme-relative URLs and will follow them
// straight off the site.
func Safe(raw string) string {
	if raw == "" {
		return fallback
	}

	// Several browsers normalise backslashes to forward slashes, which turns
	// "/\evil.com" into a scheme-relative URL. Refuse them outright.
	if strings.Contains(raw, `\`) {
		return fallback
	}

	// Control characters can split a Location header, or be stripped by the
	// browser to reveal a different target than the one that was validated.
	if strings.ContainsFunc(raw, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return fallback
	}

	u, err := url.Parse(raw)
	if err != nil {
		return fallback
	}

	// A genuine in-app path has no scheme, no authority and no opaque part.
	if u.IsAbs() || u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" {
		return fallback
	}

	// Must be rooted, and must not start a second slash that would be read as
	// the start of an authority.
	if !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
		return fallback
	}

	return u.RequestURI()
}
