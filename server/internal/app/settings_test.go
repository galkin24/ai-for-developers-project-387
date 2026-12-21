package app_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/owner"
)

const (
	ownerPath        = "/api/admin/owner"
	workingHoursPath = "/api/admin/working-hours"
)

func patchOwner(api *apitest.API, body string) *apitest.Response {
	return api.Do(http.MethodPatch, ownerPath, body)
}

func putWorkingHours(api *apitest.API, body string) *apitest.Response {
	return api.Do(http.MethodPut, workingHoursPath, body)
}

func fieldNames(fields []apitest.FieldError) []string {
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.Field)
	}
	return names
}

func TestUpdateOwnerMainScenario(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Owner: testOwner})

	patchOwner(api, `{"name":"  Мария Иванова  ","bio":"Помогаю с карьерой"}`).
		RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"Мария Иванова","bio":"Помогаю с карьерой"}`)
	api.Get("/api/owner").RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"Мария Иванова","bio":"Помогаю с карьерой"}`)

	// Меняется только переданное поле.
	patchOwner(api, `{"bio":"Новое описание"}`).RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"Мария Иванова","bio":"Новое описание"}`)

	// Пустая строка очищает описание.
	patchOwner(api, `{"bio":""}`).RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"Мария Иванова"}`)
	api.Get("/api/owner").RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"Мария Иванова"}`)

	// Пустое тело ничего не меняет.
	patchOwner(api, `{}`).RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"Мария Иванова"}`)
}

func TestUpdateOwnerNegative(t *testing.T) {
	longName := strings.Repeat("я", 101)
	longBio := strings.Repeat("я", 501)
	tests := []struct {
		name       string
		body       string
		wantFields []string
	}{
		{"пустое имя", `{"name":""}`, []string{"name"}},
		{"имя из пробелов", `{"name":"   "}`, []string{"name"}},
		{"имя длиннее 100", `{"name":"` + longName + `"}`, []string{"name"}},
		{"описание длиннее 500", `{"bio":"` + longBio + `"}`, []string{"bio"}},
		{"оба поля сразу", `{"name":" ","bio":"` + longBio + `"}`, []string{"name", "bio"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{Owner: testOwner})

			apiErr := patchOwner(api, tt.body).RequireError(http.StatusBadRequest, "validation_failed")
			fields := fieldNames(apiErr.Fields)
			for _, want := range tt.wantFields {
				if !slices.Contains(fields, want) {
					t.Errorf("fields = %v, want поле %s", fields, want)
				}
			}
			for _, f := range apiErr.Fields {
				if f.Message == "" {
					t.Errorf("поле %s без текста ошибки", f.Field)
				}
			}
			api.Get("/api/owner").RequireStatus(http.StatusOK).
				RequireJSON(`{"name":"Анна Смирнова","bio":"Консультирую по Go"}`)
		})
	}

	t.Run("неизвестные поля и битый JSON", func(t *testing.T) {
		api := apitest.Start(t, apitest.Options{Owner: testOwner})
		for _, body := range []string{`{"name":"Новое","role":"admin"}`, `{"name":`} {
			patchOwner(api, body).RequireError(http.StatusBadRequest, "validation_failed")
			api.Get("/api/owner").RequireStatus(http.StatusOK).
				RequireJSON(`{"name":"Анна Смирнова","bio":"Консультирую по Go"}`)
		}
	})
}

func TestUpdateOwnerBoundariesAccepted(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Owner: testOwner})
	name100 := strings.Repeat("я", 100)
	bio500 := strings.Repeat("я", 500)
	patchOwner(api, `{"name":"`+name100+`","bio":"`+bio500+`"}`).RequireStatus(http.StatusOK)
}

