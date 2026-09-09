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
	if !plausible(raw) {
		return fallback
	}

	u, err := url.Parse(raw)
	if err != nil || !local(u) {
		return fallback
	}

	return u.RequestURI()
}

// plausible rejects raw strings that cannot be a safe local path whatever they
// parse to.
func plausible(raw string) bool {
	if raw == "" {
		return false
	}

	// Several browsers normalise backslashes to forward slashes, which turns
	// "/\evil.com" into a scheme-relative URL. Refuse them outright.
	if strings.Contains(raw, `\`) {
		return false
	}

	// Control characters can split a Location header, or be stripped by the
	// browser to reveal a different target than the one that was validated.
	return !strings.ContainsFunc(raw, func(r rune) bool { return r < 0x20 || r == 0x7f })
}

// local reports whether a parsed URL stays inside this application: no scheme,
// no authority, no opaque part, and a path that cannot be read as one.
func local(u *url.URL) bool {
	if u.IsAbs() || u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" {
		return false
	}
	return strings.HasPrefix(u.Path, "/") && !strings.HasPrefix(u.Path, "//")
}
