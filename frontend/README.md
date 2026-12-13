# Nuxt Minimal Starter

Look at the [Nuxt documentation](https://nuxt.com/docs/getting-started/introduction) to learn more.

## Setup

Make sure to install dependencies:

```bash
# npm
npm install

# pnpm
pnpm install

# yarn
yarn install

# bun
bun install
```

## Development Server

Start the development server on `http://localhost:3000`:

```bash
# npm
npm run dev

# pnpm
pnpm dev

# yarn
yarn dev

# bun
bun run dev
```

## Production

Build the application for production:

```bash
# npm
npm run build

# pnpm
pnpm build

# yarn
yarn build

# bun
bun run build
```

Locally preview production build:

```bash
# npm
npm run preview

# pnpm
pnpm preview

# yarn
yarn preview

# bun
bun run preview
```

Check out the [deployment documentation](https://nuxt.com/docs/getting-started/deployment) for more information.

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

O backend não foi modificado. Configure as variáveis privadas do Nuxt conforme `.env.example`:

- `NUXT_GAME_API_BASE`: origem da API (padrão `http://127.0.0.1:8080`). Se Nuxt estiver em container, use a origem interna acessível a ele, por exemplo `http://backend:8080`.
- `NUXT_GAME_TIMEZONE`: mesmo fuso de `GAME_TIMEZONE` no backend, padrão `America/Sao_Paulo`.

Estas configurações não são públicas nem devem usar `NUXT_PUBLIC_`. O navegador acessa somente `/api/game/*` na mesma origem; o servidor Nuxt faz as chamadas ao Go sem encaminhar cookies ou Authorization do navegador. Não são necessários CORS nem acesso do navegador ao PostgreSQL/Redis. O frontend exige execução do servidor Nuxt, inclusive quando as páginas são pré-renderizadas.

| Fluxo | API existente |
| --- | --- |
| Cartela do dia | `GET /boards/geography/today` |
| Datas disponíveis | `GET /boards/geography/dates` |
| Cartela anterior e partida por data | `GET /boards/geography/{date}` |
| Envio completo | `POST /boards/geography/{date}/validate` |
| Resultados por casa após o envio | `POST /boards/geography/{date}/guesses` (nove respostas enviadas, chamadas somente pelo servidor Nuxt após validar a matriz completa) |
| Verificação de conexão | `GET /health/live` (somente disponibilidade é devolvida) |

A API de validação completa devolve apenas `won`. Para manter as cores e os rótulos de resultado por casa, o adaptador consulta `guesses` somente após o envio completo. Não existe rota pública de proxy para validar uma casa avulsa. Payloads são limitados a 4 KiB e a nove identificadores ISO3 únicos conhecidos. Destinos/caminhos são fixos; redirecionamentos, envio entre origens, respostas parciais e resultados inconsistentes são rejeitados. Somente campos públicos de cartela/resultado são devolvidos; regras internas, candidatos, IDs de banco, headers, corpos de erro e URLs de infraestrutura são descartados. Datas futuras não são expostas pelo adaptador. Falhas de rede preservam a cartela preenchida e permitem novo envio.

`bun run sync:countries` extrai de `backend/countries.json` apenas o catálogo público de nomes, códigos ISO2/ISO3, continente, capital e existência da bandeira local. Não inclui predicados, soluções nem dados de validação no bundle do navegador. Execute após atualizar os dados de países do backend. As pistas reais e sua ordem vêm da API; não há cartela ou validador local de fallback. Se o tabuleiro não tiver sido gerado pelo worker, a interface informa sua indisponibilidade.

Não existem endpoints de ranking nem de reportes no Go. O ranking continua identificado como local ao dispositivo; os reportes continuam no endpoint Nuxt existente, com armazenamento privado. Nomes de jogador e tempos não são enviados ao Go.

Os endpoints originais do Go não possuem autenticação de partida e `guesses` permite consultas individuais diretas. O adaptador não altera essa propriedade do backend. Na implantação, mantenha a API Go acessível pela rede privada do servidor Nuxt; expor a porta Go diretamente permite contornar o fluxo de envio do frontend. Resultados do histórico local não constituem um ranking global confiável.

### Testes de integração

Quando não houver uma API Go e banco de testes disponíveis, execute `node tests/support/backend-fixture.mjs` em um terminal de testes, e inicie o Nuxt apontando `NUXT_GAME_API_BASE=http://127.0.0.1:8080`. A fixture implementa somente os contratos HTTP usados nos testes, escuta em loopback e nunca é importada pela aplicação. Não a execute ao mesmo tempo que a API real nessa porta.

`bun run test:api` verifica projeção dos dados públicos, isolamento de credenciais, erros genéricos, bloqueio de datas futuras/rotas avulsas, limite do corpo e fluxo das cartelas anteriores. `bun run test:e2e` verifica envio completo, preservação de respostas em falha da API, idiomas, foco, leitura e resultado nos layouts móvel/desktop; usa a mesma fixture controlada. Esses testes não substituem uma verificação com PostgreSQL/Redis e a API Go real em execução.
