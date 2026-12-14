package importer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"GeoBingo/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var brasileiraoClubID = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type BrasileiraoSeedResult struct {
	Clubs   int
	Seasons int
	Matches int
}

// RunBrasileiraoSeeder validates the whole document before starting a transaction.
// Upserts retain stable IDs and update pending fixtures; absent rows are not deleted.
func RunBrasileiraoSeeder(ctx context.Context, pool *pgxpool.Pool, filePath string) (*BrasileiraoSeedResult, error) {
	if strings.TrimSpace(filePath) == "" {
		filePath = "brasileirao.json"
	}
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("ler brasileirao.json: %w", err)
	}
	dataset, err := decodeBrasileirao(raw)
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
	// Serialize concurrent imports, so batches from different revisions cannot mix.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('geobingo:seed:brasileirao'))`); err != nil {
		return nil, fmt.Errorf("bloquear importação: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO brasileirao_imports(content_sha256,metadata) VALUES($1,$2) ON CONFLICT(content_sha256) DO NOTHING`, checksum, dataset.Metadata); err != nil {
		return nil, fmt.Errorf("registrar importação (aplique a migration 7): %w", err)
	}
	batch := &pgx.Batch{}
	for _, club := range dataset.Clubs {
		batch.Queue(`INSERT INTO brasileirao_clubs(id,name,aliases,import_sha256) VALUES($1,$2,$3,$4)
 ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,aliases=EXCLUDED.aliases,import_sha256=EXCLUDED.import_sha256`, club.ID, club.Name, club.Aliases, checksum)
	}
	for _, season := range dataset.Seasons {
		details, err := json.Marshal(season)
		if err != nil {
			return nil, err
		}
		batch.Queue(`INSERT INTO brasileirao_seasons(year,division,coverage,details,import_sha256) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(year,division) DO UPDATE SET coverage=EXCLUDED.coverage,details=EXCLUDED.details,import_sha256=EXCLUDED.import_sha256`, season.Year, season.Division, season.Coverage, details, checksum)
	}
	for _, match := range dataset.Matches {
		var home, away, halfHome, halfAway *int
		if score := match.Score.FullTime; score != nil {
			home, away = &score.Home, &score.Away
		}
		if score := match.Score.HalfTime; score != nil {
			halfHome, halfAway = &score.Home, &score.Away
		}
		source, err := json.Marshal(match.Source)
		if err != nil {
			return nil, err
		}
		// Text casts let PostgreSQL preserve DATE and local TIME without inventing UTC.
		batch.Queue(`INSERT INTO brasileirao_matches(id,season,division,round,match_date,local_time,
 home_club_id,away_club_id,status,full_time_home,full_time_away,half_time_home,half_time_away,winner_club_id,source,import_sha256)
 VALUES($1,$2,$3,$4,$5::text::date,$6::text::time,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
 ON CONFLICT(id) DO UPDATE SET round=EXCLUDED.round,match_date=EXCLUDED.match_date,local_time=EXCLUDED.local_time,
 status=EXCLUDED.status,full_time_home=EXCLUDED.full_time_home,full_time_away=EXCLUDED.full_time_away,
 half_time_home=EXCLUDED.half_time_home,half_time_away=EXCLUDED.half_time_away,winner_club_id=EXCLUDED.winner_club_id,
 source=EXCLUDED.source,import_sha256=EXCLUDED.import_sha256`,
			match.ID, match.Season, match.Division, match.Round, match.Date, match.Time,
			match.HomeClubID, match.AwayClubID, match.Status, home, away, halfHome, halfAway, match.WinnerClubID, source, checksum)
	}
	results := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := results.Exec(); err != nil {
			_ = results.Close()
			return nil, fmt.Errorf("importar registro %d: %w", i+1, err)
		}
	}
	if err := results.Close(); err != nil {
		return nil, fmt.Errorf("fechar importação: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO categories(game_mode,slug,label,group_key,rule_type,rule_value)
 SELECT 'football_brasileirao','defeated-'||id,left('Venceu '||name,120),'opponent:'||id,'defeated_club',id
 FROM brasileirao_clubs ORDER BY id
 ON CONFLICT(game_mode,slug) DO UPDATE SET label=EXCLUDED.label,
 group_key=EXCLUDED.group_key,rule_type=EXCLUDED.rule_type,rule_value=EXCLUDED.rule_value`); err != nil {
		return nil, fmt.Errorf("sincronizar categorias de futebol (aplique todas as migrations): %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("confirmar importação: %w", err)
	}
	return &BrasileiraoSeedResult{Clubs: len(dataset.Clubs), Seasons: len(dataset.Seasons), Matches: len(dataset.Matches)}, nil
}

func decodeBrasileirao(raw []byte) (*models.BrasileiraoDataset, error) {
	var dataset models.BrasileiraoDataset
	if err := json.Unmarshal(raw, &dataset); err != nil {
		return nil, fmt.Errorf("JSON do Brasileirão inválido: %w", err)
	}
	if err := validateBrasileirao(&dataset); err != nil {
		return nil, fmt.Errorf("catálogo do Brasileirão inválido: %w", err)
	}
	return &dataset, nil
}

func validateBrasileirao(dataset *models.BrasileiraoDataset) error {
	var metadata struct {
		SchemaVersion int `json:"schema_version"`
		StartYear     int `json:"start_year"`
		EndYear       int `json:"end_year"`
	}
	if err := json.Unmarshal(dataset.Metadata, &metadata); err != nil {
		return fmt.Errorf("metadata inválido: %w", err)
	}
	if metadata.SchemaVersion != 1 || metadata.StartYear < 2018 || metadata.EndYear > 2100 || metadata.EndYear < metadata.StartYear {
		return fmt.Errorf("schema_version ou intervalo de anos não suportado")
	}
	if len(dataset.Clubs) == 0 || len(dataset.Seasons) == 0 || len(dataset.Matches) == 0 {
		return fmt.Errorf("clubes, temporadas e partidas são obrigatórios")
	}
	clubs := map[string]bool{}
	for _, club := range dataset.Clubs {
		if !brasileiraoClubID.MatchString(club.ID) || len(club.ID) > 60 || clubs[club.ID] || strings.TrimSpace(club.Name) == "" || len(club.Aliases) == 0 {
			return fmt.Errorf("clube inválido ou duplicado: %q", club.ID)
		}
		clubs[club.ID] = true
	}
	key := func(year int, division string) string { return fmt.Sprintf("%d/%s", year, division) }
	seasons := map[string]models.BrasileiraoSeason{}
	for _, season := range dataset.Seasons {
		id := key(season.Year, season.Division)
		if _, ok := seasons[id]; ok {
			return fmt.Errorf("temporada duplicada: %s", id)
		}
		if season.Year < metadata.StartYear || season.Year > metadata.EndYear || (season.Division != "A" && season.Division != "B") {
			return fmt.Errorf("temporada inválida: %s", id)
		}
		if season.Coverage != "complete" && season.Coverage != "partial" && season.Coverage != "missing" {
			return fmt.Errorf("cobertura inválida: %s", id)
		}
		if season.Matches < 0 || season.Teams < 0 || season.Finished < 0 || season.Awarded < 0 || season.Pending < 0 || season.Postponed < 0 || season.Cancelled < 0 {
			return fmt.Errorf("contagem negativa: %s", id)
		}
		if season.Coverage == "missing" && (season.SourceFile != nil || season.Matches != 0 || season.Teams != 0 || season.ScheduleComplete || season.ResultsComplete) {
			return fmt.Errorf("temporada ausente possui dados: %s", id)
		}
		if season.Coverage != "missing" && (season.SourceFile == nil || strings.TrimSpace(*season.SourceFile) == "") {
			return fmt.Errorf("temporada sem arquivo de origem: %s", id)
		}
		seasons[id] = season
	}
	if len(seasons) != (metadata.EndYear-metadata.StartYear+1)*2 {
		return fmt.Errorf("cobertura precisa incluir cada ano e divisão, inclusive os ausentes")
	}
	type counts struct {
		total           int
		statuses        map[string]int
		teams           map[string]bool
		rounds          map[int]map[string]bool
		roundDuplicates bool
	}
	observed := map[string]*counts{}
	ids := map[string]bool{}
	for _, match := range dataset.Matches {
		fail := func(message string) error { return fmt.Errorf("partida %q: %s", match.ID, message) }
		season, ok := seasons[key(match.Season, match.Division)]
		if !ok || season.Coverage == "missing" {
			return fail("temporada inexistente ou ausente")
		}
		expectedID := fmt.Sprintf("br-%s-%d:%s:%s", strings.ToLower(match.Division), match.Season, match.HomeClubID, match.AwayClubID)
		if match.ID != expectedID || ids[match.ID] {
			return fail("ID inválido ou confronto duplicado")
		}
		ids[match.ID] = true
		if !clubs[match.HomeClubID] || !clubs[match.AwayClubID] || match.HomeClubID == match.AwayClubID {
			return fail("clubes inválidos")
		}
		date, err := time.Parse("2006-01-02", match.Date)
		if err != nil || date.Year() < match.Season || date.Year() > match.Season+1 {
			return fail("data inválida; temporada e ano civil são distintos")
		}
		if match.Time != nil {
			if _, err := time.Parse("15:04", *match.Time); err != nil {
				return fail("horário inválido")
			}
		}
		if match.Round < 1 || match.Round > 38 {
			return fail("rodada inválida")
		}
		if match.Source.Line < 1 || match.Source.File != *season.SourceFile || strings.TrimSpace(match.Source.Text) == "" {
			return fail("origem inválida")
		}
		score := match.Score.FullTime
		if match.Status == "finished" || match.Status == "awarded" {
			if score == nil || score.Home < 0 || score.Away < 0 {
				return fail("placar final obrigatório ou negativo")
			}
			winner := ""
			if score.Home > score.Away {
				winner = match.HomeClubID
			} else if score.Away > score.Home {
				winner = match.AwayClubID
			}
			if (winner == "" && match.WinnerClubID != nil) || (winner != "" && (match.WinnerClubID == nil || *match.WinnerClubID != winner)) {
				return fail("vencedor incompatível com placar")
			}
		} else if match.Status != "pending" && match.Status != "postponed" && match.Status != "cancelled" {
			return fail("status inválido")
		} else if score != nil || match.WinnerClubID != nil {
			return fail("partida não concluída possui placar/vencedor")
		}
		if half := match.Score.HalfTime; half != nil && (score == nil || half.Home < 0 || half.Away < 0 || half.Home > score.Home || half.Away > score.Away) {
			return fail("placar do intervalo inválido")
		}
		id := key(match.Season, match.Division)
		if observed[id] == nil {
			observed[id] = &counts{statuses: map[string]int{}, teams: map[string]bool{}, rounds: map[int]map[string]bool{}}
		}
		c := observed[id]
		c.total++
		c.statuses[match.Status]++
		c.teams[match.HomeClubID] = true
		c.teams[match.AwayClubID] = true
		if c.rounds[match.Round] == nil {
			c.rounds[match.Round] = map[string]bool{}
		}
		for _, club := range []string{match.HomeClubID, match.AwayClubID} {
			if c.rounds[match.Round][club] {
				c.roundDuplicates = true
			}
			c.rounds[match.Round][club] = true
		}
	}
	for id, season := range seasons {
		c := observed[id]
		if c == nil {
			c = &counts{statuses: map[string]int{}, teams: map[string]bool{}}
		}
		if c.total != season.Matches || len(c.teams) != season.Teams || c.statuses["finished"] != season.Finished || c.statuses["awarded"] != season.Awarded || c.statuses["pending"] != season.Pending || c.statuses["postponed"] != season.Postponed || c.statuses["cancelled"] != season.Cancelled {
			return fmt.Errorf("contagens não correspondem às partidas: %s", id)
		}
		scheduleComplete := c.total == 380 && len(c.teams) == 20 && len(c.rounds) == 38 && !c.roundDuplicates
		resultsComplete := scheduleComplete && c.statuses["finished"]+c.statuses["awarded"] == 380
		if season.ScheduleComplete != scheduleComplete || season.ResultsComplete != resultsComplete || (season.Coverage == "complete") != resultsComplete {
			return fmt.Errorf("cobertura inconsistente: %s", id)
		}
	}
	return nil
}
