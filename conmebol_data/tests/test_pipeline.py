from contextlib import redirect_stderr, redirect_stdout
from copy import deepcopy
from io import StringIO
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from src.inspect import build_report, main as inspect_main
from src.main import main, save_json
from src.parser import DataError, parse_file, parse_score, parse_stage
from src.transform import CLUBS_FILE, build_dataset, dataset_hash, load_clubs
from src.validate import validate_dataset


class PipelineTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        self.raw = self.root / 'raw'
        self.raw.mkdir()

    def source(self, body, year=2025, code='copal', teams=2, count=None, folder=None):
        directory = folder or self.raw
        directory.mkdir(parents=True, exist_ok=True)
        name = 'Libertadores' if code == 'copal' else 'Sudamericana'
        if count is None:
            count = sum(' v ' in line for line in body.splitlines())
        path = directory / f'{year}_{code}.txt'
        path.write_text(f'= Copa {name} {year}\n# Teams {teams}\n# Matches {count}\n' + body, encoding='utf-8')
        return path

    def basic(self, result='2-1 (1-0)'):
        return self.source(f'▪ Group A\n Tue Apr 1 2025\n 19:00 Flamengo RJ (BRA) v River Plate (ARG) {result}\n')

    def dataset(self, start=2025, end=2025):
        data = build_dataset(self.raw, start, end)
        validate_dataset(data)
        return data

    def test_all_score_notations_keep_periods_separate(self):
        cases = [
            ('2-1 (2-0)', (2, 1), (2, 0), (2, 1), None, None),
            ('0-0', (0, 0), None, (0, 0), None, None),
            ('4-5 pen. (0-0)', (0, 0), None, (0, 0), None, (4, 5)),
            ('5-4 pen. (1-2, 1-0)', (1, 2), (1, 0), (1, 2), None, (5, 4)),
            ('3-1 a.e.t. (1-1, 0-1)', (3, 1), (0, 1), (1, 1), (3, 1), None),
            ('4-5 pen. 2-1 a.e.t. (2-1, 0-1)', (2, 1), (0, 1), (2, 1), (2, 1), (4, 5)),
            ('10-9 pen. 0-0 a.e.t. (0-0)', (0, 0), None, (0, 0), (0, 0), (10, 9)),
        ]
        for text, *expected in cases:
            with self.subTest(text=text):
                status, score = parse_score(text)
                self.assertEqual(status, 'finished')
                for field, value in zip(('full_time', 'half_time', 'regulation_time', 'after_extra_time', 'penalties'), expected):
                    self.assertEqual(score[field], None if value is None else dict(zip(('home', 'away'), value)))

    def test_unknown_or_inconsistent_scores_fail(self):
        for value in ('1-1 [suspended]', '2-2 pen. (0-0)', '1-0 (2-0)',
                      '1-1 a.e.t. (2-1, 0-0)', '1-0 [cancelled]', '[awarded]',
                      '1-0 penalty', '3-2 pen.', '0-0 a.e.t.', '1-0 (0-0) trailing'):
            with self.subTest(value=value), self.assertRaises(DataError):
                parse_score(value)

    def test_statuses_and_empty_scores(self):
        for text, status in [('', 'pending'), ('[postponed]', 'postponed'),
                             ('[cancelled]', 'cancelled'), ('[canceled]', 'cancelled')]:
            actual, score = parse_score(text)
            self.assertEqual(actual, status)
            self.assertTrue(all(value is None for value in score.values()))
        self.assertEqual(parse_score('3-0 [awarded]')[0], 'awarded')

    def test_stage_variants_are_explicit(self):
        for label, key, kind in [('Gruppe 1', 'group-1', 'group'), ('Gruppe G', 'group-g', 'group'),
                                 ('Group A', 'group-a', 'group'), ('Group, Matchday 2', 'group', 'group'),
                                 ('Round 1', 'round-1', 'knockout'), ('Qualifying, Round 3', 'round-3', 'knockout'),
                                 ('Preliminary round', 'preliminary', 'knockout'), ('Playoffs', 'playoffs', 'knockout'),
                                 ('Playoffs, Matchday 1', 'playoffs', 'knockout'),
                                 ('Finals, Round of 16', 'round-of-16', 'knockout'),
                                 ('Finals, Quarterfinals', 'quarterfinals', 'knockout'),
                                 ('Semifinals', 'semifinals', 'knockout'), ('Final', 'final', 'knockout')]:
            with self.subTest(label=label):
                stage = parse_stage(label)
                self.assertEqual((stage['key'], stage['kind']), (key, kind))
        for label in ('Unknown phase', 'Matchday 39', 'Group Z'):
            with self.assertRaises(DataError):
                parse_stage(label)

    def test_plain_match_preserves_identity_and_proof(self):
        path = self.basic()
        data = self.dataset()
        match = data['matches'][0]
        self.assertEqual(match['winner_club_id'], 'flamengo-rj')
        self.assertTrue(match['counts_as_win'])
        self.assertEqual(match['source']['file'], path.name)
        self.assertEqual(match['source']['line'], 6)
        self.assertIn('2-1 (1-0)', match['source']['text'])
        self.assertEqual(data['metadata']['victory_rule'], 'finished_match_score_including_extra_time_excluding_shootout')
        self.assertEqual(data['metadata']['sources'][0]['sha256'].__len__(), 64)

    def test_both_teams_can_win_in_two_legs(self):
        self.source('''▪ Quarterfinals
 Tue Sep 16 2025
 Flamengo RJ (BRA) v River Plate (ARG) 2-0
 Tue Sep 23
 River Plate (ARG) v Flamengo RJ (BRA) 3-0
''')
        matches = self.dataset()['matches']
        self.assertEqual({m['winner_club_id'] for m in matches}, {'flamengo-rj', 'river-plate-arg'})
        self.assertTrue(all(m['counts_as_win'] for m in matches))

    def test_shootout_winner_is_not_match_winner(self):
        self.source('''▪ Round of 16
 Tue Aug 12 2025
 Corinthians SP (BRA) v RB Bragantino (BRA) 5-4 pen. (1-2, 1-0)
''')
        match = self.dataset()['matches'][0]
        self.assertEqual(match['winner_club_id'], 'bragantino-sp')
        self.assertEqual(match['penalty_winner_club_id'], 'corinthians-sp')
        self.assertTrue(match['counts_as_win'])

    def test_draw_followed_by_shootout_is_not_a_win(self):
        self.source('''▪ Final
 Sat Nov 22 2025
 Flamengo RJ (BRA) v River Plate (ARG) 5-4 pen. (1-1, 0-0)
''')
        match = self.dataset()['matches'][0]
        self.assertIsNone(match['winner_club_id'])
        self.assertEqual(match['penalty_winner_club_id'], 'flamengo-rj')
        self.assertFalse(match['counts_as_win'])

    def test_extra_time_win_counts_using_cumulative_score(self):
        self.source('''▪ Final
 Sat Nov 22 2025
 Flamengo RJ (BRA) v River Plate (ARG) 2-1 a.e.t. (1-1, 1-0)
''')
        match = self.dataset()['matches'][0]
        self.assertEqual(match['score']['full_time'], {'home': 2, 'away': 1})
        self.assertEqual(match['score']['regulation_time'], {'home': 1, 'away': 1})
        self.assertTrue(match['counts_as_win'])

    def test_suspicious_source_is_preserved_and_excluded(self):
        self.source('''▪ Round of 16
 Tue Aug 12 2025
 Cruzeiro (BRA) v Boca Juniors (ARG) 5-4 pen. 5-4 a.e.t. (2-1, 2-1)
''')
        data = self.dataset()
        match = data['matches'][0]
        self.assertEqual(match['score']['after_extra_time'], {'home': 5, 'away': 4})
        self.assertTrue(match['quality_issues'])
        self.assertFalse(match['counts_as_win'])
        self.assertEqual(data['seasons'][0]['coverage'], 'partial')
        self.assertEqual(len(build_report(data)['review']), 1)

    def test_group_penalties_are_flagged_for_review(self):
        self.basic('5-4 pen. (1-1, 0-0)')
        data = self.dataset()
        self.assertTrue(data['matches'][0]['quality_issues'])

    def test_administrative_result_is_preserved_but_not_a_win(self):
        self.basic('3-0 [awarded]')
        match = self.dataset()['matches'][0]
        self.assertEqual(match['status'], 'awarded')
        self.assertEqual(match['winner_club_id'], 'flamengo-rj')
        self.assertFalse(match['counts_as_win'])

    def test_cancelled_final_does_not_invent_champion(self):
        self.source('''▪ Final
 Thu Dec 1 2016
 Atlético Nacional (COL) v Chapecoense (BRA) [cancelled]
 Thu Dec 8
 Chapecoense (BRA) v Atlético Nacional (COL) [cancelled]
''', year=2016, code='copas')
        data = self.dataset(2016, 2016)
        self.assertTrue(all(m['winner_club_id'] is None and not m['counts_as_win'] for m in data['matches']))
        self.assertFalse(any('champion' in m or 'qualified_club_id' in m for m in data['matches']))

    def test_placeholders_are_pending_matches_not_clubs(self):
        self.source('''▪ Finals, Quarterfinals
 Tue Sep 8 2026
 N.N. v N.N.
 Tue Sep 15
 N.N. v N.N.
▪ Finals, Final
 Sat Nov 28
 Flamengo RJ (BRA) v N.N.
''', year=2026, teams=1)
        data = self.dataset(2026, 2026)
        self.assertEqual(len(data['clubs']), 1)
        self.assertEqual(len(data['matches']), 3)
        self.assertEqual(len({m['id'] for m in data['matches']}), 3)
        self.assertTrue(all(m['away_club_id'] is None and m['away_placeholder'] == 'N.N.' for m in data['matches']))
        self.assertEqual(data['seasons'][0]['coverage'], 'partial')

    def test_unresolved_teams_cannot_have_a_score(self):
        path = self.source('▪ Final\n Sat Nov 22 2025\n N.N. v N.N. 1-0\n')
        with self.assertRaisesRegex(DataError, 'participante desconhecido'):
            parse_file(path)

    def test_stage_is_part_of_identity(self):
        self.source('''▪ Group A
 Tue Apr 1 2025
 Flamengo RJ (BRA) v River Plate (ARG) 1-0
▪ Round of 16
 Tue Aug 12
 Flamengo RJ (BRA) v River Plate (ARG) 0-1
''')
        matches = self.dataset()['matches']
        self.assertNotEqual(matches[0]['id'], matches[1]['id'])

    def test_matchday_does_not_hide_a_duplicate_pair(self):
        self.source('''▪ Group, Matchday 1
 Tue Apr 1 2025
 Flamengo RJ (BRA) v River Plate (ARG) 1-0
▪ Group, Matchday 2
 Tue Apr 8
 Flamengo RJ (BRA) v River Plate (ARG) 1-0
''')
        with self.assertRaisesRegex(DataError, 'partida duplicada'):
            self.dataset()

    def test_match_id_survives_score_and_date_changes(self):
        path = self.basic('')
        first = self.dataset()
        path.write_text(path.read_text(encoding='utf-8').replace('Tue Apr 1', 'Wed Apr 2').replace('River Plate (ARG) ', 'River Plate (ARG) 2-0'), encoding='utf-8')
        second = self.dataset()
        self.assertEqual(first['matches'][0]['id'], second['matches'][0]['id'])
        self.assertNotEqual(first['metadata']['dataset_version'], second['metadata']['dataset_version'])

    def test_country_scopes_aliases_and_renames(self):
        self.source('''▪ Round 1
 Tue Feb 3 2026
 Nacional (URU) v Club Nacional (PAR) 1-0
 Real Garcilaso (PER) v Inti Gas (PER) 0-1
 Club Alianza Lima (PER) v CS Cristal (PER) 0-0
''', year=2026, teams=6)
        ids = {c['id'] for c in self.dataset(2026, 2026)['clubs']}
        self.assertEqual(ids, {'nacional-uru', 'club-nacional-par', 'cusco-fc-per', 'ayacucho-fc-per', 'alianza-lima-per', 'sporting-cristal-per'})

    def test_brazilian_aliases_keep_existing_ids(self):
        self.source('''▪ Group A
 Tue Apr 1 2025
 CR Flamengo (BRA) v SC Corinthians Paulista (BRA) 1-0
▪ Group B
 Tue Apr 1
 Flamengo RJ (BRA) v Corinthians SP (BRA) 0-1
''')
        self.assertEqual({c['id'] for c in self.dataset()['clubs']}, {'flamengo-rj', 'corinthians-sp'})

    def test_unknown_alias_fails_with_origin(self):
        path = self.source('▪ Final\n Sat Nov 22 2025\n Clube Desconhecido (BRA) v River Plate (ARG) 1-0\n')
        with self.assertRaisesRegex(DataError, path.name + ':6: clube sem alias'):
            self.dataset()

    def test_registry_rejects_ambiguous_country_aliases(self):
        path = self.root / 'clubs.json'
        a = dict(id='a', name='Nacional', country='URU', aliases=['Nacional'])
        b = dict(id='b', name='Nacional', country='URU', aliases=['Nacional'])
        path.write_text(json.dumps([a, b]), encoding='utf-8')
        with self.assertRaisesRegex(DataError, 'ambíguo'):
            load_clubs(path)
        b['country'] = 'PAR'
        path.write_text(json.dumps([a, b]), encoding='utf-8')
        self.assertEqual(len(load_clubs(path)[0]), 2)

    def test_missing_seasons_and_partial_results(self):
        self.basic('')
        data = self.dataset(2012, 2026)
        self.assertEqual(len(data['seasons']), 30)
        missing = next(s for s in data['seasons'] if s['year'] == 2026 and s['competition'] == 'sudamericana')
        self.assertEqual((missing['coverage'], missing['matches'], missing['source_file']), ('missing', 0, None))
        provided = next(s for s in data['seasons'] if s['year'] == 2025 and s['competition'] == 'libertadores')
        self.assertEqual(provided['coverage'], 'partial')

    def test_declared_counts_are_checked_without_dropping_data(self):
        self.source('▪ Group A\n Tue Apr 1 2025\n Flamengo RJ (BRA) v River Plate (ARG) 2-0\n', teams=38, count=138)
        data = self.dataset()
        self.assertEqual(len(data['matches']), 1)
        self.assertEqual(data['seasons'][0]['coverage'], 'partial')
        self.assertEqual(len(data['seasons'][0]['warnings']), 2)

    def test_missing_header_counts_never_claim_complete(self):
        path = self.basic()
        lines = path.read_text(encoding='utf-8').splitlines()
        path.write_text('\n'.join(line for line in lines if not line.startswith('#')), encoding='utf-8')
        self.assertEqual(self.dataset()['seasons'][0]['coverage'], 'partial')

    def test_groups_restart_calendar_but_knockouts_can_cross_year(self):
        path = self.source('''▪ Gruppe 1
 Tue Mar 3 2020
 Flamengo RJ (BRA) v River Plate (ARG) 1-0
 Wed Oct 21
 River Plate (ARG) v Flamengo RJ (BRA) 0-0
▪ Gruppe 2
 Tue Mar 3
 Corinthians SP (BRA) v Santos FC (BRA) 1-0
 Wed Oct 21
 Santos FC (BRA) v Corinthians SP (BRA) 0-0
▪ Semifinals
 Wed Dec 30
 Flamengo RJ (BRA) v Santos FC (BRA) 1-0
 Tue Jan 5
 Santos FC (BRA) v Flamengo RJ (BRA) 0-0
▪ Final
 Sat Jan 30 2021
 Flamengo RJ (BRA) v Corinthians SP (BRA) 2-0
''', year=2020, teams=4)
        matches = parse_file(path)['matches']
        self.assertEqual([m['date'] for m in matches], ['2020-03-03', '2020-10-21', '2020-03-03', '2020-10-21', '2020-12-30', '2021-01-05', '2021-01-30'])
        self.assertEqual({m['season'] for m in matches}, {2020})

    def test_time_inheritance_and_stage_date_requirement(self):
        path = self.source(''':: Group A
 Tue Apr 1 2025
 19:30 Flamengo RJ (BRA) v River Plate (ARG) 1-0
 Boca Juniors (ARG) v Santos FC (BRA) 0-0
 Wed Apr 2
 Santos FC (BRA) v Flamengo RJ (BRA)
''', teams=4)
        self.assertEqual([m['time'] for m in parse_file(path)['matches']], ['19:30', '19:30', None])
        path.write_text(path.read_text(encoding='utf-8') + '▪ Final\n Flamengo RJ (BRA) v River Plate (ARG) 1-0\n', encoding='utf-8')
        with self.assertRaisesRegex(DataError, 'sem fase/data'):
            parse_file(path)

    def test_invalid_names_titles_dates_times_and_unknown_lines_fail(self):
        path = self.basic()
        good = path.read_text(encoding='utf-8')
        for bad in (good.replace('Libertadores 2025', 'Sudamericana 2025'),
                    good.replace('Apr 1', 'Feb 31'), good.replace('19:00', '25:00'),
                    good.replace('Group A', 'Unknown'), good + 'unexpected text\n',
                    good.replace('Flamengo RJ (BRA)', 'Flamengo RJ'),
                    good.replace('Flamengo RJ (BRA)', 'River Plate (ARG)')):
            path.write_text(bad, encoding='utf-8')
            with self.subTest(bad=bad), self.assertRaises(DataError):
                self.dataset()
        other = self.raw / '2025_br2.txt'
        other.write_text(good, encoding='utf-8')
        with self.assertRaisesRegex(DataError, 'nome esperado'):
            parse_file(other)

    def test_duplicate_season_in_subdirectories_fails(self):
        path = self.basic()
        duplicate = self.raw / 'nested' / path.name
        duplicate.parent.mkdir()
        duplicate.write_bytes(path.read_bytes())
        with self.assertRaisesRegex(DataError, 'arquivo duplicado'):
            self.dataset()

    def test_build_is_deterministic(self):
        self.basic()
        first = self.dataset()
        self.assertEqual(first, self.dataset())
        self.assertEqual(first['metadata']['dataset_version'], dataset_hash(first))

    def test_validator_rejects_tampered_catalogs(self):
        self.basic()
        good = self.dataset()
        mutations = [
            lambda d: d['matches'].append(deepcopy(d['matches'][0])),
            lambda d: d['matches'][0].update(winner_club_id='river-plate-arg'),
            lambda d: d['matches'][0].update(penalty_winner_club_id='flamengo-rj'),
            lambda d: d['matches'][0].update(counts_as_win=False),
            lambda d: d['matches'][0]['score']['full_time'].update(home=True),
            lambda d: d['matches'][0].update(status='pending'),
            lambda d: d['matches'][0].update(home_club_id='unknown'),
            lambda d: d['matches'][0]['source'].update(file='2024_copal.txt'),
            lambda d: d['seasons'][0].update(matches=99),
            lambda d: d['seasons'].pop(),
            lambda d: d['metadata'].update(dataset_version='invalid'),
        ]
        for mutation in mutations:
            data = deepcopy(good)
            mutation(data)
            with self.subTest(mutation=mutation), self.assertRaises(DataError):
                validate_dataset(data)

    def test_atomic_save_failure_preserves_existing_output(self):
        output = self.root / 'output.json'
        output.write_text('original', encoding='utf-8')
        with patch('src.main.os.replace', side_effect=OSError('injected')):
            with self.assertRaises(OSError):
                save_json(output, {'value': 1})
        self.assertEqual(output.read_text(encoding='utf-8'), 'original')
        self.assertEqual(list(self.root.glob('.*.tmp')), [])

    def test_cli_success_and_inspect(self):
        self.basic()
        output = self.root / 'conmebol.json'
        with patch('sys.argv', ['conmebol-data', '--input', str(self.raw), '--output', str(output)]), redirect_stdout(StringIO()):
            main()
        self.assertTrue(output.exists())
        with patch('sys.argv', ['inspect', str(output)]), redirect_stdout(StringIO()) as stdout:
            inspect_main()
        report = json.loads(stdout.getvalue())
        self.assertEqual((report['clubs'], report['matches']), (2, 1))
        self.assertEqual(len(report['seasons']), 30)

    def test_cli_failure_preserves_previous_output(self):
        self.source('▪ Final\n Sat Nov 22 2025\n Unknown (BRA) v River Plate (ARG) 1-0\n')
        output = self.root / 'conmebol.json'
        output.write_text('original', encoding='utf-8')
        with patch('sys.argv', ['conmebol-data', '--input', str(self.raw), '--output', str(output)]), redirect_stderr(StringIO()), self.assertRaises(SystemExit) as error:
            main()
        self.assertEqual(error.exception.code, 1)
        self.assertEqual(output.read_text(encoding='utf-8'), 'original')

    def test_cli_output_guards(self):
        for output in (self.root / 'output.txt', CLUBS_FILE):
            with patch('sys.argv', ['conmebol-data', '--input', str(self.raw), '--output', str(output)]), redirect_stderr(StringIO()), self.assertRaises(SystemExit):
                main()

    def test_empty_directory_and_invalid_ranges_fail(self):
        with self.assertRaises(DataError):
            build_dataset(self.raw)
        self.basic()
        for start, end in ((2011, 2025), (2025, 2024), (2025, 2101)):
            with self.subTest(start=start, end=end), self.assertRaises(DataError):
                build_dataset(self.raw, start, end)

    def test_weekday_mismatch_fails_and_future_year_succeeds(self):
        bad = self.source('▪ Group A\n Wed Apr 1 2025\n Flamengo RJ (BRA) v River Plate (ARG) 1-0\n')
        with self.assertRaisesRegex(DataError, 'dia da semana incompatível'):
            parse_file(bad)
        bad.unlink()
        self.source('▪ Group A\n Thu Apr 1 2027\n Flamengo RJ (BRA) v River Plate (ARG) 1-0\n', year=2027)
        future = self.dataset(2027, 2027)
        self.assertEqual(future['matches'][0]['season'], 2027)

    def test_full_local_catalog_when_requested(self):
        directory = os.environ.get('TEST_CONMEBOL_RAW_DIR')
        if not directory:
            self.skipTest('set TEST_CONMEBOL_RAW_DIR for the optional full-source test')
        data = build_dataset(Path(directory))
        validate_dataset(data)
        report = build_report(data)
        self.assertGreater(report['clubs'], 100)
        self.assertGreater(report['matches'], 1000)
        self.assertEqual(len(report['seasons']), 30)


if __name__ == '__main__':
    unittest.main()
