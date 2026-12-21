// Package apitest поднимает приложение (gRPC + REST-gateway) в процессе теста
// и сверяет каждый ответ REST с контрактом api/generated/openapi.yaml.
package apitest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/app"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/owner"
)

// Options — начальное состояние приложения для теста. Нулевое значение — начальные данные сервера.
type Options struct {
	// MeetingTypes — Каталог. nil — начальные Типы встреч сервера, пустой срез — пустой Каталог.
	MeetingTypes []catalog.MeetingType
	// Owner — профиль Владельца. Нулевое значение — owner.Seed.
	Owner owner.Owner
	// Now — «сейчас» сервера на старте теста. Нулевое значение — DefaultNow.
	Now time.Time
	// Web — собранный фронтенд (как web/dist). nil — сервер без фронтенда, только API.
	Web fs.FS
}

// DefaultNow — «сейчас» сервера в тесте, если Options.Now не задан: понедельник 2026-12-21 10:00 по Москве.
var DefaultNow = time.Date(2026, 12, 21, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60))

// API — запущенное в процессе приложение и клиент к его REST.
type API struct {
	// Clock — часы сервера. Стоят на месте; тест сдвигает их через Advance или Set.
	Clock *clock.Fake

	t      testing.TB
	base   string
	router routers.Router
}

// Start поднимает свежие gRPC-сервер и gateway; они останавливаются по окончании теста.
func Start(t testing.TB, opts Options) *API {
	t.Helper()

	meetingTypes := opts.MeetingTypes
	if meetingTypes == nil {
		meetingTypes = catalog.SeedMeetingTypes()
	}
	catalogStore, err := catalog.NewStore(meetingTypes)
	if err != nil {
		t.Fatalf("catalog.NewStore: %v", err)
	}
	profile := opts.Owner
	if profile == (owner.Owner{}) {
		profile = owner.Seed
	}
	ownerService, err := owner.NewService(profile)
	if err != nil {
		t.Fatalf("owner.NewService: %v", err)
	}

	now := opts.Now
	if now.IsZero() {
		now = DefaultNow
	}
	fakeClock := clock.NewFake(now)

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	grpcServer := app.NewGRPCServer(catalogStore, ownerService, fakeClock)
	go func() { _ = grpcServer.Serve(lis) }()
	t.Cleanup(grpcServer.Stop)

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	handler, err := app.NewGateway(context.Background(), conn)
	if err != nil {
		t.Fatalf("gateway: %v", err)
	}
	api := New(t, app.NewHandler(handler, opts.Web))
	api.Clock = fakeClock
	return api
}

// New оборачивает произвольный REST-обработчик клиентом со сверкой ответов с OpenAPI.
func New(t testing.TB, handler http.Handler) *API {
	t.Helper()

	router, err := contractRouter()
	if err != nil {
		t.Fatalf("load OpenAPI contract: %v", err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &API{t: t, base: srv.URL, router: router}
}

// Get выполняет GET по пути из контракта и сверяет ответ с OpenAPI.
func (a *API) Get(path string) *Response {
	a.t.Helper()
	return a.Do(http.MethodGet, path, "")
}

// Do выполняет запрос с JSON-телом (пустая строка — без тела). Операция должна быть описана
// в контракте, а ответ — соответствовать её схеме и одному из объявленных статусов.
func (a *API) Do(method, path, body string) *Response {
	a.t.Helper()

	req, resp := a.send(method, path, body)
	a.validate(req, resp)
	return resp
}

// Request — один запрос для DoConcurrentlyRequests.
type Request struct {
	Method string
	Path   string
	Body   string
}

// DoConcurrently отправляет n одинаковых запросов одновременно и ждёт все ответы.
// Каждый ответ сверяется с OpenAPI так же, как в Do; порядок ответов произвольный.
func (a *API) DoConcurrently(n int, method, path, body string) []*Response {
	a.t.Helper()

	requests := make([]Request, n)
	for i := range requests {
		requests[i] = Request{Method: method, Path: path, Body: body}
	}
	return a.DoConcurrentlyRequests(requests...)
}

// DoConcurrentlyRequests отправляет разные запросы одновременно и ждёт все ответы.
// Каждый ответ сверяется с OpenAPI так же, как в Do; порядок ответов произвольный.
func (a *API) DoConcurrentlyRequests(requests ...Request) []*Response {
	a.t.Helper()

	type result struct {
		req  *http.Request
		resp *Response
		err  error
	}
	results := make([]result, len(requests))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, r := range requests {
		wg.Go(func() {
			<-start
			req, resp, err := a.trySend(r.Method, r.Path, r.Body)
			results[i] = result{req, resp, err}
		})
	}
	close(start)
	wg.Wait()

	responses := make([]*Response, 0, len(requests))
	for i, r := range results {
		if r.err != nil {
			a.t.Fatalf("%s %s: %v", requests[i].Method, requests[i].Path, r.err)
		}
		a.validate(r.req, r.resp)
		responses = append(responses, r.resp)
	}
	return responses
}

// validate сверяет ответ с операцией контракта; несоответствие останавливает тест.
func (a *API) validate(req *http.Request, resp *Response) {
	a.t.Helper()
	method, path := req.Method, req.URL.Path

	route, pathParams, err := a.router.FindRoute(req)
	if err != nil {
		a.t.Fatalf("%s %s: операции нет в OpenAPI-контракте: %v", method, path, err)
		return
	}
	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    req,
			PathParams: pathParams,
			Route:      route,
		},
		Status: resp.Status,
		Header: resp.Header,
		Body:   io.NopCloser(bytes.NewReader(resp.Body)),
		Options: &openapi3filter.Options{
			IncludeResponseStatus: true,
			MultiError:            true,
		},
	}
	if err := openapi3filter.ValidateResponse(context.Background(), input); err != nil {
		a.t.Fatalf("%s %s: ответ %d не соответствует OpenAPI: %v\nbody = %s",
			method, path, resp.Status, err, resp.Body)
	}
}

