# Guia de Contribuição — GeoBingo

Guia direto para pessoas e agentes de IA que editam o GeoBingo. Prioriza identidade visual consistente, telas limpas e sutis, código enxuto, fronteiras arquiteturais rígidas e histórico Git legível.

Para subir a stack local, portas e variáveis de ambiente padrão (`.env.docker.example`), veja o [README.md](README.md).

## Stack e fluxo

- **Backend (`backend/`):** Go `1.26.5`, PostgreSQL (`pgx/v5`), Redis (`go-redis/v9`), `golang-migrate`, `cron/v3`.
- **Binários:** API principal (`backend/main.go`), `cmd/admin` (`geobingo-admin`), `cmd/migrate` e `cmd/worker`.
- **Frontend (`frontend/`):** Nuxt `4.6`, Vue `3.5`, Tailwind CSS `4`, Nuxt UI `4`, GSAP `3`, TypeScript `5.9`, Bun (testes e scripts).
- **Ícones:** exclusivamente `@iconify-json/pixelarticons` (Lucide foi removido).
- **Temas ativos:** `geography`, `football_brasileirao`, `football_conmebol`.

```text
Navegador (Vue) ──▶ BFF (Nitro em frontend/server/api/game/) ──▶ API Go (:8080) ──▶ PostgreSQL / Redis
```

O navegador nunca fala diretamente com a API Go. O **BFF (Backend for Frontend)** guarda os tokens da sessão e do jogador anônimo em cookies `HttpOnly` + `SameSite=Strict`, aplica rate limit e validações de origem, e projeta somente campos públicos antes de devolver ao cliente.

## Mapa rápido: onde mexer

| Tarefa | Arquivos principais |
| --- | --- |
| Nova rota HTTP no backend | `backend/internal/handler/`, `internal/handler/errors.go`, `internal/server/server.go`, `internal/app/modules.go` |
| Novo caso de uso entre módulos | Interface no consumidor em `internal/modules/<domínio>/` + wiring em `internal/app/modules.go` |
| Nova tabela ou coluna | Par sequencial em `backend/db/migrations/` (próxima: `000023_<nome>.{up,down}.sql`) |
| Nova rota ou contrato BFF | `frontend/server/api/game/...`, `frontend/server/utils/game-api.ts`, `frontend/shared/game-contract.ts`, `frontend/app/composables/useGameApi.ts`, `frontend/tests/contract.test.ts`, `frontend/tests/support/backend-fixture.mjs` |
| Nova categoria ou dica conceitual | Migration `.up`/`.down`, `backend/internal/modules/catalog/`, `frontend/app/utils/game-rules.ts`, `frontend/app/i18n/messages.ts`, `frontend/tests/game.test.ts` |
| Curiosidades de países (`entity_facts`) | `backend/internal/modules/catalog/facts.go`, `importer/facts_seeder.go`, `backend/data/facts/README.md`, `frontend/app/composables/useEntityFacts.ts` |
| Correção de dados dos países | `countries_data/src/corrections.py`, `countries_data/tests/test_pipeline.py` (passos em `countries_data/README.md`) e depois `bun run sync:countries` |
| Novo texto visível | `frontend/app/i18n/messages.ts` (`pt-BR`, `en-US`, `es-ES`) |
| Novo modal, botão, campo ou ajuste visual | `frontend/app/assets/css/main.css`, primitivos em `frontend/app/components/ui/` e componentes base em `frontend/app/components/` |

## Arquivos de referência (padrão do projeto)

- **Módulo Go com interface desacoplada:** [service.go](backend/internal/modules/gameplay/service.go) e [facts.go](backend/internal/modules/catalog/facts.go)
- **Handler HTTP e erros:** [session_handler.go](backend/internal/handler/session_handler.go) e [errors.go](backend/internal/handler/errors.go)
- **Rota BFF validada:** [submit.post.ts](frontend/server/api/game/session/submit.post.ts) e [guess.post.ts](frontend/server/api/game/session/guess.post.ts)
- **Design system (`components/ui/`):** [Input.vue](frontend/app/components/ui/Input.vue), [Panel.vue](frontend/app/components/ui/Panel.vue), [Chip.vue](frontend/app/components/ui/Chip.vue), [Switch.vue](frontend/app/components/ui/Switch.vue)
- **Modal, semântica e teclado:** [GameSetup.vue](frontend/app/components/GameSetup.vue) e [GameDialog.vue](frontend/app/components/GameDialog.vue)
- **Testes e fixture E2E:** [contract.test.ts](frontend/tests/contract.test.ts), [game.test.ts](frontend/tests/game.test.ts) e [backend-fixture.mjs](frontend/tests/support/backend-fixture.mjs)

## Arquitetura e fronteiras

