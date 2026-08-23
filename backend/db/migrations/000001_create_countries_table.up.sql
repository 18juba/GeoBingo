CREATE TABLE countries (
    id VARCHAR(3) PRIMARY KEY, -- Código ISO3 (ex: BRA, MEX)
    name VARCHAR(100) NOT NULL,
    official_name VARCHAR(150),
    continent VARCHAR(50) NOT NULL,
    region VARCHAR(50),
    subregion VARCHAR(50),
    capital VARCHAR(100),
    population BIGINT,
    area_km2 NUMERIC(15, 2),
    is_landlocked BOOLEAN,
    government_type VARCHAR(150),
    flag_emoji VARCHAR(20),
    borders VARCHAR(3)[],
    languages VARCHAR(100)[],
    currencies VARCHAR(50)[]
);

-- Índices B-Tree comuns para buscas rápidas de fatos exatos
CREATE INDEX idx_countries_continent ON countries(continent);
CREATE INDEX idx_countries_subregion ON countries(subregion);
CREATE INDEX idx_countries_is_landlocked ON countries(is_landlocked);

-- Índices para buscas por range (ex: "População maior que 100 milhões")
CREATE INDEX idx_countries_population ON countries(population);
CREATE INDEX idx_countries_area ON countries(area_km2);

-- Índices GIN
-- Isso permite achar instantaneamente "Países que fazem fronteira com BRA" ou "Países que falam Espanhol"
CREATE INDEX idx_countries_borders ON countries USING GIN (borders);
CREATE INDEX idx_countries_languages ON countries USING GIN (languages);