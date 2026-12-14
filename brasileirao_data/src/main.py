"""Ponto de entrada: arquivos locais → JSON validado, gravado atomicamente."""

import argparse
import json
import os
from pathlib import Path
import tempfile

from .inspect import build_report
from .parser import DataError
from .transform import CLUBS_FILE, build_dataset
from .validate import validate_dataset

ROOT = Path(__file__).resolve().parents[1]


def save_json(path: Path, value: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = None
    try:
        with tempfile.NamedTemporaryFile('w', encoding='utf-8', newline='\n',
                                         dir=path.parent, prefix=f'.{path.name}.', suffix='.tmp', delete=False) as file:
            temporary = Path(file.name)
            json.dump(value, file, ensure_ascii=False, indent=2, allow_nan=False)
            file.write('\n')
            file.flush()
            os.fsync(file.fileno())
        os.replace(temporary, path)
    finally:
        if temporary is not None:
            temporary.unlink(missing_ok=True)


def main() -> None:
    parser = argparse.ArgumentParser(description='Normaliza TXT locais das Séries A e B (2018–2026)')
    parser.add_argument('--input', type=Path, default=ROOT / 'data/raw')
    parser.add_argument('--output', type=Path, default=ROOT / 'data/processed/brasileirao.json')
    parser.add_argument('--clubs', type=Path, default=CLUBS_FILE)
    parser.add_argument('--start-year', type=int, default=2018)
    parser.add_argument('--end-year', type=int, default=2026)
    args = parser.parse_args()
    try:
        if args.output.suffix.lower() != '.json':
            raise DataError('A saída deve ter extensão .json')
        if args.output.resolve() in (args.clubs.resolve(), CLUBS_FILE.resolve()):
            raise DataError('A saída não pode sobrescrever o cadastro de clubes')
        dataset = build_dataset(args.input, args.start_year, args.end_year, args.clubs)
        validate_dataset(dataset)
        save_json(args.output, dataset)
    except (OSError, DataError, json.JSONDecodeError, KeyError, TypeError) as exc:
        parser.exit(1, f'Erro: {exc}\n')
    report = build_report(dataset)
    print(f"Normalização concluída: {report['clubs']} clubes, {report['matches']} partidas")
    for season in report['seasons']:
        print(f"{season['year']} Série {season['division']}: {season['coverage']} — "
              f"{season['matches']} registros, {season['finished']} concluídos, "
              f"{season['awarded']} administrativos, {season['pending']} pendentes, {season['postponed']} adiados")
        for warning in season['warnings']:
            print(f'  Aviso: {warning}')
    print(f'Saída: {args.output}')


if __name__ == '__main__':
    main()