### Backend (`backend/internal/`)
- Os módulos de negócio ficam em `internal/modules/{catalog,boards,gameplay,ranking,reminders}`.
- **Fronteiras obrigatórias (`TestModuleBoundaries` em `backend/internal/architecture_test.go`):**
  - Um módulo **não** importa outro módulo diretamente; defina interfaces pequenas no consumidor e conecte em `internal/app/modules.go`.
  - `internal/engine`, `internal/models` e `internal/game` não podem depender de aplicação ou infraestrutura.
  - `internal/database` e `internal/cache` não podem importar módulos de negócio.
- Migrations sempre em par `.up.sql` + `.down.sql` com numeração sequencial.
- Seeds e importações em lote devem ser idempotentes, transacionais e usar `pg_advisory_xact_lock`.

### Frontend e BFF (`frontend/`)
- Toda entrada e saída passa por `frontend/shared/game-contract.ts` e `frontend/server/utils/game-session.ts`.
- Em `server/api/game/...`, valide origem (`sameOrigin`), `Content-Type`, parâmetros e rate limit.
- **Não** importe `#shared/*` dentro de `frontend/app/utils/*.ts`, pois `bun test` importa esses utilitários fora do runtime do Nuxt.
- Sempre que alterar contrato HTTP ou rotas BFF, atualize `frontend/tests/contract.test.ts` e `frontend/tests/support/backend-fixture.mjs`.

### Integridade das partidas e curiosidades
- **Desafio diário (`daily`):** validação estritamente atômica via `POST /sessions/{id}/submit`. O BFF bloqueia `/api/game/session/guess` no modo diário (`403`) para proteger o ranking.
- **Tentativa oficial:** só a primeira cartela do dia de cada jogador vale para ranking, ligas, raridade e comparação (`official`). As seguintes são treino. O jogador é anônimo: o BFF envia o cookie `geobingo-player` como `X-Player` e o backend guarda apenas o hash.
- **Partidas em paralelo:** cada modo (`daily`, `practice`, `challenge`) tem sua própria sessão. Começar um treino não apaga o diário em andamento.
- **Sequência:** conta quem termina a cartela no próprio dia, ganhando ou perdendo.
- **Raridade e comparação:** ficam ocultas até a cartela ter 20 jogadores.
- **Nomes:** pedidos somente ao publicar. Nomes ofensivos retornam `422` (`gameplay/names.go`).
- **Treino (`practice`):** valida casa a casa via `POST /api/game/session/guess`, trava células corretas em verde e dispara curiosidades ao acertar.
- **Curiosidades (`entity_facts`):**
  - Fatos `derived` gerados por `go run . -seed` **nunca** sobrescrevem linhas `curated` nem o `status` revisado (`draft` | `approved` | `rejected`).
  - `GET /sessions/{id}/facts` libera fatos apenas para casas já validadas (treino em andamento) ou após o fim da partida (em derrota, apenas casas corretas).
  - `GET /sessions/{id}/preview-facts` libera apenas curiosidades `curated` para a partida ativa (excluindo `derived` e removendo `spoiler_tags` da resposta).
  - Variáveis úteis: `CURATED_FACTS_JSON_PATH` (importação automática no `-seed`) e `TEST_DATABASE_URL` (testes de integração PostgreSQL).

## Identidade visual e UX

O objetivo é uma interface **pixel art escura, limpa, sutil e direta ao ponto**.

- **Menos texto, mais clareza:** evite parágrafos explicativos, subtítulos redundantes e banners que repetem o óbvio. Prefira rótulos curtos e indicadores objetivos (ex.: `3/9`, `Fácil`, `Média`, `Difícil`).
- **Tipografia:**
  - `Jersey 15` (`--font-display` / `--font-sans` / `--font-body` / `--font-mono`) em todo o jogo, sempre com `font-weight: 400` (`font-normal`) e sem `system-ui` ou negrito sintetizado.
- **Tokens (`frontend/app/assets/css/main.css`):** reutilize `@theme static` em vez de cores arbitrárias:
  - Superfícies: `--color-bg-deep`, `--color-surface`, `--color-surface-elevated`, `--color-surface-card`, `--color-surface-hover`, `--color-surface-hover-strong`, `--color-surface-input`, `--color-surface-tile`, `--color-surface-tile-active`.
  - Bordas e texto: `--color-border-subtle`, `--color-border-panel`, `--color-border-strong`, `--color-border-input`, `--color-ink`, `--color-ink-soft`, `--color-ink-muted`, `--color-ink-subtle`, `--color-placeholder`, `--color-ink-primary`, `--color-overlay-hover`.
  - Ações e estados: `--color-primary`, `--color-primary-hover`, `--color-accent`, `--color-accent-bg`, `--color-accent-soft`, `--color-focus`, `--color-success-{bg,border,ink}`, `--color-warning-{bg,border,ink}`, `--color-danger-{bg,border,ink}`.
