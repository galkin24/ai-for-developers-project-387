// Package owner отдаёт профиль Владельца, к которому записываются Гости.
package owner

import (
	"context"
	"errors"
	"strings"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
)

// ErrEmptyName означает, что у Владельца не задано имя.
var ErrEmptyName = errors.New("у владельца должно быть имя")

// Owner — профиль Владельца.
type Owner struct {
	Name string
	// Bio — короткое описание; пустая строка значит, что описания нет.
	Bio string
}

// Seed — начальный профиль Владельца, пока его нельзя менять в админке.
var Seed = Owner{
	Name: "Галкин Алексей",
	Bio:  "Разработчик. Помогаю с архитектурой, кодом и карьерой в IT.",
}

// Service отдаёт профиль Владельца по gRPC.
type Service struct {
	calendarv1.UnimplementedOwnerServiceServer

	owner Owner
}

// NewService создаёт сервис и проверяет, что у Владельца есть имя.
func NewService(owner Owner) (*Service, error) {
	if strings.TrimSpace(owner.Name) == "" {
		return nil, ErrEmptyName
	}
	return &Service{owner: owner}, nil
}

func (s *Service) GetOwner(context.Context, *calendarv1.GetOwnerRequest) (*calendarv1.GetOwnerResponse, error) {
	resp := &calendarv1.Owner{Name: s.owner.Name}
	if s.owner.Bio != "" {
		bio := s.owner.Bio
		resp.Bio = &bio
	}
	return &calendarv1.GetOwnerResponse{Owner: resp}, nil
}
