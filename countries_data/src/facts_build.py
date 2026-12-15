from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any

SUPPORTED_LOCALES = ("pt-BR", "en-US", "es-ES")
ALLOWED_STATUSES = {"draft", "approved", "rejected"}
ALLOWED_CATEGORIES = {
    "architecture",
    "borders",
    "culture",
    "demographics",
    "economy",
    "flag",
    "geography",
    "history",
    "language",
    "nature",
    "science",
    "society",
}
ALLOWED_ENTRY_KEYS = {
    "entity_id",
    "fact_key",
    "category",
    "status",
    "spoiler_tags",
    "sources",
    "text",
}

ISO3_RE = re.compile(r"^[A-Z]{3}$")
FACT_KEY_RE = re.compile(r"^curated-[a-z0-9]+(?:-[a-z0-9]+)*$")
URL_RE = re.compile(r"^https?://[^\s]+$")
WIKI_ARTIFACT_RE = re.compile(r"\[\d+\]|\[citation needed\]|\{\{|\}\}|<[^>]+>", re.IGNORECASE)

MIN_TEXT_LEN = 35
MAX_TEXT_LEN = 260
HARD_MAX_TEXT_LEN = 500

REPO_ROOT = Path(__file__).resolve().parents[2]
DEFAULT_COUNTRIES_PATH = REPO_ROOT / "backend" / "countries.json"
DEFAULT_CURATED_DIR = REPO_ROOT / "backend" / "data" / "facts" / "curated"
DEFAULT_OUTPUT_PATH = REPO_ROOT / "backend" / "data" / "facts" / "geography.curated.json"


def load_catalog_index(countries_path: Path) -> dict[str, dict[str, Any]]:
    raw = json.loads(countries_path.read_text(encoding="utf-8"))
    index: dict[str, dict[str, Any]] = {}
    for entry in raw:
        cid = str(entry.get("id") or "")
        if ISO3_RE.match(cid):
            index[cid] = entry
    return index


def normalize_spoiler_tags(raw_tags: Any, label: str) -> list[str]:
    if raw_tags is None:
        return []
    if not isinstance(raw_tags, list) or not all(isinstance(t, str) for t in raw_tags):
        raise ValueError(f"{label}: spoiler_tags must be a list of strings")
    cleaned = sorted({t.strip() for t in raw_tags if t.strip()})
    return cleaned


def validate_text(value: Any, *, label: str, max_len: int) -> str:
    if not isinstance(value, str):
        raise ValueError(f"{label}: text must be a string")
    text = value.strip()
    if not text:
        raise ValueError(f"{label}: text is empty")
    if "\n" in text or "\r" in text:
        raise ValueError(f"{label}: text must be a single line")
    if "  " in text:
        raise ValueError(f"{label}: text contains repeated spaces")
    if WIKI_ARTIFACT_RE.search(text):
        raise ValueError(f"{label}: text contains markup or citation artifact")
    if len(text) < MIN_TEXT_LEN:
        raise ValueError(f"{label}: text too short ({len(text)} < {MIN_TEXT_LEN} chars)")
    if len(text) > min(max_len, HARD_MAX_TEXT_LEN):
        raise ValueError(f"{label}: text too long ({len(text)} > {min(max_len, HARD_MAX_TEXT_LEN)} chars)")
    if text[-1] not in ".!?":
        raise ValueError(f"{label}: text must end with terminal punctuation (. ! ?)")
    return text


