ALTER TABLE countries ADD COLUMN image_url TEXT;
ALTER TABLE brasileirao_clubs ADD COLUMN image_url TEXT;
ALTER TABLE conmebol_clubs ADD COLUMN image_url TEXT;

-- Existing geography records already contain the source's ISO2 flag URL.
-- Do not guess ISO2 from the entity's ISO3 identifier. Use an uncropped PNG
-- thumbnail, keeping flag_svg as the original source asset.
UPDATE countries
SET image_url = 'https://flags.restcountries.com/v5/w160/' ||
 substring(flag_svg from '^https://(?:flags[.]restcountries[.]com/v5/svg/|flagcdn[.]com/)([a-z]{2})[.]svg$') || '.png'
WHERE image_url IS NULL AND flag_svg ~ '^https://(?:flags[.]restcountries[.]com/v5/svg/|flagcdn[.]com/)([a-z]{2})[.]svg$';

COMMENT ON COLUMN countries.image_url IS 'Public image URL, editable independently of source flags and game snapshots. NULL means no image.';
COMMENT ON COLUMN brasileirao_clubs.image_url IS 'Public image URL. NULL until a club image is assigned; preserved by seed upserts.';
COMMENT ON COLUMN conmebol_clubs.image_url IS 'Public image URL. NULL until a club image is assigned; preserved by seed upserts.';
