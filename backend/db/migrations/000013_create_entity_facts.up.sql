-- Store multilingual, auditable facts for countries and future themes.
-- source separates auto-derived facts from manually curated facts so re-seeding
-- never overwrites editorial work. status enables draft -> approved -> rejected review.
CREATE TABLE entity_facts (
    id BIGSERIAL PRIMARY KEY,
    theme VARCHAR(40) NOT NULL,
    entity_id VARCHAR(60) NOT NULL,
    locale VARCHAR(10) NOT NULL,
    fact_key VARCHAR(80) NOT NULL,
    category VARCHAR(40) NOT NULL,
    fact_text TEXT NOT NULL,
    source VARCHAR(16) NOT NULL CHECK (source IN ('derived', 'curated')),
    status VARCHAR(16) NOT NULL DEFAULT 'approved' CHECK (status IN ('draft', 'approved', 'rejected')),
    spoiler_tags TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (theme, entity_id, locale, fact_key),
    CHECK (locale IN ('pt-BR', 'en-US', 'es-ES')),
    CHECK (btrim(fact_text) <> '' AND char_length(fact_text) <= 500)
);

CREATE INDEX idx_entity_facts_lookup
    ON entity_facts (theme, entity_id, locale)
    WHERE status = 'approved';

CREATE INDEX idx_entity_facts_audit
    ON entity_facts (theme, status, source, locale);

COMMENT ON TABLE entity_facts IS 'Public educational facts per entity and locale; curated facts are never overwritten by derived seeders.';
COMMENT ON COLUMN entity_facts.fact_key IS 'Stable key per entity/locale (e.g. capital, borders, curated-1) for idempotent seeding.';
COMMENT ON COLUMN entity_facts.spoiler_tags IS 'Optional clue group/slug tags for filtering facts if ever displayed before validation.';
