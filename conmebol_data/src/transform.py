"""Clubes explícitos, IDs determinísticos e cobertura por competição/edição."""

from __future__ import annotations

from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import unicodedata

from .parser import DataError, parse_file

CLUBS_FILE = Path(__file__).with_name('clubs.json')
COMPETITIONS = ('libertadores', 'sudamericana')
COUNTRIES = {'ARG', 'BOL', 'BRA', 'CHI', 'COL', 'ECU', 'MEX', 'PAR', 'PER', 'URU', 'VEN'}
SCORE_FIELDS = ('full_time', 'half_time', 'regulation_time', 'after_extra_time', 'penalties')


def name_key(value: str) -> str:
    return ' '.join(unicodedata.normalize('NFC', value).split()).casefold()


def load_clubs(path: Path) -> tuple[dict, dict]:
    clubs = json.loads(path.read_text(encoding='utf-8'))
    by_id, by_alias = {}, {}
    for club in clubs:
        identity, country = club['id'], club['country']
        if (not re.fullmatch(r'[a-z0-9]+(?:-[a-z0-9]+)*', identity) or identity in by_id
                or country not in COUNTRIES or not club['name'].strip() or not club['aliases']):
            raise DataError(f'Cadastro de clubes inválido: {identity}')
        by_id[identity] = club
        for alias in [club['name'], *club['aliases']]:
            if not isinstance(alias, str) or not alias.strip():
                raise DataError(f'Alias vazio/inválido: {identity}')
            key = (country, name_key(alias))
            if key in by_alias and by_alias[key] != identity:
                raise DataError(f'Alias ambíguo no país {country}: {alias}')
            by_alias[key] = identity
    return by_id, by_alias


def winner(score: dict | None, home: str | None, away: str | None) -> str | None:
    if score is None or score['home'] == score['away']:
        return None
    return home if score['home'] > score['away'] else away


def quality_issues(item: dict) -> list[str]:
    score = item['score']
    issues = []
    # Some source rows repeat the shootout tally as the extra-time score. Do
    # not repair a source by guessing; retain it for review and exclude wins.
    if (score['penalties'] is not None and score['after_extra_time'] == score['penalties']
            and score['regulation_time'] != score['after_extra_time']):
        issues.append('Prorrogação repete o placar dos pênaltis; confirmar na fonte')
    if item['stage']['kind'] == 'group' and (score['penalties'] or score['after_extra_time']):
        issues.append('Grupo com pênaltis/prorrogação; confirmar fase e placar')
    return issues


def summarize_season(year: int, competition: str, matches: list, source: dict | None) -> dict:
    statuses = Counter(item['status'] for item in matches)
    teams = {item[side + '_club_id'] for item in matches for side in ('home', 'away')
             if item[side + '_club_id'] is not None}
    placeholders = sum(item['home_club_id'] is None or item['away_club_id'] is None for item in matches)
    review = sum(bool(item['quality_issues']) for item in matches)
    warnings = []
    if source is None:
        warnings.append('Arquivo não fornecido')
    else:
        for key, observed in [('matches', len(matches)), ('teams', len(teams))]:
            expected = source['declared_' + key]
            if expected is None:
                warnings.append(f'Cabeçalho sem contagem de {key}; completude não confirmada')
            elif expected != observed:
                warnings.append(f'Cabeçalho declara {expected} {key}; encontrados {observed}')
        if statuses['pending'] or statuses['postponed'] or placeholders:
            warnings.append('Resultados/participantes incompletos na fonte; não indica campeonato em andamento')
        if statuses['awarded']:
            warnings.append('Resultados administrativos preservados e excluídos das vitórias do jogo')
        if statuses['cancelled']:
            warnings.append('Partidas canceladas preservadas; não implicam vitória ou campeão')
        if review:
            warnings.append(f'{review} partidas exigem revisão; excluídas das vitórias do jogo')
    schedule_complete = bool(source and source['declared_matches'] == len(matches)
                             and source['declared_teams'] == len(teams) and not placeholders)
    results_complete = schedule_complete and not (statuses['pending'] or statuses['postponed'] or review)
    return dict(year=year, competition=competition,
                coverage='missing' if source is None else ('complete' if results_complete else 'partial'),
                source_file=source['file'] if source else None,
                matches=len(matches), teams=len(teams), unknown_participant_matches=placeholders,
                review_matches=review,
                **{status: statuses[status] for status in ('finished', 'awarded', 'pending', 'postponed', 'cancelled')},
                schedule_complete=schedule_complete, results_complete=results_complete, warnings=warnings)


