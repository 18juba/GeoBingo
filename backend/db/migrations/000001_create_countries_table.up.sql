CREATE TABLE countries (
    id VARCHAR(3) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    official_name VARCHAR(150),
    continent VARCHAR(50) NOT NULL,
    region VARCHAR(50),
    subregion VARCHAR(50),
    capital VARCHAR(100),
    population BIGINT,
    area_km2 NUMERIC(15, 2),
    latitude NUMERIC(10, 6),
    longitude NUMERIC(10, 6),
    is_landlocked BOOLEAN,
    is_independent BOOLEAN,
    is_un_member BOOLEAN,
    driving_side VARCHAR(10),
    government_type VARCHAR(150),
    flag_emoji VARCHAR(20),
    flag_svg VARCHAR(255),
    dominant_color VARCHAR(15),
    prominent_color VARCHAR(15),
    borders VARCHAR(3)[],
    languages VARCHAR(100)[],
    currencies VARCHAR(50)[],
    timezones VARCHAR(50)[],
    tlds VARCHAR(20)[],
    calling_codes VARCHAR(20)[],
    memberships VARCHAR(50)[]
);

CREATE INDEX idx_countries_continent ON countries(continent);
CREATE INDEX idx_countries_is_landlocked ON countries(is_landlocked);
CREATE INDEX idx_countries_driving_side ON countries(driving_side);
CREATE INDEX idx_countries_is_independent ON countries(is_independent);
CREATE INDEX idx_countries_is_un_member ON countries(is_un_member);
CREATE INDEX idx_countries_latitude ON countries(latitude);
CREATE INDEX idx_countries_longitude ON countries(longitude);
CREATE INDEX idx_countries_dominant_color ON countries(dominant_color);
CREATE INDEX idx_countries_prominent_color ON countries(prominent_color);

CREATE INDEX idx_countries_borders ON countries USING GIN (borders);
CREATE INDEX idx_countries_languages ON countries USING GIN (languages);
CREATE INDEX idx_countries_currencies ON countries USING GIN (currencies);
CREATE INDEX idx_countries_timezones ON countries USING GIN (timezones);
CREATE INDEX idx_countries_tlds ON countries USING GIN (tlds);
CREATE INDEX idx_countries_calling_codes ON countries USING GIN (calling_codes);
CREATE INDEX idx_countries_memberships ON countries USING GIN (memberships);