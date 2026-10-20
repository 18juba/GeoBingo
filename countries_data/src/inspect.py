from __future__ import annotations

import json
import math
import statistics
from collections import Counter
from pathlib import Path
from typing import Any


ROOT_DIR = Path(__file__).resolve().parent.parent

RAW_FILE = ROOT_DIR / "data" / "raw" / "countries.json"
OUTPUT_FILE = ROOT_DIR / "data" / "inspect.json"


# ---------------------------------------------------------------------------
# Utilidades
# ---------------------------------------------------------------------------

def load_countries() -> list[dict[str, Any]]:
    if not RAW_FILE.exists():
        raise FileNotFoundError(
            f"Dataset não encontrado: {RAW_FILE}"
        )

    with RAW_FILE.open("r", encoding="utf-8") as file:
        data = json.load(file)

    if not isinstance(data, list):
        raise ValueError(
            "O dataset bruto deveria ser uma lista."
        )

    return [
        country
        for country in data
        if isinstance(country, dict)
    ]


def is_empty(value: Any) -> bool:
    if value is None:
        return True

    if isinstance(value, str) and value.strip() == "":
        return True

    if isinstance(value, (list, dict)) and len(value) == 0:
        return True

    return False


def value_type(value: Any) -> str:
    if value is None:
        return "null"

    if isinstance(value, bool):
        return "boolean"

    if isinstance(value, int) and not isinstance(value, bool):
        return "integer"

    if isinstance(value, float):
        return "float"

    if isinstance(value, str):
        return "string"

    if isinstance(value, list):
        return "array"

    if isinstance(value, dict):
        return "object"

    return type(value).__name__


def safe_json(value: Any) -> Any:
    """
    Garante serialização segura para o relatório.
    """
    if isinstance(value, dict):
        return {
            str(key): safe_json(child)
            for key, child in value.items()
        }

    if isinstance(value, list):
        return [
            safe_json(item)
            for item in value
        ]

    if isinstance(value, float) and (
        math.isnan(value) or math.isinf(value)
    ):
        return None

    return value


def get_nested_value(
    value: Any,
    path: list[str],
) -> Any:
    current = value

    for part in path:
        if not isinstance(current, dict):
            return None

        current = current.get(part)

    return current


def path_to_string(path: list[str]) -> str:
    return ".".join(path)


# ---------------------------------------------------------------------------
# Descoberta de schema
# ---------------------------------------------------------------------------

def merge_schema(
    values: list[Any],
) -> dict[str, Any]:
    """
    Constrói uma visão resumida do tipo de cada campo.

    Diferentemente do inspector anterior, arrays não são tratados como
    dicionários planos.
    """

    non_empty = [
        value
        for value in values
        if not is_empty(value)
    ]

    types = Counter(
        value_type(value)
        for value in non_empty
    )

    result: dict[str, Any] = {
        "records": len(values),
        "non_empty": len(non_empty),
        "empty": len(values) - len(non_empty),
        "coverage_percent": round(
            (
                len(non_empty) / len(values) * 100
                if values
                else 0
            ),
            2,
        ),
        "types": dict(types),
    }

    if not non_empty:
        return result

    representative = non_empty[0]

    # Array
    if isinstance(representative, list):
        lengths = [
            len(value)
            for value in non_empty
            if isinstance(value, list)
        ]

        result["array"] = {
            "min_items": min(lengths) if lengths else 0,
            "max_items": max(lengths) if lengths else 0,
            "avg_items": round(
                statistics.mean(lengths),
                2,
            ) if lengths else 0,
            "total_items": sum(lengths),
        }

        item_types = Counter()

        for value in non_empty:
            if not isinstance(value, list):
                continue

            for item in value:
                item_types[value_type(item)] += 1

        result["array"]["item_types"] = dict(
            item_types
        )

        # Analisa schema interno de objetos presentes no array.
        object_items = [
            item
            for value in non_empty
            if isinstance(value, list)
            for item in value
            if isinstance(item, dict)
        ]

        if object_items:
            result["array"]["object_schema"] = (
                inspect_object_collection(
                    object_items
                )
            )

    # Número
    if (
        all(
            isinstance(value, (int, float))
            and not isinstance(value, bool)
            for value in non_empty
        )
    ):
        numeric_values = [
            float(value)
            for value in non_empty
        ]

        result["numeric"] = {
            "min": min(numeric_values),
            "max": max(numeric_values),
            "mean": round(
                statistics.mean(numeric_values),
                4,
            ),
            "median": round(
                statistics.median(numeric_values),
                4,
            ),
        }

    # String
    if all(
        isinstance(value, str)
        for value in non_empty
    ):
        unique_values = sorted(
            set(non_empty)
        )

        result["string"] = {
            "unique_count": len(unique_values),
            "examples": unique_values[:20],
        }

        if len(unique_values) <= 100:
            result["string"]["all_values"] = (
                unique_values
            )

        frequencies = Counter(non_empty)

        result["string"]["top_values"] = [
            {
                "value": value,
                "count": count,
                "percent": round(
                    count / len(non_empty) * 100,
                    2,
                ),
            }
            for value, count in frequencies.most_common(20)
        ]

    # Boolean
    if all(
        isinstance(value, bool)
        for value in non_empty
    ):
        counts = Counter(non_empty)

        result["boolean"] = {
            "true": counts.get(True, 0),
            "false": counts.get(False, 0),
        }

    return result


