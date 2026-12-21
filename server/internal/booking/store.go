// Package booking — модуль Бронирование: Записи в памяти, Календарь Типа встречи,
// создание Записи и Предстоящие встречи. «Сейчас» берёт только из часов.
package booking

import (
	"errors"
	"slices"
	"sync"
	"time"
	"uuid"

	"github.com/galkin24/ai-for-developers-project-386/server/internal/catalog"
	"github.com/galkin24/ai-for-developers-project-386/server/internal/clock"
)

// Booking — Запись: интервал [Start, End), который Гость занял по Типу встречи.
type Booking struct {
	ID string
	// MeetingType — снимок Типа встречи на момент Записи.
	MeetingType catalog.MeetingType
	Start       time.Time
	End         time.Time
	Guest       Guest
	CreatedAt   time.Time
}

// Guest — данные Гостя в Записи.
type Guest struct {
	Name    string
	Email   string
	Comment string
}

// Store — Бронирование. Все Записи лежат в памяти процесса под одной блокировкой mu:
// и чтение Календаря, и создание Записи (проверка свободного Слота и вставка) идут под ней.
type Store struct {
	clock clock.Clock

	mu            sync.Mutex
	bookings      []Booking
	personalTimes []PersonalTime
	workingHours  WorkingHours
}

// NewStore создаёт пустое Бронирование: начальных Записей нет, Рабочие часы 09:00–18:00.
func NewStore(clk clock.Clock) *Store {
	return &Store{clock: clk, workingHours: DefaultWorkingHours()}
}

// Calendar строит Календарь Типа встречи на текущий момент часов.
// Слот занят (Available = false), если пересекается с любой Записью, в том числе другого Типа встречи.
func (s *Store) Calendar(mt catalog.MeetingType) Calendar {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calendarLocked(mt)
}

// calendarLocked строит Календарь; вызывающий держит s.mu.
func (s *Store) calendarLocked(mt catalog.MeetingType) Calendar {
	return buildCalendar(
		s.clock.Now(), time.Duration(mt.DurationMinutes)*time.Minute, s.bookings, s.personalTimes,
		s.workingHours,
	)
}

var (
	// ErrNotSlot — начало не совпадает ни с одним Слотом Календаря: вне сетки, выходной,
	// вне Рабочих часов, вне окна или уже прошло.
	ErrNotSlot = errors.New("начало не является Слотом Календаря")
	// ErrSlotTaken — интервал пересекается с Записью (любого Типа встречи) или Личным временем.
	ErrSlotTaken = errors.New("интервал пересекается с Записью или Личным временем")
)

// Create создаёт Запись Гостя на Слот Типа встречи mt, который начинается в start.
// Проверка свободного Слота и вставка идут под одной блокировкой: из одновременных
// запросов на пересекающиеся интервалы проходит ровно один, остальные получают ErrSlotTaken.
func (s *Store) Create(mt catalog.MeetingType, start time.Time, guest Guest) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	slot, ok := findSlot(s.calendarLocked(mt), start)
	if !ok {
		return Booking{}, ErrNotSlot
	}
	if !slot.Available {
		return Booking{}, ErrSlotTaken
	}

	b := Booking{
		ID:          uuid.NewV4().String(),
		MeetingType: mt,
		Start:       slot.Start,
		End:         slot.End,
		Guest:       guest,
		CreatedAt:   s.clock.Now(),
	}
	s.bookings = append(s.bookings, b)
	return b, nil
}

// Upcoming возвращает Предстоящие встречи: Записи всех Типов встреч, у которых конец позже «сейчас»
// (идущая встреча входит), по началу по возрастанию.
func (s *Store) Upcoming() []Booking {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.clock.Now()
	upcoming := make([]Booking, 0, len(s.bookings))
	for _, b := range s.bookings {
		if b.End.After(now) {
			upcoming = append(upcoming, b)
		}
	}
	slices.SortFunc(upcoming, func(a, b Booking) int { return a.Start.Compare(b.Start) })
	return upcoming
}

// findSlot ищет в Календаре Слот, который начинается в start (в любом поясе).
func findSlot(cal Calendar, start time.Time) (Slot, bool) {
	date := start.In(Moscow).Format(time.DateOnly)
	for _, day := range cal.Days {
		if day.Date != date {
			continue
		}
		for _, slot := range day.Slots {
			if slot.Start.Equal(start) {
				return slot, true
			}
		}
	}
	return Slot{}, false
}
