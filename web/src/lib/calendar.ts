import type { CalendarDay } from "@/api/generated";

/** Есть ли у дня хотя бы один свободный Слот. */
export function hasFreeSlot(day: CalendarDay): boolean {
  return day.slots.some((slot) => slot.available);
}

/** Дата первого дня со свободным Слотом или undefined, если свободного времени в окне нет. */
export function firstFreeDate(days: CalendarDay[]): string | undefined {
  return days.find(hasFreeSlot)?.date;
}
