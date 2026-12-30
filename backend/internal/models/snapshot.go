package models

// FrozenCategory includes private rules only in database snapshots.
type FrozenCategory struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Label     string `json:"label"`
	GroupKey  string `json:"group_key"`
	RuleType  string `json:"rule_type"`
	RuleValue string `json:"rule_value"`
	GameMode  string `json:"game_mode"`
}

func FreezeCategory(c Category) FrozenCategory {
	return FrozenCategory{c.ID, c.Slug, c.Label, c.GroupKey, c.RuleType, c.RuleValue, c.GameMode}
}
func (c FrozenCategory) Public() Category {
	return Category{c.ID, c.Slug, c.Label, c.GroupKey, c.RuleType, c.RuleValue, c.GameMode}
}

type BoardRules struct {
	Size              int    `json:"size"`
	UniqueAnswers     bool   `json:"unique_answers"`
	MinimumCandidates int    `json:"minimum_candidates"`
	EligibleEntities  string `json:"eligible_entities"`
}
type BoardStatistics struct {
	Minimum          int     `json:"minimum"`
	MinimumFamiliar  int     `json:"minimum_familiar"`
	Maximum          int     `json:"maximum"`
	Average          float64 `json:"average"`
	UniqueCandidates int     `json:"unique_candidates"`
	Concentration    float64 `json:"concentration"`
	Difficulty       string  `json:"difficulty"`
}
type BoardSnapshot struct {
	SchemaVersion  int              `json:"schema_version"`
	DatasetVersion string           `json:"dataset_version"`
	Theme          string           `json:"theme"`
	Rows           []FrozenCategory `json:"rows"`
	Columns        []FrozenCategory `json:"columns"`
	Cells          [][]string       `json:"cells"`
	EntityIDs      []string         `json:"entity_ids"`
	Rules          BoardRules       `json:"rules"`
	Statistics     BoardStatistics  `json:"statistics"`
}

func (b *DailyBoard) ApplySnapshot() {
	if b.Snapshot == nil {
		return
	}
	b.Theme = b.Snapshot.Theme
	b.DatasetVersion = b.Snapshot.DatasetVersion
	b.Rules = b.Snapshot.Rules
	b.Difficulty = b.Snapshot.Statistics.Difficulty
	b.RowCategories = make([]Category, len(b.Snapshot.Rows))
	b.ColumnCategories = make([]Category, len(b.Snapshot.Columns))
	for i, c := range b.Snapshot.Rows {
		b.RowCategories[i] = c.Public()
	}
	for i, c := range b.Snapshot.Columns {
		b.ColumnCategories[i] = c.Public()
	}
}
