from __future__ import annotations

from datetime import datetime, timezone
from email.utils import parsedate_to_datetime
import time
from typing import Any

import requests
from requests import Response
from requests.exceptions import RequestException

from .config import load_config


class RestCountriesClient:
    DEFAULT_PAGE_SIZE = 100

    REQUEST_DELAY_SECONDS = 1.0

    MAX_RETRIES = 3

    MAX_RETRY_AFTER_SECONDS = 60.0

    MAX_PAGES = 500

    REQUEST_TIMEOUT_SECONDS = 30

    # Status que fazem sentido para retry.
    RETRYABLE_STATUS_CODES = {
        429,  # Too Many Requests
        500,  # Internal Server Error
        502,  # Bad Gateway
        503,  # Service Unavailable
        504,  # Gateway Timeout
    }

    def __init__(
        self,
        api_key: str | None = None,
        base_url: str | None = None,
    ) -> None:
        if api_key is None or base_url is None:
            loaded_key, loaded_url = load_config()
            api_key = api_key if api_key is not None else loaded_key
            base_url = base_url if base_url is not None else loaded_url

        if not api_key.strip():
            raise RuntimeError("REST_COUNTRIES_API_KEY não foi definida.")
        if not base_url.strip():
            raise RuntimeError("REST_COUNTRIES_BASE_URL não foi definida.")

        self.base_url = base_url.strip()

        self.session = requests.Session()

        self.session.headers.update(
            {
                "Authorization": f"Bearer {api_key.strip()}",
                "Accept": "application/json",
                "User-Agent": "GeoBingo-DataPipeline/1.0",
            }
        )

    def _request(
        self,
        params: dict[str, Any],
    ) -> dict[str, Any]:
        """
        Executa uma requisição com retry e exponential backoff.
        """

        for attempt in range(self.MAX_RETRIES + 1):
            try:
                response = self.session.get(
                    self.base_url,
                    params=params,
                    timeout=self.REQUEST_TIMEOUT_SECONDS,
                )

            except RequestException as exc:
                if attempt >= self.MAX_RETRIES:
                    raise RuntimeError(
                        "Falha de comunicação com a REST Countries API."
                    ) from exc

                delay = 2**attempt

                print(
                    f"Erro de comunicação. "
                    f"Nova tentativa em {delay}s..."
                )

                time.sleep(delay)
                continue

            if response.status_code == 200:
                try:
                    payload = response.json()
                except ValueError as exc:
                    raise RuntimeError(
                        "A API retornou uma resposta que não é um JSON válido."
                    ) from exc

                if not isinstance(payload, dict):
                    raise RuntimeError(
                        "A API retornou um JSON em formato inesperado."
                    )

                return payload

            if response.status_code in self.RETRYABLE_STATUS_CODES:
                if attempt >= self.MAX_RETRIES:
                    self._raise_api_error(response)

                delay = self._retry_delay(response, attempt)

                print(
                    f"HTTP {response.status_code}. "
                    f"Nova tentativa em {delay:.1f}s..."
                )

                time.sleep(delay)
                continue

            self._raise_api_error(response)

        raise RuntimeError(
            "A requisição terminou sem uma resposta válida."
        )

    @classmethod
    def _retry_delay(cls, response: Response, attempt: int) -> float:
        fallback = float(2**attempt)
        header = (response.headers or {}).get("Retry-After")
        if not header:
            return fallback

        raw = str(header).strip()
        try:
            seconds = float(raw)
        except ValueError:
            try:
                target = parsedate_to_datetime(raw)
                if target.tzinfo is None:
                    target = target.replace(tzinfo=timezone.utc)
                seconds = (target - datetime.now(timezone.utc)).total_seconds()
            except (TypeError, ValueError, OverflowError):
                return fallback

        if seconds <= 0:
            return fallback
        return min(seconds, cls.MAX_RETRY_AFTER_SECONDS)

    @staticmethod
    def _raise_api_error(response: Response) -> None:
        message = (
            f"REST Countries API retornou HTTP "
            f"{response.status_code}."
        )

        try:
            payload = response.json()

            if isinstance(payload, dict):
                errors = payload.get("errors")

                if isinstance(errors, list) and errors:
                    first_error = errors[0]

                    if isinstance(first_error, dict):
                        api_message = first_error.get("message")

                        if api_message:
                            message += f" {api_message}"

        except ValueError:
            pass

        raise RuntimeError(message)

    def get_countries(
        self,
        page_size: int = DEFAULT_PAGE_SIZE,
    ) -> list[dict[str, Any]]:
        if not 1 <= page_size <= self.DEFAULT_PAGE_SIZE:
            raise ValueError(
                "page_size deve estar entre 1 e 100 "
                "para o plano gratuito."
            )

        countries: list[dict[str, Any]] = []

        offset = 0
        total: int | None = None
        page_number = 1

        while True:
            print(
                f"Baixando página {page_number} "
                f"(offset={offset}, limit={page_size})..."
            )

            payload = self._request(
                params={
                    "limit": page_size,
                    "offset": offset,
                }
            )

            try:
                data = payload["data"]
                page_countries = data["objects"]
                meta = data["meta"]
            except (KeyError, TypeError) as exc:
                raise RuntimeError(
                    "Resposta da API não possui a estrutura "
                    "data.objects/data.meta esperada."
                ) from exc

            if not isinstance(page_countries, list):
                raise RuntimeError(
                    "data.objects não é uma lista."
                )

            if not isinstance(meta, dict):
                raise RuntimeError(
                    "data.meta não é um objeto."
                )

            if total is None:
                total = meta.get("total")

                if type(total) is not int or total < 0:
                    raise RuntimeError(
                        "data.meta.total não está disponível "
                        "ou possui tipo inválido."
                    )

                print(
                    f"Total de registros disponíveis: {total}"
                )

            countries.extend(page_countries)

            count = len(page_countries)

            print(
                f"  Recebidos: {count} | "
                f"Acumulado: {len(countries)}/{total}"
            )

            more = meta.get("more")

            if more is False:
                break

            if not page_countries:
                break

            if len(countries) >= total:
                break

            if page_number >= self.MAX_PAGES:
                raise RuntimeError(
                    "Limite máximo de páginas excedido na paginação da API."
                )

            offset += count
            page_number += 1

            time.sleep(self.REQUEST_DELAY_SECONDS)

        if total is not None and len(countries) != total:
            raise RuntimeError(
                f"Quantidade de registros inconsistente: "
                f"esperado={total}, recebido={len(countries)}."
            )

        return countries