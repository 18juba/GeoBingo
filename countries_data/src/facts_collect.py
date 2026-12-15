from __future__ import annotations

import argparse
import json
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path
from typing import Any

USER_AGENT = "GeoBingoFactsCurator/1.0 (https://github.com/geobingo; educational trivia curation)"
WIKIDATA_SPARQL_URL = "https://query.wikidata.org/sparql"
WIKIPEDIA_API_URL = "https://en.wikipedia.org/w/api.php"
ISO3_RE = re.compile(r"^[A-Z]{3}$")

REPO_ROOT = Path(__file__).resolve().parents[2]
DEFAULT_COUNTRIES_PATH = REPO_ROOT / "backend" / "countries.json"
DEFAULT_OUTPUT_DIR = REPO_ROOT / "countries_data" / "data" / "facts_dossiers"


def slugify(value: str) -> str:
    slug = re.sub(r"[^a-z0-9]+", "-", value.strip().lower()).strip("-")
    return slug or "all"


def load_iso3_countries(countries_path: Path) -> list[dict[str, Any]]:
    raw = json.loads(countries_path.read_text(encoding="utf-8"))
    return sorted(
        (entry for entry in raw if ISO3_RE.match(str(entry.get("id") or ""))),
        key=lambda item: item["id"],
    )


def filter_countries(
    countries: list[dict[str, Any]],
    *,
    continent: str | None = None,
    ids: list[str] | None = None,
) -> list[dict[str, Any]]:
    result = countries
    if continent:
        target = continent.strip().casefold()
        result = [
            c
            for c in result
            if str((c.get("geography") or {}).get("continent") or "").strip().casefold() == target
        ]
    if ids:
        wanted = {code.strip().upper() for code in ids if code.strip()}
        result = [c for c in result if c["id"] in wanted]
    return result


def http_get_json(
    url: str,
    *,
    accept: str = "application/json",
    timeout: int = 30,
    retries: int = 3,
) -> dict[str, Any]:
    req = urllib.request.Request(
        url,
        headers={
            "User-Agent": USER_AGENT,
            "Accept": accept,
        },
    )
    for attempt in range(retries + 1):
        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                return json.loads(resp.read().decode("utf-8"))
        except urllib.error.HTTPError as exc:
            if exc.code in {429, 500, 502, 503, 504} and attempt < retries:
                retry_after = exc.headers.get("Retry-After") if exc.headers else None
                wait_s = float(retry_after) if retry_after and retry_after.isdigit() else float(2 ** (attempt + 1))
                time.sleep(min(wait_s, 15.0))
                continue
            raise
    raise RuntimeError("unreachable retry state")


def wikipedia_title_from_url(url: str | None) -> str | None:
    if not url:
        return None
    parsed = urllib.parse.urlparse(url)
    if "/wiki/" not in parsed.path:
        return None
    title = parsed.path.split("/wiki/", 1)[1]
    return urllib.parse.unquote(title).strip() or None


def chunked(items: list[Any], size: int) -> list[list[Any]]:
    return [items[i : i + size] for i in range(0, len(items), size)]


