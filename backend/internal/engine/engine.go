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

// Familiar answers every cell needs for a board to earn each difficulty.
const (
	easyCellMinimum   = 8
	mediumCellMinimum = 3
	hardCellMinimum   = 1
)

type Catalog struct {
	Theme      string
	Categories []models.Category
	Candidates map[int64][]string
	EntityIDs  []string
	// Familiar holds the answers players can be expected to recall. Nil means all.
	Familiar []string
	Rules    models.BoardRules
	Version  string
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
	if c.Familiar != nil {
		c.Familiar = sortedUnique(c.Familiar)
	}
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
		Familiar   []string
		Rules      models.BoardRules
	}{c.Theme, frozen, c.Candidates, c.EntityIDs, c.Familiar, c.Rules})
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
	s.Statistics = Statistics(s.Cells, c.Familiar)
	return s
}

// Statistics describes a board; familiar must be sorted, and nil counts every answer.
func Statistics(cells [][]string, familiar []string) models.BoardStatistics {
	s := models.BoardStatistics{}
	counts := map[string]int{}
	total := 0
	for i, cell := range cells {
		known := len(cell)
		if familiar != nil {
			known = intersectionCount(cell, familiar)
		}
		if i == 0 || known < s.MinimumFamiliar {
			s.MinimumFamiliar = known
		}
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
	s.Difficulty = difficultyOf(s.MinimumFamiliar)
	return s
}

// difficultyOf rates a board by its hardest cell: one that nobody can fill
// spoils the other eight, however easy they are.
func difficultyOf(minimumFamiliar int) string {
	switch {
	case minimumFamiliar >= easyCellMinimum:
		return "easy"
	case minimumFamiliar >= mediumCellMinimum:
		return "medium"
	}
	return "hard"
}
func familiarFloor(difficulty string) int {
	switch difficulty {
	case "easy":
		return easyCellMinimum
	case "medium":
		return mediumCellMinimum
	}
	return hardCellMinimum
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
	// Compatibility is precomputed once: two categories may only cross when their
	// cell has enough answers, and enough familiar ones for the difficulty.
	floor := familiarFloor(difficulty)
	compatible := map[[2]int64]bool{}
	for i, a := range c.Categories {
		for _, b := range c.Categories[i+1:] {
			if a.GroupKey == b.GroupKey {
				continue
			}
			cell := Intersection(c.Candidates[a.ID], c.Candidates[b.ID])
			known := len(cell)
			if c.Familiar != nil {
				known = intersectionCount(cell, c.Familiar)
			}
			if len(cell) >= c.Rules.MinimumCandidates && known >= floor {
				compatible[[2]int64{a.ID, b.ID}] = true
				compatible[[2]int64{b.ID, a.ID}] = true
			}
		}
	}
	for attempt := 0; attempt < attempts; attempt++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		used := map[string]bool{}
		pick := func(accepts func(models.Category) bool) []models.Category {
			picked := make([]models.Category, 0, models.BoardSize)
			for _, i := range random.Perm(len(c.Categories)) {
				category := c.Categories[i]
				if used[category.GroupKey] || !accepts(category) {
					continue
				}
				used[category.GroupKey] = true
				if picked = append(picked, category); len(picked) == models.BoardSize {
					break
				}
			}
			return picked
		}
		rows := pick(func(models.Category) bool { return true })
		columns := pick(func(column models.Category) bool {
			for _, row := range rows {
				if !compatible[[2]int64{row.ID, column.ID}] {
					return false
				}
			}
			return true
		})
		if len(columns) != models.BoardSize {
			continue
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
