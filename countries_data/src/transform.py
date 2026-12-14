from __future__ import annotations

from typing import Any


def first_or_none(values: Any) -> Any | None:
    if not isinstance(values, list) or not values:
        return None

    return values[0]


def get_primary_capital(
    capitals: Any,
) -> dict[str, Any] | None:
    if not isinstance(capitals, list):
        return None

    # Primeiro tenta encontrar a capital marcada como principal.
    for capital in capitals:
        if not isinstance(capital, dict):
            continue

        attributes = capital.get("attributes")

        if isinstance(attributes, dict):
            if attributes.get("primary") is True:
                return normalize_capital(capital)

    # Fallback: primeira capital disponível.
    for capital in capitals:
        if isinstance(capital, dict):
            return normalize_capital(capital)

    return None


def normalize_capital(
    capital: dict[str, Any],
) -> dict[str, Any]:
    raw_coordinates = capital.get("coordinates")
    coordinates = raw_coordinates if isinstance(raw_coordinates, dict) else {}

    return {
        "name": capital.get("name"),
        "coordinates": {
            "latitude": coordinates.get("lat"),
            "longitude": coordinates.get("lng"),
        },
    }


def normalize_languages(
    languages: Any,
) -> list[dict[str, Any]]:
    if not isinstance(languages, list):
        return []

    result: list[dict[str, Any]] = []

    for language in languages:
        if not isinstance(language, dict):
            continue

        result.append(
            {
                "name": language.get("name"),
                "native_name": language.get("native_name"),
                "bcp47": language.get("bcp47"),
                "iso639_1": language.get("iso639_1"),
                "iso639_2b": language.get("iso639_2b"),
                "iso639_2t": language.get("iso639_2t"),
                "iso639_3": language.get("iso639_3"),
            }
        )

    return result


def normalize_currencies(
    currencies: Any,
) -> list[dict[str, Any]]:
    if not isinstance(currencies, list):
        return []

    result: list[dict[str, Any]] = []

    for currency in currencies:
        if not isinstance(currency, dict):
            continue

        result.append(
            {
                "code": currency.get("code"),
                "name": currency.get("name"),
                "symbol": currency.get("symbol"),
            }
        )

    return result


def normalize_area(
    area: Any,
) -> dict[str, float | int | None]:
    if not isinstance(area, dict):
        return {
            "km2": None,
            "mi2": None,
        }

    return {
        "km2": area.get("kilometers"),
        "mi2": area.get("miles"),
    }


def normalize_coordinates(
    coordinates: Any,
) -> dict[str, float | int | None]:
    if not isinstance(coordinates, dict):
        return {
            "latitude": None,
            "longitude": None,
        }

    return {
        "latitude": coordinates.get("lat"),
        "longitude": coordinates.get("lng"),
    }


def normalize_flag(
    flag: Any,
) -> dict[str, Any]:
    if not isinstance(flag, dict):
        return {
            "emoji": None,
            "png": None,
            "svg": None,
            "description": None,
            "dominant_color": None,
            "prominent_color": None,
        }

    raw_colors = flag.get("colors")
    colors = raw_colors if isinstance(raw_colors, dict) else {}

    return {
        "emoji": flag.get("emoji"),
        "png": flag.get("url_png"),
        "svg": flag.get("url_svg"),
        "description": flag.get("description"),
        "dominant_color": colors.get("dominant"),
        "prominent_color": colors.get("prominent"),
    }


def normalize_memberships(
    memberships: Any,
) -> dict[str, bool]:
    if not isinstance(memberships, dict):
        return {}

    return {
        key: bool(value)
        for key, value in memberships.items()
        if isinstance(value, bool)
    }


def normalize_classification(
    classification: Any,
) -> dict[str, Any]:
    if not isinstance(classification, dict):
        return {
            "is_dependency": None,
            "dependency_type": None,
            "is_disputed": None,
            "iso_status": None,
            "is_sovereign": None,
            "un_member": None,
            "un_observer": None,
        }

    return {
        "is_dependency": classification.get(
            "dependency"
        ),
        "dependency_type": (
            classification.get("dependency_type")
            or None
        ),
        "is_disputed": classification.get(
            "disputed"
        ),
        "iso_status": classification.get(
            "iso_status"
        ),
        "is_sovereign": classification.get(
            "sovereign"
        ),
        "un_member": classification.get(
            "un_member"
        ),
        "un_observer": classification.get(
            "un_observer"
        ),
    }


def normalize_parent(
    parent: Any,
) -> dict[str, str | None]:
    if not isinstance(parent, dict):
        return {
            "iso2": None,
            "iso3": None,
        }

    return {
        "iso2": parent.get("alpha_2") or None,
        "iso3": parent.get("alpha_3") or None,
    }


def normalize_demonyms(
    demonyms: Any,
) -> dict[str, dict[str, str | None]]:
    if not isinstance(demonyms, dict):
        return {}

    result: dict[str, dict[str, str | None]] = {}

    for language, values in demonyms.items():
        if not isinstance(values, dict):
            continue

        result[language] = {
            "female": values.get("f"),
            "male": values.get("m"),
        }

    return result