def validate_and_compile(
    curated_dir: Path,
    catalog_index: dict[str, dict[str, Any]],
    *,
    max_len: int = MAX_TEXT_LEN,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    if not curated_dir.exists():
        raise ValueError(f"Curated source directory does not exist: {curated_dir}")

    source_files = sorted(curated_dir.glob("*.json"))
    if not source_files:
        raise ValueError(f"No curated source JSON files found in {curated_dir}")

    errors: list[str] = []
    seen_keys: set[tuple[str, str]] = set()
    seen_texts: dict[str, set[str]] = {loc: set() for loc in SUPPORTED_LOCALES}
    compiled_groups: list[tuple[str, str, list[dict[str, Any]]]] = []
    curated_entities: set[str] = set()
    approved_entities: set[str] = set()
    category_counts: dict[str, int] = {}
    lengths_by_locale: dict[str, list[int]] = {loc: [] for loc in SUPPORTED_LOCALES}

    for path in source_files:
        try:
            items = json.loads(path.read_text(encoding="utf-8"))
        except json.JSONDecodeError as exc:
            errors.append(f"{path.name}: invalid JSON: {exc}")
            continue
        if not isinstance(items, list) or not items:
            errors.append(f"{path.name}: must contain a non-empty JSON array")
            continue

        for idx, raw in enumerate(items):
            label = f"{path.name}[{idx}]"
            if not isinstance(raw, dict):
                errors.append(f"{label}: entry must be a JSON object")
                continue

            unknown_keys = set(raw.keys()) - ALLOWED_ENTRY_KEYS
            if unknown_keys:
                errors.append(f"{label}: unknown fields {sorted(unknown_keys)}")
                continue

            entity_id = str(raw.get("entity_id") or "").strip().upper()
            if not ISO3_RE.match(entity_id) or entity_id not in catalog_index:
                errors.append(f"{label}: unknown or invalid ISO-3 entity_id {raw.get('entity_id')!r}")
                continue

            fact_key = str(raw.get("fact_key") or "").strip()
            if not FACT_KEY_RE.match(fact_key) or len(fact_key) > 80:
                errors.append(f"{label} ({entity_id}): invalid fact_key {fact_key!r} (expected curated-<slug>)")
                continue
            if (entity_id, fact_key) in seen_keys:
                errors.append(f"{label}: duplicate (entity_id, fact_key) = ({entity_id}, {fact_key})")
                continue
            seen_keys.add((entity_id, fact_key))

            category = str(raw.get("category") or "").strip()
            if category not in ALLOWED_CATEGORIES:
                errors.append(f"{label} ({entity_id}/{fact_key}): invalid category {category!r}")
                continue

            status = str(raw.get("status") or "draft").strip()
            if status not in ALLOWED_STATUSES:
                errors.append(f"{label} ({entity_id}/{fact_key}): invalid status {status!r}")
                continue

            sources = raw.get("sources")
            if not isinstance(sources, list) or not sources or not all(
                isinstance(u, str) and URL_RE.match(u.strip()) for u in sources
            ):
                errors.append(f"{label} ({entity_id}/{fact_key}): sources must be a non-empty list of http(s) URLs")
                continue

            try:
                spoiler_tags = normalize_spoiler_tags(raw.get("spoiler_tags"), f"{label} ({entity_id}/{fact_key})")
            except ValueError as exc:
                errors.append(str(exc))
                continue

            text_map = raw.get("text")
            if not isinstance(text_map, dict) or set(text_map.keys()) != set(SUPPORTED_LOCALES):
                errors.append(
                    f"{label} ({entity_id}/{fact_key}): text must define exact locales {list(SUPPORTED_LOCALES)}"
                )
                continue

            group_records: list[dict[str, Any]] = []
            entry_failed = False
            for locale in SUPPORTED_LOCALES:
                try:
                    cleaned = validate_text(
                        text_map[locale],
                        label=f"{label} ({entity_id}/{fact_key}/{locale})",
                        max_len=max_len,
                    )
                except ValueError as exc:
                    errors.append(str(exc))
                    entry_failed = True
                    continue

                norm_text = cleaned.casefold()
                if norm_text in seen_texts[locale]:
                    errors.append(f"{label} ({entity_id}/{fact_key}/{locale}): duplicate fact text")
                    entry_failed = True
                    continue
                seen_texts[locale].add(norm_text)

                record: dict[str, Any] = {
                    "entity_id": entity_id,
                    "locale": locale,
                    "fact_key": fact_key,
                    "category": category,
                    "fact_text": cleaned,
                    "status": status,
                }
                if spoiler_tags:
                    record["spoiler_tags"] = spoiler_tags
                group_records.append(record)
                lengths_by_locale[locale].append(len(cleaned))

            if not entry_failed:
                compiled_groups.append((entity_id, fact_key, group_records))
                curated_entities.add(entity_id)
                if status == "approved":
                    approved_entities.add(entity_id)
                category_counts[category] = category_counts.get(category, 0) + 1

    if errors:
        raise ValueError("Validation failed:\n- " + "\n- ".join(errors))

    compiled_groups.sort(key=lambda item: (item[0], item[1]))
    compiled: list[dict[str, Any]] = []
    for _, _, records in compiled_groups:
        compiled.extend(records)

    # Coverage breakdown by continent
    by_continent: dict[str, dict[str, int]] = {}
    for cid, entry in catalog_index.items():
        cont = str((entry.get("geography") or {}).get("continent") or "Unknown")
        bucket = by_continent.setdefault(cont, {"total": 0, "curated": 0, "approved": 0})
        bucket["total"] += 1
        if cid in curated_entities:
            bucket["curated"] += 1
        if cid in approved_entities:
            bucket["approved"] += 1

    length_stats = {
        loc: {
            "min": min(vals) if vals else 0,
            "avg": round(sum(vals) / len(vals), 1) if vals else 0.0,
            "max": max(vals) if vals else 0,
        }
        for loc, vals in lengths_by_locale.items()
    }

    stats = {
        "source_files": [p.name for p in source_files],
        "unique_facts": len(compiled_groups),
        "total_localized_records": len(compiled),
        "curated_entities": len(curated_entities),
        "approved_entities": len(approved_entities),
        "catalog_entities": len(catalog_index),
        "by_continent": dict(sorted(by_continent.items())),
        "by_category": dict(sorted(category_counts.items())),
        "lengths_by_locale": length_stats,
    }
    return compiled, stats


def render_json(records: list[dict[str, Any]]) -> str:
    return json.dumps(records, ensure_ascii=False, indent=2) + "\n"


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Validate regional curated fact sources and compile backend/data/facts/geography.curated.json."
    )
    parser.add_argument("--countries", type=Path, default=DEFAULT_COUNTRIES_PATH)
    parser.add_argument("--curated-dir", type=Path, default=DEFAULT_CURATED_DIR)
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT_PATH)
    parser.add_argument("--max-len", type=int, default=MAX_TEXT_LEN)
    parser.add_argument("--check", action="store_true", help="Verify output is up-to-date without writing")
    parser.add_argument("--stats", action="store_true", help="Print JSON coverage statistics to stdout")
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    catalog_index = load_catalog_index(args.countries)
    try:
        compiled, stats = validate_and_compile(args.curated_dir, catalog_index, max_len=args.max_len)
    except ValueError as exc:
        print(str(exc), file=sys.stderr)
        return 1

    rendered = render_json(compiled)
    if args.check:
        if not args.output.exists():
            print(f"Compiled output missing: {args.output}", file=sys.stderr)
            return 1
        existing = args.output.read_text(encoding="utf-8")
        if existing != rendered:
            print(
                f"Compiled output out of sync: {args.output}. Run 'python -m src.facts_build' inside countries_data.",
                file=sys.stderr,
            )
            return 1
        print(
            f"Curated facts check OK: {stats['unique_facts']} facts ({stats['total_localized_records']} localized records, "
            f"{stats['curated_entities']}/{stats['catalog_entities']} entities).",
            file=sys.stderr,
        )
    else:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(rendered, encoding="utf-8")
        print(
            f"Wrote {len(compiled)} localized curated facts ({stats['unique_facts']} unique facts across "
            f"{stats['curated_entities']}/{stats['catalog_entities']} entities) to {args.output}",
            file=sys.stderr,
        )

    if args.stats:
        print(json.dumps(stats, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
