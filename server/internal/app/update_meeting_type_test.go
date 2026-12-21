package app_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
)

// razborJSON — Разбор проекта из testMeetingTypes без правок.
const razborJSON = `{"id":"` + razborID + `","slug":"razbor-proekta","name":"Разбор проекта",` +
	`"description":"Час на ваш код","durationMinutes":60}`

// patchMeetingType — PATCH /api/admin/meeting-types/{id}; ответ сверяется с OpenAPI.
func patchMeetingType(api *apitest.API, id, body string) *apitest.Response {
	return api.Do(http.MethodPatch, "/api/admin/meeting-types/"+id, body)
}

func TestUpdateMeetingTypeNameOnly(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	want := `{"id":"` + razborID + `","slug":"razbor-proekta","name":"Ревью кода",` +
		`"description":"Час на ваш код","durationMinutes":60}`
	patchMeetingType(api, razborID, `{"name":"Ревью кода"}`).RequireStatus(http.StatusOK).RequireJSON(want)

	api.Get("/api/meeting-types/razbor-proekta").RequireStatus(http.StatusOK).RequireJSON(want)
}

func TestUpdateMeetingTypeAllFields(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	want := `{"id":"` + konsultaciyaID + `","slug":"konsultaciya-pro","name":"Консультация PRO",` +
		`"description":"","durationMinutes":30}`
	patchMeetingType(api, konsultaciyaID,
		`{"slug":"konsultaciya-pro","name":"  Консультация PRO ","description":""}`).
		RequireStatus(http.StatusOK).RequireJSON(want)

	api.Get("/api/meeting-types/konsultaciya-pro").RequireStatus(http.StatusOK).RequireJSON(want)
}

func TestUpdateMeetingTypeEmptyBodyChangesNothing(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	patchMeetingType(api, razborID, `{}`).RequireStatus(http.StatusOK).RequireJSON(razborJSON)
}

// TestUpdateMeetingTypeSlugChange: по ADR-0001 старая ссылка после смены Слага отдаёт 404, перенаправлений нет.
func TestUpdateMeetingTypeSlugChange(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	patchMeetingType(api, razborID, `{"slug":"code-review"}`).RequireStatus(http.StatusOK)

	api.Get("/api/meeting-types/razbor-proekta").RequireError(http.StatusNotFound, "not_found")
	api.Get("/api/meeting-types/razbor-proekta/slots").RequireError(http.StatusNotFound, "not_found")
	var mt meetingTypeJSON
	api.Get("/api/meeting-types/code-review").RequireStatus(http.StatusOK).Decode(&mt)
	if mt.ID != razborID {
		t.Fatalf("id по новому Слагу = %s, want %s", mt.ID, razborID)
	}
	api.Get("/api/meeting-types/code-review/slots").RequireStatus(http.StatusOK)
}

func TestUpdateMeetingTypeOwnSlugIsNotConflict(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	patchMeetingType(api, konsultaciyaID, `{"slug":"konsultaciya","name":"Консультация+"}`).
		RequireStatus(http.StatusOK).RequireJSON(
		`{"id":"` + konsultaciyaID + `","slug":"konsultaciya","name":"Консультация+",` +
			`"description":"Ответы на вопросы","durationMinutes":30}`)
}

func TestUpdateMeetingTypeSlugTaken(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	patchMeetingType(api, razborID, `{"slug":"konsultaciya","name":"Другое имя"}`).
		RequireStatus(http.StatusConflict).
		RequireJSON(`{"code":"slug_taken","message":"Слаг уже занят другим типом встречи"}`)

	api.Get("/api/meeting-types/razbor-proekta").RequireStatus(http.StatusOK).RequireJSON(razborJSON)
}

func TestUpdateMeetingTypeUnknownFields(t *testing.T) {
	tests := []struct{ name, body string }{
		{"длительность", `{"durationMinutes":90}`},
		{"длительность вместе с названием", `{"name":"Новое","durationMinutes":90}`},
		{"id в теле", `{"id":"` + konsultaciyaID + `"}`},
		{"постороннее поле", `{"price":100}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

			patchMeetingType(api, razborID, tt.body).RequireError(http.StatusBadRequest, "validation_failed")

			api.Get("/api/meeting-types/razbor-proekta").RequireStatus(http.StatusOK).RequireJSON(razborJSON)
		})
	}
}

func TestUpdateMeetingTypeUnknownID(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	patchMeetingType(api, "44444444-4444-4444-8444-444444444444", `{"name":"Новое"}`).
		RequireStatus(http.StatusNotFound).
		RequireJSON(`{"code":"not_found","message":"Тип встречи не найден"}`)
}

func TestUpdateMeetingTypeFieldErrors(t *testing.T) {
	const (
		slugMsg        = "Только латинские буквы a-z, цифры и одиночные дефисы между ними, от 3 до 64 символов"
		nameMsg        = "Название — от 1 до 100 символов"
		descriptionMsg = "Описание — не длиннее 500 символов"
	)
	longDescription := strings.Repeat("я", 501)
	tests := []struct {
		name   string
		body   string
		fields []apitest.FieldError
	}{
		{"слаг с заглавной", `{"slug":"Razbor"}`, []apitest.FieldError{{Field: "slug", Message: slugMsg}}},
		{"слаг пустой", `{"slug":""}`, []apitest.FieldError{{Field: "slug", Message: slugMsg}}},
		{"название из пробелов", `{"name":"   "}`, []apitest.FieldError{{Field: "name", Message: nameMsg}}},
		{
			"описание длиннее 500", `{"description":"` + longDescription + `"}`,
			[]apitest.FieldError{{Field: "description", Message: descriptionMsg}},
		},
		{
			"все поля сразу", `{"slug":"a","name":"","description":"` + longDescription + `"}`,
			[]apitest.FieldError{
				{Field: "slug", Message: slugMsg}, {Field: "name", Message: nameMsg},
				{Field: "description", Message: descriptionMsg},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

			apiErr := patchMeetingType(api, razborID, tt.body).RequireError(http.StatusBadRequest, "validation_failed")

			if !slices.Equal(apiErr.Fields, tt.fields) {
				t.Fatalf("fields = %+v, want %+v", apiErr.Fields, tt.fields)
			}
			api.Get("/api/meeting-types/razbor-proekta").RequireStatus(http.StatusOK).RequireJSON(razborJSON)
		})
	}
}

// TestUpdateMeetingTypeKeepsBookingSnapshot: Запись хранит Тип встречи таким, каким он был в момент Записи.
func TestUpdateMeetingTypeKeepsBookingSnapshot(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	postBooking(t, api, guestBooking(razborID, "2026-12-22T10:00:00+03:00")).RequireStatus(http.StatusCreated)

	patchMeetingType(api, razborID, `{"slug":"code-review","name":"Ревью кода","description":"Новое описание"}`).
		RequireStatus(http.StatusOK)

	got := getUpcoming(t, api)
	if len(got) != 1 {
		t.Fatalf("bookings = %+v, want одну Запись", got)
	}
	mt := got[0].MeetingType
	if mt.ID != razborID || mt.Name != "Разбор проекта" || mt.Description != "Час на ваш код" || mt.DurationMinutes != 60 {
		t.Fatalf("meetingType = %+v, want снимок {Разбор проекта, Час на ваш код, 60}", mt)
	}
}
