import { DOMWrapper, flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import { apiListUpcomingBookings, type Booking } from "@/api/generated";

import App from "../../../App.vue";
import { createAppRouter } from "../../../router";

vi.mock("@/api/generated", () => ({
  apiGetWorkingHours: vi.fn(),
  apiUpdateOwner: vi.fn(),
  apiUpdateWorkingHours: vi.fn(),
  apiGetMeetingType: vi.fn(),
  apiGetOwner: vi.fn(),
  apiListMeetingTypes: vi.fn(),
  apiListUpcomingBookings: vi.fn(),
}));

type ListResult = Awaited<ReturnType<typeof apiListUpcomingBookings>>;

const razbor = {
  id: "33333333-3333-4333-8333-333333333333",
  name: "Разбор проекта",
  description: "Час на ваш код",
  durationMinutes: 60,
};
const konsultaciya = {
  id: "22222222-2222-4222-8222-222222222222",
  name: "Консультация",
  description: "Ответы на вопросы",
  durationMinutes: 30,
};

let seq = 0;

function booking(
  meetingType: Booking["meetingType"],
  start: string,
  end: string,
  guest: Partial<Booking["guest"]> = {},
): Booking {
  seq += 1;
  return {
    id: `00000000-0000-4000-8000-${String(seq).padStart(12, "0")}`,
    meetingType,
    start,
    end,
    guest: { name: "Иван Петров", email: "ivan@example.com", ...guest },
    createdAt: "2026-12-20T18:05:00+03:00",
  };
}

// Как отдаёт сервер: только с концом позже «сейчас», по началу.
const inProgress = booking(razbor, "2026-12-21T09:30:00+03:00", "2026-12-21T10:30:00+03:00", {
  name: "Мария Соколова",
  email: "maria@example.com",
  comment: "Покажу схему базы",
});
const todayLater = booking(konsultaciya, "2026-12-21T15:00:00+03:00", "2026-12-21T15:30:00+03:00");
const dayAfterTomorrow = booking(
  konsultaciya,
  "2026-12-23T12:00:00+03:00",
  "2026-12-23T12:30:00+03:00",
);
const nextWednesday = booking(razbor, "2026-12-30T17:00:00+03:00", "2026-12-30T18:00:00+03:00", {
  name: "Олег Котов",
  email: "oleg@example.com",
});

function listOk(bookings: Booking[]): ListResult {
  return { data: { bookings }, error: undefined } as ListResult;
}

let wrapper: VueWrapper | undefined;

async function mountPage(now: string, bookings: Booking[]) {
  vi.setSystemTime(new Date(now));
  vi.mocked(apiListUpcomingBookings).mockResolvedValue(listOk(bookings));
  const router = createAppRouter(createMemoryHistory());
  await router.push("/admin");
  wrapper = mount(App, { global: { plugins: [router] } });
  await flushPromises();
  return wrapper;
}

beforeEach(() => {
  // Подменяем только Date: «сейчас» браузера фиксировано, таймеры настоящие.
  vi.useFakeTimers({ toFake: ["Date"] });
});

afterEach(() => {
  wrapper?.unmount();
  wrapper = undefined;
  vi.useRealTimers();
});

function block(page: VueWrapper, title: string) {
  const found = page
    .findAll('[data-testid="day-block"]')
    .find((b) => b.get('[data-testid="day-block-title"]').text() === title);
  if (!found) throw new Error(`нет блока «${title}»`);
  return found;
}

function times(scope: { findAll(selector: string): DOMWrapper<Element>[] }) {
  return scope.findAll('[data-testid="booking-time"]').map((t) => t.text());
}

function gridDay(page: VueWrapper, date: string) {
  return page.get(`[data-testid="meetings-day"][data-date="${date}"]`);
}

function count(page: VueWrapper, date: string) {
  return gridDay(page, date).find('[data-testid="meetings-count"]');
}

describe("Предстоящие встречи: блоки ближайших дней", () => {
  it("раскладывает Записи по «Сегодня / Завтра / Послезавтра» и пишет «Встреч нет» у пустых", async () => {
    const page = await mountPage("2026-12-21T10:00:00+03:00", [
      inProgress,
      todayLater,
      dayAfterTomorrow,
      nextWednesday,
    ]);

    expect(page.findAll('[data-testid="day-block-title"]').map((t) => t.text())).toEqual([
      "Сегодня",
      "Завтра",
      "Послезавтра",
    ]);
    expect(block(page, "Сегодня").get('[data-testid="day-block-date"]').text()).toBe(
      "Понедельник, 21 декабря",
    );
    expect(times(block(page, "Сегодня"))).toEqual(["09:30–10:30", "15:00–15:30"]);
    expect(times(block(page, "Завтра"))).toEqual([]);
    expect(block(page, "Завтра").text()).toContain("Встреч нет");
    expect(times(block(page, "Послезавтра"))).toEqual(["12:00–12:30"]);
    expect(block(page, "Сегодня").text()).not.toContain("Встреч нет");
  });

  it("показывает у Записи время, Тип встречи, Гостя, комментарий и момент создания", async () => {
    const page = await mountPage("2026-12-21T10:00:00+03:00", [inProgress, todayLater]);

    const [first, second] = block(page, "Сегодня").findAll('[data-testid="upcoming-booking"]');
    expect(first!.get('[data-testid="booking-time"]').text()).toBe("09:30–10:30");
    expect(first!.get('[data-testid="booking-meeting-type"]').text()).toBe("Разбор проекта");
    expect(first!.get('[data-testid="booking-guest"]').text()).toBe(
      "Мария Соколова · maria@example.com",
    );
    expect(first!.get('[data-testid="booking-comment"]').text()).toBe("Покажу схему базы");
    expect(first!.get('[data-testid="booking-created"]').text()).toBe("Создана 20 декабря в 18:05");
    expect(second!.find('[data-testid="booking-comment"]').exists()).toBe(false);
  });

  it("помечает «идёт» только начавшуюся встречу", async () => {
    const page = await mountPage("2026-12-21T10:00:00+03:00", [inProgress, todayLater]);

    const marks = block(page, "Сегодня")
      .findAll('[data-testid="upcoming-booking"]')
      .map((b) => b.find('[data-testid="booking-in-progress"]').exists());
    expect(marks).toEqual([true, false]);
    expect(block(page, "Сегодня").get('[data-testid="booking-in-progress"]').text()).toBe("идёт");
  });

  it("считает дни по Москве, а не по часовому поясу браузера", async () => {
    // 01:00 22 декабря по Москве — в Лос-Анджелесе ещё 21 декабря.
    const page = await mountPage("2026-12-22T01:00:00+03:00", [dayAfterTomorrow]);

    expect(block(page, "Сегодня").get('[data-testid="day-block-date"]').text()).toBe(
      "Вторник, 22 декабря",
    );
    expect(times(block(page, "Завтра"))).toEqual(["12:00–12:30"]);
  });
});

describe("Предстоящие встречи: сетка на 14 дней", () => {
  it("показывает 14 дней с сегодняшнего и число встреч в каждом дне", async () => {
    const page = await mountPage("2026-12-21T10:00:00+03:00", [
      inProgress,
      todayLater,
      dayAfterTomorrow,
      nextWednesday,
    ]);

    const days = page.findAll('[data-testid="meetings-day"]').map((d) => d.attributes("data-date"));
    expect(days).toHaveLength(14);
    expect(days[0]).toBe("2026-12-21");
    expect(days[13]).toBe("2027-01-03");
    expect(count(page, "2026-12-21").text()).toBe("2");
    expect(count(page, "2026-12-23").text()).toBe("1");
    expect(count(page, "2026-12-30").text()).toBe("1");
    expect(count(page, "2026-12-22").exists()).toBe(false);
    expect(gridDay(page, "2026-12-21").attributes("aria-label")).toBe(
      "Понедельник, 21 декабря: 2 встречи",
    );
  });

  it("по клику на день показывает его Записи рядом с сеткой", async () => {
    const page = await mountPage("2026-12-21T10:00:00+03:00", [
      inProgress,
      todayLater,
      nextWednesday,
    ]);
    const selected = () => page.get('[data-testid="selected-day-meetings"]');

    // Сначала выбран сегодняшний день.
    expect(gridDay(page, "2026-12-21").attributes("aria-pressed")).toBe("true");
    expect(selected().get('[data-testid="selected-day-title"]').text()).toBe(
      "Понедельник, 21 декабря",
    );
    expect(times(selected())).toEqual(["09:30–10:30", "15:00–15:30"]);

    await gridDay(page, "2026-12-30").trigger("click");

    expect(gridDay(page, "2026-12-30").attributes("aria-pressed")).toBe("true");
    expect(gridDay(page, "2026-12-21").attributes("aria-pressed")).toBe("false");
    expect(selected().get('[data-testid="selected-day-title"]').text()).toBe("Среда, 30 декабря");
    expect(times(selected())).toEqual(["17:00–18:00"]);
    expect(selected().get('[data-testid="booking-guest"]').text()).toBe(
      "Олег Котов · oleg@example.com",
    );

    await gridDay(page, "2026-12-26").trigger("click");

    expect(times(selected())).toEqual([]);
    expect(selected().text()).toContain("Встреч нет");
  });
});

describe("Предстоящие встречи: загрузка", () => {
  it("при ошибке показывает сообщение и загружает заново по «Повторить»", async () => {
    vi.mocked(apiListUpcomingBookings).mockRejectedValueOnce(new TypeError("Failed to fetch"));
    vi.setSystemTime(new Date("2026-12-21T10:00:00+03:00"));
    const router = createAppRouter(createMemoryHistory());
    await router.push("/admin");
    wrapper = mount(App, { global: { plugins: [router] } });
    await flushPromises();

    const alert = wrapper.get('[role="alert"]');
    expect(alert.text()).toContain("Не удалось загрузить встречи");

    vi.mocked(apiListUpcomingBookings).mockResolvedValueOnce(listOk([todayLater]));
    await alert.get("button").trigger("click");
    await flushPromises();

    expect(times(block(wrapper, "Сегодня"))).toEqual(["15:00–15:30"]);
  });
});
