package importer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"time"

	"GeoBingo/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConmebolSeedResult struct{ Clubs, Seasons, Matches int }

type conmebolSource struct {
	File            string `json:"file"`
	SHA256          string `json:"sha256"`
	DeclaredTeams   *int   `json:"declared_teams"`
	DeclaredMatches *int   `json:"declared_matches"`
}
type conmebolMetadata struct {
	SchemaVersion                   int              `json:"schema_version"`
	StartYear                       int              `json:"start_year"`
	EndYear                         int              `json:"end_year"`
	VictoryRule                     string           `json:"victory_rule"`
	AdministrativeResultsCountAsWin *bool            `json:"administrative_results_count_as_win"`
	Sources                         []conmebolSource `json:"sources"`
}

var conmebolCountry = regexp.MustCompile(`^(ARG|BOL|BRA|CHI|COL|ECU|MEX|PAR|PER|URU|VEN)$`)
var conmebolGroup = regexp.MustCompile(`^(Group|Gruppe) ([A-H1-8])$`)
var conmebolRound = regexp.MustCompile(`^(Qualifying, )?Round ([1-3])$`)
var conmebolMatchday = regexp.MustCompile(`^Group, Matchday ([1-6])$`)
var sha256Pattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
var unresolvedSuffixPattern = regexp.MustCompile(`^unresolved-[0-9]{3,}$`)