def build_dataset(raw_dir: Path, start_year: int = 2012, end_year: int = 2026,
                  clubs_file: Path = CLUBS_FILE) -> dict:
    if not 2012 <= start_year <= end_year <= 2026:
        raise DataError('O intervalo deve estar entre 2012 e 2026, com início <= fim')
    if not raw_dir.is_dir():
        raise DataError(f'Diretório de entrada não encontrado: {raw_dir}')
    files = sorted(raw_dir.rglob('*.txt'))
    if not files:
        raise DataError(f'Nenhum TXT encontrado em {raw_dir}')
    clubs, aliases = load_clubs(clubs_file)
    observed, seen, season_keys = set(), set(), set()
    matches, sources, seasons = [], [], {}
    for path in files:
        parsed = parse_file(path)
        year, competition = parsed['year'], parsed['competition']
        if not start_year <= year <= end_year:
            continue
        key = (year, competition)
        if key in season_keys:
            raise DataError(f'{path.name}: arquivo duplicado para {year}/{competition}')
        season_keys.add(key)
        season_matches = []
        slots = Counter()
        for item in parsed['matches']:
            for side in ('home', 'away'):
                country, name = item.pop(side + '_country'), item.pop(side + '_name')
                identity = aliases.get((country, name_key(name))) if country is not None else None
                if country is not None and identity is None:
                    raise DataError(f"{path.name}:{item['source']['line']}: clube sem alias cadastrado: {name} ({country})")
                item[side + '_club_id'] = identity
                # Keep unresolved labels without inventing club identities.
                item[side + '_placeholder'] = name if country is None else None
                if identity is not None:
                    observed.add(identity)
            home, away = item['home_club_id'], item['away_club_id']
            if home is not None and home == away:
                raise DataError(f"{path.name}:{item['source']['line']}: clube joga contra si mesmo")
            stage = item['stage']['key']
            prefix = f'conmebol-{competition}-{year}:{stage}'
            if home is None or away is None:
                slots[stage] += 1
                identity = f'{prefix}:unresolved-{slots[stage]:03d}'
            else:
                identity = f'{prefix}:{home}:{away}'
            if identity in seen:
                raise DataError(f"{path.name}:{item['source']['line']}: partida duplicada: {identity}")
            seen.add(identity)
            item['id'] = identity
            item['winner_club_id'] = winner(item['score']['full_time'], home, away)
            item['penalty_winner_club_id'] = winner(item['score']['penalties'], home, away)
            item['quality_issues'] = quality_issues(item)
            # No aggregate, qualification or penalty result establishes a match win.
            item['counts_as_win'] = item['status'] == 'finished' and item['winner_club_id'] is not None and not item['quality_issues']
            matches.append(item)
            season_matches.append(item)
        sources.append(parsed['source'])
        seasons[key] = summarize_season(year, competition, season_matches, parsed['source'])
    if not matches:
        raise DataError('Nenhuma partida encontrada no intervalo selecionado')
    coverage = [seasons.get((year, competition)) or summarize_season(year, competition, [], None)
                for year in range(start_year, end_year + 1) for competition in COMPETITIONS]
    dataset = dict(metadata=dict(schema_version=1, source='OpenFootball / south-america',
                                source_license='CC0-1.0', start_year=start_year, end_year=end_year,
                                victory_rule='finished_match_score_including_extra_time_excluding_shootout',
                                administrative_results_count_as_win=False,
                                time_basis='Horários locais como informados na fonte; sem conversão de fuso',
                                sources=sorted(sources, key=lambda s: s['file'])),
                   clubs=[clubs[key] for key in sorted(observed)], seasons=coverage,
                   matches=sorted(matches, key=lambda m: m['id']))
    dataset['metadata']['dataset_version'] = dataset_hash(dataset)
    return dataset


def dataset_hash(dataset: dict) -> str:
    body = {**dataset, 'metadata': {k: v for k, v in dataset['metadata'].items() if k != 'dataset_version'}}
    canonical = json.dumps(body, ensure_ascii=False, sort_keys=True, separators=(',', ':'), allow_nan=False)
    return hashlib.sha256(canonical.encode('utf-8')).hexdigest()
