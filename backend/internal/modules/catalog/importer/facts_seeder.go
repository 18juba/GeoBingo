package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type factCountry struct {
	ID             string         `json:"id"`
	Name           factNameInfo   `json:"name"`
	Geography      geoInfo        `json:"geography"`
	Capital        *capInfo       `json:"capital"`
	Population     int64          `json:"population"`
	Languages      []factLangInfo `json:"languages"`
	Currencies     []factCurrInfo `json:"currencies"`
	Classification classInfo      `json:"classification"`
	Cars           carsInfo       `json:"cars"`
	Timezones      []string       `json:"timezones"`
	TLDs           []string       `json:"tlds"`
	CallingCodes   []string       `json:"calling_codes"`
}

type factNameInfo struct {
	Common       string                          `json:"common"`
	Official     string                          `json:"official"`
	Translations map[string]factTranslationEntry `json:"translations"`
}

type factTranslationEntry struct {
	Common string `json:"common"`
}

type factLangInfo struct {
	Name       string `json:"name"`
	NativeName string `json:"native_name"`
}

type factCurrInfo struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

type derivedFact struct {
	Theme       string
	EntityID    string
	Locale      string
	FactKey     string
	Category    string
	FactText    string
	SpoilerTags []string
}

var supportedFactLocales = []string{"pt-BR", "en-US", "es-ES"}

var languageLabels = map[string][2]string{
	"Arabic":     {"árabe", "árabe"},
	"Bengali":    {"bengali", "bengalí"},
	"Chinese":    {"chinês", "chino"},
	"Czech":      {"tcheco", "checo"},
	"Danish":     {"dinamarquês", "danés"},
	"Dutch":      {"neerlandês", "neerlandés"},
	"English":    {"inglês", "inglés"},
	"Finnish":    {"finlandês", "finés"},
	"French":     {"francês", "francés"},
	"German":     {"alemão", "alemán"},
	"Greek":      {"grego", "griego"},
	"Hebrew":     {"hebraico", "hebreo"},
	"Hindi":      {"hindi", "hindi"},
	"Hungarian":  {"húngaro", "húngaro"},
	"Indonesian": {"indonésio", "indonesio"},
	"Italian":    {"italiano", "italiano"},
	"Japanese":   {"japonês", "japonés"},
	"Korean":     {"coreano", "coreano"},
	"Latin":      {"latim", "latín"},
	"Malay":      {"malaio", "malayo"},
	"Norwegian":  {"norueguês", "noruego"},
	"Persian":    {"persa", "persa"},
	"Polish":     {"polonês", "polaco"},
	"Portuguese": {"português", "portugués"},
	"Romanian":   {"romeno", "rumano"},
	"Romansh":    {"romanche", "romanche"},
	"Russian":    {"russo", "ruso"},
	"Spanish":    {"espanhol", "español"},
	"Swahili":    {"suaíli", "suajili"},
	"Swedish":    {"sueco", "sueco"},
	"Tamil":      {"tâmil", "tamil"},
	"Thai":       {"tailandês", "tailandés"},
	"Turkish":    {"turco", "turco"},
	"Ukrainian":  {"ucraniano", "ucraniano"},
	"Urdu":       {"urdu", "urdu"},
	"Vietnamese": {"vietnamita", "vietnamita"},
}

func countryLocalizedName(c factCountry, locale string) string {
	switch locale {
	case "pt-BR":
		if tr := strings.TrimSpace(c.Name.Translations["por"].Common); tr != "" {
			return tr
		}
	case "es-ES":
		if tr := strings.TrimSpace(c.Name.Translations["spa"].Common); tr != "" {
			return tr
		}
	}
	return strings.TrimSpace(c.Name.Common)
}

func localizedLanguage(l factLangInfo, locale string) string {
	if locale == "en-US" {
		return strings.TrimSpace(l.Name)
	}
	if pair, ok := languageLabels[l.Name]; ok {
		if locale == "pt-BR" {
			return pair[0]
		}
		return pair[1]
	}
	if native := strings.TrimSpace(l.NativeName); native != "" {
		return native
	}
	return strings.TrimSpace(l.Name)
}

