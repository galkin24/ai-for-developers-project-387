package catalog

import (
	"context"
	"errors"
	"net/http"
	"uuid"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/httpstatus"
)

// Service отдаёт Каталог Типов встреч по gRPC.
type Service struct {
	calendarv1.UnimplementedCatalogServiceServer

	store *Store
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func (s *Service) ListMeetingTypes(
	context.Context, *calendarv1.ListMeetingTypesRequest,
) (*calendarv1.ListMeetingTypesResponse, error) {
	meetingTypes := s.store.MeetingTypes()

	resp := &calendarv1.ListMeetingTypesResponse{
		MeetingTypes: make([]*calendarv1.MeetingType, 0, len(meetingTypes)),
	}
	for _, mt := range meetingTypes {
		resp.MeetingTypes = append(resp.MeetingTypes, toProto(mt))
	}
	return resp, nil
}

func (s *Service) GetMeetingType(
	_ context.Context, req *calendarv1.GetMeetingTypeRequest,
) (*calendarv1.GetMeetingTypeResponse, error) {
	mt, ok := s.store.MeetingTypeBySlug(req.GetSlug())
	if !ok {
		return nil, NotFoundError()
	}
	return &calendarv1.GetMeetingTypeResponse{MeetingType: toProto(mt)}, nil
}

// CreateMeetingType создаёт Тип встречи (раздел Владельца); REST отвечает 201.
// Нарушения полей — validation_failed со всеми полями сразу, занятый Слаг — slug_taken.
func (s *Service) CreateMeetingType(
	ctx context.Context, req *calendarv1.CreateMeetingTypeRequest,
) (*calendarv1.CreateMeetingTypeResponse, error) {
	mt := MeetingType{
		Slug:            req.GetSlug(),
		Name:            normalizeName(req.GetName()),
		Description:     req.GetDescription(),
		DurationMinutes: req.GetDurationMinutes(),
	}
	if err := validationError(
		checkSlug(mt.Slug), checkName(mt.Name), checkDescription(mt.Description), checkDuration(mt.DurationMinutes),
	); err != nil {
		return nil, err
	}

	mt.ID = uuid.NewV4().String()
	if err := s.store.Add(mt); err != nil {
		if errors.Is(err, ErrDuplicateSlug) {
			return nil, apierr.New(apierr.SlugTaken, msgSlugTaken)
		}
		return nil, err
	}

	if err := httpstatus.Set(ctx, http.StatusCreated); err != nil {
		return nil, err
	}
	return &calendarv1.CreateMeetingTypeResponse{MeetingType: toProto(mt)}, nil
}

// UpdateMeetingType правит у Типа встречи переданные поля из Слага, названия и описания.
// Проверки те же, что при создании, но только у переданных полей; свой текущий Слаг — не конфликт.
func (s *Service) UpdateMeetingType(
	_ context.Context, req *calendarv1.UpdateMeetingTypeRequest,
) (*calendarv1.UpdateMeetingTypeResponse, error) {
	body := req.GetPatch()
	var (
		patch  Patch
		checks []*apierr.FieldError
	)
	if body.Slug != nil {
		patch.Slug = body.Slug
		checks = append(checks, checkSlug(*patch.Slug))
	}
	if body.Name != nil {
		name := normalizeName(body.GetName())
		patch.Name = &name
		checks = append(checks, checkName(name))
	}
	if body.Description != nil {
		patch.Description = body.Description
		checks = append(checks, checkDescription(*patch.Description))
	}
	if err := validationError(checks...); err != nil {
		return nil, err
	}

	mt, err := s.store.Update(req.GetId(), patch)
	switch {
	case errors.Is(err, ErrNotFound):
		return nil, NotFoundError()
	case errors.Is(err, ErrDuplicateSlug):
		return nil, apierr.New(apierr.SlugTaken, msgSlugTaken)
	case err != nil:
		return nil, err
	}
	return &calendarv1.UpdateMeetingTypeResponse{MeetingType: toProto(mt)}, nil
}

func toProto(mt MeetingType) *calendarv1.MeetingType {
	return &calendarv1.MeetingType{
		Id:              mt.ID,
		Slug:            mt.Slug,
		Name:            mt.Name,
		Description:     mt.Description,
		DurationMinutes: mt.DurationMinutes,
	}
}
