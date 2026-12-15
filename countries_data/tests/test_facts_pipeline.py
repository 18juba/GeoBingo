from __future__ import annotations

import json
import tempfile
import unittest
from pathlib import Path

from src import facts_build, facts_collect


class FactsPipelineTests(unittest.TestCase):
    def test_wikipedia_title_from_url(self) -> None:
        self.assertEqual(
            facts_collect.wikipedia_title_from_url("https://en.wikipedia.org/wiki/Falkland_Islands"),
            "Falkland_Islands",
        )
        self.assertEqual(
            facts_collect.wikipedia_title_from_url("https://en.wikipedia.org/wiki/Gal%C3%A1pagos_Islands"),
            "Galápagos_Islands",
        )
        self.assertIsNone(facts_collect.wikipedia_title_from_url(None))
        self.assertIsNone(facts_collect.wikipedia_title_from_url("https://example.com/no-wiki"))

    def test_continental_context_ranks_and_unique_languages(self) -> None:
        sample = [
            {
                "id": "BRA",
                "geography": {"continent": "South America", "area": {"km2": 8515767}},
                "population": 200000000,
                "languages": [{"name": "Portuguese"}],
            },
            {
                "id": "SUR",
                "geography": {"continent": "South America", "area": {"km2": 163820}},
                "population": 600000,
                "languages": [{"name": "Dutch"}],
            },
            {
                "id": "ARG",
                "geography": {"continent": "South America", "area": {"km2": 2780400}},
                "population": 45000000,
                "languages": [{"name": "Spanish"}],
            },
        ]
        ctx = facts_collect.compute_continental_context(sample)
        self.assertEqual(ctx["BRA"]["area_rank_in_continent"], 1)
        self.assertEqual(ctx["ARG"]["area_rank_in_continent"], 2)
        self.assertEqual(ctx["SUR"]["area_rank_in_continent"], 3)
        self.assertEqual(ctx["BRA"]["unique_official_languages_in_continent"], ["Portuguese"])
        self.assertEqual(ctx["SUR"]["unique_official_languages_in_continent"], ["Dutch"])

    def test_validate_and_compile_rejects_editorial_violations(self) -> None:
        catalog = {
            "BRA": {"id": "BRA", "geography": {"continent": "South America"}},
        }
        valid_entry = {
            "entity_id": "BRA",
            "fact_key": "curated-test",
            "category": "nature",
            "status": "approved",
            "spoiler_tags": ["borders", "continent:South America", "borders"],
            "sources": ["https://www.wikidata.org/wiki/Q155"],
            "text": {
                "pt-BR": "O Brasil abriga a maior parte da floresta amazônica no planeta.",
                "en-US": "Brazil holds the largest share of the Amazon tropical rainforest.",
                "es-ES": "Brasil alberga la mayor parte de la selva amazónica del planeta.",
            },
        }

        with tempfile.TemporaryDirectory() as tmp:
            curated_dir = Path(tmp)
            (curated_dir / "pilot.json").write_text(json.dumps([valid_entry]), encoding="utf-8")
            compiled, stats = facts_build.validate_and_compile(curated_dir, catalog)
            self.assertEqual(len(compiled), 3)
            self.assertEqual(compiled[0]["spoiler_tags"], ["borders", "continent:South America"])
            self.assertEqual(stats["unique_facts"], 1)

            bad_cases = [
                ("missing locale", {**valid_entry, "text": {"pt-BR": valid_entry["text"]["pt-BR"]}}),
                ("wiki artifact", {
                    **valid_entry,
                    "text": {
                        **valid_entry["text"],
                        "en-US": "Brazil holds the largest share of the Amazon rainforest [1].",
                    },
                }),
                ("missing sources", {**valid_entry, "sources": []}),
                ("unknown entity", {**valid_entry, "entity_id": "ZZZ"}),
                ("missing punctuation", {
                    **valid_entry,
                    "text": {
                        **valid_entry["text"],
                        "pt-BR": "O Brasil abriga a maior parte da floresta amazônica no planeta",
                    },
                }),
                ("unknown field", {**valid_entry, "extra": True}),
            ]
            for name, payload in bad_cases:
                with self.subTest(name):
                    (curated_dir / "pilot.json").write_text(json.dumps([payload]), encoding="utf-8")
                    with self.assertRaises(ValueError):
                        facts_build.validate_and_compile(curated_dir, catalog)

    def test_repo_curated_facts_are_valid_and_in_sync(self) -> None:
        catalog = facts_build.load_catalog_index(facts_build.DEFAULT_COUNTRIES_PATH)
        compiled, stats = facts_build.validate_and_compile(facts_build.DEFAULT_CURATED_DIR, catalog)
        self.assertEqual(stats["approved_entities"], stats["catalog_entities"])
        self.assertEqual(stats["curated_entities"], stats["catalog_entities"])
        for continent, summary in stats["by_continent"].items():
            with self.subTest(continent=continent):
                self.assertEqual(summary["approved"], summary["total"])
        self.assertTrue(
            facts_build.DEFAULT_OUTPUT_PATH.exists(),
            f"Missing compiled facts file: {facts_build.DEFAULT_OUTPUT_PATH}",
        )
        self.assertEqual(
            facts_build.DEFAULT_OUTPUT_PATH.read_text(encoding="utf-8"),
            facts_build.render_json(compiled),
            "backend/data/facts/geography.curated.json is out of sync; run python -m src.facts_build",
        )


if __name__ == "__main__":
    unittest.main()
