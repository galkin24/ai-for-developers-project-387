package apitest_test

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
)

// recorder — testing.TB, который запоминает Fatalf вместо провала настоящего теста.
type recorder struct {
	testing.TB

	mu     sync.Mutex
	failed []string
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.mu.Lock()
	r.failed = append(r.failed, fmt.Sprintf(format, args...))
	r.mu.Unlock()
	runtime.Goexit()
}

// run выполняет request с подставным TB и возвращает сообщения о провале.
func run(t *testing.T, handler http.Handler, request func(api *apitest.API)) []string {
	t.Helper()

	rec := &recorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		request(apitest.New(rec, handler))
	}()
	<-done
	return rec.failed
}

func respond(status int, body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
}

func TestResponseMatchingContractPasses(t *testing.T) {
	failed := run(t, respond(http.StatusOK, `{"name":"Анна"}`), func(api *apitest.API) {
		api.Get("/api/owner").RequireStatus(http.StatusOK)
	})

	if len(failed) != 0 {
		t.Fatalf("failed = %q, want no failures", failed)
	}
}

func TestContractViolationsFailTheTest(t *testing.T) {
	tests := []struct {
		name    string
		handler http.Handler
		path    string
		want    string
	}{
		{
			name:    "поле не того типа",
			handler: respond(http.StatusOK, `{"name":42}`),
			path:    "/api/owner",
			want:    "не соответствует OpenAPI",
		},
		{
			name:    "нет обязательного поля",
			handler: respond(http.StatusOK, `{"bio":"…"}`),
			path:    "/api/owner",
			want:    "не соответствует OpenAPI",
		},
		{
			name:    "ошибка не в формате ADR-0002",
			handler: respond(http.StatusNotFound, `{"code":5,"message":"Not Found","details":[]}`),
			path:    "/api/meeting-types/net-takogo",
			want:    "не соответствует OpenAPI",
		},
		{
			name:    "статус не объявлен в контракте",
			handler: respond(http.StatusInternalServerError, `{"code":"internal","message":"Ошибка"}`),
			path:    "/api/meeting-types/znakomstvo",
			want:    "не соответствует OpenAPI",
		},
		{
			name:    "операции нет в контракте",
			handler: respond(http.StatusOK, `{}`),
			path:    "/api/no-such-route",
			want:    "операции нет в OpenAPI-контракте",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			failed := run(t, tt.handler, func(api *apitest.API) { api.Get(tt.path) })

			if len(failed) != 1 || !strings.Contains(failed[0], tt.want) {
				t.Fatalf("failed = %q, want one failure containing %q", failed, tt.want)
			}
		})
	}
}

func TestStartUsesFakeClockAtGivenMoment(t *testing.T) {
	now := time.Date(2026, 12, 23, 17, 45, 0, 0, time.UTC)
	api := apitest.Start(t, apitest.Options{Now: now})

	if got := api.Clock.Now(); !got.Equal(now) {
		t.Fatalf("Clock.Now() = %v, want %v", got, now)
	}
	api.Clock.Advance(15 * time.Minute)
	if got, want := api.Clock.Now(), time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("Clock.Now() after Advance = %v, want %v", got, want)
	}
}

func TestStartDefaultsToFixedMoment(t *testing.T) {
	api := apitest.Start(t, apitest.Options{})

	// Понедельник 2026-12-21 10:00 по Москве.
	want := time.Date(2026, 12, 21, 7, 0, 0, 0, time.UTC)
	if got := api.Clock.Now(); !got.Equal(want) {
		t.Fatalf("Clock.Now() = %v, want %v", got, want)
	}
	if !apitest.DefaultNow.Equal(want) {
		t.Fatalf("DefaultNow = %v, want %v", apitest.DefaultNow, want)
	}
}
