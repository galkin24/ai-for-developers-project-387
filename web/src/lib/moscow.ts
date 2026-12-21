// Время и даты Календаря по Москве — независимо от часового пояса браузера.
// Моменты приходят с сервера в RFC 3339, даты дней — строками YYYY-MM-DD (уже по Москве).

const MOSCOW = "Europe/Moscow";

const timeFormat = new Intl.DateTimeFormat("ru-RU", {
  timeZone: MOSCOW,
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

// Дата YYYY-MM-DD — это календарный день, а не момент: читаем её как полночь UTC и форматируем в UTC.
const dayLabelFormat = new Intl.DateTimeFormat("ru-RU", {
  timeZone: "UTC",
  weekday: "long",
  day: "numeric",
  month: "long",
});
const monthFormat = new Intl.DateTimeFormat("ru-RU", { timeZone: "UTC", month: "long" });

function dateAsUTC(date: string): Date {
  return new Date(`${date}T00:00:00Z`);
}

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/** «10:00» по Москве для момента RFC 3339. */
export function formatTime(moment: string): string {
  return timeFormat.format(new Date(moment));
}

/** «10:00–11:00» по Москве. */
export function formatInterval(start: string, end: string): string {
  return `${formatTime(start)}–${formatTime(end)}`;
}

/** «Среда, 23 декабря». */
export function formatDayLabel(date: string): string {
  return capitalize(dayLabelFormat.format(dateAsUTC(date)));
}

/** «Декабрь». */
export function formatMonth(date: string): string {
  return capitalize(monthFormat.format(dateAsUTC(date)));
}

/** Число месяца: 23. */
export function dayOfMonth(date: string): number {
  return dateAsUTC(date).getUTCDate();
}

const dateFormat = new Intl.DateTimeFormat("en-CA", {
  timeZone: MOSCOW,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

/** Дата YYYY-MM-DD по Москве для момента RFC 3339. */
export function moscowDate(moment: string): string {
  return dateFormat.format(new Date(moment));
}

/** «Среда, 23 декабря, 10:00–11:00» по Москве. */
export function formatSlot(start: string, end: string): string {
  return `${formatDayLabel(moscowDate(start))}, ${formatInterval(start, end)}`;
}

/** День недели с понедельника: 0 — Пн, 6 — Вс. */
export function weekdayFromMonday(date: string): number {
  return (dateAsUTC(date).getUTCDay() + 6) % 7;
}

/** Сегодняшняя дата YYYY-MM-DD по Москве на момент now. */
export function moscowToday(now: Date = new Date()): string {
  return dateFormat.format(now);
}

/** Дата YYYY-MM-DD через n календарных дней после date. */
export function addDays(date: string, n: number): string {
  const day = dateAsUTC(date);
  day.setUTCDate(day.getUTCDate() + n);
  return day.toISOString().slice(0, 10);
}

const dayMonthFormat = new Intl.DateTimeFormat("ru-RU", {
  timeZone: MOSCOW,
  day: "numeric",
  month: "long",
});

/** «20 декабря в 18:05» по Москве для момента RFC 3339. */
export function formatDayMonthTime(moment: string): string {
  return `${dayMonthFormat.format(new Date(moment))} в ${formatTime(moment)}`;
}
