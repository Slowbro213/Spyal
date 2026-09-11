package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"spyal/auth"
	"spyal/core"
	"spyal/dto/requests"
	"spyal/models"
	"spyal/pkg/pages"
	"spyal/pkg/utils/redirect"
	"spyal/pkg/utils/renderer"
	"spyal/repos"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	core.Handler
	userRepository repos.UserRepository
	turnstile      *auth.TurnstileVerifier
}

func NewUserHandler(l *zap.Logger, ur repos.UserRepository) *UserHandler {
	return &UserHandler{
		Handler:        core.Handler{Log: l},
		userRepository: ur,
		turnstile:      auth.NewTurnstileVerifier(),
	}
}

func (uh *UserHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	// Sanitised here too, so the value echoed back into the login form's action
	// can never be an off-site target either.
	props := map[string]any{"Next": redirect.Safe(r.URL.Query().Get("next"))}
	_ = renderer.Render(w, r, props,
		pages.LayoutBase,
		pages.PageLogin,
	)
}

func (uh *UserHandler) LoginOrRegister(w http.ResponseWriter, r *http.Request) {
	form, err := requests.NewLoginForm(r)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := uh.turnstile.Verify(r.Context(), form.TurnstileToken, requestIP(r)); err != nil {
		status := http.StatusBadRequest
		message := "Kontrolli i sigurisë dështoi. Provo përsëri."
		if errors.Is(err, auth.ErrTurnstileUnavailable) || errors.Is(err, auth.ErrTurnstileNotConfigured) {
			status = http.StatusServiceUnavailable
			message = "Kontrolli i sigurisë nuk është i disponueshëm. Provo pak më vonë."
			uh.Log.Error("Turnstile validation unavailable", zap.Error(err))
		} else if errors.Is(err, auth.ErrTurnstileRequired) {
			message = "Përfundo kontrollin e sigurisë para se të vazhdosh."
		}
		writeJSONError(w, message, status)
		return
	}

	ctx := r.Context()
	username := form.Username
	password := form.Password

	user, err := uh.userRepository.GetByUsername(ctx, username)
	if err != nil && !errors.Is(err, repos.ErrUserNotFound) {
		writeJSONError(w, "Internal server error", http.StatusInternalServerError)
		uh.Log.Error("failed to fetch user", zap.Error(err))
		return
	}

	if user == nil {
		user, err = uh.createUser(ctx, username, password)
	} else {
		err = uh.authenticateUser(user, password)
	}
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	uh.loginUser(w, user)

	// "next" is attacker-controllable, so it is reduced to an in-app path
	// before it reaches the Location header.
	// #nosec G710 -- redirect.Safe reduces the value to an in-app path; see pkg/utils/redirect and its tests.
	http.Redirect(w, r, redirect.Safe(r.URL.Query().Get("next")), http.StatusSeeOther)
}

func requestIP(r *http.Request) string {
	for _, header := range []string{"CF-Connecting-IP", "X-Real-IP"} {
		if value := strings.TrimSpace(r.Header.Get(header)); value != "" {
			return value
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return ip
	}
	return r.RemoteAddr
}

func (uh *UserHandler) Logout(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, auth.ClearSessionCookie())
	http.SetCookie(w, auth.ClearLegacyUserCookie())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(`{"message":"logged out successfully"}`)); err != nil {
		uh.Log.Error("error writing response", zap.Error(err))
	}
}

func (uh *UserHandler) createUser(ctx context.Context, username, password string) (*models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		uh.Log.Error("hash error", zap.Error(err))
		return nil, errors.New("sorry, something went wrong")
	}
	u := &models.User{Username: username, Password: string(hash)}
	if err := uh.userRepository.Create(ctx, u); err != nil {
		uh.Log.Error("create error", zap.Error(err))
		return nil, errors.New("sorry, something went wrong")
	}
	return u, nil
}

func (uh *UserHandler) authenticateUser(u *models.User, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return errors.New("invalid credentials")
	}
	return nil
}

// loginUser issues the session cookie. The username is not mirrored into a
// second, script-readable cookie any more - the header renders it server-side
// from this same token instead.
func (uh *UserHandler) loginUser(w http.ResponseWriter, u *models.User) {
	token := auth.CreateToken(u.ID, u.Username, auth.TokenTTL*time.Second)

	http.SetCookie(w, auth.NewSessionCookie(token, auth.TokenTTL*time.Second))
	http.SetCookie(w, auth.ClearLegacyUserCookie())
}

func writeJSONError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
