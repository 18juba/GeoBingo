-- Expand geography categories, add daily cell rarity aggregation, and add shareable friend challenges.

INSERT INTO categories (game_mode, slug, label, group_key, rule_type, rule_value) VALUES
    ('geography', 'african-union', 'Membro da União Africana', 'membership', 'membership', 'african_union'),
    ('geography', 'schengen', 'Espaço Schengen', 'membership', 'membership', 'schengen'),
    ('geography', 'arab-league', 'Membro da Liga Árabe', 'membership', 'membership', 'arab_league'),
    ('geography', 'g20', 'Membro do G20', 'membership', 'membership', 'g20'),
    ('geography', 'opec', 'Membro da OPEP', 'membership', 'membership', 'opec'),
    ('geography', 'asean', 'Membro da ASEAN', 'membership', 'membership', 'asean'),
    ('geography', 'brics', 'Membro do BRICS', 'membership', 'membership', 'brics'),
    ('geography', 'g7', 'Membro do G7', 'membership', 'membership', 'g7'),
    ('geography', 'caribbean', 'Caribe', 'subregion', 'subregion', 'Caribbean'),
    ('geography', 'east-africa', 'África Oriental', 'subregion', 'subregion', 'Eastern Africa'),
    ('geography', 'west-africa', 'África Ocidental', 'subregion', 'subregion', 'Western Africa'),
    ('geography', 'western-asia', 'Ásia Ocidental', 'subregion', 'subregion', 'Western Asia'),
    ('geography', 'northern-europe', 'Norte da Europa', 'subregion', 'subregion', 'Northern Europe'),
    ('geography', 'southeast-asia', 'Sudeste Asiático', 'subregion', 'subregion', 'South-Eastern Asia'),
    ('geography', 'southern-europe', 'Sul da Europa', 'subregion', 'subregion', 'Southern Europe'),
    ('geography', 'polynesia', 'Polinésia', 'subregion', 'subregion', 'Polynesia'),
    ('geography', 'monarchy', 'Monarquia', 'government', 'government_contains', 'monarch'),
    ('geography', 'republic', 'República', 'government', 'government_contains', 'republic'),
    ('geography', 'federal-state', 'Estado federal', 'government', 'government_contains', 'federal')
ON CONFLICT (game_mode, slug) DO NOTHING;

CREATE TABLE daily_cell_picks (
    board_id BIGINT NOT NULL REFERENCES daily_boards(id) ON DELETE CASCADE,
    cell_index SMALLINT NOT NULL CHECK (cell_index BETWEEN 0 AND 8),
    entity_id VARCHAR(60) NOT NULL,
    pick_count INTEGER NOT NULL DEFAULT 1 CHECK (pick_count > 0),
    PRIMARY KEY (board_id, cell_index, entity_id)
);

CREATE INDEX idx_daily_cell_picks_board
    ON daily_cell_picks (board_id, cell_index);

CREATE TABLE challenge_boards (
    code VARCHAR(16) PRIMARY KEY,
    theme VARCHAR(40) NOT NULL,
    difficulty VARCHAR(16) NOT NULL CHECK (difficulty IN ('any', 'easy', 'medium', 'hard')),
    snapshot JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT challenge_board_snapshot_shape CHECK (
        snapshot->>'schema_version' = '1'
        AND snapshot->>'theme' = theme
        AND jsonb_array_length(snapshot->'rows') = 3
        AND jsonb_array_length(snapshot->'columns') = 3
        AND jsonb_array_length(snapshot->'cells') = 9
    )
);

CREATE INDEX idx_challenge_boards_expires
    ON challenge_boards (expires_at);

CREATE TABLE session_challenges (
    session_id TEXT PRIMARY KEY REFERENCES game_sessions(id) ON DELETE CASCADE,
    challenge_code VARCHAR(16) NOT NULL REFERENCES challenge_boards(code) ON DELETE CASCADE
);

DO $$
DECLARE
    con RECORD;
BEGIN
    FOR con IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'game_sessions'::regclass
          AND contype = 'c'
          AND pg_get_constraintdef(oid) LIKE '%modality%'
    LOOP
        EXECUTE format('ALTER TABLE game_sessions DROP CONSTRAINT %I', con.conname);
    END LOOP;

    FOR con IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'game_results'::regclass
          AND contype = 'c'
          AND pg_get_constraintdef(oid) LIKE '%modality%'
    LOOP
        EXECUTE format('ALTER TABLE game_results DROP CONSTRAINT %I', con.conname);
    END LOOP;
END $$;

ALTER TABLE game_sessions
    ADD CONSTRAINT game_sessions_modality_check CHECK (modality IN ('daily', 'practice', 'challenge')),
    ADD CONSTRAINT game_sessions_board_scope_check CHECK (
        (modality = 'daily' AND board_id IS NOT NULL)
        OR (modality IN ('practice', 'challenge') AND board_id IS NULL)
    );

ALTER TABLE game_results
    ADD CONSTRAINT game_results_modality_check CHECK (modality IN ('daily', 'practice', 'challenge')),
    ADD CONSTRAINT game_results_board_scope_check CHECK (
        (modality = 'daily' AND board_id IS NOT NULL AND play_date IS NOT NULL)
        OR (modality IN ('practice', 'challenge') AND board_id IS NULL AND play_date IS NULL)
    );
