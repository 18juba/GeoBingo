ALTER TABLE categories
    ADD COLUMN game_mode VARCHAR(40) NOT NULL DEFAULT 'geography';

ALTER TABLE categories
    DROP CONSTRAINT IF EXISTS categories_slug_key;

ALTER TABLE categories
    ADD CONSTRAINT categories_game_mode_slug_key UNIQUE (game_mode, slug);

ALTER TABLE daily_boards
    ADD COLUMN game_mode VARCHAR(40) NOT NULL DEFAULT 'geography';

ALTER TABLE daily_boards
    DROP CONSTRAINT IF EXISTS daily_boards_play_date_key;

ALTER TABLE daily_boards
    ADD CONSTRAINT daily_boards_game_mode_play_date_key UNIQUE (game_mode, play_date);
