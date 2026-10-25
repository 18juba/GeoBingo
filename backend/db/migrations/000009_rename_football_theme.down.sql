BEGIN;
LOCK TABLE categories, daily_boards, game_sessions, game_results IN ACCESS EXCLUSIVE MODE;
CREATE FUNCTION geobingo_rename_theme(s JSONB, old_theme TEXT, new_theme TEXT)
RETURNS JSONB LANGUAGE sql IMMUTABLE STRICT AS $$
 SELECT jsonb_set(jsonb_set(jsonb_set(s,'{theme}',to_jsonb(new_theme)),
  '{rows}',(SELECT jsonb_agg(CASE WHEN c->>'game_mode'=old_theme THEN jsonb_set(c,'{game_mode}',to_jsonb(new_theme)) ELSE c END ORDER BY pos)
            FROM jsonb_array_elements(s->'rows') WITH ORDINALITY a(c,pos))),
  '{columns}',(SELECT jsonb_agg(CASE WHEN c->>'game_mode'=old_theme THEN jsonb_set(c,'{game_mode}',to_jsonb(new_theme)) ELSE c END ORDER BY pos)
               FROM jsonb_array_elements(s->'columns') WITH ORDINALITY a(c,pos)))
$$;
ALTER TABLE daily_boards DISABLE TRIGGER immutable_daily_board;
UPDATE categories SET game_mode='football' WHERE game_mode='football_brasileirao';
UPDATE daily_boards SET game_mode='football',snapshot=geobingo_rename_theme(snapshot,'football_brasileirao','football') WHERE game_mode='football_brasileirao';
UPDATE game_sessions SET theme='football',snapshot=geobingo_rename_theme(snapshot,'football_brasileirao','football') WHERE theme='football_brasileirao';
UPDATE game_results SET theme='football' WHERE theme='football_brasileirao';
ALTER TABLE daily_boards ENABLE TRIGGER immutable_daily_board;
DROP FUNCTION geobingo_rename_theme(JSONB,TEXT,TEXT);
COMMIT;
