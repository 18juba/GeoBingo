-- Freeze existing boards using the data available at migration time. Earlier facts
-- cannot be reconstructed; future changes no longer affect these boards.
ALTER TABLE daily_boards ADD COLUMN snapshot JSONB;

CREATE FUNCTION geobingo_freeze_matches(c countries, rule_type TEXT, rule_value TEXT)
RETURNS BOOLEAN LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
 IF NOT COALESCE(c.is_independent,FALSE) THEN RETURN FALSE; END IF;
 CASE rule_type
 WHEN 'continent' THEN RETURN c.continent=rule_value;
 WHEN 'language' THEN RETURN rule_value=ANY(c.languages);
 WHEN 'currency' THEN RETURN rule_value=ANY(c.currencies);
 WHEN 'membership' THEN RETURN rule_value=ANY(c.memberships);
 WHEN 'driving_side' THEN RETURN c.driving_side=rule_value;
 WHEN 'landlocked' THEN RETURN c.is_landlocked=rule_value::boolean;
 WHEN 'border_count_min' THEN RETURN COALESCE(cardinality(c.borders),0)>=rule_value::int;
 WHEN 'timezone_count_min' THEN RETURN COALESCE(cardinality(c.timezones),0)>=rule_value::int;
 WHEN 'population_min' THEN RETURN c.population>=rule_value::bigint;
 WHEN 'population_max' THEN RETURN c.population<rule_value::bigint;
 WHEN 'area_min' THEN RETURN c.area_km2>=rule_value::numeric;
 WHEN 'area_max' THEN RETURN c.area_km2<rule_value::numeric;
 WHEN 'latitude_sign' THEN
  IF rule_value='positive' THEN RETURN c.latitude>=0; ELSIF rule_value='negative' THEN RETURN c.latitude<0; END IF;
 WHEN 'longitude_sign' THEN
  IF rule_value='positive' THEN RETURN c.longitude>=0; ELSIF rule_value='negative' THEN RETURN c.longitude<0; END IF;
 ELSE RAISE EXCEPTION 'Unknown category rule: %',rule_type;
 END CASE;
 RAISE EXCEPTION 'Invalid value for rule %: %',rule_type,rule_value;
END $$;

