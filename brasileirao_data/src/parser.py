"""Leitor estrito do subconjunto Football.TXT usado no Brasileirão 2018–2026."""

from __future__ import annotations

from datetime import date, time
from pathlib import Path
import hashlib
import re


class DataError(ValueError):
    """Dados que precisam de revisão antes de publicar o JSON."""


MONTHS = dict(zip("Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec".split(), range(1, 13)))
WEEKDAYS = dict(zip("Mon Tue Wed Thu Fri Sat Sun".split(), range(7)))
FILENAME = re.compile(r"(?P<year>\d{4})_br(?P<division>[12])\.txt")
TITLE = re.compile(r"=\s*Brasileiro Série (?P<division>[AB]) (?P<year>\d{4})\s*")
ROUND = re.compile(r"(?:▪|::)\s*Matchday\s+(\d+)\s*")
DATE = re.compile(r"(Mon|Tue|Wed|Thu|Fri|Sat|Sun)\s+([A-Z][a-z]{2})\s+(\d{1,2})(?:\s+(\d{4}))?\s*")
SUSPICIOUS_TEAM_FRAGMENT = re.compile(r"(?:\d+-\d+|[\[\(\)\]])")
MATCH = re.compile(
    r"\s*(?:(?P<time>\d{1,2}:\d{2})\s+)?(?P<home>.+?)\s+v\s+(?P<away>.+?)"
    r"(?:\s+(?P<h>\d+)-(?P<a>\d+)(?:\s+\((?P<hh>\d+)-(?P<ha>\d+)\))?)?"
    r"(?:\s+\[(?P<note>[^\]]+)\])?\s*"
)


def parse_file(path: Path) -> dict:
    identity = FILENAME.fullmatch(path.name)
    if not identity:
        raise DataError(f"{path.name}: nome esperado AAAA_br1.txt ou AAAA_br2.txt")
    year = int(identity['year'])
    division = 'A' if identity['division'] == '1' else 'B'
    raw = path.read_bytes()
    try:
        lines = raw.decode('utf-8-sig').splitlines()
    except UnicodeDecodeError as exc:
        raise DataError(f"{path.name}: arquivo precisa estar em UTF-8") from exc
    title_seen = False
    round_number = None
    current_date = None
    current_time = None
    date_ready = False
    matches = []
    declarations = {}
    for number, raw_line in enumerate(lines, 1):
        line = raw_line.strip()
        location = f"{path.name}:{number}"
        if not line:
            continue
        if line.startswith('#'):
            declaration = re.fullmatch(r"#\s*(Teams|Matches)\s+(\d+)", line)
            if declaration:
                key, value = declaration[1].lower(), int(declaration[2])
                if key in declarations and declarations[key] != value:
                    raise DataError(f"{location}: cabeçalhos de contagem contraditórios")
                declarations[key] = value
            continue
        if line.startswith('='):
            title = TITLE.fullmatch(line)
            if title_seen or not title or int(title['year']) != year or title['division'] != division:
                raise DataError(f"{location}: título incompatível com o nome do arquivo")
            title_seen = True
            continue
        if not title_seen:
            raise DataError(f"{location}: título da competição ausente")
        round_match = ROUND.fullmatch(line)
        if round_match:
            round_number = int(round_match[1])
            if not 1 <= round_number <= 38:
                raise DataError(f"{location}: rodada fora do intervalo 1–38")
            current_time = None
            date_ready = False
            continue
        date_match = DATE.fullmatch(line)
        if date_match:
            weekday = WEEKDAYS[date_match[1]]
            month = MONTHS.get(date_match[2])
            if month is None:
                raise DataError(f"{location}: mês desconhecido")
            actual_year = int(date_match[4]) if date_match[4] else (current_date.year if current_date else year)
            # The 2020 season continued in 2021. Season and calendar date differ.
            if not date_match[4] and current_date and current_date.month >= 10 and month <= 3:
                actual_year += 1
            try:
                current_date = date(actual_year, month, int(date_match[3]))
            except ValueError as exc:
                raise DataError(f"{location}: data inválida") from exc
            if current_date.year not in (year, year + 1):
                raise DataError(f"{location}: data incompatível com a temporada")
            if current_date.weekday() != weekday:
                raise DataError(f"{location}: dia da semana incompatível com a data")
            current_time = None
            date_ready = True
            continue
        match = MATCH.fullmatch(raw_line)
        if not match or round_number is None or current_date is None or not date_ready:
            raise DataError(f"{location}: linha não reconhecida ou partida sem rodada/data: {line}")
        home_name = match['home'].strip()
        away_name = match['away'].strip()
        if SUSPICIOUS_TEAM_FRAGMENT.search(home_name) or SUSPICIOUS_TEAM_FRAGMENT.search(away_name):
            raise DataError(f"{location}: placar ou anotação malformada na linha: {line}")
        if match['time']:
            try:
                current_time = time.fromisoformat(match['time'].zfill(5)).isoformat(timespec='minutes')
            except ValueError as exc:
                raise DataError(f"{location}: horário inválido") from exc
        note = match['note']
        if note not in (None, 'awarded', 'postponed', 'cancelled', 'canceled'):
            raise DataError(f"{location}: anotação ainda não suportada: {note}")
        score = {'home': int(match['h']), 'away': int(match['a'])} if match['h'] is not None else None
        half = {'home': int(match['hh']), 'away': int(match['ha'])} if match['hh'] is not None else None
        if half and (half['home'] > score['home'] or half['away'] > score['away']):
            raise DataError(f"{location}: placar do intervalo superior ao final")
        if note == 'awarded' and score is None:
            raise DataError(f"{location}: resultado administrativo sem placar")
        if note in ('postponed', 'cancelled', 'canceled') and score is not None:
            raise DataError(f"{location}: status sem jogo concluído possui placar")
        status = {'awarded': 'awarded', 'postponed': 'postponed', 'cancelled': 'cancelled', 'canceled': 'cancelled'}.get(note)
        status = status or ('finished' if score is not None else 'pending')
        matches.append({
            'season': year, 'division': division, 'round': round_number,
            'date': current_date.isoformat(), 'time': current_time,
            'home_name': home_name, 'away_name': away_name,
            'status': status, 'score': {'full_time': score, 'half_time': half},
            'source': {'file': path.name, 'line': number, 'text': raw_line},
        })
    if not title_seen or not matches:
        raise DataError(f"{path.name}: arquivo sem título ou partidas")
    return {
        'year': year, 'division': division, 'matches': matches,
        'source': {'file': path.name, 'sha256': hashlib.sha256(raw).hexdigest(),
                   'url': f'https://github.com/openfootball/south-america/blob/master/brazil/{path.name}',
                   'declared_teams': declarations.get('teams'), 'declared_matches': declarations.get('matches')},
    }
