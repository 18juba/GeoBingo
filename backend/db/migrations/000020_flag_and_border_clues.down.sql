DELETE FROM categories
WHERE game_mode = 'geography'
  AND rule_type IN ('flag_feature', 'borders_country', 'border_count_max');

ALTER TABLE countries DROP COLUMN IF EXISTS flag_features;
