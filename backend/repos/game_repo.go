package repos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"spyal/cache"
	"spyal/models"
)

var ErrGameNotFound = errors.New("game not found")

// publicListTTL is short: the lobby list changes as rooms open and fill.
const publicListTTL = 5 * time.Minute

type GameRepository interface {
	repoInterface
	Create(context.Context, *models.Game) error
	GetPublicActive(context.Context, string) ([]*models.Game, error)
}

type gameRepo struct {
	repo
}

func NewGameRepo(db sqlx.ExtContext) GameRepository {
	return &gameRepo{repo: repo{db: db}}
}

func (r *gameRepo) Create(ctx context.Context, g *models.Game) error {
	query := `
		INSERT INTO games (host_id, room_id, spy_number, max_players, name, private)
		VALUES (:host_id, :room_id, :spy_number, :max_players, :name, :private)
		RETURNING id, created_at`
	rows, err := sqlx.NamedQueryContext(ctx, r.db, query, g)
	if err != nil {
		return fmt.Errorf("create game: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&g.ID, &g.CreatedAt); err != nil {
			return fmt.Errorf("scan returning: %w", err)
		}
	}

	data, _ := json.Marshal(g)
	_ = cache.Set(ctx, g.TableName()+g.RoomID, string(data), time.Hour)
	_ = cache.Delete(ctx, "public_active")
	return nil
}

func (r *gameRepo) GetPublicActive(ctx context.Context, searchTerm string) ([]*models.Game, error) {
	key := "public_active_waiting"
	if searchTerm != "" {
		key += ":search:" + searchTerm
	}

	if val, err := cache.Get(ctx, key); err == nil && val != "" {
		var cached []*models.Game
		if json.Unmarshal([]byte(val), &cached) == nil {
			return cached, nil
		}
	}

	var games []*models.Game
	sb := `
		SELECT DISTINCT g.*
		FROM games g
		JOIN rounds r ON r.game_id = g.id
		WHERE g.private = false
		  AND g.active = true
		  AND r.status = 'waiting'
	`
	if searchTerm != "" {
		sb += ` AND (g.name ILIKE '%' || $1 || '%' OR g.room_id ILIKE '%' || $1 || '%')`
	}
	sb += ` ORDER BY g.created_at DESC`

	if searchTerm != "" {
		if err := sqlx.SelectContext(ctx, r.db, &games, sb, searchTerm); err != nil {
			return nil, fmt.Errorf("get public active waiting games: %w", err)
		}
	} else {
		if err := sqlx.SelectContext(ctx, r.db, &games, sb); err != nil {
			return nil, fmt.Errorf("get public active waiting games: %w", err)
		}
	}

	data, _ := json.Marshal(games)
	_ = cache.Set(ctx, key, string(data), publicListTTL)
	return games, nil
}
