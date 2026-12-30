-- Add configurable duration windows to leagues and store daily board difficulty on league results.

ALTER TABLE leagues
    ADD COLUMN duration_kind VARCHAR(16) NOT NULL DEFAULT '7d',
    ADD COLUMN start_date DATE NOT NULL DEFAULT CURRENT_DATE,
    ADD COLUMN end_date DATE NOT NULL DEFAULT (CURRENT_DATE + 6);

UPDATE leagues
SET start_date = created_at::date,
    end_date = created_at::date + 6;

ALTER TABLE leagues
    ADD CONSTRAINT leagues_duration_kind_check CHECK (duration_kind IN ('7d', '30d', 'custom')),
    ADD CONSTRAINT leagues_date_range_check CHECK (end_date >= start_date);

ALTER TABLE league_results
    ADD COLUMN difficulty VARCHAR(16) NOT NULL DEFAULT 'any'
    CHECK (difficulty IN ('any', 'easy', 'medium', 'hard'));
