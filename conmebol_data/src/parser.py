"""Parser estrito das variantes Football.TXT observadas entre 2012 e 2026."""

from __future__ import annotations

from datetime import date, time
import hashlib
from pathlib import Path
import re


class DataError(ValueError):
    """Entrada que precisa de revisão; nunca é descartada silenciosamente."""


COMPETITIONS = {'copal': ('libertadores', 'Copa Libertadores'),
                'copas': ('sudamericana', 'Copa Sudamericana')}
MONTHS = dict(zip('Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec'.split(), range(1, 13)))
WEEKDAYS = dict(zip('Mon Tue Wed Thu Fri Sat Sun'.split(), range(7)))
FILENAME = re.compile(r'(?P<year>\d{4})_(?P<code>copal|copas)\.txt')
DATE = re.compile(r'(Mon|Tue|Wed|Thu|Fri|Sat|Sun) ([A-Z][a-z]{2}) (\d{1,2})(?: (\d{4}))?')
TEAM = re.compile(r'(?P<name>.+?)\s+\((?P<country>[A-Z]{3})\)')
RIGHT = re.compile(r'(?P<team>.+?\([A-Z]{3}\)|N\.N\.)(?:\s+(?P<score>.*))?')
PAIR = r'\d+-\d+'
PLAIN = re.compile(rf'(?P<final>{PAIR})(?:\s+\((?P<half>{PAIR})\))?')
EXTRA = re.compile(rf'(?P<final>{PAIR})\s+a\.e\.t\.\s+\((?P<regular>{PAIR})(?:,\s*(?P<half>{PAIR}))?\)')
PENALTIES = re.compile(rf'(?P<pen>{PAIR})\s+pen\.\s+(?:(?P<extra>{PAIR})\s+a\.e\.t\.\s+)?\((?P<regular>{PAIR})(?:,\s*(?P<half>{PAIR}))?\)')


def pair(value: str | None) -> dict | None:
    if value is None:
        return None
    home, away = map(int, value.split('-'))
    return {'home': home, 'away': away}


def parse_score(text: str) -> tuple[str, dict]:
    note = None
    annotation = re.search(r'\s*\[([^\]]+)\]$', text)
    if annotation:
        note = annotation[1]
        text = text[:annotation.start()].strip()
    if note not in (None, 'awarded', 'postponed', 'cancelled', 'canceled'):
        raise DataError(f'anotação ainda não suportada: {note}')
    score = dict(full_time=None, half_time=None, regulation_time=None,
                 after_extra_time=None, penalties=None)
    if text:
        if match := PENALTIES.fullmatch(text):
            score.update(regulation_time=pair(match['regular']),
                         half_time=pair(match['half']),
                         after_extra_time=pair(match['extra']),
                         penalties=pair(match['pen']))
            score['full_time'] = score['after_extra_time'] or score['regulation_time']
        elif match := EXTRA.fullmatch(text):
            score.update(full_time=pair(match['final']), after_extra_time=pair(match['final']),
                         regulation_time=pair(match['regular']), half_time=pair(match['half']))
        elif match := PLAIN.fullmatch(text):
            score.update(full_time=pair(match['final']), regulation_time=pair(match['final']),
                         half_time=pair(match['half']))
        else:
            raise DataError(f'placar ainda não suportado: {text}')
    if note == 'awarded' and (score['full_time'] is None or score['penalties'] or score['after_extra_time']):
        raise DataError('resultado administrativo exige placar simples')
    if note in ('postponed', 'cancelled', 'canceled') and text:
        raise DataError('partida adiada/cancelada não pode ter placar')
    status = {'canceled': 'cancelled'}.get(note, note) or ('finished' if text else 'pending')
    if score['penalties'] and score['penalties']['home'] == score['penalties']['away']:
        raise DataError('disputa de pênaltis empatada')
    for before, after in ((score['half_time'], score['regulation_time']),
                          (score['regulation_time'], score['full_time'])):
        if before and after and any(before[side] > after[side] for side in ('home', 'away')):
            raise DataError('placares de períodos inconsistentes')
    return status, score


def parse_stage(label: str) -> dict:
    result = dict(key='', kind='knockout', label=label, group=None, round=None, matchday=None)
    if match := re.fullmatch(r'(?:Group|Gruppe) ([A-H1-8])', label):
        result.update(key='group-' + match[1].lower(), kind='group', group=match[1])
    elif match := re.fullmatch(r'Group, Matchday ([1-6])', label):
        result.update(key='group', kind='group', matchday=int(match[1]))
    elif match := re.fullmatch(r'(?:Qualifying, )?Round ([1-3])', label):
        result.update(key='round-' + match[1], round=int(match[1]))
    elif label == 'Preliminary round':
        result['key'] = 'preliminary'
    elif re.fullmatch(r'Playoffs(?:, Matchday [12])?', label):
        result['key'] = 'playoffs'
        if ', Matchday ' in label:
            result['matchday'] = int(label[-1])
    else:
        phases = {'Round of 16': 'round-of-16', 'Quarterfinals': 'quarterfinals',
                  'Semifinals': 'semifinals', 'Final': 'final'}
        result['key'] = phases.get(label.removeprefix('Finals, '), '')
    if not result['key']:
        raise DataError(f'fase ainda não suportada: {label}')
    return result


