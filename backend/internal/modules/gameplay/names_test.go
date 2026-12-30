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
		"Lucas\u200BSilva",    // zero-width space (Cf)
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

func TestOffensiveNamesAreRejectedInEveryDisguise(t *testing.T) {
	for _, name := range []string{
		"puta", "PUTA", "Puuuta", "p.u.t.a", "p u t a", "put4", "puta7", "filho da puta", "Seu Viado",
		"caralho", "c4r4lho", "Vai se foder", "f u c k", "fuuuck you", "Big Nigger", "h1tler", "Cuzão", "coño",
	} {
		if _, err := normalizePlayerName(name); !errors.Is(err, ErrOffensiveName) {
			t.Errorf("%q deveria ser recusado, recebeu %v", name, err)
		}
	}
	if _, err := normalizeLeagueName("Liga dos Putos"); !errors.Is(err, ErrOffensiveName) {
		t.Errorf("nome de liga ofensivo aceito: %v", err)
	}
}

func TestInnocentNamesSurviveTheFilter(t *testing.T) {
	for _, name := range []string{
		"Niger", "Nigéria", "Nigeria 10", "Cuba", "Curaçao", "Curitiba", "Kike", "Enviado Especial", "Disputa",
		"Cono Sur", "Merdeka", "Scunthorpe", "Hancock", "Essex", "Vergara", "Corno de África", "Montenegro",
		"Shiitake", "Ana C. U. Lopes Neto", "Mongol", "Rússia", "João 77", "Pau Brasil", "Dick Grayson", "Assunção",
	} {
		if _, err := normalizePlayerName(name); err != nil {
			t.Errorf("%q deveria ser aceito, recebeu %v", name, err)
		}
	}
}
