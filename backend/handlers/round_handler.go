package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go.uber.org/zap"

	"spyal/core"
	"spyal/game"
	"spyal/models"
	"spyal/repos"
)

const (
	minRoundSeconds = 60
	maxRoundSeconds = 900
	maxLocalPairs   = 30
)

type RoundHandler struct {
	core.Handler
	engine *game.Engine
	words  repos.WordRepository
}

func NewRoundHandler(l *zap.Logger, e *game.Engine, w repos.WordRepository) *RoundHandler {
	return &RoundHandler{
		Handler: core.Handler{Log: l},
		engine:  e,
		words:   w,
	}
}

type startRequest struct {
	RoomID   string `json:"roomID"`
	Duration int    `json:"duration"`
}

type voteRequest struct {
	RoomID    string `json:"roomID"`
	SuspectID int64  `json:"suspectID"`
}

// Start deals the words and opens discussion. Host only; the engine enforces it.
func (rh *RoundHandler) Start(w http.ResponseWriter, r *http.Request) {
	var body startRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	userID, ok := userIDFrom(r)
	if !ok {
		writeJSONError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err := rh.engine.Start(r.Context(), body.RoomID, userID, roundDuration(body.Duration))
	if err != nil {
		rh.fail(w, "start round", err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

// Vote records an accusation during the voting phase.
func (rh *RoundHandler) Vote(w http.ResponseWriter, r *http.Request) {
	var body voteRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	userID, ok := userIDFrom(r)
	if !ok {
		writeJSONError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := rh.engine.Vote(r.Context(), body.RoomID, userID, body.SuspectID); err != nil {
		rh.fail(w, "cast vote", err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

// Next starts a fresh round in the same room, keeping the scoreboard.
func (rh *RoundHandler) Next(w http.ResponseWriter, r *http.Request) {
	var body startRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	userID, ok := userIDFrom(r)
	if !ok {
		writeJSONError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := rh.engine.Next(r.Context(), body.RoomID, userID, roundDuration(body.Duration)); err != nil {
		rh.fail(w, "next round", err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

// Words hands a local pass-and-play device a batch of word pairs, so the
// browser never needs a copy of the library and cannot read ahead beyond the
// pairs it was given.
func (rh *RoundHandler) Words(w http.ResponseWriter, r *http.Request) {
	n := 10
	if raw := r.URL.Query().Get("n"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			n = parsed
		}
	}
	if n > maxLocalPairs {
		n = maxLocalPairs
	}

	pairs, err := rh.words.RandomPairs(r.Context(), n)
	if err != nil {
		rh.Log.Error("failed to fetch word pairs", zap.Error(err))
		writeJSONError(w, "Kishte një problem në marrjen e fjalëve.", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"pairs": pairs})
}

func (rh *RoundHandler) fail(w http.ResponseWriter, action string, err error) {
	switch {
	case errors.Is(err, game.ErrNotHost):
		writeJSONError(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, game.ErrRoomNotFound), errors.Is(err, repos.ErrRoundNotFound):
		writeJSONError(w, "Dhoma nuk u gjet.", http.StatusNotFound)
	case errors.Is(err, game.ErrNotEnough),
		errors.Is(err, game.ErrWrongPhase),
		errors.Is(err, game.ErrSelfVote),
		errors.Is(err, repos.ErrNotParticipant):
		writeJSONError(w, err.Error(), http.StatusBadRequest)
	default:
		rh.Log.Error("failed to "+action, zap.Error(err))
		writeJSONError(w, "Kishte një problem. Provoni përsëri.", http.StatusInternalServerError)
	}
}

func roundDuration(seconds int) time.Duration {
	if seconds == 0 {
		seconds = models.DefaultRoundSeconds
	}
	if seconds < minRoundSeconds {
		seconds = minRoundSeconds
	}
	if seconds > maxRoundSeconds {
		seconds = maxRoundSeconds
	}
	return time.Duration(seconds) * time.Second
}
