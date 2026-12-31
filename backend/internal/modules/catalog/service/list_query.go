package service

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/entity"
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
	return normalizeBoundedText("q", raw, maxSearchRunes)
}

// normalizeBrand serves both the public filter and admin writes. Case is kept
// because the database folds it for matching.
func normalizeBrand(raw string) (string, error) {
	return normalizeBoundedText("brand", raw, entity.MaxBrandRunes)
}

func normalizeBoundedText(name, raw string, maxRunes int) (string, error) {
	value, err := normalizeTextFilter(name, raw)
	if err != nil {
		return "", err
	}
	if utf8.RuneCountInString(value) > maxRunes {
		return "", apperrors.Validation(fmt.Sprintf("%s must be at most %d characters", name, maxRunes))
	}
	return value, nil
}
