package app_test

import (
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
)

// upcomingBody — тело GET /api/admin/bookings.
type upcomingBody struct {
	Bookings []bookingBody `json:"bookings"`
}

// getUpcoming — Предстоящие встречи Владельца; ответ сверяется с OpenAPI.
func getUpcoming(t *testing.T, api *apitest.API) []bookingBody {
	t.Helper()
	var got upcomingBody
	api.Get("/api/admin/bookings").RequireStatus(http.StatusOK).Decode(&got)
	return got.Bookings
}

// intervals — «start–end» Записей по порядку.
func intervals(bookings []bookingBody) []string {
	out := make([]string, 0, len(bookings))
	for _, b := range bookings {
		out = append(out, b.Start+"–"+b.End)
	}
	return out
}

func TestUpcomingBookingsEmpty(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Get("/api/admin/bookings").RequireStatus(http.StatusOK).RequireJSON(`{"bookings":[]}`)
}

func TestUpcomingBookingsReturnsCreatedBooking(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	req := guestBooking(razborID, "2026-12-22T10:00:00+03:00")
	req.Comment = "Хочу обсудить архитектуру"
	var created bookingBody
	postBooking(t, api, req).RequireStatus(http.StatusCreated).Decode(&created)

	got := getUpcoming(t, api)

	if len(got) != 1 || !reflect.DeepEqual(got[0], created) {
		t.Fatalf("bookings = %+v, want ровно созданную Запись %+v", got, created)
	}
}

func TestUpcomingBookingsSortedByStartAcrossMeetingTypes(t *testing.T) {
	// Сейчас — понедельник 2026-12-21 10:00 по Москве. Записи создаются не по порядку.
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-24T09:00:00+03:00")).RequireStatus(http.StatusCreated)
	postBooking(t, api, guestBooking(razborID, "2026-12-22T14:00:00+03:00")).RequireStatus(http.StatusCreated)
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-21T11:00:00+03:00")).RequireStatus(http.StatusCreated)
	postBooking(t, api, guestBooking(razborID, "2026-12-22T09:00:00+03:00")).RequireStatus(http.StatusCreated)

	got := getUpcoming(t, api)

	want := []string{
		"2026-12-21T11:00:00+03:00–2026-12-21T11:30:00+03:00",
		"2026-12-22T09:00:00+03:00–2026-12-22T10:00:00+03:00",
		"2026-12-22T14:00:00+03:00–2026-12-22T15:00:00+03:00",
		"2026-12-24T09:00:00+03:00–2026-12-24T09:30:00+03:00",
	}
	if !slices.Equal(intervals(got), want) {
		t.Errorf("bookings = %v, want по началу %v", intervals(got), want)
	}
	types := []string{got[0].MeetingType.ID, got[1].MeetingType.ID, got[2].MeetingType.ID, got[3].MeetingType.ID}
	if !slices.Equal(types, []string{konsultaciyaID, razborID, razborID, konsultaciyaID}) {
		t.Errorf("meetingType.id = %v, want Записи обоих Типов встреч в одном списке", types)
	}
}

func TestUpcomingBookingsKeepsMeetingInProgressAndDropsFinished(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	postBooking(t, api, guestBooking(razborID, "2026-12-22T10:00:00+03:00")).RequireStatus(http.StatusCreated)       // 10:00–11:00
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T11:00:00+03:00")).RequireStatus(http.StatusCreated) // 11:00–11:30

	tests := []struct {
		now  string
		want []string
	}{
		{"10:00", []string{"10:00", "11:00"}}, // Разбор начался — идёт
		{"10:59", []string{"10:00", "11:00"}},
		{"11:00", []string{"11:00"}}, // конец Разбора ровно «сейчас» — завершён
		{"11:29", []string{"11:00"}},
		{"11:30", []string{}},
	}
	for _, tt := range tests {
		api.Clock.Set(tuesdayAt(t, tt.now))

		got := make([]string, 0)
		for _, b := range getUpcoming(t, api) {
			got = append(got, b.Start[11:16])
		}

		if !slices.Equal(got, tt.want) {
			t.Errorf("сейчас %s: начала = %v, want %v", tt.now, got, tt.want)
		}
	}
}

// tuesdayAt — вторник 2026-12-22 в hh:mm по Москве.
func tuesdayAt(t *testing.T, hhmm string) time.Time {
	t.Helper()
	tm, err := time.ParseInLocation("2006-01-02 15:04", "2026-12-22 "+hhmm, msk)
	if err != nil {
		t.Fatalf("время %q: %v", hhmm, err)
	}
	return tm
}
