package catalog

import (
	"GeoBingo/internal/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

const maxFactTextRunes = 500
const maxFactFileBytes = 10 << 20

var supportedFactLocales = []string{"pt-BR", "en-US", "es-ES"}

func isValidFactLocale(locale string) bool {
	for _, allowed := range supportedFactLocales {
		if locale == allowed {
			return true
		}
	}
	return false
}

func isValidFactStatus(status string) bool {
	switch status {
	case "draft", "approved", "rejected":
		return true
	default:
		return false
	}
}

// FactDefinition is the JSON schema accepted by ImportFacts and geobingo-admin import-facts.
type FactDefinition struct {
	EntityID    string   `json:"entity_id"`
	Locale      string   `json:"locale"`
	FactKey     string   `json:"fact_key"`
	Category    string   `json:"category"`
	FactText    string   `json:"fact_text"`
	Status      string   `json:"status"`
	SpoilerTags []string `json:"spoiler_tags,omitempty"`
}

// FactAuditRow represents one persisted entity_facts record exported for curation.
type FactAuditRow struct {
	ID          int64     `json:"id"`
	Theme       string    `json:"theme"`
	EntityID    string    `json:"entity_id"`
	Locale      string    `json:"locale"`
	FactKey     string    `json:"fact_key"`
	Category    string    `json:"category"`
	FactText    string    `json:"fact_text"`
	Source      string    `json:"source"`
	Status      string    `json:"status"`
	SpoilerTags []string  `json:"spoiler_tags,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// FactBreakdown aggregates entity_facts rows by locale, source, and status.
type FactBreakdown struct {
	Locale string `json:"locale"`
	Source string `json:"source"`
	Status string `json:"status"`
	Count  int    `json:"count"`
}

// FactAuditReport summarizes educational fact coverage for a theme.
type FactAuditReport struct {
	Theme                   string              `json:"theme"`
	TotalFacts              int                 `json:"total_facts"`
	Breakdown               []FactBreakdown     `json:"breakdown"`
	MissingApprovedByLocale map[string][]string `json:"missing_approved_by_locale,omitempty"`
	WithoutCuratedCount     int                 `json:"without_curated_count,omitempty"`
	WithoutCuratedSample    []string            `json:"without_curated_sample,omitempty"`
}

// ListEntityFacts returns approved facts ordered with curated rows ahead of derived rows.
func (r *Service) ListEntityFacts(ctx context.Context, theme, locale string, entityIDs []string) (map[string][]models.EntityFact, error) {
	if _, err := r.domains.Domain(theme); err != nil {
		return nil, err
	}
	if !isValidFactLocale(locale) {
		return nil, fmt.Errorf("locale inválido: %s", locale)
	}
	result := make(map[string][]models.EntityFact)
	if len(entityIDs) == 0 {
		return result, nil
	}

	seen := make(map[string]struct{}, len(entityIDs))
	unique := make([]string, 0, len(entityIDs))
	for _, id := range entityIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		unique = append(unique, trimmed)
	}
	if len(unique) == 0 {
		return result, nil
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, entity_id, category, fact_text, source, spoiler_tags
		FROM entity_facts
		WHERE theme = $1
			AND locale = $2
			AND status = 'approved'
			AND entity_id = ANY($3)
		ORDER BY entity_id, CASE WHEN source = 'curated' THEN 0 ELSE 1 END, id
	`, theme, locale, unique)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar curiosidades: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var fact models.EntityFact
		var tags []string
		if err := rows.Scan(&fact.ID, &fact.EntityID, &fact.Category, &fact.FactText, &fact.Source, &tags); err != nil {
			return nil, fmt.Errorf("erro ao ler curiosidade: %w", err)
		}
		if len(tags) > 0 {
			fact.SpoilerTags = tags
		}
		result[fact.EntityID] = append(result[fact.EntityID], fact)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar curiosidades: %w", err)
	}
	return result, nil
}

