import { expect, test } from "@playwright/test";

import { scenarioDay } from "./support/days.ts";
import { APP_NOW } from "./support/env.ts";

// День 3 (четверг) принадлежит этому сценарию: данные в нём создаёт только он.
const day = scenarioDay(3);

test("Личное время: Владелец закрывает часы, Гость не может записаться, после удаления запись проходит", async ({
  page,
}) => {
  // «Сегодня» формы Личного времени считает браузер: ставим его часы на APP_NOW сервера.
  // Подменяется только Date в браузере, ответы API настоящие.
  await page.clock.setFixedTime(new Date(APP_NOW));

  // Владелец открывает раздел «Личное время» через навигацию /admin.
  await page.goto("/admin");
  await page.getByRole("link", { name: "Личное время" }).click();
  await expect(page).toHaveURL(/\/admin\/personal-time$/);

  // Создаёт интервал 10:00–12:00 в своём дне.
  await page.getByRole("button", { name: "Добавить" }).click();
  const dialog = page.getByRole("dialog", { name: "Новое личное время" });
  await dialog.getByLabel("День").selectOption(day);
  await dialog.getByLabel("Начало").selectOption("10:00");
  await dialog.getByLabel("Конец").selectOption("12:00");
  await dialog.getByRole("button", { name: "Создать" }).click();
  await expect(dialog).toBeHidden();

  const item = page.getByTestId("personal-time-item").filter({ hasText: "10:00–12:00" });
  await expect(item.getByTestId("personal-time-when")).toContainText("Четверг, 24 декабря");
  await expect(item.getByTestId("personal-time-when")).toHaveText(
    "Четверг, 24 декабря, 10:00–12:00",
  );

  // Гость видит пересекающиеся Слоты Консультации занятыми, соседние — свободными.
  await page.goto("/book/konsultaciya");
  await page.locator(`[data-testid="calendar-day"][data-date="${day}"]`).click();
  for (const time of ["10:00–10:30", "10:30–11:00", "11:00–11:30", "11:30–12:00"]) {
    const slot = page.getByTestId("slot").filter({ hasText: time });
    await expect(slot).toBeDisabled();
    await expect(slot).toContainText("занято");
  }
  await expect(page.getByTestId("slot").filter({ hasText: "09:30–10:00" })).toBeEnabled();
  await expect(page.getByTestId("slot").filter({ hasText: "12:00–12:30" })).toBeEnabled();

  // Владелец удаляет Личное время.
  await page.goto("/admin/personal-time");
  const created = page.getByTestId("personal-time-item").filter({ hasText: "10:00–12:00" });
  await created.getByTestId("delete-personal-time").click();
  await expect(
    page.getByTestId("personal-time-item").filter({ hasText: "10:00–12:00" }),
  ).toHaveCount(0);

  // Слоты снова свободны: Гость записывается на 10:00–10:30.
  await page.goto("/book/konsultaciya");
  await page.locator(`[data-testid="calendar-day"][data-date="${day}"]`).click();
  const slot = page.getByTestId("slot").filter({ hasText: "10:00–10:30" });
  await expect(slot).toBeEnabled();
  await slot.click();

  const bookingDialog = page.getByRole("dialog");
  await bookingDialog.getByLabel("Имя").fill("Гость после личного времени");
  await bookingDialog.getByLabel("Email").fill("personal-time@example.com");
  await bookingDialog.getByRole("button", { name: "Записаться" }).click();

  const confirmation = page.getByTestId("booking-confirmation");
  await expect(confirmation.getByTestId("booking-when")).toHaveText(
    "Четверг, 24 декабря, 10:00–10:30 (Москва)",
  );
  await expect(confirmation.getByTestId("booking-guest")).toHaveText(
    "Гость после личного времени, personal-time@example.com",
  );
});
