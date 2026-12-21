import { flushPromises, mount } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import {
  apiGetCalendar,
  apiGetMeetingType,
  type Calendar,
  type CalendarDay,
  type Slot,
} from "@/api/generated";

import App from "../../App.vue";
import { createAppRouter } from "../../router";

vi.mock("@/api/generated", () => ({
  apiGetWorkingHours: vi.fn(),
  apiUpdateOwner: vi.fn(),
  apiUpdateWorkingHours: vi.fn(),
  apiCreateBooking: vi.fn(),
  apiGetCalendar: vi.fn(),
  apiGetMeetingType: vi.fn(),
  apiGetOwner: vi.fn(),
  apiListMeetingTypes: vi.fn(),
}));

type CalendarResult = Awaited<ReturnType<typeof apiGetCalendar>>;
type MeetingTypeResult = Awaited<ReturnType<typeof apiGetMeetingType>>;

function slot(date: string, from: string, to: string, available = true): Slot {
  return { start: `${date}T${from}:00+03:00`, end: `${date}T${to}:00+03:00`, available };
}

// Фикстура в формате ответа сервера: окно с понедельника 2026-12-21.
// Сегодня Слоты уже прошли, во вторник всё занято, первый свободный день — среда.
function fixtureDays(): CalendarDay[] {
  const days: CalendarDay[] = [
    { date: "2026-12-21", slots: [] },
    {
      date: "2026-12-22",
      slots: [
        slot("2026-12-22", "09:00", "10:00", false),
        slot("2026-12-22", "17:00", "18:00", false),
      ],
    },
    {
      date: "2026-12-23",
      slots: [
        slot("2026-12-23", "09:00", "10:00", false),
        slot("2026-12-23", "10:00", "11:00"),
        slot("2026-12-23", "17:00", "18:00"),
      ],
    },
    { date: "2026-12-24", slots: [slot("2026-12-24", "09:30", "10:30")] },
    { date: "2026-12-25", slots: [slot("2026-12-25", "12:00", "13:00")] },
    { date: "2026-12-26", slots: [] },
    { date: "2026-12-27", slots: [] },
  ];
  for (const date of ["2026-12-28", "2026-12-29", "2026-12-30", "2026-12-31", "2027-01-01"]) {
    days.push({ date, slots: [slot(date, "09:00", "10:00")] });
  }
  days.push({ date: "2027-01-02", slots: [] }, { date: "2027-01-03", slots: [] });
  return days;
}

function calendarOk(days: CalendarDay[]): CalendarResult {
  const calendar = { timeZone: "Europe/Moscow", days } as Calendar;
  return { data: calendar, error: undefined } as CalendarResult;
}

function calendarFailed(): CalendarResult {
  return {
    data: undefined,
    error: "Internal Server Error",
    response: new Response(null, { status: 500 }),
  } as unknown as CalendarResult;
}

async function openCalendar() {
  const router = createAppRouter(createMemoryHistory());
  await router.push("/book/razbor-proekta");
  const wrapper = mount(App, { global: { plugins: [router] } });
  await flushPromises();
  return wrapper;
}

function dayButton(wrapper: Awaited<ReturnType<typeof openCalendar>>, date: string) {
  return wrapper.get(`[data-testid="calendar-day"][data-date="${date}"]`);
}

function slotTexts(wrapper: Awaited<ReturnType<typeof openCalendar>>) {
  return wrapper.findAll('[data-testid="slot-time"]').map((s) => s.text());
}

beforeEach(() => {
  vi.mocked(apiGetMeetingType).mockReset();
  vi.mocked(apiGetCalendar).mockReset();
  vi.mocked(apiGetMeetingType).mockResolvedValue({
    data: {
      id: "9a7e4f13-8b2c-4d5e-a6f7-2c3d4e5f6a73",
      slug: "razbor-proekta",
      name: "Разбор проекта",
      description: "Подробный разбор",
      durationMinutes: 60,
    },
    error: undefined,
  } as MeetingTypeResult);
  vi.mocked(apiGetCalendar).mockResolvedValue(calendarOk(fixtureDays()));
});

