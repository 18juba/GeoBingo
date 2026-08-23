CREATE TABLE countries (
    id VARCHAR(3) PRIMARY KEY, -- Código ISO3 (ex: BRA, MEX)
    name VARCHAR(100) NOT NULL,
    continent VARCHAR(50) NOT NULL
)