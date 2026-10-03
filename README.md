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

Para executar somente a recuperação uma vez, reconstruindo a imagem para usar o código atual:

```bash
docker compose run --rm --build worker ./geobingo-worker -once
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

## 8. Temas, modalidades, administração e testes

No `.env` da raiz, `GAME_THEME=geography` configura o tema do worker. `GAME_MODE` continua sendo usado quando `GAME_THEME` não está definido. `BOARD_DIFFICULTY=any` permite qualquer dificuldade nos novos desafios diários; também aceita `easy`, `medium` e `hard`. Essas configurações não alteram tabuleiros publicados. Mantenha `GAME_TIMEZONE=America/Sao_Paulo` para a virada diária nesse fuso.

As rotas antigas `/boards/geography/...` continuam funcionando. As novas rotas explícitas são `/themes/geography/daily/...`. Para jogar com progresso e impedir respostas repetidas durante a partida, crie uma sessão em `POST /themes/geography/sessions`:

```json
{"modality":"daily"}
```

Treino livre usa o mesmo endpoint e gera um desafio independente:

```json
{"modality":"practice","difficulty":"medium"}
```

Guarde o `id` retornado e envie respostas para `POST /sessions/{id}/guesses`:

```json
{"row":0,"column":0,"answer_id":"BRA"}
```

`GET /sessions/{id}` recupera o progresso. As sessões duram 24 horas. Mais detalhes, códigos de erro e semântica das tentativas estão em [backend/README.md](backend/README.md). A coleção `backend/documentation.yaml` inclui exemplos das novas requisições.

O serviço `admin`, do perfil `tools`, só é executado quando solicitado. Ele usa o banco existente, sem expor uma API administrativa:

```bash
# Auditoria do catálogo e das dificuldades
docker compose --profile tools run --rm --build admin

# Listagem, incluindo categorias inativas
docker compose --profile tools run --rm admin ./geobingo-admin -command=list -theme=geography

# Validar o exemplo sem gravar
docker compose --profile tools run --rm admin ./geobingo-admin -command=import -theme=geography -file=examples/categories.json -dry-run

# Aplicar a importação, numa transação
docker compose --profile tools run --rm admin ./geobingo-admin -command=import -theme=geography -file=examples/categories.json

# Remover sessões expiradas
docker compose --profile tools run --rm admin ./geobingo-admin -command=prune-sessions
```

A pasta `backend/examples` é montada somente para leitura no serviço administrativo. Coloque nela arquivos a importar. A auditoria mostra categorias e interseções fracas e testa a possibilidade de gerar cada dificuldade. Não garante que qualquer catálogo editado admita todos os níveis; uma dificuldade impossível produz um erro explícito.

Para testes locais, execute `go test ./...` e `go vet ./...` dentro de `backend`. Defina `TEST_DATABASE_URL` para incluir os testes de integração; eles criam e removem esquemas exclusivos na instância informada. Consulte o README do backend para os comandos completos.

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
docker compose up -d db redis
docker compose run --rm --build backend ./geobingo-migrate up
docker compose run --rm backend ./geobingo-api -seed
docker compose run --rm --build worker ./geobingo-worker -once
docker compose up -d --build backend worker
```
