ALTER TABLE game_sessions
 ADD COLUMN started_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 ADD COLUMN completed_at TIMESTAMPTZ;
CREATE TABLE game_results (
 id BIGSERIAL PRIMARY KEY,
 session_key CHAR(64) NOT NULL UNIQUE,
 theme VARCHAR(40) NOT NULL,
 modality VARCHAR(20) NOT NULL CHECK (modality IN ('daily','practice')),
 board_id BIGINT REFERENCES daily_boards(id),
 play_date DATE,
 started_at TIMESTAMPTZ NOT NULL,
 completed_at TIMESTAMPTZ NOT NULL,
 duration_ms BIGINT NOT NULL CHECK (duration_ms >= 0),
 attempts INTEGER NOT NULL CHECK (attempts >= 9),
 player_name VARCHAR(40),
 CHECK (completed_at >= started_at),
 CHECK ((modality='daily' AND board_id IS NOT NULL AND play_date IS NOT NULL) OR (modality='practice' AND board_id IS NULL AND play_date IS NULL))
);
CREATE INDEX idx_game_results_leaderboard ON game_results(theme,play_date,duration_ms,attempts,completed_at,id)
 WHERE modality='daily' AND player_name IS NOT NULL;