// RunConmebolSeeder validates before writing, then atomically upserts the catalog
// and its categories. Stable match IDs do not duplicate on subsequent imports.
func RunConmebolSeeder(ctx context.Context, pool *pgxpool.Pool, path string) (*ConmebolSeedResult, error) {
	if strings.TrimSpace(path) == "" {
		path = "conmebol.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ler conmebol.json: %w", err)
	}
	dataset, err := decodeConmebol(raw)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(raw)
	checksum := hex.EncodeToString(sum[:])
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('geobingo:seed:conmebol'))`); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO conmebol_imports(content_sha256,metadata) VALUES($1,$2) ON CONFLICT(content_sha256) DO NOTHING`, checksum, dataset.Metadata); err != nil {
		return nil, fmt.Errorf("registrar CONMEBOL (aplique todas as migrations): %w", err)
	}
	batch := &pgx.Batch{}
	for _, club := range dataset.Clubs {
		batch.Queue(`INSERT INTO conmebol_clubs(id,name,country,aliases,import_sha256) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,country=EXCLUDED.country,aliases=EXCLUDED.aliases,import_sha256=EXCLUDED.import_sha256`, club.ID, club.Name, club.Country, club.Aliases, checksum)
	}
	for _, season := range dataset.Seasons {
		details, err := json.Marshal(season)
		if err != nil {
			return nil, err
		}
		batch.Queue(`INSERT INTO conmebol_seasons(year,competition,coverage,details,import_sha256) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(year,competition) DO UPDATE SET coverage=EXCLUDED.coverage,details=EXCLUDED.details,import_sha256=EXCLUDED.import_sha256`, season.Year, season.Competition, season.Coverage, details, checksum)
	}
	for _, m := range dataset.Matches {
		stage, err := json.Marshal(m.Stage)
		if err != nil {
			return nil, err
		}
		source, err := json.Marshal(m.Source)
		if err != nil {
			return nil, err
		}
		columns := []string{"id", "season", "competition", "stage_key", "stage", "match_date", "local_time", "home_club_id", "away_club_id", "home_placeholder", "away_placeholder", "status"}
		args := []any{m.ID, m.Season, m.Competition, m.Stage.Key, stage, m.Date, m.Time, m.HomeClubID, m.AwayClubID, m.HomePlaceholder, m.AwayPlaceholder, m.Status}
		periods := []struct {
			name  string
			score *models.FootballScore
		}{{"full_time", m.Score.FullTime}, {"half_time", m.Score.HalfTime}, {"regulation_time", m.Score.RegulationTime}, {"after_extra_time", m.Score.AfterExtraTime}, {"penalties", m.Score.Penalties}}
		for _, period := range periods {
			var home, away *int
			if period.score != nil {
				home = &period.score.Home
				away = &period.score.Away
			}
			columns = append(columns, period.name+"_home", period.name+"_away")
			args = append(args, home, away)
		}
		issues := m.QualityIssues
		if issues == nil {
			issues = []string{}
		}
		columns = append(columns, "winner_club_id", "penalty_winner_club_id", "counts_as_win", "quality_issues", "source", "import_sha256")
		args = append(args, m.WinnerClubID, m.PenaltyWinnerClubID, *m.CountsAsWin, issues, source, checksum)
		placeholders, updates := []string{}, []string{}
		for i, column := range columns {
			value := fmt.Sprintf("$%d", i+1)
			if column == "match_date" {
				value += "::text::date"
			}
			if column == "local_time" {
				value += "::text::time"
			}
			placeholders = append(placeholders, value)
			if column != "id" {
				updates = append(updates, column+"=EXCLUDED."+column)
			}
		}
		batch.Queue("INSERT INTO conmebol_matches("+strings.Join(columns, ",")+") VALUES("+strings.Join(placeholders, ",")+") ON CONFLICT(id) DO UPDATE SET "+strings.Join(updates, ","), args...)
	}
	results := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := results.Exec(); err != nil {
			_ = results.Close()
			return nil, fmt.Errorf("importar registro CONMEBOL %d: %w", i+1, err)
		}
	}
	if err := results.Close(); err != nil {
		return nil, err
	}
	// Remove obsolete provisional unresolved-* fixtures for re-imported seasons so resolved clubs don't leave ghost rows.
	unresolvedBySeason := map[string][]string{}
	for _, m := range dataset.Matches {
		if m.HomeClubID == nil || m.AwayClubID == nil {
			seasonKey := fmt.Sprintf("%d/%s", m.Season, m.Competition)
			unresolvedBySeason[seasonKey] = append(unresolvedBySeason[seasonKey], m.ID)
		}
	}
	for _, season := range dataset.Seasons {
		if season.Coverage == "missing" {
			continue
		}
		keepIDs := unresolvedBySeason[fmt.Sprintf("%d/%s", season.Year, season.Competition)]
		if keepIDs == nil {
			keepIDs = []string{}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM conmebol_matches
 WHERE season=$1 AND competition=$2 AND (home_club_id IS NULL OR away_club_id IS NULL) AND NOT (id = ANY($3))`,
			season.Year, season.Competition, keepIDs); err != nil {
			return nil, fmt.Errorf("limpar partidas provisórias CONMEBOL (%d/%s): %w", season.Year, season.Competition, err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO categories(game_mode,slug,label,group_key,rule_type,rule_value)
 SELECT 'football_conmebol','defeated-'||id,left('Venceu '||name,114)||' ('||country||')','opponent:'||id,'defeated_club',id
 FROM conmebol_clubs ORDER BY id
 ON CONFLICT(game_mode,slug) DO UPDATE SET label=EXCLUDED.label,group_key=EXCLUDED.group_key,rule_type=EXCLUDED.rule_type,rule_value=EXCLUDED.rule_value`); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &ConmebolSeedResult{len(dataset.Clubs), len(dataset.Seasons), len(dataset.Matches)}, nil
}

func decodeConmebol(raw []byte) (*models.ConmebolDataset, error) {
	var dataset models.ConmebolDataset
	if err := json.Unmarshal(raw, &dataset); err != nil {
		return nil, fmt.Errorf("JSON CONMEBOL inválido: %w", err)
	}
	if err := validateConmebol(&dataset); err != nil {
		return nil, fmt.Errorf("catálogo CONMEBOL inválido: %w", err)
	}
	return &dataset, nil
}

