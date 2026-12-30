-- Browsers that asked for a daily reminder. The endpoint is issued by the
-- browser's own push service; no message content is ever stored.
CREATE TABLE push_subscriptions (
    endpoint TEXT PRIMARY KEY CHECK (length(endpoint) <= 1024),
    player_key CHAR(64) NOT NULL,
    hour_utc SMALLINT NOT NULL CHECK (hour_utc BETWEEN 0 AND 23),
    last_sent DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_push_subscriptions_hour
    ON push_subscriptions (hour_utc, last_sent);

CREATE INDEX idx_push_subscriptions_player
    ON push_subscriptions (player_key);
