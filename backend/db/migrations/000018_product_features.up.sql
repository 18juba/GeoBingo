-- Add challenge rematch link, private friend leagues and anonymous daily funnel metrics.

ALTER TABLE challenge_boards
    ADD COLUMN rematch_code VARCHAR(16) CHECK (rematch_code IS NULL OR rematch_code ~ '^[A-Z0-9]{6,16}$');

CREATE TABLE leagues (
    code VARCHAR(16) PRIMARY KEY,
    name VARCHAR(60) NOT NULL,
    theme VARCHAR(40) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT leagues_code_format CHECK (code ~ '^[A-Z0-9]{6,16}$')
);

CREATE TABLE league_members (
    id BIGSERIAL PRIMARY KEY,
    league_code VARCHAR(16) NOT NULL REFERENCES leagues(code) ON DELETE CASCADE,
    member_token VARCHAR(64) NOT NULL,
    player_name VARCHAR(40) NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (league_code, member_token)
);

CREATE INDEX idx_league_members_token
    ON league_members (member_token);

CREATE TABLE league_results (
    id BIGSERIAL PRIMARY KEY,
    league_code VARCHAR(16) NOT NULL REFERENCES leagues(code) ON DELETE CASCADE,
    member_id BIGINT NOT NULL REFERENCES league_members(id) ON DELETE CASCADE,
    play_date DATE NOT NULL,
    won BOOLEAN NOT NULL,
    duration_ms BIGINT NOT NULL CHECK (duration_ms >= 0),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (league_code, member_id, play_date)
);

CREATE INDEX idx_league_results_league_date
    ON league_results (league_code, play_date);

CREATE TABLE daily_funnel_metrics (
    metric_date DATE NOT NULL,
    event_name VARCHAR(40) NOT NULL,
    theme VARCHAR(40) NOT NULL DEFAULT '',
    modality VARCHAR(24) NOT NULL DEFAULT '',
    count BIGINT NOT NULL DEFAULT 0 CHECK (count >= 0),
    PRIMARY KEY (metric_date, event_name, theme, modality)
);
