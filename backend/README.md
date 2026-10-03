# Backend do GeoBingo

O jogo cruza três categorias de linha com três de coluna. Cada célula recebe uma entidade que atende às duas categorias. `theme` identifica o conteúdo; `modality` identifica a experiência (`daily` ou `practice`). Hoje o adaptador de produção é `geography`; futebol no teste é uma fixture, não um catálogo de produção.

## Arquitetura

- `internal/engine`: catálogo, interseções, geração por compatibilidade, dificuldade e atribuição de respostas distintas. Não conhece PostgreSQL, países, jogadores ou regras SQL.
- `engine.Domain`: contrato de um tema: `Load`, `Normalize` e `ValidateCategory`. O catálogo deve reunir regras e candidatos de uma leitura consistente.
- `internal/repository/domain.go`: adaptador de geografia. Lê categorias, universo de países e candidatos de cada categoria uma vez, numa transação PostgreSQL `REPEATABLE READ`. Países e territórios cadastrados são elegíveis. Independência e participação na ONU são verificadas somente quando a categoria pede esses fatos.
- `internal/service`: desafio diário e criação de sessões de treino.
- `internal/repository`: snapshots persistentes, administração de categorias e sessões transacionais.
- `cmd/admin`: ferramenta local de conteúdo. Não expõe uma API administrativa pública.

Para adicionar um tema, mantenha seus modelos próprios, implemente `engine.Domain` e registre-o em `GameRepository.RegisterDomain` durante o bootstrap, antes de atender requisições. O adaptador deve carregar categorias com IDs positivos e estáveis, `GameMode` igual ao tema e candidatos que pertençam ao universo de entidades. `Normalize` define a identidade canônica das respostas. O banco não exige que candidatos sejam países. `theme_test.go` exercita esse contrato com identificadores `player-01`.

O tema é identificado por `theme` na API, `GAME_THEME` no worker e `-theme` no gerador manual. As modalidades daily e practice são selecionadas ao criar a sessão. Internamente, as tabelas de categorias e tabuleiros ainda usam a coluna `game_mode` para armazenar o tema.

## Fatos e tabuleiros publicados

Um catálogo recebe uma versão SHA-256 calculada sobre categorias, regras, candidatos e universo de respostas. Não é uma cópia de todos os atributos brutos de cada país: é a versão do conteúdo relevante para a validação do jogo.

Cada tabuleiro persiste um snapshot com as seis categorias completas, as nove listas de respostas aceitas, o universo de identificadores e as regras. A validação usa esse snapshot, sem consultar os fatos atuais. Alterar ou desativar uma categoria afeta apenas futuros tabuleiros. Um trigger impede alterações de conteúdo dos desafios diários publicados.

A migration 4 congela os tabuleiros existentes com os dados disponíveis no momento da migração. Fatos anteriores que já foram sobrescritos não podem ser reconstruídos. Versões legadas têm o prefixo `legacy-`. Execute a migração antes de iniciar a nova API e o worker. Para fatos históricos ou geopolíticos com recorte temporal, o futuro adaptador deve incluir esse período na regra e nos candidatos; o snapshot preservará o resultado daquele recorte.

Os snapshots e os candidatos não são retornados nas respostas públicas. O cache usa o prefixo `board:v3:` para não reutilizar o contrato anterior. Redis continua opcional e nunca é a fonte da validação histórica.

## Regras e dificuldade

As regras atuais são: matriz 3×3, nove respostas corretas para vencer, respostas distintas e pelo menos duas alternativas em cada célula. Na geografia, códigos de três letras são normalizados para maiúsculas. `eligible_entities: "countries_and_territories"` permite todos os países e territórios importados; não exige independência nem participação na ONU. Categorias `independent` e `un_member`, com valores booleanos, fazem essas distinções explicitamente.

A geração exige seis grupos diferentes. Calcula a compatibilidade entre pares de categorias em memória, escolhe colunas compatíveis com todas as linhas e verifica a existência de uma atribuição com nove entidades distintas usando caminhos aumentantes. Isso evita a busca exponencial e consultas SQL a cada tentativa.

A dificuldade inicial usa a média de candidatos por célula:

| Nível | Média |
|---|---|
| `hard` | menor que 5 |
| `medium` | de 5 até menos que 15 |
| `easy` | 15 ou mais |

`any` aceita qualquer nível. `BOARD_DIFFICULTY=any` é o padrão para novos desafios diários; sessões de treino podem solicitar dificuldade individualmente. Essas faixas medem disponibilidade de respostas, não familiaridade cultural. A auditoria também informa mínimo, interseções fracas e disponibilidade por nível. `engine.Statistics` calcula mínimo, máximo, média, união de candidatos e concentração (maior fração de células em que uma mesma resposta aparece), para permitir ajustes editoriais futuros.

