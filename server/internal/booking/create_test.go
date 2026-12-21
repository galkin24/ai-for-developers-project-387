package booking_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/booking"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
)

var guest = booking.Guest{Name: "Иван Петров", Email: "ivan@example.com"}

// Два разных Типа встречи: Разбор проекта на 60 минут и Консультация на 30.
var (
	razbor = catalog.MeetingType{
		ID: "33333333-3333-4333-8333-333333333333", Slug: "razbor-proekta",
		Name: "Разбор проекта", DurationMinutes: 60,
	}
	konsultaciya = meetingType(30)
)

// tuesday — момент вторника 2026-12-22 по Москве, «чч:мм».
func tuesday(t *testing.T, clock string) time.Time {
	t.Helper()
	tm, err := time.ParseInLocation("2006-01-02 15:04", "2026-12-22 "+clock, msk)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func slotAt(t *testing.T, cal booking.Calendar, start time.Time) booking.Slot {
	t.Helper()
	for _, slot := range dayOf(t, cal, start.In(msk).Format(time.DateOnly)).Slots {
		if slot.Start.Equal(start) {
			return slot
		}
	}
	t.Fatalf("Слота %s нет в Календаре", start)
	return booking.Slot{}
}

func TestCreate(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))

	b, err := store.Create(razbor, tuesday(t, "10:00"), guest)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if b.ID == "" {
		t.Errorf("ID пустой")
	}
	if b.MeetingType != razbor {
		t.Errorf("MeetingType = %+v, want снимок %+v", b.MeetingType, razbor)
	}
	if !b.Start.Equal(tuesday(t, "10:00")) || !b.End.Equal(tuesday(t, "11:00")) {
		t.Errorf("интервал = %s–%s, want 10:00–11:00", hhmm(b.Start), hhmm(b.End))
	}
	if b.Guest != guest {
		t.Errorf("Guest = %+v, want %+v", b.Guest, guest)
	}
	if !b.CreatedAt.Equal(monday10) {
		t.Errorf("CreatedAt = %s, want «сейчас» %s", b.CreatedAt, monday10)
	}
	if slotAt(t, store.Calendar(razbor), tuesday(t, "10:00")).Available {
		t.Errorf("Слот 10:00 после Записи свободен")
	}
}

// TestCreateOverlap — пересечения Записей разных Типов встреч на границах полуоткрытых интервалов.
// Обязательный случай (#28): Запись на 60 минут в 10:00, затем на 30 минут в 10:30 → занято; 11:00 — примыкание, свободно.
func TestCreateOverlap(t *testing.T) {
	tests := []struct {
		name    string
		first   catalog.MeetingType
		start1  string
		second  catalog.MeetingType
		start2  string
		wantErr error
	}{
		{"частичное наложение: 10:00–11:00, затем 10:30–11:00", razbor, "10:00", konsultaciya, "10:30", booking.ErrSlotTaken},
		{"примыкание к концу: 10:00–11:00, затем 11:00–11:30", razbor, "10:00", konsultaciya, "11:00", nil},
		{"примыкание к началу: 10:00–11:00, затем 09:30–10:00", razbor, "10:00", konsultaciya, "09:30", nil},
		{"тот же старт: 10:00–11:00, затем 10:00–10:30", razbor, "10:00", konsultaciya, "10:00", booking.ErrSlotTaken},
		{"накрывает целиком: 10:30–11:00, затем 10:00–11:00", konsultaciya, "10:30", razbor, "10:00", booking.ErrSlotTaken},
		{"перекрывает конец: 10:00–10:30, затем 09:30–10:30", konsultaciya, "10:00", razbor, "09:30", booking.ErrSlotTaken},
		{"тот же Тип, тот же Слот", konsultaciya, "10:00", konsultaciya, "10:00", booking.ErrSlotTaken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := booking.NewStore(clock.NewFake(monday10))
			if _, err := store.Create(tt.first, tuesday(t, tt.start1), guest); err != nil {
				t.Fatalf("первая Запись: %v", err)
			}

			wantAvailable := tt.wantErr == nil
			if got := slotAt(t, store.Calendar(tt.second), tuesday(t, tt.start2)).Available; got != wantAvailable {
				t.Errorf("Слот %s в Календаре второго Типа: Available = %v, want %v", tt.start2, got, wantAvailable)
			}
			_, err := store.Create(tt.second, tuesday(t, tt.start2), guest)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("вторая Запись: err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestCreateNotSlot(t *testing.T) {
	tests := []struct {
		name  string
		start time.Time
	}{
		{"вне сетки 30 минут", time.Date(2026, 12, 22, 10, 15, 0, 0, msk)},
		{"выходной", time.Date(2026, 12, 26, 10, 0, 0, 0, msk)},
		{"до Рабочих часов", time.Date(2026, 12, 22, 8, 30, 0, 0, msk)},
		{"Слот выходит за 18:00", time.Date(2026, 12, 22, 17, 30, 0, 0, msk)},
		{"после окна 14 дней", time.Date(2027, 1, 4, 10, 0, 0, 0, msk)},
		{"сейчас ровно на старте", monday10},
		{"в прошлом", time.Date(2026, 12, 21, 9, 0, 0, 0, msk)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := booking.NewStore(clock.NewFake(monday10))

			if _, err := store.Create(razbor, tt.start, guest); !errors.Is(err, booking.ErrNotSlot) {
				t.Errorf("err = %v, want ErrNotSlot", err)
			}
		})
	}
}

func TestCreateStartInAnyZone(t *testing.T) {
	store := booking.NewStore(clock.NewFake(monday10))

	// 07:00 UTC = 10:00 по Москве.
	b, err := store.Create(konsultaciya, time.Date(2026, 12, 22, 7, 0, 0, 0, time.UTC), guest)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got := hhmm(b.Start); got != "10:00" {
		t.Errorf("Start = %s, want 10:00 по Москве", got)
	}
}

// TestCreateConcurrent — одновременные Записи на один Слот: проходит ровно одна.
func TestCreateConcurrent(t *testing.T) {
	const n = 50
	store := booking.NewStore(clock.NewFake(monday10))
	start := tuesday(t, "10:00")

	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { _, errs[i] = store.Create(konsultaciya, start, guest) })
	}
	wg.Wait()

	created := 0
	for _, err := range errs {
		switch {
		case err == nil:
			created++
		case !errors.Is(err, booking.ErrSlotTaken):
			t.Errorf("err = %v, want nil или ErrSlotTaken", err)
		}
	}
	if created != 1 {
		t.Errorf("создано Записей: %d, want 1", created)
	}
}
