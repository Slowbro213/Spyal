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
	"spyal/cache"
	"spyal/models"
)

var ErrWordNotFound = errors.New("word not found")

// WordPair is a word together with the near-miss the spy is dealt.
type WordPair struct {
	MainID      int64  `db:"main_id"      json:"-"`
	MainWord    string `db:"main_word"    json:"word"`
	RelatedID   int64  `db:"related_id"   json:"-"`
	RelatedWord string `db:"related_word" json:"spyWord"`
}

type WordRepository interface {
	repoInterface
	Create(ctx context.Context, w *models.Word) error
	AddRelated(ctx context.Context, wordID1, wordID2 int64) error
	RandomPair(ctx context.Context, exclude []int64) (*WordPair, error)
	RandomPairs(ctx context.Context, n int) ([]WordPair, error)
}

type wordRepo struct {
	repo
}

func NewWordRepo(db sqlx.ExtContext) WordRepository {
	return &wordRepo{repo: repo{db: db}}
}

func (r *wordRepo) Create(ctx context.Context, w *models.Word) error {
	query := `INSERT INTO words (word) VALUES (:word) RETURNING id`
	rows, err := sqlx.NamedQueryContext(ctx, r.db, query, w)
	if err != nil {
		return fmt.Errorf("create word: %w", err)
	}
	defer rows.Close()
	if rows.Next() {
		if err := rows.Scan(&w.ID); err != nil {
			return fmt.Errorf("scan id: %w", err)
		}
	}
	data, _ := json.Marshal(w)
	_ = cache.Set(ctx, w.CacheKey(), string(data), time.Hour)
	return nil
}

func (r *wordRepo) AddRelated(ctx context.Context, wordID1, wordID2 int64) error {
	if wordID1 == wordID2 {
		return errors.New("cannot relate word to itself")
	}
	if wordID1 > wordID2 {
		wordID1, wordID2 = wordID2, wordID1
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO word_related (word_id_1, word_id_2) VALUES ($1, $2)
		 ON CONFLICT DO NOTHING`, wordID1, wordID2)
	if err != nil {
		return fmt.Errorf("add related: %w", err)
	}
	return nil
}

// pairQuery draws whole rows from the relation table rather than picking a word
// and hoping it has a neighbour, which guarantees the spy always gets a real
// near-miss instead of the word itself. The coin flip decides which side of the
// stored pair becomes the group's word.
const pairQuery = `
	WITH picked AS (
		SELECT word_id_1, word_id_2, (random() < 0.5) AS flip
		FROM   word_related
		WHERE  ($1::int[] IS NULL
		        OR NOT (word_id_1 = ANY($1::int[]) OR word_id_2 = ANY($1::int[])))
		ORDER  BY random()
		LIMIT  $2
	)
	SELECT wm.id AS main_id,    wm.word AS main_word,
	       ws.id AS related_id, ws.word AS related_word
	FROM picked p
	JOIN words wm ON wm.id = CASE WHEN p.flip THEN p.word_id_2 ELSE p.word_id_1 END
	JOIN words ws ON ws.id = CASE WHEN p.flip THEN p.word_id_1 ELSE p.word_id_2 END`

// RandomPair returns one pair, skipping any pair touching the excluded word IDs
// so a game does not serve the same words two rounds running.
func (r *wordRepo) RandomPair(ctx context.Context, exclude []int64) (*WordPair, error) {
	var p WordPair
	err := sqlx.GetContext(ctx, r.db, &p, pairQuery, excludeArg(exclude), 1)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Every pair was excluded; fall back to the unrestricted draw
			// rather than failing to start the round.
			if len(exclude) > 0 {
				return r.RandomPair(ctx, nil)
			}
			return nil, ErrWordNotFound
		}
		return nil, fmt.Errorf("random pair: %w", err)
	}
	return &p, nil
}

// RandomPairs backs local pass-and-play: the device is handed a handful of
// pairs up front so it never needs a copy of the word library.
func (r *wordRepo) RandomPairs(ctx context.Context, n int) ([]WordPair, error) {
	var pairs []WordPair
	if err := sqlx.SelectContext(ctx, r.db, &pairs, pairQuery, excludeArg(nil), n); err != nil {
		return nil, fmt.Errorf("random pairs: %w", err)
	}
	if len(pairs) == 0 {
		return nil, ErrWordNotFound
	}
	return pairs, nil
}

func excludeArg(exclude []int64) any {
	if len(exclude) == 0 {
		return nil
	}
	return pq.Array(exclude)
}
