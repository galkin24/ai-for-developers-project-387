package booking

import (
	"context"
	"errors"
	"net/http"
	"time"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/httpstatus"
)

// ListPersonalTime отдаёт всё Личное время Владельца по началу по возрастанию.
func (s *Service) ListPersonalTime(
	_ context.Context, _ *calendarv1.ListPersonalTimeRequest,
) (*calendarv1.ListPersonalTimeResponse, error) {
	list := s.store.ListPersonalTime()
	resp := &calendarv1.ListPersonalTimeResponse{
		PersonalTime: make([]*calendarv1.PersonalTime, 0, len(list)),
	}
	for _, pt := range list {
		resp.PersonalTime = append(resp.PersonalTime, personalTimeToProto(pt))
	}
	return resp, nil
}

// CreatePersonalTime создаёт Личное время; REST отвечает 201.
// Сначала проверяется формат моментов, затем правила интервала и пересечения под блокировкой Store.
func (s *Service) CreatePersonalTime(
	ctx context.Context, req *calendarv1.CreatePersonalTimeRequest,
) (*calendarv1.CreatePersonalTimeResponse, error) {
	start, startErr := time.Parse(time.RFC3339, req.GetStart())
	end, endErr := time.Parse(time.RFC3339, req.GetEnd())
	var (
		fields           []apierr.FieldError
		startPtr, endPtr *time.Time
	)
	if startErr != nil {
		fields = append(fields, apierr.FieldError{Field: "start", Message: msgPersonalTimeStartInvalid})
	} else {
		startPtr = &start
	}
	if endErr != nil {
		fields = append(fields, apierr.FieldError{Field: "end", Message: msgPersonalTimeEndInvalid})
	} else {
		endPtr = &end
	}

	pt, err := s.store.createPersonalTime(startPtr, endPtr, fields)
	if err != nil {
		return nil, personalTimeError(err)
	}

	if err := httpstatus.Set(ctx, http.StatusCreated); err != nil {
		return nil, err
	}
	return &calendarv1.CreatePersonalTimeResponse{PersonalTime: personalTimeToProto(pt)}, nil
}

// DeletePersonalTime удаляет Личное время; REST отвечает 204 без тела.
func (s *Service) DeletePersonalTime(
	ctx context.Context, req *calendarv1.DeletePersonalTimeRequest,
) (*calendarv1.DeletePersonalTimeResponse, error) {
	err := s.store.DeletePersonalTime(req.GetId())
	switch {
	case errors.Is(err, ErrPersonalTimeNotFound):
		return nil, apierr.NotFound(msgPersonalTimeNotFound)
	case err != nil:
		return nil, err
	}

	if err := httpstatus.Set(ctx, http.StatusNoContent); err != nil {
		return nil, err
	}
	return &calendarv1.DeletePersonalTimeResponse{}, nil
}

func personalTimeError(err error) error {
	var invalid *PersonalTimeInvalidError
	switch {
	case errors.As(err, &invalid):
		return apierr.New(apierr.ValidationFailed, msgPersonalTimeFieldsInvalid, invalid.Fields...)
	case errors.Is(err, ErrPersonalTimeConflict):
		return apierr.New(apierr.BookingConflict, msgPersonalTimeConflict)
	default:
		return err
	}
}

func personalTimeToProto(pt PersonalTime) *calendarv1.PersonalTime {
	return &calendarv1.PersonalTime{
		Id:    pt.ID,
		Start: formatMoment(pt.Start),
		End:   formatMoment(pt.End),
	}
}
