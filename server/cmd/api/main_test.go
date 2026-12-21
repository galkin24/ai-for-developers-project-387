package main

import (
	"context"
	"strings"
	"testing"
)

// TestHTTPPort: хостинг (Render, проверка Хекслета) задаёт порт через PORT, HTTP_PORT — запасной для разработки.
func TestHTTPPort(t *testing.T) {
	tests := []struct {
		name, port, httpPort, want string
	}{
		{name: "PORT wins", port: "10000", httpPort: "8081", want: "10000"},
		{name: "HTTP_PORT without PORT", httpPort: "8081", want: "8081"},
		{name: "default", want: "8080"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.port)
			t.Setenv("HTTP_PORT", tt.httpPort)

			if got := httpPort(); got != tt.want {
				t.Fatalf("httpPort() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRunStopsOnWebDirWithoutIndex: опечатка в WEB_DIR видна сразу при запуске, а не 404 на каждой странице.
func TestRunStopsOnWebDirWithoutIndex(t *testing.T) {
	t.Setenv("WEB_DIR", t.TempDir())
	t.Setenv("PORT", "0")
	t.Setenv("GRPC_PORT", "0")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := run(ctx)
	if err == nil {
		t.Fatal("run: want error for WEB_DIR without index.html")
	}
	if !strings.Contains(err.Error(), "WEB_DIR") {
		t.Fatalf("error %q should name WEB_DIR", err)
	}
}

func TestRunStopsOnInvalidAppNow(t *testing.T) {
	t.Setenv("APP_NOW", "завтра в десять")
	t.Setenv("HTTP_PORT", "0")
	t.Setenv("GRPC_PORT", "0")
	// Отменённый контекст: если run всё же запустит сервер, он сразу остановится, а не повесит тест.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := run(ctx)
	if err == nil {
		t.Fatal("run: want error for invalid APP_NOW")
	}
	if !strings.Contains(err.Error(), "APP_NOW") {
		t.Fatalf("error %q should name APP_NOW", err)
	}
}
