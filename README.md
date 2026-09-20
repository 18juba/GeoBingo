Crie um arquivo `.env` na raiz do projeto e baseie-se no `.env.docker.example`.

## 1. Iniciar Banco e Redis

Suba primeiro as dependências da aplicação:

```bash
docker compose up -d --build db redis
```

## 2. Executar as migrations

As migrations não são executadas automaticamente pelo backend. Execute-as manualmente pelo CLI em um container temporário:

```bash
docker compose run --rm --build backend ./geobingo-migrate up
```

Para consultar o estado atual:

```bash
docker compose run --rm backend ./geobingo-migrate status
docker compose run --rm backend ./geobingo-migrate version
```

Para visualizar todos os comandos disponíveis:

```bash
docker compose run --rm backend ./geobingo-migrate help
docker compose run --rm backend ./geobingo-migrate "?"
```

Se o container do backend não estiver rodando, use:

```bash
docker compose run --rm backend ./geobingo-migrate up
```

Outros comandos disponíveis incluem down, down 1, down all, steps, goto, force e drop. Tenha cuidado com os comandos que revertem ou descartam migrations.

## 3. Popular a tabela de países (Seed)

Depois das migrations, utilize este comando para ler o arquivo `countries.json` e popular a tabela de países dentro do container:

```bash
docker compose run --rm backend ./geobingo-api -seed
```

## 4. Iniciar API e worker

Após aplicar as migrations e popular os países, inicie os processos de aplicação.

```bash
docker compose up -d backend worker
```

O worker garante os tabuleiros de hoje e de amanhã ao iniciar e executa a geração diária conforme `BOARD_GENERATION_SCHEDULE` (por padrão, às 23:55 em `America/Sao_Paulo`). A API não gera o tabuleiro automaticamente ao consultar `/today`; se ele não existir, a resposta é `404`.

Os endpoints de saúde são `/health/live` para liveness e `/health/ready` para readiness. O segundo verifica o PostgreSQL e informa o estado opcional do Redis.

Para executar somente a recuperação uma vez:

```bash
docker compose run --rm worker ./geobingo-worker -once
```

## 5. Gerar o Tabuleiro de Amanhã

```bash
docker compose exec backend ./geobingo-api -generate-next-board -game-mode=geography
```

## 6. Gerar o Tabuleiro para uma Data Específica

A data precisa ser estritamente anterior ao dia atual no fuso configurado em `GAME_TIMEZONE`.

```bash
docker compose exec backend ./geobingo-api -generate-board=2026-08-25 -game-mode=geography
```

## 7. Ver os Logs

Você pode acompanhar os logs e as requisições com:

```bash
docker compose logs -f backend
docker compose logs -f worker
```

## 9. Observabilidade opcional

A API e o worker emitem logs estruturados em JSON e expõem métricas internas. A aplicação não depende da stack de observabilidade para funcionar.

Para acompanhar métricas e consultar logs históricos em um dashboard, suba a stack opcional:

```bash
docker compose -f docker-compose.yml -f observability/docker-compose.yml up -d prometheus grafana loki alloy
```

Acesse o Grafana em http://localhost:3000. O dashboard GeoBingo - Overview é criado automaticamente e reúne API, worker, geração de tabuleiros, cache, dependências e logs.

As métricas não são publicadas na internet: o Prometheus acessa internamente backend:9090/metrics e worker:9091/metrics.

Consulte observability/README.md para detalhes sobre credenciais, retenção e encerramento da stack.

---

## Exemplo de Execução Inicial Completa

Para preparar o ambiente do zero, popular os dados e testar pela primeira vez:

```bash
# 1. Suba o banco e o Redis
docker compose up -d --build db redis

# 2. Aplique as migrations do banco
docker compose run --rm --build backend ./geobingo-migrate up

# 3. Popule os dados iniciais dos países antes da recuperação do worker
docker compose run --rm backend ./geobingo-api -seed

# 4. Suba a API e o worker
docker compose up -d backend worker

# 5. Gere manualmente o próximo tabuleiro, se necessário
docker compose exec backend ./geobingo-api -generate-next-board -game-mode=geography

# 6. Acompanhe os logs para verificar se está tudo OK
docker compose logs -f backend
docker compose logs -f worker
```

---

## Reset Completo do Ambiente

Caso precise apagar todo o banco de dados e recomeçar do zero (útil para limpar tabelas e volumes antigos):

```bash
docker compose down -v
```
