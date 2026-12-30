# Backend do GeoBingo

Para instalar e executar com Docker, siga o [guia da raiz](../README.md). Este documento descreve a API e os comandos de desenvolvimento.

## API

Endereço local: http://localhost:8080. A coleção [documentation.yaml](documentation.yaml) pode ser importada no Insomnia.

Os temas disponíveis são `geography`, `football_brasileirao` e `football_conmebol`. Todas as rotas de jogo e os corpos JSON são iguais: altere apenas `{theme}`. Em geografia, `answer_id` é o ISO3 (ex.: `BRA`); no futebol, é o ID estável do clube retornado pelo catálogo (ex.: `flamengo-rj`). `row` e `column` vão de 0 a 2.

### Futebol: Algozes

Cada linha e coluna mostra "Venceu <clube>". Preencha a interseção com um clube
que venceu **ambos** ao menos uma vez na base do tema:

| Tema | Recorte histórico |
|---|---|
| `football_brasileirao` | Séries A e B, temporadas 2018–2026 |
| `football_conmebol` | Libertadores e Sul-Americana, temporadas 2012–2026 |

No continental, basta uma vitória em qualquer uma das duas competições para
cada adversário. Mandante e visitante contam igualmente. Vencer uma partida
de mata-mata conta mesmo que o clube seja eliminado no agregado. Não se usa
classificação, agregado ou campeão como critério de vitória.

O placar final inclui eventual prorrogação. A disputa de pênaltis é preservada
separadamente: um empate decidido nos pênaltis continua empate na partida.
Se um clube vence a partida mas perde a disputa de pênaltis devido ao agregado,
a vitória na partida continua válida. No continental, `counts_as_win` é validado
no seed e exclui também registros com `quality_issues`.

Somente partidas `finished` com vencedor contam. Empates, resultados
administrativos (`awarded`) e partidas pendentes/adiadas/canceladas ficam fora.
Uma temporada ausente não gera resultados presumidos. A edição 2020 inclui
normalmente partidas realizadas em 2021. A base é histórica e precisa ser
atualizada com novos arquivos; o worker não baixa resultados.

As mesmas regras valem para os três temas: nove respostas distintas, no mínimo
dois candidatos por célula, tabuleiro diário comum, treino, cronômetro,
tentativas e ranking separado por tema. Snapshots preservam as respostas de
tabuleiros publicados e sessões existentes após novas importações.

### Catálogo para o seletor de respostas

`GET /themes/{theme}/entities` retorna os nomes e IDs para o mesmo seletor no
frontend. O frontend pesquisa `name`/`aliases` e envia sempre `id` como
`answer_id`. Cada opção inclui também `image_url` (string ou `null`).

| Método | Caminho | Uso |
|---|---|---|
| GET | /themes/{theme}/entities | Listar opções de resposta (id, name, aliases, image_url) |
| GET | /themes/{theme}/daily/today | Consultar o tabuleiro de hoje |
| GET | /themes/{theme}/daily/dates | Listar datas publicadas |
| GET | /themes/{theme}/daily/{date} | Consultar um tabuleiro por data |
| POST | /themes/{theme}/sessions | Criar partida diária ou treino |
| GET | /sessions/{id} | Recuperar progresso e cronômetro |
| POST | /sessions/{id}/guesses | Enviar uma resposta |
| GET | /sessions/{id}/result | Recuperar o resultado concluído |
| POST | /sessions/{id}/result | Publicar o nome no ranking |
| GET | /themes/{theme}/daily/today/leaderboard | Consultar o ranking de hoje |
| POST | /themes/{theme}/leagues | Criar uma liga |
| GET | /leagues/{code} | Consultar a classificação da liga |
| POST | /leagues/{code}/join | Entrar na liga |
| GET | /reminders/key | Chave pública do lembrete; 404 quando desativado |
| POST | /reminders | Ativar o lembrete neste navegador |
| POST | /reminders/cancel | Desativar o lembrete |

### Jogador anônimo e tentativa oficial