def inspect_object_collection(
    objects: list[dict[str, Any]],
) -> dict[str, Any]:
    """
    Inspeciona uma coleção de objetos, como:

        languages[]
        currencies[]
        capitals[]
        flag.colors.palette[]
    """

    keys: set[str] = set()

    for obj in objects:
        keys.update(obj.keys())

    fields: dict[str, Any] = {}

    for key in sorted(keys):
        values = [
            obj.get(key)
            for obj in objects
        ]

        fields[key] = merge_schema(values)

    return {
        "object_count": len(objects),
        "fields": fields,
    }


def inspect_root_fields(
    countries: list[dict[str, Any]],
) -> dict[str, Any]:
    keys: set[str] = set()

    for country in countries:
        keys.update(country.keys())

    fields: dict[str, Any] = {}

    for key in sorted(keys):
        values = [
            country.get(key)
            for country in countries
        ]

        fields[key] = merge_schema(values)

    return fields


# ---------------------------------------------------------------------------
# Qualidade dos dados
# ---------------------------------------------------------------------------

def analyze_quality(
    countries: list[dict[str, Any]],
) -> dict[str, Any]:
    total = len(countries)

    quality = {
        "total_records": total,
        "fields": {},
        "critical_identifier_checks": {},
    }

    root_keys: set[str] = set()

    for country in countries:
        root_keys.update(country.keys())

    for key in sorted(root_keys):
        values = [
            country.get(key)
            for country in countries
        ]

        non_empty = [
            value
            for value in values
            if not is_empty(value)
        ]

        quality["fields"][key] = {
            "coverage_percent": round(
                (
                    len(non_empty) / total * 100
                    if total
                    else 0
                ),
                2,
            ),
            "empty_records": (
                total - len(non_empty)
            ),
        }

    # ------------------------------------------------------------------
    # Identificadores importantes
    # ------------------------------------------------------------------

    identifier_paths = [
        "codes.alpha_2",
        "codes.alpha_3",
        "codes.ccn3",
        "names.common",
        "uuid",
    ]

    for path in identifier_paths:
        parts = path.split(".")

        values = [
            get_nested_value(
                country,
                parts,
            )
            for country in countries
        ]

        non_empty = [
            value
            for value in values
            if not is_empty(value)
        ]

        duplicates = [
            value
            for value, count
            in Counter(non_empty).items()
            if count > 1
        ]

        quality["critical_identifier_checks"][path] = {
            "non_empty": len(non_empty),
            "empty": (
                total - len(non_empty)
            ),
            "unique": len(set(non_empty)),
            "duplicates": len(duplicates),
            "duplicate_values": duplicates[:20],
        }

    return quality


# ---------------------------------------------------------------------------
# Estatísticas específicas para arrays
# ---------------------------------------------------------------------------

