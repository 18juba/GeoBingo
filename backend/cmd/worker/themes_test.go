package main

import (
	"reflect"
	"testing"
)

func TestParseGameThemes(t *testing.T) {
	want := []string{"geography", "football_brasileirao", "football_conmebol"}
	for _, value := range []string{"", "geography,football_brasileirao,football_conmebol", " Geography , FOOTBALL_BRASILEIRAO, FOOTBALL_CONMEBOL,geography "} {
		themes, err := parseGameThemes(value)
		if err != nil || !reflect.DeepEqual(themes, want) {
			t.Fatal(themes, err)
		}
	}
	for _, value := range []string{"football", "football_conmebol,", "geography,typo"} {
		if _, err := parseGameThemes(value); err == nil {
			t.Fatal(value)
		}
	}
}
