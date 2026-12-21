import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import {
  apiCreateBooking,
  apiGetCalendar,
  apiGetMeetingType,
  apiGetOwner,
  type Booking,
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
type OwnerResult = Awaited<ReturnType<typeof apiGetOwner>>;
type CreateResult = Awaited<ReturnType<typeof apiCreateBooking>>;

const MEETING_TYPE_ID = "9a7e4f13-8b2c-4d5e-a6f7-2c3d4e5f6a73";

function slot(date: string, from: string, to: string, available = true): Slot {
  return { start: `${date}T${from}:00+03:00`, end: `${date}T${to}:00+03:00`, available };
}

// Окно с понедельника 2026-12-21; первый день со свободным Слотом — среда 23 декабря.
function calendar(wednesdaySlots: Slot[]): CalendarResult {
  const days: CalendarDay[] = [];
  for (let i = 0; i < 14; i++) {
    const date = new Date(Date.UTC(2026, 11, 21 + i)).toISOString().slice(0, 10);
    days.push({ date, slots: date === "2026-12-23" ? wednesdaySlots : [] });
  }
  return {
    data: { timeZone: "Europe/Moscow", days } as Calendar,
    error: undefined,
  } as CalendarResult;
}

const freeCalendar = () =>
  calendar([slot("2026-12-23", "10:00", "11:00"), slot("2026-12-23", "11:00", "12:00")]);

const booking: Booking = {
  id: "c0ffee00-0000-4000-8000-000000000001",
  meetingType: {
    id: MEETING_TYPE_ID,
    name: "Разбор проекта",
    description: "Подробный разбор",
    durationMinutes: 60,
  },
  start: "2026-12-23T10:00:00+03:00",
  end: "2026-12-23T11:00:00+03:00",
  guest: { name: "Иван Петров", email: "ivan@example.com" },
  createdAt: "2026-12-21T10:00:00+03:00",
};

function created(b: Booking): CreateResult {
  return { data: b, error: undefined } as CreateResult;
}

// Тела ошибок — как их отдаёт сервер по ADR-0002.
function failed(status: number, error: object): CreateResult {
  return {
    data: undefined,
    error,
    response: new Response(null, { status }),
  } as unknown as CreateResult;
}

let wrapper: VueWrapper | undefined;

async function openCalendar() {
  const router = createAppRouter(createMemoryHistory());
  await router.push("/book/razbor-proekta");
  wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body });
  await flushPromises();
  return wrapper;
}

/** Модальное окно рендерится в body через портал, поэтому ищем его в документе. */
function dialog(): HTMLElement {
  const el = document.querySelector<HTMLElement>('[role="dialog"]');
  if (!el) throw new Error("модальное окно не открыто");
  return el;
}

function field(label: string): HTMLInputElement | HTMLTextAreaElement {
  const labelEl = Array.from(dialog().querySelectorAll("label")).find((l) =>
    l.textContent?.trim().startsWith(label),
  );
  if (!labelEl) throw new Error(`нет поля «${label}»`);
  const control = document.getElementById(labelEl.htmlFor);
  if (!control) throw new Error(`поле «${label}» не связано с label`);
  return control as HTMLInputElement;
}

async function type(label: string, value: string) {
  const control = field(label);
  control.value = value;
  control.dispatchEvent(new Event("input"));
  await flushPromises();
}

function fieldError(label: string): string | undefined {
  const id = field(label).getAttribute("aria-describedby");
  return id ? document.getElementById(id)?.textContent?.trim() : undefined;
}

async function chooseSlot(page: VueWrapper, time: string) {
  const button = page
    .findAll('[data-testid="slot"]')
    .find((s) => s.get('[data-testid="slot-time"]').text() === time);
  if (!button) throw new Error(`нет Слота ${time}`);
  await button.trigger("click");
  await flushPromises();
}

async function submit() {
  const button = Array.from(dialog().querySelectorAll("button")).find(
    (b) => b.textContent?.trim() === "Записаться",
  );
  if (!button) throw new Error("нет кнопки «Записаться»");
  button.click();
  await flushPromises();
}

async function fillAndSubmit() {
  await type("Имя", "Иван Петров");
  await type("Email", "ivan@example.com");
  await submit();
}

beforeEach(() => {
  vi.mocked(apiGetMeetingType).mockResolvedValue({
    data: {
      id: MEETING_TYPE_ID,
      slug: "razbor-proekta",
      name: "Разбор проекта",
      description: "Подробный разбор",
      durationMinutes: 60,
    },
    error: undefined,
  } as MeetingTypeResult);
  vi.mocked(apiGetCalendar).mockResolvedValue(freeCalendar());
  vi.mocked(apiGetOwner).mockResolvedValue({
    data: { name: "Анна Смирнова" },
    error: undefined,
  } as OwnerResult);
});

afterEach(() => {
  wrapper?.unmount();
  wrapper = undefined;
  vi.resetAllMocks();
});

