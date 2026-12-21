package app_test

import (
	"net/http"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/owner"
)

var testOwner = owner.Owner{Name: "Анна Смирнова", Bio: "Консультирую по Go"}

var testMeetingTypes = []catalog.MeetingType{
	{
		ID: "33333333-3333-4333-8333-333333333333", Slug: "razbor-proekta",
		Name: "Разбор проекта", Description: "Час на ваш код", DurationMinutes: 60,
	},
	{
		ID: "22222222-2222-4222-8222-222222222222", Slug: "konsultaciya",
		Name: "Консультация", Description: "Ответы на вопросы", DurationMinutes: 30,
	},
	{
		ID: "11111111-1111-4111-8111-111111111111", Slug: "vstrecha",
		Name: "Встреча", Description: "", DurationMinutes: 30,
	},
}

func TestHealth(t *testing.T) {
	api := apitest.Start(t, apitest.Options{})

	api.Get("/api/health").RequireStatus(http.StatusOK).RequireJSON(`{"status":"ok"}`)
}

func TestListMeetingTypes(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Get("/api/meeting-types").RequireStatus(http.StatusOK).RequireJSON(`{"meetingTypes":[` +
		`{"id":"11111111-1111-4111-8111-111111111111","slug":"vstrecha","name":"Встреча","description":"","durationMinutes":30},` +
		`{"id":"22222222-2222-4222-8222-222222222222","slug":"konsultaciya","name":"Консультация","description":"Ответы на вопросы","durationMinutes":30},` +
		`{"id":"33333333-3333-4333-8333-333333333333","slug":"razbor-proekta","name":"Разбор проекта","description":"Час на ваш код","durationMinutes":60}` +
		`]}`)
}

func TestListMeetingTypesEmpty(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: []catalog.MeetingType{}})

	api.Get("/api/meeting-types").RequireStatus(http.StatusOK).RequireJSON(`{"meetingTypes":[]}`)
}

func TestGetMeetingTypeBySlug(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Get("/api/meeting-types/konsultaciya").RequireStatus(http.StatusOK).RequireJSON(
		`{"id":"22222222-2222-4222-8222-222222222222","slug":"konsultaciya","name":"Консультация",` +
			`"description":"Ответы на вопросы","durationMinutes":30}`)
}

func TestGetMeetingTypeWithEmptyDescription(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Get("/api/meeting-types/vstrecha").RequireStatus(http.StatusOK).RequireJSON(
		`{"id":"11111111-1111-4111-8111-111111111111","slug":"vstrecha","name":"Встреча",` +
			`"description":"","durationMinutes":30}`)
}

func TestGetMeetingTypeUnknownSlug(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Get("/api/meeting-types/net-takogo").
		RequireStatus(http.StatusNotFound).
		RequireJSON(`{"code":"not_found","message":"Тип встречи не найден"}`)
}

// TestUnknownRouteUsesErrorFormat проверяет, что и ошибки маршрутизации gateway приходят в формате ADR-0002.
func TestUnknownRouteUsesErrorFormat(t *testing.T) {
	api := apitest.Start(t, apitest.Options{})

	api.DoOutsideContract(http.MethodGet, "/api/no-such-route", "").
		RequireStatus(http.StatusNotFound).
		RequireJSON(`{"code":"not_found","message":"Не найдено"}`)
}

func TestGetOwner(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Owner: testOwner})

	api.Get("/api/owner").RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"Анна Смирнова","bio":"Консультирую по Go"}`)
}

func TestGetOwnerWithoutBio(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Owner: owner.Owner{Name: "Анна Смирнова"}})

	api.Get("/api/owner").RequireStatus(http.StatusOK).RequireJSON(`{"name":"Анна Смирнова"}`)
}

// TestSeedData проверяет начальные данные так, как их видит Гость сразу после запуска сервера.
func TestSeedData(t *testing.T) {
	api := apitest.Start(t, apitest.Options{})

	api.Get("/api/meeting-types").RequireStatus(http.StatusOK).RequireJSON(`{"meetingTypes":[` +
		`{"id":"0b6f3a52-6c1e-4d2a-9f0e-6a1d2c3b4e51","slug":"znakomstvo","name":"Знакомство",` +
		`"description":"Короткий звонок, чтобы познакомиться и понять, чем я могу помочь.","durationMinutes":15},` +
		`{"id":"5d2c8e71-3a4b-4f6c-8e9d-1b2a3c4d5e62","slug":"konsultaciya","name":"Консультация",` +
		`"description":"Разберём ваш вопрос и наметим, что делать дальше.","durationMinutes":30},` +
		`{"id":"9a7e4f13-8b2c-4d5e-a6f7-2c3d4e5f6a73","slug":"razbor-proekta","name":"Разбор проекта",` +
		`"description":"Подробно пройдёмся по вашему проекту: архитектура, код, планы.","durationMinutes":60}` +
		`]}`)
	api.Get("/api/owner").RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"Галкин Алексей","bio":"Разработчик. Помогаю с архитектурой, кодом и карьерой в IT."}`)
}
