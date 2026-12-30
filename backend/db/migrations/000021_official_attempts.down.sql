DROP TABLE IF EXISTS player_activity;

ALTER INDEX idx_league_members_player RENAME TO idx_league_members_token;
ALTER TABLE league_members RENAME CONSTRAINT league_members_league_code_player_key_key TO league_members_league_code_member_token_key;
ALTER TABLE league_members RENAME COLUMN player_key TO member_token;

CREATE TABLE league_results (
    id BIGSERIAL PRIMARY KEY,
    league_code VARCHAR(16) NOT NULL REFERENCES leagues(code) ON DELETE CASCADE,
    member_id BIGINT NOT NULL REFERENCES league_members(id) ON DELETE CASCADE,
    play_date DATE NOT NULL,
    won BOOLEAN NOT NULL,
    duration_ms BIGINT NOT NULL CHECK (duration_ms >= 0),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    difficulty VARCHAR(16) NOT NULL DEFAULT 'any' CHECK (difficulty IN ('any', 'easy', 'medium', 'hard')),
    UNIQUE (league_code, member_id, play_date)
);

CREATE INDEX idx_league_results_league_date
    ON league_results (league_code, play_date);

-- Losses did not exist before this migration.
DELETE FROM game_results WHERE NOT won;

DROP INDEX idx_game_results_leaderboard;
CREATE INDEX idx_game_results_leaderboard
    ON game_results (theme, play_date, duration_ms, attempts, completed_at, id)
    WHERE modality = 'daily' AND player_name IS NOT NULL;

ALTER TABLE game_results
    DROP COLUMN correct_count,
    DROP COLUMN won,
    DROP COLUMN official,
    DROP COLUMN player_key;

ALTER TABLE game_sessions
    DROP COLUMN official,
    DROP COLUMN player_key;
