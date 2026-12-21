// Package httpstatus задаёт HTTP-статус успешного REST-ответа из gRPC-обработчика.
//
// grpc-gateway отвечает на успешный вызов 200. Обработчик, которому нужен другой статус
// (например, 201 при создании), вызывает Set; ForwardResponse в gateway выставляет его в ответ.
package httpstatus

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

// header — заголовок gRPC-метаданных, в котором статус едет от обработчика к gateway.
const header = "x-http-code"

// Set просит gateway ответить статусом code вместо 200.
func Set(ctx context.Context, code int) error {
	if err := grpc.SetHeader(ctx, metadata.Pairs(header, strconv.Itoa(code))); err != nil {
		return fmt.Errorf("set http status: %w", err)
	}
	return nil
}

// ForwardResponse — опция runtime.WithForwardResponseOption: пишет статус из Set
// и не пропускает служебный заголовок в ответ.
func ForwardResponse(ctx context.Context, w http.ResponseWriter, _ proto.Message) error {
	md, ok := runtime.ServerMetadataFromContext(ctx)
	if !ok {
		return nil
	}
	values := md.HeaderMD.Get(header)
	if len(values) == 0 {
		return nil
	}
	code, err := strconv.Atoi(values[0])
	if err != nil {
		return fmt.Errorf("http status %q: %w", values[0], err)
	}
	delete(md.HeaderMD, header)
	w.Header().Del(runtime.MetadataHeaderPrefix + header)
	w.WriteHeader(code)
	return nil
}