describe("Запись Гостя", () => {
  it("по клику на свободный Слот открывает форму с выбранным временем по Москве", async () => {
    const page = await openCalendar();

    await chooseSlot(page, "10:00–11:00");

    expect(dialog().textContent).toContain("Разбор проекта");
    expect(dialog().textContent).toContain("Среда, 23 декабря, 10:00–11:00");
    expect(field("Имя").value).toBe("");
    expect(field("Email").value).toBe("");
    expect(field("Комментарий").value).toBe("");
  });

  it("отправляет Запись по UUID Типа встречи и показывает подтверждение", async () => {
    const page = await openCalendar();
    await chooseSlot(page, "10:00–11:00");
    vi.mocked(apiCreateBooking).mockResolvedValue(
      created({ ...booking, guest: { ...booking.guest, comment: "Про архитектуру" } }),
    );

    await type("Имя", "Иван Петров");
    await type("Email", "ivan@example.com");
    await type("Комментарий", "Про архитектуру");
    await submit();

    expect(apiCreateBooking).toHaveBeenCalledWith({
      body: {
        meetingTypeId: MEETING_TYPE_ID,
        start: "2026-12-23T10:00:00+03:00",
        name: "Иван Петров",
        email: "ivan@example.com",
        comment: "Про архитектуру",
      },
    });
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    const confirmation = page.get('[data-testid="booking-confirmation"]');
    expect(confirmation.get("h1").text()).toBe("Вы записаны");
    expect(confirmation.get('[data-testid="booking-meeting-type"]').text()).toBe("Разбор проекта");
    expect(confirmation.get('[data-testid="booking-when"]').text()).toBe(
      "Среда, 23 декабря, 10:00–11:00 (Москва)",
    );
    expect(confirmation.get('[data-testid="booking-owner"]').text()).toBe("Анна Смирнова");
    expect(confirmation.get('[data-testid="booking-guest"]').text()).toBe(
      "Иван Петров, ivan@example.com",
    );
    expect(confirmation.get('a[href="/"]').text()).toContain("Ко всем типам встреч");
    expect(page.find('[data-testid="slot"]').exists()).toBe(false);
  });

  it("без комментария не отправляет поле comment", async () => {
    const page = await openCalendar();
    await chooseSlot(page, "11:00–12:00");
    vi.mocked(apiCreateBooking).mockResolvedValue(created(booking));

    await fillAndSubmit();

    expect(apiCreateBooking).toHaveBeenCalledWith({
      body: {
        meetingTypeId: MEETING_TYPE_ID,
        start: "2026-12-23T11:00:00+03:00",
        name: "Иван Петров",
        email: "ivan@example.com",
      },
    });
  });

  it("показывает ошибки validation_failed у своих полей и оставляет окно открытым", async () => {
    const page = await openCalendar();
    await chooseSlot(page, "10:00–11:00");
    vi.mocked(apiCreateBooking).mockResolvedValue(
      failed(400, {
        code: "validation_failed",
        message: "Проверьте поля Записи",
        fields: [
          { field: "name", message: "Укажите имя" },
          { field: "email", message: "Email должен быть вида name@example.com" },
        ],
      }),
    );

    await type("Email", "ivan");
    await submit();

    expect(fieldError("Имя")).toBe("Укажите имя");
    expect(field("Имя").getAttribute("aria-invalid")).toBe("true");
    expect(fieldError("Email")).toBe("Email должен быть вида name@example.com");
    expect(field("Email").value).toBe("ivan");
    expect(page.find('[data-testid="booking-confirmation"]').exists()).toBe(false);
  });

  it("при 400 по полю start показывает ошибку в окне и обновляет Календарь", async () => {
    const page = await openCalendar();
    await chooseSlot(page, "10:00–11:00");
    vi.mocked(apiCreateBooking).mockResolvedValue(
      failed(400, {
        code: "validation_failed",
        message: "Проверьте поля Записи",
        fields: [
          { field: "start", message: "Это время нельзя выбрать: выберите Слот из Календаря" },
        ],
      }),
    );
    // К ответу Слот 10:00 уже начался и пропал из Календаря.
    vi.mocked(apiGetCalendar).mockResolvedValue(calendar([slot("2026-12-23", "11:00", "12:00")]));

    await fillAndSubmit();

    expect(dialog().querySelector('[role="alert"]')?.textContent).toContain(
      "Это время нельзя выбрать: выберите Слот из Календаря",
    );
    expect(apiGetCalendar).toHaveBeenCalledTimes(2);
    expect(page.findAll('[data-testid="slot-time"]').map((s) => s.text())).toEqual(["11:00–12:00"]);
  });

  it("при 409 slot_taken закрывает окно, перезагружает Календарь и показывает баннер", async () => {
    const page = await openCalendar();
    await chooseSlot(page, "10:00–11:00");
    vi.mocked(apiCreateBooking).mockResolvedValue(
      failed(409, { code: "slot_taken", message: "Это время уже занято" }),
    );
    vi.mocked(apiGetCalendar).mockResolvedValue(
      calendar([slot("2026-12-23", "10:00", "11:00", false), slot("2026-12-23", "11:00", "12:00")]),
    );

    await fillAndSubmit();

    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(page.get('[data-testid="slot-taken-banner"]').text()).toContain(
      "Это время только что заняли",
    );
    expect(apiGetCalendar).toHaveBeenCalledTimes(2);
    const busy = page.findAll('[data-testid="slot"]')[0]!;
    expect(busy.text()).toContain("занято");
    expect(busy.attributes("disabled")).toBeDefined();
  });

  it("баннер пропадает, когда Гость выбирает другой Слот", async () => {
    const page = await openCalendar();
    await chooseSlot(page, "10:00–11:00");
    vi.mocked(apiCreateBooking).mockResolvedValue(
      failed(409, { code: "slot_taken", message: "Это время уже занято" }),
    );
    await fillAndSubmit();

    await chooseSlot(page, "11:00–12:00");

    expect(page.find('[data-testid="slot-taken-banner"]').exists()).toBe(false);
  });

  it("при сбое сети показывает общую ошибку в окне", async () => {
    const page = await openCalendar();
    await chooseSlot(page, "10:00–11:00");
    vi.mocked(apiCreateBooking).mockRejectedValue(new TypeError("Failed to fetch"));

    await fillAndSubmit();

    expect(dialog().querySelector('[role="alert"]')?.textContent).toContain("Проверьте соединение");
  });
});
