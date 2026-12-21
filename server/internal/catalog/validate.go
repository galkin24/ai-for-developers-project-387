package catalog

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
)

const (
	nameMaxLen        = 100
	descriptionMaxLen = 500
)

// durations — допустимые длительности Типа встречи в минутах.
var durations = []int32{15, 30, 45, 60, 90, 120}

// Тексты ошибок Типа встречи. Поля в ошибках названы как в JSON контракта.
const (
	msgFieldsInvalid   = "Проверьте поля типа встречи"
	msgSlugInvalid     = "Только латинские буквы a-z, цифры и одиночные дефисы между ними, от 3 до 64 символов"
	msgSlugTaken       = "Слаг уже занят другим типом встречи"
	msgDurationInvalid = "Длительность — 15, 30, 45, 60, 90 или 120 минут"
	msgNotFound        = "Тип встречи не найден"
)

var (
	msgNameInvalid        = fmt.Sprintf("Название — от 1 до %d символов", nameMaxLen)
	msgDescriptionInvalid = fmt.Sprintf("Описание — не длиннее %d символов", descriptionMaxLen)
)

// NotFoundError — 404 not_found «Тип встречи не найден» для API Каталога и Бронирования.
func NotFoundError() error {
	return apierr.NotFound(msgNotFound)
}

// checkSlug, checkName и checkDescription — правила полей Типа встречи, общие для создания и правки.
// Каждая возвращает nil, если поле в порядке.
func checkSlug(slug string) *apierr.FieldError {
	if ValidateSlug(slug) != nil {
		return &apierr.FieldError{Field: "slug", Message: msgSlugInvalid}
	}
	return nil
}

func checkName(name string) *apierr.FieldError {
	if n := utf8.RuneCountInString(name); n < 1 || n > nameMaxLen {
		return &apierr.FieldError{Field: "name", Message: msgNameInvalid}
	}
	return nil
}

func checkDescription(description string) *apierr.FieldError {
	if utf8.RuneCountInString(description) > descriptionMaxLen {
		return &apierr.FieldError{Field: "description", Message: msgDescriptionInvalid}
	}
	return nil
}

func checkDuration(minutes int32) *apierr.FieldError {
	if !slices.Contains(durations, minutes) {
		return &apierr.FieldError{Field: "durationMinutes", Message: msgDurationInvalid}
	}
	return nil
}

// validationError собирает нарушения полей в 400 validation_failed; nil, если нарушений нет.
func validationError(checks ...*apierr.FieldError) error {
	var fields []apierr.FieldError
	for _, f := range checks {
		if f != nil {
			fields = append(fields, *f)
		}
	}
	if len(fields) == 0 {
		return nil
	}
	return apierr.New(apierr.ValidationFailed, msgFieldsInvalid, fields...)
}

// normalizeName обрезает пробелы по краям названия: так оно проверяется и хранится.
func normalizeName(name string) string {
	return strings.TrimSpace(name)
}
