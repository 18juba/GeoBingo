package repository_test

import (
	"GeoBingo/internal/database"
	"GeoBingo/internal/engine"
	"GeoBingo/internal/handler"
	"GeoBingo/internal/models"
	"GeoBingo/internal/repository"
	"GeoBingo/internal/server"
	"GeoBingo/internal/service"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRealCountryCatalogAndHTTPGameplay(t *testing.T) {
	pool := testPool(t)
	applyMigration(t, pool, 4)
	applyMigration(t, pool, 6)
	applyMigration(t, pool, 5)
	for _, n := range []int{7, 8, 9, 10, 11} {
		applyMigration(t, pool, n)
	}
	ctx := context.Background()
	if err := database.RunSeeder(ctx, repository.NewCountryRepository(pool), "../../countries.json"); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewGameRepository(pool)
	catalog, err := repo.LoadCatalog(ctx, "geography")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("real catalog: %d categories, %d entities, dataset %s", len(catalog.Categories), len(catalog.EntityIDs), catalog.Version)
	if catalog.Rules.EligibleEntities != "countries_and_territories" {
		t.Fatal("wrong geography eligibility")
	}
	for _, id := range []string{"GRL", "PRI", "HKG"} {
		country, err := repository.NewCountryRepository(pool).GetCountryByID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if country.IsIndependent {
			t.Fatalf("fixture %s must be a territory", id)
		}
		category := models.Category{RuleType: "continent", RuleValue: country.Continent}
		correct, err := repository.NewGeographyDomain(pool).CountryMatches(ctx, id, category, models.Category{RuleType: "area_min", RuleValue: "0"})
		if err != nil || !correct {
			t.Fatalf("territory %s rejected: %v", id, err)
		}
		independent, err := repository.NewGeographyDomain(pool).CountryMatches(ctx, id, category, models.Category{RuleType: "independent", RuleValue: "true"})
		if err != nil || independent {
			t.Fatalf("territory %s incorrectly considered independent: %v", id, err)
		}
	}
	var snapshot *models.BoardSnapshot
	for seed := int64(0); seed < 20; seed++ {
		s, err := engine.Generate(ctx, catalog, seed, "any", 1000)
		if err != nil {
			t.Fatalf("real catalog seed %d: %v", seed, err)
		}
		if err := engine.ValidateSnapshot(s); err != nil {
			t.Fatal(err)
		}
		snapshot = s
	}
	boards := service.NewBoardService(repo, nil, time.UTC)
	date := time.Now().UTC()
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	daily, err := repo.SaveSnapshotBoard(ctx, "geography", date, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	router := server.NewWithObservability(":0", handler.NewBoardHandler(boards), nil, nil, nil, handler.NewSessionHandler(service.NewSessionService(repo, boards))).Handler
	request := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
		if response.Code != status {
			t.Fatalf("%s %s: expected %d, got %d: %s", method, path, status, response.Code, response.Body.String())
		}
		if !strings.Contains(response.Header().Get("Content-Type"), "application/json") {
			t.Fatal("response is not JSON")
		}
		return response
	}
	for _, path := range []string{"/themes/geography/daily/today"} {
		response := request("GET", path, "", 200)
		if strings.Contains(response.Body.String(), "entity_ids") || strings.Contains(response.Body.String(), "rule_value") {
			t.Fatal("daily API leaked answers")
		}
	}
	for _, item := range []struct{ method, path string }{
		{"GET", "/boards/geography/today"},
		{"GET", "/boards/geography/dates"},
		{"GET", "/boards/geography/2026-08-29"},
		{"POST", "/boards/geography/2026-08-29/guesses"},
		{"POST", "/boards/geography/2026-08-29/validate"},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(item.method, item.path, nil))
		if response.Code != 404 {
			t.Fatalf("legacy route still available: %s %s", item.method, item.path)
		}
	}
	request("POST", "/themes/geography/daily/"+date.Format("2006-01-02")+"/guesses", `{"country_id":"BRA","row":0,"column":0}`, 400)
	create := request("POST", "/themes/geography/sessions", `{"modality":"daily"}`, 201)
	var session models.Session
	if err := json.Unmarshal(create.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	get := request("GET", "/sessions/"+session.ID, "", 200)
	if !strings.Contains(get.Body.String(), date.Format("2006-01-02")) {
		t.Fatal("lost daily session date")
	}
	solution := solveSnapshot(t, snapshot)
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			response := request("POST", "/sessions/"+session.ID+"/guesses", fmt.Sprintf(`{"row":%d,"column":%d,"answer_id":%q}`, row, col, solution[row][col]), 200)
			var result models.SessionGuessResult
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if !result.Correct {
				t.Fatal("valid session guess rejected", result.Reason)
			}
			if row == 2 && col == 2 && (!result.Session.Won || result.Session.Attempts != 9) {
				t.Fatal("session did not finish with 9 attempts")
			}
		}
	}
	response := request("POST", "/sessions/"+session.ID+"/guesses", fmt.Sprintf(`{"row":0,"column":0,"answer_id":%q}`, solution[0][0]), 200)
	if !strings.Contains(response.Body.String(), "finished") {
		t.Fatal("finished session remains editable")
	}
	body, _ := json.Marshal(models.BoardSubmission{Matrix: solution})
	response = request("POST", "/themes/geography/daily/"+date.Format("2006-01-02")+"/validate", string(body), 200)
	if !strings.Contains(response.Body.String(), `"won":true`) {
		t.Fatal("full validation failed")
	}
	solution[0][1] = solution[0][0]
	body, _ = json.Marshal(models.BoardSubmission{Matrix: solution})
	response = request("POST", "/themes/geography/daily/"+date.Format("2006-01-02")+"/validate", string(body), 200)
	if !strings.Contains(response.Body.String(), `"won":false`) {
		t.Fatal("duplicate accepted in full board")
	}
	for _, body := range []string{`{"modality":"practice","difficulty":"any"}`, `{"modality":"practice","difficulty":"medium"}`} {
		request("POST", "/themes/geography/sessions", body, 201)
	}
	request("POST", "/themes/geography/sessions", `{"modality":"daily","date":"9999-01-01"}`, 400)
	request("POST", "/themes/geography/sessions", `{"modality":"daily","difficulty":"hard"}`, 400)
	request("POST", "/themes/geography/sessions", `{"modality":"practice","date":"2020-01-01"}`, 400)
	request("POST", "/themes/geography/sessions", `{"modality":"practice","extra":true}`, 400)
	request("POST", "/themes/geography/sessions", `{} {}`, 400)
	request("POST", "/themes/geography/sessions", strings.Repeat(" ", 5000)+`{}`, 400)
	request("POST", "/themes/unsupported/sessions", `{"modality":"practice"}`, 400)
	request("GET", "/sessions/not-a-session", "", 404)
	request("POST", "/themes/geography/daily/"+date.Format("2006-01-02")+"/validate", `{"matrix":[]}`, 400)
	if daily.DatasetVersion != snapshot.DatasetVersion {
		t.Fatal("dataset mismatch")
	}
	report, err := repo.AuditCatalog(ctx, "geography")
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range report.Generation {
		t.Logf("difficulty %s: %d/%d generated", sample.Difficulty, sample.Successes, sample.Samples)
	}
}
func solveSnapshot(t *testing.T, s *models.BoardSnapshot) [][]string {
	t.Helper()
	answers := make([]string, 9)
	used := map[string]bool{}
	var visit func(int) bool
	visit = func(i int) bool {
		if i == 9 {
			return true
		}
		for _, id := range s.Cells[i] {
			if used[id] {
				continue
			}
			answers[i] = id
			used[id] = true
			if visit(i + 1) {
				return true
			}
			delete(used, id)
		}
		return false
	}
	if !visit(0) {
		t.Fatal("no distinct solution")
	}
	return [][]string{answers[:3], answers[3:6], answers[6:]}
}
