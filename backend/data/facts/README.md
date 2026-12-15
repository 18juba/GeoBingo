# Curadoria e Auditoria de Curiosidades (`entity_facts`)

O GeoBingo suporta duas origens de curiosidades na tabela `entity_facts`:

- **`derived`**: fatos objetivos gerados automaticamente pelo `go run . -seed` a partir de `countries.json` (capital, fronteiras, idiomas, moedas, fusos horários, sentido de direção, área, população, DDI/domínio, litoral, governo). São idempotentes e **nunca sobrescrevem** curiosidades curadas.
- **`curated`**: curiosidades culturais, históricas e geográficas escritas/revisadas manualmente.

## Fluxo de auditoria

1. **Exportar estado atual para revisão:**
   ```powershell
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

- `locale`: `pt-BR`, `en-US` ou `es-ES`.
- `fact_key`: chave estável por país/idioma (ex.: `curated-1`, `culture-1`).
- `status`: `draft` (em revisão, não exibido no jogo), `approved` (exibido) ou `rejected` (oculto).
- `fact_text`: entre 1 e 500 caracteres.
- `spoiler_tags`: tags opcionais das pistas relacionadas (ex.: `["landlocked", "currency:EUR"]`).

Durante o `go run . -seed`, defina `CURATED_FACTS_JSON_PATH` se quiser importar automaticamente um arquivo curado após o seed derivado.
