package booking_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/booking"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
)

func TestWorkingHoursDefault(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))

	got := store.GetWorkingHours()
	if booking.FormatClock(got.Start) != "09:00" || booking.FormatClock(got.End) != "18:00" {
		t.Errorf("Рабочие часы по умолчанию = %s–%s, want 09:00–18:00",
			booking.FormatClock(got.Start), booking.FormatClock(got.End))
	}
}

func TestUpdateWorkingHoursValidation(t *testing.T) {
	tests := []struct {
		name               string
		start, end         string
		wantFields         []string
		wantStart, wantEnd string
	}{
		{"ровно 4 часа", "07:00", "11:00", nil, "07:00", "11:00"},
		{"по умолчанию", "09:00", "18:00", nil, "09:00", "18:00"},
		{"10:00–14:00", "10:00", "14:00", nil, "10:00", "14:00"},
		{"поздний вечер", "19:00", "23:00", nil, "19:00", "23:00"},
		{"начало раньше 07:00", "06:30", "12:00", []string{"start"}, "", ""},
		{"конец позже 23:00", "09:00", "23:30", []string{"end"}, "", ""},
		{"короче 4 часов", "10:00", "13:30", []string{"end"}, "", ""},
		{"конец равен началу", "09:00", "09:00", []string{"end"}, "", ""},
		{"конец раньше начала", "12:00", "10:00", []string{"end"}, "", ""},
		{"начало не на сетке", "10:15", "14:15", []string{"start"}, "", ""},
		{"конец не на сетке", "10:00", "14:15", []string{"end"}, "", ""},
		{"начало не HH:MM", "9:00", "14:00", []string{"start"}, "", ""},
		{"конец не HH:MM", "10:00", "14-00", []string{"end"}, "", ""},
		{"часы вне суток", "25:00", "26:00", []string{"start", "end"}, "", ""},
		{"минуты вне часа", "10:60", "14:00", []string{"start"}, "", ""},
		{"пустые поля", "", "", []string{"start", "end"}, "", ""},
		{"несколько нарушений сразу", "06:15", "23:45", []string{"start", "end"}, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := booking.NewStore(clock.NewFake(monday10))
			before := store.GetWorkingHours()
			got, err := store.UpdateWorkingHours(tt.start, tt.end)
			if len(tt.wantFields) > 0 {
				var invalid *booking.WorkingHoursInvalidError
				if !errors.As(err, &invalid) {
					t.Fatalf("err = %v, want WorkingHoursInvalidError", err)
				}
				var fields []string
				for _, f := range invalid.Fields {
					fields = append(fields, f.Field)
					if f.Message == "" {
						t.Errorf("поле %s без текста ошибки", f.Field)
					}
				}
				for _, want := range tt.wantFields {
					if !slices.Contains(fields, want) {
						t.Errorf("fields = %v, want поле %s", fields, want)
					}
				}
				if store.GetWorkingHours() != before {
					t.Errorf("Рабочие часы изменились после ошибки")
				}
				return
			}
			if err != nil {
				t.Fatalf("UpdateWorkingHours: %v", err)
			}
			if booking.FormatClock(got.Start) != tt.wantStart || booking.FormatClock(got.End) != tt.wantEnd {
				t.Errorf("Рабочие часы = %s–%s, want %s–%s",
					booking.FormatClock(got.Start), booking.FormatClock(got.End), tt.wantStart, tt.wantEnd)
			}
			if store.GetWorkingHours() != got {
				t.Errorf("GetWorkingHours = %+v, want %+v", store.GetWorkingHours(), got)
			}
		})
	}
}

func TestCalendarUsesCurrentWorkingHours(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))
	if _, err := store.UpdateWorkingHours("10:00", "14:00"); err != nil {
		t.Fatalf("UpdateWorkingHours: %v", err)
	}

	// Вторник — полный рабочий день внутри новых Рабочих часов.
	slots30 := dayOf(t, store.Calendar(konsultaciya), "2026-12-22").Slots
	if len(slots30) != 8 {
		t.Fatalf("30-минутных Слотов = %d, want 8", len(slots30))
	}
	if got := hhmm(slots30[0].Start) + "–" + hhmm(slots30[len(slots30)-1].End); got != "10:00–14:00" {
		t.Errorf("диапазон Слотов = %s, want 10:00–14:00", got)
	}
	last := slots30[len(slots30)-1]
	if got := hhmm(last.Start) + "–" + hhmm(last.End); got != "13:30–14:00" {
		t.Errorf("последний 30-минутный Слот = %s, want 13:30–14:00", got)
	}

	slots60 := dayOf(t, store.Calendar(razbor), "2026-12-22").Slots
	if len(slots60) != 7 {
		t.Fatalf("60-минутных Слотов = %d, want 7", len(slots60))
	}
	if got := hhmm(slots60[len(slots60)-1].Start) + "–" + hhmm(slots60[len(slots60)-1].End); got != "13:00–14:00" {
		t.Errorf("последний 60-минутный Слот = %s, want 13:00–14:00", got)
	}

	// Сегодня старты строго позже «сейчас»: 10:00 уже не в будущем.
	today := dayOf(t, store.Calendar(konsultaciya), "2026-12-21").Slots
	if len(today) != 7 || hhmm(today[0].Start) != "10:30" || hhmm(today[len(today)-1].Start) != "13:30" {
		t.Errorf("Слоты сегодня = %d с %s по %s, want 7 с 10:30 по 13:30",
			len(today), hhmm(today[0].Start), hhmm(today[len(today)-1].Start))
	}

	// Выходные пусты независимо от Рабочих часов.
	if got := len(dayOf(t, store.Calendar(konsultaciya), "2026-12-26").Slots); got != 0 {
		t.Errorf("Слотов в субботу = %d, want 0", got)
	}

	// Окно остаётся 14 дней и новый график действует на весь рабочий день окна.
	cal := store.Calendar(konsultaciya)
	if len(cal.Days) != 14 {
		t.Fatalf("дней = %d, want 14", len(cal.Days))
	}
	if got := len(dayOf(t, cal, "2027-01-01").Slots); got != 8 {
		t.Errorf("Слотов в последний рабочий день = %d, want 8", got)
	}
}

