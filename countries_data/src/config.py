from __future__ import annotations

import os

try:
    from dotenv import load_dotenv
except ImportError:  # pragma: no cover - optional when env vars are already set
    def load_dotenv() -> bool:
        return False

DEFAULT_BASE_URL = "https://api.restcountries.com/countries/v5"


def load_config() -> tuple[str, str]:
    load_dotenv()

    api_key = (os.getenv("REST_COUNTRIES_API_KEY") or "").strip()
    base_url = (os.getenv("REST_COUNTRIES_BASE_URL") or DEFAULT_BASE_URL).strip()

    if not api_key:
        raise RuntimeError("REST_COUNTRIES_API_KEY não foi definida.")

    if not base_url:
        raise RuntimeError("REST_COUNTRIES_BASE_URL não foi definida.")

    return api_key, base_url
