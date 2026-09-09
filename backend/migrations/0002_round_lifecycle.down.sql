DROP INDEX IF EXISTS idx_rounds_game_created;
DROP INDEX IF EXISTS idx_votes_round;
DROP TABLE IF EXISTS votes;

ALTER TABLE game_participants DROP COLUMN IF EXISTS score;

ALTER TABLE rounds
    DROP COLUMN IF EXISTS duration_seconds,
    DROP COLUMN IF EXISTS started_at,
    DROP COLUMN IF EXISTS ends_at,
    DROP COLUMN IF EXISTS vote_ends_at,
    DROP COLUMN IF EXISTS round_number;

-- Postgres cannot drop a single enum label, so rebuild the type without 'voting'.
ALTER TABLE rounds ALTER COLUMN status DROP DEFAULT;
ALTER TYPE round_status RENAME TO round_status_old;
CREATE TYPE round_status AS ENUM ('waiting', 'in_progress', 'finished', 'cancelled');
ALTER TABLE rounds
    ALTER COLUMN status TYPE round_status
    USING (CASE WHEN status::text = 'voting' THEN 'in_progress' ELSE status::text END)::round_status;
ALTER TABLE rounds ALTER COLUMN status SET DEFAULT 'waiting';
DROP TYPE round_status_old;
