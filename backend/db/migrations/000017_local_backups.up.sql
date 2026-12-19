-- Store short-lived export codes (24h) for local passport and game history backups.

CREATE TABLE local_backups (
    code VARCHAR(16) PRIMARY KEY,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT local_backups_code_format CHECK (code ~ '^[A-Z0-9]{6,16}$'),
    CONSTRAINT local_backups_payload_object CHECK (jsonb_typeof(payload) = 'object')
);

CREATE INDEX idx_local_backups_expires
    ON local_backups (expires_at);
