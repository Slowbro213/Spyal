-- Discussion and voting are distinct phases, so rounds need a state for each.
ALTER TYPE round_status ADD VALUE IF NOT EXISTS 'voting' AFTER 'in_progress';

-- Round timing. The server owns the clock; clients only render the deadline.
ALTER TABLE rounds
    ADD COLUMN IF NOT EXISTS duration_seconds INT NOT NULL DEFAULT 300,
    ADD COLUMN IF NOT EXISTS started_at   TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS ends_at      TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS vote_ends_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS round_number INT NOT NULL DEFAULT 1;

-- Points carry across the rounds of a single game.
ALTER TABLE game_participants
    ADD COLUMN IF NOT EXISTS score INT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS votes (
    round_id   INT NOT NULL,
    voter_id   INT NOT NULL,
    suspect_id INT NOT NULL,
    cast_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (round_id, voter_id),
    CONSTRAINT fk_vote_round   FOREIGN KEY (round_id)   REFERENCES rounds(id) ON DELETE CASCADE,
    CONSTRAINT fk_vote_voter   FOREIGN KEY (voter_id)   REFERENCES users(id)  ON DELETE CASCADE,
    CONSTRAINT fk_vote_suspect FOREIGN KEY (suspect_id) REFERENCES users(id)  ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_votes_round ON votes (round_id);
CREATE INDEX IF NOT EXISTS idx_rounds_game_created ON rounds (game_id, created_at DESC);
