// Package app собирает gRPC-сервисы и REST-gateway в одно приложение.
package app

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
	healthv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/health/v1"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/booking"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/health"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/httpstatus"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/owner"
)

// NewGRPCServer возвращает gRPC-сервер со всеми сервисами приложения.
// clk — часы сервера: из них Бронирование берёт «сейчас».
func NewGRPCServer(catalogStore *catalog.Store, ownerService *owner.Service, clk clock.Clock) *grpc.Server {
	server := grpc.NewServer()
	healthv1.RegisterHealthServiceServer(server, health.New())
	calendarv1.RegisterCatalogServiceServer(server, catalog.NewService(catalogStore))
	calendarv1.RegisterOwnerServiceServer(server, ownerService)
	calendarv1.RegisterBookingServiceServer(server, booking.NewService(catalogStore, booking.NewStore(clk)))
	return server
}

// marshaler — JSON gateway: как по умолчанию в grpc-gateway, но неизвестные поля в теле запроса
// не отбрасываются молча, а дают ошибку разбора, то есть 400 validation_failed.
var marshaler = &runtime.HTTPBodyMarshaler{
	Marshaler: &runtime.JSONPb{
		MarshalOptions:   protojson.MarshalOptions{EmitUnpopulated: true},
		UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: false},
	},
}

// NewGateway возвращает REST-обработчик, который проксирует запросы в gRPC через conn.
func NewGateway(ctx context.Context, conn *grpc.ClientConn) (http.Handler, error) {
	mux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, marshaler),
		runtime.WithErrorHandler(apierr.GatewayErrorHandler),
		runtime.WithForwardResponseOption(httpstatus.ForwardResponse),
	)
	if err := healthv1.RegisterHealthServiceHandler(ctx, mux, conn); err != nil {
		return nil, fmt.Errorf("register health gateway: %w", err)
	}
	if err := calendarv1.RegisterCatalogServiceHandler(ctx, mux, conn); err != nil {
		return nil, fmt.Errorf("register catalog gateway: %w", err)
	}
	if err := calendarv1.RegisterOwnerServiceHandler(ctx, mux, conn); err != nil {
		return nil, fmt.Errorf("register owner gateway: %w", err)
	}
	if err := calendarv1.RegisterBookingServiceHandler(ctx, mux, conn); err != nil {
		return nil, fmt.Errorf("register booking gateway: %w", err)
	}
	return mux, nil
}

// NewHandler возвращает HTTP-обработчик сервиса: /api/ уходит в gateway, остальное — собранный
// фронтенд web. Если web равен nil, весь HTTP обслуживает gateway: сервер работает без фронтенда.
func NewHandler(gateway http.Handler, web fs.FS) http.Handler {
	if web == nil {
		return gateway
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", gateway)
	mux.Handle("/", spaHandler(web))
	return mux
}
