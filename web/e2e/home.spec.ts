import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

// Только чтение: главная страница, Записей не создаёт.
test("Главная содержит meta description и проходит проверку контраста axe-core", async ({
  page,
}) => {
  await page.goto("/");
  await expect(page.getByTestId("owner-initials")).toBeVisible();
  await expect(page.getByTestId("meeting-type").first()).toBeVisible();

  await expect(page.locator('meta[name="description"]')).toHaveAttribute(
    "content",
    "Запись на звонок к владельцу на свободное время в ближайшие 14 дней",
  );

  const results = await new AxeBuilder({ page }).withRules(["color-contrast"]).analyze();
  expect(results.violations).toEqual([]);
});
