package middleware

import (
	"context"
	"net/http"
	"net/url"

	"spyal/auth"
	"spyal/core"
	"spyal/pkg/utils/redirect"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawToken := ""
		if c, err := r.Cookie("auth"); err == nil {
			rawToken = c.Value
		}
		if rawToken == "" {
			redirectToLogin(w, r)
			return
		}

		id, username, ok := auth.VerifyToken(rawToken)
		if !ok {
			redirectToLogin(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), core.CtxUsername, username)
		ctx = context.WithValue(ctx, core.CtxUserID, int64(id))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func redirectToLogin(w http.ResponseWriter, r *http.Request) {
	loginURL := "/login?next=" + url.QueryEscape(redirect.Safe(r.URL.RequestURI()))
	http.SetCookie(w, auth.ClearSessionCookie())
	http.Redirect(w, r, loginURL, http.StatusSeeOther)
}