DO $$
DECLARE b RECORD; frozen JSONB; cells JSONB; cell JSONB; r RECORD; col RECORD;
BEGIN
 FOR b IN SELECT * FROM daily_boards LOOP
  IF b.game_mode<>'geography' THEN RAISE EXCEPTION 'Register and migrate theme % before freezing its boards',b.game_mode; END IF;
  IF (SELECT count(*) FROM categories WHERE id=ANY(b.row_category_ids) AND game_mode=b.game_mode)<>3 OR
     (SELECT count(*) FROM categories WHERE id=ANY(b.column_category_ids) AND game_mode=b.game_mode)<>3 THEN
   RAISE EXCEPTION 'Invalid categories in board %',b.id;
  END IF;
  cells:='[]'::jsonb;
  FOR r IN SELECT c.* FROM unnest(b.row_category_ids) WITH ORDINALITY u(id,pos) JOIN categories c ON c.id=u.id ORDER BY pos LOOP
   FOR col IN SELECT c.* FROM unnest(b.column_category_ids) WITH ORDINALITY u(id,pos) JOIN categories c ON c.id=u.id ORDER BY pos LOOP
    SELECT COALESCE(jsonb_agg(id ORDER BY id),'[]'::jsonb) INTO cell FROM countries c WHERE
     geobingo_freeze_matches(c,r.rule_type,r.rule_value) AND geobingo_freeze_matches(c,col.rule_type,col.rule_value);
    cells:=cells||jsonb_build_array(cell);
   END LOOP;
  END LOOP;
  frozen:=jsonb_build_object('schema_version',1,'theme',b.game_mode,
   'rows',(SELECT jsonb_agg(jsonb_build_object('id',c.id,'slug',c.slug,'label',c.label,'group_key',c.group_key,'rule_type',c.rule_type,'rule_value',c.rule_value,'game_mode',c.game_mode) ORDER BY pos) FROM unnest(b.row_category_ids) WITH ORDINALITY u(id,pos) JOIN categories c ON c.id=u.id),
   'columns',(SELECT jsonb_agg(jsonb_build_object('id',c.id,'slug',c.slug,'label',c.label,'group_key',c.group_key,'rule_type',c.rule_type,'rule_value',c.rule_value,'game_mode',c.game_mode) ORDER BY pos) FROM unnest(b.column_category_ids) WITH ORDINALITY u(id,pos) JOIN categories c ON c.id=u.id),
   'cells',cells,'entity_ids',(SELECT COALESCE(jsonb_agg(id ORDER BY id),'[]'::jsonb) FROM countries),
   'rules',jsonb_build_object('size',3,'unique_answers',true,'minimum_candidates',2,'eligible_entities','independent_countries'));
  frozen:=frozen||jsonb_build_object('statistics',(
   SELECT jsonb_build_object('minimum',MIN(candidate_count),'maximum',MAX(candidate_count),'average',AVG(candidate_count),
    'unique_candidates',(SELECT COUNT(DISTINCT answer) FROM jsonb_array_elements(cells) c CROSS JOIN LATERAL jsonb_array_elements_text(c) a(answer)),
    'concentration',COALESCE((SELECT MAX(hits)/9.0 FROM (SELECT answer,COUNT(*) hits FROM jsonb_array_elements(cells) c CROSS JOIN LATERAL jsonb_array_elements_text(c) a(answer) GROUP BY answer) counts),0),
    'difficulty',CASE WHEN AVG(candidate_count)>=15 THEN 'easy' WHEN AVG(candidate_count)>=5 THEN 'medium' ELSE 'hard' END)
   FROM (SELECT jsonb_array_length(value) candidate_count FROM jsonb_array_elements(cells)) counts
  ));
  frozen:=frozen||jsonb_build_object('dataset_version','legacy-'||md5(frozen::text));
  UPDATE daily_boards SET snapshot=frozen WHERE id=b.id;
 END LOOP;
END $$;
DROP FUNCTION geobingo_freeze_matches(countries,TEXT,TEXT);
ALTER TABLE daily_boards ALTER COLUMN snapshot SET NOT NULL;
ALTER TABLE daily_boards ADD CONSTRAINT daily_board_snapshot_shape CHECK (
 snapshot->>'schema_version'='1' AND snapshot->>'theme'=game_mode AND
 jsonb_array_length(snapshot->'rows')=3 AND jsonb_array_length(snapshot->'columns')=3 AND jsonb_array_length(snapshot->'cells')=9);

CREATE FUNCTION geobingo_immutable_board() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.snapshot IS DISTINCT FROM OLD.snapshot OR NEW.game_mode IS DISTINCT FROM OLD.game_mode OR
 NEW.play_date IS DISTINCT FROM OLD.play_date OR NEW.row_category_ids IS DISTINCT FROM OLD.row_category_ids OR
 NEW.column_category_ids IS DISTINCT FROM OLD.column_category_ids THEN
  RAISE EXCEPTION 'Published boards are immutable';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER immutable_daily_board BEFORE UPDATE ON daily_boards FOR EACH ROW EXECUTE FUNCTION geobingo_immutable_board();

CREATE TABLE game_sessions (
 id TEXT PRIMARY KEY,
 theme VARCHAR(40) NOT NULL,
 modality VARCHAR(20) NOT NULL CHECK(modality IN ('daily','practice')),
 board_id BIGINT REFERENCES daily_boards(id),
 snapshot JSONB NOT NULL,
 matrix JSONB NOT NULL DEFAULT '[["","",""],["","",""],["","",""]]',
 attempts INTEGER NOT NULL DEFAULT 0 CHECK(attempts>=0),
 won BOOLEAN NOT NULL DEFAULT FALSE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 expires_at TIMESTAMPTZ NOT NULL,
 CHECK((modality='daily' AND board_id IS NOT NULL) OR (modality='practice' AND board_id IS NULL))
);
CREATE INDEX idx_game_sessions_expires ON game_sessions(expires_at);

