"""Identidade dos clubes e construção determinística do catálogo consolidado."""

from __future__ import annotations

from collections import Counter
from pathlib import Path
import hashlib
import json
import re
import unicodedata

from .parser import DataError, parse_file

CLUBS_FILE = Path(__file__).with_name('clubs.json')


def name_key(value: str) -> str:
    # Preserve accents and punctuation: identities require an explicit mapping.
    return ' '.join(unicodedata.normalize('NFC', value).split()).casefold()


def load_clubs(path: Path) -> tuple[dict, dict]:
    clubs = json.loads(path.read_text(encoding='utf-8'))
    by_id, by_alias = {}, {}
    for club in clubs:
        identity = club['id']
        if not re.fullmatch(r'[a-z0-9]+(?:-[a-z0-9]+)*', identity) or identity in by_id:
            raise DataError(f"Cadastro de clubes: ID inválido ou duplicado: {identity}")
        if not club['name'].strip() or not club['aliases']:
            raise DataError(f"Cadastro de clubes: nome/aliases ausentes: {identity}")
        by_id[identity] = club
        for alias in [club['name'], *club['aliases']]:
            key = name_key(alias)
            if key in by_alias and by_alias[key] != identity:
                raise DataError(f"Cadastro de clubes: alias ambíguo: {alias}")
            by_alias[key] = identity
    return by_id, by_alias


def build_dataset(raw_dir: Path, start_year: int = 2018, end_year: int = 2026,
                  clubs_file: Path = CLUBS_FILE) -> dict:
    if not 2018 <= start_year <= end_year <= 2100:
        raise DataError('O intervalo deve estar entre 2018 e 2100, com início <= fim')
    if not raw_dir.is_dir():
        raise DataError(f'Diretório de entrada não encontrado: {raw_dir}')
    files = sorted(raw_dir.rglob('*.txt'))
    if not files:
        raise DataError(f'Nenhum arquivo TXT encontrado em {raw_dir}')
    clubs, aliases = load_clubs(clubs_file)
    matches, sources, seasons = [], [], {}
    seen, observed = set(), set()
    for path in files:
        parsed = parse_file(path)
        year, division = parsed['year'], parsed['division']
        if not start_year <= year <= end_year:
            continue
        season_key = (year, division)
        if season_key in seasons:
            raise DataError(f'{path.name}: arquivo duplicado para temporada/divisão {season_key}')
        season_matches = []
        for item in parsed['matches']:
            for side in ('home', 'away'):
                original_name = item.pop(f'{side}_name')
                identity = aliases.get(name_key(original_name))
                if identity is None:
                    raise DataError(f"{path.name}:{item['source']['line']}: clube sem alias cadastrado: {original_name}")
                item[f'{side}_club_id'] = identity
                observed.add(identity)
            home, away = item['home_club_id'], item['away_club_id']
            if home == away:
                raise DataError(f"{path.name}:{item['source']['line']}: clube joga contra si mesmo")
            # Stable across a change of date, score, status or source line.
            identity = f'br-{division.lower()}-{year}:{home}:{away}'
            if identity in seen:
                raise DataError(f"{path.name}:{item['source']['line']}: confronto mandante/visitante duplicado: {identity}")
            seen.add(identity)
            item['id'] = identity
            full_time = item['score']['full_time']
            item['winner_club_id'] = None
            if full_time and full_time['home'] != full_time['away']:
                item['winner_club_id'] = home if full_time['home'] > full_time['away'] else away
            matches.append(item)
            season_matches.append(item)
        sources.append(parsed['source'])
        seasons[season_key] = summarize_season(year, division, season_matches, parsed['source'])
    if not matches:
        raise DataError('Nenhuma partida encontrada no intervalo selecionado')
    coverage = [seasons.get((year, division), {
        'year': year, 'division': division, 'coverage': 'missing', 'source_file': None,
        'matches': 0, 'finished': 0, 'awarded': 0, 'pending': 0, 'postponed': 0,
        'cancelled': 0, 'teams': 0, 'schedule_complete': False,
        'results_complete': False, 'warnings': ['Arquivo não fornecido'],
    }) for year in range(start_year, end_year + 1) for division in ('A', 'B')]
    dataset = {
        'metadata': {'schema_version': 1, 'source': 'OpenFootball / south-america',
                     'source_license': 'CC0-1.0', 'start_year': start_year, 'end_year': end_year,
                     'time_basis': 'Horários locais como informados na fonte; sem conversão de fuso',
                     'sources': sorted(sources, key=lambda item: item['file'])},
        'clubs': [clubs[key] for key in sorted(observed)],
        'seasons': coverage,
        'matches': sorted(matches, key=lambda item: item['id']),
    }
    dataset['metadata']['dataset_version'] = dataset_hash(dataset)
    return dataset


def dataset_hash(dataset: dict) -> str:
    body = {**dataset, 'metadata': {k: v for k, v in dataset['metadata'].items() if k != 'dataset_version'}}
    canonical = json.dumps(body, ensure_ascii=False, sort_keys=True, separators=(',', ':'), allow_nan=False)
    return hashlib.sha256(canonical.encode('utf-8')).hexdigest()


def summarize_season(year: int, division: str, matches: list, source: dict) -> dict:
    statuses = Counter(item['status'] for item in matches)
    teams = {item[key] for item in matches for key in ('home_club_id', 'away_club_id')}
    rounds = Counter(item['round'] for item in matches)
    expected_pairs = {(a, b) for a in teams for b in teams if a != b}
    actual_pairs = {(item['home_club_id'], item['away_club_id']) for item in matches}
    round_teams = {}
    for item in matches:
        round_teams.setdefault(item['round'], []).extend((item['home_club_id'], item['away_club_id']))
    schedule_complete = (len(teams) == 20 and len(matches) == 380 and actual_pairs == expected_pairs
                         and set(rounds) == set(range(1, 39)) and all(n == 10 for n in rounds.values())
                         and all(len(set(identities)) == 20 for identities in round_teams.values()))
    results_complete = schedule_complete and statuses['finished'] + statuses['awarded'] == 380
    warnings = []
    if not schedule_complete:
        warnings.append('Tabela incompleta ou inconsistente: esperado 20 clubes, 380 confrontos e 38 rodadas de 10 jogos')
    if not results_complete:
        warnings.append('Resultados ainda incompletos na fonte; não implica que o campeonato esteja em andamento')
    if source['declared_matches'] not in (None, len(matches)):
        warnings.append(f"Cabeçalho declara {source['declared_matches']} partidas; encontradas {len(matches)}")
    if source['declared_teams'] not in (None, len(teams)):
        warnings.append(f"Cabeçalho declara {source['declared_teams']} clubes; encontrados {len(teams)}")
    return {'year': year, 'division': division, 'coverage': 'complete' if results_complete else 'partial',
            'source_file': source['file'], 'matches': len(matches), 'teams': len(teams),
            **{status: statuses[status] for status in ('finished', 'awarded', 'pending', 'postponed', 'cancelled')},
            'schedule_complete': schedule_complete, 'results_complete': results_complete, 'warnings': warnings}
