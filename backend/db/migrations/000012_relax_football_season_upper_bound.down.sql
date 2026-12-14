DROP INDEX IF EXISTS idx_categories_mode_active;

ALTER TABLE conmebol_seasons DROP CONSTRAINT IF EXISTS conmebol_seasons_year_check;
ALTER TABLE conmebol_seasons ADD CONSTRAINT conmebol_seasons_year_check CHECK (year BETWEEN 2012 AND 2026);

ALTER TABLE brasileirao_seasons DROP CONSTRAINT IF EXISTS brasileirao_seasons_year_check;
ALTER TABLE brasileirao_seasons ADD CONSTRAINT brasileirao_seasons_year_check CHECK (year BETWEEN 2018 AND 2026);
