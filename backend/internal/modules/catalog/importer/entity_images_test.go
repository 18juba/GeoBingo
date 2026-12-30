package importer

import "testing"

func TestCountryFlagThumbnailURL(t *testing.T) {
	for _, test := range []struct{ png, svg, want string }{
		{"https://flags.restcountries.com/v5/w640/br.png", "", "https://flags.restcountries.com/v5/w160/br.png"},
		{"", "https://flags.restcountries.com/v5/svg/np.svg", "https://flags.restcountries.com/v5/w160/np.png"},
		{"https://flagcdn.com/w320/mx.png", "", "https://flags.restcountries.com/v5/w160/mx.png"},
		{"", "https://flagcdn.com/xk.svg", "https://flags.restcountries.com/v5/w160/xk.png"},
		{"https://example.org/flag.png", "https://flags.restcountries.com/v5/svg/br.svg", "https://flags.restcountries.com/v5/w160/br.png"},
		{"https://flags.restcountries.com/v5/w640/gb-eng.png", "", "https://flags.restcountries.com/v5/w160/gb-eng.png"},
		{"", "https://flags.restcountries.com/v5/svg/gb-wls.svg", "https://flags.restcountries.com/v5/w160/gb-wls.png"},
		{"https://flags.restcountries.com/v5/w640/northern-cyprus.png", "", "https://flags.restcountries.com/v5/w160/northern-cyprus.png"},
		{"https://flags.restcountries.com/v5/w640/abkhazia.png", "", "https://flags.restcountries.com/v5/w160/abkhazia.png"},
	} {
		got := countryFlagImageURL(test.png, test.svg)
		if got == nil || *got != test.want {
			t.Fatalf("%q %q: got %v, want %s", test.png, test.svg, got, test.want)
		}
	}
	for _, source := range []string{"", "https://example.org/br.svg", "https://flags.restcountries.com.evil/v5/svg/br.svg", "https://flags.restcountries.com/v5/svg/bra.svg"} {
		if got := countryFlagImageURL(source, source); got != nil {
			t.Fatal("invented a flag URL", source, *got)
		}
	}
}
