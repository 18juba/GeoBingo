# GeoBingo

Temas: `geography`, `football_brasileirao` e `football_conmebol`.

## 1. Configurar (opcional em desenvolvimento)

O `docker-compose.yml` já possui padrões seguros para desenvolvimento local. Se quiser personalizar credenciais, portas ou temas, copie o arquivo de exemplo:

```powershell
Copy-Item .env.docker.example .env
```

> Em produção, altere obrigatoriamente `POSTGRES_PASSWORD`, `DATABASE_URL` e `GRAFANA_ADMIN_PASSWORD`.

## 2. Iniciar a aplicação completa

Um único comando constrói os catálogos de futebol (`brasileirao.json` e `conmebol.json` offline durante o build), compila backend e frontend, aplica as migrations, executa o seed, gera os tabuleiros iniciais e sobe toda a stack:

```powershell
docker compose up -d --build
```

Serviços disponíveis após a inicialização:

| Serviço | URL padrão | Descrição |
| --- | --- | --- |
| Frontend (Nuxt) | http://localhost:3000 | Interface web do GeoBingo |
| Backend (Go API) | http://localhost:8080 | API REST (`/health/live`, `/health/ready`, `/themes/...`) |
| PostgreSQL | `localhost:5432` | Banco de dados principal |
| Redis | `localhost:6379` | Cache de tabuleiros públicos |

## 3. Observabilidade (opcional)

Para subir Prometheus, Loki, Alloy e Grafana junto com a aplicação:

```powershell
docker compose -f docker-compose.yml -f observability/docker-compose.yml up -d
```

- Grafana: http://localhost:3001 (configurável via `GRAFANA_PORT`, sem conflito com o frontend na porta `3000`)
- Prometheus: http://localhost:9090

## 4. Testes isolados com Docker

Para executar toda a suíte de testes do backend (incluindo integração com PostgreSQL, Redis e catálogos reais do Brasileirão e CONMEBOL):

```powershell
docker compose -p geobingo-tests -f docker-compose.test.yml up --build --abort-on-container-exit --exit-code-from tests
docker compose -p geobingo-tests -f docker-compose.test.yml down
```

## Uso no dia a dia

**Parar**, mantendo os dados:

```powershell
docker compose stop
```

**Iniciar novamente**:

```powershell
docker compose up -d
```

**Atualizar depois de alterar ou baixar código novo**:

```powershell
docker compose up -d --build
```

**Ver logs** (`Ctrl+C` para sair):

```powershell
docker compose logs -f --tail 100 frontend backend worker
```

**Ferramentas administrativas**:

```powershell
docker compose --profile tools run --rm admin ./geobingo-admin -command=audit -theme=geography
```

## Apagar os dados e começar de novo

Este procedimento apaga países, clubes, tabuleiros, sessões, resultados e reportes salvos:

```powershell
docker compose down -v
docker compose up -d --build
```
