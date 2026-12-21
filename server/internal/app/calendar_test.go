package app_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
)

var msk = time.FixedZone("MSK", 3*60*60)

type calendarBody struct {
	TimeZone string `json:"timeZone"`
	Days     []struct {
		Date  string `json:"date"`
		Slots []struct {
			Start     string `json:"start"`
			End       string `json:"end"`
			Available bool   `json:"available"`
		} `json:"slots"`
	} `json:"days"`
}

func getCalendar(t *testing.T, api *apitest.API, slug string) calendarBody {
	t.Helper()
	var cal calendarBody
	api.Get("/api/meeting-types/" + slug + "/slots").RequireStatus(http.StatusOK).Decode(&cal)
	return cal
}

func TestCalendarWindowAndWeekends(t *testing.T) {
	// Понедельник 2026-12-21 10:00 по Москве.
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	cal := getCalendar(t, api, "konsultaciya")

	if cal.TimeZone != "Europe/Moscow" {
		t.Errorf("timeZone = %q, want Europe/Moscow", cal.TimeZone)
	}
	wantDates := []string{
		"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24", "2026-12-25", "2026-12-26", "2026-12-27",
		"2026-12-28", "2026-12-29", "2026-12-30", "2026-12-31", "2027-01-01", "2027-01-02", "2027-01-03",
	}
	if len(cal.Days) != len(wantDates) {
		t.Fatalf("дней = %d, want %d", len(cal.Days), len(wantDates))
	}
	weekends := map[string]bool{"2026-12-26": true, "2026-12-27": true, "2027-01-02": true, "2027-01-03": true}
	for i, day := range cal.Days {
		if day.Date != wantDates[i] {
			t.Errorf("день %d = %s, want %s", i, day.Date, wantDates[i])
		}
		if weekends[day.Date] && len(day.Slots) != 0 {
			t.Errorf("выходной %s: %d Слотов, want 0", day.Date, len(day.Slots))
		}
		if !weekends[day.Date] && len(day.Slots) == 0 {
			t.Errorf("рабочий день %s без Слотов", day.Date)
		}
	}
}

func TestCalendarWeekendSlotsAreEmptyArray(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	// Сырые значения полей: protojson расставляет пробелы случайно, поэтому сравниваем после разбора.
	var cal struct {
		Days []map[string]json.RawMessage `json:"days"`
	}
	api.Get("/api/meeting-types/konsultaciya/slots").RequireStatus(http.StatusOK).Decode(&cal)

	// У выходных пустой массив, а не отсутствующее поле.
	for _, day := range cal.Days {
		if string(day["date"]) != `"2026-12-26"` {
			continue
		}
		if slots, ok := day["slots"]; !ok || strings.Join(strings.Fields(string(slots)), "") != "[]" {
			t.Errorf("slots субботы = %s, want []", slots)
		}
		return
	}
	t.Errorf("субботы 2026-12-26 нет в Календаре")
}

func TestCalendarSkipsPastStartsToday(t *testing.T) {
	api := apitest.Start(t, apitest.Options{
		MeetingTypes: testMeetingTypes,
		Now:          time.Date(2026, 12, 21, 16, 0, 0, 0, msk),
	})

	today := getCalendar(t, api, "razbor-proekta").Days[0]

	// 60 минут: после 16:00 остаётся только 16:30–17:30 и 17:00–18:00; 16:00 уже идёт.
	got := []string{}
	for _, slot := range today.Slots {
		got = append(got, slot.Start+" "+slot.End)
	}
	want := []string{
		"2026-12-21T16:30:00+03:00 2026-12-21T17:30:00+03:00",
		"2026-12-21T17:00:00+03:00 2026-12-21T18:00:00+03:00",
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("Слоты сегодня = %v, want %v", got, want)
	}
	for _, slot := range today.Slots {
		if !slot.Available {
			t.Errorf("Слот %s занят, хотя Записей нет", slot.Start)
		}
	}
}

func TestCalendarFollowsServerClock(t *testing.T) {
	api := apitest.Start(t, apitest.Options{
		MeetingTypes: testMeetingTypes,
		Now:          time.Date(2026, 12, 21, 17, 0, 0, 0, msk),
	})

	if got := len(getCalendar(t, api, "konsultaciya").Days[0].Slots); got != 1 {
		t.Fatalf("в 17:00 Слотов сегодня = %d, want 1 (17:30–18:00)", got)
	}

	api.Clock.Advance(30 * time.Minute)

	if got := len(getCalendar(t, api, "konsultaciya").Days[0].Slots); got != 0 {
		t.Errorf("в 17:30 Слотов сегодня = %d, want 0", got)
	}
}

func TestCalendarFullDayResponse(t *testing.T) {
	// Пятница 2026-12-25 20:00: сегодня Слотов нет, первый рабочий день окна — понедельник 2026-12-28.
	api := apitest.Start(t, apitest.Options{
		MeetingTypes: testMeetingTypes,
		Now:          time.Date(2026, 12, 25, 20, 0, 0, 0, msk),
	})

	cal := getCalendar(t, api, "razbor-proekta")

	if cal.Days[0].Date != "2026-12-25" || len(cal.Days[0].Slots) != 0 {
		t.Errorf("сегодня = %s с %d Слотами, want 2026-12-25 без Слотов", cal.Days[0].Date, len(cal.Days[0].Slots))
	}
	monday := cal.Days[3]
	if monday.Date != "2026-12-28" {
		t.Fatalf("день 3 = %s, want 2026-12-28", monday.Date)
	}
	first, last := monday.Slots[0], monday.Slots[len(monday.Slots)-1]
	if first.Start != "2026-12-28T09:00:00+03:00" || first.End != "2026-12-28T10:00:00+03:00" {
		t.Errorf("первый Слот = %s–%s, want 09:00–10:00", first.Start, first.End)
	}
	if last.Start != "2026-12-28T17:00:00+03:00" || last.End != "2026-12-28T18:00:00+03:00" {
		t.Errorf("последний Слот = %s–%s, want 17:00–18:00", last.Start, last.End)
	}
	if !first.Available {
		t.Errorf("первый Слот занят, хотя Записей нет")
	}
}

func TestCalendarUnknownSlug(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Get("/api/meeting-types/net-takogo/slots").
		RequireStatus(http.StatusNotFound).
		RequireJSON(`{"code":"not_found","message":"Тип встречи не найден"}`)
}
