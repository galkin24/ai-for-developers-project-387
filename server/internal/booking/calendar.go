package booking

import (
	"slices"
	"time"
	// Пояс Europe/Moscow встроен в бинарник: Docker-образ может быть без tzdata.
	_ "time/tzdata"
)

// Правила времени (спецификация #19).
const (
	// TimeZone — часовой пояс Владельца: все правила считаются в нём.
	TimeZone   = "Europe/Moscow"
	windowDays = 14
	workStart  = 9 * time.Hour
	workEnd    = 18 * time.Hour
	startStep  = 30 * time.Minute
)

// Moscow — часовой пояс Владельца.
var Moscow = mustLoadLocation(TimeZone)

// Calendar — окно из 14 календарных дней со Слотами одного Типа встречи.
type Calendar struct {
	Days []Day
}

// Day — день Календаря по Москве.
type Day struct {
	// Date — дата в формате YYYY-MM-DD.
	Date string
	// Slots — Слоты дня по возрастанию начала; у выходных и прошедших дней пусто.
	Slots []Slot
}

// Slot — интервал сетки Календаря [Start, End) по Москве.
type Slot struct {
	Start     time.Time
	End       time.Time
	Available bool
}

// buildCalendar строит Календарь: 14 дней с сегодняшнего по Москве, Рабочие часы 09:00–18:00 Пн–Пт,
// старты с шагом 30 минут, Слот целиком в Рабочих часах и начинается строго позже now.
func buildCalendar(
	now time.Time, duration time.Duration, bookings []Booking, personalTimes []PersonalTime,
) Calendar {
	year, month, day := now.In(Moscow).Date()

	days := make([]Day, 0, windowDays)
	for i := range windowDays {
		midnight := time.Date(year, month, day+i, 0, 0, 0, 0, Moscow)
		days = append(days, Day{
			Date:  midnight.Format(time.DateOnly),
			Slots: daySlots(midnight, now, duration, bookings, personalTimes),
		})
	}
	return Calendar{Days: days}
}

func daySlots(
	midnight, now time.Time, duration time.Duration, bookings []Booking, personalTimes []PersonalTime,
) []Slot {
	slots := []Slot{}
	if weekday := midnight.Weekday(); weekday == time.Saturday || weekday == time.Sunday {
		return slots
	}
	// В Москве нет перехода на летнее время, поэтому сдвиг от полуночи равен времени на часах.
	for offset := workStart; offset+duration <= workEnd; offset += startStep {
		start := midnight.Add(offset)
		if !start.After(now) {
			continue
		}
		end := start.Add(duration)
		available := !overlapsBookings(start, end, bookings) && !overlapsPersonalTimes(start, end, personalTimes)
		slots = append(slots, Slot{Start: start, End: end, Available: available})
	}
	return slots
}

// overlaps сообщает, пересекаются ли полуоткрытые интервалы [aStart, aEnd) и [bStart, bEnd).
// Примыкание (конец одного равен началу другого) пересечением не считается.
func overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

func overlapsBookings(start, end time.Time, bookings []Booking) bool {
	return slices.ContainsFunc(bookings, func(b Booking) bool {
		return overlaps(start, end, b.Start, b.End)
	})
}

func overlapsPersonalTimes(start, end time.Time, personalTimes []PersonalTime) bool {
	return slices.ContainsFunc(personalTimes, func(p PersonalTime) bool {
		return overlaps(start, end, p.Start, p.End)
	})
}

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}