Não há contas. O cabeçalho opcional `X-Player` leva um token de 64 caracteres hexadecimais criado pelo BFF; o banco guarda somente o SHA-256.

A primeira sessão diária do jogador, na cartela de hoje, é a oficial (`official: true`). Só ela vale para ranking, ligas, raridade e comparação. Repetir a cartela cria um treino. Sem `X-Player`, a sessão nunca é oficial.

As ligas somam sozinhas os resultados oficiais do período: cada acerto vale 1 ponto. Raridade e `better_than` só aparecem a partir de 20 jogadores na cartela.

### Criar uma partida

Envie um destes corpos para POST /themes/geography/sessions.

Hoje:

```json
{"modality":"daily"}
```

Uma data publicada anterior, encontrada em GET /themes/geography/daily/dates:

```json
{"modality":"daily","date":"2026-09-01"}
```

Treino com tabuleiro novo:

```json
{"modality":"practice","difficulty":"medium"}
```

Treino aceita any, easy, medium ou hard. Datas usam AAAA-MM-DD e não podem ser futuras. O desafio diário tem dificuldade comum a todos.

Guarde o id retornado: ele dá acesso à partida durante 24 horas e deve permanecer privado.

### Enviar respostas

POST /sessions/{id}/guesses:

```json
{"row":0,"column":1,"answer_id":"BRA"}
```

A resposta retorna correct, reason quando aplicável e session com matrix, attempts e won.

| Resultado | Comportamento |
|---|---|
| Resposta correta | Preenche a célula e incrementa attempts |
| incorrect | Mantém a célula vazia e incrementa attempts |
| repeated | Resposta já usada; incrementa attempts |
| occupied | Célula já preenchida; não incrementa attempts |
| finished | Partida já vencida; não incrementa attempts |

Identificadores inválidos ou desconhecidos não incrementam attempts. As nove células preenchidas marcam won como true.

### Cronômetro e ranking

A sessão informa started_at, duration_ms e, após vencer, completed_at. O tempo é calculado no servidor desde a criação da sessão, incluindo pausas. Para exibir o cronômetro, incremente duration_ms localmente e sincronize a cada resposta ou consulta da sessão.

O fim da partida salva o resultado automaticamente. Em vitórias oficiais, consulte GET /sessions/{id}/result e publique o nome com POST /sessions/{id}/result:

```json
{"player_name":"Lucas"}
```

O nome aceita de 1 a 40 caracteres. Nomes ofensivos retornam 422. Espaços são normalizados e caracteres de controle são rejeitados. Renderize o nome como texto no frontend. Repetir a publicação com o mesmo nome é idempotente; trocar o nome depois de publicar retorna 409. Publique antes de a sessão expirar.

O leaderboard retorna theme, date, total e até 100 entries:

```json
{
  "position": 1,
  "result_id": 42,
  "player_name": "Lucas",
  "duration_ms": 75321,
  "attempts": 10,
  "completed_at": "2026-10-03T18:00:00Z"
}
```

Cada entry tem o formato acima. A ordem é menor tempo, menos tentativas, conclusão mais antiga e ID do resultado. Só entram vitórias oficiais e nomeadas do desafio diário de hoje, no fuso GAME_TIMEZONE. Treinos e outras datas ficam fora desse ranking.

Resultados permanecem após a limpeza das sessões. Sem login, nomes podem se repetir e limpar os cookies libera uma nova tentativa oficial. A consulta pública do tabuleiro permite ver as categorias antes de iniciar o cronômetro.

### Erros

| Status | Causas comuns |
|---|---|
| 400 | JSON inválido, campo desconhecido, tema, data, nome ou identificador inválido |
| 404 | Tabuleiro ausente, resposta desconhecida ou sessão expirada/inexistente |
| 409 | Resultado ainda não concluído ou nome já publicado com outro valor |
| 422 | Nome recusado, ou treino impossível com o catálogo e a dificuldade solicitados |
| 503 | PostgreSQL excedeu o limite de consulta ou espera por bloqueio; tente novamente |
| 504 | A operação excedeu o prazo da requisição |
| 500 | Erro interno; consulte os logs |

