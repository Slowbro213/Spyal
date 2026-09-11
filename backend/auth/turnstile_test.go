package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTurnstileVerifier(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		response string
		wantErr  error
	}{
		{name: "accepts successful login action", response: `{"success":true,"action":"login"}`},
		{name: "accepts test response without action", response: `{"success":true}`},
		{name: "rejects failed challenge", response: `{"success":false,"error-codes":["invalid-input-response"]}`, wantErr: ErrTurnstileInvalid},
		{name: "rejects a token minted for another action", response: `{"success":true,"action":"contact"}`, wantErr: ErrTurnstileInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse form: %v", err)
				}
				if got := r.PostFormValue("secret"); got != "secret" {
					t.Errorf("secret = %q", got)
				}
				if got := r.PostFormValue("response"); got != "token" {
					t.Errorf("response = %q", got)
				}
				if got := r.PostFormValue("remoteip"); got != "192.0.2.1" {
					t.Errorf("remoteip = %q", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.response))
			}))
			defer server.Close()

			verifier := &TurnstileVerifier{
				Secret:   "secret",
				Endpoint: server.URL,
				Client:   server.Client(),
				Required: true,
			}
			err := verifier.Verify(context.Background(), "token", "192.0.2.1")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Verify() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestTurnstileVerifierConfiguration(t *testing.T) {
	t.Parallel()

	if err := (&TurnstileVerifier{}).Verify(context.Background(), "", ""); err != nil {
		t.Fatalf("optional verifier returned %v", err)
	}
	if err := (&TurnstileVerifier{Required: true}).Verify(context.Background(), "", ""); !errors.Is(err, ErrTurnstileNotConfigured) {
		t.Fatalf("required verifier error = %v", err)
	}
	if err := (&TurnstileVerifier{Secret: "secret"}).Verify(context.Background(), "", ""); !errors.Is(err, ErrTurnstileRequired) {
		t.Fatalf("missing token error = %v", err)
	}
}
