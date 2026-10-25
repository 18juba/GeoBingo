ALTER TABLE categories ALTER COLUMN group_key TYPE VARCHAR(100);
CREATE TABLE conmebol_imports (
 content_sha256 CHAR(64) PRIMARY KEY,
 metadata JSONB NOT NULL CHECK(jsonb_typeof(metadata)='object'),
 imported_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE conmebol_clubs (
 id TEXT PRIMARY KEY, name TEXT NOT NULL CHECK(length(btrim(name))>0),
 country CHAR(3) NOT NULL CHECK(country IN ('ARG','BOL','BRA','CHI','COL','ECU','MEX','PAR','PER','URU','VEN')),
 aliases TEXT[] NOT NULL,
 import_sha256 CHAR(64) NOT NULL REFERENCES conmebol_imports(content_sha256)
);
CREATE TABLE conmebol_seasons (
 year INTEGER NOT NULL CHECK(year BETWEEN 2012 AND 2026),
 competition TEXT NOT NULL CHECK(competition IN ('libertadores','sudamericana')),
 coverage TEXT NOT NULL CHECK(coverage IN ('complete','partial','missing')),
 details JSONB NOT NULL CHECK(jsonb_typeof(details)='object'),
 import_sha256 CHAR(64) NOT NULL REFERENCES conmebol_imports(content_sha256),
 PRIMARY KEY(year,competition)
);
CREATE TABLE conmebol_matches (
 id TEXT PRIMARY KEY, season INTEGER NOT NULL, competition TEXT NOT NULL,
 stage_key TEXT NOT NULL, stage JSONB NOT NULL CHECK(jsonb_typeof(stage)='object' AND stage->>'key'=stage_key),
 match_date DATE NOT NULL, local_time TIME WITHOUT TIME ZONE,
 home_club_id TEXT REFERENCES conmebol_clubs(id), away_club_id TEXT REFERENCES conmebol_clubs(id),
 home_placeholder TEXT, away_placeholder TEXT,
 status TEXT NOT NULL CHECK(status IN ('finished','awarded','pending','postponed','cancelled')),
 full_time_home INTEGER, full_time_away INTEGER,
 half_time_home INTEGER, half_time_away INTEGER,
 regulation_time_home INTEGER, regulation_time_away INTEGER,
 after_extra_time_home INTEGER, after_extra_time_away INTEGER,
 penalties_home INTEGER, penalties_away INTEGER,
 winner_club_id TEXT REFERENCES conmebol_clubs(id), penalty_winner_club_id TEXT REFERENCES conmebol_clubs(id),
 counts_as_win BOOLEAN NOT NULL, quality_issues TEXT[] NOT NULL,
 source JSONB NOT NULL CHECK(jsonb_typeof(source)='object'),
 import_sha256 CHAR(64) NOT NULL REFERENCES conmebol_imports(content_sha256),
 FOREIGN KEY(season,competition) REFERENCES conmebol_seasons(year,competition),
 CHECK(home_club_id IS NULL OR away_club_id IS NULL OR home_club_id<>away_club_id),
 CHECK((home_club_id IS NOT NULL AND home_placeholder IS NULL) OR (home_club_id IS NULL AND home_placeholder IS NOT DISTINCT FROM 'N.N.')),
 CHECK((away_club_id IS NOT NULL AND away_placeholder IS NULL) OR (away_club_id IS NULL AND away_placeholder IS NOT DISTINCT FROM 'N.N.')),
 CHECK(EXTRACT(YEAR FROM match_date) BETWEEN season AND season+1),
 CHECK((status IN ('finished','awarded') AND home_club_id IS NOT NULL AND away_club_id IS NOT NULL AND full_time_home IS NOT NULL AND regulation_time_home IS NOT NULL)
    OR (status IN ('pending','postponed','cancelled') AND full_time_home IS NULL AND half_time_home IS NULL AND regulation_time_home IS NULL AND after_extra_time_home IS NULL AND penalties_home IS NULL)),
 CHECK(status<>'awarded' OR (after_extra_time_home IS NULL AND penalties_home IS NULL)),
 CHECK(full_time_home IS NOT DISTINCT FROM COALESCE(after_extra_time_home,regulation_time_home) AND full_time_away IS NOT DISTINCT FROM COALESCE(after_extra_time_away,regulation_time_away)),
 CHECK(half_time_home IS NULL OR (regulation_time_home IS NOT NULL AND half_time_home<=regulation_time_home AND half_time_away<=regulation_time_away)),
 CHECK(regulation_time_home IS NULL OR (regulation_time_home<=full_time_home AND regulation_time_away<=full_time_away)),
 CHECK(penalties_home IS NULL OR (status='finished' AND penalties_home<>penalties_away)),
 CHECK(winner_club_id IS NOT DISTINCT FROM CASE WHEN full_time_home>full_time_away THEN home_club_id WHEN full_time_away>full_time_home THEN away_club_id ELSE NULL END),
 CHECK(penalty_winner_club_id IS NOT DISTINCT FROM CASE WHEN penalties_home>penalties_away THEN home_club_id WHEN penalties_away>penalties_home THEN away_club_id ELSE NULL END),
 CHECK(counts_as_win = (status='finished' AND winner_club_id IS NOT NULL AND cardinality(quality_issues)=0)),
 CHECK((full_time_home IS NULL AND full_time_away IS NULL) OR (full_time_home IS NOT NULL AND full_time_away IS NOT NULL AND full_time_home>=0 AND full_time_away>=0)),
 CHECK((half_time_home IS NULL AND half_time_away IS NULL) OR (half_time_home IS NOT NULL AND half_time_away IS NOT NULL AND half_time_home>=0 AND half_time_away>=0)),
 CHECK((regulation_time_home IS NULL AND regulation_time_away IS NULL) OR (regulation_time_home IS NOT NULL AND regulation_time_away IS NOT NULL AND regulation_time_home>=0 AND regulation_time_away>=0)),
 CHECK((after_extra_time_home IS NULL AND after_extra_time_away IS NULL) OR (after_extra_time_home IS NOT NULL AND after_extra_time_away IS NOT NULL AND after_extra_time_home>=0 AND after_extra_time_away>=0)),
 CHECK((penalties_home IS NULL AND penalties_away IS NULL) OR (penalties_home IS NOT NULL AND penalties_away IS NOT NULL AND penalties_home>=0 AND penalties_away>=0))
);
CREATE UNIQUE INDEX idx_conmebol_fixture ON conmebol_matches(season,competition,stage_key,home_club_id,away_club_id) WHERE home_club_id IS NOT NULL AND away_club_id IS NOT NULL;
CREATE INDEX idx_conmebol_wins ON conmebol_matches(winner_club_id,home_club_id,away_club_id) WHERE counts_as_win;
