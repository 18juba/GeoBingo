DROP TABLE IF EXISTS session_challenges;

DELETE FROM game_results WHERE modality = 'challenge';
DELETE FROM game_sessions WHERE modality = 'challenge';

ALTER TABLE game_results
    DROP CONSTRAINT IF EXISTS game_results_board_scope_check,
    DROP CONSTRAINT IF EXISTS game_results_modality_check;

ALTER TABLE game_results
    ADD CHECK (modality IN ('daily', 'practice')),
    ADD CHECK ((modality = 'daily' AND board_id IS NOT NULL AND play_date IS NOT NULL) OR (modality = 'practice' AND board_id IS NULL AND play_date IS NULL));

ALTER TABLE game_sessions
    DROP CONSTRAINT IF EXISTS game_sessions_board_scope_check,
    DROP CONSTRAINT IF EXISTS game_sessions_modality_check;

ALTER TABLE game_sessions
    ADD CHECK (modality IN ('daily', 'practice')),
    ADD CHECK ((modality = 'daily' AND board_id IS NOT NULL) OR (modality = 'practice' AND board_id IS NULL));

DROP TABLE IF EXISTS challenge_boards;
DROP TABLE IF EXISTS daily_cell_picks;

DELETE FROM categories
WHERE game_mode = 'geography'
  AND slug IN (
      'african-union', 'schengen', 'arab-league', 'g20', 'opec', 'asean', 'brics', 'g7',
      'caribbean', 'east-africa', 'west-africa', 'western-asia', 'northern-europe',
      'southeast-asia', 'southern-europe', 'polynesia',
      'monarchy', 'republic', 'federal-state'
  );