Corpos JSON têm limite de 4 KiB e devem conter um único objeto. GET /health/live verifica se a API está ativa; GET /health/ready verifica a disponibilidade do banco.

## Administração com Docker

Execute na raiz do projeto, depois da instalação:

```powershell
# Conferir categorias e dificuldades possíveis
docker compose --profile tools run --rm --build admin

# Listar categorias
docker compose --profile tools run --rm admin ./geobingo-admin -command=list -theme=geography

# Validar um arquivo antes de importar
docker compose --profile tools run --rm admin ./geobingo-admin -command=import -theme=geography -file=examples/categories.json -dry-run

# Importar
docker compose --profile tools run --rm admin ./geobingo-admin -command=import -theme=geography -file=examples/categories.json

# Limpar sessões expiradas; preserva resultados
docker compose --profile tools run --rm admin ./geobingo-admin -command=prune-sessions

# Medir retorno: ativos, novos e quem voltou em 1, 7 e 30 dias
docker compose --profile tools run --rm admin ./geobingo-admin -command=retention-report -days=30

# Gerar a chave do lembrete diário (guarde em VAPID_PRIVATE_KEY)
docker compose --profile tools run --rm admin ./geobingo-admin -command=vapid-key
```

Coloque os arquivos de importação em backend/examples. A importação é aplicada numa transação e identifica categorias por tema e slug. Use is_active: false para desativar uma categoria.

Para publicar um tabuleiro antigo, substitua a data por uma anterior a hoje:

```powershell
docker compose run --rm backend ./geobingo-api -generate-board=2026-09-01 -theme=geography
```

## Configurações do jogo

| Variável | Padrão do exemplo | Uso |
|---|---|---|
| GAME_THEMES | geography,football_brasileirao,football_conmebol | Temas gerados pelo worker, separados por vírgula |
| GAME_TIMEZONE | America/Sao_Paulo | Data do desafio diário e do ranking |
| BOARD_GENERATION_SCHEDULE | 55 23 * * * | Horário diário de geração |
| BOARD_DIFFICULTY | any | Dificuldade dos novos desafios diários |
| VAPID_PRIVATE_KEY | vazio | Ativa o lembrete diário; trocar a chave invalida as inscrições |
| VAPID_SUBJECT | https://geobingo.earth | Contato enviado ao serviço de push (`https://` ou `mailto:`) |

O worker envia os lembretes de hora em hora, no minuto 5, e pula quem já jogou. Ele precisa de acesso de saída à internet.

A dificuldade depende da casa mais difícil da cartela. Em geografia, contam apenas países-membros da ONU: easy exige pelo menos 8 respostas em todas as casas, medium pelo menos 3 e hard pelo menos 1. any aceita qualquer nível. Alterar configurações ou categorias não modifica tabuleiros já publicados.

## Desenvolvimento

Use a versão de Go declarada em go.mod. Dentro de backend, copie .env.example para .env e configure DATABASE_URL para seu banco. Execute as migrations e importe países antes de iniciar os processos:

```powershell
go run ./cmd/migrate up
go run . -seed
go run ./cmd/worker -once
go run . -serve
```

Para manter a geração diária, execute go run ./cmd/worker em outro terminal.

### Organização do código

O backend é um monólito modular: uma base de código Go e um PostgreSQL, com API e worker executados separadamente. Uma única instância da API atende o jogo; a separação em módulos não adiciona serviços de rede.

