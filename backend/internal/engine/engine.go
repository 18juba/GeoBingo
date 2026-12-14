// Package engine implements the board mechanic independently of any theme or database.
package engine

import (
	"GeoBingo/internal/models"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

var ErrUnsupportedTheme = errors.New("tema não registrado")
var ErrInvalidAnswer = errors.New("identificador da resposta inválido")
var ErrUnknownEntity = errors.New("resposta não encontrada")
var ErrNoValidBoard = errors.New("nenhum tabuleiro válido para as categorias e dificuldade solicitadas")
var ErrInsufficientCategories = errors.New("são necessários ao menos 6 grupos de categorias ativos")
var ErrInvalidDifficulty = errors.New("dificuldade deve ser any, easy, medium ou hard")

type Catalog struct {
	Theme      string
	Categories []models.Category
	Candidates map[int64][]string
	EntityIDs  []string
	Rules      models.BoardRules
	Version    string
}

func sortedUnique(ids []string) []string {
	result := append([]string{}, ids...)
	sort.Strings(result)
	return compact(result)
}
func compact(ids []string) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if len(result) == 0 || result[len(result)-1] != id {
			result = append(result, id)
		}
	}
	return result
}
func (c *Catalog) Seal() error {
	if c == nil || c.Theme == "" {
		return errors.New("catálogo sem tema")
	}
	if c.Rules.Size != 3 || c.Rules.MinimumCandidates < 2 {
		return errors.New("regras do catálogo inválidas")
	}
	sort.Slice(c.Categories, func(i, j int) bool { return c.Categories[i].ID < c.Categories[j].ID })
	c.EntityIDs = sortedUnique(c.EntityIDs)
	seen := map[int64]bool{}
	frozen := make([]models.FrozenCategory, 0, len(c.Categories))
	for _, category := range c.Categories {
		if category.ID <= 0 || category.GameMode != c.Theme || category.GroupKey == "" {
			return errors.New("categoria não pertence ao tema ou não possui grupo e ID válidos")
		}
		if seen[category.ID] {
			return errors.New("categorias com IDs duplicados")
		}
		seen[category.ID] = true
		ids, ok := c.Candidates[category.ID]
		if !ok {
			return fmt.Errorf("categoria %d sem candidatos", category.ID)
		}
		c.Candidates[category.ID] = sortedUnique(ids)
		for _, id := range c.Candidates[category.ID] {
			if !contains(c.EntityIDs, id) {
				return fmt.Errorf("candidato %s fora do catálogo", id)
			}
		}
		frozen = append(frozen, models.FreezeCategory(category))
	}
	raw, err := json.Marshal(struct {
		Theme      string
		Categories []models.FrozenCategory
		Candidates map[int64][]string
		Entities   []string
		Rules      models.BoardRules
	}{c.Theme, frozen, c.Candidates, c.EntityIDs, c.Rules})
	if err != nil {
		return err
	}
	hash := sha256.Sum256(raw)
	c.Version = hex.EncodeToString(hash[:])
	return nil
}
func intersectionCount(a, b []string) int {
	count := 0
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			count++
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	return count
}

func Intersection(a, b []string) []string {
	result := make([]string, 0)
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			result = append(result, a[i])
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	return result
}
func (c *Catalog) Snapshot(rows, columns []models.Category) *models.BoardSnapshot {
	s := &models.BoardSnapshot{SchemaVersion: 1, Theme: c.Theme, DatasetVersion: c.Version, EntityIDs: append([]string{}, c.EntityIDs...), Rules: c.Rules}
	for _, row := range rows {
		s.Rows = append(s.Rows, models.FreezeCategory(row))
	}
	for _, col := range columns {
		s.Columns = append(s.Columns, models.FreezeCategory(col))
	}
	for _, row := range rows {
		for _, col := range columns {
			s.Cells = append(s.Cells, Intersection(c.Candidates[row.ID], c.Candidates[col.ID]))
		}
	}
	s.Statistics = Statistics(s.Cells)
	return s
}
func Statistics(cells [][]string) models.BoardStatistics {
	s := models.BoardStatistics{}
	counts := map[string]int{}
	total := 0
	for i, cell := range cells {
		if i == 0 || len(cell) < s.Minimum {
			s.Minimum = len(cell)
		}
		if len(cell) > s.Maximum {
			s.Maximum = len(cell)
		}
		total += len(cell)
		for _, id := range cell {
			counts[id]++
		}
	}
	s.UniqueCandidates = len(counts)
	if len(cells) > 0 {
		s.Average = float64(total) / float64(len(cells))
	}
	peak := 0
	for _, count := range counts {
		if count > peak {
			peak = count
		}
	}
	if len(cells) > 0 {
		s.Concentration = float64(peak) / float64(len(cells))
	}
	s.Difficulty = "hard"
	if s.Average >= 15 {
		s.Difficulty = "easy"
	} else if s.Average >= 5 {
		s.Difficulty = "medium"
	}
	return s
}

