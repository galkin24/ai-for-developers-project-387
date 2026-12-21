import { expect, test } from "@playwright/test";

import { scenarioDay } from "./support/days.ts";
import { APP_NOW } from "./support/env.ts";

// День 1 (вторник, «завтра» от APP_NOW) принадлежит этому сценарию: Записи в нём создаёт только он.
const day = scenarioDay(1);

test("Сквозной сценарий: Гость выбирает Тип встречи в Каталоге, записывается на свободный Слот, Владелец видит Запись", async ({
  page,
}) => {
  // «Сегодня» раздела Владельца считает браузер: ставим его часы на APP_NOW сервера.
  // Подменяется только Date в браузере, ответы API настоящие.
  await page.clock.setFixedTime(new Date(APP_NOW));

  // Гость выбирает Тип встречи в Каталоге на главной.
  await page.goto("/");
  await page
    .getByTestId("meeting-type")
    .filter({ hasText: "Разбор проекта" })
    .getByRole("link")
    .click();
  await expect(page).toHaveURL(/\/book\/razbor-proekta$/);

  // Календарь: Гость выбирает свой день и свободный Слот 14:00–15:00.
  await page.locator(`[data-testid="calendar-day"][data-date="${day}"]`).click();
  const slot = page.getByTestId("slot").filter({ hasText: "14:00–15:00" });
  await expect(slot).toBeEnabled();
  await slot.click();

  // Форма Записи в модальном окне.
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Имя").fill("Гость предстоящих встреч");
  await dialog.getByLabel("Email").fill("upcoming@example.com");
  await dialog.getByLabel("Комментарий").fill("Хочу показать прототип");
  await dialog.getByRole("button", { name: "Записаться" }).click();

  // Подтверждение: Тип встречи, дата и время по Москве, Владелец, Гость.
  const confirmation = page.getByTestId("booking-confirmation");
  await expect(confirmation.getByTestId("booking-meeting-type")).toHaveText("Разбор проекта");
  await expect(confirmation.getByTestId("booking-when")).toHaveText(
    "Вторник, 22 декабря, 14:00–15:00 (Москва)",
  );
  await expect(confirmation.getByTestId("booking-owner")).toHaveText("Галкин Алексей");
  await expect(confirmation.getByTestId("booking-guest")).toHaveText(
    "Гость предстоящих встреч, upcoming@example.com",
  );

  // Ссылка из подтверждения ведёт обратно в Каталог, оттуда Владелец идёт в свой раздел.
  await confirmation.getByRole("link", { name: "← Ко всем типам встреч" }).click();
  await expect(page).toHaveURL(/\/$/);
  await page.getByRole("link", { name: "Для владельца" }).click();
  await expect(page).toHaveURL(/\/admin$/);

  const tomorrow = page.getByTestId("day-block").filter({ hasText: "Завтра" });
  const booking = tomorrow
    .getByTestId("upcoming-booking")
    .filter({ hasText: "upcoming@example.com" });
  await expect(booking.getByTestId("booking-time")).toHaveText("14:00–15:00");
  await expect(booking.getByTestId("booking-meeting-type")).toHaveText("Разбор проекта");
  await expect(booking.getByTestId("booking-guest")).toHaveText(
    "Гость предстоящих встреч · upcoming@example.com",
  );
  await expect(booking.getByTestId("booking-comment")).toHaveText("Хочу показать прототип");

  // В сетке на 14 дней у дня есть счётчик, по клику Запись видна в списке дня.
  const gridDay = page.locator(`[data-testid="meetings-day"][data-date="${day}"]`);
  await expect(gridDay.getByTestId("meetings-count")).toHaveText("1");
  await gridDay.click();
  const selected = page.getByTestId("selected-day-meetings");
  await expect(selected.getByTestId("selected-day-title")).toHaveText("Вторник, 22 декабря");
  await expect(selected.getByTestId("upcoming-booking")).toContainText("upcoming@example.com");
});
