package app_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
)

const personalTimePath = "/api/admin/personal-time"

type personalTimeJSON struct {
	ID    string `json:"id"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type personalTimeListJSON struct {
	PersonalTime []personalTimeJSON `json:"personalTime"`
}

func postPersonalTime(t *testing.T, api *apitest.API, start, end string) *apitest.Response {
	t.Helper()
	return api.Do(http.MethodPost, personalTimePath, toJSON(t, map[string]any{"start": start, "end": end}))
}

func listPersonalTime(t *testing.T, api *apitest.API) []personalTimeJSON {
	t.Helper()
	var list personalTimeListJSON
	api.Get(personalTimePath).RequireStatus(http.StatusOK).Decode(&list)
	return list.PersonalTime
}

func TestPersonalTimeMainScenario(t *testing.T) {
	// Понедельник 2026-12-21 10:00 по Москве.
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	// Владелец закрывает вторник 10:00–12:00 (моменты с любым смещением).
	var created personalTimeJSON
	postPersonalTime(t, api, "2026-12-22T07:00:00Z", "2026-12-22T12:00:00+03:00").
		RequireStatus(http.StatusCreated).Decode(&created)
	if created.ID == "" {
		t.Fatal("id нового Личного времени пуст")
	}
	if created.Start != "2026-12-22T10:00:00+03:00" || created.End != "2026-12-22T12:00:00+03:00" {
		t.Errorf("интервал = %s–%s, want 10:00–12:00 по Москве", created.Start, created.End)
	}

	list := listPersonalTime(t, api)
	if len(list) != 1 || list[0] != created {
		t.Fatalf("список = %+v, want [%+v]", list, created)
	}

	// Гость видит пересекающиеся Слоты занятыми, соседние — свободными.
	for _, tt := range []struct {
		slug, start string
		available   bool
	}{
		{"konsultaciya", "2026-12-22T09:30:00+03:00", true},
		{"konsultaciya", "2026-12-22T10:00:00+03:00", false},
		{"konsultaciya", "2026-12-22T11:30:00+03:00", false},
		{"konsultaciya", "2026-12-22T12:00:00+03:00", true},
		{"razbor-proekta", "2026-12-22T09:00:00+03:00", true},
		{"razbor-proekta", "2026-12-22T10:00:00+03:00", false},
		{"razbor-proekta", "2026-12-22T11:00:00+03:00", false},
		{"razbor-proekta", "2026-12-22T12:00:00+03:00", true},
	} {
		if got := slotAvailable(t, api, tt.slug, tt.start); got != tt.available {
			t.Errorf("Слот %s %s: available = %v, want %v", tt.slug, tt.start, got, tt.available)
		}
	}

	// Запись на пересекающийся Слот отклоняется тем же slot_taken, причина не раскрывается.
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00")).
		RequireStatus(http.StatusConflict).
		RequireJSON(`{"code":"slot_taken","message":"Это время уже занято"}`)

	// После удаления Слоты снова свободны и запись проходит.
	api.Do(http.MethodDelete, personalTimePath+"/"+created.ID, "").RequireStatus(http.StatusNoContent)
	if got := listPersonalTime(t, api); len(got) != 0 {
		t.Fatalf("после удаления список = %+v, want пусто", got)
	}
	if !slotAvailable(t, api, "konsultaciya", "2026-12-22T10:00:00+03:00") {
		t.Errorf("Слот 10:00 после удаления Личного времени занят")
	}
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T10:00:00+03:00")).
		RequireStatus(http.StatusCreated)
}

func TestPersonalTimeListSortedByStart(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	postPersonalTime(t, api, "2026-12-22T12:00:00+03:00", "2026-12-22T13:00:00+03:00").RequireStatus(http.StatusCreated)
	postPersonalTime(t, api, "2026-12-22T09:00:00+03:00", "2026-12-22T10:00:00+03:00").RequireStatus(http.StatusCreated)
	postPersonalTime(t, api, "2026-12-21T15:00:00+03:00", "2026-12-21T16:00:00+03:00").RequireStatus(http.StatusCreated)

	got := make([]string, 0, 3)
	for _, pt := range listPersonalTime(t, api) {
		got = append(got, pt.Start)
	}
	want := []string{
		"2026-12-21T15:00:00+03:00",
		"2026-12-22T09:00:00+03:00",
		"2026-12-22T12:00:00+03:00",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("порядок = %v, want %v", got, want)
	}
}

func TestPersonalTimeNegativeConflictWithBooking(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	postBooking(t, api, guestBooking(razborID, "2026-12-22T10:00:00+03:00")).RequireStatus(http.StatusCreated)

	postPersonalTime(t, api, "2026-12-22T10:30:00+03:00", "2026-12-22T11:30:00+03:00").
		RequireStatus(http.StatusConflict).
		RequireJSON(`{"code":"booking_conflict","message":"Это время пересекается с существующей Записью или другим Личным временем"}`)

	if got := listPersonalTime(t, api); len(got) != 0 {
		t.Fatalf("Личное время сохранилось после конфликта: %+v", got)
	}
	// Календарь и Записи не изменились: 10:00–11:00 занято Записью, 11:00–12:00 свободно.
	if slotAvailable(t, api, "konsultaciya", "2026-12-22T10:30:00+03:00") {
		t.Errorf("Слот 10:30 должен быть занят существующей Записью")
	}
	if !slotAvailable(t, api, "konsultaciya", "2026-12-22T11:00:00+03:00") {
		t.Errorf("Слот 11:00 должен быть свободен")
	}
}

func TestPersonalTimeConflictWithAnotherPersonalTime(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	postPersonalTime(t, api, "2026-12-22T10:00:00+03:00", "2026-12-22T12:00:00+03:00").
		RequireStatus(http.StatusCreated)

	postPersonalTime(t, api, "2026-12-22T11:30:00+03:00", "2026-12-22T13:00:00+03:00").
		RequireError(http.StatusConflict, "booking_conflict")
	if got := listPersonalTime(t, api); len(got) != 1 {
		t.Fatalf("список = %+v, want одно Личное время", got)
	}
}

func TestPersonalTimeValidation(t *testing.T) {
	tests := []struct {
		name       string
		start, end string
		wantFields []string
	}{
		{"пустые поля", "", "", []string{"start", "end"}},
		{"start не RFC 3339", "2026-12-22 10:00", "2026-12-22T12:00:00+03:00", []string{"start"}},
		{"end не RFC 3339", "2026-12-22T10:00:00+03:00", "завтра", []string{"end"}},
		{"оба не RFC 3339", "10:00", "12:00", []string{"start", "end"}},
		{"конец не позже начала", "2026-12-22T12:00:00+03:00", "2026-12-22T10:00:00+03:00", []string{"end"}},
		{"равные начало и конец", "2026-12-22T10:00:00+03:00", "2026-12-22T10:00:00+03:00", []string{"end"}},
		{"короче 30 минут", "2026-12-22T10:00:00+03:00", "2026-12-22T10:15:00+03:00", []string{"end"}},
		{"начало не на сетке", "2026-12-22T10:15:00+03:00", "2026-12-22T12:00:00+03:00", []string{"start"}},
		{"конец не на сетке", "2026-12-22T10:00:00+03:00", "2026-12-22T12:15:00+03:00", []string{"end"}},
		{"выходной", "2026-12-26T10:00:00+03:00", "2026-12-26T12:00:00+03:00", []string{"start", "end"}},
		{"до Рабочих часов", "2026-12-22T08:30:00+03:00", "2026-12-22T09:30:00+03:00", []string{"start"}},
		{"после Рабочих часов", "2026-12-22T17:30:00+03:00", "2026-12-22T18:30:00+03:00", []string{"end"}},
		{"через полночь на два дня", "2026-12-22T17:30:00+03:00", "2026-12-23T09:00:00+03:00", []string{"end"}},
		{"в прошлом", "2026-12-21T09:00:00+03:00", "2026-12-21T09:30:00+03:00", []string{"start"}},
		{"ровно сейчас", "2026-12-21T10:00:00+03:00", "2026-12-21T10:30:00+03:00", []string{"start"}},
		{"за окном 14 дней", "2027-01-04T10:00:00+03:00", "2027-01-04T11:00:00+03:00", []string{"start", "end"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
			apiErr := postPersonalTime(t, api, tt.start, tt.end).
				RequireError(http.StatusBadRequest, "validation_failed")
			got := make([]string, 0, len(apiErr.Fields))
			for _, f := range apiErr.Fields {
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
			if list := listPersonalTime(t, api); len(list) != 0 {
				t.Errorf("некорректное Личное время сохранилось: %+v", list)
			}
		})
	}
}

func TestPersonalTimeReportsAllFields(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	apiErr := api.Do(http.MethodPost, personalTimePath, `{}`).
		RequireError(http.StatusBadRequest, "validation_failed")
	fields := make([]string, 0, len(apiErr.Fields))
	for _, f := range apiErr.Fields {
		fields = append(fields, f.Field)
	}
	if !slices.Equal(fields, []string{"start", "end"}) {
		t.Fatalf("fields = %v, want [start end]", fields)
	}
}

// TestPersonalTimeReportsStartFormatAndEndRuleErrors — при нечитаемом start нарушения end
// всё равно возвращаются в том же ответе (спецификация #6: все нарушения полей сразу).
func TestPersonalTimeReportsStartFormatAndEndRuleErrors(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	apiErr := postPersonalTime(t, api, "not-a-date", "2026-12-26T10:00:00+03:00").
		RequireError(http.StatusBadRequest, "validation_failed")
	fields := make([]string, 0, len(apiErr.Fields))
	for _, f := range apiErr.Fields {
		fields = append(fields, f.Field)
		if f.Message == "" {
			t.Errorf("поле %s без текста ошибки", f.Field)
		}
	}
	if !slices.Contains(fields, "start") || !slices.Contains(fields, "end") {
		t.Fatalf("fields = %v, want ошибки по обоим полям start и end", fields)
	}
	if list := listPersonalTime(t, api); len(list) != 0 {
		t.Fatalf("некорректное Личное время сохранилось: %+v", list)
	}
}

func TestPersonalTimeUnknownAndMalformedBody(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Do(http.MethodPost, personalTimePath,
		`{"start":"2026-12-22T10:00:00+03:00","end":"2026-12-22T12:00:00+03:00","title":"обед"}`).
		RequireError(http.StatusBadRequest, "validation_failed")
	api.Do(http.MethodPost, personalTimePath, `{"start":`).
		RequireError(http.StatusBadRequest, "validation_failed")
	if list := listPersonalTime(t, api); len(list) != 0 {
		t.Fatalf("список = %+v, want пусто", list)
	}
}

func TestDeletePersonalTimeUnknown(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Do(http.MethodDelete, personalTimePath+"/44444444-4444-4444-8444-444444444444", "").
		RequireStatus(http.StatusNotFound).
		RequireJSON(`{"code":"not_found","message":"Личное время не найдено"}`)
}

func TestPersonalTimeNeighborScenarios(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	// Личное время встык к существующей Записи создаётся.
	postBooking(t, api, guestBooking(razborID, "2026-12-22T10:00:00+03:00")).RequireStatus(http.StatusCreated)
	postPersonalTime(t, api, "2026-12-22T11:00:00+03:00", "2026-12-22T13:00:00+03:00").
		RequireStatus(http.StatusCreated)

	// Обычная Запись на свободный Слот и Записи встык к Личному времени проходят.
	postBooking(t, api, guestBooking(razborID, "2026-12-22T09:00:00+03:00")).RequireStatus(http.StatusCreated)
	postBooking(t, api, guestBooking(razborID, "2026-12-22T13:00:00+03:00")).RequireStatus(http.StatusCreated)
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-23T10:00:00+03:00")).RequireStatus(http.StatusCreated)

	var upcoming struct {
		Bookings []bookingBody `json:"bookings"`
	}
	api.Get("/api/admin/bookings").RequireStatus(http.StatusOK).Decode(&upcoming)
	emails := make([]string, 0, len(upcoming.Bookings))
	for _, b := range upcoming.Bookings {
		emails = append(emails, b.Guest.Email)
	}
	if len(upcoming.Bookings) != 4 {
		t.Fatalf("Предстоящие встречи = %d, want 4", len(upcoming.Bookings))
	}
	for _, email := range emails {
		if !strings.Contains(email, "@example.com") {
			t.Errorf("неожиданный email в Предстоящих встречах: %q", email)
		}
	}
}

// TestPersonalTimeAndBookingRace — одновременные Записи и создание Личного времени на пересекающийся
// интервал: проходит ровно один запрос, остальные получают свой 409.
func TestPersonalTimeAndBookingRace(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	bookingBodyJSON := guestBooking(razborID, "2026-12-22T10:00:00+03:00").json(t)
	personalBodyJSON := toJSON(t, map[string]any{
		"start": "2026-12-22T10:00:00+03:00",
		"end":   "2026-12-22T11:00:00+03:00",
	})

	requests := make([]apitest.Request, 0, 20)
	for range 10 {
		requests = append(requests, apitest.Request{Method: http.MethodPost, Path: "/api/bookings", Body: bookingBodyJSON})
		requests = append(requests, apitest.Request{Method: http.MethodPost, Path: personalTimePath, Body: personalBodyJSON})
	}
	responses := api.DoConcurrentlyRequests(requests...)

	created := 0
	for _, resp := range responses {
		switch resp.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
		default:
			t.Errorf("status = %d, want 201 или 409; body = %s", resp.Status, resp.Body)
		}
	}
	if created != 1 {
		t.Errorf("успешных запросов = %d, want 1", created)
	}
	// Проигравшие получают свой код: Запись — slot_taken, Личное время — booking_conflict.
	bookings := 0
	personal := 0
	for i, resp := range responses {
		if resp.Status != http.StatusConflict {
			continue
		}
		wantCode := "slot_taken"
		if requests[i].Path == personalTimePath {
			wantCode = "booking_conflict"
			personal++
		} else {
			bookings++
		}
		resp.RequireError(http.StatusConflict, wantCode)
	}
	if bookings+personal == 0 {
		t.Errorf("никто не получил конфликт")
	}
}
