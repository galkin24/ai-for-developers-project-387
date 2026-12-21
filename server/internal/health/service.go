package health

import (
	"context"

	healthv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/health/v1"
)

// Service отвечает на проверку работоспособности.
type Service struct {
	healthv1.UnimplementedHealthServiceServer
}

func New() *Service {
	return &Service{}
}

func (s *Service) GetHealth(context.Context, *healthv1.GetHealthRequest) (*healthv1.GetHealthResponse, error) {
	return &healthv1.GetHealthResponse{Status: "ok"}, nil
}
