-- Relax hardcoded 2026 season upper bounds and index active categories by game_mode.
ALTER TABLE brasileirao_seasons DROP CONSTRAINT IF EXISTS brasileirao_seasons_year_check;
ALTER TABLE brasileirao_seasons ADD CONSTRAINT brasileirao_seasons_year_check CHECK (year BETWEEN 2018 AND 2100);

ALTER TABLE conmebol_seasons DROP CONSTRAINT IF EXISTS conmebol_seasons_year_check;
ALTER TABLE conmebol_seasons ADD CONSTRAINT conmebol_seasons_year_check CHECK (year BETWEEN 2012 AND 2100);

CREATE INDEX IF NOT EXISTS idx_categories_mode_active ON categories(game_mode, id) WHERE is_active;