def fetch_wikipedia_batch(
    url_by_id: dict[str, str | None],
    *,
    batch_size: int = 15,
    delay_s: float = 0.4,
) -> dict[str, dict[str, Any]]:
    results: dict[str, dict[str, Any]] = {}
    pairs: list[tuple[str, str, str]] = []
    for cid, wiki_url in url_by_id.items():
        title = wikipedia_title_from_url(wiki_url)
        if not title:
            results[cid] = {"url": wiki_url}
            continue
        pairs.append((cid, wiki_url or "", title))

    for group in chunked(pairs, batch_size):
        titles_param = "|".join(title for _, _, title in group)
        params = urllib.parse.urlencode(
            {
                "action": "query",
                "format": "json",
                "redirects": "1",
                "prop": "extracts|description|langlinks",
                "exintro": "1",
                "explaintext": "1",
                "exsentences": "6",
                "exlimit": str(len(group)),
                "lllang": "pt",
                "lllimit": str(len(group)),
                "titles": titles_param,
            }
        )
        try:
            data = http_get_json(f"{WIKIPEDIA_API_URL}?{params}", timeout=30)
        except (urllib.error.URLError, TimeoutError, json.JSONDecodeError) as exc:
            for cid, wiki_url, title in group:
                results[cid] = {"url": wiki_url, "title": title, "error": str(exc)}
            continue

        query = data.get("query") or {}
        norm_map = {item["from"]: item["to"] for item in (query.get("normalized") or [])}
        redir_map = {item["from"]: item["to"] for item in (query.get("redirects") or [])}
        pages_by_title = {
            page.get("title"): page
            for page in (query.get("pages") or {}).values()
            if isinstance(page, dict) and page.get("title")
        }

        for cid, wiki_url, raw_title in group:
            resolved = norm_map.get(raw_title, raw_title)
            for _ in range(5):
                if resolved in redir_map:
                    resolved = redir_map[resolved]
                else:
                    break
            page = pages_by_title.get(resolved) or {}
            out: dict[str, Any] = {
                "url": wiki_url,
                "title": page.get("title") or resolved,
                "description": page.get("description") or "",
                "extract": (page.get("extract") or "").strip(),
            }
            if page.get("title"):
                out["canonical_url"] = (
                    "https://en.wikipedia.org/wiki/"
                    + urllib.parse.quote(str(page["title"]).replace(" ", "_"), safe="")
                )
            langlinks = page.get("langlinks") or []
            if langlinks and isinstance(langlinks[0], dict) and langlinks[0].get("*"):
                pt_title = langlinks[0]["*"]
                out["pt_wikipedia_title"] = pt_title
                out["pt_wikipedia_url"] = (
                    "https://pt.wikipedia.org/wiki/"
                    + urllib.parse.quote(pt_title.replace(" ", "_"), safe="")
                )
            results[cid] = out

        if delay_s > 0:
            time.sleep(delay_s)

    return results


