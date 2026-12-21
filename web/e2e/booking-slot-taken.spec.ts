import { expect, test } from "@playwright/test";

import { scenarioDay } from "./support/days.ts";

// День 2 (среда) принадлежит этому сценарию: Записи в нём создаёт только он.
const day = scenarioDay(2);

test("Слот заняли через API, пока Гость заполнял форму, — Гость видит баннер", async ({
  page,
  request,
}) => {
  // Гость открывает Календарь Консультации и выбирает 10:00–10:30 в своём дне.
  await page.goto("/book/konsultaciya");
  await page.locator(`[data-testid="calendar-day"][data-date="${day}"]`).click();
  const slot = page.getByTestId("slot").filter({ hasText: "10:00–10:30" });
  await expect(slot).toBeEnabled();
  await slot.click();

  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("10:00–10:30");
  await dialog.getByLabel("Имя").fill("Гость из браузера");
  await dialog.getByLabel("Email").fill("browser@example.com");

  // Тем временем этот же Слот занимает другой Гость — через настоящий API.
  const meetingType = await request.get("/api/meeting-types/konsultaciya");
  expect(meetingType.ok()).toBe(true);
  const { id } = (await meetingType.json()) as { id: string };
  const taken = await request.post("/api/bookings", {
    data: {
      meetingTypeId: id,
      start: `${day}T10:00:00+03:00`,
      name: "Гость через API",
      email: "api@example.com",
    },
  });
  expect(taken.status()).toBe(201);

  await dialog.getByRole("button", { name: "Записаться" }).click();

  await expect(page.getByRole("dialog")).toBeHidden();
  await expect(page.getByTestId("slot-taken-banner")).toContainText("Это время только что заняли");
  // Календарь перезагружен: Слот теперь занят.
  await expect(slot).toBeDisabled();
  await expect(slot).toContainText("занято");
  await expect(page.getByTestId("booking-confirmation")).toHaveCount(0);
});
