package engine

import (
	"GeoBingo/internal/models"
	"errors"
	"sort"
)

// ValidateSnapshot checks persisted shape and references without re-evaluating
// historical facts against today's catalog.
func ValidateSnapshot(s *models.BoardSnapshot) error {
	if s == nil || s.SchemaVersion != 1 || s.Theme == "" || s.DatasetVersion == "" || s.Rules.Size != 3 || s.Rules.MinimumCandidates < 2 || len(s.Rows) != 3 || len(s.Columns) != 3 || len(s.Cells) != 9 {
		return errors.New("snapshot incompleto ou versão incompatível")
	}
	ordered := func(ids []string) bool {
		if !sort.StringsAreSorted(ids) {
			return false
		}
		for i, id := range ids {
			if id == "" || (i > 0 && ids[i-1] == id) {
				return false
			}
		}
		return true
	}
	if !ordered(s.EntityIDs) {
		return errors.New("entidades do snapshot fora de ordem ou duplicadas")
	}
	seen := map[int64]bool{}
	for _, axis := range [][]models.FrozenCategory{s.Rows, s.Columns} {
		for _, c := range axis {
			if c.ID <= 0 || c.GameMode != s.Theme || seen[c.ID] {
				return errors.New("categorias do snapshot inválidas")
			}
			seen[c.ID] = true
		}
	}
	for _, cell := range s.Cells {
		if !ordered(cell) {
			return errors.New("candidatos do snapshot fora de ordem ou duplicados")
		}
		for _, id := range cell {
			if !contains(s.EntityIDs, id) {
				return errors.New("candidato fora das entidades do snapshot")
			}
		}
	}
	return nil
}
