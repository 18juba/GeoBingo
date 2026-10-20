package main

import (
	"reflect"
	"testing"
)

func TestParseGameThemes(t *testing.T) {
	for _, value := range []string{"", "geography,football", " Geography , FOOTBALL,geography "} {
		themes, err := parseGameThemes(value)
		if err != nil || !reflect.DeepEqual(themes, []string{"geography", "football"}) {
			t.Fatal(themes, err)
		}
	}
	for _, value := range []string{"football,", "geography,typo"} {
		if _, err := parseGameThemes(value); err == nil {
			t.Fatal(value)
		}
	}
}
