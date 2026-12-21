import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import {
  apiCreateMeetingType,
  apiListMeetingTypes,
  apiUpdateMeetingType,
  type MeetingType,
} from "@/api/generated";

import App from "../../../App.vue";
import { createAppRouter } from "../../../router";

vi.mock("@/api/generated", () => ({
  apiGetWorkingHours: vi.fn(),
  apiUpdateOwner: vi.fn(),
  apiUpdateWorkingHours: vi.fn(),
  apiCreateMeetingType: vi.fn(),
  apiGetMeetingType: vi.fn(),
  apiGetOwner: vi.fn(),
  apiListMeetingTypes: vi.fn(),
  apiUpdateMeetingType: vi.fn(),
}));

type ListResult = Awaited<ReturnType<typeof apiListMeetingTypes>>;
type CreateResult = Awaited<ReturnType<typeof apiCreateMeetingType>>;
type UpdateResult = Awaited<ReturnType<typeof apiUpdateMeetingType>>;

const konsultaciya: MeetingType = {
  id: "5d2c8e71-3a4b-4f6c-8e9d-1b2a3c4d5e62",
  slug: "konsultaciya",
  name: "Консультация",
  description: "Разберём ваш вопрос.",
  durationMinutes: 30,
};

const audit: MeetingType = {
  id: "7c1d2e3f-4a5b-4c6d-8e7f-9a0b1c2d3e4f",
  slug: "audit-koda",
  name: "Аудит кода",
  description: "Смотрим код вместе.",
  durationMinutes: 90,
};

function listOk(meetingTypes: MeetingType[]): ListResult {
  return { data: { meetingTypes }, error: undefined } as ListResult;
}

function createOk(meetingType: MeetingType): CreateResult {
  return { data: meetingType, error: undefined } as CreateResult;
}

// Тела ошибок — как их отдаёт сервер по ADR-0002.
function createFailed(status: number, error: object): CreateResult {
  return {
    data: undefined,
    error,
    response: new Response(null, { status }),
  } as unknown as CreateResult;
}

let wrapper: VueWrapper | undefined;

