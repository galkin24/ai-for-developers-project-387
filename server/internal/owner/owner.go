// Package owner отдаёт и меняет профиль Владельца, к которому записываются Гости.
package owner

import (
	"context"
	"errors"
	"strings"
	"sync"
	"unicode/utf8"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
)

// ErrEmptyName означает, что у Владельца не задано имя.
var ErrEmptyName = errors.New("у владельца должно быть имя")

// Ограничения профиля Владельца.
const (
	maxNameLen = 100
	maxBioLen  = 500
)

// Тексты ошибок профиля Владельца. Поля в ошибках названы как в JSON контракта.
const (
	msgOwnerFieldsInvalid = "Проверьте поля профиля"
	msgOwnerNameInvalid   = "Имя — от 1 до 100 символов"
	msgOwnerBioTooLong    = "Описание — не длиннее 500 символов"
)

// Owner — профиль Владельца.
type Owner struct {
	Name string
	// Bio — короткое описание; пустая строка значит, что описания нет.
	Bio string
}

// Seed — начальный профиль Владельца; при перезапуске сервиса возвращается он же.
var Seed = Owner{
	Name: "Галкин Алексей",
	Bio:  "Разработчик. Помогаю с архитектурой, кодом и карьерой в IT.",
}

// Service отдаёт и меняет профиль Владельца по gRPC.
type Service struct {
	calendarv1.UnimplementedOwnerServiceServer

	mu    sync.Mutex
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
	s.mu.Lock()
	defer s.mu.Unlock()
	return &calendarv1.GetOwnerResponse{Owner: ownerToProto(s.owner)}, nil
}

// UpdateOwner меняет переданные поля профиля Владельца; неизвестные поля отклоняет gateway.
func (s *Service) UpdateOwner(
	_ context.Context, req *calendarv1.UpdateOwnerRequest,
) (*calendarv1.UpdateOwnerResponse, error) {
	patch := req.GetPatch()
	var fields []apierr.FieldError

	name := ""
	hasName := patch != nil && patch.Name != nil
	if hasName {
		name = strings.TrimSpace(patch.GetName())
		if n := utf8.RuneCountInString(name); n < 1 || n > maxNameLen {
			fields = append(fields, apierr.FieldError{Field: "name", Message: msgOwnerNameInvalid})
		}
	}

	bio := ""
	hasBio := patch != nil && patch.Bio != nil
	if hasBio {
		bio = patch.GetBio()
		if utf8.RuneCountInString(bio) > maxBioLen {
			fields = append(fields, apierr.FieldError{Field: "bio", Message: msgOwnerBioTooLong})
		}
	}

	if len(fields) > 0 {
		return nil, apierr.New(apierr.ValidationFailed, msgOwnerFieldsInvalid, fields...)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if hasName {
		s.owner.Name = name
	}
	if hasBio {
		s.owner.Bio = bio
	}
	return &calendarv1.UpdateOwnerResponse{Owner: ownerToProto(s.owner)}, nil
}

func ownerToProto(o Owner) *calendarv1.Owner {
	resp := &calendarv1.Owner{Name: o.Name}
	if o.Bio != "" {
		bio := o.Bio
		resp.Bio = &bio
	}
	return resp
}
