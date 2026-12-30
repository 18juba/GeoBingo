# Arquitetura do backend

O GeoBingo usa um monólito modular em Go, um PostgreSQL compartilhado e Redis opcional para cache. API, worker e ferramentas administrativas são executáveis da mesma aplicação. A instalação atual pode continuar com uma API e um worker, sem balanceador ou réplicas.

## Responsabilidades e dependências

| Módulo | Responsabilidade | Dados sob sua responsabilidade |
|---|---|---|
| `catalog` | Registro dos temas, fatos, entidades, imagens, categorias e administração | `countries`, tabelas `brasileirao_*` e `conmebol_*`, `categories` |
| `catalog/importer` | Validar e importar os arquivos de origem e sincronizar categorias | Mesmos catálogos; preserva as regras existentes de importação |
| `boards` | Gerar, congelar, publicar, consultar e validar tabuleiros | `daily_boards` e seu cache público |
| `boards/jobs` | Recuperação e geração diária agendada | Usa os casos de uso de `boards` |
| `gameplay` | Criar e retomar partidas, responder, concluir e publicar resultados | `game_sessions`, `leagues`, `player_activity` e gravações em `game_results` |
| `ranking` | Consultar a classificação dos desafios diários | Projeção de leitura dos resultados publicados em `game_results` |
| `reminders` | Guardar inscrições e enviar o lembrete diário (Web Push) | `push_subscriptions`; lê `game_results` para pular quem já jogou |

Os módulos não importam implementações de outros módulos. O consumidor declara as interfaces de que precisa; `internal/app/modules.go` conecta essas interfaces às implementações concretas:

- `boards` recebe um catálogo para geração e normalização das respostas.
- `gameplay` recebe o catálogo, um leitor de tabuleiros e o calendário do jogo.
- `ranking` recebe a validação dos temas, um leitor de tabuleiros e o mesmo calendário.
- Os repositórios PostgreSQL atendem somente ao módulo a que pertencem. O antigo repositório único da aplicação foi removido.

O ranking consulta uma projeção das tabelas de resultados, sem controlar o ciclo de vida das partidas. Essa dependência de leitura é intencional neste monólito. A conclusão da sessão e a criação do resultado permanecem juntas em `gameplay` para garantir uma única transação.

`internal/engine` contém a mecânica comum, independente do tema e do banco. `internal/models` mantém os tipos compartilhados e o contrato JSON existente. `internal/game` contém valores de entrada e calendário. Novos detalhes internos de um módulo devem permanecer nele, sem transformar esses pacotes compartilhados em depósitos de regras específicas.

`internal/handler` e `internal/server` adaptam HTTP aos casos de uso. Entidades, tabuleiros, partidas e rankings possuem handlers próprios. Conexões, cache e observabilidade são infraestrutura compartilhada e não importam módulos de negócio.

O teste `internal/architecture_test.go` verifica a direção dessas dependências.

## Estado das partidas

O PostgreSQL é a fonte da verdade para:

- Token da sessão e expiração.
- Snapshot privado com as respostas aceitas.
- Matriz preenchida, tentativas e vitória.
- Início, conclusão e duração da partida.
- Resultado e nome publicado no ranking.

Nenhum desses dados fica em mapas, timers ou locks locais ao processo. Cada requisição carrega o estado necessário do banco. O token já utilizado pelo frontend identifica a mesma sessão em qualquer instância.

O estado local permitido é operacional: configuração, registro dos temas, pools de conexão, métricas e intervalo de espera após falha do Redis. Sua perda não remove progresso nem altera as respostas válidas.

## Concorrência e resultados

Uma resposta abre uma transação e bloqueia a linha da sessão com `SELECT FOR UPDATE`. A mecânica valida a resposta contra o snapshot congelado, atualiza a matriz e as tentativas e, em caso de vitória, grava o resultado antes de confirmar a transação. A restrição de unicidade do resultado continua protegendo contra duplicação.

A publicação do nome também usa transação. Repetir a publicação com o mesmo nome continua permitido; tentar outro nome após publicar continua retornando conflito. As regras existentes de tentativas, célula ocupada, resposta repetida e partida encerrada foram preservadas.

Essas garantias pertencem ao banco, inclusive quando requisições concorrentes chegam a processos diferentes. O teste `internal/integration/stateless_test.go` usa pools, módulos e roteadores independentes para verificar continuidade, concorrência e retomada nos três temas, tanto no diário quanto no treino, sem Redis.

O contrato atual não possui uma chave de idempotência por requisição. Uma nova tentativa HTTP de resposta incorreta ainda pode contar outra tentativa, conforme o comportamento existente. A modularização não altera essa regra; idempotência de transporte seria uma evolução própria do contrato.

## Tabuleiros, cache e importação

O worker continua gerando os desafios de hoje/amanhã e executando o agendamento existente. A unicidade por tema/data e os snapshots imutáveis são preservados. Atualizar fatos ou categorias afeta tabuleiros futuros, sem reescrever partidas existentes.

O Redis mantém somente a representação pública do tabuleiro. Sessões e validações com soluções privadas consultam o PostgreSQL. A indisponibilidade do cache permite continuar pelo banco; a lista de datas publicadas continua sendo consultada diretamente para refletir novas publicações.

O comando único `-seed` continua importando países, Brasileirão e CONMEBOL. Os importadores foram movidos para `catalog/importer`; validações, identidades, upserts, imagens personalizadas e migrations permanecem com o mesmo comportamento.

## Operação atual e futuras réplicas

Não há alterações na infraestrutura, dependências Go, rotas, corpos JSON, códigos HTTP, flags ou variáveis de ambiente. Esta refatoração não requer novas migrations nem repetir o seed. API e worker precisam ser recompilados para usar a nova organização.

Para adicionar réplicas da API no futuro, cada processo deve usar o mesmo PostgreSQL, as mesmas configurações de temas e fuso horário e acesso equivalente ao Redis, quando habilitado. Não será necessário afinidade de sessão nem transferir partidas entre processos. A distribuição do tráfego e o orçamento total de conexões ao banco serão decisões de infraestrutura dessa etapa.

A possibilidade de compartilhar sessões entre instâncias não é uma promessa de capacidade de carga. Quantidade de réplicas, limites de conexão e eventuais otimizações de consulta devem ser decididos a partir de medições.

## Validação

Execute `go test -count=1 ./...` e `go vet ./...` dentro de `backend`. Para exercitar PostgreSQL e Redis, use o Compose de testes na raiz; testes sem as variáveis de conexão correspondentes são ignorados.

Os testes existentes continuam cobrindo os temas, migrations históricas, snapshots, regras de resposta, seed, imagens, ranking e cache. Os novos testes protegem os limites dos módulos e a continuidade das partidas entre instâncias.
