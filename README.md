# GeoBingo — executar com Docker

Você precisa do Docker Desktop aberto. Execute os comandos abaixo no PowerShell, na pasta que contém docker-compose.yml.

Este guia inicia a API e gera os tabuleiros. A interface de jogo ainda não está pronta; use os exemplos abaixo ou importe backend/documentation.yaml no Insomnia.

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

Mantenha as demais configurações do exemplo, incluindo REDIS_ADDR=redis:6379 e GAME_TIMEZONE=America/Sao_Paulo.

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

O comando com -once prepara os tabuleiros de hoje e amanhã. Depois disso, o worker mantém a geração diária.

## 3. Conferir se funcionou

```powershell
Invoke-RestMethod http://localhost:8080/health/ready
Invoke-RestMethod http://localhost:8080/themes/geography/daily/today | ConvertTo-Json -Depth 10
```

A primeira consulta deve retornar status ready. A segunda deve mostrar as categorias do tabuleiro de hoje.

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