func conmebolStageValid(s models.ConmebolStage) bool {
	expected := models.ConmebolStage{Kind: "knockout", Label: s.Label}
	if m := conmebolGroup.FindStringSubmatch(s.Label); m != nil {
		expected.Key = "group-" + strings.ToLower(m[2])
		expected.Kind = "group"
		expected.Group = &m[2]
	} else if m := conmebolRound.FindStringSubmatch(s.Label); m != nil {
		n := int(m[2][0] - '0')
		expected.Key = "round-" + m[2]
		expected.Round = &n
	} else if m := conmebolMatchday.FindStringSubmatch(s.Label); m != nil {
		n := int(m[1][0] - '0')
		expected.Key = "group"
		expected.Kind = "group"
		expected.Matchday = &n
	} else if s.Label == "Preliminary round" {
		expected.Key = "preliminary"
	} else if s.Label == "Playoffs" {
		expected.Key = "playoffs"
	} else if s.Label == "Playoffs, Matchday 1" || s.Label == "Playoffs, Matchday 2" {
		n := int(s.Label[len(s.Label)-1] - '0')
		expected.Key = "playoffs"
		expected.Matchday = &n
	} else {
		expected.Key = map[string]string{"Round of 16": "round-of-16", "Quarterfinals": "quarterfinals", "Semifinals": "semifinals", "Final": "final"}[strings.TrimPrefix(s.Label, "Finals, ")]
	}
	return expected.Key != "" && reflect.DeepEqual(expected, s)
}

func scoreEqual(a, b *models.FootballScore) bool { return reflect.DeepEqual(a, b) }
func stringEqual(a, b *string) bool              { return reflect.DeepEqual(a, b) }
func conmebolWinner(score *models.FootballScore, home, away *string) *string {
	if score == nil || score.Home == score.Away {
		return nil
	}
	if score.Home > score.Away {
		return home
	}
	return away
}
func conmebolIssues(m models.ConmebolMatch) []string {
	issues := []string{}
	if m.Score.Penalties != nil && scoreEqual(m.Score.AfterExtraTime, m.Score.Penalties) && !scoreEqual(m.Score.RegulationTime, m.Score.AfterExtraTime) {
		issues = append(issues, "Prorrogação repete o placar dos pênaltis; confirmar na fonte")
	}
	if m.Stage.Kind == "group" && (m.Score.Penalties != nil || m.Score.AfterExtraTime != nil) {
		issues = append(issues, "Grupo com pênaltis/prorrogação; confirmar fase e placar")
	}
	return issues
}

