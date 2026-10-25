# GeoBingo

Temas: `geography`, `football_brasileirao` e `football_conmebol`.

## 1. Configurar

Copie o arquivo de exemplo. Faça isso apenas na primeira instalação:

```powershell
Copy-Item .env.docker.example .env
```

Abra o .env e substitua estas quatro linhas pelos valores abaixo. São credenciais para desenvolvimento local:

```dotenv
POSTGRES_USER=geobingo
POSTGRES_PASSWORD=geobingo_local
POSTGRES_DB=geobingo
DATABASE_URL=postgres://geobingo:geobingo_local@db:5432/geobingo?sslmode=disable
```

## 2. Iniciar pela primeira vez

Execute na ordem:

```powershell
docker compose up -d db redis
docker compose build backend worker
docker compose run --rm backend ./geobingo-migrate up
docker compose run --rm backend ./geobingo-api -seed
docker compose run --rm worker ./geobingo-worker -once
docker compose up -d backend worker
```

## Uso no dia a dia

**Parar**, mantendo os dados:

```powershell
docker compose stop
```

**Iniciar novamente**:

```powershell
docker compose up -d backend worker
```

**Atualizar depois de alterar ou baixar código novo**:

```powershell
docker compose stop backend worker
docker compose build backend worker
docker compose run --rm backend ./geobingo-migrate up
docker compose up -d backend worker
```

**Ver logs**; pressione Ctrl+C para sair:

```powershell
docker compose logs -f --tail 100 backend worker
```

## Apagar os dados e começar de novo

Este procedimento apaga países, tabuleiros, sessões e resultados salvos.

```powershell
docker compose down -v
```

Depois, repita o passo 2.