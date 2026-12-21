package booking

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	calendarv1 "github.com/galkin24/ai-for-developers-project-386/server/gen/calendar/v1"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/apierr"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/httpstatus"
)

// Service отдаёт Бронирование по gRPC: находит Тип встречи в Каталоге и передаёт его в Store.
type Service struct {
	calendarv1.UnimplementedBookingServiceServer

	catalog *catalog.Store
	store   *Store
}

func NewService(catalogStore *catalog.Store, store *Store) *Service {
	return &Service{catalog: catalogStore, store: store}
}

func (s *Service) GetCalendar(
	_ context.Context, req *calendarv1.GetCalendarRequest,
) (*calendarv1.GetCalendarResponse, error) {
	mt, ok := s.catalog.MeetingTypeBySlug(req.GetSlug())
	if !ok {
		return nil, catalog.NotFoundError()
	}
	return &calendarv1.GetCalendarResponse{Calendar: calendarToProto(s.store.Calendar(mt))}, nil
}

// CreateBooking создаёт Запись Гостя; REST отвечает 201.
// Сначала проверяются поля запроса (все нарушения сразу), затем Тип встречи, затем Слот.
func (s *Service) CreateBooking(
	ctx context.Context, req *calendarv1.CreateBookingRequest,
) (*calendarv1.CreateBookingResponse, error) {
	guest := Guest{
		Name:    strings.TrimSpace(req.GetName()),
		Email:   strings.TrimSpace(req.GetEmail()),
		Comment: req.GetComment(),
	}
	start, startErr := time.Parse(time.RFC3339, req.GetStart())
	fields := checkGuest(guest)
	if startErr != nil {
		fields = append(fields, apierr.FieldError{Field: "start", Message: msgStartInvalid})
	}
	if len(fields) > 0 {
		return nil, apierr.New(apierr.ValidationFailed, msgFieldsInvalid, fields...)
	}

	mt, ok := s.catalog.MeetingTypeByID(req.GetMeetingTypeId())
	if !ok {
		return nil, catalog.NotFoundError()
	}

	b, err := s.store.Create(mt, start, guest)
	switch {
	case errors.Is(err, ErrNotSlot):
		return nil, apierr.New(apierr.ValidationFailed, msgFieldsInvalid,
			apierr.FieldError{Field: "start", Message: msgStartNotSlot})
	case errors.Is(err, ErrSlotTaken):
		return nil, apierr.New(apierr.SlotTaken, msgSlotTaken)
	case err != nil:
		return nil, err
	}

	if err := httpstatus.Set(ctx, http.StatusCreated); err != nil {
		return nil, err
	}
	return &calendarv1.CreateBookingResponse{Booking: bookingToProto(b)}, nil
}

// ListUpcomingBookings отдаёт Предстоящие встречи Владельца.
func (s *Service) ListUpcomingBookings(
	_ context.Context, _ *calendarv1.ListUpcomingBookingsRequest,
) (*calendarv1.ListUpcomingBookingsResponse, error) {
	upcoming := s.store.Upcoming()
	bookings := make([]*calendarv1.Booking, 0, len(upcoming))
	for _, b := range upcoming {
		bookings = append(bookings, bookingToProto(b))
	}
	return &calendarv1.ListUpcomingBookingsResponse{Bookings: bookings}, nil
}

const (
	maxNameLen    = 100
	maxEmailLen   = 254
	maxCommentLen = 500
)

// Тексты ошибок Записи. Поля в ошибках названы как в JSON контракта.
const (
	msgFieldsInvalid = "Проверьте поля Записи"
	msgStartInvalid  = "Начало должно быть моментом в формате RFC 3339"
	msgStartNotSlot  = "Это время нельзя выбрать: выберите Слот из Календаря"
	msgNameRequired  = "Укажите имя"
	msgEmailRequired = "Укажите email"
	msgEmailInvalid  = "Email должен быть вида name@example.com"
	msgSlotTaken     = "Это время уже занято"
)

var (
	msgNameTooLong    = fmt.Sprintf("Имя не длиннее %d символов", maxNameLen)
	msgEmailTooLong   = fmt.Sprintf("Email не длиннее %d символов", maxEmailLen)
	msgCommentTooLong = fmt.Sprintf("Комментарий не длиннее %d символов", maxCommentLen)
)

// checkGuest проверяет поля Гостя по правилам Записи; длины считаются в символах.
func checkGuest(g Guest) []apierr.FieldError {
	var fields []apierr.FieldError
	switch n := utf8.RuneCountInString(g.Name); {
	case n == 0:
		fields = append(fields, apierr.FieldError{Field: "name", Message: msgNameRequired})
	case n > maxNameLen:
		fields = append(fields, apierr.FieldError{Field: "name", Message: msgNameTooLong})
	}
	switch {
	case g.Email == "":
		fields = append(fields, apierr.FieldError{Field: "email", Message: msgEmailRequired})
	case utf8.RuneCountInString(g.Email) > maxEmailLen:
		fields = append(fields, apierr.FieldError{Field: "email", Message: msgEmailTooLong})
	case !validEmail(g.Email):
		fields = append(fields, apierr.FieldError{Field: "email", Message: msgEmailInvalid})
	}
	if utf8.RuneCountInString(g.Comment) > maxCommentLen {
		fields = append(fields, apierr.FieldError{Field: "comment", Message: msgCommentTooLong})
	}
	return fields
}

// validEmail — ровно один @, непустое имя до него и точка внутри домена.
func validEmail(email string) bool {
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || strings.Contains(domain, "@") {
		return false
	}
	dot := strings.Index(domain, ".")
	return dot > 0 && dot < len(domain)-1
}

func bookingToProto(b Booking) *calendarv1.Booking {
	guest := &calendarv1.Guest{Name: b.Guest.Name, Email: b.Guest.Email}
	if b.Guest.Comment != "" {
		guest.Comment = &b.Guest.Comment
	}
	return &calendarv1.Booking{
		Id: b.ID,
		MeetingType: &calendarv1.BookingMeetingType{
			Id:              b.MeetingType.ID,
			Name:            b.MeetingType.Name,
			Description:     b.MeetingType.Description,
			DurationMinutes: b.MeetingType.DurationMinutes,
		},
		Start:     formatMoment(b.Start),
		End:       formatMoment(b.End),
		Guest:     guest,
		CreatedAt: formatMoment(b.CreatedAt),
	}
}

func calendarToProto(cal Calendar) *calendarv1.Calendar {
	days := make([]*calendarv1.CalendarDay, 0, len(cal.Days))
	for _, day := range cal.Days {
		slots := make([]*calendarv1.Slot, 0, len(day.Slots))
		for _, slot := range day.Slots {
			slots = append(slots, &calendarv1.Slot{
				Start:     formatMoment(slot.Start),
				End:       formatMoment(slot.End),
				Available: slot.Available,
			})
		}
		days = append(days, &calendarv1.CalendarDay{Date: day.Date, Slots: slots})
	}
	return &calendarv1.Calendar{TimeZone: TimeZone, Days: days}
}

// formatMoment — момент в RFC 3339 со смещением Москвы: 2026-12-21T10:00:00+03:00.
func formatMoment(t time.Time) string {
	return t.In(Moscow).Format(time.RFC3339)
}