def normalize_names(
    names: Any,
) -> dict[str, Any]:
    if not isinstance(names, dict):
        return {
            "common": None,
            "official": None,
            "alternates": [],
            "native": {},
            "translations": {},
        }

    native = names.get("native")
    translations = names.get("translations")
    alternates = names.get("alternates")

    return {
        "common": names.get("common"),
        "official": names.get("official"),
        "alternates": (
            alternates
            if isinstance(alternates, list)
            else []
        ),
        "native": (
            native
            if isinstance(native, dict)
            else {}
        ),
        "translations": (
            translations
            if isinstance(translations, dict)
            else {}
        ),
    }


def normalize_links(
    links: Any,
) -> dict[str, str | None]:
    if not isinstance(links, dict):
        return {
            "official": None,
            "wikipedia": None,
            "google_maps": None,
            "open_street_maps": None,
        }

    return {
        "official": links.get("official") or None,
        "wikipedia": links.get("wikipedia") or None,
        "google_maps": links.get("google_maps") or None,
        "open_street_maps": (
            links.get("open_street_maps") or None
        ),
    }


def normalize_cars(
    cars: Any,
) -> dict[str, Any]:
    if not isinstance(cars, dict):
        return {
            "driving_side": None,
            "signs": [],
        }

    signs = cars.get("signs")

    return {
        "driving_side": cars.get("driving_side"),
        "signs": (
            signs
            if isinstance(signs, list)
            else []
        ),
    }


def normalize_country(
    country: dict[str, Any],
) -> dict[str, Any]:

    names = normalize_names(
        country.get("names")
    )

    raw_codes = country.get("codes")
    codes = raw_codes if isinstance(raw_codes, dict) else {}

    continents = country.get("continents")
    borders = country.get("borders")
    economy = country.get("economy")
    gini_coefficient = (
        economy.get("gini_coefficient")
        if isinstance(economy, dict)
        else None
    )
    timezones = country.get("timezones")
    calling_codes = country.get("calling_codes")
    tlds = country.get("tlds")

    country_id = (
        codes.get("alpha_3")
        or codes.get("alpha_2")
        or country.get("uuid")
    )

    return {
        # --------------------------------------------------------------
        # Identidade
        # --------------------------------------------------------------

        "id": country_id,

        "uuid": country.get("uuid"),

        "name": {
            "common": names["common"],
            "official": names["official"],
            "alternates": names["alternates"],
            "native": names["native"],
            "translations": names["translations"],
        },

        "codes": {
            "iso2": codes.get("alpha_2") or None,
            "iso3": codes.get("alpha_3") or None,
            "numeric": codes.get("ccn3") or None,
            "ioc": codes.get("cioc") or None,
            "fifa": codes.get("fifa") or None,
        },

        # --------------------------------------------------------------
        # Geografia
        # --------------------------------------------------------------

        "geography": {
            "continent": first_or_none(
                continents
            ),
            "continents": (
                continents
                if isinstance(continents, list)
                else []
            ),
            "region": country.get("region"),
            "subregion": country.get("subregion"),
            "area": normalize_area(
                country.get("area")
            ),
            "coordinates": normalize_coordinates(
                country.get("coordinates")
            ),
            "landlocked": country.get("landlocked"),
            "borders": borders if isinstance(borders, list) else [],
            "parent": normalize_parent(
                country.get("parent")
            ),
        },

        # --------------------------------------------------------------
        # Capital
        # --------------------------------------------------------------

        "capital": get_primary_capital(
            country.get("capitals")
        ),

        # --------------------------------------------------------------
        # Demografia
        # --------------------------------------------------------------

        "population": country.get("population"),

        "demonyms": normalize_demonyms(
            country.get("demonyms")
        ),

        # --------------------------------------------------------------
        # Idiomas
        # --------------------------------------------------------------

        "languages": normalize_languages(
            country.get("languages")
        ),

        # --------------------------------------------------------------
        # Economia
        # --------------------------------------------------------------

        "economy": {
            "gini_coefficient": (
                gini_coefficient
                if isinstance(gini_coefficient, dict)
                else {}
            ),
        },

        # --------------------------------------------------------------
        # Moedas
        # --------------------------------------------------------------

        "currencies": normalize_currencies(
            country.get("currencies")
        ),

        # --------------------------------------------------------------
        # Política / geopolítica
        # --------------------------------------------------------------

        "government_type": (
            country.get("government_type")
            or None
        ),

        "classification": normalize_classification(
            country.get("classification")
        ),

        "memberships": normalize_memberships(
            country.get("memberships")
        ),

        # --------------------------------------------------------------
        # Cultura / detalhes
        # --------------------------------------------------------------

        "flag": normalize_flag(
            country.get("flag")
        ),

        "cars": normalize_cars(
            country.get("cars")
        ),

        "timezones": timezones if isinstance(timezones, list) else [],

        "calling_codes": (
            calling_codes if isinstance(calling_codes, list) else []
        ),

        "tlds": tlds if isinstance(tlds, list) else [],

        # --------------------------------------------------------------
        # Informações auxiliares
        # --------------------------------------------------------------

        "links": normalize_links(
            country.get("links")
        ),
    }


def transform_countries(
    countries: list[dict[str, Any]],
) -> list[dict[str, Any]]:

    processed = [
        normalize_country(country)
        for country in countries
    ]

    processed.sort(
        key=lambda country: (
            country.get("name", {})
            .get("common")
            or ""
        ).casefold()
    )

    return processed