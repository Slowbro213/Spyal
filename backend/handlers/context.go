package handlers

import (
	"encoding/json"
	"net/http"

	"spyal/core"
)

// The auth middleware stashes the verified identity on the request context.
// These helpers are the only place handlers reach for it, so the key names live
// in one spot.

func userIDFrom(r *http.Request) (int64, bool) {
	id, ok := r.Context().Value(core.CtxUserID).(int64)
	return id, ok
}

func usernameFrom(r *http.Request) (string, bool) {
	name, ok := r.Context().Value(core.CtxUsername).(string)
	return name, ok
}

// writeJSON sends a successful JSON response. Failures go through
// writeJSONError, which carries its own status code.
func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(body)
}
