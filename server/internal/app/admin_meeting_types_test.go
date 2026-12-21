package app_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
)

const createMeetingTypePath = "/api/admin/meeting-types"

type meetingTypeJSON struct {
	ID              string `json:"id"`
	Slug            string `json:"slug"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	DurationMinutes int32  `json:"durationMinutes"`
}

func TestCreateMeetingType(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	var created meetingTypeJSON
	api.Do(http.MethodPost, createMeetingTypePath,
		`{"slug":"bystryi-vopros","name":"Быстрый вопрос","description":"Один вопрос за 15 минут","durationMinutes":15}`).
		RequireStatus(http.StatusCreated).
		Decode(&created)

	if created.ID == "" {
		t.Fatal("id нового Типа встречи пуст")
	}
	want := meetingTypeJSON{
		ID: created.ID, Slug: "bystryi-vopros", Name: "Быстрый вопрос",
		Description: "Один вопрос за 15 минут", DurationMinutes: 15,
	}
	if created != want {
		t.Fatalf("created = %+v, want %+v", created, want)
	}

	api.Get("/api/meeting-types/bystryi-vopros").RequireStatus(http.StatusOK).RequireJSON(
		`{"id":"` + created.ID + `","slug":"bystryi-vopros","name":"Быстрый вопрос",` +
			`"description":"Один вопрос за 15 минут","durationMinutes":15}`)
}

// TestCreatedMeetingTypeInCatalog: новый Тип сразу в Каталоге и встаёт по длительности, затем по названию.
func TestCreatedMeetingTypeInCatalog(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Do(http.MethodPost, createMeetingTypePath,
		`{"slug":"audit","name":"Аудит","description":"","durationMinutes":30}`).
		RequireStatus(http.StatusCreated)

	var catalog struct {
		MeetingTypes []meetingTypeJSON `json:"meetingTypes"`
	}
	api.Get("/api/meeting-types").RequireStatus(http.StatusOK).Decode(&catalog)

	slugs := make([]string, 0, len(catalog.MeetingTypes))
	for _, mt := range catalog.MeetingTypes {
		slugs = append(slugs, mt.Slug)
	}
	want := []string{"audit", "vstrecha", "konsultaciya", "razbor-proekta"}
	if !slices.Equal(slugs, want) {
		t.Fatalf("Каталог = %v, want %v", slugs, want)
	}
}

func TestCreateMeetingTypeTrimsName(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	var created meetingTypeJSON
	api.Do(http.MethodPost, createMeetingTypePath,
		`{"slug":"audit","name":"  Аудит  ","description":"","durationMinutes":45}`).
		RequireStatus(http.StatusCreated).
		Decode(&created)
	if created.Name != "Аудит" {
		t.Fatalf("name = %q, want %q", created.Name, "Аудит")
	}
}

// TestCreateMeetingTypeHidesStatusHeader: статус 201 передаётся из gRPC в gateway заголовком,
// который не должен попасть в ответ REST.
func TestCreateMeetingTypeHidesStatusHeader(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	resp := api.Do(http.MethodPost, createMeetingTypePath,
		`{"slug":"audit","name":"Аудит","description":"","durationMinutes":45}`).
		RequireStatus(http.StatusCreated)
	if got := resp.Header.Values("Grpc-Metadata-X-Http-Code"); len(got) > 0 {
		t.Fatalf("служебный заголовок в ответе: Grpc-Metadata-X-Http-Code = %v", got)
	}
}

func TestCreateMeetingTypeFieldErrors(t *testing.T) {
	const (
		slugMsg        = "Только латинские буквы a-z, цифры и одиночные дефисы между ними, от 3 до 64 символов"
		nameMsg        = "Название — от 1 до 100 символов"
		descriptionMsg = "Описание — не длиннее 500 символов"
		durationMsg    = "Длительность — 15, 30, 45, 60, 90 или 120 минут"
	)
	valid := map[string]any{"slug": "audit", "name": "Аудит", "description": "", "durationMinutes": 30}

	tests := []struct {
		name    string
		field   string
		value   any
		message string
	}{
		{"слаг короче 3", "slug", "ab", slugMsg},
		{"слаг длиннее 64", "slug", strings.Repeat("a", 65), slugMsg},
		{"слаг с заглавной", "slug", "Audit", slugMsg},
		{"слаг кириллицей", "slug", "аудит", slugMsg},
		{"слаг с двойным дефисом", "slug", "au--dit", slugMsg},
		{"слаг с дефисом в конце", "slug", "audit-", slugMsg},
		{"слаг пустой", "slug", "", slugMsg},
		{"название пустое", "name", "", nameMsg},
		{"название из пробелов", "name", "   ", nameMsg},
		{"название длиннее 100", "name", strings.Repeat("я", 101), nameMsg},
		{"описание длиннее 500", "description", strings.Repeat("я", 501), descriptionMsg},
		{"длительность не из списка", "durationMinutes", 20, durationMsg},
		{"длительность 0", "durationMinutes", 0, durationMsg},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

			body := maps.Clone(valid)
			body[tt.field] = tt.value
			apiErr := api.Do(http.MethodPost, createMeetingTypePath, toJSON(t, body)).
				RequireError(http.StatusBadRequest, "validation_failed")

			want := []apitest.FieldError{{Field: tt.field, Message: tt.message}}
			if !slices.Equal(apiErr.Fields, want) {
				t.Fatalf("fields = %+v, want %+v", apiErr.Fields, want)
			}
			api.Get("/api/meeting-types/audit").RequireStatus(http.StatusNotFound)
		})
	}
}

func TestCreateMeetingTypeBoundaryLengths(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Do(http.MethodPost, createMeetingTypePath, toJSON(t, map[string]any{
		"slug": strings.Repeat("a", 64), "name": strings.Repeat("я", 100),
		"description": strings.Repeat("я", 500), "durationMinutes": 120,
	})).RequireStatus(http.StatusCreated)
	api.Do(http.MethodPost, createMeetingTypePath, toJSON(t, map[string]any{
		"slug": "abc", "name": "Я", "description": "", "durationMinutes": 15,
	})).RequireStatus(http.StatusCreated)
}

func TestCreateMeetingTypeReportsAllFields(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	apiErr := api.Do(http.MethodPost, createMeetingTypePath, `{}`).
		RequireError(http.StatusBadRequest, "validation_failed")

	fields := make([]string, 0, len(apiErr.Fields))
	for _, f := range apiErr.Fields {
		fields = append(fields, f.Field)
	}
	if want := []string{"slug", "name", "durationMinutes"}; !slices.Equal(fields, want) {
		t.Fatalf("fields = %v, want %v", fields, want)
	}
}

func TestCreateMeetingTypeSlugTaken(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Do(http.MethodPost, createMeetingTypePath,
		`{"slug":"konsultaciya","name":"Другая консультация","description":"","durationMinutes":60}`).
		RequireStatus(http.StatusConflict).
		RequireJSON(`{"code":"slug_taken","message":"Слаг уже занят другим типом встречи"}`)

	api.Get("/api/meeting-types/konsultaciya").RequireStatus(http.StatusOK).RequireJSON(
		`{"id":"22222222-2222-4222-8222-222222222222","slug":"konsultaciya","name":"Консультация",` +
			`"description":"Ответы на вопросы","durationMinutes":30}`)
}

func TestCreateMeetingTypeSameNameAllowed(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Do(http.MethodPost, createMeetingTypePath,
		`{"slug":"konsultaciya-2","name":"Консультация","description":"","durationMinutes":60}`).
		RequireStatus(http.StatusCreated)
}

func TestCreateMeetingTypeUnknownField(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Do(http.MethodPost, createMeetingTypePath,
		`{"slug":"audit","name":"Аудит","description":"","durationMinutes":30,"price":100}`).
		RequireError(http.StatusBadRequest, "validation_failed")

	api.Get("/api/meeting-types/audit").RequireStatus(http.StatusNotFound)
}

func TestCreateMeetingTypeMalformedBody(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Do(http.MethodPost, createMeetingTypePath, `{"slug":`).
		RequireError(http.StatusBadRequest, "validation_failed")
	api.Do(http.MethodPost, createMeetingTypePath,
		`{"slug":"audit","name":"Аудит","description":"","durationMinutes":"тридцать"}`).
		RequireError(http.StatusBadRequest, "validation_failed")
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(data)
}