def fetch_wikidata_batch(iso3_codes: list[str], *, batch_size: int = 30) -> dict[str, dict[str, Any]]:
    if not iso3_codes:
        return {}

    result: dict[str, dict[str, Any]] = {
        code: {"highest_points": [], "mottos": [], "inceptions": [], "unesco": {}}
        for code in iso3_codes
    }

    def run_sparql(query: str) -> list[dict[str, Any]]:
        url = f"{WIKIDATA_SPARQL_URL}?{urllib.parse.urlencode({'format': 'json', 'query': query})}"
        payload = http_get_json(url, accept="application/sparql-results+json", timeout=45)
        return (payload.get("results") or {}).get("bindings") or []

    for group in chunked(iso3_codes, batch_size):
        values = " ".join(f'"{code}"' for code in group)
        base_query = f"""
        SELECT ?iso3 ?item ?highestLabel ?highestElev ?inception WHERE {{
          VALUES ?iso3 {{ {values} }}
          ?item wdt:P298 ?iso3 .
          OPTIONAL {{
            ?item wdt:P610 ?highest .
            OPTIONAL {{ ?highest wdt:P2044 ?highestElev . }}
          }}
          OPTIONAL {{ ?item wdt:P571 ?inception . }}
          SERVICE wikibase:label {{ bd:serviceParam wikibase:language "en,pt,es". }}
        }}
        """
        unesco_query = f"""
        SELECT ?iso3 (COUNT(DISTINCT ?site) AS ?siteCount) (GROUP_CONCAT(DISTINCT ?siteLabel; separator=" | ") AS ?sampleSites) WHERE {{
          VALUES ?iso3 {{ {values} }}
          ?item wdt:P298 ?iso3 .
          ?site wdt:P17 ?item ;
                wdt:P1435 wd:Q9259 .
          ?site rdfs:label ?siteLabel .
          FILTER(LANG(?siteLabel) = "en")
        }}
        GROUP BY ?iso3
        """

        try:
            for row in run_sparql(base_query):
                code = (row.get("iso3") or {}).get("value")
                if code not in result:
                    continue
                entry = result[code]
                item_uri = (row.get("item") or {}).get("value")
                if item_uri and not entry.get("wikidata_url"):
                    qid = item_uri.rsplit("/", 1)[-1]
                    entry["qid"] = qid
                    entry["wikidata_url"] = f"https://www.wikidata.org/wiki/{qid}"
                if row.get("highestLabel"):
                    hp = {
                        "name": row["highestLabel"]["value"],
                        "elevation_m": (row.get("highestElev") or {}).get("value"),
                    }
                    if hp not in entry["highest_points"]:
                        entry["highest_points"].append(hp)
                if row.get("inception"):
                    inc = row["inception"]["value"][:10]
                    if inc not in entry["inceptions"]:
                        entry["inceptions"].append(inc)
        except (urllib.error.URLError, TimeoutError, json.JSONDecodeError) as exc:
            for code in group:
                result[code]["base_query_error"] = str(exc)

        time.sleep(0.6)

        try:
            for row in run_sparql(unesco_query):
                code = (row.get("iso3") or {}).get("value")
                if code not in result:
                    continue
                count = int((row.get("siteCount") or {}).get("value") or 0)
                sites_raw = (row.get("sampleSites") or {}).get("value") or ""
                sites = [s.strip() for s in sites_raw.split(" | ") if s.strip()][:8]
                result[code]["unesco"] = {"count": count, "sample_sites": sites}
        except (urllib.error.URLError, TimeoutError, json.JSONDecodeError) as exc:
            for code in group:
                result[code]["unesco_query_error"] = str(exc)

        time.sleep(0.6)

    return result


def compute_continental_context(all_countries: list[dict[str, Any]]) -> dict[str, dict[str, Any]]:
    by_continent: dict[str, list[dict[str, Any]]] = {}
    for country in all_countries:
        cont = str((country.get("geography") or {}).get("continent") or "")
        by_continent.setdefault(cont, []).append(country)

    context_by_id: dict[str, dict[str, Any]] = {}
    for cont, items in by_continent.items():
        by_area = sorted(
            items,
            key=lambda c: float(((c.get("geography") or {}).get("area") or {}).get("km2") or 0),
            reverse=True,
        )
        by_pop = sorted(items, key=lambda c: int(c.get("population") or 0), reverse=True)
        area_rank = {c["id"]: idx + 1 for idx, c in enumerate(by_area)}
        pop_rank = {c["id"]: idx + 1 for idx, c in enumerate(by_pop)}

        lang_counts: dict[str, list[str]] = {}
        for c in items:
            for lang in c.get("languages") or []:
                lname = str(lang.get("name") or "").strip()
                if lname:
                    lang_counts.setdefault(lname, []).append(c["id"])

        for c in items:
            cid = c["id"]
            unique_langs = [lname for lname, cids in lang_counts.items() if cids == [cid]]
            context_by_id[cid] = {
                "continent": cont,
                "continent_total_entities": len(items),
                "area_rank_in_continent": area_rank[cid],
                "population_rank_in_continent": pop_rank[cid],
                "unique_official_languages_in_continent": sorted(unique_langs),
            }
    return context_by_id


