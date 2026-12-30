from __future__ import annotations

import importlib
import json
import os
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import MagicMock, patch

from src import config
from src.corrections import BORDER_CORRECTIONS, FLAG_FEATURES, MEMBERSHIP_CORRECTIONS
from src.transform import normalize_country, transform_countries


def _load_client_module():
    if "requests" in sys.modules:
        return importlib.import_module("src.client")
    try:
        importlib.import_module("requests")
        return importlib.import_module("src.client")
    except ImportError:
        fake_requests = types.ModuleType("requests")
        fake_exceptions = types.ModuleType("requests.exceptions")

        class FakeRequestException(Exception):
            pass

        class FakeResponse:
            pass

        class FakeSession:
            def __init__(self) -> None:
                self.headers: dict[str, str] = {}

            def get(self, *args, **kwargs):
                raise NotImplementedError

        fake_requests.Response = FakeResponse
        fake_requests.Session = FakeSession
        fake_exceptions.RequestException = FakeRequestException
        fake_requests.exceptions = fake_exceptions

        with patch.dict(
            sys.modules,
            {"requests": fake_requests, "requests.exceptions": fake_exceptions},
        ):
            sys.modules.pop("src.client", None)
            return importlib.import_module("src.client")


class FakeHTTPResponse:
    def __init__(
        self,
        status_code: int,
        payload=None,
        headers: dict[str, str] | None = None,
        json_error: bool = False,
    ) -> None:
        self.status_code = status_code
        self._payload = payload
        self.headers = headers or {}
        self._json_error = json_error

    def json(self):
        if self._json_error:
            raise ValueError("invalid json")
        return self._payload


class CountriesConfigTests(unittest.TestCase):
    def test_load_config_fails_lazily_when_key_missing(self) -> None:
        with patch.object(config, "load_dotenv", return_value=False):
            with patch.dict(os.environ, {}, clear=True):
                with self.assertRaisesRegex(RuntimeError, "REST_COUNTRIES_API_KEY"):
                    config.load_config()

    def test_load_config_uses_default_base_url(self) -> None:
        with patch.object(config, "load_dotenv", return_value=False):
            with patch.dict(os.environ, {"REST_COUNTRIES_API_KEY": "secret"}, clear=True):
                key, url = config.load_config()
                self.assertEqual(key, "secret")
                self.assertEqual(url, config.DEFAULT_BASE_URL)


