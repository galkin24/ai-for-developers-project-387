package booking

import (
	"errors"
	"slices"
	"time"
	"uuid"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
)

// PersonalTime — Личное время: интервал [Start, End), который Владелец закрыл для записи Гостей.
type PersonalTime struct {
	ID    string
	Start time.Time
	End   time.Time
}

var (
	// ErrPersonalTimeConflict — интервал пересекается с Записью или другим Личным временем.
	ErrPersonalTimeConflict = errors.New("интервал пересекается с Записью или другим Личным временем")
	// ErrPersonalTimeNotFound — Личного времени с таким UUID нет.
	ErrPersonalTimeNotFound = errors.New("личное время не найдено")
)

// PersonalTimeInvalidError — нарушение правил интервала Личного времени; поля названы как в JSON контракта.
type PersonalTimeInvalidError struct {
	Fields []apierr.FieldError
}

func (e *PersonalTimeInvalidError) Error() string {
	return "некорректное Личное время"
}

// Тексты ошибок Личного времени.
const (
	msgPersonalTimeFieldsInvalid = "Проверьте поля Личного времени"
	msgPersonalTimeStartInvalid  = "Начало должно быть моментом в формате RFC 3339"
	msgPersonalTimeEndInvalid    = "Конец должен быть моментом в формате RFC 3339"
	msgPersonalTimeOrder         = "Конец должен быть позже начала"
	msgPersonalTimeTooShort      = "Минимальная длительность Личного времени — 30 минут"
	msgPersonalTimeSameDay       = "Начало и конец должны быть в одном дне"
	msgPersonalTimeOutsideWindow = "Дата должна входить в ближайшие 14 дней"
	msgPersonalTimeWeekend       = "Личное время можно ставить только в рабочий день (Пн–Пт)"
	msgPersonalTimePast          = "Начало должно быть позже текущего времени"
	msgPersonalTimeConflict      = "Это время пересекается с существующей Записью или другим Личным временем"
	msgPersonalTimeNotFound      = "Личное время не найдено"
)

// validatePersonalTime проверяет правила Личного времени относительного момента now.
// nil в start или end означает, что момент не разобрался как RFC 3339: для такого поля
// форматная ошибка уже в fields, а зависящие от него правила интервала не проверяются.
// Возвращает не больше одной ошибки на поле start и end; все нарушения — сразу.
func validatePersonalTime(now time.Time, start, end *time.Time, hours WorkingHours) []apierr.FieldError {
	var fields []apierr.FieldError
	set := func(field, message string) {
		if slices.ContainsFunc(fields, func(f apierr.FieldError) bool { return f.Field == field }) {
			return
		}
		fields = append(fields, apierr.FieldError{Field: field, Message: message})
	}

	nowMsk := now.In(Moscow)
	today := nowMsk.Format(time.DateOnly)
	lastDay := nowMsk.AddDate(0, 0, windowDays-1).Format(time.DateOnly)

	if start != nil && end != nil {
		if !start.Before(*end) {
			set("end", msgPersonalTimeOrder)
		} else if end.Sub(*start) < startStep {
			set("end", msgPersonalTimeTooShort)
		}
	}

	startGridMsg := "Начало должно быть на сетке 30 минут с " + FormatClock(hours.Start) + " до " + FormatClock(hours.End)
	endGridMsg := "Конец должен быть на сетке 30 минут с " + FormatClock(hours.Start) + " до " + FormatClock(hours.End)

	var s, e time.Time
	if start != nil {
		s = start.In(Moscow)
		if !onGrid(s, hours) {
			set("start", startGridMsg)
		}
	}
	if end != nil {
		e = end.In(Moscow)
		if !onGrid(e, hours) {
			set("end", endGridMsg)
		}
	}
	if start != nil && end != nil && s.Format(time.DateOnly) != e.Format(time.DateOnly) {
		set("end", msgPersonalTimeSameDay)
	}
	if start != nil {
		if d := s.Format(time.DateOnly); d < today || d > lastDay {
			set("start", msgPersonalTimeOutsideWindow)
		}
	}
	if end != nil {
		if d := e.Format(time.DateOnly); d < today || d > lastDay {
			set("end", msgPersonalTimeOutsideWindow)
		}
	}
	if start != nil {
		if weekday := s.Weekday(); weekday == time.Saturday || weekday == time.Sunday {
			set("start", msgPersonalTimeWeekend)
		}
	}
	if end != nil {
		if weekday := e.Weekday(); weekday == time.Saturday || weekday == time.Sunday {
			set("end", msgPersonalTimeWeekend)
		}
	}
	if start != nil && !start.After(now) {
		set("start", msgPersonalTimePast)
	}
	return fields
}

// onGrid — момент лежит на 30-минутной сетке внутри Рабочих часов включительно.
func onGrid(t time.Time, hours WorkingHours) bool {
	if t.Second() != 0 || t.Nanosecond() != 0 || t.Minute()%30 != 0 {
		return false
	}
	minutes := t.Hour()*60 + t.Minute()
	start := int(hours.Start / time.Minute)
	end := int(hours.End / time.Minute)
	return minutes >= start && minutes <= end
}

// CreatePersonalTime проверяет и сохраняет Личное время. Валидация, проверка пересечений
// с Записями и другим Личным временем и вставка идут под одной блокировкой: из одновременных
// Записи и Личного времени на пересекающееся время проходит ровно один.
func (s *Store) CreatePersonalTime(start, end time.Time) (PersonalTime, error) {
	return s.createPersonalTime(&start, &end, nil)
}

// createPersonalTime — общий путь создания: start и end равны nil для полей, которые не
// разобрались как RFC 3339, а их форматные ошибки передаются в formatFields и возвращаются
// вместе с нарушениями правил второго поля.
func (s *Store) createPersonalTime(
	start, end *time.Time, formatFields []apierr.FieldError,
) (PersonalTime, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fields := slices.Clone(formatFields)
	fields = append(fields, validatePersonalTime(s.clock.Now(), start, end, s.workingHours)...)
	if len(fields) > 0 {
		return PersonalTime{}, &PersonalTimeInvalidError{Fields: fields}
	}
	if overlapsBookings(*start, *end, s.bookings) || overlapsPersonalTimes(*start, *end, s.personalTimes) {
		return PersonalTime{}, ErrPersonalTimeConflict
	}

	pt := PersonalTime{
		ID:    uuid.NewV4().String(),
		Start: start.In(Moscow),
		End:   end.In(Moscow),
	}
	s.personalTimes = append(s.personalTimes, pt)
	return pt, nil
}

// ListPersonalTime возвращает всё Личное время по началу по возрастанию.
func (s *Store) ListPersonalTime() []PersonalTime {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := slices.Clone(s.personalTimes)
	slices.SortFunc(list, func(a, b PersonalTime) int { return a.Start.Compare(b.Start) })
	return list
}

// DeletePersonalTime удаляет Личное время по UUID; его Слоты сразу освобождаются.
func (s *Store) DeletePersonalTime(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := slices.IndexFunc(s.personalTimes, func(p PersonalTime) bool { return p.ID == id })
	if i < 0 {
		return ErrPersonalTimeNotFound
	}
	s.personalTimes = slices.Delete(s.personalTimes, i, i+1)
	return nil
}