- **Dificuldades semânticas (`GameSetup.vue`):** `any` (`neutral`), `easy` (`success`), `medium` (`warning`), `hard` (`danger`) via `UiChip`.
- **Ícones e bandeiras:** use apenas `@iconify-json/pixelarticons` (ex.: `i-pixelarticons-settings-cog`). Bandeiras priorizam os PNGs locais pixelizados (`/images/board/<code>.png`) com `image_url` do backend apenas como fallback.

### Biblioteca de componentes (use sempre antes de criar markup cru)

Primitivos auto-importados de `frontend/app/components/ui/`:

| Componente | Uso | Principais props / variantes |
| --- | --- | --- |
| `UiPanel` | Cards, contêineres e seções | `as`, `variant` (`default`, `strong`, `elevated`, `subtle`, `showcase`), `padding` (`none`, `sm`, `md`, `lg`) |
| `UiInput` | Inputs de texto, busca e links readonly | `variant` (`default`, `accent`, `search`), `size` (`sm`, `md`, `lg`), `font` (`display`, `body`), `leadingIcon`, `clearable`, `invalid`; expõe `focus()` e `select()` |
| `UiTextarea` | Campos multilinha | `invalid`, `rows`; expõe `focus()` |
| `UiChip` | Pills de filtro, abas, tema e dificuldade | `active`, `tone` (`accent`, `neutral`, `success`, `warning`, `danger`), `size` (`sm`, `md`) — caller define `role` e `aria-pressed`/`aria-selected`/`aria-checked` |
| `UiBadge` | Contadores, status curtos e raridade | `tone` (`neutral`, `accent`, `success`, `warning`, `danger`), `size` (`xs`, `sm`, `md`) |
| `UiCallout` | Caixas sutis de curiosidade, feedback ou alerta | `as` (`div`, `p`, `li`), `tone` (`default`, `accent`, `success`, `warning`, `danger`), `label` |
| `UiSwitch` | Controles liga/desliga (`role="switch"`) | `v-model`, `id`, `disabled`, `labelOn`, `labelOff` |
| `UiIconButton` | Botões/links quadrados só com ícone `pixelarticons` | `icon`, `label`, `to`, `variant` (`ghost`, `surface`, `accent`), `size` (`sm`, `md`), `active`; expõe `focus()` |
| `UiKbd` | Dicas discretas de atalho de teclado (ocultas no mobile `<= 600px`) | `size` (`xs`, `sm`), `tone` (`muted`, `accent`), `alwaysVisible` |
| `UiNotice` | Mensagens inline de status, carregamento ou erro | `tone` (`muted`, `accent`, `success`, `danger`), `role` |

Componentes base em `frontend/app/components/`: `GameAction` (botões/links de ação, variantes `dialog`, `dialog-primary`, `secondary`, `board`, `board-primary`, `subtle`, `size` `sm`/`md`, expõe `focus()`), `GameDialog`, `ModalDismiss`, `MenuButton`, `DatePicker`, `WorldPage`, `WorldSplit`, `WorldBackLink`, `WorldNotice`, `GameBoard` e `GameAssistant`.

**Regra para agentes:** ao adicionar ou alterar UI, **não** crie `<input>`, `<textarea>`, switches, pills, badges, callouts ou botões quadrados de ícone com classes Tailwind soltas. Use os componentes acima (ou evolua um existente com nova variante/token se o caso realmente se repetir). Exceções intencionais: `input[type="range"]` em `configuracoes.vue` e o `<input>` âncora do popover em `DatePicker.vue`.
- **Decisões de layout estabelecidas:**
  - O triângulo de play (`playIcon` em `MenuButton`) aparece **apenas** no botão **Jogar** do menu principal.
  - O seletor de idioma fica no menu inicial (na linha do ícone de configurações, abaixo dos botões) e em `/configuracoes` — fora de `/game`.
  - Rótulos do menu principal em sentence case: `Cartelas passadas` e `Ranking de hoje`.
  - Mobile (`<= 480px`): cartela sempre em **grid clássico 4×4 compacto** (`grid-cols-[minmax(0,.78fr)_repeat(3,minmax(0,1fr))]`).
  - `DatePicker`: clicar em qualquer área da barra do input abre o calendário sem roubar foco do `<input>`.

## Não faça