func TestWorkingHoursMainScenario(t *testing.T) {
	// Понедельник 2026-12-21 10:00 по Москве.
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	api.Get(workingHoursPath).RequireStatus(http.StatusOK).
		RequireJSON(`{"start":"09:00","end":"18:00"}`)

	putWorkingHours(api, `{"start":"10:00","end":"14:00"}`).
		RequireStatus(http.StatusOK).
		RequireJSON(`{"start":"10:00","end":"14:00"}`)
	api.Get(workingHoursPath).RequireStatus(http.StatusOK).
		RequireJSON(`{"start":"10:00","end":"14:00"}`)

	cal30 := getCalendar(t, api, "konsultaciya")
	if len(cal30.Days) != 14 {
		t.Fatalf("дней = %d, want 14", len(cal30.Days))
	}
	for _, day := range cal30.Days {
		weekday := dayOfWeek(t, day.Date)
		if weekday == time.Saturday || weekday == time.Sunday {
			if len(day.Slots) != 0 {
				t.Errorf("выходной %s: %d Слотов, want 0", day.Date, len(day.Slots))
			}
			continue
		}
		if len(day.Slots) == 0 {
			t.Errorf("рабочий день %s без Слотов", day.Date)
			continue
		}
		for _, slot := range day.Slots {
			start := timeOf(t, slot.Start)
			end := timeOf(t, slot.End)
			if start < "10:00" || end > "14:00" {
				t.Errorf("Слот %s %s–%s вне 10:00–14:00", day.Date, start, end)
			}
		}
		first := day.Slots[0]
		last := day.Slots[len(day.Slots)-1]
		if day.Date == "2026-12-21" {
			// Сегодня 10:00 уже не в будущем: первый Слот 10:30.
			if timeOf(t, first.Start) != "10:30" {
				t.Errorf("сегодня первый Слот = %s, want 10:30", timeOf(t, first.Start))
			}
		} else if timeOf(t, first.Start) != "10:00" {
			t.Errorf("%s первый Слот = %s, want 10:00", day.Date, timeOf(t, first.Start))
		}
		if timeOf(t, last.Start) != "13:30" || timeOf(t, last.End) != "14:00" {
			t.Errorf("%s последний 30-минутный Слот = %s–%s, want 13:30–14:00",
				day.Date, timeOf(t, last.Start), timeOf(t, last.End))
		}
	}

	cal60 := getCalendar(t, api, "razbor-proekta")
	tuesday := cal60.Days[1]
	if tuesday.Date != "2026-12-22" {
		t.Fatalf("день 1 = %s, want 2026-12-22", tuesday.Date)
	}
	last60 := tuesday.Slots[len(tuesday.Slots)-1]
	if timeOf(t, last60.Start) != "13:00" || timeOf(t, last60.End) != "14:00" {
		t.Errorf("последний 60-минутный Слот = %s–%s, want 13:00–14:00",
			timeOf(t, last60.Start), timeOf(t, last60.End))
	}
}

func TestWorkingHoursNegative(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantFields []string
	}{
		{"короче 4 часов", `{"start":"10:00","end":"13:30"}`, []string{"end"}},
		{"начало раньше 07:00", `{"start":"06:30","end":"12:00"}`, []string{"start"}},
		{"конец позже 23:00", `{"start":"09:00","end":"23:30"}`, []string{"end"}},
		{"начало не на сетке", `{"start":"10:15","end":"14:15"}`, []string{"start"}},
		{"конец не на сетке", `{"start":"10:00","end":"14:15"}`, []string{"end"}},
		{"конец не позже начала", `{"start":"12:00","end":"10:00"}`, []string{"end"}},
		{"равные границы", `{"start":"10:00","end":"10:00"}`, []string{"end"}},
		{"неверный формат", `{"start":"9:00","end":"14-00"}`, []string{"start", "end"}},
		{"пустое тело", `{}`, []string{"start", "end"}},
		{"несколько нарушений", `{"start":"06:15","end":"23:45"}`, []string{"start", "end"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

			apiErr := putWorkingHours(api, tt.body).RequireError(http.StatusBadRequest, "validation_failed")
			fields := fieldNames(apiErr.Fields)
			for _, want := range tt.wantFields {
				if !slices.Contains(fields, want) {
					t.Errorf("fields = %v, want поле %s", fields, want)
				}
			}
			for _, f := range apiErr.Fields {
				if f.Message == "" {
					t.Errorf("поле %s без текста ошибки", f.Field)
				}
			}
			// Сохранённые Рабочие часы и Календарь не меняются.
			api.Get(workingHoursPath).RequireStatus(http.StatusOK).
				RequireJSON(`{"start":"09:00","end":"18:00"}`)
			cal := getCalendar(t, api, "konsultaciya")
			if got := timeOf(t, cal.Days[1].Slots[0].Start); got != "09:00" {
				t.Errorf("первый Слот в Календаре = %s, want 09:00", got)
			}
		})
	}

	t.Run("неизвестные поля и битый JSON", func(t *testing.T) {
		api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
		for _, body := range []string{
			`{"start":"10:00","end":"14:00","timezone":"UTC"}`,
			`{"start":`,
		} {
			putWorkingHours(api, body).RequireError(http.StatusBadRequest, "validation_failed")
			api.Get(workingHoursPath).RequireStatus(http.StatusOK).
				RequireJSON(`{"start":"09:00","end":"18:00"}`)
		}
	})

	t.Run("ровно 4 часа и допустимые границы", func(t *testing.T) {
		api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
		putWorkingHours(api, `{"start":"07:00","end":"11:00"}`).RequireStatus(http.StatusOK)
		putWorkingHours(api, `{"start":"19:00","end":"23:00"}`).RequireStatus(http.StatusOK)
	})
}

