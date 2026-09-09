package repos

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"go.uber.org/zap"
	"spyal/cache"
	"spyal/core"
	"spyal/models"
)

var (
	ErrRoundNotFound  = errors.New("round not found")
	ErrNotParticipant = errors.New("user is not a participant of this round")
)

type RoundRepository interface {
	repoInterface
	Create(ctx context.Context, r *models.Round) error
	GetLatestByGame(ctx context.Context, gameID int64) (*models.Round, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	AddParticipant(ctx context.Context, roundID, userID int64, isSpy bool) error
	GetPlayers(ctx context.Context, roundID int64) ([]*models.RoundPlayer, error)

	// Round lifecycle
	SetWords(ctx context.Context, roundID, wordID, spyWordID int64) error
	Start(ctx context.Context, roundID int64, spyIDs []int64, duration time.Duration, endsAt time.Time) error
	BeginVoting(ctx context.Context, roundID int64, voteEndsAt time.Time) error
	Finish(ctx context.Context, roundID int64) error

	// Voting and scoring
	CastVote(ctx context.Context, roundID, voterID, suspectID int64) error
	GetVotes(ctx context.Context, roundID int64) ([]models.Vote, error)
	AddScores(ctx context.Context, roundID int64, points map[int64]int) error
	CarryScores(ctx context.Context, fromRound, toRound int64) error
}

type roundRepo struct {
	repo
}

func NewRoundRepo(db sqlx.ExtContext) RoundRepository {
	return &roundRepo{repo: repo{db: db}}
}

func playersKey(roundID int64) string {
	return fmt.Sprintf("players:%d", roundID)
}

func roundKey(roundID int64) string {
	return fmt.Sprintf("rounds_%d", roundID)
}

func (r *roundRepo) Create(ctx context.Context, rnd *models.Round) error {
	if rnd.RoundNumber == 0 {
		rnd.RoundNumber = 1
	}
	if rnd.DurationSeconds == 0 {
		rnd.DurationSeconds = models.DefaultRoundSeconds
	}

	query := `
		INSERT INTO rounds (game_id, word_id, spy_word_id, round_number, duration_seconds)
		VALUES (:game_id, :word_id, :spy_word_id, :round_number, :duration_seconds)
		RETURNING id, created_at, status`
	rows, err := sqlx.NamedQueryContext(ctx, r.db, query, rnd)
	if err != nil {
		return fmt.Errorf("create round: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&rnd.ID, &rnd.CreatedAt, &rnd.Status); err != nil {
			return fmt.Errorf("scan returning: %w", err)
		}
	}

	data, _ := json.Marshal(rnd)
	_ = cache.Set(ctx, roundKey(rnd.ID), string(data), time.Hour)
	return nil
}

func (r *roundRepo) GetLatestByGame(ctx context.Context, gameID int64) (*models.Round, error) {
	var rnd models.Round
	err := sqlx.GetContext(ctx, r.db, &rnd,
		`SELECT * FROM rounds
		 WHERE game_id=$1
		 ORDER BY round_number DESC, created_at DESC
		 LIMIT 1`, gameID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRoundNotFound
		}
		return nil, fmt.Errorf("get latest round: %w", err)
	}
	return &rnd, nil
}

func (r *roundRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE rounds SET status=$1 WHERE id=$2`, status, id); err != nil {
		return fmt.Errorf("update round status: %w", err)
	}
	_ = cache.Delete(ctx, roundKey(id))
	return nil
}

// SetWords swaps in the pair drawn for this round. Words are chosen at deal
// time rather than at room creation so a room that sits open for an hour does
// not leak a stale pair.
func (r *roundRepo) SetWords(ctx context.Context, roundID, wordID, spyWordID int64) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE rounds SET word_id = $2, spy_word_id = $3 WHERE id = $1`,
		roundID, wordID, spyWordID); err != nil {
		return fmt.Errorf("set round words: %w", err)
	}
	_ = cache.Delete(ctx, roundKey(roundID))
	return nil
}

// Start marks who the spies are and opens the discussion window.
func (r *roundRepo) Start(
	ctx context.Context,
	roundID int64,
	spyIDs []int64,
	duration time.Duration,
	endsAt time.Time,
) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE game_participants SET is_spy = (user_id = ANY($2::int[]))
		 WHERE round_id = $1`, roundID, pq.Array(spyIDs)); err != nil {
		return fmt.Errorf("assign spies: %w", err)
	}

	if _, err := r.db.ExecContext(ctx,
		`UPDATE rounds
		 SET status = $2, started_at = NOW(), ends_at = $3, duration_seconds = $4
		 WHERE id = $1`,
		roundID, models.RoundInProgress, endsAt, int(duration.Seconds())); err != nil {
		return fmt.Errorf("start round: %w", err)
	}

	_ = cache.Delete(ctx, roundKey(roundID))
	_ = cache.Delete(ctx, playersKey(roundID))
	return nil
}

func (r *roundRepo) BeginVoting(ctx context.Context, roundID int64, voteEndsAt time.Time) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE rounds SET status = $2, vote_ends_at = $3 WHERE id = $1`,
		roundID, models.RoundVoting, voteEndsAt); err != nil {
		return fmt.Errorf("begin voting: %w", err)
	}
	_ = cache.Delete(ctx, roundKey(roundID))
	return nil
}

