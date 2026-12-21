import { expect, test } from "@playwright/test";

// Сценарий создаёт свой Тип встречи «E2E Правка типа» (Слаг e2e-pravka-tipa), правит его
// в «E2E Правка типа, новое» (Слаг e2e-pravka-tipa-novoe) и Записей не делает.
// Эти Слаги и названия больше не использует ни один сценарий; начальные Типы встреч не трогаются.
test("Владелец создаёт и правит Тип встречи, тот появляется в Каталоге под новым Слагом", async ({
  page,
}) => {
  await page.goto("/admin/meeting-types");
  await page.getByRole("button", { name: "Новый тип" }).click();
  const createDialog = page.getByRole("dialog", { name: "Новый тип встречи" });
  await createDialog.getByLabel("Название").fill("E2E Правка типа");
  await expect(createDialog.getByLabel("Слаг")).toHaveValue("e2e-pravka-tipa");
  await createDialog.getByLabel("Длительность").selectOption("60");
  await createDialog.getByRole("button", { name: "Создать" }).click();
  await expect(createDialog).toBeHidden();

  const item = page.getByTestId("admin-meeting-type").filter({ hasText: "E2E Правка типа" });
  await item.getByRole("button", { name: "Изменить «E2E Правка типа»" }).click();

  const editDialog = page.getByRole("dialog", { name: "Изменить тип встречи" });
  await expect(editDialog.getByLabel("Длительность")).toHaveValue("1 ч");
  await expect(editDialog.getByLabel("Длительность")).not.toBeEditable();
  await editDialog.getByLabel("Название").fill("E2E Правка типа, новое");
  await editDialog.getByLabel("Слаг").fill("e2e-pravka-tipa-novoe");
  await editDialog.getByLabel("Описание").fill("Описание после правки.");
  await editDialog.getByRole("button", { name: "Сохранить" }).click();

  const confirm = page.getByRole("dialog", { name: "Сменить Слаг?" });
  await expect(confirm).toContainText("Разосланные ссылки перестанут работать");
  await expect(confirm.getByTestId("old-link")).toHaveText("/book/e2e-pravka-tipa");
  await expect(confirm.getByTestId("new-link")).toHaveText("/book/e2e-pravka-tipa-novoe");
  await confirm.getByRole("button", { name: "Сменить Слаг" }).click();
  await expect(confirm).toBeHidden();

  const edited = page
    .getByTestId("admin-meeting-type")
    .filter({ hasText: "E2E Правка типа, новое" });
  await expect(edited.getByRole("link", { name: "/book/e2e-pravka-tipa-novoe" })).toBeVisible();

  await page.goto("/");
  const card = page.getByTestId("meeting-type").filter({ hasText: "E2E Правка типа, новое" });
  await expect(card.getByTestId("duration")).toHaveText("1 ч");
  await card.getByRole("link").click();

  await expect(page).toHaveURL(/\/book\/e2e-pravka-tipa-novoe$/);
  const header = page.getByTestId("meeting-type-header");
  await expect(header.getByRole("heading", { level: 1 })).toHaveText("E2E Правка типа, новое");
  await expect(header).toContainText("Описание после правки.");

  // ADR-0001: старая ссылка больше не работает.
  await page.goto("/book/e2e-pravka-tipa");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Тип встречи не найден");
});
