package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const turnstileSiteverifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

var (
	ErrTurnstileRequired      = errors.New("complete the security check")
	ErrTurnstileInvalid       = errors.New("security check failed; please try again")
	ErrTurnstileUnavailable   = errors.New("security check is temporarily unavailable")
	ErrTurnstileNotConfigured = errors.New("security check is not configured")
)

// TurnstileVerifier validates the short-lived token produced by Cloudflare's
// browser widget. Endpoint is exported so tests can use a local Siteverify
// server without making external requests.
type TurnstileVerifier struct {
	Secret   string
	Endpoint string
	Client   *http.Client
	Required bool
}

type turnstileResponse struct {
	Success    bool     `json:"success"`
	Action     string   `json:"action"`
	ErrorCodes []string `json:"error-codes"`
}

func NewTurnstileVerifier() *TurnstileVerifier {
	secret := strings.TrimSpace(os.Getenv("TURNSTILE_SECRET_KEY"))
	production := strings.EqualFold(os.Getenv("STAGE"), "production") ||
		strings.EqualFold(os.Getenv("ENV"), "production")
	return &TurnstileVerifier{
		Secret:   secret,
		Endpoint: turnstileSiteverifyURL,
		Client:   &http.Client{Timeout: 5 * time.Second},
		Required: production || os.Getenv("TURNSTILE_SITE_KEY") != "" || secret != "",
	}
}

func (v *TurnstileVerifier) Verify(ctx context.Context, token, remoteIP string) error {
	if v.Secret == "" {
		if v.Required {
			return ErrTurnstileNotConfigured
		}
		return nil
	}
	if strings.TrimSpace(token) == "" {
		return ErrTurnstileRequired
	}
	if len(token) > 2048 {
		return ErrTurnstileInvalid
	}

	form := url.Values{
		"secret":   {v.Secret},
		"response": {token},
	}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.Endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("create Turnstile request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := v.Client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrTurnstileUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: Siteverify returned %s", ErrTurnstileUnavailable, res.Status)
	}

	var result turnstileResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return fmt.Errorf("%w: decode response: %v", ErrTurnstileUnavailable, err)
	}
	if !result.Success || (result.Action != "" && result.Action != "login") {
		return fmt.Errorf("%w: %s", ErrTurnstileInvalid, strings.Join(result.ErrorCodes, ","))
	}

	return nil
}
