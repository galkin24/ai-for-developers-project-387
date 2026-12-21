import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import {
  apiCreatePersonalTime,
  apiDeletePersonalTime,
  apiGetWorkingHours,
  apiListPersonalTime,
  type PersonalTime,
  type WorkingHours,
} from "@/api/generated";

import App from "../../../App.vue";
import { createAppRouter } from "../../../router";

vi.mock("@/api/generated", () => ({
  apiGetWorkingHours: vi.fn(),
  apiUpdateOwner: vi.fn(),
  apiUpdateWorkingHours: vi.fn(),
  apiCreateBooking: vi.fn(),
  apiCreateMeetingType: vi.fn(),
  apiCreatePersonalTime: vi.fn(),
  apiDeletePersonalTime: vi.fn(),
  apiGetCalendar: vi.fn(),
  apiGetMeetingType: vi.fn(),
  apiGetOwner: vi.fn(),
  apiListMeetingTypes: vi.fn(),
  apiListPersonalTime: vi.fn(),
  apiListUpcomingBookings: vi.fn(),
  apiUpdateMeetingType: vi.fn(),
}));

type ListResult = Awaited<ReturnType<typeof apiListPersonalTime>>;
type CreateResult = Awaited<ReturnType<typeof apiCreatePersonalTime>>;
type DeleteResult = Awaited<ReturnType<typeof apiDeletePersonalTime>>;
type WorkingHoursResult = Awaited<ReturnType<typeof apiGetWorkingHours>>;

const defaultWorkingHours: WorkingHours = { start: "09:00", end: "18:00" };

function workingHoursOk(hours: WorkingHours): WorkingHoursResult {
  return { data: hours, error: undefined } as WorkingHoursResult;
}

const morning: PersonalTime = {
  id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
  start: "2026-12-22T10:00:00+03:00",
  end: "2026-12-22T12:00:00+03:00",
};

const evening: PersonalTime = {
  id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
  start: "2026-12-23T15:00:00+03:00",
  end: "2026-12-23T18:00:00+03:00",
};

function listOk(personalTime: PersonalTime[]): ListResult {
  return { data: { personalTime }, error: undefined } as ListResult;
}

function createOk(personalTime: PersonalTime): CreateResult {
  return { data: personalTime, error: undefined } as CreateResult;
}

function createFailed(status: number, error: object): CreateResult {
  return {
    data: undefined,
    error,
    response: new Response(null, { status }),
  } as unknown as CreateResult;
}

function deleteOk(): DeleteResult {
  return { data: undefined, error: undefined } as DeleteResult;
}

function deleteFailed(status: number, error: object): DeleteResult {
  return {
    data: undefined,
    error,
    response: new Response(null, { status }),
  } as unknown as DeleteResult;
}

let wrapper: VueWrapper | undefined;

async function mountPage(
  personalTime: PersonalTime[] = [],
  workingHours: WorkingHours = defaultWorkingHours,
) {
  vi.mocked(apiListPersonalTime).mockResolvedValue(listOk(personalTime));
  vi.mocked(apiGetWorkingHours).mockResolvedValue(workingHoursOk(workingHours));
  const router = createAppRouter(createMemoryHistory());
  await router.push("/admin/personal-time");
  wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body });
  await flushPromises();
  return wrapper;
}

function dialog(): HTMLElement {
  const el = document.querySelector<HTMLElement>('[role="dialog"]');
  if (!el) throw new Error("модальное окно не открыто");
  return el;
}

function field(label: string): HTMLInputElement | HTMLSelectElement {
  const labelEl = Array.from(dialog().querySelectorAll("label")).find(
    (l) => l.textContent?.trim() === label,
  );
  if (!labelEl) throw new Error(`нет поля «${label}»`);
  const control = document.getElementById(labelEl.htmlFor);
  if (!control) throw new Error(`поле «${label}» не связано с label`);
  return control as HTMLInputElement | HTMLSelectElement;
}

async function select(label: string, value: string) {
  const control = field(label);
  control.value = value;
  control.dispatchEvent(new Event("change"));
  await flushPromises();
}

