import { flushPromises, mount } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import {
  apiGetOwner,
  apiGetWorkingHours,
  apiListMeetingTypes,
  apiListPersonalTime,
  apiListUpcomingBookings,
} from "@/api/generated";

import App from "../../App.vue";
import { createAppRouter } from "../../router";

vi.mock("@/api/generated", () => ({
  apiGetWorkingHours: vi.fn(),
  apiUpdateOwner: vi.fn(),
  apiUpdateWorkingHours: vi.fn(),
  apiGetMeetingType: vi.fn(),
  apiGetOwner: vi.fn(),
  apiListMeetingTypes: vi.fn(),
  apiListPersonalTime: vi.fn(),
  apiListUpcomingBookings: vi.fn(),
}));

type ListResult = Awaited<ReturnType<typeof apiListMeetingTypes>>;
type OwnerResult = Awaited<ReturnType<typeof apiGetOwner>>;

async function mountAt(path: string) {
  const router = createAppRouter(createMemoryHistory());
  await router.push(path);
  const wrapper = mount(App, { global: { plugins: [router] } });
  await flushPromises();
  return { wrapper, router };
}

beforeEach(() => {
  vi.mocked(apiListUpcomingBookings).mockResolvedValue({
    data: { bookings: [] },
    error: undefined,
  } as Awaited<ReturnType<typeof apiListUpcomingBookings>>);
  vi.mocked(apiListMeetingTypes).mockResolvedValue({
    data: { meetingTypes: [] },
    error: undefined,
  } as ListResult);
  vi.mocked(apiGetOwner).mockResolvedValue({
    data: { name: "Анна Смирнова" },
    error: undefined,
  } as OwnerResult);
  vi.mocked(apiListPersonalTime).mockResolvedValue({
    data: { personalTime: [] },
    error: undefined,
  } as Awaited<ReturnType<typeof apiListPersonalTime>>);
  vi.mocked(apiGetWorkingHours).mockResolvedValue({
    data: { start: "09:00", end: "18:00" },
    error: undefined,
  } as Awaited<ReturnType<typeof apiGetWorkingHours>>);
});

describe("Вход в раздел Владельца", () => {
  it("ссылка «Для владельца» в подвале главной ведёт на /admin", async () => {
    const { wrapper, router } = await mountAt("/");

    const link = wrapper.get('footer a[href="/admin"]');
    expect(link.text()).toBe("Для владельца");

    await link.trigger("click");
    await flushPromises();

    expect(router.currentRoute.value.fullPath).toBe("/admin");
    expect(wrapper.find('[data-testid="admin-section"]').exists()).toBe(true);
  });
});

function tabs(wrapper: Awaited<ReturnType<typeof mountAt>>["wrapper"]) {
  return wrapper.get('nav[aria-label="Разделы"]').findAll("a");
}

function activeTab(wrapper: Awaited<ReturnType<typeof mountAt>>["wrapper"]) {
  return tabs(wrapper)
    .filter((tab) => tab.attributes("aria-current") === "page")
    .map((tab) => tab.text());
}

describe("Вкладки раздела Владельца", () => {
  it("на /admin активна вкладка «Предстоящие встречи» и показана её страница", async () => {
    const { wrapper } = await mountAt("/admin");

    expect(tabs(wrapper).map((tab) => [tab.text(), tab.attributes("href")])).toEqual([
      ["Предстоящие встречи", "/admin"],
      ["Типы встреч", "/admin/meeting-types"],
      ["Личное время", "/admin/personal-time"],
      ["Настройки", "/admin/settings"],
    ]);
    expect(activeTab(wrapper)).toEqual(["Предстоящие встречи"]);
    expect(wrapper.find('[data-testid="upcoming-meetings-page"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="meeting-types-page"]').exists()).toBe(false);
  });

  it("/admin/meeting-types открывается напрямую с активной вкладкой «Типы встреч»", async () => {
    const { wrapper } = await mountAt("/admin/meeting-types");

    expect(activeTab(wrapper)).toEqual(["Типы встреч"]);
    expect(wrapper.find('[data-testid="meeting-types-page"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="upcoming-meetings-page"]').exists()).toBe(false);
  });

  it("/admin/personal-time открывается напрямую с активной вкладкой «Личное время»", async () => {
    const { wrapper } = await mountAt("/admin/personal-time");

    expect(activeTab(wrapper)).toEqual(["Личное время"]);
    expect(wrapper.find('[data-testid="personal-time-page"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="upcoming-meetings-page"]').exists()).toBe(false);
  });

  it("/admin/settings открывается напрямую с активной вкладкой «Настройки»", async () => {
    const { wrapper } = await mountAt("/admin/settings");

    expect(activeTab(wrapper)).toEqual(["Настройки"]);
    expect(wrapper.find('[data-testid="settings-page"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="upcoming-meetings-page"]').exists()).toBe(false);
  });

  it("вкладки переключают маршрут туда и обратно", async () => {
    const { wrapper, router } = await mountAt("/admin");

    await tabs(wrapper)[1]!.trigger("click");
    await flushPromises();
    expect(router.currentRoute.value.fullPath).toBe("/admin/meeting-types");
    expect(activeTab(wrapper)).toEqual(["Типы встреч"]);
    expect(wrapper.find('[data-testid="meeting-types-page"]').exists()).toBe(true);

    await tabs(wrapper)[0]!.trigger("click");
    await flushPromises();
    expect(router.currentRoute.value.fullPath).toBe("/admin");
    expect(activeTab(wrapper)).toEqual(["Предстоящие встречи"]);
    expect(wrapper.find('[data-testid="upcoming-meetings-page"]').exists()).toBe(true);
  });

  it("в шапке раздела есть пустое место под действия Владельца", async () => {
    const { wrapper } = await mountAt("/admin");

    const actions = wrapper.get('[data-testid="admin-actions"]');
    expect(actions.element.children).toHaveLength(0);
  });
});
