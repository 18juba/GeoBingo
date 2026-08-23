package models

type Country struct {
	ID             string
	Name           string
	OfficialName   string
	Continent      string
	Region         string
	Subregion      string
	Capital        string
	Population     int64
	AreaKm2        float64
	IsLandlocked   bool
	GovernmentType string
	FlagEmoji      string
	Borders        []string
	Languages      []string
	Currencies     []string
}
