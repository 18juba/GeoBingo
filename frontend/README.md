# GeoBingo Frontend (Nuxt 4 + Nitro BFF)

Interface web do GeoBingo e camada BFF em Nitro responsável por isolar o navegador da API Go, proteger tokens de sessão em cookies `HttpOnly` e validar contratos públicos sem expor respostas antes do envio.

## Scripts principais

Execute na pasta `frontend/`:

```powershell
bun install          # Instala dependências
bun run dev          # Servidor de desenvolvimento em http://localhost:3000
bun run typecheck    # Verificação de tipos com nuxt typecheck (vue-tsc)
bun run test         # Testes unitários de contrato, i18n, busca e dicas
bun run test:api     # Testes de integração HTTP do BFF Nitro
bun run test:e2e     # Testes E2E de navegador (Playwright)
bun run build        # Build de produção (.output/server/index.mjs)
bun run preview      # Preview local do build de produção
bun run sync:countries # Sincroniza app/utils/board-countries.json a partir de backend/countries.json
```

## Idiomas, acessibilidade e envio

- `app/i18n/messages.ts` centraliza PT/EN/ES. `useI18n` traduz a interface sem remontar a partida. As preferências de interface e voz são independentes e persistidas em `geobingo-settings`; códigos antigos `en`/`es` são migrados.
- `app/utils/countries.ts` usa nomes regionais do Intl e aliases dos três idiomas. A seleção e a validação usam códigos de país, preservando as respostas ao trocar o idioma.
- `app/utils/game-rules.ts` usa somente as pistas públicas para produzir dicas. A validação ocorre no backend somente após Enviar cartela. O assistente não recebe respostas nem capitais. Antes do envio, DOM, nomes acessíveis e imagens não indicam correção.
- `ScreenReaderHost`, `useScreenReader` e `AccessibilityTools` oferecem leitura da tela/modal atual, foco, campos e mudanças anunciadas. Ler, pausar/continuar, parar e repetir funcionam também dentro dos modais. Conteúdo oculto e dados internos não são narrados. A voz depende da Web Speech API e das vozes instaladas no navegador/sistema; a marcação semântica e os modais com foco contido continuam disponíveis aos leitores nativos.
- `ReportProblem` e `ReportForm` reutilizam o fluxo na home e na partida. O modal não navega nem altera a cartela. A rota `/reportar` também reutiliza o formulário.

### Armazenamento dos reportes

`server/api/reports.post.ts` valida e persiste reportes em `.data/reports/reports.jsonl`, fora dos arquivos públicos. Só retorna 201 após gravar; falhas retornam erro e preservam os campos. Configure `NUXT_REPORTS_DIRECTORY` com um diretório privado gravável em volume persistente na implantação. Esse endpoint exige o servidor Nuxt (`bun run build` e `node .output/server/index.mjs`); hospedagem exclusivamente estática precisa disponibilizar a mesma API.

### Verificação

`bun run test` executa os testes de contratos da API, catálogo público, dicas, traduções e aliases. `bun run test:e2e` executa os fluxos no navegador com o servidor iniciado em `http://127.0.0.1:3015` (`bun run dev --port 3015`). Os testes de navegador requerem Playwright e Chromium instalados no ambiente; `PLAYWRIGHT_MODULE` pode apontar para uma instalação existente e `TEST_BROWSER_CHANNEL=msedge` permite usar Edge. `TEST_BASE_URL` troca a URL; `TEST_SCREENSHOTS` habilita capturas.

Os fluxos cobrem 1280/360 px, neutralidade antes do envio, resultados após envio, dicas repetidas, foco e teclado, leitura e seus controles, idiomas independentes/persistidos, reporte real sem perda de respostas e botões de saída lado a lado. A API de voz é instrumentada somente nos testes para observar a narração; a aplicação usa a API nativa. A qualidade sonora e a interoperabilidade com NVDA/VoiceOver precisam de avaliação manual nesses ambientes.

## Integração com a API Go existente

Para usar a API local, copie `frontend/.env.example` para `frontend/.env` caso o arquivo ainda não exista. O endereço e o fuso do exemplo correspondem aos padrões do Compose. O `.env` da raiz configura os serviços do Docker Compose.

Variáveis privadas do Nuxt:

