from __future__ import annotations

from contextlib import redirect_stdout, redirect_stderr
from copy import deepcopy
from io import StringIO
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from src.inspect import main as inspect_main
from src.main import main, save_json
from src.parser import DataError, parse_file
from src.transform import build_dataset, load_clubs, CLUBS_FILE
from src.validate import validate_dataset


class PipelineTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.root = Path(self.directory.name)
        self.raw = self.root / 'raw'
        self.raw.mkdir()

    def source(self, body, year=2025, division='A', folder=None):
        folder = folder or self.raw
        folder.mkdir(parents=True, exist_ok=True)
        path = folder / f"{year}_br{'1' if division == 'A' else '2'}.txt"
        path.write_text(f'= Brasileiro Série {division} {year}\n# Teams 20\n# Matches 380\n'+body, encoding='utf-8')
        return path

    def test_final_and_half_time_scores_and_winner(self):
        self.source('▪ Matchday 1\n Sat Mar 29 2025\n 18:30 Cruzeiro EC v Mirassol FC 2-1 (2-0)\n')
        dataset = build_dataset(self.raw)
        validate_dataset(dataset)
        match = dataset['matches'][0]
        self.assertEqual(match['score'], {'full_time': {'home': 2, 'away': 1}, 'half_time': {'home': 2, 'away': 0}})
        self.assertEqual(match['winner_club_id'], 'cruzeiro-mg')
        self.assertEqual(match['source']['line'], 6)
        self.assertIn('2-1 (2-0)', match['source']['text'])

    def test_pending_draw_awarded_and_postponed_are_distinct(self):
        self.source('''▪ Matchday 1
 Sat Mar 29 2025
 18:30 Cruzeiro EC v Mirassol FC 0-0
 20:00 Santos FC v SE Palmeiras
 SC Corinthians Paulista v CR Flamengo [postponed]
 EC Bahia v EC Vitória 3-0 [awarded]
 Fluminense FC v São Paulo FC [cancelled]
''')
        dataset = build_dataset(self.raw)
        validate_dataset(dataset)
        by_home = {m['home_club_id']: m for m in dataset['matches']}
        draw = by_home['cruzeiro-mg']
        self.assertEqual(draw['status'], 'finished')
        self.assertIsNone(draw['winner_club_id'])
        self.assertIsNone(draw['score']['half_time'])
        for home, status in [('santos-sp','pending'), ('corinthians-sp','postponed'), ('fluminense-rj','cancelled')]:
            self.assertEqual(by_home[home]['status'], status)
            self.assertIsNone(by_home[home]['score']['full_time'])
            self.assertIsNone(by_home[home]['winner_club_id'])
        self.assertEqual(by_home['bahia-ba']['status'], 'awarded')
        self.assertEqual(by_home['bahia-ba']['winner_club_id'], 'bahia-ba')

    def test_2020_season_continues_in_calendar_year_2021(self):
        path = self.source('''▪ Matchday 1
 Thu Dec 31 2020
 19:00 Flamengo RJ v Palmeiras 1-0
▪ Matchday 2
 Fri Jan 1
 20:00 Santos FC v São Paulo FC 0-0
▪ Matchday 3
 Fri Jan 8
 20:00 Palmeiras v Flamengo RJ 1-1
''', year=2020)
        matches = parse_file(path)['matches']
        self.assertEqual([m['date'] for m in matches], ['2020-12-31','2021-01-01','2021-01-08'])
        self.assertEqual({m['season'] for m in matches}, {2020})

    def test_hours_are_inherited_only_within_the_same_date(self):
        path = self.source(''':: Matchday 1
 Sat Mar 29 2025
 18:30 Cruzeiro EC v Mirassol FC 2-1
 Santos FC v SE Palmeiras 0-0
 Sun Mar 30
 EC Bahia v EC Vitória
''')
        self.assertEqual([m['time'] for m in parse_file(path)['matches']], ['18:30','18:30',None])

    def test_aliases_merge_the_same_club_without_merging_botafogos(self):
        self.source('▪ Matchday 1\n Sun Apr 14 2019\n Botafogo RJ v Botafogo SP 1-0\n', year=2019, division='B')
        self.source('▪ Matchday 1\n Sat Mar 29 2025\n Botafogo FR v Santos FC 2-1\n')
        identities = {club['id'] for club in build_dataset(self.raw)['clubs']}
        self.assertEqual(identities, {'botafogo-rj','botafogo-sp','santos-sp'})

    def test_missing_years_are_reported_without_synthetic_matches(self):
        self.source('▪ Matchday 1\n Wed Jan 28 2026\n Santos FC v SE Palmeiras\n',year=2026)
        dataset = build_dataset(self.raw)
        self.assertEqual(len(dataset['seasons']), 18)
        season_b = next(s for s in dataset['seasons'] if s['year'] == 2026 and s['division'] == 'B')
        self.assertEqual(season_b['coverage'], 'missing')
        self.assertIsNone(season_b['source_file'])
        self.assertEqual(len(dataset['matches']), 1)
        season_a = next(s for s in dataset['seasons'] if s['year'] == 2026 and s['division'] == 'A')
        self.assertEqual(season_a['coverage'], 'partial')

    def test_unknown_club_requires_explicit_alias(self):
        self.source('▪ Matchday 1\n Sat Mar 29 2025\n Clube Desconhecido v Santos FC 1-0\n')
        with self.assertRaisesRegex(DataError, '2025_br1.txt:6: clube sem alias'):
            build_dataset(self.raw)

    def test_malformed_line_is_not_silently_discarded(self):
        path = self.source('▪ Matchday 1\n Sat Mar 29 2025\n formato inesperado\n')
        with self.assertRaisesRegex(DataError, '2025_br1.txt:6: linha não reconhecida'):
            parse_file(path)

    def test_half_time_cannot_exceed_final_score(self):
        path = self.source('▪ Matchday 1\n Sat Mar 29 2025\n Santos FC v SE Palmeiras 1-0 (2-0)\n')
        with self.assertRaisesRegex(DataError, 'intervalo superior'):
            parse_file(path)

    def test_title_must_agree_with_filename(self):
        path = self.source('▪ Matchday 1\n Sat Mar 29 2025\n Santos FC v SE Palmeiras\n')
        path.write_text(path.read_text(encoding='utf-8').replace('Série A 2025','Série B 2025'),encoding='utf-8')
        with self.assertRaisesRegex(DataError, 'título incompatível'):
            parse_file(path)

    def test_same_fixture_cannot_be_duplicated(self):
        self.source('''▪ Matchday 1
 Sat Mar 29 2025
 Santos FC v SE Palmeiras 2-1
▪ Matchday 2
 Sun Mar 30
 Santos FC v SE Palmeiras 2-1
''')
        with self.assertRaisesRegex(DataError, 'confronto mandante/visitante duplicado'):
            build_dataset(self.raw)

    def test_duplicate_season_files_are_rejected(self):
        body = '▪ Matchday 1\n Sat Mar 29 2025\n Santos FC v SE Palmeiras 2-1\n'
        self.source(body)
        self.source(body,folder=self.raw/'another')
        with self.assertRaisesRegex(DataError, 'arquivo duplicado'):
            build_dataset(self.raw)

    def test_empty_input_is_an_error(self):
        with self.assertRaisesRegex(DataError, 'Nenhum arquivo TXT'):
            build_dataset(self.raw)

    def test_deterministic_json_and_ids_survive_score_updates(self):
        path = self.source('▪ Matchday 1\n Sat Mar 29 2025\n Santos FC v SE Palmeiras\n')
        before = build_dataset(self.raw)
        self.assertEqual(before, build_dataset(self.raw))
        path.write_text(path.read_text(encoding='utf-8').replace('Santos FC v SE Palmeiras','Santos FC v SE Palmeiras 2-0'),encoding='utf-8')
        after = build_dataset(self.raw)
        self.assertEqual(before['matches'][0]['id'], after['matches'][0]['id'])
        self.assertNotEqual(before['metadata']['dataset_version'], after['metadata']['dataset_version'])
        self.assertEqual(len(after['matches']), 1)

    def test_cli_failure_does_not_replace_previous_dataset(self):
        output = self.root/'existing.json'
        output.write_text('{"preserve": true}\n',encoding='utf-8')
        self.source('▪ Matchday 1\n Sat Mar 29 2025\n linha inválida\n')
        with patch('sys.argv',['brasileirao-data','--input',str(self.raw),'--output',str(output)]):
            with redirect_stderr(StringIO()), self.assertRaises(SystemExit) as error:
                main()
        self.assertEqual(error.exception.code, 1)
        self.assertEqual(json.loads(output.read_text(encoding='utf-8')), {'preserve':True})

    def test_atomic_write_preserves_previous_file_on_replace_failure(self):
        output = self.root/'existing.json'
        output.write_text('previous',encoding='utf-8')
        with patch('src.main.os.replace',side_effect=OSError('failure')):
            with self.assertRaises(OSError):
                save_json(output, {'new':True})
        self.assertEqual(output.read_text(encoding='utf-8'), 'previous')
        self.assertEqual(list(self.root.glob('*.tmp')), [])

    def test_complete_schedule_is_distinct_from_complete_results(self):
        # Generate a double round robin with 20 real catalog identities.
        clubs, _ = load_clubs(CLUBS_FILE)
        names = [club['aliases'][0] for club in list(clubs.values())[:20]]
        rotation = list(range(20))
        rounds = []
        for _ in range(19):
            rounds.append([(rotation[i],rotation[-i-1]) for i in range(10)])
            rotation = [rotation[0],rotation[-1],*rotation[1:-1]]
        rounds += [[(away,home) for home,away in pairs] for pairs in rounds[:]]
        body = ''
        for number,pairs in enumerate(rounds,1):
            body += f'▪ Matchday {number}\n Sat Mar 29 2025\n'
            body += ''.join(f'{names[home]} v {names[away]} 1-0\n' for home,away in pairs)
        path = self.source(body)
        dataset = build_dataset(self.raw)
        season = next(s for s in dataset['seasons'] if s['year'] == 2025 and s['division'] == 'A')
        self.assertTrue(season['schedule_complete'])
        self.assertTrue(season['results_complete'])
        self.assertEqual(season['coverage'], 'complete')
        path.write_text(path.read_text(encoding='utf-8').replace(' 1-0','',1),encoding='utf-8')
        season = next(s for s in build_dataset(self.raw)['seasons'] if s['year'] == 2025 and s['division'] == 'A')
        self.assertTrue(season['schedule_complete'])
        self.assertFalse(season['results_complete'])

    def test_cli_generates_one_json_and_reports_missing_seasons(self):
        self.source('▪ Matchday 1\n Sat Mar 29 2025\n Santos FC v SE Palmeiras 1-0\n')
        output = self.root/'processed'/'brasileirao.json'
        console = StringIO()
        with patch('sys.argv',['brasileirao-data','--input',str(self.raw),'--output',str(output)]):
            with redirect_stdout(console):
                main()
        self.assertIn('2026 Série B: missing', console.getvalue())
        validate_dataset(json.loads(output.read_text(encoding='utf-8')))
        self.assertEqual(len(list(output.parent.glob('*.json'))),1)

    def test_weekday_mismatch_is_rejected(self):
        path = self.source('▪ Matchday 1\n Sun Mar 29 2025\n Santos FC v SE Palmeiras 1-0\n')
        with self.assertRaisesRegex(DataError, 'dia da semana incompatível'):
            parse_file(path)

    def test_contradictory_headers_are_rejected(self):
        path = self.source('# Teams 18\n▪ Matchday 1\n Sat Mar 29 2025\n Santos FC v SE Palmeiras 1-0\n')
        with self.assertRaisesRegex(DataError, 'cabeçalhos de contagem contraditórios'):
            parse_file(path)

    def test_matchday_requires_its_own_date_and_resets_time(self):
        path = self.source('''▪ Matchday 1
 Sat Mar 29 2025
 18:30 Santos FC v SE Palmeiras 1-0
▪ Matchday 2
 SE Palmeiras v Santos FC 0-0
''')
        with self.assertRaisesRegex(DataError, 'sem rodada/data'):
            parse_file(path)

    def test_malformed_score_fragment_in_team_name_is_rejected(self):
        path = self.source('▪ Matchday 1\n Sat Mar 29 2025\n Santos FC v SE Palmeiras 2-1 (broken)\n')
        with self.assertRaisesRegex(DataError, 'placar ou anotação malformada'):
            parse_file(path)

    def test_validator_and_inspect_reject_tampered_dataset(self):
        self.source('▪ Matchday 1\n Sat Mar 29 2025\n Santos FC v SE Palmeiras 2-1 (1-0)\n')
        good = build_dataset(self.raw, 2025, 2025)
        validate_dataset(good)
        mutations = [
            lambda d: d['matches'][0]['score']['half_time'].update(home=3),
            lambda d: d['matches'][0].update(round=39),
            lambda d: d['matches'][0].update(date='2027-01-01'),
            lambda d: d['seasons'][0].update(matches=99),
            lambda d: d['metadata'].update(dataset_version='0' * 64),
        ]
        for mutation in mutations:
            tampered = deepcopy(good)
            mutation(tampered)
            with self.assertRaises(DataError):
                validate_dataset(tampered)
        bad_file = self.root / 'tampered.json'
        tampered = deepcopy(good)
        tampered['matches'][0]['winner_club_id'] = 'palmeiras-sp'
        bad_file.write_text(json.dumps(tampered), encoding='utf-8')
        with patch('sys.argv', ['inspect', str(bad_file)]), redirect_stderr(StringIO()), self.assertRaises(SystemExit) as err:
            inspect_main()
        self.assertEqual(err.exception.code, 1)

    def test_future_season_year_is_supported(self):
        self.source('▪ Matchday 1\n Sat Apr 10 2027\n Santos FC v SE Palmeiras 1-0\n', year=2027)
        dataset = build_dataset(self.raw, 2027, 2027)
        validate_dataset(dataset)
        self.assertEqual(dataset['matches'][0]['season'], 2027)


class RealSourceTests(unittest.TestCase):
    @unittest.skipUnless(os.getenv('BRASILEIRAO_TXT_DIR'), 'defina BRASILEIRAO_TXT_DIR para validar TXT locais reais')
    def test_real_source_files(self):
        dataset = build_dataset(Path(os.environ['BRASILEIRAO_TXT_DIR']))
        validate_dataset(dataset)
        self.assertTrue(dataset['matches'])
        self.assertTrue(all(m['season'] <= int(m['date'][:4]) <= m['season']+1 for m in dataset['matches']))
        self.assertEqual(len({m['id'] for m in dataset['matches']}),len(dataset['matches']))


if __name__ == '__main__':
    unittest.main()
