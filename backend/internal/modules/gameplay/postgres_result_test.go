package gameplay

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizePlayerNameRejectsAbuseAndNormalizesWhitespace(t *testing.T) {
	got, err := normalizePlayerName("  Lucas   Silva  ")
	if err != nil || got != "Lucas Silva" {
		t.Fatalf("esperava 'Lucas Silva', recebeu %q (%v)", got, err)
	}
	got, err = normalizePlayerName("João Café")
	if err != nil || got != "João Café" {
		t.Fatalf("acentos normais deveriam ser aceitos: %q (%v)", got, err)
	}

	invalid := []string{
		"",
		"   ",
		strings.Repeat("a", 41),
		"Lucas\nAdmin",
		"Lucas\u200BSilva",     // zero-width space (Cf)
		"\u3164",              // Hangul filler
		"\u2800",              // Braille blank
		"A\u0301\u0302\u0303", // excessive combining marks (Zalgo)
		"\u0301",              // combining mark with no visible character
	}
	for _, candidate := range invalid {
		if _, err := normalizePlayerName(candidate); !errors.Is(err, ErrInvalidPlayerName) {
			t.Fatalf("nome inválido %q deveria retornar ErrInvalidPlayerName, recebeu %v", candidate, err)
		}
	}
}