func formatIntLocale(n int64, locale string) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	sep := "."
	if locale == "en-US" {
		sep = ","
	}
	var out strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out.WriteString(sep)
		}
		out.WriteRune(ch)
	}
	if neg {
		return "-" + out.String()
	}
	return out.String()
}

func formatAreaLocale(area float64, locale string) string {
	if area < 10 {
		decSep := ","
		if locale == "en-US" {
			decSep = "."
		}
		formatted := strconv.FormatFloat(area, 'f', 2, 64)
		formatted = strings.TrimRight(strings.TrimRight(formatted, "0"), ".")
		return strings.ReplaceAll(formatted, ".", decSep)
	}
	return formatIntLocale(int64(math.Round(area)), locale)
}

func joinList(items []string, locale string) string {
	if len(items) == 0 {
		return ""
	}
	if len(items) == 1 {
		return items[0]
	}
	conj := " e "
	switch locale {
	case "en-US":
		conj = " and "
	case "es-ES":
		conj = " y "
	}
	return strings.Join(items[:len(items)-1], ", ") + conj + items[len(items)-1]
}

func clipFact(text string) string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	if len(runes) > 500 {
		return string(runes[:497]) + "..."
	}
	return text
}

func BuildCountryFacts(raw []factCountry) []derivedFact {
	byID := make(map[string]factCountry, len(raw))
	for _, rc := range raw {
		if isISO3Code(rc.ID) {
			byID[rc.ID] = rc
		}
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	facts := make([]derivedFact, 0, len(ids)*8*len(supportedFactLocales))
	for _, id := range ids {
		c := byID[id]
		for _, locale := range supportedFactLocales {
			name := countryLocalizedName(c, locale)
			if name == "" {
				continue
			}
			add := func(key, category, text string, spoilerTags ...string) {
				cleaned := clipFact(text)
				if cleaned == "" {
					return
				}
				tags := spoilerTags
				if tags == nil {
					tags = []string{}
				}
				facts = append(facts, derivedFact{
					Theme:       "geography",
					EntityID:    id,
					Locale:      locale,
					FactKey:     key,
					Category:    category,
					FactText:    cleaned,
					SpoilerTags: tags,
				})
			}

			// Capital
			if c.Capital != nil && strings.TrimSpace(c.Capital.Name) != "" {
				capital := strings.TrimSpace(c.Capital.Name)
				sameAsCountry := strings.EqualFold(capital, strings.TrimSpace(c.Name.Common)) || strings.EqualFold(capital, name)
				switch locale {
				case "pt-BR":
					if sameAsCountry {
						add("capital", "capital", fmt.Sprintf("A capital de %s tem o mesmo nome do próprio território: %s.", name, capital), "capital")
					} else {
						add("capital", "capital", fmt.Sprintf("A capital de %s é %s.", name, capital), "capital")
					}
				case "en-US":
					if sameAsCountry {
						add("capital", "capital", fmt.Sprintf("The capital of %s shares the same name: %s.", name, capital), "capital")
					} else {
						add("capital", "capital", fmt.Sprintf("The capital of %s is %s.", name, capital), "capital")
					}
				case "es-ES":
					if sameAsCountry {
						add("capital", "capital", fmt.Sprintf("La capital de %s tiene el mismo nombre: %s.", name, capital), "capital")
					} else {
						add("capital", "capital", fmt.Sprintf("La capital de %s es %s.", name, capital), "capital")
					}
				}
			}

			// Borders
			borderCount := len(c.Geography.Borders)
			if borderCount == 0 {
				switch locale {
				case "pt-BR":
					add("borders", "borders", fmt.Sprintf("%s não faz fronteira terrestre com nenhum outro país.", name), "borders")
				case "en-US":
					add("borders", "borders", fmt.Sprintf("%s shares no land borders with any other country.", name), "borders")
				case "es-ES":
					add("borders", "borders", fmt.Sprintf("%s no tiene fronteras terrestres con ningún otro país.", name), "borders")
				}
			} else {
				sampleNames := make([]string, 0, 3)
				for _, bid := range c.Geography.Borders {
					if neighbor, ok := byID[bid]; ok {
						nName := countryLocalizedName(neighbor, locale)
						if nName != "" {
							sampleNames = append(sampleNames, nName)
						}
					}
					if len(sampleNames) == 3 {
						break
					}
				}
				switch locale {
				case "pt-BR":
					if borderCount == 1 && len(sampleNames) == 1 {
						add("borders", "borders", fmt.Sprintf("%s faz fronteira terrestre com apenas 1 país: %s.", name, sampleNames[0]), "borders")
					} else if len(sampleNames) > 0 && borderCount > len(sampleNames) {
						add("borders", "borders", fmt.Sprintf("%s faz fronteira terrestre com %d países, incluindo %s.", name, borderCount, joinList(sampleNames, locale)), "borders")
					} else if len(sampleNames) > 0 {
						add("borders", "borders", fmt.Sprintf("%s faz fronteira terrestre com %d países: %s.", name, borderCount, joinList(sampleNames, locale)), "borders")
					} else {
						add("borders", "borders", fmt.Sprintf("%s faz fronteira terrestre com %d países.", name, borderCount), "borders")
					}
				case "en-US":
					if borderCount == 1 && len(sampleNames) == 1 {
						add("borders", "borders", fmt.Sprintf("%s shares a land border with just 1 country: %s.", name, sampleNames[0]), "borders")
					} else if len(sampleNames) > 0 && borderCount > len(sampleNames) {
						add("borders", "borders", fmt.Sprintf("%s borders %d countries on land, including %s.", name, borderCount, joinList(sampleNames, locale)), "borders")
					} else if len(sampleNames) > 0 {
						add("borders", "borders", fmt.Sprintf("%s borders %d countries on land: %s.", name, borderCount, joinList(sampleNames, locale)), "borders")
					} else {
						add("borders", "borders", fmt.Sprintf("%s borders %d countries on land.", name, borderCount), "borders")
					}
				case "es-ES":
					if borderCount == 1 && len(sampleNames) == 1 {
						add("borders", "borders", fmt.Sprintf("%s limita por tierra con un solo país: %s.", name, sampleNames[0]), "borders")
					} else if len(sampleNames) > 0 && borderCount > len(sampleNames) {
						add("borders", "borders", fmt.Sprintf("%s limita por tierra con %d países, entre ellos %s.", name, borderCount, joinList(sampleNames, locale)), "borders")
					} else if len(sampleNames) > 0 {
						add("borders", "borders", fmt.Sprintf("%s limita por tierra con %d países: %s.", name, borderCount, joinList(sampleNames, locale)), "borders")
					} else {
						add("borders", "borders", fmt.Sprintf("%s limita por tierra con %d países.", name, borderCount), "borders")
					}
				}
			}

			// Languages
			if len(c.Languages) > 0 {
				langs := make([]string, 0, 3)
				seen := map[string]bool{}
				for _, l := range c.Languages {
					label := localizedLanguage(l, locale)
					if label != "" && !seen[label] {
						seen[label] = true
						langs = append(langs, label)
					}
					if len(langs) == 3 {
						break
					}
				}
				if len(langs) > 0 {
					joined := joinList(langs, locale)
					switch locale {
					case "pt-BR":
						if len(c.Languages) > 3 {
							add("language", "language", fmt.Sprintf("%s possui %d idiomas oficiais registrados, entre eles %s.", name, len(c.Languages), joined), "language")
						} else if len(langs) == 1 {
							add("language", "language", fmt.Sprintf("O idioma oficial de %s é %s.", name, joined), "language")
						} else {
							add("language", "language", fmt.Sprintf("Entre os idiomas oficiais de %s estão %s.", name, joined), "language")
						}
					case "en-US":
						if len(c.Languages) > 3 {
							add("language", "language", fmt.Sprintf("%s lists %d official languages, including %s.", name, len(c.Languages), joined), "language")
						} else if len(langs) == 1 {
							add("language", "language", fmt.Sprintf("The official language of %s is %s.", name, joined), "language")
						} else {
							add("language", "language", fmt.Sprintf("Official languages of %s include %s.", name, joined), "language")
						}
					case "es-ES":
						if len(c.Languages) > 3 {
							add("language", "language", fmt.Sprintf("%s cuenta con %d idiomas oficiales registrados, entre ellos %s.", name, len(c.Languages), joined), "language")
						} else if len(langs) == 1 {
							add("language", "language", fmt.Sprintf("El idioma oficial de %s es %s.", name, joined), "language")
						} else {
							add("language", "language", fmt.Sprintf("Entre los idiomas oficiales de %s están %s.", name, joined), "language")
						}
					}
				}
			}

			// Currency
			if len(c.Currencies) > 0 && strings.TrimSpace(c.Currencies[0].Code) != "" {
				curr := c.Currencies[0]
				code := strings.TrimSpace(curr.Code)
				sym := strings.TrimSpace(curr.Symbol)
				currLabel := code
				if sym != "" {
					currLabel = fmt.Sprintf("%s (%s)", code, sym)
				}
				switch locale {
				case "pt-BR":
					add("currency", "economy", fmt.Sprintf("A moeda usada em %s é %s.", name, currLabel), "currency")
				case "en-US":
					add("currency", "economy", fmt.Sprintf("The currency used in %s is %s.", name, currLabel), "currency")
				case "es-ES":
					add("currency", "economy", fmt.Sprintf("La moneda utilizada en %s es %s.", name, currLabel), "currency")
				}
			}

			// Driving side
			if c.Cars.DrivingSide == "left" || c.Cars.DrivingSide == "right" {
				left := c.Cars.DrivingSide == "left"
				switch locale {
				case "pt-BR":
					if left {
						add("driving_side", "culture", fmt.Sprintf("Em %s, o trânsito segue pela mão esquerda.", name), "driving-side")
					} else {
						add("driving_side", "culture", fmt.Sprintf("Em %s, o trânsito segue pela mão direita.", name), "driving-side")
					}
				case "en-US":
					if left {
						add("driving_side", "culture", fmt.Sprintf("In %s, traffic drives on the left side of the road.", name), "driving-side")
					} else {
						add("driving_side", "culture", fmt.Sprintf("In %s, traffic drives on the right side of the road.", name), "driving-side")
					}
				case "es-ES":
					if left {
						add("driving_side", "culture", fmt.Sprintf("En %s se conduce por la izquierda.", name), "driving-side")
					} else {
						add("driving_side", "culture", fmt.Sprintf("En %s se conduce por la derecha.", name), "driving-side")
					}
				}
			}

			// Landlocked
			if c.Geography.Landlocked {
				switch locale {
				case "pt-BR":
					add("landlocked", "geography", fmt.Sprintf("%s é um país sem saída direta para o mar.", name), "coast")
				case "en-US":
					add("landlocked", "geography", fmt.Sprintf("%s is completely landlocked, with no direct sea coast.", name), "coast")
				case "es-ES":
					add("landlocked", "geography", fmt.Sprintf("%s no tiene salida directa al mar.", name), "coast")
				}
			}

			// Timezones
			if tzCount := len(c.Timezones); tzCount >= 2 {
				switch locale {
				case "pt-BR":
					add("timezones", "geography", fmt.Sprintf("%s abrange %d fusos horários.", name, tzCount), "timezones")
				case "en-US":
					add("timezones", "geography", fmt.Sprintf("%s spans %d time zones.", name, tzCount), "timezones")
				case "es-ES":
					add("timezones", "geography", fmt.Sprintf("%s abarca %d husos horarios.", name, tzCount), "timezones")
				}
			}

			// Area & Population
			if c.Geography.Area.Km2 > 0 {
				area := formatAreaLocale(c.Geography.Area.Km2, locale)
				switch locale {
				case "pt-BR":
					add("area", "geography", fmt.Sprintf("A área territorial de %s é de cerca de %s km².", name, area), "area")
				case "en-US":
					add("area", "geography", fmt.Sprintf("The total area of %s is about %s km².", name, area), "area")
				case "es-ES":
					add("area", "geography", fmt.Sprintf("La superficie total de %s es de aproximadamente %s km².", name, area), "area")
				}
			}
			if c.Population > 0 {
				pop := formatIntLocale(c.Population, locale)
				switch locale {
				case "pt-BR":
					add("population", "demographics", fmt.Sprintf("%s tem cerca de %s habitantes.", name, pop), "population")
				case "en-US":
					add("population", "demographics", fmt.Sprintf("%s has roughly %s inhabitants.", name, pop), "population")
				case "es-ES":
					add("population", "demographics", fmt.Sprintf("%s tiene alrededor de %s habitantes.", name, pop), "population")
				}
			}

			// Calling code & internet TLD (non-spoiler trivia!)
			var codePart, tldPart string
			if len(c.CallingCodes) > 0 && strings.TrimSpace(c.CallingCodes[0]) != "" {
				cc := strings.TrimPrefix(strings.TrimSpace(c.CallingCodes[0]), "+")
				codePart = "+" + cc
			}
			if len(c.TLDs) > 0 && strings.TrimSpace(c.TLDs[0]) != "" {
				tldPart = strings.TrimSpace(c.TLDs[0])
			}
			if codePart != "" && tldPart != "" {
				switch locale {
				case "pt-BR":
					add("codes", "culture", fmt.Sprintf("O código telefônico de %s é %s e o domínio de internet é %s.", name, codePart, tldPart))
				case "en-US":
					add("codes", "culture", fmt.Sprintf("The calling code for %s is %s and its internet domain is %s.", name, codePart, tldPart))
				case "es-ES":
					add("codes", "culture", fmt.Sprintf("El prefijo telefónico de %s es %s y su dominio de internet es %s.", name, codePart, tldPart))
				}
			} else if tldPart != "" {
				switch locale {
				case "pt-BR":
					add("codes", "culture", fmt.Sprintf("O domínio de internet de %s é %s.", name, tldPart))
				case "en-US":
					add("codes", "culture", fmt.Sprintf("The internet domain of %s is %s.", name, tldPart))
				case "es-ES":
					add("codes", "culture", fmt.Sprintf("El dominio de internet de %s es %s.", name, tldPart))
				}
			}
		}
	}
	return facts
}

// RunCountryFactsSeeder upserts auto-derived country facts without touching curated rows.
func RunCountryFactsSeeder(ctx context.Context, pool *pgxpool.Pool, filePath string) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, fmt.Errorf("erro ao abrir arquivo json de países para fatos: %w", err)
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return 0, fmt.Errorf("erro ao ler arquivo json de países para fatos: %w", err)
	}

	var rawCountries []factCountry
	if err := json.Unmarshal(bytes, &rawCountries); err != nil {
		return 0, fmt.Errorf("erro no parse do json de países para fatos: %w", err)
	}

	facts := BuildCountryFacts(rawCountries)
	if len(facts) == 0 {
		return 0, nil
	}

	query := `
		INSERT INTO entity_facts (
			theme, entity_id, locale, fact_key, category, fact_text, source, status, spoiler_tags
		) VALUES ($1, $2, $3, $4, $5, $6, 'derived', 'approved', $7)
		ON CONFLICT (theme, entity_id, locale, fact_key) DO UPDATE SET
			category = EXCLUDED.category,
			fact_text = EXCLUDED.fact_text,
			spoiler_tags = EXCLUDED.spoiler_tags,
			updated_at = NOW()
		WHERE entity_facts.source = 'derived';
	`

	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("erro ao iniciar transação de seed de fatos: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('geobingo:seed:facts'))`); err != nil {
		return 0, fmt.Errorf("erro ao adquirir lock de seed de fatos: %w", err)
	}

	batch := &pgx.Batch{}
	for _, fact := range facts {
		batch.Queue(query, fact.Theme, fact.EntityID, fact.Locale, fact.FactKey, fact.Category, fact.FactText, fact.SpoilerTags)
	}
	br := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return 0, fmt.Errorf("erro na inserção do fato %d: %w", i, err)
		}
	}
	if err := br.Close(); err != nil {
		return 0, fmt.Errorf("erro ao finalizar batch de fatos: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("erro ao confirmar transação de fatos: %w", err)
	}
	return len(facts), nil
}
