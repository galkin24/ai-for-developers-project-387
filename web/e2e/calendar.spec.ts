import { expect, test } from "@playwright/test";

import { scenarioDay } from "./support/days.ts";

// Браузер не в Москве: в Лос-Анджелесе 10:30 по Москве — ещё воскресенье 23:30.
// Время и даты на экране всё равно московские.
test.use({ timezoneId: "America/Los_Angeles" });

// Только чтение: смотрит сегодняшний день (offset 0), Записей не создаёт.
test("Гость видит Календарь по Москве при поясе браузера не по Москве", async ({ page }) => {
  await page.goto("/book/konsultaciya");

  const today = page.locator(`[data-testid="calendar-day"][data-date="${scenarioDay(0)}"]`);
  await expect(today).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByTestId("selected-day")).toHaveText("Понедельник, 21 декабря");
  // APP_NOW = 10:00, старт 10:00 уже не в будущем — первый Слот 10:30.
  await expect(page.getByTestId("slot-time").first()).toHaveText("10:30–11:00");
  await expect(page.getByTestId("slot-time").last()).toHaveText("17:30–18:00");

  await expect(page.getByTestId("calendar-day")).toHaveCount(14);
  const saturday = page.locator(`[data-testid="calendar-day"][data-date="${scenarioDay(5)}"]`);
  await expect(saturday).toBeDisabled();
});