A dificuldade solicitada nunca é silenciosamente substituída. Se nenhuma combinação for encontrada no limite de 1.000 tentativas, a criação de treino responde `422`. O worker não repete erros estruturais como dificuldade impossível ou tema não registrado; falhas transitórias continuam usando as tentativas existentes.

## Países e territórios

A migration 5 inclui “País independente”, “Território não independente”, “Membro da ONU” e “Não é membro da ONU”. As duas categorias de independência compartilham o grupo `independence`; as duas de participação na ONU compartilham `un-membership`, evitando escolher categorias opostas do mesmo grupo no tabuleiro.

Os fatos são os valores `classification.is_sovereign` e `classification.un_member` do `countries.json`, importados como `is_independent` e `is_un_member`. Independência não é inferida a partir de participação na ONU. Valores nulos não satisfazem categorias booleanas, nem mesmo as de valor `false`.

O arquivo atual tem 254 registros, mas o importador aceita os 250 que usam identificadores de três caracteres. Os quatro registros com UUID continuam fora desse catálogo; ampliar para territórios não muda o formato de identificador da geografia. A classificação representa os dados do arquivo, não uma nova avaliação de reconhecimento diplomático.

Na interface, use “Escolha um país ou território”. O frontend atual ainda é o template inicial do SvelteKit, sem seletor do jogo.

Em desenvolvimento, recrie o ambiente conforme o README da raiz para gerar tabuleiros novos com essa elegibilidade. Snapshots já armazenados continuam contendo as respostas de quando foram gerados; não há reprocessamento retroativo.

## API

| Método | Caminho | Função |
|---|---|---|
| GET | `/themes/{theme}/daily/today` | Desafio diário atual |
| GET | `/themes/{theme}/daily/dates` | Datas disponíveis |
| GET | `/themes/{theme}/daily/{date}` | Desafio por data |
| POST | `/themes/{theme}/daily/{date}/guesses` | Validar uma célula sem estado |
| POST | `/themes/{theme}/daily/{date}/validate` | Validar a matriz completa |
| POST | `/themes/{theme}/sessions` | Criar sessão diária ou treino |
| GET | `/sessions/{id}` | Recuperar progresso e cronômetro |
| GET | `/sessions/{id}/result` | Consultar resultado concluído |
| POST | `/sessions/{id}/result` | Publicar nome após vencer |
| GET | `/themes/{theme}/daily/today/leaderboard` | Ranking do desafio de hoje |
| POST | `/sessions/{id}/guesses` | Jogar uma resposta com estado |

Datas usam `AAAA-MM-DD`; índices de linha e coluna vão de 0 a 2. JSON desconhecido, múltiplos objetos e corpos maiores que 4 KiB são rejeitados. Erros são retornados em JSON.

Criar uma sessão do desafio diário de hoje:

```json
{"modality":"daily"}
```

Ou informar uma data existente, até hoje:

```json
{"modality":"daily","date":"2026-09-01"}
```

O desafio diário é comum a todos: não aceita uma dificuldade individual. Treino livre cria um tabuleiro novo, sem substituir o desafio diário:

```json
{"modality":"practice","difficulty":"medium"}
```

Enviar uma resposta:

```json
{"row":0,"column":1,"answer_id":"BRA"}
```

Use `answer_id` para identificar a resposta. Na validação completa, `matrix` continua sendo um array 3×3 de identificadores.

Sessões duram 24 horas. Seu identificador aleatório de 256 bits é a chave de acesso ao progresso: o cliente deve guardá-lo como um token privado. Não há contas ou ranking nesta implementação.

Uma tentativa correta ocupa a célula; uma incorreta mantém a célula vazia. Repetir uma resposta já usada conta como tentativa e retorna `reason: "repeated"`. Células já preenchidas retornam `occupied`, e partidas vencidas retornam `finished`; esses casos não incrementam tentativas. Identificadores inválidos ou desconhecidos também não incrementam. O PostgreSQL bloqueia a sessão durante cada atualização para evitar que requisições concorrentes repitam respostas ou percam tentativas.

A validação sem estado de uma célula não conhece outras respostas do jogador. Para controlar repetição durante a partida, use as rotas de sessão. A validação completa continua rejeitando repetições.

## Administração

Execute na raiz do projeto ou consulte os comandos Docker no README principal. Exemplos locais, dentro de `backend`:

