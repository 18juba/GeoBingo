package database

import (
	"encoding/json"
	"os"
	"testing"

	"GeoBingo/internal/models"
)

const brasileiraoFixture = `{
 "metadata":{"schema_version":1,"start_year":2020,"end_year":2020,"dataset_version":"test"},
 "clubs":[
 {"id":"a","name":"A","aliases":["A FC"]},
 {"id":"b","name":"B","aliases":["B FC"]},
 {"id":"c","name":"C","aliases":["C FC"]},
 {"id":"d","name":"D","aliases":["D FC"]}],
 "seasons":[
 {"year":2020,"division":"A","coverage":"partial","source_file":"2020_br1.txt",
  "matches":3,"teams":4,"finished":2,"pending":1},
 {"year":2020,"division":"B","coverage":"missing","source_file":null,"matches":0,"teams":0}],
 "matches":[
 {"id":"br-a-2020:a:b","season":2020,"division":"A","round":1,"date":"2021-01-01","time":"18:00",
  "home_club_id":"a","away_club_id":"b","status":"finished","winner_club_id":"a",
  "score":{"full_time":{"home":1,"away":0},"half_time":{"home":0,"away":0}},
  "source":{"file":"2020_br1.txt","line":10,"text":"A FC v B FC 1-0 (0-0)"}},
 {"id":"br-a-2020:b:c","season":2020,"division":"A","round":1,"date":"2021-01-02","time":null,
  "home_club_id":"b","away_club_id":"c","status":"finished","winner_club_id":null,
  "score":{"full_time":{"home":0,"away":0},"half_time":null},
  "source":{"file":"2020_br1.txt","line":11,"text":"B FC v C FC 0-0"}},
 {"id":"br-a-2020:c:d","season":2020,"division":"A","round":1,"date":"2021-01-03","time":null,
  "home_club_id":"c","away_club_id":"d","status":"pending","winner_club_id":null,
  "score":{"full_time":null,"half_time":null},
  "source":{"file":"2020_br1.txt","line":12,"text":"C FC v D FC"}}]}`

func fixtureBrasileirao(t *testing.T) *models.BrasileiraoDataset {
	t.Helper()
	dataset, err := decodeBrasileirao([]byte(brasileiraoFixture))
	if err != nil {
		t.Fatal(err)
	}
	return dataset
}

func TestValidateBrasileiraoRejectsBrokenCatalog(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*models.BrasileiraoDataset)
	}{
		{"unknown schema", func(d *models.BrasileiraoDataset) { d.Metadata = json.RawMessage(`{"schema_version":2}`) }},
		{"duplicate club", func(d *models.BrasileiraoDataset) { d.Clubs = append(d.Clubs, d.Clubs[0]) }},
		{"unknown club", func(d *models.BrasileiraoDataset) { d.Matches[0].HomeClubID = "unknown" }},
		{"wrong winner", func(d *models.BrasileiraoDataset) { d.Matches[0].WinnerClubID = &d.Clubs[1].ID }},
		{"pending with score", func(d *models.BrasileiraoDataset) { d.Matches[2].Score.FullTime = &models.BrasileiraoScore{} }},
		{"finished without score", func(d *models.BrasileiraoDataset) { d.Matches[0].Score.FullTime = nil }},
		{"half time exceeds final", func(d *models.BrasileiraoDataset) { d.Matches[0].Score.HalfTime.Home = 2 }},
		{"duplicate fixture", func(d *models.BrasileiraoDataset) { d.Matches = append(d.Matches, d.Matches[0]) }},
		{"bad date", func(d *models.BrasileiraoDataset) { d.Matches[0].Date = "2022-01-01" }},
		{"bad clock", func(d *models.BrasileiraoDataset) { v := "25:00"; d.Matches[0].Time = &v }},
		{"missing coverage entry", func(d *models.BrasileiraoDataset) { d.Seasons = d.Seasons[:1] }},
		{"wrong counts", func(d *models.BrasileiraoDataset) { d.Seasons[0].Pending = 0 }},
		{"wrong source", func(d *models.BrasileiraoDataset) { d.Matches[0].Source.File = "other.txt" }},
		{"wrong complete flag", func(d *models.BrasileiraoDataset) { d.Seasons[0].ResultsComplete = true }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d := fixtureBrasileirao(t)
			test.mutate(d)
			if err := validateBrasileirao(d); err == nil {
				t.Fatal("invalid dataset accepted")
			}
		})
	}
}

func TestBrasileiraoScoreRequiresBothGoals(t *testing.T) {
	for _, raw := range []string{`{}`, `{"home":0}`, `{"home":null,"away":0}`, `{"home":0,"away":"0"}`} {
		var score models.BrasileiraoScore
		if err := json.Unmarshal([]byte(raw), &score); err == nil {
			t.Fatalf("missing/invalid goal interpreted as zero: %s", raw)
		}
	}
}

// The full local catalog is intentionally not versioned. CI tests use fixtures.
func localBrasileiraoFile(t *testing.T) string {
	t.Helper()
	path := os.Getenv("TEST_BRASILEIRAO_JSON_PATH")
	if path == "" {
		t.Skip("set TEST_BRASILEIRAO_JSON_PATH to validate the optional local catalog")
	}
	return path
}

func TestRealBrasileiraoDatasetValidates(t *testing.T) {
	raw, err := os.ReadFile(localBrasileiraoFile(t))
	if err != nil {
		t.Fatal(err)
	}
	dataset, err := decodeBrasileirao(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(dataset.Clubs) == 0 || len(dataset.Matches) == 0 {
		t.Fatal("empty catalog")
	}
}
