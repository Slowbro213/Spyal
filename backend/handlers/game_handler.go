package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"encoding/json"
	"net/http"
	"spyal/cache"
	"spyal/core"
	"spyal/dto/requests"
	"spyal/models"
	"spyal/pkg/pages"
	"spyal/pkg/utils/renderer"
	"spyal/pkg/utils/room"
	"spyal/repos"

	"go.uber.org/zap"
)

const (
	keyTitle         = "title"
	errFetchingGames = "Kishte një problem në marrjen e lojrave."
)

type GameHandler struct {
	core.Handler
	gameRepo  repos.GameRepository
	roundRepo repos.RoundRepository
	wordRepo  repos.WordRepository
}

func NewGameHandler(l *zap.Logger, g repos.GameRepository,
	r repos.RoundRepository, w repos.WordRepository) *GameHandler {
	return &GameHandler{
		Handler: core.Handler{
			Log: l,
		},
		gameRepo:  g,
		roundRepo: r,
		wordRepo:  w,
	}
}

func (gh *GameHandler) Index(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	searchQuery := r.URL.Query().Get("q")

	games, err := gh.gameRepo.GetPublicActive(ctx, searchQuery)

	if err != nil {
		gh.Log.Error("Error while fetching public active games: ", zap.Error(err))
		if pages.IsFragment(r) {
			w.WriteHeader(http.StatusInternalServerError)
			if _, writeErr := w.Write([]byte(errFetchingGames)); writeErr != nil {
				gh.Log.Error("Error writing response: ", zap.Error(writeErr))
			}
		} else {
			http.Error(w, errFetchingGames, http.StatusInternalServerError)
		}

		return
	}

	props := map[string]any{
		"Games":       games,
		"SearchQuery": searchQuery,
	}

	err = renderer.Render(w, r, props,
		pages.LayoutBase,
		pages.PageGames,
	)

	if err != nil {
		gh.Log.Error("Error Rendering Games page: ", zap.Error(err))
		if !pages.IsFragment(r) {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}

func (gh *GameHandler) CreateGamePage(w http.ResponseWriter, r *http.Request) {
	props := map[string]any{keyTitle: "Spyfall Shqip - Krijo Lojë"}
	err := renderer.Render(w, r, props,
		pages.LayoutBase,
		pages.PageCreate,
	)
	if err != nil {
		gh.Log.Error("Error while rendering Create Game Page: ", zap.Error(err))
	}
}

func (gh *GameHandler) CreateRemoteGamePage(w http.ResponseWriter, r *http.Request) {
	props := map[string]any{keyTitle: "Spyfall Shqip - Krijo Lojë Online"}
	err := renderer.Render(w, r, props,
		pages.LayoutBase,
		pages.PageRemote,
	)
	if err != nil {
		gh.Log.Error("Error while rendering Create Remote Game Page: ", zap.Error(err))
	}
}

func (gh *GameHandler) CreateLocalGamePage(w http.ResponseWriter, r *http.Request) {
	props := map[string]any{keyTitle: "Spyfall Shqip - Lojë Lokale"}
	err := renderer.Render(w, r, props,
		pages.LayoutBase,
		pages.PageLocal,
	)
	if err != nil {
		gh.Log.Error("Error while rendering Create Local Game Page: ", zap.Error(err))
	}
}

func (gh *GameHandler) CreateRemoteGame(w http.ResponseWriter, r *http.Request) {
	body, ok := gh.decodeForm(w, r)
	if !ok {
		return
	}

	roomID, err := room.GenerateRoomID()
	if err != nil {
		gh.Log.Error("error generating room ID", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	ctx := r.Context()

	userID, ok := userIDFrom(r)
	if !ok {
		gh.Log.Error("missing or malformed user id in context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	username, ok := usernameFrom(r)
	if !ok {
		gh.Log.Error("missing or malformed username in context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	gameName := "loja e " + username
	if body.GameName != nil && *body.GameName != "" {
		gameName = *body.GameName
	}

	newGame := &models.Game{
		RoomID:     roomID,
		HostID:     userID,
		Name:       gameName,
		SpyNumber:  body.SpyNumber,
		MaxPlayers: body.MaxNumbers,
		Private:    body.IsPrivate,
		CreatedAt:  time.Now().UTC(),
	}

	if err = gh.persist(ctx, newGame, userID); err != nil {
		gh.Log.Error("failed to create game", zap.Error(err))
		http.Error(w, "Sorry, there was a problem creating your game", http.StatusInternalServerError)
		return
	}

	gh.Log.Info("stored game", zap.String("roomID", roomID))
	if err = cache.Delete(ctx, "public_active_waiting"); err != nil {
		gh.Log.Error("game creation cache error", zap.Error(err))
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"roomID": roomID})
}

// persist stores the game, its opening round and the host as first participant.
func (gh *GameHandler) persist(ctx context.Context, g *models.Game, hostID int64) error {
	if err := gh.gameRepo.Create(ctx, g); err != nil {
		return fmt.Errorf("save game: %w", err)
	}

	// A pair is reserved now only because the columns are NOT NULL; the engine
	// draws the real pair when the host actually starts the round, so a room
	// left open for an hour cannot leak a stale word.
	pair, err := gh.wordRepo.RandomPair(ctx, nil)
	if err != nil {
		return fmt.Errorf("retrieve words: %w", err)
	}

	firstRound := &models.Round{
		GameID:  g.ID,
		Word:    pair.MainID,
		SpyWord: pair.RelatedID,
	}
	if err := gh.roundRepo.Create(ctx, firstRound); err != nil {
		return fmt.Errorf("save round: %w", err)
	}

	if err := gh.roundRepo.AddParticipant(ctx, firstRound.ID, hostID, false); err != nil {
		return fmt.Errorf("add host as participant: %w", err)
	}

	return nil
}

// decodeForm reads and validates the create-game body, writing the error
// response itself when the payload is unusable.
func (gh *GameHandler) decodeForm(w http.ResponseWriter, r *http.Request) (requests.RemoteGameForm, bool) {
	var body requests.RemoteGameForm

	rawBody, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(rawBody))

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		gh.Log.Error("failed to decode JSON", zap.Error(err))
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return body, false
	}

	if err := body.Validate(); err != nil {
		gh.Log.Info("invalid game form", zap.Error(err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return body, false
	}

	return body, true
}
