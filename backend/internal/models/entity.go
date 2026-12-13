package models

// Entity is a public answer option, never a list of solutions for any cell.
type Entity struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Aliases  []string `json:"aliases"`
	ImageURL *string  `json:"image_url"`
}