function fieldError(label: string): string | undefined {
  const control = field(label);
  const id = control.getAttribute("aria-describedby");
  return id ? document.getElementById(id)?.textContent?.trim() : undefined;
}

async function openDialog(page: VueWrapper) {
  const button = page.findAll("button").find((b) => b.text() === "Добавить");
  if (!button) throw new Error("нет кнопки «Добавить»");
  await button.trigger("click");
  await flushPromises();
}

async function clickInDialog(text: string) {
  const button = Array.from(dialog().querySelectorAll("button")).find(
    (b) => b.textContent?.trim() === text,
  );
  if (!button) throw new Error(`нет кнопки «${text}»`);
  button.click();
  await flushPromises();
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(new Date("2026-12-21T10:00:00+03:00"));
});

afterEach(() => {
  wrapper?.unmount();
  wrapper = undefined;
  document.body.innerHTML = "";
  vi.useRealTimers();
  vi.resetAllMocks();
});

describe("Список Личного времени", () => {
  it("показывает пункт навигации и интервалы по Москве", async () => {
    const page = await mountPage([morning, evening]);

    const nav = page.get('nav[aria-label="Разделы"]');
    expect(nav.find('a[href="/admin/personal-time"]').text()).toBe("Личное время");

    const items = page.findAll('[data-testid="personal-time-item"]');
    expect(items).toHaveLength(2);
    expect(items[0]!.get('[data-testid="personal-time-when"]').text()).toBe(
      "Вторник, 22 декабря, 10:00–12:00",
    );
    expect(items[1]!.get('[data-testid="personal-time-when"]').text()).toBe(
      "Среда, 23 декабря, 15:00–18:00",
    );
  });

  it("показывает пустой список без ошибки", async () => {
    const page = await mountPage([]);
    expect(page.get('[data-testid="personal-time-page"]').text()).toContain(
      "Личного времени пока нет",
    );
  });
});

