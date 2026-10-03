DROP TABLE game_sessions;
DROP TRIGGER immutable_daily_board ON daily_boards;
DROP FUNCTION geobingo_immutable_board();
ALTER TABLE daily_boards DROP CONSTRAINT daily_board_snapshot_shape;
ALTER TABLE daily_boards DROP COLUMN snapshot;
