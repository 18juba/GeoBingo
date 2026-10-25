DELETE FROM categories WHERE game_mode='football_conmebol';
DROP TABLE conmebol_matches,conmebol_seasons,conmebol_clubs,conmebol_imports;
ALTER TABLE categories ALTER COLUMN group_key TYPE VARCHAR(40);
