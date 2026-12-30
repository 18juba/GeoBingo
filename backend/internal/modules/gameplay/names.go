package gameplay

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxPlayerNameRunes = 40
	minLeagueNameRunes = 2
	maxLeagueNameRunes = 60
)

var (
	ErrInvalidPlayerName = errors.New("nome deve ter entre 1 e 40 caracteres e não conter caracteres de controle")
	ErrInvalidLeagueName = errors.New("nome da liga deve ter entre 2 e 60 caracteres e não conter caracteres de controle")
	ErrOffensiveName     = errors.New("escolha outro nome")
)

func normalizePlayerName(value string) (string, error) {
	return normalizeName(value, 1, maxPlayerNameRunes, ErrInvalidPlayerName)
}

func normalizeLeagueName(value string) (string, error) {
	return normalizeName(value, minLeagueNameRunes, maxLeagueNameRunes, ErrInvalidLeagueName)
}

func isDisallowedNameRune(r rune) bool {
	if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
		return true
	}
	switch r {
	case '\u2800', '\u3164', '\uFFA0', '\u115F', '\u1160', '\u180E':
		return true
	}
	return false
}

func normalizeName(value string, minimum, maximum int, invalid error) (string, error) {
	if !utf8.ValidString(value) {
		return "", invalid
	}
	combiningRun := 0
	hasVisible := false
	for _, r := range value {
		if isDisallowedNameRune(r) {
			return "", invalid
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			combiningRun++
			if combiningRun > 2 {
				return "", invalid
			}
			continue
		}
		combiningRun = 0
		if !unicode.IsSpace(r) {
			hasVisible = true
		}
	}
	name := strings.Join(strings.Fields(value), " ")
	if runes := utf8.RuneCountInString(name); !hasVisible || runes < minimum || runes > maximum {
		return "", invalid
	}
	if isOffensive(name) {
		return "", ErrOffensiveName
	}
	return name, nil
}

// Whole words only: each of these also hides inside innocent names, such as
// "disputa", "Enviado", "Cuba", "Merdeka", "Scunthorpe" or "Hancock".
var offensiveWords = wordPattern(`^(?:`, `)$`,
	"arrombada", "arrombado", "bicha", "bosta", "cock", "culo", "cum", "cunt", "cu", "coño",
	"fag", "fdp", "foda", "kys", "mamada", "merda", "nazi", "paki", "penis", "pqp", "porn", "porra",
	"puta", "putas", "putaria", "putinha", "puto", "putos", "rape", "retard", "shit", "slut", "spic",
	"tits", "tranny", "twat", "vadia", "verga", "viado", "viados", "wank", "wanker", "vsf", "vtnc",
)

// Long or unmistakable enough to reject anywhere in a word.
var offensiveFragments = wordPattern(`(?:`, `)`,
	"asshole", "bitch", "boceta", "boquete", "buceta", "cabron", "caralho", "cuzao", "cuzinho", "dildo",
	"estupr", "faggot", "filhadaputa", "filhodaputa", "fodase", "foder", "fodid", "fuck", "hijodeputa",
	"hitler", "maricon", "mierda", "nazist", "nigga", "nigger", "pedofil", "pendejo", "piroca",
	"porno", "punheta", "pussy", "rapist", "retardad", "vagabunda", "viadinho", "whore", "xereca", "xoxota",
)

// wordPattern also accepts stretched letters, so "puuuta" matches "puta" while
// "Niger" never matches a word spelled with a double "g".
func wordPattern(prefix, suffix string, words ...string) *regexp.Regexp {
	patterns := make([]string, len(words))
	for i, word := range words {
		var pattern strings.Builder
		letters := []rune(word)
		for start := 0; start < len(letters); {
			end := start
			for end < len(letters) && letters[end] == letters[start] {
				end++
			}
			pattern.WriteString(strings.Repeat(string(letters[start]), end-start) + "+")
			start = end
		}
		patterns[i] = pattern.String()
	}
	return regexp.MustCompile(prefix + strings.Join(patterns, "|") + suffix)
}

func isOffensive(name string) bool {
	for _, word := range nameWords(name) {
		// "puta7" ends in a loose digit; "put4" uses it as a letter.
		for _, candidate := range []string{word, strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) })} {
			plain := strings.Map(plainLetter, candidate)
			if offensiveWords.MatchString(plain) || offensiveFragments.MatchString(plain) {
				return true
			}
		}
	}
	return false
}

// nameWords splits a name, joining spelled-out letters such as "p.u.t.a". Two
// letters are left alone because they are usually initials.
func nameWords(name string) []string {
	fields := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) && !strings.ContainsRune("@$!", r)
	})
	words := make([]string, 0, len(fields)+1)
	var spelled []rune
	flush := func() {
		if len(spelled) > 2 {
			words = append(words, string(spelled))
		}
		spelled = nil
	}
	for _, field := range fields {
		if letters := []rune(field); len(letters) == 1 {
			spelled = append(spelled, letters[0])
			continue
		}
		flush()
		words = append(words, field)
	}
	flush()
	return words
}

// plainLetter undoes accents and digits used as letters. "ñ" stays, since "cono"
// and "coño" are different words.
func plainLetter(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä', 'å', '4', '@':
		return 'a'
	case 'é', 'è', 'ê', 'ë', '3':
		return 'e'
	case 'í', 'ì', 'î', 'ï', '1', '!':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö', '0':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	case '5', '$':
		return 's'
	case '7':
		return 't'
	case '8':
		return 'b'
	}
	if unicode.Is(unicode.Mn, r) {
		return -1
	}
	return r
}
