import os

from dotenv import load_dotenv

load_dotenv()

REST_COUNTRIES_API_KEY = os.getenv("REST_COUNTRIES_API_KEY")
REST_COUNTRIES_BASE_URL = os.getenv("REST_COUNTRIES_BASE_URL", "https://restcountries.com")

if not REST_COUNTRIES_API_KEY:
    raise RuntimeError(
        "REST_COUNTRIES_API_KEY não foi definida."
    )

if not REST_COUNTRIES_BASE_URL:
    raise RuntimeError(
        "REST_COUNTRIES_BASE_URL não foi definida."
    )