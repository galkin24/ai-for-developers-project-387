import { expect, test } from "@playwright/test";

// Сценарий создаёт свой Тип встречи «E2E Создание типа» (Слаг e2e-sozdanie-tipa) и Записей не делает.
// Этот Слаг и название больше не использует ни один сценарий.
test("Владелец создаёт Тип встречи, тот появляется в Каталоге и открывается по ссылке", async ({
  page,
}) => {
  await page.goto("/admin/meeting-types");
  await page.getByRole("button", { name: "Новый тип" }).click();

  const dialog = page.getByRole("dialog", { name: "Новый тип встречи" });
  await dialog.getByLabel("Название").fill("E2E Создание типа");
  await expect(dialog.getByLabel("Слаг")).toHaveValue("e2e-sozdanie-tipa");
  await dialog.getByLabel("Описание").fill("Тип встречи из браузерного сценария.");
  await dialog.getByLabel("Длительность").selectOption("45");
  await dialog.getByRole("button", { name: "Создать" }).click();

  await expect(dialog).toBeHidden();
  const item = page.getByTestId("admin-meeting-type").filter({ hasText: "E2E Создание типа" });
  await expect(item.getByRole("link", { name: "/book/e2e-sozdanie-tipa" })).toBeVisible();

  // Тот же Слаг второй раз — ошибка у поля Слага.
  await page.getByRole("button", { name: "Новый тип" }).click();
  await dialog.getByLabel("Название").fill("E2E Создание типа");
  await dialog.getByRole("button", { name: "Создать" }).click();
  await expect(dialog.getByText("Слаг уже занят другим типом встречи")).toBeVisible();
  await dialog.getByRole("button", { name: "Отмена" }).click();

  await page.goto("/");
  const card = page.getByTestId("meeting-type").filter({ hasText: "E2E Создание типа" });
  await expect(card.getByTestId("duration")).toHaveText("45 мин");
  await card.getByRole("link").click();

  await expect(page).toHaveURL(/\/book\/e2e-sozdanie-tipa$/);
  const header = page.getByTestId("meeting-type-header");
  await expect(header.getByRole("heading", { level: 1 })).toHaveText("E2E Создание типа");
  await expect(header).toContainText("Тип встречи из браузерного сценария.");

  // Календарь нового Типа: Слоты по 45 минут, последний целиком в Рабочих часах.
  await expect(page.getByTestId("calendar-day")).toHaveCount(14);
  await expect(page.getByTestId("slot-time").first()).toHaveText("10:30–11:15");
  await expect(page.getByTestId("slot-time").last()).toHaveText("17:00–17:45");
});