describe("Создание Личного времени", () => {
  it("предлагает рабочие дни 14-дневного окна и сетку 30 минут 09:00–18:00", async () => {
    const page = await mountPage();
    await openDialog(page);

    const days = Array.from((field("День") as HTMLSelectElement).options);
    expect(days).toHaveLength(10);
    expect(days[0]!.value).toBe("2026-12-21");
    expect(days[days.length - 1]!.value).toBe("2027-01-01");
    expect(days.map((d) => d.textContent)).not.toContain("Суббота, 26 декабря");

    const starts = Array.from((field("Начало") as HTMLSelectElement).options).map((o) => o.value);
    const ends = Array.from((field("Конец") as HTMLSelectElement).options).map((o) => o.value);
    expect(starts[0]).toBe("09:00");
    expect(starts[starts.length - 1]).toBe("17:30");
    expect(ends[0]).toBe("09:30");
    expect(ends[ends.length - 1]).toBe("18:00");
    expect(field("День").value).toBe("2026-12-22");
  });

  it("создаёт интервал, закрывает окно и показывает его в списке", async () => {
    const page = await mountPage();
    await openDialog(page);

    await select("День", "2026-12-22");
    await select("Начало", "10:00");
    await select("Конец", "12:00");
    vi.mocked(apiCreatePersonalTime).mockResolvedValue(createOk(morning));
    vi.mocked(apiListPersonalTime).mockResolvedValue(listOk([morning]));
    await clickInDialog("Создать");

    expect(apiCreatePersonalTime).toHaveBeenCalledWith({
      body: { start: "2026-12-22T10:00:00+03:00", end: "2026-12-22T12:00:00+03:00" },
    });
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(page.get('[data-testid="personal-time-when"]').text()).toBe(
      "Вторник, 22 декабря, 10:00–12:00",
    );
  });

  it("берёт варианты и «Весь день» из текущих Рабочих часов", async () => {
    const page = await mountPage([], { start: "10:00", end: "14:00" });
    await openDialog(page);

    const starts = Array.from((field("Начало") as HTMLSelectElement).options).map((o) => o.value);
    const ends = Array.from((field("Конец") as HTMLSelectElement).options).map((o) => o.value);
    expect(starts[0]).toBe("10:00");
    expect(starts[starts.length - 1]).toBe("13:30");
    expect(ends[0]).toBe("10:30");
    expect(ends[ends.length - 1]).toBe("14:00");

    await clickInDialog("Весь день");
    expect(field("Начало").value).toBe("10:00");
    expect(field("Конец").value).toBe("14:00");
  });

  it("показывает ошибку, если Рабочие часы не загрузились", async () => {
    const page = await mountPage();
    vi.mocked(apiGetWorkingHours).mockResolvedValue({
      data: undefined,
      error: "Internal Server Error",
    } as unknown as WorkingHoursResult);
    await openDialog(page);

    expect(dialog().textContent).toContain("Не удалось загрузить Рабочие часы");
    expect((field("Начало") as HTMLSelectElement).disabled).toBe(true);
  });

  it("кнопка «Весь день» подставляет 09:00–18:00", async () => {
    const page = await mountPage();
    await openDialog(page);

    await clickInDialog("Весь день");
    expect(field("Начало").value).toBe("09:00");
    expect(field("Конец").value).toBe("18:00");

    const fullDay: PersonalTime = {
      ...morning,
      start: "2026-12-22T09:00:00+03:00",
      end: "2026-12-22T18:00:00+03:00",
    };
    vi.mocked(apiCreatePersonalTime).mockResolvedValue(createOk(fullDay));
    vi.mocked(apiListPersonalTime).mockResolvedValue(listOk([fullDay]));
    await clickInDialog("Создать");

    expect(apiCreatePersonalTime).toHaveBeenCalledWith({
      body: { start: "2026-12-22T09:00:00+03:00", end: "2026-12-22T18:00:00+03:00" },
    });
  });

  it("показывает validation_failed у полей Начало и Конец", async () => {
    const page = await mountPage();
    await openDialog(page);

    vi.mocked(apiCreatePersonalTime).mockResolvedValue(
      createFailed(400, {
        code: "validation_failed",
        message: "Проверьте поля Личного времени",
        fields: [
          { field: "start", message: "Начало должно быть позже текущего времени" },
          { field: "end", message: "Конец должен быть позже начала" },
        ],
      }),
    );
    await clickInDialog("Создать");

    expect(fieldError("Начало")).toBe("Начало должно быть позже текущего времени");
    expect(fieldError("Конец")).toBe("Конец должен быть позже начала");
    expect(document.querySelector('[role="dialog"]')).not.toBeNull();
  });

  it("показывает понятный текст booking_conflict", async () => {
    const page = await mountPage();
    await openDialog(page);

    vi.mocked(apiCreatePersonalTime).mockResolvedValue(
      createFailed(409, {
        code: "booking_conflict",
        message: "Это время пересекается с существующей Записью или другим Личным временем",
      }),
    );
    await clickInDialog("Создать");

    expect(dialog().textContent).toContain(
      "Это время пересекается с существующей Записью или другим Личным временем",
    );
  });
});

describe("Удаление Личного времени", () => {
  it("показывает ошибку удаления и оставляет интервал в списке", async () => {
    const page = await mountPage([morning]);
    vi.mocked(apiDeletePersonalTime).mockResolvedValue(
      deleteFailed(404, { code: "not_found", message: "Личное время не найдено" }),
    );

    await page.get('[data-testid="delete-personal-time"]').trigger("click");
    await flushPromises();

    expect(page.get('[role="alert"]').text()).toBe("Личное время не найдено");
    expect(page.findAll('[data-testid="personal-time-item"]')).toHaveLength(1);
  });

  it("удаляет интервал через SDK и обновляет список", async () => {
    const page = await mountPage([morning]);
    vi.mocked(apiDeletePersonalTime).mockResolvedValue(deleteOk());
    vi.mocked(apiListPersonalTime).mockResolvedValue(listOk([]));

    await page.get('[data-testid="delete-personal-time"]').trigger("click");
    await flushPromises();

    expect(apiDeletePersonalTime).toHaveBeenCalledWith({ path: { id: morning.id } });
    expect(page.findAll('[data-testid="personal-time-item"]')).toHaveLength(0);
    expect(page.get('[data-testid="personal-time-page"]').text()).toContain(
      "Личного времени пока нет",
    );
  });
});
