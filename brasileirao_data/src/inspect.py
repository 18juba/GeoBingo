"""Resumo de cobertura; mantém dados ausentes distintos de zero partidas."""

from collections import Counter
import argparse
import json
from pathlib import Path

from .validate import validate_dataset


def build_report(dataset: dict) -> dict:
    statuses = Counter(match['status'] for match in dataset['matches'])
    return {'schema_version': dataset['metadata']['schema_version'],
            'clubs': len(dataset['clubs']), 'matches': len(dataset['matches']),
            'statuses': dict(sorted(statuses.items())),
            'seasons': dataset['seasons'],
            'cross_year_matches': sum(int(match['date'][:4]) != match['season'] for match in dataset['matches'])}


def main() -> None:
    parser = argparse.ArgumentParser(description='Inspeciona o brasileirao.json já normalizado')
    parser.add_argument('file', type=Path, nargs='?', default=Path(__file__).resolve().parents[1] / 'data/processed/brasileirao.json')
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
