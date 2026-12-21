import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import {
  apiGetOwner,
  apiGetWorkingHours,
  apiUpdateOwner,
  apiUpdateWorkingHours,
  type Owner,
  type WorkingHours,
} from "@/api/generated";

import App from "../../../App.vue";
import { createAppRouter } from "../../../router";

vi.mock("@/api/generated", () => ({
  apiGetOwner: vi.fn(),
  apiGetWorkingHours: vi.fn(),
  apiUpdateOwner: vi.fn(),
  apiUpdateWorkingHours: vi.fn(),
}));

type OwnerResult = Awaited<ReturnType<typeof apiGetOwner>>;
type HoursResult = Awaited<ReturnType<typeof apiGetWorkingHours>>;
type UpdateOwnerResult = Awaited<ReturnType<typeof apiUpdateOwner>>;
type UpdateHoursResult = Awaited<ReturnType<typeof apiUpdateWorkingHours>>;

function ownerOk(owner: Owner): OwnerResult {
  return { data: owner, error: undefined } as OwnerResult;
}

function hoursOk(hours: WorkingHours): HoursResult {
  return { data: hours, error: undefined } as HoursResult;
}

function updateOwnerOk(owner: Owner): UpdateOwnerResult {
  return { data: owner, error: undefined } as UpdateOwnerResult;
}

function updateOwnerFailed(status: number, error: object): UpdateOwnerResult {
  return {
    data: undefined,
    error,
    response: new Response(null, { status }),
  } as unknown as UpdateOwnerResult;
}

function updateHoursOk(hours: WorkingHours): UpdateHoursResult {
  return { data: hours, error: undefined } as UpdateHoursResult;
}

function updateHoursFailed(status: number, error: object): UpdateHoursResult {
  return {
    data: undefined,
    error,
    response: new Response(null, { status }),
  } as unknown as UpdateHoursResult;
}

let wrapper: VueWrapper | undefined;

async function mountPage() {
  vi.mocked(apiGetOwner).mockResolvedValue(
    ownerOk({ name: "Анна Смирнова", bio: "Консультирую по Go" }),
  );
  vi.mocked(apiGetWorkingHours).mockResolvedValue(hoursOk({ start: "09:00", end: "18:00" }));
  const router = createAppRouter(createMemoryHistory());
  await router.push("/admin/settings");
  wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body });
  await flushPromises();
  return wrapper;
}

function form(testID: string): HTMLElement {
  const el = document.querySelector<HTMLElement>(`[data-testid="${testID}"]`);
  if (!el) throw new Error(`нет формы ${testID}`);
  return el;
}

function field(label: string): HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement {
  const labelEl = Array.from(document.querySelectorAll("label")).find(
    (l) => l.textContent?.trim() === label,
  );
  if (!labelEl) throw new Error(`нет поля «${label}»`);
  const control = document.getElementById(labelEl.htmlFor);
  if (!control) throw new Error(`поле «${label}» не связано с label`);
  return control as HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement;
}

async function type(label: string, value: string) {
  const control = field(label);
  control.value = value;
  control.dispatchEvent(new Event(control instanceof HTMLSelectElement ? "change" : "input"));
  await flushPromises();
}

function fieldError(label: string): string | undefined {
  const control = field(label);
  const id = control.getAttribute("aria-describedby");
  return id ? document.getElementById(id)?.textContent?.trim() : undefined;
}

async function clickButton(root: ParentNode, text: string) {
  const button = Array.from(root.querySelectorAll("button")).find(
    (b) => b.textContent?.trim() === text,
  );
  if (!button) throw new Error(`нет кнопки «${text}»`);
  button.click();
  await flushPromises();
}

beforeEach(() => {
  vi.clearAllMocks();
});

afterEach(() => {
  wrapper?.unmount();
  wrapper = undefined;
  document.body.innerHTML = "";
  vi.resetAllMocks();
});

