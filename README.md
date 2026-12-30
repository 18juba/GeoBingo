# GeoBingo

Temas: `geography`, `football_brasileirao` e `football_conmebol`.

## 1. Configurar (opcional em desenvolvimento)

O `docker-compose.yml` já possui padrões seguros para desenvolvimento local. Se quiser personalizar credenciais, portas ou temas, copie o arquivo de exemplo:

```powershell
Copy-Item .env.docker.example .env
```

> Em produção, altere obrigatoriamente `POSTGRES_PASSWORD` e `REDIS_PASS` (e defina `NUXT_APP_ORIGIN`). Senhas com caracteres especiais são escapadas automaticamente via `DB_HOST`/`DB_PORT`/`DB_USER`/`DB_PASSWORD`/`DB_NAME`.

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

## 3. Deploy em produção

```sh
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

- Coloque um proxy reverso com HTTPS na frente de `127.0.0.1:3000` (veja [deploy/Caddyfile](deploy/Caddyfile), já configurado com HSTS, `Cache-Control` para `/sw.js` e assets imutáveis, e sobrescrita de `X-Forwarded-For` / `X-Real-IP`).
- Agende backup diário do PostgreSQL com [deploy/backup-db.sh](deploy/backup-db.sh) (ex.: cron `0 4 * * *`).
- O endpoint `/api/game/status` retorna HTTP `200` com `{"available":true}` quando saudável e HTTP `503` com `{"available":false}` se a API Go estiver indisponível.
- Mantenha **1 réplica** do `worker` e do `frontend` enquanto os rate limits forem em memória e os reportes de problema ficarem no volume local `frontend_reports`.

### Lembrete diário (opcional)

Gere uma chave e grave-a em `VAPID_PRIVATE_KEY` no `.env`. Sem ela, a opção não aparece nas configurações do jogo.

```sh
docker compose --profile tools run --rm admin ./geobingo-admin -command=vapid-key
```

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
