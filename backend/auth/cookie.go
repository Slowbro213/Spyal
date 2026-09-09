package auth

import (
	"net/http"
	"os"
	"time"
)

// SessionCookie is the only cookie this app sets. It carries the signed token
// and is deliberately unreadable from JavaScript.
const SessionCookie = "auth"

// LegacyUserCookie was a JavaScript-readable copy of the username, used by the
// header to show who was logged in. The username is rendered server-side now,
// so the cookie is only expired to clean it off returning visitors.
const LegacyUserCookie = "username"

func secureCookies() bool {
	return os.Getenv("ENV") == "production"
}

// NewSessionCookie builds the login cookie. Every flag is set in this one place
// so the login and logout paths cannot drift apart - a mismatch like that is
// exactly how the clear path ended up without HttpOnly.
//
// SameSite is Lax rather than Strict because sharing a room link is the core
// flow: under Strict the cookie is withheld on top-level navigations that
// originate off-site, so following an invite would look like being logged out.
// Lax still withholds the cookie on cross-site POSTs.
func NewSessionCookie(token string, ttl time.Duration) *http.Cookie {
	//nolint:gosec // G124: Secure is set from the environment by secureCookies(); it is false only for local http development.
	// #nosec G124 -- Secure is set from the environment by secureCookies(); false only for local http development.
	return &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secureCookies(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(ttl.Seconds()),
	}
}

// ClearSessionCookie expires the login cookie with the same flags it was set
// with, which is what browsers require for the removal to take effect.
func ClearSessionCookie() *http.Cookie {
	//nolint:gosec // G124: flags come from NewSessionCookie, which sets Secure from the environment.
	// #nosec G124 -- flags come from NewSessionCookie, which sets Secure from the environment.
	c := NewSessionCookie("", 0)
	c.MaxAge = -1
	return c
}

// ClearLegacyUserCookie expires the old username cookie left over from previous
// releases.
func ClearLegacyUserCookie() *http.Cookie {
	//nolint:gosec // G124: Secure is set from the environment by secureCookies(); this cookie only ever carries an empty, expired value.
	// #nosec G124 -- Secure comes from secureCookies(); this cookie only carries an empty, expired value.
	return &http.Cookie{
		Name:     LegacyUserCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secureCookies(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	}
}

// IdentifyRequest returns the user proven by the request's session cookie.
func IdentifyRequest(r *http.Request) (int64, string, bool) {
	c, err := r.Cookie(SessionCookie)
	if err != nil || c.Value == "" {
		return 0, "", false
	}

	rawID, name, valid := VerifyToken(c.Value)
	if !valid {
		return 0, "", false
	}
	return int64(rawID), name, true
}