def parse_team(value: str) -> tuple[str, str | None]:
    if value == 'N.N.':
        return value, None
    match = TEAM.fullmatch(value)
    if not match:
        raise DataError(f'clube sem identificação de país: {value}')
    return match['name'].strip(), match['country']


def parse_file(path: Path) -> dict:
    identity = FILENAME.fullmatch(path.name)
    if not identity:
        raise DataError(f'{path.name}: nome esperado AAAA_copal.txt ou AAAA_copas.txt')
    year = int(identity['year'])
    if not 2012 <= year <= 2100:
        raise DataError(f'{path.name}: ano fora do intervalo 2012–2100')
    competition, title = COMPETITIONS[identity['code']]
    raw = path.read_bytes()
    try:
        lines = raw.decode('utf-8-sig').splitlines()
    except UnicodeDecodeError as exc:
        raise DataError(f'{path.name}: arquivo precisa estar em UTF-8') from exc
    stage = None
    current_date = None
    current_time = None
    date_ready = False
    title_seen = False
    matches, declarations = [], {}
    for number, original in enumerate(lines, 1):
        line = original.strip()
        if not line:
            continue
        location = f'{path.name}:{number}'
        try:
            if line.startswith('#'):
                if declaration := re.fullmatch(r'#\s*(Teams|Matches)\s+(\d+)', line):
                    key, value = declaration[1].lower(), int(declaration[2])
                    if key in declarations and declarations[key] != value:
                        raise DataError('cabeçalhos de contagem contraditórios')
                    declarations[key] = value
                continue
            if line.startswith('='):
                if title_seen or line != f'= {title} {year}':
                    raise DataError('título incompatível com o nome do arquivo')
                title_seen = True
                continue
            if not title_seen:
                raise DataError('título da competição ausente')
            if line.startswith(('▪', '::')):
                next_stage = parse_stage(line.lstrip('▪: ').strip())
                # Group blocks restart at the beginning of their own schedule;
                # October -> March here is not a new calendar year.
                if next_stage['kind'] == 'group' and (stage is None or stage['key'] != next_stage['key']):
                    current_date = None
                stage = next_stage
                # Never inherit a kickoff time across a new section.
                current_time = None
                date_ready = False
                continue
            if match := DATE.fullmatch(line):
                weekday = WEEKDAYS[match[1]]
                month = MONTHS.get(match[2])
                if month is None:
                    raise DataError('mês desconhecido')
                actual_year = int(match[4]) if match[4] else (current_date.year if current_date else year)
                if not match[4] and current_date and current_date.month >= 10 and month <= 3:
                    actual_year += 1
                current_date = date(actual_year, month, int(match[3]))
                if current_date.year not in (year, year + 1):
                    raise DataError('data incompatível com a edição')
                if current_date.weekday() != weekday:
                    raise DataError('dia da semana incompatível com a data')
                current_time = None
                date_ready = True
                continue
            if stage is None or current_date is None or not date_ready:
                raise DataError('partida sem fase/data')
            clock = re.match(r'(?P<time>\d{1,2}:\d{2})\s+', line)
            if clock:
                current_time = time.fromisoformat(clock['time'].zfill(5)).isoformat(timespec='minutes')
                line = line[clock.end():]
            sides = re.split(r'\s+v\s+', line)
            if len(sides) != 2 or not (right := RIGHT.fullmatch(sides[1])):
                raise DataError(f'linha de partida não reconhecida: {line}')
            home, home_country = parse_team(sides[0].strip())
            away, away_country = parse_team(right['team'].strip())
            status, score = parse_score((right['score'] or '').strip())
            if (home_country is None or away_country is None) and status not in ('pending', 'postponed', 'cancelled'):
                raise DataError('partida com placar e participante desconhecido')
            matches.append(dict(season=year, competition=competition, stage=dict(stage),
                                date=current_date.isoformat(), time=current_time,
                                home_name=home, home_country=home_country,
                                away_name=away, away_country=away_country,
                                status=status, score=score,
                                source=dict(file=path.name, line=number, text=original)))
        except (DataError, ValueError) as exc:
            raise DataError(f'{location}: {exc}') from exc
    if not title_seen or not matches:
        raise DataError(f'{path.name}: arquivo sem título ou partidas')
    return dict(year=year, competition=competition, matches=matches,
                source=dict(file=path.name, sha256=hashlib.sha256(raw).hexdigest(),
                            url=f'https://github.com/openfootball/south-america/blob/master/copa-libertadores/{path.name}',
                            declared_teams=declarations.get('teams'), declared_matches=declarations.get('matches')))