// DoOutsideContract выполняет запрос без сверки с OpenAPI: для путей и методов, которых нет в контракте.
func (a *API) DoOutsideContract(method, path, body string) *Response {
	a.t.Helper()
	_, resp := a.send(method, path, body)
	return resp
}

func (a *API) send(method, path, body string) (*http.Request, *Response) {
	a.t.Helper()
	req, resp, err := a.trySend(method, path, body)
	if err != nil {
		a.t.Fatalf("%s %s: %v", method, path, err)
	}
	return req, resp
}

// trySend выполняет запрос и читает ответ; не вызывает t.Fatalf, поэтому годится для горутин.
func (a *API) trySend(method, path, body string) (*http.Request, *Response, error) {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(a.t.Context(), method, a.base+path, reader)
	if err != nil {
		return nil, nil, fmt.Errorf("new request: %w", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = httpResp.Body.Close() }()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read body: %w", err)
	}
	return req, &Response{
		t:      a.t,
		label:  method + " " + path,
		Status: httpResp.StatusCode,
		Header: httpResp.Header,
		Body:   respBody,
	}, nil
}

// Response — ответ REST, уже прочитанный целиком.
type Response struct {
	t     testing.TB
	label string

	Status int
	Header http.Header
	Body   []byte
}

// RequireStatus останавливает тест, если статус ответа не равен want.
func (r *Response) RequireStatus(want int) *Response {
	r.t.Helper()
	if r.Status != want {
		r.t.Fatalf("%s: status = %d, want %d; body = %s", r.label, r.Status, want, r.Body)
	}
	return r
}

// RequireJSON сравнивает тело с want как JSON: порядок ключей и пробелы не важны.
func (r *Response) RequireJSON(want string) *Response {
	r.t.Helper()

	got, err := normalizeJSON(r.Body)
	if err != nil {
		r.t.Fatalf("%s: response is not JSON: %v; body = %s", r.label, err, r.Body)
	}
	wantNorm, err := normalizeJSON([]byte(want))
	if err != nil {
		r.t.Fatalf("want is not JSON: %v", err)
	}
	if got != wantNorm {
		r.t.Fatalf("%s: body =\n%s\nwant\n%s", r.label, got, wantNorm)
	}
	return r
}

// Decode разбирает JSON-тело в v.
func (r *Response) Decode(v any) {
	r.t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		r.t.Fatalf("%s: decode body: %v; body = %s", r.label, err, r.Body)
	}
}

// Error — тело ошибки по ADR-0002.
type Error struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields"`
}

// FieldError — нарушение правила одного поля.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// RequireError проверяет статус и код ошибки и возвращает тело для проверки message и fields.
func (r *Response) RequireError(status int, code string) Error {
	r.t.Helper()
	r.RequireStatus(status)
	var apiErr Error
	r.Decode(&apiErr)
	if apiErr.Code != code {
		r.t.Fatalf("%s: error code = %q, want %q; body = %s", r.label, apiErr.Code, code, r.Body)
	}
	return apiErr
}

func normalizeJSON(data []byte) (string, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return "", err
	}
	out, err := json.Marshal(v)
	return string(out), err
}

// contractRouter загружает OpenAPI-контракт один раз на процесс тестов.
var contractRouter = sync.OnceValues(func() (routers.Router, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("не удалось определить путь к пакету apitest")
	}
	path := filepath.Join(filepath.Dir(file), "..", "..", "..", "api", "generated", "openapi.yaml")

	doc, err := openapi3.NewLoader().LoadFromFile(path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		return nil, fmt.Errorf("validate %s: %w", path, err)
	}
	// Тестовый сервер слушает случайный порт, поэтому маршруты сопоставляются без учёта хоста из servers.
	doc.Servers = nil
	return gorillamux.NewRouter(doc)
})
