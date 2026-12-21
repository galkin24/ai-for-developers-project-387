// Package catalog хранит Каталог Типов встреч Владельца.
package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sync"
)

// MeetingType — Тип встречи, которую предлагает Владелец.
type MeetingType struct {
	// ID — внутренний идентификатор (UUID); на него ссылаются Записи.
	ID string
	// Slug — публичное читаемое имя для ссылки /book/{slug}.
	Slug            string
	Name            string
	Description     string
	DurationMinutes int32
}

// Store — хранилище Каталога в памяти процесса.
type Store struct {
	mu           sync.RWMutex
	meetingTypes []MeetingType
}

// NewStore создаёт хранилище и проверяет Слаги: формат и уникальность.
func NewStore(meetingTypes []MeetingType) (*Store, error) {
	s := &Store{meetingTypes: make([]MeetingType, 0, len(meetingTypes))}
	for _, mt := range meetingTypes {
		if err := ValidateSlug(mt.Slug); err != nil {
			return nil, fmt.Errorf("тип встречи %q: %w", mt.Name, err)
		}
		if err := s.Add(mt); err != nil {
			return nil, fmt.Errorf("тип встречи %q (%s): %w", mt.Name, mt.Slug, err)
		}
	}
	return s, nil
}

// MeetingTypes возвращает Каталог по длительности по возрастанию, при равной длительности — по названию.
func (s *Store) MeetingTypes() []MeetingType {
	s.mu.RLock()
	result := slices.Clone(s.meetingTypes)
	s.mu.RUnlock()

	slices.SortStableFunc(result, func(a, b MeetingType) int {
		return cmp.Or(cmp.Compare(a.DurationMinutes, b.DurationMinutes), cmp.Compare(a.Name, b.Name))
	})
	return result
}

// Add добавляет Тип встречи. Слаг занят другим Типом встречи — ErrDuplicateSlug.
// Проверка и вставка идут под одной блокировкой: одновременные запросы не займут один Слаг дважды.
func (s *Store) Add(mt MeetingType) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.slugTakenLocked(mt.Slug, "") {
		return ErrDuplicateSlug
	}
	s.meetingTypes = append(s.meetingTypes, mt)
	return nil
}

// MeetingTypeBySlug ищет Тип встречи по Слагу; ok = false, если такого Слага нет.
func (s *Store) MeetingTypeBySlug(slug string) (mt MeetingType, ok bool) {
	return s.find(func(mt MeetingType) bool { return mt.Slug == slug })
}

// MeetingTypeByID ищет Тип встречи по UUID; ok = false, если такого нет.
func (s *Store) MeetingTypeByID(id string) (mt MeetingType, ok bool) {
	return s.find(func(mt MeetingType) bool { return mt.ID == id })
}

func (s *Store) find(match func(MeetingType) bool) (MeetingType, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if i := slices.IndexFunc(s.meetingTypes, match); i >= 0 {
		return s.meetingTypes[i], true
	}
	return MeetingType{}, false
}

// slugTakenLocked — занят ли Слаг Типом встречи, кроме Типа встречи с UUID exceptID.
// Вызывается под блокировкой s.mu.
func (s *Store) slugTakenLocked(slug, exceptID string) bool {
	return slices.ContainsFunc(s.meetingTypes, func(mt MeetingType) bool {
		return mt.Slug == slug && (exceptID == "" || mt.ID != exceptID)
	})
}

// ErrNotFound означает, что Типа встречи с таким UUID нет.
var ErrNotFound = errors.New("тип встречи не найден")

// Patch — правка Типа встречи: nil-поле не меняется. Длительность не правится.
type Patch struct {
	Slug        *string
	Name        *string
	Description *string
}

// Update применяет правку к Типу встречи с UUID id и возвращает его новую версию.
// Нет такого UUID — ErrNotFound; Слаг занят другим Типом встречи — ErrDuplicateSlug (свой текущий Слаг не конфликт).
// Поиск, проверка Слага и замена идут под одной блокировкой.
func (s *Store) Update(id string, p Patch) (MeetingType, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := slices.IndexFunc(s.meetingTypes, func(mt MeetingType) bool { return mt.ID == id })
	if i < 0 {
		return MeetingType{}, ErrNotFound
	}
	mt := s.meetingTypes[i]
	if p.Slug != nil {
		if s.slugTakenLocked(*p.Slug, id) {
			return MeetingType{}, ErrDuplicateSlug
		}
		mt.Slug = *p.Slug
	}
	if p.Name != nil {
		mt.Name = *p.Name
	}
	if p.Description != nil {
		mt.Description = *p.Description
	}
	s.meetingTypes[i] = mt
	return mt, nil
}
