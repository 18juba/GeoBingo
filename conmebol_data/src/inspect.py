"""Resumo público da cobertura e das pendências de revisão do catálogo."""

import argparse
from collections import Counter
import json
from pathlib import Path

from .validate import validate_dataset


def build_report(dataset: dict) -> dict:
    return dict(schema_version=dataset['metadata']['schema_version'],
                dataset_version=dataset['metadata']['dataset_version'],
                clubs=len(dataset['clubs']), matches=len(dataset['matches']),
                statuses=dict(sorted(Counter(m['status'] for m in dataset['matches']).items())),
                eligible_wins=sum(m['counts_as_win'] for m in dataset['matches']),
                shootouts=sum(m['score']['penalties'] is not None for m in dataset['matches']),
                cross_year_matches=sum(int(m['date'][:4]) != m['season'] for m in dataset['matches']),
                review=[dict(id=m['id'], source=m['source'], issues=m['quality_issues'])
                        for m in dataset['matches'] if m['quality_issues']],
                seasons=dataset['seasons'])


def main() -> None:
    parser = argparse.ArgumentParser(description='Valida e inspeciona o conmebol.json normalizado')
    parser.add_argument('file', type=Path, nargs='?', default=Path(__file__).resolve().parents[1] / 'data/processed/conmebol.json')
    args = parser.parse_args()
    try:
        dataset = json.loads(args.file.read_text(encoding='utf-8'))
        validate_dataset(dataset)
        report = build_report(dataset)
    except (OSError, ValueError, KeyError, TypeError) as exc:
        parser.exit(1, f'Erro ao inspecionar: {exc}\n')
    print(json.dumps(report, ensure_ascii=False, indent=2))


if __name__ == '__main__':
    main()