describe("Календарь Гостя на /book/:slug", () => {
  it("тесты идут в поясе браузера не по Москве", () => {
    // Иначе проверка «время по Москве независимо от пояса браузера» ничего не доказывает.
    expect(Intl.DateTimeFormat().resolvedOptions().timeZone).not.toBe("Europe/Moscow");
    expect(new Date("2026-12-23T09:00:00+03:00").getHours()).not.toBe(9);
  });

  it("запрашивает Календарь по Слагу из адреса", async () => {
    await openCalendar();

    expect(apiGetCalendar).toHaveBeenCalledWith({ path: { slug: "razbor-proekta" } });
  });

  it("показывает 14 дней сеткой Пн–Вс и месяцы окна", async () => {
    const wrapper = await openCalendar();

    const weekdays = wrapper.findAll('[data-testid="weekday"]').map((w) => w.text());
    expect(weekdays).toEqual(["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"]);
    const days = wrapper.findAll('[data-testid="calendar-day"]');
    expect(days.map((d) => d.text())).toEqual([
      "21",
      "22",
      "23",
      "24",
      "25",
      "26",
      "27",
      "28",
      "29",
      "30",
      "31",
      "1",
      "2",
      "3",
    ]);
    // Окно начинается в понедельник — пустых ячеек перед ним нет.
    expect(wrapper.findAll('[data-testid="calendar-blank"]')).toHaveLength(0);
    expect(wrapper.get('[data-testid="calendar-months"]').text()).toBe("Декабрь – Январь");
  });

  it("если окно начинается в среду, перед ним две пустые ячейки", async () => {
    const days = fixtureDays().slice(2);
    days.push({ date: "2027-01-04", slots: [] }, { date: "2027-01-05", slots: [] });
    vi.mocked(apiGetCalendar).mockResolvedValue(calendarOk(days));

    const wrapper = await openCalendar();

    expect(wrapper.findAll('[data-testid="calendar-blank"]')).toHaveLength(2);
  });

  it("отмечает точкой дни со свободным Слотом, остальные дни неактивны", async () => {
    const wrapper = await openCalendar();

    const withDot = wrapper
      .findAll('[data-testid="calendar-day"]')
      .filter((d) => d.find('[data-testid="free-dot"]').exists())
      .map((d) => d.attributes("data-date"));
    expect(withDot).toEqual([
      "2026-12-23",
      "2026-12-24",
      "2026-12-25",
      "2026-12-28",
      "2026-12-29",
      "2026-12-30",
      "2026-12-31",
      "2027-01-01",
    ]);
    const disabled = wrapper
      .findAll('[data-testid="calendar-day"]')
      .filter((d) => d.attributes("disabled") !== undefined)
      .map((d) => d.attributes("data-date"));
    expect(disabled).toEqual([
      "2026-12-21",
      "2026-12-22",
      "2026-12-26",
      "2026-12-27",
      "2027-01-02",
      "2027-01-03",
    ]);
  });

  it("заранее выбирает первый день со свободным Слотом и показывает его Слоты по Москве", async () => {
    const wrapper = await openCalendar();

    expect(dayButton(wrapper, "2026-12-23").attributes("aria-pressed")).toBe("true");
    expect(dayButton(wrapper, "2026-12-24").attributes("aria-pressed")).toBe("false");
    expect(wrapper.get('[data-testid="selected-day"]').text()).toBe("Среда, 23 декабря");
    expect(slotTexts(wrapper)).toEqual(["09:00–10:00", "10:00–11:00", "17:00–18:00"]);
  });

  it("занятый Слот серый, подписан «занято» и не нажимается", async () => {
    const wrapper = await openCalendar();

    const [busy, free] = wrapper.findAll('[data-testid="slot"]');
    expect(busy!.attributes("disabled")).toBeDefined();
    expect(busy!.classes()).toContain("text-muted-foreground");
    expect(busy!.text()).toContain("занято");
    expect(free!.attributes("disabled")).toBeUndefined();
    expect(free!.text()).not.toContain("занято");
  });

  it("по клику на другой день показывает его Слоты", async () => {
    const wrapper = await openCalendar();

    await dayButton(wrapper, "2026-12-24").trigger("click");

    expect(dayButton(wrapper, "2026-12-24").attributes("aria-pressed")).toBe("true");
    expect(wrapper.get('[data-testid="selected-day"]').text()).toBe("Четверг, 24 декабря");
    expect(slotTexts(wrapper)).toEqual(["09:30–10:30"]);
  });

  it("если свободных Слотов в окне нет, так и говорит", async () => {
    const days = fixtureDays().map((d) => ({
      ...d,
      slots: d.slots.map((s) => ({ ...s, available: false })),
    }));
    vi.mocked(apiGetCalendar).mockResolvedValue(calendarOk(days));

    const wrapper = await openCalendar();

    expect(wrapper.get('[data-testid="calendar-empty"]').text()).toBe(
      "Свободного времени в ближайшие 14 дней нет",
    );
    expect(wrapper.find('[data-testid="slot"]').exists()).toBe(false);
  });

  it("если Календарь не загрузился, предлагает повторить", async () => {
    vi.mocked(apiGetCalendar)
      .mockResolvedValueOnce(calendarFailed())
      .mockResolvedValueOnce(calendarOk(fixtureDays()));

    const wrapper = await openCalendar();
    const error = wrapper.get('[data-testid="calendar-error"]');
    expect(error.text()).toContain("Не удалось загрузить свободное время");
    expect(wrapper.get('[data-testid="meeting-type-header"] h1').text()).toBe("Разбор проекта");

    await error.get("button").trigger("click");
    await flushPromises();

    expect(wrapper.find('[data-testid="calendar-error"]').exists()).toBe(false);
    expect(slotTexts(wrapper)).toHaveLength(3);
  });
});