- `internal/modules/catalog`: temas, entidades, categorias e administração dos catálogos.
- `internal/modules/catalog/importer`: seed dos países, Brasileirão e CONMEBOL.
- `internal/modules/boards`: tabuleiros diários, snapshots, validação e cache público; `jobs` contém a geração agendada.
- `internal/modules/gameplay`: sessões diárias/treino, respostas, tempos, conclusão, publicação dos resultados, ligas e medição de retorno.
- `internal/modules/ranking`: consulta dos resultados diários publicados.
- `internal/modules/reminders`: inscrições e envio do lembrete diário.
- `internal/app`: montagem dos módulos e injeção das interfaces entre eles.
- `internal/engine`, `internal/models` e `internal/game`: mecânica compartilhada, contratos de dados, identificadores e calendário.
- `internal/database` e `internal/cache`: conexões e infraestrutura compartilhada.
- `internal/handler` e `internal/server`: adaptação HTTP e rotas.
- `cmd/worker`, `cmd/admin` e `cmd/migrate`: geração agendada, administração e migrations.

As sessões não dependem da memória de uma instância: matriz, tentativas, snapshot e tempos ficam no PostgreSQL. A mesma sessão pode ser atendida por outra instância ou retomada após reiniciar a API. O Redis guarda apenas cache reconstruível. Os módulos colaboram por interfaces e não importam implementações de outros módulos; um teste verifica esse limite.

Veja [ARCHITECTURE.md](ARCHITECTURE.md) para responsabilidades, transações e condições para futuras réplicas. A refatoração modular preserva rotas, JSON, códigos HTTP, flags e configurações, sem novas migrations ou necessidade de repetir o seed.

Cada tabuleiro guarda um snapshot das categorias e respostas aceitas. A validação usa esse conteúdo congelado; atualizar countries.json ou editar categorias afeta novos tabuleiros. Respostas aceitas e snapshots não são expostos pela API pública.

A geografia importa países e territórios com identificadores de três caracteres. Os fatos de independência e participação na ONU vêm de classification.is_sovereign e classification.un_member; são regras separadas. Valores nulos não satisfazem categorias booleanas.

Para adicionar um tema, implemente `catalog.Domain` (`Load`, `Normalize` e `ValidateCategory`) e registre-o com `catalog.Service.RegisterDomain` durante a inicialização, antes de servir requisições. O catálogo precisa de seis grupos de categorias e candidatos suficientes para preencher nove células com respostas distintas. Veja `internal/integration/theme_test.go` para um exemplo de outro tema.

### Testes

Dentro de backend:

```powershell
go test ./...
go vet ./...
```

Sem TEST_DATABASE_URL, os testes que dependem do PostgreSQL são ignorados; sem TEST_REDIS_ADDR, os testes que dependem do Redis também são ignorados. Para executá-los com PostgreSQL e Redis temporários, use estes comandos na raiz:

```powershell
docker compose -p geobingo-tests -f docker-compose.test.yml up --build --abort-on-container-exit --exit-code-from tests
docker compose -p geobingo-tests -f docker-compose.test.yml down
```

Para testar com outra instância de PostgreSQL, defina TEST_DATABASE_URL antes de go test -count=1 ./.... Os testes criam e removem esquemas próprios; o usuário do banco precisa de permissão para criar esquemas.

## Limites de operação e cache

A API limita cada requisição a 10 segundos pelo contexto propagado às consultas,
à aquisição de conexões e à geração de treinos. Os limites HTTP de leitura e
escrita são independentes desse prazo. A inicialização confirma a conexão com
PostgreSQL com um ping de até 3 segundos e fecha o pool se falhar.

As conexões do pool adotam `statement_timeout=30000`, `lock_timeout=2000` e
`idle_in_transaction_session_timeout=15000` (milissegundos), além de um
`connect_timeout` padrão de 3 segundos. Os parâmetros podem ser substituídos na
`DATABASE_URL`, inclusive por processo, sem alterar configurações globais do
banco. Exemplo: acrescente `&statement_timeout=60000&lock_timeout=3000` a uma URL
que já contenha parâmetros. O worker mantém o prazo próprio por tentativa;
migrations usam sua conexão separada e não recebem os limites do pool da API.

PostgreSQL permanece como fonte de verdade. Apenas os dados públicos de
tabuleiros imutáveis são armazenados em Redis, com TTL e fallback para o banco.
A lista de datas publicadas é consultada diretamente no PostgreSQL para evitar
invalidações perdidas e gravações concorrentes de listas antigas. Chaves antigas
de datas podem expirar naturalmente; não são mais lidas.