async function mountPage() {
  const router = createAppRouter(createMemoryHistory());
  await router.push("/admin/meeting-types");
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

function field(label: string): HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement {
  const labelEl = Array.from(dialog().querySelectorAll("label")).find(
    (l) => l.textContent?.trim() === label,
  );
  if (!labelEl) throw new Error(`нет поля «${label}»`);
  const control = document.getElementById(labelEl.htmlFor);
  if (!control) throw new Error(`поле «${label}» не связано с label`);
  return control as HTMLInputElement;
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

async function openCreateDialog(page: VueWrapper) {
  const button = page.findAll("button").find((b) => b.text() === "Новый тип");
  if (!button) throw new Error("нет кнопки «Новый тип»");
  await button.trigger("click");
  await flushPromises();
}

/** Видимая кнопка окна: шаги правки переключаются через v-show, скрытые кнопки остаются в DOM. */
async function clickInDialog(text: string) {
  const button = Array.from(dialog().querySelectorAll("button")).find(
    (b) => b.textContent?.trim() === text && b.closest('[style*="display: none"]') === null,
  );
  if (!button) throw new Error(`нет кнопки «${text}»`);
  button.click();
  await flushPromises();
}

async function submit() {
  await clickInDialog("Создать");
}

function updateOk(meetingType: MeetingType): UpdateResult {
  return { data: meetingType, error: undefined } as UpdateResult;
}

async function openEditDialog(page: VueWrapper, name: string) {
  const item = page
    .findAll('[data-testid="admin-meeting-type"]')
    .find((i) => i.find("h3").text() === name);
  if (!item) throw new Error(`нет Типа встречи «${name}»`);
  await item.get('[data-testid="edit-meeting-type"]').trigger("click");
  await flushPromises();
}

function slugChangeConfirm(): HTMLElement | null {
  const el = document.querySelector<HTMLElement>('[data-testid="slug-change-confirm"]');
  return el && el.style.display !== "none" ? el : null;
}

beforeEach(() => {
  vi.mocked(apiListMeetingTypes).mockResolvedValue(listOk([konsultaciya]));
});

afterEach(() => {
  wrapper?.unmount();
  wrapper = undefined;
  vi.resetAllMocks();
});

describe("Список Типов встреч", () => {
  it("показывает Типы встреч с публичными ссылками /book/{slug}", async () => {
    const page = await mountPage();

    const items = page.findAll('[data-testid="admin-meeting-type"]');
    expect(items).toHaveLength(1);
    expect(items[0]!.text()).toContain("Консультация");
    expect(items[0]!.text()).toContain("30 мин");
    const link = items[0]!.get('a[href="/book/konsultaciya"]');
    expect(link.text()).toContain("/book/konsultaciya");
  });
});

describe("Создание Типа встречи", () => {
  it("подсказывает Слаг транслитерацией названия", async () => {
    const page = await mountPage();
    await openCreateDialog(page);

    await type("Название", "Разбор проекта");
    expect(field("Слаг").value).toBe("razbor-proekta");

    await type("Название", "Щука и ёж");
    expect(field("Слаг").value).toBe("shchuka-i-ezh");
  });

  it("не перезаписывает Слаг, исправленный вручную", async () => {
    const page = await mountPage();
    await openCreateDialog(page);

    await type("Название", "Разбор");
    await type("Слаг", "moy-slag");
    await type("Название", "Разбор проекта");

    expect(field("Слаг").value).toBe("moy-slag");
  });

  it("создаёт Тип, закрывает окно и показывает его в списке", async () => {
    const page = await mountPage();
    await openCreateDialog(page);

    await type("Название", "Аудит кода");
    await type("Описание", "Смотрим код вместе.");
    await type("Длительность", "90");
    vi.mocked(apiCreateMeetingType).mockResolvedValue(createOk(audit));
    vi.mocked(apiListMeetingTypes).mockResolvedValue(listOk([konsultaciya, audit]));
    await submit();

    expect(apiCreateMeetingType).toHaveBeenCalledWith({
      body: {
        slug: "audit-koda",
        name: "Аудит кода",
        description: "Смотрим код вместе.",
        durationMinutes: 90,
      },
    });
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(page.find('a[href="/book/audit-koda"]').exists()).toBe(true);
  });

  it("показывает slug_taken у поля Слага и оставляет окно открытым", async () => {
    const page = await mountPage();
    await openCreateDialog(page);

    await type("Название", "Консультация");
    vi.mocked(apiCreateMeetingType).mockResolvedValue(
      createFailed(409, { code: "slug_taken", message: "Слаг уже занят другим типом встречи" }),
    );
    await submit();

    expect(fieldError("Слаг")).toBe("Слаг уже занят другим типом встречи");
    expect(field("Слаг").getAttribute("aria-invalid")).toBe("true");
    expect(field("Название").value).toBe("Консультация");
  });

  it("показывает ошибки validation_failed у своих полей", async () => {
    const page = await mountPage();
    await openCreateDialog(page);

    vi.mocked(apiCreateMeetingType).mockResolvedValue(
      createFailed(400, {
        code: "validation_failed",
        message: "Проверьте поля типа встречи",
        fields: [
          { field: "name", message: "Название — от 1 до 100 символов" },
          {
            field: "slug",
            message:
              "Только латинские буквы a-z, цифры и одиночные дефисы между ними, от 3 до 64 символов",
          },
        ],
      }),
    );
    await submit();

    expect(fieldError("Название")).toBe("Название — от 1 до 100 символов");
    expect(fieldError("Слаг")).toBe(
      "Только латинские буквы a-z, цифры и одиночные дефисы между ними, от 3 до 64 символов",
    );
    expect(fieldError("Описание")).toBeUndefined();
  });

  it("предлагает длительности 15, 30, 45, 60, 90 и 120 минут", async () => {
    const page = await mountPage();
    await openCreateDialog(page);

    const options = Array.from((field("Длительность") as HTMLSelectElement).options);
    expect(options.map((o) => [o.value, o.textContent?.trim()])).toEqual([
      ["15", "15 мин"],
      ["30", "30 мин"],
      ["45", "45 мин"],
      ["60", "1 ч"],
      ["90", "1 ч 30 мин"],
      ["120", "2 ч"],
    ]);
  });
});

describe("Правка Типа встречи", () => {
  it("открывает форму с текущими полями, длительность только для чтения", async () => {
    const page = await mountPage();
    await openEditDialog(page, "Консультация");

    expect(dialog().textContent).toContain("Изменить тип встречи");
    expect(field("Название").value).toBe("Консультация");
    expect(field("Слаг").value).toBe("konsultaciya");
    expect(field("Описание").value).toBe("Разберём ваш вопрос.");
    const duration = field("Длительность");
    expect(duration).toBeInstanceOf(HTMLInputElement);
    expect(duration.value).toBe("30 мин");
    expect(duration.hasAttribute("readonly")).toBe(true);
  });

  it("сохраняет без диалога, если Слаг не менялся", async () => {
    const page = await mountPage();
    await openEditDialog(page, "Консультация");

    await type("Название", "Консультация+");
    const updated = { ...konsultaciya, name: "Консультация+" };
    vi.mocked(apiUpdateMeetingType).mockResolvedValue(updateOk(updated));
    vi.mocked(apiListMeetingTypes).mockResolvedValue(listOk([updated]));
    await clickInDialog("Сохранить");

    expect(slugChangeConfirm()).toBeNull();
    expect(apiUpdateMeetingType).toHaveBeenCalledWith({
      path: { id: konsultaciya.id },
      body: { slug: "konsultaciya", name: "Консультация+", description: "Разберём ваш вопрос." },
    });
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(page.find('[data-testid="admin-meeting-type"] h3').text()).toBe("Консультация+");
  });

  it("при смене Слага показывает старую и новую ссылку и сохраняет после подтверждения", async () => {
    const page = await mountPage();
    await openEditDialog(page, "Консультация");

    await type("Слаг", "konsultaciya-pro");
    await clickInDialog("Сохранить");

    const confirm = slugChangeConfirm();
    expect(confirm).not.toBeNull();
    expect(confirm!.querySelector('[data-testid="old-link"]')?.textContent).toContain(
      "/book/konsultaciya",
    );
    expect(confirm!.querySelector('[data-testid="new-link"]')?.textContent).toContain(
      "/book/konsultaciya-pro",
    );
    expect(dialog().textContent).toContain("Разосланные ссылки перестанут работать");
    expect(apiUpdateMeetingType).not.toHaveBeenCalled();

    const updated = { ...konsultaciya, slug: "konsultaciya-pro" };
    vi.mocked(apiUpdateMeetingType).mockResolvedValue(updateOk(updated));
    vi.mocked(apiListMeetingTypes).mockResolvedValue(listOk([updated]));
    await clickInDialog("Сменить Слаг");

    expect(apiUpdateMeetingType).toHaveBeenCalledWith({
      path: { id: konsultaciya.id },
      body: {
        slug: "konsultaciya-pro",
        name: "Консультация",
        description: "Разберём ваш вопрос.",
      },
    });
    expect(document.querySelector('[role="dialog"]')).toBeNull();
    expect(page.find('a[href="/book/konsultaciya-pro"]').exists()).toBe(true);
  });

  it("«Назад» в диалоге смены Слага возвращает к форме без сохранения", async () => {
    const page = await mountPage();
    await openEditDialog(page, "Консультация");

    await type("Слаг", "konsultaciya-pro");
    await clickInDialog("Сохранить");
    await clickInDialog("Назад");

    expect(slugChangeConfirm()).toBeNull();
    expect(field("Слаг").value).toBe("konsultaciya-pro");
    expect(apiUpdateMeetingType).not.toHaveBeenCalled();
  });

  it("показывает slug_taken у поля Слага после подтверждения", async () => {
    const page = await mountPage();
    await openEditDialog(page, "Консультация");

    await type("Слаг", "audit-koda");
    await clickInDialog("Сохранить");
    vi.mocked(apiUpdateMeetingType).mockResolvedValue({
      data: undefined,
      error: { code: "slug_taken", message: "Слаг уже занят другим типом встречи" },
      response: new Response(null, { status: 409 }),
    } as unknown as UpdateResult);
    await clickInDialog("Сменить Слаг");

    expect(slugChangeConfirm()).toBeNull();
    expect(fieldError("Слаг")).toBe("Слаг уже занят другим типом встречи");
    expect(field("Слаг").value).toBe("audit-koda");
  });
});
