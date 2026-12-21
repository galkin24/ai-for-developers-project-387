package catalog

import (
	"errors"
	"regexp"
)

const (
	slugMinLen = 3
	slugMaxLen = 64
)

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

	// ErrInvalidSlug означает, что Слаг не подходит под формат публичной ссылки.
	ErrInvalidSlug = errors.New("слаг: только a-z, 0-9 и одиночные дефисы между ними, длина 3–64")
	// ErrDuplicateSlug означает, что Слаг уже занят другим Типом встречи.
	ErrDuplicateSlug = errors.New("слаг уже занят другим типом встречи")
)

// ValidateSlug проверяет формат Слага Типа встречи (см. docs/adr/0001-slug-public-uuid-internal.md).
func ValidateSlug(slug string) error {
	if len(slug) < slugMinLen || len(slug) > slugMaxLen || !slugPattern.MatchString(slug) {
		return ErrInvalidSlug
	}
	return nil
}
