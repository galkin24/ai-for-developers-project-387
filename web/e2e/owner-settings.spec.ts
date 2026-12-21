import { expect, test } from "@playwright/test";

import { scenarioDay } from "./support/days.ts";
import { APP_NOW } from "./support/env.ts";

// День 4 (пятница) принадлежит этому сценарию: Запись в нём создаёт только он.
const day = scenarioDay(4);

test("Владелец меняет профиль и Рабочие часы, Гость видит новый профиль и Слоты только в 10:00–14:00", async ({
  page,
  request,
}) => {
  await page.clock.setFixedTime(new Date(APP_NOW));

  const initialOwnerResponse = await request.get("/api/owner");
  expect(initialOwnerResponse.ok()).toBe(true);
  const initialOwner = (await initialOwnerResponse.json()) as { name: string; bio?: string };

  const initialHoursResponse = await request.get("/api/admin/working-hours");
  expect(initialHoursResponse.ok()).toBe(true);
  const initialHours = (await initialHoursResponse.json()) as { start: string; end: string };

  try {
    // Владелец открывает раздел «Настройки» через навигацию /admin.
    await page.goto("/admin");
    await page.getByRole("link", { name: "Настройки" }).click();
    await expect(page).toHaveURL(/\/admin\/settings$/);

    const profileForm = page.getByTestId("profile-settings-form");
    await profileForm.getByLabel("Имя").fill("E2E Настройки Владельца");
    await profileForm.getByLabel("Описание").fill("Описание из настроек Владельца.");
    await profileForm.getByRole("button", { name: "Сохранить профиль" }).click();
    await expect(profileForm.getByRole("status")).toHaveText("Профиль сохранён");

    const hoursForm = page.getByTestId("working-hours-form");
    await hoursForm.getByLabel("Начало").selectOption("10:00");
    await hoursForm.getByLabel("Конец").selectOption("14:00");
    await hoursForm.getByRole("button", { name: "Сохранить часы" }).click();
    await expect(hoursForm.getByRole("status")).toHaveText("Рабочие часы сохранены");

    // Гость видит новый профиль на главной странице.
    await page.goto("/");
    const owner = page.getByTestId("owner");
    await expect(owner.getByRole("heading", { name: "E2E Настройки Владельца" })).toBeVisible();
    await expect(owner.getByTestId("owner-bio")).toHaveText("Описание из настроек Владельца.");

    // Календарь Консультации: Слоты только внутри 10:00–14:00, сегодня — строго позже «сейчас».
    await page.goto("/book/konsultaciya");
    await expect(page.getByTestId("slot-time").first()).toHaveText("10:30–11:00");
    await expect(page.getByTestId("slot-time").last()).toHaveText("13:30–14:00");

    await page.locator(`[data-testid="calendar-day"][data-date="${day}"]`).click();
    await expect(page.getByTestId("slot-time")).toHaveCount(8);
    await expect(page.getByTestId("slot-time").first()).toHaveText("10:00–10:30");
    await expect(page.getByTestId("slot-time").last()).toHaveText("13:30–14:00");
    const saturday = page.locator(`[data-testid="calendar-day"][data-date="${scenarioDay(5)}"]`);
    await expect(saturday).toBeDisabled();

    // Обычная Запись на свободный Слот внутри нового графика работает.
    const slot = page.getByTestId("slot").filter({ hasText: "11:00–11:30" });
    await expect(slot).toBeEnabled();
    await slot.click();

    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Имя").fill("Гость настроек");
    await dialog.getByLabel("Email").fill("settings-e2e@example.com");
    await dialog.getByRole("button", { name: "Записаться" }).click();

    const confirmation = page.getByTestId("booking-confirmation");
    await expect(confirmation.getByTestId("booking-when")).toHaveText(
      "Пятница, 25 декабря, 11:00–11:30 (Москва)",
    );
  } finally {
    // Сценарий меняет глобальные настройки общего сервера: восстанавливаем их даже при падении.
    const [ownerRestored, hoursRestored] = await Promise.all([
      request.patch("/api/admin/owner", {
        data: { name: initialOwner.name, bio: initialOwner.bio ?? "" },
      }),
      request.put("/api/admin/working-hours", { data: initialHours }),
    ]);
    expect(ownerRestored.ok()).toBe(true);
    expect(hoursRestored.ok()).toBe(true);
  }
});