```text
go run ./cmd/admin -command=list -theme=geography
go run ./cmd/admin -command=audit -theme=geography
go run ./cmd/admin -command=import -theme=geography -file=examples/categories.json -dry-run
go run ./cmd/admin -command=import -theme=geography -file=examples/categories.json
go run ./cmd/admin -command=prune-sessions
```

A importação é validada integralmente antes da gravação e aplicada numa transação. Identifica categorias por `(game_mode, slug)`; um ID fornecido num arquivo exportado não substitui o ID existente. Use `is_active: false` para desativar, preservando tabuleiros publicados. O exemplo importa a categoria de espanhol já existente, sem criar fatos fictícios. A listagem inclui categorias ativas e inativas.

A auditoria informa categorias sem candidatos suficientes, pares de grupos diferentes com interseção menor que dois e dez amostras de geração para cada dificuldade. Uma interseção fraca é um diagnóstico editorial, não um erro automático: o gerador evita usá-la. Limpe sessões expiradas periodicamente com `prune-sessions`.

## Testes

`go test ./...` executa os testes comuns; os testes de integração são ignorados quando `TEST_DATABASE_URL` não existe. Para incluir PostgreSQL, informe essa variável apontando para uma instância de testes. Os testes criam e removem esquemas próprios, nunca usam as tabelas existentes do projeto. O usuário do banco precisa ter permissão para criar esquemas.

PowerShell:

```powershell
$env:TEST_DATABASE_URL='postgres://usuario:senha@localhost:5432/geobingo_test?sslmode=disable'
go test -count=1 ./...
go vet ./...
go test ./internal/engine -fuzz=FuzzDistinctAssignment -fuzztime=5s -parallel=4
```

A suíte inclui todos os tipos de regra SQL, fronteiras numéricas, dados nulos, territórios elegíveis e regras de independência e ONU, congelamento de tabuleiros existentes, imutabilidade, importação atômica, concorrência e expiração de sessões, outro tema, partida completa por HTTP e geração com os 250 países reais. O fuzzing compara o algoritmo de atribuição com uma busca exaustiva independente.
## Testes com Docker

Execute na raiz do GeoBingo. O projeto de testes usa PostgreSQL 15 temporário e separado dos serviços e volumes do jogo:

```bash
docker compose -p geobingo-tests -f docker-compose.test.yml up --build --abort-on-container-exit --exit-code-from tests
docker compose -p geobingo-tests -f docker-compose.test.yml down
```

## Cronômetro, resultados e ranking

A migration 6 adiciona o cronômetro às sessões e a tabela permanente game_results. Aplique-a antes de iniciar a API atualizada. Ela não reconstrói resultados nem tempos de partidas antigas.

A sessão retorna started_at, duration_ms e, após vencer, completed_at. O PostgreSQL registra o início na criação da sessão e a conclusão na transação da última resposta correta. O tempo inclui pausas e não pode ser enviado pelo cliente. Para exibir um relógio, use duration_ms como referência e incremente-o localmente enquanto a partida estiver em andamento; sincronize ao recuperar a sessão ou enviar uma jogada.

A vitória salva automaticamente o resultado, ainda sem nome, na mesma transação. GET /sessions/{id}/result recupera esse resultado. POST /sessions/{id}/result recebe:

```json
{"player_name":"Lucas"}
```

O nome tem de 1 a 40 caracteres; espaços são normalizados e caracteres de controle são rejeitados. O nome é texto público e o frontend deve renderizá-lo como texto, sem interpretar HTML. Publicar antes de vencer retorna 409. Repetir o mesmo nome é idempotente; trocar o nome depois da publicação retorna 409. Use o ID privado da sessão para publicar durante suas 24 horas de validade.

GET /themes/{theme}/daily/today/leaderboard retorna theme, date, total e entries com position, result_id, player_name, duration_ms, attempts e completed_at. Mostra os primeiros 100 resultados nomeados do tabuleiro de hoje, segundo GAME_TIMEZONE. Ordenação: menor tempo, menos tentativas, conclusão mais antiga e ID do resultado. Um tabuleiro ainda não publicado retorna 404; tema desconhecido retorna 400.

Treinos e desafios de outras datas têm seus resultados salvos, mas não aparecem no ranking de hoje. A limpeza de sessões expiradas não apaga resultados. O resultado guarda um hash do token da sessão; o leaderboard nunca expõe esse token nem as respostas.

Sem login, há um resultado por sessão, não uma identidade verificada por pessoa. Nomes podem se repetir e um jogador pode criar novas sessões. O cronômetro começa na criação da sessão, mas a consulta pública de tabuleiros permite conhecer as categorias antes desse instante.
