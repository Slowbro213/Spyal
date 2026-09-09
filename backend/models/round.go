package models

import (
	"time"
)

const (
	// DefaultRoundSeconds is how long discussion runs before voting opens.
	DefaultRoundSeconds = 300
	// VoteSeconds is the window players get to lock in an accusation.
	VoteSeconds = 60
	// MinPlayers is the smallest group the game makes sense with: one spy and
	// two others to compare answers between.
	MinPlayers = 3

	// Points awarded at the end of a round.
	PointsSpyEscaped   = 2
	PointsSpyCaught    = 1
	PointsCorrectGuess = 1
)

// Round statuses. A round walks waiting -> in_progress -> voting -> finished.
const (
	RoundWaiting    = "waiting"
	RoundInProgress = "in_progress"
	RoundVoting     = "voting"
	RoundFinished   = "finished"
	RoundCancelled  = "cancelled"
)

type Round struct {
	ID              int64      `db:"id"               json:"id"`
	GameID          int64      `db:"game_id"          json:"game_id"`
	Status          string     `db:"status"           json:"status"`
	Word            int64      `db:"word_id"          json:"word_id"`
	SpyWord         int64      `db:"spy_word_id"      json:"spy_word_id"`
	RoundNumber     int        `db:"round_number"     json:"round_number"`
	DurationSeconds int        `db:"duration_seconds" json:"duration_seconds"`
	StartedAt       *time.Time `db:"started_at"       json:"started_at"`
	EndsAt          *time.Time `db:"ends_at"          json:"ends_at"`
	VoteEndsAt      *time.Time `db:"vote_ends_at"     json:"vote_ends_at"`
	CreatedAt       time.Time  `db:"created_at"       json:"created_at"`
}

func (r *Round) TableName() string {
	return "rounds"
}

// Vote is one player's accusation within a round.
type Vote struct {
	RoundID   int64 `db:"round_id"   json:"round_id"`
	VoterID   int64 `db:"voter_id"   json:"voter_id"`
	SuspectID int64 `db:"suspect_id" json:"suspect_id"`
}