- Não crie markup cru para inputs, textareas, switches, badges, chips, callouts, botões de ação ou botões de ícone quando existir componente em `components/ui/` ou `GameAction`.
- Não use hexadecimais soltos quando já houver token semântico em `frontend/app/assets/css/main.css`.
- Não exponha campos internos na API pública ou no BFF (`snapshot`, `cells`, `entity_ids`, `session_key`, `rule_value`), nem encaminhe stacks/erros do banco ou cookies upstream.
- Não chame `/guesses` nem exiba acertos ou fatos `derived` antes da submissão no modo **Diário** (no modo oficial, apenas curiosidades `curated` via `GET /sessions/{id}/preview-facts` em tom neutro).
- Não coloque spoilers em dicas durante a partida (`frontend/tests/flows.e2e.mjs` verifica contra `/Kabul|Brasília|Brasil|Acertou|Tente de novo|combina com/i` e, no leitor de tela, `/Correct|Incorrect|Kabul|Brasília/`).
- Não aplique `image-rendering: pixelated` em URLs remotas (`image_url` fallback).
- Não duplique controles desktop/mobile no DOM; reposicione o mesmo elemento com classes responsivas.
- Não use ícones Lucide, não apague PNGs em `frontend/public/images/board/` e não edite `backend/countries.json` à mão (dados errados se corrigem em `countries_data/`).
- Não adicione textos tutoriais longos em telas ou modais nem deixe código morto/arquivos temporários para trás.
- No Windows PowerShell 5.1, não use `&&` ou `||`; use `;` e cheque `$LASTEXITCODE`.

## Acessibilidade, teclado e animações

- Cartela: setas, `Home`, `End`, `1`–`9`, `Delete`/`Backspace` (limpar casa aberta).
- Atalhos em jogo: `H` para dica, `Ctrl+Enter` / `Cmd+Enter` para enviar no diário.
- Grupos de opções (`radiogroup`): navegação por setas com roving `tabindex`.
- Em modais que movem o foco ao fechar (ex.: `CountrySearch` indo para a próxima casa vazia), use `onCloseFocus` para o `restoreFocus` do diálogo não sobrescrever o destino.
- Use `focus-visible:outline-[3px]` com `--color-focus`, `aria-live="polite"` no assistente e respeite `prefers-reduced-motion` (`motion-safe:` + checagem antes de animações GSAP).

## Internacionalização (i18n)

- Idiomas obrigatórios: `pt-BR` (chave fonte), `en-US` e `es-ES` em `frontend/app/i18n/messages.ts`.
- Toda string visível deve usar `t('...')` e preservar exatamente os mesmos placeholders `{param}` nos três idiomas.

## Código limpo

- Mantenha alterações mínimas e focadas no pedido, com funções coesas e comentários apenas para explicar restrições não óbvias.
- Respeite `.gitattributes` (arquivos `.go` em LF) e rode `gofmt` sempre que editar Go.

## Testes e verificação

### Backend
```powershell
.\backend\check.ps1
```
Executa `gofmt -l .`, `go vet ./...` e `go test -count=1 ./...` (incluindo `TestModuleBoundaries`).

Com PostgreSQL, Redis e catálogos reais:
```powershell
docker compose -p geobingo-tests -f docker-compose.test.yml up --build --abort-on-container-exit --exit-code-from tests
docker compose -p geobingo-tests -f docker-compose.test.yml down
```

### Frontend
```powershell
Set-Location frontend
bun test
bun run typecheck
bun run build
```
Quando o Playwright estiver disponível, rode também `bun run test:e2e` e `bun run test:api`.

### Curadoria de curiosidades (`geobingo-admin`)
```powershell
Set-Location backend
go run ./cmd/admin -command export-facts -theme geography -locale pt-BR > facts-pt-BR.json
go run ./cmd/admin -command audit-facts -theme geography
go run ./cmd/admin -command import-facts -theme geography -file data/facts/geography.curated.json -dry-run
```

## Checklist de pronto

- Escopo mínimo atendido, sem código morto ou arquivos temporários.
- Tokens de cor, primitivos de `components/ui/` e padrões de layout preservados (sem duplicar `<input>`, `<button>`, pills ou cards crus).
- Novas strings adicionadas nos 3 idiomas (`pt-BR`, `en-US`, `es-ES`) e contratos/fixtures atualizados se houve mudança de API/BFF.
- Verificações do backend e/ou frontend executadas, informando claramente o que não pôde rodar (ex.: Docker/Postgres ou Playwright).
- Nenhuma edição manual em `countries.json`, PNGs locais ou regras anti-cheat do modo diário.

## Conventional Commits

Formato curto, no imperativo e em inglês:

```text
<type>(<scope>): <short description>
```

Tipos mais usados: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`.
Escopos principais: `frontend`, `backend` (omitir quando for geral/raiz, como `docs: add contributing guide`).

Exemplos do histórico:
- `feat(frontend): replace Lucide with pixelarticons and move settings to icon`
- `refactor(frontend): simplify modals, color difficulty pills and rename menu items`
- `feat(backend): add entity facts store, seeder, endpoint and admin CLI`
- `feat(frontend): add conceptual hints, country facts and instant practice mode`

Separe commits logicamente por camada (`backend` / `frontend` / `docs`). **Não** faça commits nem `git push` sem pedido explícito.