// DistinctAssignment uses augmenting paths, avoiding exponential backtracking.
func DistinctAssignment(cells [][]string) bool {
	owner := map[string]int{}
	var assign func(int, map[string]bool) bool
	assign = func(cell int, visited map[string]bool) bool {
		for _, id := range cells[cell] {
			if visited[id] {
				continue
			}
			visited[id] = true
			old, used := owner[id]
			if !used || assign(old, visited) {
				owner[id] = cell
				return true
			}
		}
		return false
	}
	for i := range cells {
		if !assign(i, map[string]bool{}) {
			return false
		}
	}
	return true
}
func ValidateDifficulty(value string) error {
	switch value {
	case "", "any", "easy", "medium", "hard":
		return nil
	}
	return ErrInvalidDifficulty
}
func Generate(ctx context.Context, c *Catalog, seed int64, difficulty string, attempts int) (*models.BoardSnapshot, error) {
	if err := ValidateDifficulty(difficulty); err != nil {
		return nil, err
	}
	if c == nil || c.Version == "" {
		if err := c.Seal(); err != nil {
			return nil, err
		}
	}
	groups := map[string]bool{}
	for _, cat := range c.Categories {
		groups[cat.GroupKey] = true
	}
	if len(groups) < models.BoardSize*2 {
		return nil, ErrInsufficientCategories
	}
	random := rand.New(rand.NewSource(seed))
	// Compatibility is precomputed once; every selected column must have enough
	// candidates for all three rows before a snapshot is constructed.
	compatible := map[[2]int64]int{}
	for _, a := range c.Categories {
		for _, b := range c.Categories {
			if a.ID < b.ID && a.GroupKey != b.GroupKey {
				count := intersectionCount(c.Candidates[a.ID], c.Candidates[b.ID])
				compatible[[2]int64{a.ID, b.ID}] = count
				compatible[[2]int64{b.ID, a.ID}] = count
			}
		}
	}
	for attempt := 0; attempt < attempts; attempt++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		rows := make([]models.Category, 0, 3)
		used := map[string]bool{}
		permutation := random.Perm(len(c.Categories))
		for _, i := range permutation {
			cat := c.Categories[i]
			if used[cat.GroupKey] {
				continue
			}
			used[cat.GroupKey] = true
			rows = append(rows, cat)
			if len(rows) == 3 {
				break
			}
		}
		choices := make([]models.Category, 0, len(c.Categories))
		score := map[int64]float64{}
		for _, i := range random.Perm(len(c.Categories)) {
			cat := c.Categories[i]
			if used[cat.GroupKey] {
				continue
			}
			valid := true
			total := 0
			for _, row := range rows {
				count := compatible[[2]int64{row.ID, cat.ID}]
				if count < c.Rules.MinimumCandidates {
					valid = false
					break
				}
				total += count
			}
			if valid {
				choices = append(choices, cat)
				score[cat.ID] = float64(total) / 3
			}
		}
		switch difficulty {
		case "hard":
			sort.SliceStable(choices, func(i, j int) bool { return score[choices[i].ID] < score[choices[j].ID] })
		case "easy":
			sort.SliceStable(choices, func(i, j int) bool { return score[choices[i].ID] > score[choices[j].ID] })
		case "medium":
			sort.SliceStable(choices, func(i, j int) bool {
				a, b := score[choices[i].ID]-9, score[choices[j].ID]-9
				if a < 0 {
					a = -a
				}
				if b < 0 {
					b = -b
				}
				return a < b
			})
		}
		columns := make([]models.Category, 0, 3)
		for _, cat := range choices {
			if used[cat.GroupKey] {
				continue
			}
			used[cat.GroupKey] = true
			columns = append(columns, cat)
			if len(columns) == 3 {
				break
			}
		}
		if len(columns) != 3 {
			continue
		}
		if difficulty != "" && difficulty != "any" {
			totalCandidates := 0
			for _, row := range rows {
				for _, col := range columns {
					totalCandidates += compatible[[2]int64{row.ID, col.ID}]
				}
			}
			avg := float64(totalCandidates) / float64(models.BoardSize*models.BoardSize)
			expectedDifficulty := "hard"
			if avg >= 15 {
				expectedDifficulty = "easy"
			} else if avg >= 5 {
				expectedDifficulty = "medium"
			}
			if expectedDifficulty != difficulty {
				continue
			}
		}
		snapshot := c.Snapshot(rows, columns)
		if c.Rules.UniqueAnswers && !DistinctAssignment(snapshot.Cells) {
			continue
		}
		if difficulty != "" && difficulty != "any" && snapshot.Statistics.Difficulty != difficulty {
			continue
		}
		return snapshot, nil
	}
	return nil, fmt.Errorf("%w: dificuldade %q, %d tentativas", ErrNoValidBoard, difficulty, attempts)
}
func contains(ids []string, id string) bool {
	i := sort.SearchStrings(ids, id)
	return i < len(ids) && ids[i] == id
}
func Match(s *models.BoardSnapshot, row, column int, id string) (bool, error) {
	if s == nil || len(s.Cells) != 9 || row < 0 || row >= 3 || column < 0 || column >= 3 {
		return false, errors.New("snapshot ou célula inválido")
	}
	if !contains(s.EntityIDs, id) {
		return false, ErrUnknownEntity
	}
	return contains(s.Cells[row*3+column], id), nil
}
func NormalizeGeography(value string) (string, error) {
	value = strings.ToUpper(strings.TrimSpace(value))
	if len(value) != 3 {
		return "", ErrInvalidAnswer
	}
	for _, r := range value {
		if r < 'A' || r > 'Z' {
			return "", ErrInvalidAnswer
		}
	}
	return value, nil
}
