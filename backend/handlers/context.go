package handlers

import (
	"encoding/json"
	"net/http"
)

// The auth middleware stashes the verified identity on the request context.
// These helpers are the only place handlers reach for it, so the key names live
// in one spot.

func userIDFrom(r *http.Request) (int64, bool) {
	id, ok := r.Context().Value("id").(int64)
	return id, ok
}

func usernameFrom(r *http.Request) (string, bool) {
	name, ok := r.Context().Value("username").(string)
	return name, ok
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}
