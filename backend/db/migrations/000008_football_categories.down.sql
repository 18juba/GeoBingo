DROP INDEX IF EXISTS idx_brasileirao_finished_winners;
DELETE FROM categories WHERE game_mode='football' AND rule_type='defeated_club';
