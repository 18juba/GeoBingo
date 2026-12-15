-- Add waiting room lifecycle and participant tracking for friend challenges.

ALTER TABLE challenge_boards
    ADD COLUMN status VARCHAR(16) NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting', 'started')),
    ADD COLUMN started_at TIMESTAMPTZ;

CREATE TABLE challenge_participants (
    id BIGSERIAL PRIMARY KEY,
    challenge_code VARCHAR(16) NOT NULL REFERENCES challenge_boards(code) ON DELETE CASCADE,
    participant_token VARCHAR(64) NOT NULL UNIQUE,
    player_name VARCHAR(40) NOT NULL,
    is_host BOOLEAN NOT NULL DEFAULT FALSE,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    session_id TEXT REFERENCES game_sessions(id) ON DELETE SET NULL,
    completed_at TIMESTAMPTZ,
    won BOOLEAN,
    correct_count SMALLINT CHECK (correct_count BETWEEN 0 AND 9),
    duration_ms BIGINT CHECK (duration_ms >= 0)
);

CREATE INDEX idx_challenge_participants_code_joined
    ON challenge_participants (challenge_code, joined_at, id);

CREATE INDEX idx_challenge_participants_session
    ON challenge_participants (session_id)
    WHERE session_id IS NOT NULL;
