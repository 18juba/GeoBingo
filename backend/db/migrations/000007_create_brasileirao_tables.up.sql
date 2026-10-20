-- Independent data catalog; no themes, categories or published boards are changed.
CREATE TABLE brasileirao_imports (
    content_sha256 CHAR(64) PRIMARY KEY,
    metadata JSONB NOT NULL CHECK (jsonb_typeof(metadata) = 'object'),
    imported_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE brasileirao_clubs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(btrim(name)) > 0),
    aliases TEXT[] NOT NULL,
    import_sha256 CHAR(64) NOT NULL REFERENCES brasileirao_imports(content_sha256)
);

-- Coverage and counters describe the most recent JSON for this season, not a
-- claim that the source is current. Missing files remain explicit records.
CREATE TABLE brasileirao_seasons (
    year INTEGER NOT NULL CHECK (year BETWEEN 2018 AND 2026),
    division TEXT NOT NULL CHECK (division IN ('A','B')),
    coverage TEXT NOT NULL CHECK (coverage IN ('complete','partial','missing')),
    details JSONB NOT NULL CHECK (jsonb_typeof(details) = 'object'),
    import_sha256 CHAR(64) NOT NULL REFERENCES brasileirao_imports(content_sha256),
    PRIMARY KEY (year,division)
);

CREATE TABLE brasileirao_matches (
    id TEXT PRIMARY KEY,
    season INTEGER NOT NULL,
    division TEXT NOT NULL,
    round INTEGER NOT NULL CHECK (round BETWEEN 1 AND 38),
    match_date DATE NOT NULL,
    local_time TIME WITHOUT TIME ZONE,
    home_club_id TEXT NOT NULL REFERENCES brasileirao_clubs(id),
    away_club_id TEXT NOT NULL REFERENCES brasileirao_clubs(id),
    status TEXT NOT NULL CHECK (status IN ('finished','awarded','pending','postponed','cancelled')),
    full_time_home INTEGER,
    full_time_away INTEGER,
    half_time_home INTEGER,
    half_time_away INTEGER,
    winner_club_id TEXT REFERENCES brasileirao_clubs(id),
    source JSONB NOT NULL CHECK (jsonb_typeof(source) = 'object'),
    import_sha256 CHAR(64) NOT NULL REFERENCES brasileirao_imports(content_sha256),
    FOREIGN KEY (season,division) REFERENCES brasileirao_seasons(year,division),
    UNIQUE (season,division,home_club_id,away_club_id),
    CHECK (home_club_id <> away_club_id),
    CHECK (EXTRACT(YEAR FROM match_date) BETWEEN season AND season + 1),
    CHECK (
      (status IN ('finished','awarded') AND full_time_home IS NOT NULL AND full_time_away IS NOT NULL
       AND full_time_home >= 0 AND full_time_away >= 0) OR
      (status IN ('pending','postponed','cancelled') AND full_time_home IS NULL AND full_time_away IS NULL)
    ),
    CHECK (
      (half_time_home IS NULL AND half_time_away IS NULL) OR
      (half_time_home IS NOT NULL AND half_time_away IS NOT NULL AND full_time_home IS NOT NULL
       AND half_time_home >= 0 AND half_time_away >= 0
       AND half_time_home <= full_time_home AND half_time_away <= full_time_away)
    ),
    CHECK (winner_club_id IS NOT DISTINCT FROM CASE
      WHEN full_time_home > full_time_away THEN home_club_id
      WHEN full_time_away > full_time_home THEN away_club_id
      ELSE NULL END)
);
CREATE INDEX idx_brasileirao_matches_home ON brasileirao_matches(home_club_id);
CREATE INDEX idx_brasileirao_matches_away ON brasileirao_matches(away_club_id);
