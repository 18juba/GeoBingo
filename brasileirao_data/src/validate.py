"""Validação final das referências e resultados do documento consolidado."""

from datetime import date, time
import re

from .parser import DataError
from .transform import dataset_hash, summarize_season


def _valid_score(score: dict | None) -> bool:
    return (
        isinstance(score, dict)
        and set(score) == {'home', 'away'}
        and all(type(score[side]) is int and score[side] >= 0 for side in ('home', 'away'))
    )


def validate_dataset(dataset: dict) -> None:
    meta = dataset['metadata']
    if (
        meta['schema_version'] != 1
        or type(meta['start_year']) is not int
        or type(meta['end_year']) is not int
        or not 2018 <= meta['start_year'] <= meta['end_year'] <= 2100
    ):
        raise DataError('Metadata inválido ou intervalo de anos fora do limite')
    if not dataset['clubs'] or not dataset['matches']:
        raise DataError('Catálogo sem clubes ou partidas')

    clubs = set()
    for club in dataset['clubs']:
        identity = club['id']
        if (
            identity in clubs
            or not re.fullmatch(r'[a-z0-9]+(?:-[a-z0-9]+)*', identity)
            or not club['name'].strip()
            or not club['aliases']
        ):
            raise DataError(f'Clube inválido/duplicado: {identity}')
        clubs.add(identity)

    sources = {}
    for source in meta['sources']:
        filename = source['file']
        if (
            filename in sources
            or not re.fullmatch(r'\d{4}_br[12]\.txt', filename)
            or not re.fullmatch(r'[0-9a-f]{64}', source['sha256'])
        ):
            raise DataError(f'Origem inválida/duplicada: {filename}')
        sources[filename] = source

    identities = set()
    observed_clubs = set()
    grouped = {}
    for match in dataset['matches']:
        identity = match['id']
        if identity in identities:
            raise DataError(f'ID de partida duplicado: {identity}')
        identities.add(identity)
        season, division, round_number = match['season'], match['division'], match['round']
        if (
            type(season) is not int
            or not meta['start_year'] <= season <= meta['end_year']
            or division not in ('A', 'B')
            or type(round_number) is not int
            or not 1 <= round_number <= 38
        ):
            raise DataError(f'Temporada/divisão/rodada inválida: {identity}')
        try:
            calendar = date.fromisoformat(match['date'])
        except (TypeError, ValueError) as exc:
            raise DataError(f'Data inválida: {identity}') from exc
        if calendar.year not in (season, season + 1):
            raise DataError(f'Data incompatível com a temporada: {identity}')
        if match['time'] is not None:
            try:
                time.fromisoformat(match['time'])
            except (TypeError, ValueError) as exc:
                raise DataError(f'Horário inválido: {identity}') from exc
        home, away = match['home_club_id'], match['away_club_id']
        if home not in clubs or away not in clubs or home == away:
            raise DataError(f'Referências de clubes inválidas: {identity}')
        expected_id = f'br-{division.lower()}-{season}:{home}:{away}'
        if identity != expected_id:
            raise DataError(f'ID de partida inconsistente: {identity}')
        observed_clubs.update((home, away))

        score = match['score']
        if not isinstance(score, dict) or set(score) != {'full_time', 'half_time'}:
            raise DataError(f'Campos do placar inválidos: {identity}')
        final, half = score['full_time'], score['half_time']
        if match['status'] in ('finished', 'awarded'):
            if not _valid_score(final):
                raise DataError(f'Placar final inválido: {identity}')
            if half is not None:
                if not _valid_score(half):
                    raise DataError(f'Placar de intervalo inválido: {identity}')
                if half['home'] > final['home'] or half['away'] > final['away']:
                    raise DataError(f'Placar do intervalo superior ao final: {identity}')
            winner = None if final['home'] == final['away'] else (home if final['home'] > final['away'] else away)
            if match['winner_club_id'] != winner:
                raise DataError(f'Vencedor inconsistente: {identity}')
        elif (
            match['status'] not in ('pending', 'postponed', 'cancelled')
            or final is not None
            or half is not None
            or match['winner_club_id'] is not None
        ):
            raise DataError(f'Status/placar inconsistente: {identity}')
        grouped.setdefault((season, division), []).append(match)

    if observed_clubs != clubs:
        raise DataError('Cadastro contém clubes sem partidas ou faltando referências')

    expected_keys = {
        (year, division)
        for year in range(meta['start_year'], meta['end_year'] + 1)
        for division in ('A', 'B')
    }
    actual_keys = set()
    for season_summary in dataset['seasons']:
        key = (season_summary['year'], season_summary['division'])
        if key in actual_keys or key not in expected_keys:
            raise DataError('Cobertura duplicada ou fora do intervalo')
        actual_keys.add(key)
        source_file = season_summary['source_file']
        if source_file is None:
            if season_summary['coverage'] != 'missing' or grouped.get(key):
                raise DataError(f'Cobertura ausente inconsistente: {key}')
        else:
            source = sources.get(source_file)
            if source is None:
                raise DataError(f'Cobertura referencia arquivo inexistente: {source_file}')
            expected = summarize_season(*key, grouped.get(key, []), source)
            if expected != season_summary:
                raise DataError(f'Cobertura/contagens inconsistentes: {key}')
    if actual_keys != expected_keys:
        raise DataError('Cobertura deve incluir todas as temporadas e divisões')
    if meta['dataset_version'] != dataset_hash(dataset):
        raise DataError('Hash do catálogo inconsistente')
