package booking

import (
	"context"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
)

// GetWorkingHours отдаёт текущие Рабочие часы Владельца.
func (s *Service) GetWorkingHours(
	_ context.Context, _ *calendarv1.GetWorkingHoursRequest,
) (*calendarv1.GetWorkingHoursResponse, error) {
	return &calendarv1.GetWorkingHoursResponse{WorkingHours: workingHoursToProto(s.store.GetWorkingHours())}, nil
}

// UpdateWorkingHours заменяет Рабочие часы Владельца; ошибки полей — validation_failed.
func (s *Service) UpdateWorkingHours(
	_ context.Context, req *calendarv1.UpdateWorkingHoursRequest,
) (*calendarv1.UpdateWorkingHoursResponse, error) {
	hours, err := s.store.UpdateWorkingHours(req.GetStart(), req.GetEnd())
	if err != nil {
		return nil, workingHoursError(err)
	}
	return &calendarv1.UpdateWorkingHoursResponse{WorkingHours: workingHoursToProto(hours)}, nil
}
