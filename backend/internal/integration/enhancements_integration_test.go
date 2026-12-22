package integration_test

import (
	"GeoBingo/internal/models"
	"GeoBingo/internal/modules/catalog/importer"
	"GeoBingo/internal/modules/gameplay"
	"context"
	"errors"
	"testing"
	"time"
)

func TestGameplayEnhancementsMigrationCategoriesRarityAndChallenges(t *testing.T) {
	pool := testPool(t)
	for n := 4; n <= 16; n++ {
		applyMigration(t, pool, n)
	}
	ctx := context.Background()
	if err := importer.RunSeeder(ctx, pool, "../../countries.json"); err != nil {
		t.Fatalf("RunSeeder failed: %v", err)
	}
	if _, err := importer.RunCountryFactsSeeder(ctx, pool, "../../countries.json"); err != nil {
		t.Fatalf("RunCountryFactsSeeder failed: %v", err)
	}

	mods := newTestModules(pool)
	boardSvc := newTestBoardService(mods, nil, time.UTC)
	sessionSvc := newTestSessionService(mods, boardSvc)
	sessionSvc.SetFactReader(mods.Catalog)
	curatedCount, err := mods.Catalog.ImportCuratedFactsFile(ctx, "geography", "../../data/facts/geography.curated.json", false)
	if err != nil {
		t.Fatalf("ImportCuratedFactsFile failed: %v", err)
	}
	if curatedCount != 2250 {
		t.Fatalf("expected 2250 curated facts, got %d", curatedCount)
	}

	// Verify new categories load with non-empty candidates.
	cat, err := mods.Catalog.LoadCatalog(ctx, "geography")
	if err != nil {
		t.Fatalf("LoadCatalog failed: %v", err)
	}
	newSlugs := map[string]int{}
	for _, c := range cat.Categories {
		newSlugs[c.Slug] = len(cat.Candidates[c.ID])
	}
	for _, slug := range []string{"brics", "g20", "caribbean", "southeast-asia", "monarchy", "republic", "federal-state"} {
		if newSlugs[slug] < 5 {
			t.Fatalf("expected >=5 candidates for new category %q, got %d", slug, newSlugs[slug])
		}
	}

	// Verify daily submit records rarity and gates review until finished.
	today := time.Now().UTC()
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	board, err := boardSvc.EnsureBoardForDate(ctx, "geography", today)
	if err != nil {
		t.Fatalf("EnsureBoardForDate failed: %v", err)
	}
	s1, err := sessionSvc.Create(ctx, "geography", models.SessionRequest{Modality: "daily", Date: today.Format("2006-01-02")})
	if err != nil {
		t.Fatalf("Create daily session failed: %v", err)
	}
	if _, err := sessionSvc.Review(ctx, s1.ID); !errors.Is(err, gameplay.ErrReviewNotReady) {
		t.Fatalf("expected ErrReviewNotReady while session active, got %v", err)
	}

	// Solve a valid unique 3x3 matrix from the frozen snapshot via backtracking.
	var picked [9]string
	used := map[string]bool{}
	var solve func(int) bool
	solve = func(idx int) bool {
		if idx == 9 {
			return true
		}
		for _, cand := range board.Snapshot.Cells[idx] {
			if used[cand] {
				continue
			}
			used[cand] = true
			picked[idx] = cand
			if solve(idx + 1) {
				return true
			}
			delete(used, cand)
			picked[idx] = ""
		}
		return false
	}
	if !solve(0) {
		t.Fatal("could not find valid unique 3x3 solution for generated board")
	}
	matrix := [][]string{picked[0:3], picked[3:6], picked[6:9]}
	submitRes, err := sessionSvc.Submit(ctx, s1.ID, models.BoardSubmission{Matrix: matrix})
	if err != nil || !submitRes.Won {
		t.Fatalf("Submit failed: res=%+v err=%v", submitRes, err)
	}
	review, err := sessionSvc.Review(ctx, s1.ID)
	if err != nil {
		t.Fatalf("Review after finish failed: %v", err)
	}
	if len(review.Examples) != 9 || len(review.Rarity) != 9 || review.Rarity[0] == nil || review.Rarity[0].Percentage != 100 {
		t.Fatalf("unexpected review payload: %+v", review)
	}

	// Verify friend challenge room lifecycle: create -> waiting (no board leaked) -> join -> start -> play -> scoreboard.
	challenge, err := sessionSvc.CreateChallenge(ctx, "geography", models.ChallengeRequest{Difficulty: "any", PlayerName: "Host"})
	if err != nil || challenge.Code == "" || challenge.Status != gameplay.ChallengeStatusWaiting || challenge.Board != nil || !challenge.Joined || challenge.ParticipantToken == "" {
		t.Fatalf("CreateChallenge failed: %+v %v", challenge, err)
	}
	hostToken := challenge.ParticipantToken

	// Cannot start with only 1 participant and cannot start a game session while waiting.
	if _, err := sessionSvc.StartChallenge(ctx, "geography", challenge.Code, hostToken); !errors.Is(err, gameplay.ErrChallengeNeedsPlayers) {
		t.Fatalf("expected ErrChallengeNeedsPlayers with 1 player, got %v", err)
	}
	if _, err := sessionSvc.Create(ctx, "geography", models.SessionRequest{Modality: "challenge", ChallengeCode: challenge.Code, ParticipantToken: hostToken}); !errors.Is(err, gameplay.ErrChallengeNotStarted) {
		t.Fatalf("expected ErrChallengeNotStarted while room waiting, got %v", err)
	}

	// Second player joins via code alone (no theme required); room is 1v1 (3rd player rejected) and hides clues until host starts.
	joined, err := sessionSvc.JoinChallenge(ctx, "", challenge.Code, models.ChallengeJoinRequest{PlayerName: "Guest"}, "")
	if err != nil || joined.Theme != "geography" || len(joined.Participants) != 2 || joined.Board != nil || joined.ParticipantToken == "" {
		t.Fatalf("JoinChallenge failed: %+v %v", joined, err)
	}
	guestToken := joined.ParticipantToken
	if _, err := sessionSvc.JoinChallenge(ctx, "", challenge.Code, models.ChallengeJoinRequest{PlayerName: "Third"}, ""); !errors.Is(err, gameplay.ErrChallengeRoomFull) {
		t.Fatalf("expected ErrChallengeRoomFull for 3rd player in 1v1 room, got %v", err)
	}

	// Only host can start the 1v1 match (also works without passing theme in path).
	if _, err := sessionSvc.StartChallenge(ctx, "", challenge.Code, guestToken); !errors.Is(err, gameplay.ErrChallengeHostOnly) {
		t.Fatalf("expected ErrChallengeHostOnly when guest tries to start, got %v", err)
	}
	started, err := sessionSvc.StartChallenge(ctx, "", challenge.Code, hostToken)
	if err != nil || started.Theme != "geography" || started.Status != gameplay.ChallengeStatusStarted || started.Board == nil || started.StartedAt == nil {
		t.Fatalf("StartChallenge failed: %+v %v", started, err)
	}

	// Both players can now create challenge sessions linked to their participant records.
	cs, err := sessionSvc.Create(ctx, "geography", models.SessionRequest{Modality: "challenge", ChallengeCode: challenge.Code, ParticipantToken: hostToken})
	if err != nil || cs.Modality != "challenge" || cs.ChallengeCode != challenge.Code {
		t.Fatalf("Create challenge session failed: %+v %v", cs, err)
	}
	// Solve the challenge session and verify the room scoreboard updates the participant record.
	var cPicked [9]string
	cUsed := map[string]bool{}
	var solveChallenge func(int) bool
	solveChallenge = func(idx int) bool {
		if idx == 9 {
			return true
		}
		for _, cand := range cs.Snapshot.Cells[idx] {
			if cUsed[cand] {
				continue
			}
			cUsed[cand] = true
			cPicked[idx] = cand
			if solveChallenge(idx + 1) {
				return true
			}
			delete(cUsed, cand)
			cPicked[idx] = ""
		}
		return false
	}
	if !solveChallenge(0) {
		t.Fatal("could not solve generated challenge board")
	}
	cMatrix := [][]string{cPicked[0:3], cPicked[3:6], cPicked[6:9]}
	cSub, err := sessionSvc.Submit(ctx, cs.ID, models.BoardSubmission{Matrix: cMatrix})
	if err != nil || !cSub.Won {
		t.Fatalf("Submit challenge session failed: %+v %v", cSub, err)
	}

	fetched, err := sessionSvc.GetChallenge(ctx, "", challenge.Code, hostToken)
	if err != nil || fetched.Code != challenge.Code || fetched.Theme != "geography" || len(fetched.Participants) != 2 {
		t.Fatalf("GetChallenge failed: %+v %v", fetched, err)
	}
	if !fetched.Participants[0].Finished || fetched.Participants[0].Won == nil || !*fetched.Participants[0].Won || fetched.Participants[0].CorrectCount == nil || *fetched.Participants[0].CorrectCount != 9 {
		t.Fatalf("expected finished host participant result in challenge scoreboard, got %+v", fetched.Participants[0])
	}
	if fetched.Participants[1].Finished {
		t.Fatalf("expected guest participant to still be unfinished, got %+v", fetched.Participants[1])
	}

	// Verify public catalog facts lookup returns curated facts first.
	facts, err := mods.Catalog.ListEntityFacts(ctx, "geography", "pt-BR", []string{"BRA", "JPN"})
	if err != nil || len(facts["BRA"]) < 3 || facts["BRA"][0].Source != "curated" {
		t.Fatalf("unexpected curated facts lookup: %+v %v", facts["BRA"], err)
	}
}
