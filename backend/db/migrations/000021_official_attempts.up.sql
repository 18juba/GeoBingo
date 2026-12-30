-- One official attempt per player and daily board. Players stay anonymous: the
-- browser keeps a random token and only its SHA-256 (player_key) is stored.

ALTER TABLE game_sessions
    ADD COLUMN player_key CHAR(64),
    ADD COLUMN official BOOLEAN NOT NULL DEFAULT FALSE,
    ADD CONSTRAINT game_sessions_official_check
        CHECK (NOT official OR (modality = 'daily' AND player_key IS NOT NULL));

CREATE UNIQUE INDEX idx_game_sessions_official
    ON game_sessions (player_key, board_id)
    WHERE official;

ALTER TABLE game_results
    ADD COLUMN player_key CHAR(64),
    ADD COLUMN official BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN won BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN correct_count SMALLINT NOT NULL DEFAULT 9 CHECK (correct_count BETWEEN 0 AND 9),
    ADD CONSTRAINT game_results_official_check CHECK (NOT official OR modality = 'daily');

-- Results already in the ranking keep their place.
UPDATE game_results SET official = TRUE WHERE modality = 'daily' AND player_name IS NOT NULL;

CREATE UNIQUE INDEX idx_game_results_official
    ON game_results (player_key, board_id)
    WHERE official;

CREATE INDEX idx_game_results_board
    ON game_results (board_id, correct_count, duration_ms)
    WHERE official;

DROP INDEX idx_game_results_leaderboard;
CREATE INDEX idx_game_results_leaderboard
    ON game_results (theme, play_date, duration_ms, attempts, completed_at, id)
    WHERE official AND won AND player_name IS NOT NULL;

-- Leagues read official results directly, so nobody has to register a match by hand.
DROP TABLE league_results;

UPDATE league_members SET member_token = encode(sha256(convert_to(member_token, 'UTF8')), 'hex');
ALTER TABLE league_members RENAME COLUMN member_token TO player_key;
ALTER TABLE league_members RENAME CONSTRAINT league_members_league_code_member_token_key TO league_members_league_code_player_key_key;
ALTER INDEX idx_league_members_token RENAME TO idx_league_members_player;

CREATE TABLE player_activity (
    player_key CHAR(64) NOT NULL,
    activity_date DATE NOT NULL,
    PRIMARY KEY (player_key, activity_date)
);

CREATE INDEX idx_player_activity_date
    ON player_activity (activity_date);
