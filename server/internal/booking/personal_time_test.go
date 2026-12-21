package booking_test

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/booking"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
)

func TestPersonalTimeBlocksCalendarSlots(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))

	pt, err := store.CreatePersonalTime(tuesday(t, "10:00"), tuesday(t, "12:00"))
	if err != nil {
		t.Fatalf("CreatePersonalTime: %v", err)
	}
	if pt.ID == "" {
		t.Errorf("ID пустой")
	}
	if got := hhmm(pt.Start) + "–" + hhmm(pt.End); got != "10:00–12:00" {
		t.Errorf("интервал = %s, want 10:00–12:00", got)
	}

	cal := store.Calendar(konsultaciya) // Слоты по 30 минут
	for _, start := range []string{"10:00", "10:30", "11:00", "11:30"} {
		if slotAt(t, cal, tuesday(t, start)).Available {
			t.Errorf("Слот %s пересекается с Личным временем, но available = true", start)
		}
	}
	for _, start := range []string{"09:30", "12:00"} {
		if !slotAt(t, cal, tuesday(t, start)).Available {
			t.Errorf("Слот %s примыкает к Личному времени или свободен, но available = false", start)
		}
	}

	list := store.ListPersonalTime()
	if len(list) != 1 || list[0] != pt {
		t.Errorf("ListPersonalTime = %+v, want [%+v]", list, pt)
	}
}

func TestPersonalTimeValidation(t *testing.T) {
	tests := []struct {
		name       string
		now        time.Time
		start, end time.Time
		wantFields []string
	}{
		{"конец равен началу", monday10, tuesday(t, "10:00"), tuesday(t, "10:00"), []string{"end"}},
		{"конец раньше начала", monday10, tuesday(t, "12:00"), tuesday(t, "10:00"), []string{"end"}},
		{"короче 30 минут", monday10, tuesday(t, "10:00"), tuesday(t, "10:15"), []string{"end"}},
		{"начало не на сетке", monday10, time.Date(2026, 12, 22, 10, 15, 0, 0, msk), tuesday(t, "11:00"), []string{"start"}},
		{"конец не на сетке", monday10, tuesday(t, "10:00"), time.Date(2026, 12, 22, 11, 15, 0, 0, msk), []string{"end"}},
		{"начало с секундами", monday10, time.Date(2026, 12, 22, 10, 0, 1, 0, msk), tuesday(t, "11:00"), []string{"start"}},
		{"до Рабочих часов", monday10, time.Date(2026, 12, 22, 8, 30, 0, 0, msk), tuesday(t, "09:30"), []string{"start"}},
		{"после Рабочих часов", monday10, tuesday(t, "17:30"), time.Date(2026, 12, 22, 18, 30, 0, 0, msk), []string{"end"}},
		{"через полночь на другой день", monday10, tuesday(t, "17:30"), time.Date(2026, 12, 23, 9, 0, 0, 0, msk), []string{"end"}},
		{"выходной", monday10, time.Date(2026, 12, 26, 10, 0, 0, 0, msk), time.Date(2026, 12, 26, 12, 0, 0, 0, msk), []string{"start", "end"}},
		{"в прошлом", monday10, time.Date(2026, 12, 21, 9, 0, 0, 0, msk), time.Date(2026, 12, 21, 9, 30, 0, 0, msk), []string{"start"}},
		{"ровно сейчас", monday10, monday10, time.Date(2026, 12, 21, 11, 0, 0, 0, msk), []string{"start"}},
		{"за окном 14 дней", monday10, time.Date(2027, 1, 4, 10, 0, 0, 0, msk), time.Date(2027, 1, 4, 11, 0, 0, 0, msk), []string{"start", "end"}},
		{"несколько нарушений сразу", monday10, time.Date(2026, 12, 26, 8, 15, 0, 0, msk), time.Date(2026, 12, 26, 19, 0, 0, 0, msk), []string{"start", "end"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := booking.NewStore(clock.NewFake(tt.now))
			_, err := store.CreatePersonalTime(tt.start, tt.end)
			var invalid *booking.PersonalTimeInvalidError
			if !errors.As(err, &invalid) {
				t.Fatalf("err = %v, want PersonalTimeInvalidError", err)
			}
			got := make([]string, 0, len(invalid.Fields))
			for _, f := range invalid.Fields {
				got = append(got, f.Field)
				if f.Message == "" {
					t.Errorf("поле %s без текста ошибки", f.Field)
				}
			}
			for _, want := range tt.wantFields {
				if !slices.Contains(got, want) {
					t.Errorf("fields = %v, want поле %s", got, want)
				}
			}
			if len(store.ListPersonalTime()) != 0 {
				t.Errorf("некорректное Личное время сохранилось")
			}
		})
	}
}

