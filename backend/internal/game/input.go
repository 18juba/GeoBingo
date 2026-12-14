// Package game contains shared request values and the game calendar.
package game

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidTheme = errors.New("tema inválido")
var ErrInvalidDate = errors.New("data deve estar no formato AAAA-MM-DD")
var ErrInvalidCell = errors.New("linha e coluna devem estar entre 0 e 2")
var ErrInvalidMatrix = errors.New("a matriz enviada deve ser exatamente 3x3")

func ParseTheme(value string) (string, error) {
	mode := strings.ToLower(strings.TrimSpace(value))
	if mode == "" {
		return "", ErrInvalidTheme
	}
	for _, character := range mode {
		if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '-' && character != '_' {
			return "", ErrInvalidTheme
		}
	}
	return mode, nil
}

func ParseDate(value string) (time.Time, error) {
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return date, nil
}

func DateOnly(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

type Clock interface{ Today() time.Time }
type Calendar struct{ location *time.Location }

func NewClock(location *time.Location) *Calendar {
	if location == nil {
		location = time.UTC
	}
	return &Calendar{location: location}
}
func (c *Calendar) Today() time.Time { return DateOnly(time.Now().In(c.location)) }
