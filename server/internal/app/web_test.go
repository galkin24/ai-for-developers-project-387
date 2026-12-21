package app_test

import (
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/apitest"
)

// testWeb — собранный фронтенд в миниатюре: index.html и ассет Vite.
var testWeb = fstest.MapFS{
	"index.html":          {Data: []byte(`<!doctype html><title>Календарь</title><div id="app"></div>`)},
	"assets/index-a1.js":  {Data: []byte("console.log('app')")},
	"assets/index-b2.css": {Data: []byte("body{}")},
}

func requireBody(t *testing.T, resp *apitest.Response, wantSubstr string) {
	t.Helper()
	if !strings.Contains(string(resp.Body), wantSubstr) {
		t.Fatalf("body = %q, want substring %q", resp.Body, wantSubstr)
	}
}

func TestWebServesIndexAtRoot(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Web: testWeb})

	resp := api.DoOutsideContract(http.MethodGet, "/", "").RequireStatus(http.StatusOK)
	requireBody(t, resp, `<div id="app">`)
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("Content-Type = %q, want text/html", ct)
	}
}

// TestWebFallsBackToIndexForSPARoutes: маршруты Vue Router открываются по прямой ссылке и после перезагрузки.
func TestWebFallsBackToIndexForSPARoutes(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Web: testWeb})

	for _, path := range []string{"/book/konsultaciya", "/admin", "/admin/meeting-types"} {
		resp := api.DoOutsideContract(http.MethodGet, path, "").RequireStatus(http.StatusOK)
		requireBody(t, resp, `<div id="app">`)
	}
}

// TestWebDoesNotInterceptAPI: фолбэк SPA не отдаёт index.html вместо ответов и ошибок API (ADR-0002).
func TestWebDoesNotInterceptAPI(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Web: testWeb})

	api.Get("/api/health").RequireStatus(http.StatusOK).RequireJSON(`{"status":"ok"}`)
	api.DoOutsideContract(http.MethodGet, "/api/nope", "").
		RequireStatus(http.StatusNotFound).
		RequireJSON(`{"code":"not_found","message":"Не найдено"}`)
	api.DoOutsideContract(http.MethodGet, "/api", "").
		RequireStatus(http.StatusNotFound).
		RequireJSON(`{"code":"not_found","message":"Не найдено"}`)
}

func TestWebServesAssets(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Web: testWeb})

	resp := api.DoOutsideContract(http.MethodGet, "/assets/index-a1.js", "").RequireStatus(http.StatusOK)
	requireBody(t, resp, "console.log('app')")
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("Content-Type = %q, want javascript", ct)
	}
}

// TestWebMissingAssetIsNotFound: устаревший ассет после деплоя — 404, а не index.html под видом скрипта.
func TestWebMissingAssetIsNotFound(t *testing.T) {
	api := apitest.Start(t, apitest.Options{Web: testWeb})

	api.DoOutsideContract(http.MethodGet, "/assets/index-old.js", "").RequireStatus(http.StatusNotFound)
}
