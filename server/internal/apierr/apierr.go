// Package apierr задаёт ошибки API по ADR-0002: {code, message, fields?}.
//
// gRPC-сервисы возвращают ошибки через New или NotFound: код ADR-0002 едет в деталях
// статуса (ErrorInfo.Reason), ошибки полей — в BadRequest. GatewayErrorHandler собирает
// из статуса REST-ответ с нужным HTTP-статусом вместо формата grpc-gateway по умолчанию.
package apierr

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/protoadapt"
)

// Code — машинный код ошибки из контракта (ErrorCode в api/main.tsp).
type Code string

const (
	ValidationFailed Code = "validation_failed"
	NotFoundCode     Code = "not_found"
	SlotTaken        Code = "slot_taken"
	BookingConflict  Code = "booking_conflict"
	SlugTaken        Code = "slug_taken"
	Internal         Code = "internal"
)

// domain помечает ErrorInfo, выпущенные этим пакетом.
const domain = "calendar"

type kind struct {
	grpc codes.Code
	http int
}

var kinds = map[Code]kind{
	ValidationFailed: {codes.InvalidArgument, http.StatusBadRequest},
	NotFoundCode:     {codes.NotFound, http.StatusNotFound},
	SlotTaken:        {codes.AlreadyExists, http.StatusConflict},
	BookingConflict:  {codes.AlreadyExists, http.StatusConflict},
	SlugTaken:        {codes.AlreadyExists, http.StatusConflict},
	Internal:         {codes.Internal, http.StatusInternalServerError},
}

// FieldError — нарушение правила одного поля запроса.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// New возвращает gRPC-ошибку с кодом ADR-0002, текстом по-русски и ошибками полей.
func New(code Code, message string, fields ...FieldError) error {
	k, ok := kinds[code]
	if !ok {
		k = kinds[Internal]
	}
	st := status.New(k.grpc, message)
	details := []protoadapt.MessageV1{&errdetails.ErrorInfo{Reason: string(code), Domain: domain}}
	if len(fields) > 0 {
		violations := make([]*errdetails.BadRequest_FieldViolation, 0, len(fields))
		for _, f := range fields {
			violations = append(violations, &errdetails.BadRequest_FieldViolation{
				Field: f.Field, Description: f.Message,
			})
		}
		details = append(details, &errdetails.BadRequest{FieldViolations: violations})
	}
	withDetails, err := st.WithDetails(details...)
	if err != nil {
		return st.Err()
	}
	return withDetails.Err()
}

// NotFound — 404 not_found с текстом по-русски.
func NotFound(message string) error {
	return New(NotFoundCode, message)
}

// body — тело ошибки REST по ADR-0002.
type body struct {
	Code    Code         `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

// GatewayErrorHandler — runtime.ErrorHandlerFunc для grpc-gateway: пишет ошибку в формате ADR-0002.
// Ошибки без кода ADR-0002 (маршрутизация gateway, разбор тела, паники) сводятся к общим кодам.
func GatewayErrorHandler(
	ctx context.Context, _ *runtime.ServeMux, _ runtime.Marshaler,
	w http.ResponseWriter, r *http.Request, err error,
) {
	httpStatus, b := fromStatus(status.Convert(err))
	if httpStatus == http.StatusInternalServerError {
		slog.ErrorContext(ctx, "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(b)
}

func fromStatus(st *status.Status) (int, body) {
	var b body
	for _, d := range st.Details() {
		switch d := d.(type) {
		case *errdetails.ErrorInfo:
			if d.GetDomain() == domain {
				b.Code = Code(d.GetReason())
			}
		case *errdetails.BadRequest:
			for _, v := range d.GetFieldViolations() {
				b.Fields = append(b.Fields, FieldError{Field: v.GetField(), Message: v.GetDescription()})
			}
		}
	}
	if k, ok := kinds[b.Code]; ok {
		b.Message = st.Message()
		return k.http, b
	}

	// Ошибка не из этого пакета: текст gateway или gRPC не показываем, он не по-русски.
	switch st.Code() {
	case codes.NotFound, codes.Unimplemented:
		return http.StatusNotFound, body{Code: NotFoundCode, Message: "Не найдено"}
	case codes.InvalidArgument:
		return http.StatusBadRequest, body{Code: ValidationFailed, Message: "Некорректный запрос"}
	default:
		return http.StatusInternalServerError, body{Code: Internal, Message: "Внутренняя ошибка сервера"}
	}
}
