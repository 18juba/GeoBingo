"""Validação final das referências e resultados do documento consolidado."""

from .parser import DataError


def validate_dataset(dataset: dict) -> None:
    clubs = {club['id'] for club in dataset['clubs']}
    identities = set()
    for match in dataset['matches']:
        identity = match['id']
        if identity in identities:
            raise DataError(f'ID de partida duplicado: {identity}')
        identities.add(identity)
        home, away = match['home_club_id'], match['away_club_id']
        if home not in clubs or away not in clubs or home == away:
            raise DataError(f'Referências de clubes inválidas: {identity}')
        final = match['score']['full_time']
        if match['status'] in ('finished', 'awarded'):
            if final is None or any(type(final.get(side)) is not int or final[side] < 0 for side in ('home', 'away')):
                raise DataError(f'Placar final inválido: {identity}')
            winner = None if final['home'] == final['away'] else (home if final['home'] > final['away'] else away)
            if match['winner_club_id'] != winner:
                raise DataError(f'Vencedor inconsistente: {identity}')
        elif match['status'] not in ('pending', 'postponed', 'cancelled') or final is not None or match['winner_club_id'] is not None:
            raise DataError(f'Status/placar inconsistente: {identity}')