### Verificações automáticas

No PowerShell, execute `./check.ps1` dentro de backend para validar formatação,
análise estática e testes. O workflow `.github/workflows/ci.yml` também
executa os testes com PostgreSQL e Redis isolados pelo Compose de testes.

Os testes de Redis usam `TEST_REDIS_ADDR` e removem somente suas próprias chaves;
não executam `FLUSHDB`. A execução com Compose já define essa variável e
`TEST_DATABASE_URL`. Para um Redis de testes externo: defina
`TEST_REDIS_ADDR=localhost:6379`. Use uma instância dedicada aos testes.

Dentro de backend, com `DATABASE_URL` configurada no `.env`:

```powershell
go run ./cmd/migrate up
go run . -seed
```

Com Docker, execute na raiz (o banco precisa estar disponível):

```powershell
docker compose build backend
docker compose run --rm --no-deps backend ./geobingo-migrate up
docker compose run --rm --no-deps backend ./geobingo-api -seed
```

A imagem inclui o JSON. Reconstrua-a após atualizar esse arquivo.
O comando `-seed` importa países, Brasileirão e CONMEBOL, usando o mesmo
pool PostgreSQL e sem inicializar Redis ou os serviços de jogo. Os caminhos são
`COUNTRIES_JSON_PATH` (padrão `./countries.json`) e `BRASILEIRAO_JSON_PATH`
(padrão `./brasileirao.json`), além de `CONMEBOL_JSON_PATH` (padrão
`./conmebol.json`). Há um único comando para os três catálogos.
Se uma etapa falhar, o comando encerra com erro e não avança
para a seguinte. Cada catálogo mantém sua própria importação: se o futebol
falhar depois dos países, os países já importados permanecem no banco. Pode
corrigir o problema e reexecutar `-seed`, sem duplicar os registros.
As operações de linha de comando são mutuamente exclusivas.

A migration 7 adiciona somente tabelas independentes:

| Tabela | Conteúdo |
|---|---|
| `brasileirao_imports` | Hash do arquivo, metadata integral e data da primeira importação |
| `brasileirao_clubs` | IDs estáveis, nomes e aliases |
| `brasileirao_seasons` | Ano, divisão, cobertura e detalhes/contagens/avisos do último JSON recebido |
| `brasileirao_matches` | Confrontos, rodada, data, horário local, status, placares, vencedor e origem |

O catálogo inteiro é validado antes da primeira escrita. Clubes, temporadas,
partidas, categorias de futebol e registro de importação são persistidos em uma única transação;
uma falha desfaz a importação inteira. Um bloqueio transacional impede a
mistura de duas importações simultâneas.

Reexecutar faz upsert por ID: não duplica partidas e atualiza resultados,
status e nomes. Registros que não vierem no arquivo **não são apagados**.
As contagens em `brasileirao_seasons.details` descrevem o último JSON importado
para a temporada; após uma importação parcial elas não necessariamente
representam todos os registros históricos ainda presentes no banco. Cada linha
referencia a revisão do arquivo que a atualizou. O hash é calculado sobre os
bytes importados, não confiado apenas ao `dataset_version` fornecido no JSON.

Partidas pendentes/adiadas/canceladas têm placares e vencedor nulos. Empates
concluídos preservam o placar e não têm vencedor. Resultados administrativos
mantêm `status=awarded`, separados dos jogos concluídos normalmente. O modo
Algozes considera somente vitórias com `status=finished`.

`season` preserva a edição do campeonato: 2020 pode ter `match_date` em 2021.
O horário usa `TIME WITHOUT TIME ZONE`, sem conversão presumida para UTC.
Temporadas ausentes como Série B de 2026 são gravadas como `coverage=missing`,
sem criar partidas artificiais. Resultados finais e do intervalo ficam
separados; a origem mantém arquivo, linha e texto original em JSONB.