func TestWorkingHoursNeighborScenario(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})

	// До смены графика: Запись в 09:00 и Личное время в 16:00 (Консультация 30 минут).
	var created bookingBody
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T09:00:00+03:00")).
		RequireStatus(http.StatusCreated).Decode(&created)
	var pt personalTimeJSON
	postPersonalTime(t, api, "2026-12-22T16:00:00+03:00", "2026-12-22T17:00:00+03:00").
		RequireStatus(http.StatusCreated).Decode(&pt)

	// Смена графика проходит и не удаляет данные вне нового интервала.
	putWorkingHours(api, `{"start":"10:00","end":"14:00"}`).RequireStatus(http.StatusOK)

	upcoming := getUpcoming(t, api)
	if len(upcoming) != 1 || upcoming[0].ID != created.ID {
		t.Fatalf("Предстоящие встречи = %+v, want прежнюю Запись %s", upcoming, created.ID)
	}
	list := listPersonalTime(t, api)
	if len(list) != 1 || list[0] != pt {
		t.Fatalf("Личное время = %+v, want прежнее %+v", list, pt)
	}

	// Гость не видит Слотов вне 10:00–14:00.
	if got := len(getCalendar(t, api, "konsultaciya").Days[1].Slots); got != 8 {
		t.Fatalf("Слотов 22 декабря = %d, want 8", got)
	}

	// Новое Личное время вне текущих Рабочих часов отклоняется.
	apiErr := postPersonalTime(t, api, "2026-12-22T09:00:00+03:00", "2026-12-22T09:30:00+03:00").
		RequireError(http.StatusBadRequest, "validation_failed")
	if fields := fieldNames(apiErr.Fields); !slices.Contains(fields, "start") {
		t.Errorf("fields = %v, want ошибку поля start", fields)
	}
	for _, f := range apiErr.Fields {
		if strings.Contains(f.Message, "09:00") || strings.Contains(f.Message, "18:00") {
			t.Errorf("текст ошибки ссылается на старые границы: %q", f.Message)
		}
	}

	// Обычная Запись внутри нового графика работает, пересечение — нет.
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T11:00:00+03:00")).
		RequireStatus(http.StatusCreated)
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T11:00:00+03:00")).
		RequireStatus(http.StatusConflict).
		RequireJSON(`{"code":"slot_taken","message":"Это время уже занято"}`)

	// После расширения графика прежние Запись и Личное время снова занимают время.
	putWorkingHours(api, `{"start":"09:00","end":"18:00"}`).RequireStatus(http.StatusOK)
	if slotAvailable(t, api, "konsultaciya", "2026-12-22T09:00:00+03:00") {
		t.Errorf("Слот 09:00 после расширения свободен, хотя там прежняя Запись")
	}
	if slotAvailable(t, api, "konsultaciya", "2026-12-22T16:00:00+03:00") {
		t.Errorf("Слот 16:00 после расширения свободен, хотя там прежнее Личное время")
	}
	postBooking(t, api, guestBooking(konsultaciyaID, "2026-12-22T09:00:00+03:00")).
		RequireError(http.StatusConflict, "slot_taken")
}

func timeOf(t *testing.T, moment string) string {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, moment)
	if err != nil {
		t.Fatalf("разбор момента %q: %v", moment, err)
	}
	return tm.In(msk).Format("15:04")
}

func dayOfWeek(t *testing.T, date string) time.Weekday {
	t.Helper()
	tm, err := time.ParseInLocation(time.DateOnly, date, msk)
	if err != nil {
		t.Fatalf("разбор даты %q: %v", date, err)
	}
	return tm.Weekday()
}

func TestSettingsStartFromSeedOnFreshInstance(t *testing.T) {
	api := apitest.Start(t, apitest.Options{MeetingTypes: testMeetingTypes})
	api.Get("/api/owner").RequireStatus(http.StatusOK).
		RequireJSON(`{"name":"` + owner.Seed.Name + `","bio":"` + owner.Seed.Bio + `"}`)
	api.Get(workingHoursPath).RequireStatus(http.StatusOK).
		RequireJSON(`{"start":"09:00","end":"18:00"}`)
}