def summarize_catalog_entry(country: dict[str, Any], continental: dict[str, Any]) -> dict[str, Any]:
    geo = country.get("geography") or {}
    name = country.get("name") or {}
    translations = name.get("translations") or {}
    memberships = [k for k, v in (country.get("memberships") or {}).items() if v]
    return {
        "id": country["id"],
        "names": {
            "en-US": name.get("common"),
            "pt-BR": (translations.get("por") or {}).get("common") or name.get("common"),
            "es-ES": (translations.get("spa") or {}).get("common") or name.get("common"),
            "official": name.get("official"),
            "alternates": name.get("alternates") or [],
        },
        "classification": country.get("classification") or {},
        "geography": {
            "continent": geo.get("continent"),
            "subregion": geo.get("subregion"),
            "area_km2": (geo.get("area") or {}).get("km2"),
            "landlocked": geo.get("landlocked"),
            "borders": geo.get("borders") or [],
            "parent": geo.get("parent"),
        },
        "capital": (country.get("capital") or {}).get("name"),
        "population": country.get("population"),
        "languages": [lang.get("name") for lang in (country.get("languages") or []) if lang.get("name")],
        "currencies": [curr.get("code") for curr in (country.get("currencies") or []) if curr.get("code")],
        "government_type": country.get("government_type"),
        "memberships": sorted(memberships),
        "timezones": country.get("timezones") or [],
        "driving_side": (country.get("cars") or {}).get("driving_side"),
        "flag_description": (country.get("flag") or {}).get("description") or "",
        "continental_context": continental,
    }


def collect_dossiers(
    countries_path: Path,
    *,
    continent: str | None = None,
    ids: list[str] | None = None,
    skip_network: bool = False,
    delay_s: float = 0.4,
) -> list[dict[str, Any]]:
    all_countries = load_iso3_countries(countries_path)
    continental_ctx = compute_continental_context(all_countries)
    selected = filter_countries(all_countries, continent=continent, ids=ids)
    selected_ids = [c["id"] for c in selected]

    print(f"Collecting {len(selected)} dossiers...", file=sys.stderr)
    wikidata_by_id = {} if skip_network else fetch_wikidata_batch(selected_ids)
    url_by_id = {c["id"]: (c.get("links") or {}).get("wikipedia") for c in selected}
    wiki_by_id = (
        {cid: {"url": url} for cid, url in url_by_id.items()}
        if skip_network
        else fetch_wikipedia_batch(url_by_id, delay_s=delay_s)
    )

    dossiers: list[dict[str, Any]] = []
    for country in selected:
        cid = country["id"]
        dossiers.append(
            {
                "catalog": summarize_catalog_entry(country, continental_ctx.get(cid, {})),
                "wikidata": wikidata_by_id.get(cid, {}),
                "wikipedia": wiki_by_id.get(cid, {}),
            }
        )
    return dossiers


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Collect offline Wikidata + Wikipedia research dossiers for curated country facts."
    )
    parser.add_argument("--countries", type=Path, default=DEFAULT_COUNTRIES_PATH)
    parser.add_argument("--continent", type=str, default=None, help="Filter by continent (e.g. 'South America')")
    parser.add_argument("--ids", type=str, default=None, help="Comma-separated ISO-3 IDs (e.g. 'BRA,ARG')")
    parser.add_argument("--output", type=Path, default=None, help="Output dossier JSON file path")
    parser.add_argument("--delay", type=float, default=0.4, help="Delay between Wikipedia batch requests in seconds")
    parser.add_argument("--skip-network", action="store_true", help="Build dossiers from countries.json only")
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    args = parse_args(argv)
    id_list = [x.strip() for x in args.ids.split(",")] if args.ids else None
    dossiers = collect_dossiers(
        args.countries,
        continent=args.continent,
        ids=id_list,
        skip_network=args.skip_network,
        delay_s=args.delay,
    )
    if args.output:
        output_path = args.output
    else:
        name = slugify(args.continent) if args.continent else ("selection" if id_list else "all")
        output_path = DEFAULT_OUTPUT_DIR / f"{name}.json"
    output_path.parent.mkdir(parents=True, exist_ok=True)
    output_path.write_text(json.dumps(dossiers, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"Saved {len(dossiers)} dossiers to {output_path}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