describe("Раздел «Настройки»", () => {
  it("загружает и показывает текущие профиль и Рабочие часы", async () => {
    await mountPage();

    expect(field("Имя").value).toBe("Анна Смирнова");
    expect(field("Описание").value).toBe("Консультирую по Go");
    expect(field("Начало").value).toBe("09:00");
    expect(field("Конец").value).toBe("18:00");

    const hours = Array.from((field("Начало") as HTMLSelectElement).options).map((o) => o.value);
    expect(hours[0]).toBe("07:00");
    expect(hours[hours.length - 1]).toBe("23:00");
    expect(hours).toContain("10:00");
    expect(hours).toContain("14:00");
  });

  it("показывает ошибку загрузки и повторяет запрос", async () => {
    vi.mocked(apiGetOwner).mockResolvedValue({
      data: undefined,
      error: "Internal Server Error",
    } as unknown as OwnerResult);
    vi.mocked(apiGetWorkingHours).mockResolvedValue(hoursOk({ start: "09:00", end: "18:00" }));
    const router = createAppRouter(createMemoryHistory());
    await router.push("/admin/settings");
    wrapper = mount(App, { global: { plugins: [router] }, attachTo: document.body });
    await flushPromises();

    const alert = document.querySelector('[role="alert"]');
    expect(alert?.textContent).toContain("Не удалось загрузить настройки");

    vi.mocked(apiGetOwner).mockResolvedValue(ownerOk({ name: "Анна Смирнова" }));
    await clickButton(document.body, "Повторить");

    expect(field("Имя").value).toBe("Анна Смирнова");
  });

  it("сохраняет профиль через PATCH и обновляет поля и сообщение об успехе", async () => {
    await mountPage();
    await type("Имя", "  Мария Иванова  ");
    await type("Описание", "");
    vi.mocked(apiUpdateOwner).mockResolvedValue(updateOwnerOk({ name: "Мария Иванова" }));

    await clickButton(form("profile-settings-form"), "Сохранить профиль");

    expect(apiUpdateOwner).toHaveBeenCalledWith({
      body: { name: "  Мария Иванова  ", bio: "" },
    });
    expect(field("Имя").value).toBe("Мария Иванова");
    expect(field("Описание").value).toBe("");
    expect(form("profile-settings-form").textContent).toContain("Профиль сохранён");
  });

  it("показывает ошибки полей профиля из validation_failed", async () => {
    await mountPage();
    vi.mocked(apiUpdateOwner).mockResolvedValue(
      updateOwnerFailed(400, {
        code: "validation_failed",
        message: "Проверьте поля профиля",
        fields: [
          { field: "name", message: "Имя — от 1 до 100 символов" },
          { field: "bio", message: "Описание — не длиннее 500 символов" },
        ],
      }),
    );

    await clickButton(form("profile-settings-form"), "Сохранить профиль");

    expect(fieldError("Имя")).toBe("Имя — от 1 до 100 символов");
    expect(fieldError("Описание")).toBe("Описание — не длиннее 500 символов");
    expect(field("Имя").value).toBe("Анна Смирнова");
  });

  it("показывает общую ошибку сохранения профиля", async () => {
    await mountPage();
    vi.mocked(apiUpdateOwner).mockResolvedValue(
      updateOwnerFailed(500, { code: "internal", message: "Внутренняя ошибка сервера" }),
    );

    await clickButton(form("profile-settings-form"), "Сохранить профиль");

    const alert = form("profile-settings-form").querySelector('[role="alert"]');
    expect(alert?.textContent).toContain("Внутренняя ошибка сервера");
  });

  it("сохраняет Рабочие часы через PUT и обновляет значения на экране", async () => {
    await mountPage();
    await type("Начало", "10:00");
    await type("Конец", "14:00");
    vi.mocked(apiUpdateWorkingHours).mockResolvedValue(
      updateHoursOk({ start: "10:00", end: "14:00" }),
    );

    await clickButton(form("working-hours-form"), "Сохранить часы");

    expect(apiUpdateWorkingHours).toHaveBeenCalledWith({
      body: { start: "10:00", end: "14:00" },
    });
    expect(field("Начало").value).toBe("10:00");
    expect(field("Конец").value).toBe("14:00");
    expect(form("working-hours-form").textContent).toContain("Рабочие часы сохранены");
  });

  it("показывает ошибки полей Рабочих часов и общую ошибку", async () => {
    await mountPage();
    vi.mocked(apiUpdateWorkingHours).mockResolvedValue(
      updateHoursFailed(400, {
        code: "validation_failed",
        message: "Проверьте поля Рабочих часов",
        fields: [
          { field: "start", message: "Начало должно быть не раньше 07:00" },
          { field: "end", message: "Рабочие часы должны длиться не меньше 4 часов" },
        ],
      }),
    );

    await clickButton(form("working-hours-form"), "Сохранить часы");

    expect(fieldError("Начало")).toBe("Начало должно быть не раньше 07:00");
    expect(fieldError("Конец")).toBe("Рабочие часы должны длиться не меньше 4 часов");
    expect(field("Начало").value).toBe("09:00");

    vi.mocked(apiUpdateWorkingHours).mockResolvedValue(
      updateHoursFailed(500, { code: "internal", message: "Внутренняя ошибка сервера" }),
    );
    await clickButton(form("working-hours-form"), "Сохранить часы");

    const alert = form("working-hours-form").querySelector('[role="alert"]');
    expect(alert?.textContent).toContain("Внутренняя ошибка сервера");
  });
});
