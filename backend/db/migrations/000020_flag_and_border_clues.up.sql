-- Clues about flags and neighbors, so boards are not only about blocs and statistics.

ALTER TABLE countries ADD COLUMN flag_features TEXT[] NOT NULL DEFAULT '{}';

INSERT INTO categories (game_mode, slug, label, group_key, rule_type, rule_value) VALUES
    ('geography', 'flag-star', 'Estrela na bandeira', 'flag', 'flag_feature', 'star'),
    ('geography', 'flag-cross', 'Cruz na bandeira', 'flag', 'flag_feature', 'cross'),
    ('geography', 'flag-green', 'Verde na bandeira', 'flag', 'flag_feature', 'green'),
    ('geography', 'flag-animal', 'Animal na bandeira', 'flag', 'flag_feature', 'animal'),
    ('geography', 'neighbor-brazil', 'Vizinho do Brasil', 'neighbor', 'borders_country', 'BRA'),
    ('geography', 'neighbor-china', 'Vizinho da China', 'neighbor', 'borders_country', 'CHN'),
    ('geography', 'neighbor-france', 'Vizinho da França', 'neighbor', 'borders_country', 'FRA'),
    ('geography', 'neighbor-germany', 'Vizinho da Alemanha', 'neighbor', 'borders_country', 'DEU'),
    ('geography', 'neighbor-russia', 'Vizinho da Rússia', 'neighbor', 'borders_country', 'RUS'),
    ('geography', 'no-land-border', 'Sem fronteira terrestre', 'borders', 'border_count_max', '0');
