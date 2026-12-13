from pathlib import Path
import json

from .client import RestCountriesClient
from .transform import transform_countries


ROOT_DIR = Path(__file__).resolve().parent.parent

RAW_DIR = ROOT_DIR / "data" / "raw"
PROCESSED_DIR = ROOT_DIR / "data" / "processed"

RAW_FILE = RAW_DIR / "countries.json"
PROCESSED_FILE = PROCESSED_DIR / "countries.json"


def save_json(
    path: Path,
    data: object,
) -> None:
    path.parent.mkdir(
        parents=True,
        exist_ok=True,
    )

    with path.open(
        "w",
        encoding="utf-8",
    ) as file:
        json.dump(
            data,
            file,
            ensure_ascii=False,
            indent=2,
        )


def main() -> None:
    print("Iniciando pipeline...")

    client = RestCountriesClient()

    # --------------------------------------------------------------
    # 1. Download
    # --------------------------------------------------------------

    print("Baixando países da REST Countries...")

    countries = client.get_countries()

    print(
        f"Países recebidos: {len(countries)}"
    )

    # --------------------------------------------------------------
    # 2. Dataset cru
    # --------------------------------------------------------------

    print(
        f"Salvando dataset bruto em:\n"
        f"{RAW_FILE}"
    )

    save_json(
        RAW_FILE,
        countries,
    )

    # --------------------------------------------------------------
    # 3. Transformação
    # --------------------------------------------------------------

    print("Normalizando dados...")

    processed_countries = transform_countries(
        countries
    )

    print(
        f"Países processados: "
        f"{len(processed_countries)}"
    )

    # --------------------------------------------------------------
    # 4. Dataset processado
    # --------------------------------------------------------------

    print(
        f"Salvando dataset processado em:\n"
        f"{PROCESSED_FILE}"
    )

    save_json(
        PROCESSED_FILE,
        processed_countries,
    )

    print()
    print("Pipeline concluído com sucesso.")


if __name__ == "__main__":
    main()