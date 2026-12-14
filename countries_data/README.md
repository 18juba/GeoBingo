# Atualizar os dados de países

Esta etapa é opcional. Para rodar o jogo, use o countries.json que já está no backend e siga o [guia da raiz](../README.md).

O pipeline baixa dados da REST Countries e gera um novo arquivo. Você precisa de Python 3 e uma chave dessa API.

## Preparar

Execute na pasta `countries_data`:

```powershell
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r requirements.txt
```

Crie `countries_data/.env` com sua chave:

```dotenv
REST_COUNTRIES_API_KEY=sua_api_key
```

## Gerar os arquivos

Ainda dentro de `countries_data`:

```powershell
.\.venv\Scripts\python.exe -m src.main
```

Os arquivos gerados são:

- data/raw/countries.json: dados recebidos da API.
- data/processed/countries.json: dados normalizados para o jogo.

Para gerar um relatório dos dados recebidos:

```powershell
.\.venv\Scripts\python.exe -m src.inspect
```

O relatório fica em data/inspect.json.

## Usar no GeoBingo

Confira o arquivo processado e, dentro de `countries_data`, copie-o para o backend:

```powershell
Copy-Item data/processed/countries.json ../backend/countries.json
```

Em seguida, sincronize o catálogo reduzido usado pelo frontend (dentro de `frontend/`):

```powershell
cd ../frontend
bun run sync:countries
```

Volte à raiz do projeto e atualize os serviços:

```powershell
docker compose stop backend worker
docker compose build backend worker
docker compose run --rm backend ./geobingo-api -seed
docker compose up -d backend worker
```

O novo arquivo afeta o catálogo usado para gerar futuros tabuleiros. Os tabuleiros já publicados preservam as respostas originais.
