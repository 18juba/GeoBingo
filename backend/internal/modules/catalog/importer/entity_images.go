package importer

import (
	"regexp"
	"strings"
)

// Recognize only the documented flag asset paths; custom images are stored
// directly in image_url, never inferred from a country code or a third-party URL.
var countryFlagAsset = regexp.MustCompile(`^https://(?:flags\.restcountries\.com/v5/(?:w[0-9]+/|svg/)([a-z]{2}(?:-[a-z]{3})?|[a-z]{4,24}(?:-[a-z]{2,24})*)|flagcdn\.com/(?:w[0-9]+/)?([a-z]{2}))\.(?:png|svg)$`)

func countryFlagImageURL(pngURL, svgURL string) *string {
	for _, source := range []string{pngURL, svgURL} {
		if match := countryFlagAsset.FindStringSubmatch(strings.TrimSpace(source)); match != nil {
			slug := match[1]
			if slug == "" {
				slug = match[2]
			}
			image := "https://flags.restcountries.com/v5/w160/" + slug + ".png"
			return &image
		}
	}
	return nil
}