func TestPersonalTimeValidBoundaries(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))

	for _, span := range [][2]time.Time{
		// Сегодня, но строго позже «сейчас».
		{time.Date(2026, 12, 21, 10, 30, 0, 0, msk), time.Date(2026, 12, 21, 11, 0, 0, 0, msk)},
		// Ровно минимальная длительность 30 минут.
		{tuesday(t, "09:00"), tuesday(t, "09:30")},
		// Последний рабочий день окна 14 дней (пятница 2027-01-01).
		{time.Date(2027, 1, 1, 17, 30, 0, 0, msk), time.Date(2027, 1, 1, 18, 0, 0, 0, msk)},
		// Время с тем же моментом в UTC нормализуется к Москве.
		{time.Date(2026, 12, 23, 7, 0, 0, 0, time.UTC), time.Date(2026, 12, 23, 8, 0, 0, 0, time.UTC)},
	} {
		if _, err := store.CreatePersonalTime(span[0], span[1]); err != nil {
			t.Errorf("CreatePersonalTime(%s–%s): %v", hhmm(span[0]), hhmm(span[1]), err)
		}
	}
}

func TestPersonalTimeConflicts(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))
	if _, err := store.Create(razbor, tuesday(t, "10:00"), guest); err != nil { // 10:00–11:00
		t.Fatalf("Create: %v", err)
	}

	// Пересечение с Записью запрещено.
	if _, err := store.CreatePersonalTime(tuesday(t, "10:30"), tuesday(t, "11:30")); !errors.Is(err, booking.ErrPersonalTimeConflict) {
		t.Errorf("поверх Записи: err = %v, want ErrPersonalTimeConflict", err)
	}
	// Примыкание к концу Записи разрешено.
	if _, err := store.CreatePersonalTime(tuesday(t, "11:00"), tuesday(t, "13:00")); err != nil {
		t.Errorf("встык к Записи: %v", err)
	}
	// Примыкание к началу Записи разрешено.
	if _, err := store.CreatePersonalTime(tuesday(t, "09:00"), tuesday(t, "10:00")); err != nil {
		t.Errorf("встык к началу Записи: %v", err)
	}
	// Пересечение с другим Личным временем запрещено.
	if _, err := store.CreatePersonalTime(tuesday(t, "12:30"), tuesday(t, "14:00")); !errors.Is(err, booking.ErrPersonalTimeConflict) {
		t.Errorf("поверх Личного времени: err = %v, want ErrPersonalTimeConflict", err)
	}
	// Запись поверх Личного времени получает ErrSlotTaken.
	if _, err := store.Create(razbor, tuesday(t, "12:00"), guest); !errors.Is(err, booking.ErrSlotTaken) {
		t.Errorf("Запись поверх Личного времени: err = %v, want ErrSlotTaken", err)
	}
}

func TestPersonalTimeListSortedAndDelete(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))
	if _, err := store.Create(razbor, tuesday(t, "14:00"), guest); err != nil {
		t.Fatalf("Create: %v", err)
	}
	late, err := store.CreatePersonalTime(tuesday(t, "12:00"), tuesday(t, "13:00"))
	if err != nil {
		t.Fatal(err)
	}
	early, err := store.CreatePersonalTime(tuesday(t, "09:00"), tuesday(t, "10:00"))
	if err != nil {
		t.Fatal(err)
	}

	list := store.ListPersonalTime()
	if len(list) != 2 || list[0].ID != early.ID || list[1].ID != late.ID {
		t.Fatalf("ListPersonalTime = %+v, want по началу: early, late", list)
	}

	if err := store.DeletePersonalTime(early.ID); err != nil {
		t.Fatalf("DeletePersonalTime: %v", err)
	}
	if err := store.DeletePersonalTime(early.ID); !errors.Is(err, booking.ErrPersonalTimeNotFound) {
		t.Errorf("повторное удаление: err = %v, want ErrPersonalTimeNotFound", err)
	}
	if slotAt(t, store.Calendar(konsultaciya), tuesday(t, "09:00")).Available != true {
		t.Errorf("после удаления Личного времени Слот 09:00 занят")
	}
	if slotAt(t, store.Calendar(konsultaciya), tuesday(t, "12:00")).Available {
		t.Errorf("оставшееся Личное время 12:00–13:00 не закрывает Слот")
	}
	// Существующая Запись не изменилась.
	if got := store.Upcoming(); len(got) != 1 || !got[0].Start.Equal(tuesday(t, "14:00")) {
		t.Errorf("Записи после удаления Личного времени = %+v, want одна Запись 14:00", got)
	}
}

// TestPersonalTimeAndBookingRace — одновременные Запись и Личное время на пересекающееся время:
// проходит ровно одно, проигравший получает свой конфликт.
func TestPersonalTimeAndBookingRace(t *testing.T) {
	for range 30 {
		store := booking.NewStore(clock.NewFake(monday10))
		start, end := tuesday(t, "10:00"), tuesday(t, "11:00")

		var (
			bookingErr, personalErr error
			wg                      sync.WaitGroup
		)
		wg.Go(func() { _, bookingErr = store.Create(razbor, start, guest) })
		wg.Go(func() { _, personalErr = store.CreatePersonalTime(start, end) })
		wg.Wait()

		switch {
		case bookingErr == nil && errors.Is(personalErr, booking.ErrPersonalTimeConflict):
		case personalErr == nil && errors.Is(bookingErr, booking.ErrSlotTaken):
		default:
			t.Fatalf("bookingErr = %v, personalErr = %v; want ровно один успех и конфликт у второго",
				bookingErr, personalErr)
		}
	}
}
