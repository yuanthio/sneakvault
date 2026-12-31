package service

import (
	"fmt"
	"strings"
	"unicode/utf8"

	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

const maxSearchRunes = 100

// isStorableText reports whether PostgreSQL accepts value as text.
func isStorableText(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}

func normalizeTextFilter(name, raw string) (string, error) {
	if !isStorableText(raw) {
		return "", apperrors.Validation(name + " contains invalid characters")
	}
	return strings.TrimSpace(raw), nil
}

func normalizeSearch(raw string) (string, error) {
	search, err := normalizeTextFilter("q", raw)
	if err != nil {
		return "", err
	}
	if utf8.RuneCountInString(search) > maxSearchRunes {
		return "", apperrors.Validation(fmt.Sprintf("q must be at most %d characters", maxSearchRunes))
	}
	return search, nil
}