func (r *roundRepo) Finish(ctx context.Context, roundID int64) error {
	return r.UpdateStatus(ctx, roundID, models.RoundFinished)
}

func (r *roundRepo) AddParticipant(
	ctx context.Context,
	roundID, userID int64,
	isSpy bool,
) error {
	const q = `
		INSERT INTO game_participants (round_id, user_id, is_spy)
		VALUES ($1, $2, $3)
		ON CONFLICT (round_id, user_id) DO NOTHING`
	if _, err := r.db.ExecContext(ctx, q, roundID, userID, isSpy); err != nil {
		return fmt.Errorf("add participant: %w", err)
	}
	_ = cache.Delete(ctx, playersKey(roundID))
	return nil
}

func (r *roundRepo) GetPlayers(ctx context.Context, roundID int64) ([]*models.RoundPlayer, error) {
	key := playersKey(roundID)

	if cached, err := cache.Get(ctx, key); err == nil && cached != "" {
		var out []*models.RoundPlayer
		unmarshalErr := json.Unmarshal([]byte(cached), &out)
		if unmarshalErr == nil {
			return out, nil
		}
		core.Logger.Warn("players cache unmarshal failed", zap.Error(unmarshalErr))
	}

	var players []*models.RoundPlayer
	if err := sqlx.SelectContext(ctx, r.db, &players, `
		SELECT gp.user_id, gp.is_spy, gp.score, u.username
		FROM game_participants gp
		JOIN users u ON u.id = gp.user_id
		WHERE gp.round_id = $1
		ORDER BY gp.joined_at`, roundID); err != nil {
		return nil, fmt.Errorf("get players: %w", err)
	}

	if data, err := json.Marshal(players); err == nil {
		_ = cache.Set(ctx, key, string(data), time.Hour)
	}
	return players, nil
}

// CastVote records an accusation. Voting twice replaces the earlier vote, which
// keeps the "everyone has voted" check a simple count.
func (r *roundRepo) CastVote(ctx context.Context, roundID, voterID, suspectID int64) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO votes (round_id, voter_id, suspect_id)
		SELECT $1, $2, $3
		WHERE EXISTS (
			SELECT 1 FROM game_participants
			WHERE round_id = $1 AND user_id = $2
		) AND EXISTS (
			SELECT 1 FROM game_participants
			WHERE round_id = $1 AND user_id = $3
		)
		ON CONFLICT (round_id, voter_id)
		DO UPDATE SET suspect_id = EXCLUDED.suspect_id, cast_at = NOW()`,
		roundID, voterID, suspectID)
	if err != nil {
		return fmt.Errorf("cast vote: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotParticipant
	}
	return nil
}

func (r *roundRepo) GetVotes(ctx context.Context, roundID int64) ([]models.Vote, error) {
	var votes []models.Vote
	if err := sqlx.SelectContext(ctx, r.db, &votes,
		`SELECT round_id, voter_id, suspect_id FROM votes WHERE round_id = $1`,
		roundID); err != nil {
		return nil, fmt.Errorf("get votes: %w", err)
	}
	return votes, nil
}

func (r *roundRepo) AddScores(ctx context.Context, roundID int64, points map[int64]int) error {
	if len(points) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(points))
	deltas := make([]int64, 0, len(points))
	for id, delta := range points {
		ids = append(ids, id)
		deltas = append(deltas, int64(delta))
	}

	if _, err := r.db.ExecContext(ctx, `
		UPDATE game_participants gp
		SET score = gp.score + d.delta
		FROM unnest($2::int[], $3::int[]) AS d(user_id, delta)
		WHERE gp.round_id = $1 AND gp.user_id = d.user_id`,
		roundID, pq.Array(ids), pq.Array(deltas)); err != nil {
		return fmt.Errorf("add scores: %w", err)
	}

	_ = cache.Delete(ctx, playersKey(roundID))
	return nil
}

// CarryScores copies running totals into the next round so the scoreboard is
// cumulative across a game.
func (r *roundRepo) CarryScores(ctx context.Context, fromRound, toRound int64) error {
	if _, err := r.db.ExecContext(ctx, `
		UPDATE game_participants gp
		SET score = prev.score
		FROM game_participants prev
		WHERE gp.round_id = $2
		  AND prev.round_id = $1
		  AND prev.user_id = gp.user_id`, fromRound, toRound); err != nil {
		return fmt.Errorf("carry scores: %w", err)
	}
	_ = cache.Delete(ctx, playersKey(toRound))
	return nil
}
