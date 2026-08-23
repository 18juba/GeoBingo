CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    slug VARCHAR(80) NOT NULL UNIQUE,
    label VARCHAR(120) NOT NULL,
    group_key VARCHAR(40) NOT NULL,
    rule_type VARCHAR(40) NOT NULL,
    rule_value VARCHAR(100) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_categories_active ON categories (is_active) WHERE is_active;

CREATE TABLE daily_boards (
    id BIGSERIAL PRIMARY KEY,
    play_date DATE NOT NULL UNIQUE,
    row_category_ids BIGINT[] NOT NULL,
    column_category_ids BIGINT[] NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT daily_boards_three_rows CHECK (cardinality(row_category_ids) = 3),
    CONSTRAINT daily_boards_three_columns CHECK (cardinality(column_category_ids) = 3)
);

INSERT INTO categories (slug, label, group_key, rule_type, rule_value) VALUES
    ('africa', 'África', 'continent', 'continent', 'Africa'),
    ('asia', 'Ásia', 'continent', 'continent', 'Asia'),
    ('europe', 'Europa', 'continent', 'continent', 'Europe'),
    ('north-america', 'América do Norte', 'continent', 'continent', 'North America'),
    ('south-america', 'América do Sul', 'continent', 'continent', 'South America'),
    ('oceania', 'Oceania', 'continent', 'continent', 'Oceania'),
    ('english', 'Inglês é idioma oficial', 'language', 'language', 'English'),
    ('french', 'Francês é idioma oficial', 'language', 'language', 'French'),
    ('spanish', 'Espanhol é idioma oficial', 'language', 'language', 'Spanish'),
    ('arabic', 'Árabe é idioma oficial', 'language', 'language', 'Arabic'),
    ('portuguese', 'Português é idioma oficial', 'language', 'language', 'Portuguese'),
    ('euro', 'Usa o euro', 'currency', 'currency', 'EUR'),
    ('us-dollar', 'Usa o dólar americano', 'currency', 'currency', 'USD'),
    ('commonwealth', 'Membro da Commonwealth', 'membership', 'membership', 'commonwealth'),
    ('eu', 'Membro da União Europeia', 'membership', 'membership', 'eu'),
    ('nato', 'Membro da OTAN', 'membership', 'membership', 'nato'),
    ('oecd', 'Membro da OCDE', 'membership', 'membership', 'oecd'),
    ('left-driving', 'Dirige pela esquerda', 'driving-side', 'driving_side', 'left'),
    ('right-driving', 'Dirige pela direita', 'driving-side', 'driving_side', 'right'),
    ('landlocked', 'Não possui litoral', 'coast', 'landlocked', 'true'),
    ('has-coast', 'Possui litoral', 'coast', 'landlocked', 'false'),
    ('north-hemisphere', 'Hemisfério Norte', 'latitude', 'latitude_sign', 'positive'),
    ('south-hemisphere', 'Hemisfério Sul', 'latitude', 'latitude_sign', 'negative'),
    ('east-hemisphere', 'Hemisfério Oriental', 'longitude', 'longitude_sign', 'positive'),
    ('west-hemisphere', 'Hemisfério Ocidental', 'longitude', 'longitude_sign', 'negative'),
    ('population-10m', 'Mais de 10 milhões de habitantes', 'population', 'population_min', '10000000'),
    ('population-under-10m', 'Menos de 10 milhões de habitantes', 'population', 'population_max', '10000000'),
    ('area-500k', 'Área maior que 500 mil km²', 'area', 'area_min', '500000'),
    ('area-under-500k', 'Área menor que 500 mil km²', 'area', 'area_max', '500000'),
    ('borders-5-plus', 'Faz fronteira com 5 ou mais países', 'borders', 'border_count_min', '5'),
    ('borders-8-plus', 'Faz fronteira com 8 ou mais países', 'borders', 'border_count_min', '8'),
    ('timezones-3-plus', 'Abrange 3 ou mais fusos horários', 'timezones', 'timezone_count_min', '3'),
    ('timezones-5-plus', 'Abrange 5 ou mais fusos horários', 'timezones', 'timezone_count_min', '5');   