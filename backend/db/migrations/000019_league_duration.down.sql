ALTER TABLE league_results
    DROP COLUMN IF EXISTS difficulty;

ALTER TABLE leagues
    DROP CONSTRAINT IF EXISTS leagues_date_range_check,
    DROP CONSTRAINT IF EXISTS leagues_duration_kind_check,
    DROP COLUMN IF EXISTS end_date,
    DROP COLUMN IF EXISTS start_date,
    DROP COLUMN IF EXISTS duration_kind;
