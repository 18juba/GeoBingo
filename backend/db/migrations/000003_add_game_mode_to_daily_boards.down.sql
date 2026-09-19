ALTER TABLE categories
    DROP CONSTRAINT IF EXISTS categories_game_mode_slug_key;

ALTER TABLE categories
    DROP COLUMN IF EXISTS game_mode;

ALTER TABLE categories
    ADD CONSTRAINT categories_slug_key UNIQUE (slug);

ALTER TABLE daily_boards
    DROP CONSTRAINT IF EXISTS daily_boards_game_mode_play_date_key;

ALTER TABLE daily_boards
    DROP COLUMN IF EXISTS game_mode;

ALTER TABLE daily_boards
    ADD CONSTRAINT daily_boards_play_date_key UNIQUE (play_date);
