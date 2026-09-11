package requests

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

const (
	// maxUsernameLen mirrors the users.username column width.
	maxUsernameLen = 127
	minPasswordLen = 6
)

type LoginForm struct {
	Username       string `json:"username" form:"username"`
	Password       string `json:"password" form:"password"`
	TurnstileToken string `json:"turnstileToken" form:"cf-turnstile-response"`
}

func NewLoginForm(r *http.Request) (LoginForm, error) {
	var f LoginForm
	ct := r.Header.Get("Content-Type")

	switch {
	case strings.Contains(ct, "application/json"):
		if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
			return f, errors.New("invalid JSON")
		}
	default:
		if err := r.ParseForm(); err != nil {
			return f, errors.New("cannot parse form")
		}
		f.Username = r.PostFormValue("username")
		f.Password = r.PostFormValue("password")
		f.TurnstileToken = r.PostFormValue("cf-turnstile-response")
	}
	return f.Validate()
}

func (f LoginForm) Validate() (LoginForm, error) {
	f.Username = strings.TrimSpace(f.Username)
	f.Password = strings.TrimSpace(f.Password)

	switch {
	case f.Username == "":
		return f, errors.New("username required")
	case f.Password == "":
		return f, errors.New("password required")
	case len(f.Username) > maxUsernameLen:
		return f, errors.New("username too long (max 127)")
	case len(f.Password) < minPasswordLen:
		return f, errors.New("password must be ≥ 6 characters")
	}
	return f, nil
}
