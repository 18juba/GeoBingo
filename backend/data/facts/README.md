# Curadoria e Auditoria de Curiosidades (`entity_facts`)

O GeoBingo suporta duas origens de curiosidades na tabela `entity_facts`:

- **`derived`**: fatos objetivos gerados automaticamente pelo `go run . -seed` a partir de `countries.json` (capital, fronteiras, idiomas, moedas, fusos horários, sentido de direção, área, população, DDI/domínio, litoral). São idempotentes e **nunca sobrescrevem** curiosidades curadas.
- **`curated`**: curiosidades culturais, históricas, naturais e geográficas redigidas e revisadas com fontes verificadas.

## Pipeline de curadoria por região

Os arquivos editoriais ficam agrupados por região em `backend/data/facts/curated/<regiao>.json` (com os 3 idiomas lado a lado e campo obrigatório `sources` para auditoria factual) e são compilados no arquivo final `backend/data/facts/geography.curated.json` importado pelo backend.

1. **Coletar dossiês offline (Wikidata + Wikipedia + catálogo local):**
   ```powershell
   Set-Location countries_data
   python -m src.facts_collect --continent "South America"
   ```
   Os dossiês brutos são salvos em `countries_data/data/facts_dossiers/` (ignorado pelo Git) para pesquisa editorial. Nunca copie texto literal da Wikipedia — reescreva em frases originais curtas (80–220 caracteres).

2. **Editar ou criar o lote regional em `backend/data/facts/curated/<regiao>.json`.**

3. **Validar e compilar `backend/data/facts/geography.curated.json`:**
   ```powershell
   Set-Location countries_data
   python -m src.facts_build --stats
   python -m src.facts_build --check
   ```

## Fluxo de auditoria e importação no PostgreSQL

1. **Exportar estado atual para revisão:**
   ```powershell
   Set-Location backend
   go run ./cmd/admin -command export-facts -theme geography -locale pt-BR > facts-pt-BR.json
   ```
2. **Ver relatório de cobertura:**
   ```powershell
   go run ./cmd/admin -command audit-facts -theme geography
   ```
3. **Importar/atualizar curiosidades curadas (use `-dry-run` primeiro):**
   ```powershell
   go run ./cmd/admin -command import-facts -theme geography -file data/facts/geography.curated.json -dry-run
   go run ./cmd/admin -command import-facts -theme geography -file data/facts/geography.curated.json
   ```

## Regras de validação

- `locale`: `pt-BR`, `en-US` ou `es-ES` (paridade obrigatória entre os 3 idiomas).
- `fact_key`: chave estável por país no formato `curated-<slug>` (ex.: `curated-amazon`, `curated-uyuni`).
- `status`: `draft` (em revisão, não exibido no jogo), `approved` (exibido) ou `rejected` (oculto).
- `fact_text`: entre 35 e 260 caracteres no pipeline editorial (limite do banco: 500), frase única com pontuação final e sem marcações de wiki.
- `spoiler_tags`: tags opcionais das pistas relacionadas (ex.: `["continent:South America", "borders"]`).
- `sources` (nos arquivos de `curated/`): URLs de verificação factual (Wikidata/Wikipedia), removidas automaticamente na compilação do `geography.curated.json`.

Durante o `go run . -seed`, `backend/data/facts/geography.curated.json` é importado automaticamente quando presente (ou via `CURATED_FACTS_JSON_PATH`).
