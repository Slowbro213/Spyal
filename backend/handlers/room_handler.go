package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	"spyal/cache"
	"spyal/core"
	"spyal/events"
	"spyal/game"
	"spyal/models"
	"spyal/pkg/pages"
	"spyal/pkg/utils/renderer"
	"spyal/repos"
)

// errRoomClosed marks a join that was refused; the response is already written.
var errRoomClosed = errors.New("room not joinable")

type RoomHandler struct {
	core.Handler
	engine    *game.Engine
	roundRepo repos.RoundRepository
}

func NewRoomHandler(l *zap.Logger, e *game.Engine, r repos.RoundRepository) *RoomHandler {
	return &RoomHandler{
		Handler:   core.Handler{Log: l},
		engine:    e,
		roundRepo: r,
	}
}

//nolint:funlen
func (rh *RoomHandler) Show(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 || parts[2] == "" {
		http.Error(w, "Room ID is required", http.StatusBadRequest)
		return
	}
	roomID := parts[2]

	ctx := r.Context()

	userID, ok := userIDFrom(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	username, ok := usernameFrom(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	snap, err := rh.engine.Load(ctx, roomID)
	if err != nil {
		rh.Log.Error("Error loading room: ", zap.Error(err))
		http.Error(w, "Kjo dhomë nuk ekziston.", http.StatusNotFound)
		return
	}

	if !isParticipant(snap.Players, userID) {
		if snap, err = rh.join(ctx, w, snap, roomID, userID, username); err != nil {
			return
		}
	}

	state, err := rh.hydration(ctx, snap, userID, username)
	if err != nil {
		rh.Log.Error("Error encoding room state: ", zap.Error(err))
		http.Error(w, "Kishte një problem në marrjen e lojës", http.StatusInternalServerError)
		return
	}

	props := map[string]any{
		"RoomID":      snap.Game.RoomID,
		"RoomName":    snap.Game.Name,
		"IsPublic":    !snap.Game.Private,
		"MaxPlayers":  snap.Game.MaxPlayers,
		"SpyNumber":   snap.Game.SpyNumber,
		"Players":     snap.Players,
		"UserID":      userID,
		"Username":    username,
		"IsHost":      snap.Game.HostID == userID,
		"CreatedAt":   snap.Game.CreatedAt,
		"RoundNumber": snap.Round.RoundNumber,
		"Status":      snap.Round.Status,
		"MinPlayers":  models.MinPlayers,
		"CanStart":    len(snap.Players) >= models.MinPlayers,
		"State":       state,
	}

	if err := renderer.Render(w, r, props,
		pages.LayoutBase,
		pages.PageRoom,
	); err != nil {
		rh.Log.Error("Error Rendering Room: ", zap.Error(err))
	}
}

//nolint:funlen // one long SQL statement, clearer kept together
func (rh *RoomHandler) Leave(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := userIDFrom(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	type LeaveResult struct {
		RoomID      string `db:"room_id"`
		HostID      int64  `db:"host_id"`
		RoundID     int64  `db:"round_id"`
		HostDeleted bool   `db:"host_deleted"`
	}

	q := `
	WITH target AS (
		SELECT r.id AS round_id, r.game_id, g.room_id, g.host_id
		FROM rounds r
		JOIN games g ON g.id = r.game_id
		JOIN game_participants gp ON gp.round_id = r.id
		WHERE gp.user_id = $1
		  AND r.status <> 'finished'
		ORDER BY r.created_at DESC
		LIMIT 1
	),
	deleted_participant AS (
		DELETE FROM game_participants gp
		WHERE gp.user_id = $1
		  AND gp.round_id IN (SELECT round_id FROM target)
		RETURNING round_id
	),
	deleted_round AS (
		DELETE FROM rounds r
		WHERE r.id IN (SELECT round_id FROM target WHERE host_id = $1)
		RETURNING id
	)
	SELECT t.room_id, t.host_id, t.round_id, dr.id IS NOT NULL AS host_deleted
	FROM target t
	LEFT JOIN deleted_round dr ON dr.id = t.round_id;
	`

	db := rh.roundRepo.DB()
	var result LeaveResult
	err := sqlx.GetContext(ctx, db, &result, q, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "no active round found", http.StatusNotFound)
			return
		}
		rh.Log.Error("leave db error", zap.Error(err))
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err = cache.Delete(ctx, "players:"+result.RoomID); err != nil {
		rh.Log.Error("leave cache error", zap.Error(err))
	}

	if err = cache.Delete(ctx, "public_active_waiting"); err != nil {
		rh.Log.Error("leave cache error", zap.Error(err))
	}

	data := map[string]any{
		"user_id": userID,
		"topic":   result.RoomID,
	}

	if result.HostDeleted {
		if err = cache.Delete(ctx, "round:"+result.RoomID); err != nil {
			rh.Log.Error("leave cache round error", zap.Error(err))
		}
		core.Dispatch(events.NewGameEndEvent(data))
	} else {
		core.Dispatch(events.NewLeftEvent(data))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success":      true,
		"room_id":      result.RoomID,
		"host_left":    userID == result.HostID,
		"host_deleted": result.HostDeleted,
	})
}

// hydration is the JSON blob the room page boots from, so a reload lands back
// in whatever phase the round is in without a second round-trip.
func (rh *RoomHandler) hydration(
	ctx context.Context,
	snap *game.Snapshot,
	userID int64,
	username string,
) (string, error) {
	// A word is pushed to its owner's socket once and never repeated, so a
	// reload mid-round would otherwise lose it. Hand this player their own word
	// back - and nobody else's.
	var role map[string]any
	if word, isSpy, ok := rh.engine.Role(ctx, snap, userID); ok {
		role = map[string]any{"word": word, "isSpy": isSpy}
	}

	state, err := json.Marshal(map[string]any{
		"role":        role,
		"roomID":      snap.Game.RoomID,
		"userID":      userID,
		"username":    username,
		"isHost":      snap.Game.HostID == userID,
		"maxPlayers":  snap.Game.MaxPlayers,
		"minPlayers":  models.MinPlayers,
		"spyNumber":   snap.Game.SpyNumber,
		"status":      snap.Round.Status,
		"roundID":     snap.Round.ID,
		"roundNumber": snap.Round.RoundNumber,
		"endsAt":      unixMilli(snap.Round.EndsAt),
		"voteEndsAt":  unixMilli(snap.Round.VoteEndsAt),
		"players":     snap.Players,
	})
	if err != nil {
		return "", err
	}
	return string(state), nil
}

// join adds a newcomer to the round they just opened. Joining is implicit, but
// only while the round is still waiting: walking in mid-round would hand the
// newcomer no word and let them watch the discussion. Any error has already
// been written to w by the time it is returned.
func (rh *RoomHandler) join(
	ctx context.Context,
	w http.ResponseWriter,
	snap *game.Snapshot,
	roomID string,
	userID int64,
	username string,
) (*game.Snapshot, error) {
	if snap.Round.Status != models.RoundWaiting {
		http.Error(w, "Kjo lojë ka filluar tashmë.", http.StatusConflict)
		return nil, errRoomClosed
	}
	if len(snap.Players) >= snap.Game.MaxPlayers {
		http.Error(w, "Kjo dhomë është plot.", http.StatusConflict)
		return nil, errRoomClosed
	}

	if err := rh.roundRepo.AddParticipant(ctx, snap.Round.ID, userID, false); err != nil {
		rh.Log.Error("Error adding participant", zap.Error(err))
		http.Error(w, "Kishte një problem në shtimin tuaj në lojë", http.StatusInternalServerError)
		return nil, err
	}

	core.Dispatch(events.NewUserJoinedEvent(map[string]any{
		"user_id":  userID,
		"username": username,
		"topic":    roomID,
	}))

	fresh, err := rh.engine.Load(ctx, roomID)
	if err != nil {
		rh.Log.Error("Error reloading room: ", zap.Error(err))
		http.Error(w, "Kishte një problem në marrjen e lojës", http.StatusInternalServerError)
		return nil, err
	}
	return fresh, nil
}

func isParticipant(players []*models.RoundPlayer, userID int64) bool {
	for _, p := range players {
		if p.UserID == userID {
			return true
		}
	}
	return false
}

func unixMilli(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.UnixMilli()
}