class CountriesTransformTests(unittest.TestCase):
    def test_explicit_null_gini_and_malformed_nested_types_are_safe(self) -> None:
        raw = {
            "uuid": "u-1",
            "names": {"common": "Testland", "official": "Republic of Testland"},
            "codes": "not-a-dict",
            "continents": ["Europe"],
            "borders": "BRA",
            "capitals": [
                {"name": "Fallback City", "coordinates": "invalid"},
                {
                    "name": "Primary City",
                    "attributes": {"primary": True},
                    "coordinates": {"lat": 10.5, "lng": -20.25},
                },
            ],
            "economy": {"gini_coefficient": None},
            "flag": {"emoji": "🏳️", "colors": ["red"]},
            "timezones": "UTC",
            "calling_codes": None,
            "tlds": 123,
        }
        normalized = normalize_country(raw)
        self.assertEqual(normalized["id"], "u-1")
        self.assertEqual(normalized["capital"]["name"], "Primary City")
        self.assertEqual(
            normalized["capital"]["coordinates"],
            {"latitude": 10.5, "longitude": -20.25},
        )
        self.assertEqual(normalized["economy"]["gini_coefficient"], {})
        self.assertEqual(normalized["geography"]["borders"], [])
        self.assertEqual(normalized["flag"]["dominant_color"], None)
        self.assertEqual(normalized["timezones"], [])
        self.assertEqual(normalized["calling_codes"], [])
        self.assertEqual(normalized["tlds"], [])

    def test_transform_countries_sorts_deterministically_by_common_name(self) -> None:
        items = [
            {"codes": {"alpha_3": "ZWE"}, "names": {"common": "Zimbabwe"}},
            {"codes": {"alpha_3": "ARG"}, "names": {"common": "Argentina"}},
            {"codes": {"alpha_3": "BRA"}, "names": {"common": "Brazil"}},
        ]
        result = transform_countries(items)
        self.assertEqual([c["id"] for c in result], ["ARG", "BRA", "ZWE"])

    def test_unassigned_places_receive_stable_three_letter_ids_and_new_fields(self) -> None:
        raw = {
            "uuid": "83ad83fb-983c-427c-a9ce-2a8b2921385e",
            "names": {"common": "England", "official": "England"},
            "codes": {"alpha_2": "", "alpha_3": "", "fifa": "ENG"},
            "capitals": [
                {
                    "name": "London",
                    "attributes": {"primary": True},
                    "coordinates": {"lat": 51.5072, "lng": -0.1275},
                    "timezone": "Europe/London",
                }
            ],
            "flag": {
                "url_png": "https://flags.restcountries.com/v5/w640/gb-eng.png",
                "adopted": "1190",
                "aspect_ratio": 1.667,
                "proportions": "3:5",
            },
            "descriptions": {"short": "Short summary.", "long": "Long summary."},
            "elections": {
                "head_of_state": {"last": "2026-10-04", "next": "2030-10-04", "term": "P4Y"},
                "legislature": {"last": None, "next": None, "term": None},
            },
        }
        normalized = normalize_country(raw)
        self.assertEqual(normalized["id"], "ENG")
        self.assertIsNone(normalized["codes"]["iso2"])
        self.assertIsNone(normalized["codes"]["iso3"])
        self.assertEqual(normalized["codes"]["fifa"], "ENG")
        self.assertEqual(normalized["capital"]["timezone"], "Europe/London")
        self.assertEqual(normalized["flag"]["adopted"], "1190")
        self.assertEqual(normalized["flag"]["proportions"], "3:5")
        self.assertEqual(normalized["descriptions"]["short"], "Short summary.")
        self.assertEqual(normalized["elections"]["head_of_state"]["term"], "P4Y")
        self.assertIsNone(normalized["elections"]["legislature"]["last"])

    def test_editorial_corrections_survive_a_new_download(self) -> None:
        indonesia = normalize_country(
            {
                "codes": {"alpha_3": "IDN"},
                "memberships": {"brics": False, "asean": True},
            }
        )
        self.assertEqual(indonesia["memberships"], {"brics": True, "asean": True})

        england = normalize_country(
            {"uuid": "83ad83fb-983c-427c-a9ce-2a8b2921385e", "borders": []}
        )
        self.assertEqual(england["geography"]["borders"], ["SCO", "WAL"])

        brazil = normalize_country({"codes": {"alpha_3": "BRA"}, "borders": ["ARG"]})
        self.assertEqual(brazil["geography"]["borders"], ["ARG"])
        self.assertEqual(brazil["flag"]["features"], ["green", "star"])

    def test_published_dataset_reflects_every_correction(self) -> None:
        dataset = Path(__file__).resolve().parents[2] / "backend" / "countries.json"
        countries = {
            country["id"]: country
            for country in json.loads(dataset.read_text(encoding="utf-8"))
        }
        for country_id, memberships in MEMBERSHIP_CORRECTIONS.items():
            for name, value in memberships.items():
                self.assertIs(countries[country_id]["memberships"][name], value)
        for country_id, borders in BORDER_CORRECTIONS.items():
            self.assertEqual(countries[country_id]["geography"]["borders"], borders)
        for feature, ids in FLAG_FEATURES.items():
            published = {
                country_id
                for country_id, country in countries.items()
                if feature in country["flag"]["features"]
            }
            self.assertEqual(published, set(ids), feature)


class CountriesClientTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.client_mod = _load_client_module()
        cls.RestCountriesClient = cls.client_mod.RestCountriesClient

    def test_raise_api_error_handles_non_dict_json_payload(self) -> None:
        with self.assertRaisesRegex(RuntimeError, "HTTP 502"):
            self.RestCountriesClient._raise_api_error(FakeHTTPResponse(502, payload=["bad gateway"]))

        with self.assertRaisesRegex(RuntimeError, "HTTP 401. Invalid token"):
            self.RestCountriesClient._raise_api_error(
                FakeHTTPResponse(401, payload={"errors": [{"message": "Invalid token"}]})
            )

    def test_retry_delay_respects_and_clamps_retry_after(self) -> None:
        self.assertEqual(
            self.RestCountriesClient._retry_delay(
                FakeHTTPResponse(429, headers={"Retry-After": "5"}), attempt=0
            ),
            5.0,
        )
        self.assertEqual(
            self.RestCountriesClient._retry_delay(
                FakeHTTPResponse(429, headers={"Retry-After": "999"}), attempt=0
            ),
            self.RestCountriesClient.MAX_RETRY_AFTER_SECONDS,
        )
        self.assertEqual(
            self.RestCountriesClient._retry_delay(
                FakeHTTPResponse(429, headers={"Retry-After": "invalid"}), attempt=2
            ),
            4.0,
        )

    def test_get_countries_rejects_boolean_total(self) -> None:
        client = self.RestCountriesClient(api_key="test", base_url="https://example.test/v5")
        client.session.get = MagicMock(
            return_value=FakeHTTPResponse(
                200,
                payload={"data": {"objects": [{"id": "BRA"}], "meta": {"total": True, "more": False}}},
            )
        )
        with self.assertRaisesRegex(RuntimeError, "data.meta.total"):
            client.get_countries(page_size=10)

    def test_get_countries_stops_when_total_reached_even_if_more_true(self) -> None:
        client = self.RestCountriesClient(api_key="test", base_url="https://example.test/v5")
        client.session.get = MagicMock(
            return_value=FakeHTTPResponse(
                200,
                payload={
                    "data": {
                        "objects": [{"id": "BRA"}, {"id": "ARG"}],
                        "meta": {"total": 2, "more": True},
                    }
                },
            )
        )
        with patch.object(self.client_mod.time, "sleep") as sleep_mock:
            rows = client.get_countries(page_size=10)
        self.assertEqual(len(rows), 2)
        self.assertEqual(client.session.get.call_count, 1)
        sleep_mock.assert_not_called()

    def test_get_countries_aborts_when_max_pages_exceeded(self) -> None:
        client = self.RestCountriesClient(api_key="test", base_url="https://example.test/v5")
        client.MAX_PAGES = 2
        client.session.get = MagicMock(
            return_value=FakeHTTPResponse(
                200,
                payload={
                    "data": {
                        "objects": [{"id": "BRA"}],
                        "meta": {"total": 100, "more": True},
                    }
                },
            )
        )
        with patch.object(self.client_mod.time, "sleep"):
            with self.assertRaisesRegex(RuntimeError, "Limite máximo de páginas"):
                client.get_countries(page_size=1)

    def test_atomic_save_json_preserves_existing_file_on_replace_failure(self) -> None:
        sys.modules["src.client"] = self.client_mod
        main_mod = importlib.import_module("src.main")
        with tempfile.TemporaryDirectory() as tmp:
            output = Path(tmp) / "countries.json"
            output.write_text('{"keep": true}\n', encoding="utf-8")
            with patch.object(main_mod.os, "replace", side_effect=OSError("disk full")):
                with self.assertRaises(OSError):
                    main_mod.save_json(output, [{"id": "BRA"}])
            self.assertEqual(json.loads(output.read_text(encoding="utf-8")), {"keep": True})
            self.assertEqual(list(Path(tmp).glob(".*.tmp")), [])


if __name__ == "__main__":
    unittest.main()
