package app_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
)

// ID Типов встреч из testMeetingTypes.
const (
	razborID       = "33333333-3333-4333-8333-333333333333" // 60 минут
	konsultaciyaID = "22222222-2222-4222-8222-222222222222" // 30 минут
)

// bookingRequest — тело POST /api/bookings; пустой comment не отправляется.
type bookingRequest struct {
	MeetingTypeID string `json:"meetingTypeId"`
	Start         string `json:"start"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	Comment       string `json:"comment,omitempty"`
}

func (r bookingRequest) json(t *testing.T) string {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

// guestBooking — корректная Запись Гостя на Тип встречи и начало start.
func guestBooking(meetingTypeID, start string) bookingRequest {
	return bookingRequest{MeetingTypeID: meetingTypeID, Start: start, Name: "Иван Петров", Email: "ivan@example.com"}
}

func postBooking(t *testing.T, api *apitest.API, req bookingRequest) *apitest.Response {
	t.Helper()
	return api.Do(http.MethodPost, "/api/bookings", req.json(t))
}

type bookingBody struct {
	ID          string `json:"id"`
	MeetingType struct {
		ID              string `json:"id"`
		Name            string `json:"name"`
		Description     string `json:"description"`
		DurationMinutes int    `json:"durationMinutes"`
	} `json:"meetingType"`
	Start string `json:"start"`
	End   string `json:"end"`
	Guest struct {
		Name    string  `json:"name"`
		Email   string  `json:"email"`
		Comment *string `json:"comment"`
	} `json:"guest"`
	CreatedAt string `json:"createdAt"`
}

// slotAvailable — available Слота с началом start в Календаре Типа встречи slug.
func slotAvailable(t *testing.T, api *apitest.API, slug, start string) bool {
	t.Helper()
	for _, day := range getCalendar(t, api, slug).Days {
		for _, slot := range day.Slots {
			if slot.Start == start {
				return slot.Available
			}
		}
	}
	t.Fatalf("Слота %s нет в Календаре %s", start, slug)
	return false
}

func TestCreateBooking(t *testing.T) {
	// Сейчас — понедельник 2026-12-21 10:00 по Москве.
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	req := guestBooking(razborID, "2026-12-22T10:00:00+03:00")
	req.Name = "  Иван Петров  "
	req.Comment = "Хочу обсудить архитектуру"

	var got bookingBody
	postBooking(t, api, req).RequireStatus(http.StatusCreated).Decode(&got)

	if got.ID == "" {
		t.Errorf("id пустой")
	}
	if got.MeetingType.ID != razborID || got.MeetingType.Name != "Разбор проекта" ||
		got.MeetingType.Description != "Час на ваш код" || got.MeetingType.DurationMinutes != 60 {
		t.Errorf("meetingType = %+v, want снимок «Разбор проекта»", got.MeetingType)
	}
	if got.Start != "2026-12-22T10:00:00+03:00" || got.End != "2026-12-22T11:00:00+03:00" {
		t.Errorf("интервал = %s–%s, want 10:00–11:00 22 декабря", got.Start, got.End)
	}
	if got.Guest.Name != "Иван Петров" {
		t.Errorf("guest.name = %q, want без пробелов по краям", got.Guest.Name)
	}
	if got.Guest.Email != "ivan@example.com" {
		t.Errorf("guest.email = %q", got.Guest.Email)
	}
	if got.Guest.Comment == nil || *got.Guest.Comment != "Хочу обсудить архитектуру" {
		t.Errorf("guest.comment = %v", got.Guest.Comment)
	}
	if got.CreatedAt != "2026-12-21T10:00:00+03:00" {
		t.Errorf("createdAt = %s, want «сейчас» сервера 2026-12-21T10:00:00+03:00", got.CreatedAt)
	}
}

func TestCreateBookingWithoutComment(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	var got bookingBody
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00")).
		RequireStatus(http.StatusCreated).Decode(&got)

	if got.Guest.Comment != nil {
		t.Errorf("guest.comment = %q, want поле отсутствует", *got.Guest.Comment)
	}
}

func TestCreateBookingAcceptsAnyOffset(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	// 07:00Z = 10:00 по Москве; в ответе момент со смещением Москвы.
	var got bookingBody
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T07:00:00Z")).
		RequireStatus(http.StatusCreated).Decode(&got)

	if got.Start != "2026-12-22T10:00:00+03:00" || got.End != "2026-12-22T10:30:00+03:00" {
		t.Errorf("интервал = %s–%s, want 10:00–10:30 по Москве", got.Start, got.End)
	}
}

func TestCreateBookingMakesSlotBusy(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00")).RequireStatus(http.StatusCreated)

	if slotAvailable(t, api, "konsultaciya", "2026-12-22T10:00:00+03:00") {
		t.Errorf("Слот 10:00 после Записи available = true, want false")
	}
	if !slotAvailable(t, api, "konsultaciya", "2026-12-22T10:30:00+03:00") {
		t.Errorf("соседний Слот 10:30 занят, want свободен")
	}
}

func TestCreateBookingFieldErrors(t *testing.T) {
	long := func(n int) string { return strings.Repeat("я", n) }

	tests := []struct {
		name       string
		edit       func(*bookingRequest)
		wantFields []string
	}{
		{"пустое имя", func(r *bookingRequest) { r.Name = "" }, []string{"name"}},
		{"имя из пробелов", func(r *bookingRequest) { r.Name = "   " }, []string{"name"}},
		{"имя длиннее 100", func(r *bookingRequest) { r.Name = long(101) }, []string{"name"}},
		{"пустой email", func(r *bookingRequest) { r.Email = "" }, []string{"email"}},
		{"email без @", func(r *bookingRequest) { r.Email = "ivan.example.com" }, []string{"email"}},
		{"email с двумя @", func(r *bookingRequest) { r.Email = "ivan@petrov@example.com" }, []string{"email"}},
		{"email без точки в домене", func(r *bookingRequest) { r.Email = "ivan@localhost" }, []string{"email"}},
		{"email без имени до @", func(r *bookingRequest) { r.Email = "@example.com" }, []string{"email"}},
		{
			"email длиннее 254",
			func(r *bookingRequest) { r.Email = strings.Repeat("a", 243) + "@example.com" },
			[]string{"email"},
		},
		{"комментарий длиннее 500", func(r *bookingRequest) { r.Comment = long(501) }, []string{"comment"}},
		{"start не RFC 3339", func(r *bookingRequest) { r.Start = "2026-12-22 10:00" }, []string{"start"}},
		{"start пустой", func(r *bookingRequest) { r.Start = "" }, []string{"start"}},
		{
			"все поля сразу",
			func(r *bookingRequest) { r.Name, r.Email, r.Comment = "", "bad", long(501) },
			[]string{"name", "email", "comment"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
			req := guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00")
			tt.edit(&req)

			apiErr := postBooking(t, api, req).RequireError(http.StatusBadRequest, "validation_failed")

			got := []string{}
			for _, f := range apiErr.Fields {
				got = append(got, f.Field)
				if f.Message == "" {
					t.Errorf("поле %s без текста ошибки", f.Field)
				}
			}
			if strings.Join(got, ",") != strings.Join(tt.wantFields, ",") {
				t.Errorf("fields = %v, want %v", got, tt.wantFields)
			}
			if !slotAvailable(t, api, "konsultaciya", "2026-12-22T10:00:00+03:00") {
				t.Errorf("Запись с ошибкой заняла Слот")
			}
		})
	}
}

func TestCreateBookingFieldLimitsAccepted(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	req := guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00")
	req.Name = strings.Repeat("я", 100)
	req.Email = strings.Repeat("a", 242) + "@example.com" // ровно 254 символа
	req.Comment = strings.Repeat("я", 500)

	postBooking(t, api, req).RequireStatus(http.StatusCreated)
}

func TestCreateBookingStartIsNotSlot(t *testing.T) {
	// Разбор проекта — 60 минут; сейчас понедельник 2026-12-21 10:00.
	tests := []struct {
		name  string
		start string
	}{
		{"вне сетки 30 минут", "2026-12-22T10:15:00+03:00"},
		{"выходной", "2026-12-26T10:00:00+03:00"},
		{"до Рабочих часов", "2026-12-22T08:30:00+03:00"},
		{"Слот выходит за 18:00", "2026-12-22T17:30:00+03:00"},
		{"после окна 14 дней", "2027-01-04T10:00:00+03:00"},
		{"сейчас ровно на старте", "2026-12-21T10:00:00+03:00"},
		{"в прошлом сегодня", "2026-12-21T09:00:00+03:00"},
		{"вчера", "2026-12-18T10:00:00+03:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

			apiErr := postBooking(t, api, guestBooking(razborID, tt.start)).
				RequireError(http.StatusBadRequest, "validation_failed")

			if len(apiErr.Fields) != 1 || apiErr.Fields[0].Field != "start" {
				t.Errorf("fields = %+v, want одна ошибка поля start", apiErr.Fields)
			}
		})
	}
}

func TestCreateBookingUnknownMeetingType(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	postBooking(t, api, guestBooking("44444444-4444-4444-8444-444444444444", "2026-12-22T10:00:00+03:00")).
		RequireStatus(http.StatusNotFound).
		RequireJSON(`{"code":"not_found","message":"Тип встречи не найден"}`)
}

func TestCreateBookingUnknownField(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	body := `{"meetingTypeId":"` + konsultaciyaID + `","start":"2026-12-22T10:00:00+03:00",` +
		`"name":"Иван","email":"ivan@example.com","phone":"+7 900 000-00-00"}`
	api.Do(http.MethodPost, "/api/bookings", body).RequireError(http.StatusBadRequest, "validation_failed")
}

func TestCreateBookingSameSlotTaken(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00")).RequireStatus(http.StatusCreated)

	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00")).
		RequireStatus(http.StatusConflict).
		RequireJSON(`{"code":"slot_taken","message":"Это время уже занято"}`)
}

func TestCreateBookingSameEmailManyTimes(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	for _, start := range []string{
		"2026-12-22T10:00:00+03:00", "2026-12-22T11:00:00+03:00", "2026-12-23T10:00:00+03:00",
	} {
		postBooking(t, api, guestBooking(konsultaciyaID, start)).RequireStatus(http.StatusCreated)
	}
}

// TestCreateBookingOverlapAcrossMeetingTypes — обязательный тест конфликта (#28):
// Запись на 60 минут в 10:00 одного Типа встречи, затем на 30 минут в 10:30 другого → 409 slot_taken;
// Запись в 11:00 примыкает к первой и проходит.
func TestCreateBookingOverlapAcrossMeetingTypes(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	postBooking(t, api, guestBooking(razborID, "2026-12-22T10:00:00+03:00")).RequireStatus(http.StatusCreated)

	if slotAvailable(t, api, "konsultaciya", "2026-12-22T10:30:00+03:00") {
		t.Errorf("Слот 10:30 Консультации available = true, want false: он внутри Записи 10:00–11:00")
	}
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T10:30:00+03:00")).
		RequireError(http.StatusConflict, "slot_taken")

	if !slotAvailable(t, api, "konsultaciya", "2026-12-22T11:00:00+03:00") {
		t.Errorf("Слот 11:00 Консультации занят, want свободен: он примыкает к Записи 10:00–11:00")
	}
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T11:00:00+03:00")).RequireStatus(http.StatusCreated)
}

func TestCreateBookingOverlapBoundaries(t *testing.T) {
	// Уже есть Запись Консультации 12:00–12:30 во вторник. Разбор проекта — 60 минут.
	tests := []struct {
		name   string
		start  string
		status int
	}{
		{"конец примыкает к началу Записи: 11:00–12:00", "2026-12-22T11:00:00+03:00", http.StatusCreated},
		{"перекрывает начало Записи: 11:30–12:30", "2026-12-22T11:30:00+03:00", http.StatusConflict},
		{"накрывает Запись целиком: 12:00–13:00", "2026-12-22T12:00:00+03:00", http.StatusConflict},
		{"начало примыкает к концу Записи: 12:30–13:30", "2026-12-22T12:30:00+03:00", http.StatusCreated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
			postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T12:00:00+03:00")).
				RequireStatus(http.StatusCreated)

			resp := postBooking(t, api, guestBooking(razborID, tt.start)).RequireStatus(tt.status)
			if tt.status == http.StatusConflict {
				resp.RequireError(http.StatusConflict, "slot_taken")
			}
		})
	}
}

// TestCreateBookingRace — из N одновременных запросов на один Слот ровно один получает 201.
func TestCreateBookingRace(t *testing.T) {
	const n = 20
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	body := guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00").json(t)

	created, taken := 0, 0
	for _, resp := range api.DoConcurrently(n, http.MethodPost, "/api/bookings", body) {
		switch resp.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			resp.RequireError(http.StatusConflict, "slot_taken")
			taken++
		default:
			t.Errorf("status = %d, want 201 или 409; body = %s", resp.Status, resp.Body)
		}
	}
	if created != 1 || taken != n-1 {
		t.Errorf("201: %d, 409: %d; want 1 и %d", created, taken, n-1)
	}
}
