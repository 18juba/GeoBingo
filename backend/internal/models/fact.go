package models

// EntityFact is a public educational fact shown only after a correct guess
// (in practice mode) or after a session finishes.
type EntityFact struct {
	ID          int64    `json:"id"`
	EntityID    string   `json:"entity_id"`
	Category    string   `json:"category"`
	FactText    string   `json:"fact_text"`
	Source      string   `json:"source"`
	SpoilerTags []string `json:"spoiler_tags,omitempty"`
}

// SessionFactsResponse groups approved facts by entity ID for a validated session.
type SessionFactsResponse struct {
	Theme  string                  `json:"theme"`
	Locale string                  `json:"locale"`
	Facts  map[string][]EntityFact `json:"facts"`
}
