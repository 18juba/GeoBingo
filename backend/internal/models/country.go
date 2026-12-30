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
	Latitude       float64
	Longitude      float64
	IsLandlocked   bool
	IsIndependent  bool
	IsUNMember     bool
	DrivingSide    string
	GovernmentType string
	FlagEmoji      string
	FlagSVG        string
	DominantColor  string
	ProminentColor string
	FlagFeatures   []string
	Borders        []string
	Languages      []string
	Currencies     []string
	Timezones      []string
	TLDs           []string
	CallingCodes   []string
	Memberships    []string
}
