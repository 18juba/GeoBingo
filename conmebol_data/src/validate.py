"""Valida referências, períodos, regra de vitória e cobertura antes de publicar."""

from datetime import date, time
import re

from .parser import DataError, parse_stage
from .transform import (COMPETITIONS, COUNTRIES, SCORE_FIELDS, dataset_hash,
                        quality_issues, summarize_season, winner)


def validate_dataset(dataset: dict) -> None:
    meta = dataset['metadata']
    if (meta['schema_version'] != 1 or not 2012 <= meta['start_year'] <= meta['end_year'] <= 2026
            or meta['victory_rule'] != 'finished_match_score_including_extra_time_excluding_shootout'
            or meta['administrative_results_count_as_win'] is not False):
        raise DataError('Metadata ou regra de vitória inválidos')
    if not dataset['matches'] or not dataset['clubs']:
        raise DataError('Catálogo sem clubes ou partidas')
    clubs = {}
    for club in dataset['clubs']:
        identity = club['id']
        if (identity in clubs or not re.fullmatch(r'[a-z0-9]+(?:-[a-z0-9]+)*', identity)
                or club['country'] not in COUNTRIES or not club['name'].strip() or not club['aliases']):
            raise DataError(f'Clube inválido/duplicado: {identity}')
        clubs[identity] = club
    sources = {}
    for source in meta['sources']:
        filename = source['file']
        if filename in sources or not re.fullmatch(r'\d{4}_copa[ls]\.txt', filename) or not re.fullmatch(r'[0-9a-f]{64}', source['sha256']):
            raise DataError(f'Origem inválida/duplicada: {filename}')
        sources[filename] = source
    seen, observed, grouped = set(), set(), {}
    for match in dataset['matches']:
        identity = match['id']
        if identity in seen:
            raise DataError(f'ID de partida duplicado: {identity}')
        seen.add(identity)
        year, competition = match['season'], match['competition']
        if competition not in COMPETITIONS or not meta['start_year'] <= year <= meta['end_year']:
            raise DataError(f'Competição/edição inválida: {identity}')
        stage = parse_stage(match['stage']['label'])
        if stage != match['stage']:
            raise DataError(f'Fase inconsistente: {identity}')
        calendar = date.fromisoformat(match['date'])
        if calendar.year not in (year, year + 1):
            raise DataError(f'Data incompatível com a edição: {identity}')
        if match['time'] is not None:
            time.fromisoformat(match['time'])
        home, away = match['home_club_id'], match['away_club_id']
        for side in ('home', 'away'):
            club = match[side + '_club_id']
            if club is None:
                if match[side + '_placeholder'] != 'N.N.' or match['status'] not in ('pending', 'postponed', 'cancelled'):
                    raise DataError(f'Participante desconhecido inválido: {identity}')
            elif club not in clubs or match[side + '_placeholder'] is not None:
                raise DataError(f'Referência de clube inválida: {identity}')
            else:
                observed.add(club)
        if home is not None and home == away:
            raise DataError(f'Clube joga contra si mesmo: {identity}')
        prefix = f'conmebol-{competition}-{year}:{stage["key"]}'
        if home is not None and away is not None:
            expected = f'{prefix}:{home}:{away}'
            if identity != expected:
                raise DataError(f'ID inconsistente: {identity}')
        elif not re.fullmatch(re.escape(prefix) + r':unresolved-\d{3,}', identity):
            raise DataError(f'ID provisório inválido: {identity}')
        score = match['score']
        if set(score) != set(SCORE_FIELDS):
            raise DataError(f'Campos do placar inválidos: {identity}')
        for value in score.values():
            if value is not None and (set(value) != {'home', 'away'} or
                    any(type(value[side]) is not int or value[side] < 0 for side in ('home', 'away'))):
                raise DataError(f'Placar inválido: {identity}')
        status = match['status']
        final, regular, extra, half, penalties = (score[key] for key in
                                                 ('full_time', 'regulation_time', 'after_extra_time', 'half_time', 'penalties'))
        if status in ('finished', 'awarded'):
            if final is None or regular is None or final != (extra or regular):
                raise DataError(f'Placar final obrigatório/inconsistente: {identity}')
            if status == 'awarded' and (extra or penalties):
                raise DataError(f'Resultado administrativo inconsistente: {identity}')
        elif status not in ('pending', 'postponed', 'cancelled') or any(value is not None for value in score.values()):
            raise DataError(f'Status/placar inconsistente: {identity}')
        for before, after in ((half, regular), (regular, final)):
            if before and after and any(before[side] > after[side] for side in ('home', 'away')):
                raise DataError(f'Períodos inconsistentes: {identity}')
        if penalties and penalties['home'] == penalties['away']:
            raise DataError(f'Pênaltis empatados: {identity}')
        if match['winner_club_id'] != winner(final, home, away) or match['penalty_winner_club_id'] != winner(penalties, home, away):
            raise DataError(f'Vencedor inconsistente: {identity}')
        issues = quality_issues(match)
        eligible = status == 'finished' and match['winner_club_id'] is not None and not issues
        if match['quality_issues'] != issues or type(match['counts_as_win']) is not bool or match['counts_as_win'] != eligible:
            raise DataError(f'Regra de vitória/revisão inconsistente: {identity}')
        source = match['source']
        suffix = 'copal' if competition == 'libertadores' else 'copas'
        if (source['file'] != f'{year}_{suffix}.txt' or source['file'] not in sources
                or type(source['line']) is not int or source['line'] < 1 or not source['text'].strip()):
            raise DataError(f'Origem da partida inválida: {identity}')
        grouped.setdefault((year, competition), []).append(match)
    if observed != set(clubs):
        raise DataError('Cadastro contém clubes sem partidas ou faltando referências')
    expected_keys = {(year, competition) for year in range(meta['start_year'], meta['end_year'] + 1)
                     for competition in COMPETITIONS}
    actual_keys = set()
    for season in dataset['seasons']:
        key = (season['year'], season['competition'])
        if key in actual_keys or key not in expected_keys:
            raise DataError('Cobertura duplicada/fora do intervalo')
        actual_keys.add(key)
        source = sources.get(season['source_file'])
        if source is None and season['source_file'] is not None:
            raise DataError('Cobertura referencia arquivo inexistente')
        expected = summarize_season(*key, grouped.get(key, []), source)
        if expected != season:
            raise DataError(f'Cobertura/contagens inconsistentes: {key}')
    if actual_keys != expected_keys:
        raise DataError('Cobertura deve incluir cada ano/competição, inclusive ausentes')
    if set(sources) != {s['source_file'] for s in dataset['seasons'] if s['source_file'] is not None}:
        raise DataError('Arquivo de origem sem temporada correspondente')
    if meta['dataset_version'] != dataset_hash(dataset):
        raise DataError('Hash do catálogo inconsistente')