func validateConmebol(d *models.ConmebolDataset) error {
	var meta conmebolMetadata
	if err := json.Unmarshal(d.Metadata, &meta); err != nil {
		return err
	}
	if meta.SchemaVersion != 1 || meta.StartYear < 2012 || meta.EndYear > 2100 || meta.EndYear < meta.StartYear ||
		meta.VictoryRule != "finished_match_score_including_extra_time_excluding_shootout" || meta.AdministrativeResultsCountAsWin == nil || *meta.AdministrativeResultsCountAsWin {
		return errors.New("metadata/regra de vitória inválidos")
	}
	if len(d.Clubs) == 0 || len(d.Matches) == 0 {
		return errors.New("clubes e partidas obrigatórios")
	}
	clubs := map[string]bool{}
	aliases := map[string]string{}
	for _, c := range d.Clubs {
		if !brasileiraoClubID.MatchString(c.ID) || len(c.ID) > 60 || clubs[c.ID] || strings.TrimSpace(c.Name) == "" || !conmebolCountry.MatchString(c.Country) || len(c.Aliases) == 0 {
			return fmt.Errorf("clube inválido: %s", c.ID)
		}
		clubs[c.ID] = true
		for _, alias := range append([]string{c.Name}, c.Aliases...) {
			key := c.Country + ":" + strings.ToLower(strings.Join(strings.Fields(alias), " "))
			if strings.TrimSpace(alias) == "" || (aliases[key] != "" && aliases[key] != c.ID) {
				return fmt.Errorf("alias ambíguo/vazio: %s", alias)
			}
			aliases[key] = c.ID
		}
	}
	key := func(year int, competition string) string { return fmt.Sprintf("%d/%s", year, competition) }
	seasons := map[string]models.ConmebolSeason{}
	for _, s := range d.Seasons {
		id := key(s.Year, s.Competition)
		if _, ok := seasons[id]; ok {
			return fmt.Errorf("temporada duplicada: %s", id)
		}
		if s.Year < meta.StartYear || s.Year > meta.EndYear || (s.Competition != "libertadores" && s.Competition != "sudamericana") {
			return fmt.Errorf("temporada inválida: %s", id)
		}
		seasons[id] = s
	}
	if len(seasons) != (meta.EndYear-meta.StartYear+1)*2 {
		return errors.New("cobertura deve incluir todos os anos/competições, inclusive ausentes")
	}
	sources := map[string]conmebolSource{}
	for _, s := range meta.Sources {
		if _, exists := sources[s.File]; exists || !sha256Pattern.MatchString(s.SHA256) {
			return errors.New("fonte duplicada/inválida")
		}
		sources[s.File] = s
	}
	type counts struct {
		total, unknown, review int
		teams                  map[string]bool
		statuses               map[string]int
	}
	observed := map[string]*counts{}
	ids := map[string]bool{}
	seenClubs := map[string]bool{}
	for _, m := range d.Matches {
		fail := func(text string) error { return fmt.Errorf("partida %s: %s", m.ID, text) }
		season, ok := seasons[key(m.Season, m.Competition)]
		if !ok {
			return fail("temporada inexistente")
		}
		if !conmebolStageValid(m.Stage) {
			return fail("fase inconsistente")
		}
		for _, side := range []struct{ id, placeholder *string }{{m.HomeClubID, m.HomePlaceholder}, {m.AwayClubID, m.AwayPlaceholder}} {
			if side.id == nil {
				if side.placeholder == nil || *side.placeholder != "N.N." {
					return fail("participante desconhecido inválido")
				}
			} else {
				if !clubs[*side.id] || side.placeholder != nil {
					return fail("referência de clube inválida")
				}
				seenClubs[*side.id] = true
			}
		}
		prefix := fmt.Sprintf("conmebol-%s-%d:%s:", m.Competition, m.Season, m.Stage.Key)
		if m.HomeClubID != nil && m.AwayClubID != nil {
			if *m.HomeClubID == *m.AwayClubID || m.ID != prefix+*m.HomeClubID+":"+*m.AwayClubID {
				return fail("identidade inválida")
			}
		} else if !strings.HasPrefix(m.ID, prefix) || !unresolvedSuffixPattern.MatchString(strings.TrimPrefix(m.ID, prefix)) {
			return fail("ID provisório inválido")
		}
		if ids[m.ID] {
			return fail("ID duplicado")
		}
		ids[m.ID] = true
		date, err := time.Parse("2006-01-02", m.Date)
		if err != nil || date.Year() < m.Season || date.Year() > m.Season+1 {
			return fail("data inválida")
		}
		if m.Time != nil {
			if _, err := time.Parse("15:04", *m.Time); err != nil {
				return fail("horário inválido")
			}
		}
		periods := []*models.FootballScore{m.Score.FullTime, m.Score.HalfTime, m.Score.RegulationTime, m.Score.AfterExtraTime, m.Score.Penalties}
		for _, score := range periods {
			if score != nil && (score.Home < 0 || score.Away < 0) {
				return fail("placar negativo")
			}
		}
		if m.Status == "finished" || m.Status == "awarded" {
			if m.HomeClubID == nil || m.AwayClubID == nil || m.Score.FullTime == nil || m.Score.RegulationTime == nil {
				return fail("placar/participantes obrigatórios")
			}
			final := m.Score.RegulationTime
			if m.Score.AfterExtraTime != nil {
				final = m.Score.AfterExtraTime
			}
			if !scoreEqual(final, m.Score.FullTime) {
				return fail("placar final inconsistente")
			}
			if m.Status == "awarded" && (m.Score.Penalties != nil || m.Score.AfterExtraTime != nil) {
				return fail("resultado administrativo inválido")
			}
		} else {
			if m.Status != "pending" && m.Status != "postponed" && m.Status != "cancelled" {
				return fail("status inválido")
			}
			for _, score := range periods {
				if score != nil {
					return fail("partida não concluída com placar")
				}
			}
		}
		for _, pair := range [][2]*models.FootballScore{{m.Score.HalfTime, m.Score.RegulationTime}, {m.Score.RegulationTime, m.Score.FullTime}} {
			if pair[0] != nil && (pair[1] == nil || pair[0].Home > pair[1].Home || pair[0].Away > pair[1].Away) {
				return fail("períodos inconsistentes")
			}
		}
		if m.Score.Penalties != nil && m.Score.Penalties.Home == m.Score.Penalties.Away {
			return fail("pênaltis empatados")
		}
		if !stringEqual(m.WinnerClubID, conmebolWinner(m.Score.FullTime, m.HomeClubID, m.AwayClubID)) || !stringEqual(m.PenaltyWinnerClubID, conmebolWinner(m.Score.Penalties, m.HomeClubID, m.AwayClubID)) {
			return fail("vencedor inconsistente")
		}
		issues := conmebolIssues(m)
		if len(issues) != len(m.QualityIssues) || strings.Join(issues, "\n") != strings.Join(m.QualityIssues, "\n") {
			return fail("revisão de qualidade inconsistente")
		}
		eligible := m.Status == "finished" && m.WinnerClubID != nil && len(issues) == 0
		if m.CountsAsWin == nil || *m.CountsAsWin != eligible {
			return fail("counts_as_win inconsistente ou ausente")
		}
		code := "copal"
		if m.Competition == "sudamericana" {
			code = "copas"
		}
		filename := fmt.Sprintf("%d_%s.txt", m.Season, code)
		if season.SourceFile == nil || *season.SourceFile != filename || m.Source.File != filename || m.Source.Line < 1 || strings.TrimSpace(m.Source.Text) == "" {
			return fail("origem inválida")
		}
		if _, ok := sources[filename]; !ok {
			return fail("arquivo de origem não declarado")
		}
		id := key(m.Season, m.Competition)
		if observed[id] == nil {
			observed[id] = &counts{teams: map[string]bool{}, statuses: map[string]int{}}
		}
		c := observed[id]
		c.total++
		c.statuses[m.Status]++
		if len(issues) > 0 {
			c.review++
		}
		if m.HomeClubID == nil || m.AwayClubID == nil {
			c.unknown++
		}
		if m.HomeClubID != nil {
			c.teams[*m.HomeClubID] = true
		}
		if m.AwayClubID != nil {
			c.teams[*m.AwayClubID] = true
		}
	}
	if len(seenClubs) != len(clubs) {
		return errors.New("clubes sem partidas no catálogo")
	}
	usedSources := map[string]bool{}
	for id, s := range seasons {
		c := observed[id]
		if c == nil {
			c = &counts{teams: map[string]bool{}, statuses: map[string]int{}}
		}
		var source *conmebolSource
		if s.SourceFile != nil {
			entry, ok := sources[*s.SourceFile]
			if !ok {
				return fmt.Errorf("fonte inexistente: %s", id)
			}
			source = &entry
			usedSources[*s.SourceFile] = true
		}
		if source == nil && c.total != 0 {
			return fmt.Errorf("temporada ausente com partidas: %s", id)
		}
		schedule := source != nil && source.DeclaredMatches != nil && *source.DeclaredMatches == c.total && source.DeclaredTeams != nil && *source.DeclaredTeams == len(c.teams) && c.unknown == 0
		complete := schedule && c.statuses["pending"] == 0 && c.statuses["postponed"] == 0 && c.review == 0
		coverage := "partial"
		if source == nil {
			coverage = "missing"
		} else if complete {
			coverage = "complete"
		}
		if s.Coverage != coverage || s.ScheduleComplete != schedule || s.ResultsComplete != complete || s.Matches != c.total || s.Teams != len(c.teams) || s.UnknownParticipantMatches != c.unknown || s.ReviewMatches != c.review || s.Finished != c.statuses["finished"] || s.Awarded != c.statuses["awarded"] || s.Pending != c.statuses["pending"] || s.Postponed != c.statuses["postponed"] || s.Cancelled != c.statuses["cancelled"] {
			return fmt.Errorf("cobertura/contagens inconsistentes: %s", id)
		}
	}
	if len(usedSources) != len(sources) {
		return errors.New("fonte sem temporada correspondente")
	}
	return nil
}