// ValidateFactDefinitions normalizes and validates a curated facts batch before persistence.
func ValidateFactDefinitions(theme string, items []FactDefinition) ([]FactDefinition, error) {
	if len(items) == 0 {
		return nil, errors.New("nenhuma curiosidade fornecida")
	}
	normalized := make([]FactDefinition, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for i, raw := range items {
		item := FactDefinition{
			EntityID:    strings.TrimSpace(raw.EntityID),
			Locale:      strings.TrimSpace(raw.Locale),
			FactKey:     strings.TrimSpace(raw.FactKey),
			Category:    strings.TrimSpace(raw.Category),
			FactText:    strings.TrimSpace(raw.FactText),
			Status:      strings.TrimSpace(raw.Status),
			SpoilerTags: normalizeSpoilerTags(raw.SpoilerTags),
		}
		if theme == "geography" {
			item.EntityID = strings.ToUpper(item.EntityID)
		}
		if item.Status == "" {
			item.Status = "draft"
		}
		if item.EntityID == "" {
			return nil, fmt.Errorf("curiosidade %d: entity_id obrigatório", i)
		}
		if !isValidFactLocale(item.Locale) {
			return nil, fmt.Errorf("curiosidade %d (%s): locale inválido %q", i, item.EntityID, item.Locale)
		}
		if item.FactKey == "" || utf8.RuneCountInString(item.FactKey) > 80 {
			return nil, fmt.Errorf("curiosidade %d (%s): fact_key inválido", i, item.EntityID)
		}
		if item.Category == "" || utf8.RuneCountInString(item.Category) > 40 {
			return nil, fmt.Errorf("curiosidade %d (%s): category inválida", i, item.EntityID)
		}
		textLen := utf8.RuneCountInString(item.FactText)
		if textLen == 0 || textLen > maxFactTextRunes {
			return nil, fmt.Errorf("curiosidade %d (%s/%s): fact_text deve ter entre 1 e %d caracteres", i, item.EntityID, item.FactKey, maxFactTextRunes)
		}
		if !isValidFactStatus(item.Status) {
			return nil, fmt.Errorf("curiosidade %d (%s/%s): status inválido %q", i, item.EntityID, item.FactKey, item.Status)
		}
		dupKey := item.EntityID + "|" + item.Locale + "|" + item.FactKey
		if _, exists := seen[dupKey]; exists {
			return nil, fmt.Errorf("curiosidade duplicada: %s", dupKey)
		}
		seen[dupKey] = struct{}{}
		normalized = append(normalized, item)
	}
	return normalized, nil
}

func normalizeSpoilerTags(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		trimmed := strings.TrimSpace(tag)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	if len(out) == 0 {
		return nil
	}
	sort.Strings(out)
	return out
}

// ImportFacts atomically upserts curated facts (always forcing source='curated').
func (r *Service) ImportFacts(ctx context.Context, theme string, items []FactDefinition, dryRun bool) error {
	if _, err := r.domains.Domain(theme); err != nil {
		return err
	}
	validated, err := ValidateFactDefinitions(theme, items)
	if err != nil {
		return err
	}
	if r.db != nil && theme == "geography" {
		if err := r.ensureCountriesExist(ctx, validated); err != nil {
			return err
		}
	}
	if dryRun {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação de curiosidades: %w", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('geobingo:seed:facts'))`); err != nil {
		return fmt.Errorf("erro ao adquirir lock de curiosidades: %w", err)
	}
	const upsertSQL = `
		INSERT INTO entity_facts (
			theme, entity_id, locale, fact_key, category, fact_text, source, status, spoiler_tags
		) VALUES ($1, $2, $3, $4, $5, $6, 'curated', $7, $8)
		ON CONFLICT (theme, entity_id, locale, fact_key) DO UPDATE SET
			category = EXCLUDED.category,
			fact_text = EXCLUDED.fact_text,
			source = 'curated',
			status = EXCLUDED.status,
			spoiler_tags = EXCLUDED.spoiler_tags,
			updated_at = NOW()
	`
	batch := &pgx.Batch{}
	for _, item := range validated {
		tags := item.SpoilerTags
		if tags == nil {
			tags = []string{}
		}
		batch.Queue(upsertSQL, theme, item.EntityID, item.Locale, item.FactKey, item.Category, item.FactText, item.Status, tags)
	}
	br := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return fmt.Errorf("erro ao gravar curiosidade %d: %w", i, err)
		}
	}
	if err := br.Close(); err != nil {
		return fmt.Errorf("erro ao finalizar batch de curiosidades: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *Service) ensureCountriesExist(ctx context.Context, items []FactDefinition) error {
	idSet := make(map[string]struct{}, len(items))
	ids := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := idSet[item.EntityID]; ok {
			continue
		}
		idSet[item.EntityID] = struct{}{}
		ids = append(ids, item.EntityID)
	}
	rows, err := r.db.Query(ctx, `SELECT id FROM countries WHERE id = ANY($1)`, ids)
	if err != nil {
		return fmt.Errorf("erro ao validar países das curiosidades: %w", err)
	}
	defer rows.Close()
	existing := make(map[string]struct{}, len(ids))
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		existing[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	var missing []string
	for _, id := range ids {
		if _, ok := existing[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("países não encontrados no catálogo: %s", strings.Join(missing, ", "))
	}
	return nil
}

// ImportCuratedFactsFile reads a single JSON array file and imports its curated facts.
func (r *Service) ImportCuratedFactsFile(ctx context.Context, theme, filePath string, dryRun bool) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, fmt.Errorf("erro ao abrir arquivo de curiosidades: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(io.LimitReader(file, maxFactFileBytes))
	decoder.DisallowUnknownFields()
	var items []FactDefinition
	if err := decoder.Decode(&items); err != nil {
		return 0, fmt.Errorf("erro ao ler JSON de curiosidades: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return 0, errors.New("arquivo de curiosidades deve conter um único array JSON")
	}
	if err := r.ImportFacts(ctx, theme, items, dryRun); err != nil {
		return 0, err
	}
	return len(items), nil
}

// ExportFacts returns persisted entity_facts filtered optionally by locale and status.
func (r *Service) ExportFacts(ctx context.Context, theme, locale, statusFilter string) ([]FactAuditRow, error) {
	if _, err := r.domains.Domain(theme); err != nil {
		return nil, err
	}
	locale = strings.TrimSpace(locale)
	statusFilter = strings.TrimSpace(statusFilter)
	if locale != "" && !isValidFactLocale(locale) {
		return nil, fmt.Errorf("locale inválido: %s", locale)
	}
	if statusFilter != "" && !isValidFactStatus(statusFilter) {
		return nil, fmt.Errorf("status inválido: %s", statusFilter)
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, theme, entity_id, locale, fact_key, category, fact_text, source, status, spoiler_tags, updated_at
		FROM entity_facts
		WHERE theme = $1
			AND ($2 = '' OR locale = $2)
			AND ($3 = '' OR status = $3)
		ORDER BY entity_id, locale, CASE WHEN source = 'curated' THEN 0 ELSE 1 END, fact_key
	`, theme, locale, statusFilter)
	if err != nil {
		return nil, fmt.Errorf("erro ao exportar curiosidades: %w", err)
	}
	defer rows.Close()

	result := make([]FactAuditRow, 0)
	for rows.Next() {
		var row FactAuditRow
		var tags []string
		if err := rows.Scan(&row.ID, &row.Theme, &row.EntityID, &row.Locale, &row.FactKey, &row.Category, &row.FactText, &row.Source, &row.Status, &tags, &row.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao ler curiosidade para exportação: %w", err)
		}
		if len(tags) > 0 {
			row.SpoilerTags = tags
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// AuditFacts reports coverage and moderation breakdown for a theme's facts.
func (r *Service) AuditFacts(ctx context.Context, theme string) (*FactAuditReport, error) {
	if _, err := r.domains.Domain(theme); err != nil {
		return nil, err
	}
	report := &FactAuditReport{
		Theme:     theme,
		Breakdown: make([]FactBreakdown, 0),
	}
	rows, err := r.db.Query(ctx, `
		SELECT locale, source, status, COUNT(*)::int
		FROM entity_facts
		WHERE theme = $1
		GROUP BY locale, source, status
		ORDER BY locale, source, status
	`, theme)
	if err != nil {
		return nil, fmt.Errorf("erro ao auditar curiosidades: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var entry FactBreakdown
		if err := rows.Scan(&entry.Locale, &entry.Source, &entry.Status, &entry.Count); err != nil {
			return nil, err
		}
		report.TotalFacts += entry.Count
		report.Breakdown = append(report.Breakdown, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if theme != "geography" {
		return report, nil
	}
	entities, err := r.ListEntities(ctx, theme)
	if err != nil {
		return nil, err
	}
	approvedRows, err := r.db.Query(ctx, `
		SELECT DISTINCT entity_id, locale, source
		FROM entity_facts
		WHERE theme = $1 AND status = 'approved'
	`, theme)
	if err != nil {
		return nil, err
	}
	defer approvedRows.Close()

	approvedByLocale := map[string]map[string]bool{}
	for _, locale := range supportedFactLocales {
		approvedByLocale[locale] = map[string]bool{}
	}
	curated := map[string]bool{}
	for approvedRows.Next() {
		var entityID, locale, source string
		if err := approvedRows.Scan(&entityID, &locale, &source); err != nil {
			return nil, err
		}
		if approvedByLocale[locale] != nil {
			approvedByLocale[locale][entityID] = true
		}
		if source == "curated" {
			curated[entityID] = true
		}
	}
	if err := approvedRows.Err(); err != nil {
		return nil, err
	}

	missingByLocale := map[string][]string{}
	var withoutCurated []string
	for _, entity := range entities {
		for _, locale := range supportedFactLocales {
			if !approvedByLocale[locale][entity.ID] {
				missingByLocale[locale] = append(missingByLocale[locale], entity.ID)
			}
		}
		if !curated[entity.ID] {
			withoutCurated = append(withoutCurated, entity.ID)
		}
	}
	report.MissingApprovedByLocale = missingByLocale
	report.WithoutCuratedCount = len(withoutCurated)
	if len(withoutCurated) > 25 {
		report.WithoutCuratedSample = withoutCurated[:25]
	} else if len(withoutCurated) > 0 {
		report.WithoutCuratedSample = withoutCurated
	}
	return report, nil
}
