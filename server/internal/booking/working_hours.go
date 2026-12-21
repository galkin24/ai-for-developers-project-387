package booking

import (
	"errors"
	"fmt"
	"time"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
)

// Ограничения Рабочих часов (спецификация #25).
const (
	minWorkStartMinutes = 7 * 60
	maxWorkEndMinutes   = 23 * 60
	minWorkDuration     = 4 * time.Hour
	workingHoursStep    = 30 * time.Minute
	defaultWorkStart    = 9 * time.Hour
	defaultWorkEnd      = 18 * time.Hour
)

// WorkingHours — один непрерывный интервал Рабочих часов Пн–Пт по Москве.
type WorkingHours struct {
	// Start — начало рабочего дня: смещение от полуночи.
	Start time.Duration
	// End — конец рабочего дня: смещение от полуночи.
	End time.Duration
}

// DefaultWorkingHours — начальные Рабочие часы: 09:00–18:00.
func DefaultWorkingHours() WorkingHours {
	return WorkingHours{Start: defaultWorkStart, End: defaultWorkEnd}
}

// WorkingHoursInvalidError — нарушение правил Рабочих часов; поля названы как в JSON контракта.
type WorkingHoursInvalidError struct {
	Fields []apierr.FieldError
}

func (e *WorkingHoursInvalidError) Error() string {
	return "некорректные Рабочие часы"
}

// Тексты ошибок Рабочих часов.
const (
	msgWorkingHoursFieldsInvalid = "Проверьте поля Рабочих часов"
	msgWorkingHoursStartFormat   = "Начало должно быть в формате HH:MM"
	msgWorkingHoursEndFormat     = "Конец должен быть в формате HH:MM"
	msgWorkingHoursStartGrid     = "Начало должно быть на сетке 30 минут"
	msgWorkingHoursEndGrid       = "Конец должен быть на сетке 30 минут"
	msgWorkingHoursStartBound    = "Начало должно быть не раньше 07:00"
	msgWorkingHoursEndBound      = "Конец должен быть не позже 23:00"
	msgWorkingHoursOrder         = "Конец должен быть позже начала"
	msgWorkingHoursTooShort      = "Рабочие часы должны длиться не меньше 4 часов"
)

// parseWorkingHours проверяет строки HH:MM и возвращает Рабочие часы.
// Все нарушения возвращаются сразу, не больше одной ошибки на поле.
func parseWorkingHours(start, end string) (WorkingHours, []apierr.FieldError) {
	var fields []apierr.FieldError
	set := func(field, message string) {
		for _, f := range fields {
			if f.Field == field {
				return
			}
		}
		fields = append(fields, apierr.FieldError{Field: field, Message: message})
	}

	startMin, startOK := parseClock(start)
	if !startOK {
		set("start", msgWorkingHoursStartFormat)
	}
	endMin, endOK := parseClock(end)
	if !endOK {
		set("end", msgWorkingHoursEndFormat)
	}

	if startOK && endOK {
		s := time.Duration(startMin) * time.Minute
		e := time.Duration(endMin) * time.Minute
		switch {
		case e <= s:
			set("end", msgWorkingHoursOrder)
		case e-s < minWorkDuration:
			set("end", msgWorkingHoursTooShort)
		}
	}

	if startOK {
		s := time.Duration(startMin) * time.Minute
		if startMin < minWorkStartMinutes {
			set("start", msgWorkingHoursStartBound)
		} else if s%workingHoursStep != 0 {
			set("start", msgWorkingHoursStartGrid)
		}
	}
	if endOK {
		e := time.Duration(endMin) * time.Minute
		if endMin > maxWorkEndMinutes {
			set("end", msgWorkingHoursEndBound)
		} else if e%workingHoursStep != 0 {
			set("end", msgWorkingHoursEndGrid)
		}
	}

	if len(fields) > 0 {
		return WorkingHours{}, fields
	}
	return WorkingHours{
		Start: time.Duration(startMin) * time.Minute,
		End:   time.Duration(endMin) * time.Minute,
	}, nil
}

// parseClock разбирает строгое HH:MM в 24-часовом формате в минуты от полуночи.
func parseClock(value string) (int, bool) {
	if len(value) != 5 || value[2] != ':' {
		return 0, false
	}
	hour, ok := parseTwoDigits(value[0:2])
	if !ok || hour > 23 {
		return 0, false
	}
	minute, ok := parseTwoDigits(value[3:5])
	if !ok || minute > 59 {
		return 0, false
	}
	return hour*60 + minute, true
}

func parseTwoDigits(s string) (int, bool) {
	if s[0] < '0' || s[0] > '9' || s[1] < '0' || s[1] > '9' {
		return 0, false
	}
	return int(s[0]-'0')*10 + int(s[1]-'0'), true
}

// FormatClock — время суток HH:MM для смещения от полуночи.
func FormatClock(d time.Duration) string {
	minutes := int(d / time.Minute)
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

func workingHoursToProto(h WorkingHours) *calendarv1.WorkingHours {
	return &calendarv1.WorkingHours{Start: FormatClock(h.Start), End: FormatClock(h.End)}
}

// GetWorkingHours возвращает текущие Рабочие часы.
func (s *Store) GetWorkingHours() WorkingHours {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.workingHours
}

// UpdateWorkingHours проверяет и заменяет Рабочие часы; существующие Записи и Личное время не меняются.
func (s *Store) UpdateWorkingHours(start, end string) (WorkingHours, error) {
	hours, fields := parseWorkingHours(start, end)
	if len(fields) > 0 {
		return WorkingHours{}, &WorkingHoursInvalidError{Fields: fields}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workingHours = hours
	return hours, nil
}

func workingHoursError(err error) error {
	var invalid *WorkingHoursInvalidError
	if errors.As(err, &invalid) {
		return apierr.New(apierr.ValidationFailed, msgWorkingHoursFieldsInvalid, invalid.Fields...)
	}
	return err
}
