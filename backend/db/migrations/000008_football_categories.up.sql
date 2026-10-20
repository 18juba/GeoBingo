-- Backfill already imported clubs; subsequent seeds also synchronize categories.
INSERT INTO categories(game_mode,slug,label,group_key,rule_type,rule_value)
 SELECT 'football','defeated-'||id,'Venceu '||name,'opponent:'||id,'defeated_club',id
 FROM brasileirao_clubs ORDER BY id
 ON CONFLICT(game_mode,slug) DO UPDATE SET label=EXCLUDED.label,
 group_key=EXCLUDED.group_key,rule_type=EXCLUDED.rule_type,rule_value=EXCLUDED.rule_value;
CREATE INDEX idx_brasileirao_finished_winners ON brasileirao_matches(winner_club_id,home_club_id,away_club_id) WHERE status='finished' AND winner_club_id IS NOT NULL;
