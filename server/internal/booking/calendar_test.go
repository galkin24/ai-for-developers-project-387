package booking_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/booking"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
)

var msk = time.FixedZone("MSK", 3*60*60)

// monday10 — понедельник 2026-12-21 10:00 по Москве.
var monday10 = time.Date(2026, 12, 21, 10, 0, 0, 0, msk)

func meetingType(minutes int32) catalog.MeetingType {
	return catalog.MeetingType{
		ID: "22222222-2222-4222-8222-222222222222", Slug: "konsultaciya",
		Name: "Консультация", DurationMinutes: minutes,
	}
}

func calendarAt(now time.Time, minutes int32) booking.Calendar {
	return booking.NewStore(clock.NewFake(now)).Calendar(meetingType(minutes))
}

func dayOf(t *testing.T, cal booking.Calendar, date string) booking.Day {
	t.Helper()
	for _, day := range cal.Days {
		if day.Date == date {
			return day
		}
	}
	t.Fatalf("дня %s нет в Календаре", date)
	return booking.Day{}
}

func hhmm(tm time.Time) string { return tm.In(msk).Format("15:04") }

func TestCalendarWindow(t *testing.T) {
	tests := []struct {
		name      string
		now       time.Time
		wantFirst string
		wantLast  string
		weekends  []string
	}{
		{
			name: "с понедельника", now: monday10,
			wantFirst: "2026-12-21", wantLast: "2027-01-03",
			weekends: []string{"2026-12-26", "2026-12-27", "2027-01-02", "2027-01-03"},
		},
		{
			name: "с субботы", now: time.Date(2026, 12, 26, 12, 0, 0, 0, msk),
			wantFirst: "2026-12-26", wantLast: "2027-01-08",
			weekends: []string{"2026-12-26", "2026-12-27", "2027-01-02", "2027-01-03"},
		},
		{
			name: "сегодня — дата по Москве, а не по UTC", now: time.Date(2026, 12, 20, 22, 0, 0, 0, time.UTC),
			wantFirst: "2026-12-21", wantLast: "2027-01-03",
		},
		{
			name: "последняя минута дня по Москве", now: time.Date(2026, 12, 21, 23, 59, 0, 0, msk),
			wantFirst: "2026-12-21", wantLast: "2027-01-03",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cal := calendarAt(tt.now, 30)

			if len(cal.Days) != 14 {
				t.Fatalf("дней = %d, want 14", len(cal.Days))
			}
			if got := cal.Days[0].Date; got != tt.wantFirst {
				t.Errorf("первый день = %s, want %s", got, tt.wantFirst)
			}
			if got := cal.Days[13].Date; got != tt.wantLast {
				t.Errorf("последний день = %s, want %s", got, tt.wantLast)
			}
			for _, date := range tt.weekends {
				if slots := dayOf(t, cal, date).Slots; len(slots) != 0 {
					t.Errorf("выходной %s: %d Слотов, want 0", date, len(slots))
				}
			}
			// Последний день окна — рабочий: у него полный набор Слотов.
			if tt.wantLast == "2027-01-08" {
				if got := len(dayOf(t, cal, "2027-01-08").Slots); got != 18 {
					t.Errorf("последний день окна: %d Слотов, want 18", got)
				}
			}
		})
	}
}