- `NUXT_GAME_API_BASE`: origem da API (padrão `http://127.0.0.1:8080`). Se Nuxt estiver em container, use a origem interna acessível a ele, por exemplo `http://backend:8080`.
- `NUXT_GAME_TIMEZONE`: mesmo fuso de `GAME_TIMEZONE` no backend, padrão `America/Sao_Paulo`.
- `NUXT_APP_ORIGIN`: origem pública canônica usada na verificação `sameOrigin` quando servido atrás de reverse proxy (ex.: `https://geobingo.example.com`).
- `NUXT_TRUST_PROXY`: habilita leitura de `X-Forwarded-Proto`/`X-Forwarded-Host`/`X-Forwarded-For` quando atrás de proxy confiável.
- `NUXT_COOKIE_SECURE`: sobrescreve explicitamente a flag `Secure` do cookie de sessão (`true`/`false`).
- `NUXT_REPORTS_DIRECTORY`: diretório privado gravável para `reports.jsonl` (com limite de tamanho e rotação automática).

Estas configurações não são públicas nem devem usar `NUXT_PUBLIC_`. O navegador acessa somente `/api/game/*` na mesma origem; o servidor Nuxt faz as chamadas ao Go propagando `X-Request-ID` sem encaminhar cookies ou `Authorization` do navegador. Não são necessários CORS nem acesso do navegador ao PostgreSQL/Redis. O frontend exige execução do servidor Nuxt, inclusive quando as páginas são pré-renderizadas.

| Fluxo | Endpoint Go usado pelo Nuxt |
| --- | --- |
| Histórico por tema | `GET /themes/{theme}/daily/dates` |
| Início do diário ou treino | `POST /themes/{theme}/sessions` |
| Retomada da partida | `GET /sessions/{id}` |
| Submissão atômica das nove respostas | `POST /sessions/{id}/submit`, chamado pelo Nuxt após validar a matriz completa |
| Publicação no ranking diário | `POST /sessions/{id}/result`, chamado automaticamente em vitórias diárias |
| Pesquisa de entidades (países/clubes) | `GET /themes/{theme}/entities` |
| Ranking diário | `GET /themes/{theme}/daily/today/leaderboard` |
| Verificação de conexão | `GET /health/live` |

O histórico carrega apenas as datas disponíveis para o tema. As pistas são entregues após iniciar ou retomar uma partida. O Nuxt mantém o identificador da sessão em cookie `HttpOnly`, com `SameSite=Strict` e `Secure` quando servido por HTTPS. O navegador recebe uma referência derivada para detectar quando outra aba substituiu a partida daquele tema. As escolhas ainda não enviadas ficam na própria aba e são restauradas ao recarregar a mesma sessão. O envio exige nove opções distintas e válidas no catálogo. O servidor valida as nove casas atomicamente em transação única, encerra a sessão (vitória ou derrota em modo somente-leitura) e devolve os resultados e a duração calculada pelo Go.

Em vitórias do desafio diário, o nome informado na tela inicial é publicado automaticamente no ranking via `POST /api/game/session/result`. O endpoint de reportes continua no Nuxt com validação estrita, rate limiting e rotação de arquivo.

Os controles do Nuxt protegem o fluxo público do site. Em produção, mantenha Go, PostgreSQL e Redis na rede privada do Nuxt. O Compose de desenvolvimento publica as portas desses serviços no host por padrão.

`bun run sync:countries` extrai de `backend/countries.json` o catálogo público de nomes, códigos, continente, capital e disponibilidade de bandeira. Execute após atualizar os dados de países do backend.

### Testes de integração

Quando não houver uma API Go e banco de testes disponíveis, execute `node tests/support/backend-fixture.mjs` em um terminal de testes, e inicie o Nuxt apontando `NUXT_GAME_API_BASE=http://127.0.0.1:8080`. A fixture implementa somente os contratos HTTP usados nos testes, escuta em loopback e nunca é importada pela aplicação. Não a execute ao mesmo tempo que a API real nessa porta.

`bun run test:api` verifica projeção dos dados públicos, isolamento de credenciais, erros genéricos, bloqueio de datas futuras/rotas avulsas, limite do corpo e fluxo das cartelas anteriores. `bun run test:e2e` verifica envio completo, preservação de respostas em falha da API, idiomas, foco, leitura e resultado nos layouts móvel/desktop; usa a mesma fixture controlada. Esses testes não substituem uma verificação com PostgreSQL/Redis e a API Go real em execução.