func TestExistingBookingsAndPersonalTimeSurviveWorkingHoursChange(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))

	// Запись 09:00–09:30 (Консультация) и Личное время 16:00–17:00 внутри старых 09:00–18:00.
	bookingAt9, err := store.Create(konsultaciya, tuesday(t, "09:00"), guest)
	if err != nil {
		t.Fatalf("Create booking: %v", err)
	}
	personalAt16, err := store.CreatePersonalTime(tuesday(t, "16:00"), tuesday(t, "17:00"))
	if err != nil {
		t.Fatalf("CreatePersonalTime: %v", err)
	}

	if _, err := store.UpdateWorkingHours("10:00", "14:00"); err != nil {
		t.Fatalf("смена графика не должна отклоняться из-за существующих данных: %v", err)
	}

	// Запись и Личное время остались.
	if got := store.Upcoming(); len(got) != 1 || got[0].ID != bookingAt9.ID {
		t.Errorf("Предстоящие встречи = %+v, want прежнюю Запись", got)
	}
	if got := store.ListPersonalTime(); len(got) != 1 || got[0] != personalAt16 {
		t.Errorf("Личное время = %+v, want прежнее", got)
	}

	// В Календаре нет Слотов вне нового интервала.
	cal := store.Calendar(konsultaciya)
	for _, day := range cal.Days {
		for _, slot := range day.Slots {
			start := slot.Start.In(msk)
			minutes := start.Hour()*60 + start.Minute()
			if minutes < 10*60 || minutes+30 > 14*60 {
				t.Errorf("Слот %s вне 10:00–14:00", hhmm(slot.Start))
			}
		}
	}

	// Новое Личное время вне текущих Рабочих часов отклоняется; внутри — создаётся.
	if _, err := store.CreatePersonalTime(tuesday(t, "09:00"), tuesday(t, "09:30")); err == nil {
		t.Errorf("Личное время 09:00–09:30 вне 10:00–14:00 создано")
	} else {
		var invalid *booking.PersonalTimeInvalidError
		if !errors.As(err, &invalid) {
			t.Fatalf("err = %v, want PersonalTimeInvalidError", err)
		}
		for _, f := range invalid.Fields {
			if strings.Contains(f.Message, "09:00") || strings.Contains(f.Message, "18:00") {
				t.Errorf("текст ошибки ссылается на старые границы: %q", f.Message)
			}
		}
	}
	if _, err := store.CreatePersonalTime(tuesday(t, "13:00"), tuesday(t, "14:00")); err != nil {
		t.Errorf("Личное время 13:00–14:00 внутри нового графика: %v", err)
	}
	if _, err := store.Create(konsultaciya, tuesday(t, "11:00"), guest); err != nil {
		t.Errorf("обычная Запись 11:00 внутри нового графика: %v", err)
	}
	if _, err := store.Create(konsultaciya, tuesday(t, "13:30"), guest); !errors.Is(err, booking.ErrSlotTaken) {
		t.Errorf("Запись поверх нового Личного времени 13:00–14:00: err = %v, want ErrSlotTaken", err)
	}

	// После расширения графика прежние Запись и Личное время снова занимают время.
	if _, err := store.UpdateWorkingHours("09:00", "18:00"); err != nil {
		t.Fatalf("UpdateWorkingHours(expand): %v", err)
	}
	expanded := store.Calendar(konsultaciya)
	if slotAt(t, expanded, tuesday(t, "09:00")).Available {
		t.Errorf("Слот 09:00 после расширения свободен, хотя там прежняя Запись")
	}
	if slotAt(t, expanded, tuesday(t, "16:00")).Available {
		t.Errorf("Слот 16:00 после расширения свободен, хотя там прежнее Личное время")
	}
	if _, err := store.Create(konsultaciya, tuesday(t, "09:00"), guest); !errors.Is(err, booking.ErrSlotTaken) {
		t.Errorf("повторная Запись на 09:00 после расширения: err = %v, want ErrSlotTaken", err)
	}
}