func TestCalendarFullWorkingDay(t *testing.T) {
	tests := []struct {
		minutes   int32
		wantCount int
		wantLast  string
	}{
		{15, 18, "17:30–17:45"},
		{30, 18, "17:30–18:00"},
		{45, 17, "17:00–17:45"},
		{60, 17, "17:00–18:00"},
		{90, 16, "16:30–18:00"},
		{120, 15, "16:00–18:00"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d мин", tt.minutes), func(t *testing.T) {
			// Вторник — следующий рабочий день: все Слоты в будущем.
			slots := dayOf(t, calendarAt(monday10, tt.minutes), "2026-12-22").Slots

			if len(slots) != tt.wantCount {
				t.Fatalf("Слотов = %d, want %d", len(slots), tt.wantCount)
			}
			if got := hhmm(slots[0].Start); got != "09:00" {
				t.Errorf("первый Слот начинается в %s, want 09:00", got)
			}
			last := slots[len(slots)-1]
			if got := hhmm(last.Start) + "–" + hhmm(last.End); got != tt.wantLast {
				t.Errorf("последний Слот = %s, want %s", got, tt.wantLast)
			}
			for i, slot := range slots {
				if slot.Start.Minute()%30 != 0 {
					t.Errorf("Слот %d начинается в %s, не на шаге 30 минут", i, hhmm(slot.Start))
				}
				if !slot.Available {
					t.Errorf("Слот %s занят, хотя Записей нет", hhmm(slot.Start))
				}
			}
		})
	}
}

func TestCalendarToday(t *testing.T) {
	tests := []struct {
		name      string
		now       time.Time
		wantFirst string // "" — Слотов сегодня нет
		wantCount int
	}{
		{"до начала рабочего дня", time.Date(2026, 12, 21, 7, 0, 0, 0, msk), "09:00", 18},
		{"ровно на старте Слота 09:00", time.Date(2026, 12, 21, 9, 0, 0, 0, msk), "09:30", 17},
		{"за минуту до старта", time.Date(2026, 12, 21, 9, 59, 0, 0, msk), "10:00", 16},
		{"ровно на старте Слота 10:00", monday10, "10:30", 15},
		{"через секунду после старта", time.Date(2026, 12, 21, 10, 0, 1, 0, msk), "10:30", 15},
		{"ровно на старте последнего Слота", time.Date(2026, 12, 21, 17, 30, 0, 0, msk), "", 0},
		{"после конца рабочего дня", time.Date(2026, 12, 21, 18, 0, 0, 0, msk), "", 0},
		{"«сейчас» в UTC", time.Date(2026, 12, 21, 7, 15, 0, 0, time.UTC), "10:30", 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slots := dayOf(t, calendarAt(tt.now, 30), "2026-12-21").Slots

			if len(slots) != tt.wantCount {
				t.Fatalf("Слотов сегодня = %d, want %d", len(slots), tt.wantCount)
			}
			if tt.wantCount > 0 {
				if got := hhmm(slots[0].Start); got != tt.wantFirst {
					t.Errorf("первый Слот сегодня = %s, want %s", got, tt.wantFirst)
				}
			}
		})
	}
}

func TestCalendarTimesInMoscow(t *testing.T) {
	cal := calendarAt(time.Date(2026, 12, 21, 7, 0, 0, 0, time.UTC), 60)

	slot := dayOf(t, cal, "2026-12-22").Slots[0]
	if got := slot.Start.Format(time.RFC3339); got != "2026-12-22T09:00:00+03:00" {
		t.Errorf("start = %s, want 2026-12-22T09:00:00+03:00", got)
	}
	if got := slot.End.Format(time.RFC3339); got != "2026-12-22T10:00:00+03:00" {
		t.Errorf("end = %s, want 2026-12-22T10:00:00+03:00", got)
	}
}

// TestCalendarFollowsClock — Календарь считается от «сейчас» на момент запроса, а не на момент создания модуля.
func TestCalendarFollowsClock(t *testing.T) {
	clk := clock.NewFake(monday10)
	store := booking.NewStore(clk)

	clk.Advance(24 * time.Hour)
	cal := store.Calendar(meetingType(30))

	if got := cal.Days[0].Date; got != "2026-12-22" {
		t.Fatalf("первый день = %s, want 2026-12-22", got)
	}
	if got := hhmm(dayOf(t, cal, "2026-12-22").Slots[0].Start); got != "10:30" {
		t.Errorf("первый Слот = %s, want 10:30", got)
	}
}
