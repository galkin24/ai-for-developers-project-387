import { expect, test } from "@playwright/test";

// Только чтение начальных Типов встреч: день и Тип встречи не занимает.
test("Гость открывает Каталог и переходит к шапке Типа встречи", async ({ page }) => {
  await page.goto("/");

  const card = page.getByTestId("meeting-type").filter({ hasText: "Консультация" });
  await expect(card.getByTestId("duration")).toHaveText("30 мин");
  await card.getByRole("link").click();

  await expect(page).toHaveURL(/\/book\/konsultaciya$/);
  const header = page.getByTestId("meeting-type-header");
  await expect(header.getByRole("heading", { level: 1 })).toHaveText("Консультация");
  await expect(header).toContainText("Разберём ваш вопрос и наметим, что делать дальше.");
  await expect(header.getByTestId("duration")).toHaveText("30 мин");
  await expect(header.getByTestId("time-zone")).toHaveText("Москва (UTC+3)");
});