def analyze_array_distribution(
    countries: list[dict[str, Any]],
) -> dict[str, Any]:
    array_fields = [
        "borders",
        "languages",
        "currencies",
        "capitals",
        "continents",
        "calling_codes",
        "timezones",
        "tlds",
    ]

    result: dict[str, Any] = {}

    for field in array_fields:
        values = [
            country.get(field)
            for country in countries
        ]

        arrays = [
            value
            for value in values
            if isinstance(value, list)
        ]

        if not arrays:
            continue

        lengths = [
            len(value)
            for value in arrays
        ]

        result[field] = {
            "records_with_array": len(arrays),
            "empty_arrays": sum(
                1
                for value in arrays
                if len(value) == 0
            ),
            "min_items": min(lengths),
            "max_items": max(lengths),
            "avg_items": round(
                statistics.mean(lengths),
                2,
            ),
            "total_items": sum(lengths),
        }

    return result


# ---------------------------------------------------------------------------
# Valores únicos interessantes
# ---------------------------------------------------------------------------

def analyze_distributions(
    countries: list[dict[str, Any]],
) -> dict[str, Any]:

    fields = [
        "region",
        "subregion",
        "government_type",
        "landlocked",
    ]

    result: dict[str, Any] = {}

    for field in fields:
        values = [
            country.get(field)
            for country in countries
        ]

        values = [
            value
            for value in values
            if not is_empty(value)
        ]

        counter = Counter(values)

        result[field] = {
            "unique_values": len(counter),
            "values": [
                {
                    "value": value,
                    "count": count,
                    "percent": round(
                        count / len(values) * 100,
                        2,
                    ),
                }
                for value, count
                in counter.most_common()
            ],
        }

    return result


# ---------------------------------------------------------------------------
# Recomendações automáticas
# ---------------------------------------------------------------------------

def generate_recommendations(
    fields: dict[str, Any],
) -> dict[str, Any]:

    candidates_for_game: list[str] = []
    sparse_fields: list[str] = []
    empty_fields: list[str] = []

    for field, stats in fields.items():
        coverage = stats["coverage_percent"]

        if coverage == 0:
            empty_fields.append(field)
            continue

        if coverage < 50:
            sparse_fields.append(field)

    important_fields = {
        "region",
        "subregion",
        "population",
        "area",
        "borders",
        "capital",
        "languages",
        "currencies",
        "government_type",
        "landlocked",
        "coordinates",
        "memberships",
        "classification",
        "cars",
        "flag",
        "timezones",
    }

    for field in sorted(important_fields):
        if field not in fields:
            continue

        coverage = fields[field]["coverage_percent"]

        if coverage >= 80:
            candidates_for_game.append(field)

    return {
        "high_coverage_game_candidates": (
            candidates_for_game
        ),
        "sparse_fields": sparse_fields,
        "empty_fields": empty_fields,
    }


# ---------------------------------------------------------------------------
# Relatório final
# ---------------------------------------------------------------------------

def build_report(
    countries: list[dict[str, Any]],
) -> dict[str, Any]:

    fields = inspect_root_fields(
        countries
    )

    report = {
        "meta": {
            "source_file": str(
                RAW_FILE
            ),
            "generated_by": "GeoBingo inspect.py",
        },

        "summary": {
            "total_records": len(countries),
            "root_fields": len(fields),
        },

        "data_quality": analyze_quality(
            countries
        ),

        "fields": fields,

        "array_distributions": (
            analyze_array_distribution(
                countries
            )
        ),

        "distributions": (
            analyze_distributions(
                countries
            )
        ),

        "recommendations": (
            generate_recommendations(
                fields
            )
        ),
    }

    return safe_json(report)


def save_report(
    report: dict[str, Any],
) -> None:

    OUTPUT_FILE.parent.mkdir(
        parents=True,
        exist_ok=True,
    )

    with OUTPUT_FILE.open(
        "w",
        encoding="utf-8",
    ) as file:
        json.dump(
            report,
            file,
            ensure_ascii=False,
            indent=2,
        )


# ---------------------------------------------------------------------------
# Main
# ---------------------------------------------------------------------------

def main() -> None:
    print("Carregando dataset...")

    countries = load_countries()

    print(
        f"Registros encontrados: "
        f"{len(countries)}"
    )

    print("Executando data profiling...")

    report = build_report(
        countries
    )

    save_report(report)

    print()
    print("Inspeção concluída.")
    print(
        f"Registros: "
        f"{report['summary']['total_records']}"
    )
    print(
        f"Campos raiz: "
        f"{report['summary']['root_fields']}"
    )
    print(
        f"Relatório:"
        f"\n{OUTPUT_FILE}"
    )


if __name__ == "__main__":
    main()