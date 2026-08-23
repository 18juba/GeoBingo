package service

import "testing"

func TestHasDistinctCountryAssignment(t *testing.T) {
	tests := []struct {
		name  string
		cells [][]string
		want  bool
	}{
		{
			name:  "finds assignment even when first choice conflicts",
			cells: [][]string{{"BRA", "ARG"}, {"BRA"}, {"CHL"}},
			want:  true,
		},
		{
			name:  "rejects board requiring country reuse",
			cells: [][]string{{"BRA"}, {"BRA"}},
			want:  false,
		},
		{
			name:  "accepts empty board",
			cells: [][]string{},
			want:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasDistinctCountryAssignment(test.cells); got != test.want {
				t.Fatalf("hasDistinctCountryAssignment() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestParseDateIsStrict(t *testing.T) {
	if _, err := parseDate("2026-08-24"); err != nil {
		t.Fatalf("valid date returned error: %v", err)
	}
	if _, err := parseDate("24/08/2026"); err == nil {
		t.Fatal("invalid date was accepted")
	}
}
