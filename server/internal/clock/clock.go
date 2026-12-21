// Package clock — часы сервера: единственный источник «сейчас» для правил бронирования.
package clock

import (
	"fmt"
	"sync"
	"time"
)

// Clock отдаёт текущий момент.
type Clock interface {
	Now() time.Time
}

// System — системные часы.
type System struct{}

// Now возвращает системное время.
func (System) Now() time.Time { return time.Now() }

// FromEnv строит часы по значению APP_NOW: пустая строка — системные часы,
// момент в RFC 3339 — часы, которые стартуют с него и идут обычным ходом.
func FromEnv(appNow string) (Clock, error) {
	if appNow == "" {
		return System{}, nil
	}
	start, err := time.Parse(time.RFC3339, appNow)
	if err != nil {
		return nil, fmt.Errorf("APP_NOW=%q: ожидается момент в формате RFC 3339, например 2026-12-21T10:00:00+03:00", appNow)
	}
	return StartingAt(start, System{}), nil
}

// StartingAt возвращает часы, которые показывают start в момент вызова
// и дальше идут вместе с base.
func StartingAt(start time.Time, base Clock) Clock {
	return &shifted{start: start, base: base, origin: base.Now()}
}

type shifted struct {
	start  time.Time
	base   Clock
	origin time.Time
}

func (s *shifted) Now() time.Time { return s.start.Add(s.base.Now().Sub(s.origin)) }

// Fake — часы для тестов: стоят на месте, пока их не сдвинут. Безопасны для конкурентного использования.
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

// NewFake возвращает фейковые часы, остановленные на now.
func NewFake(now time.Time) *Fake { return &Fake{now: now} }

// Now возвращает текущий момент фейковых часов.
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Advance сдвигает часы вперёд на d.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// Set переставляет часы на момент now.
func (f *Fake) Set(now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = now
}
