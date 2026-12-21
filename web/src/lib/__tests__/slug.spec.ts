import { describe, expect, it } from "vitest";

import { suggestSlug } from "../slug";

describe("suggestSlug — Слаг из названия транслитерацией", () => {
  it.each([
    // Слаги начальных Типов встреч получены по тем же правилам.
    ["Знакомство", "znakomstvo"],
    ["Консультация", "konsultaciya"],
    ["Разбор проекта", "razbor-proekta"],
    ["Щука, ёж и чайник", "shchuka-ezh-i-chaynik"],
    ["Объём: съезд", "obem-sezd"],
    ["Хоккей  —  Юла", "hokkey-yula"],
    ["Code review 2.0", "code-review-2-0"],
    ["  --Встреча--  ", "vstrecha"],
    ["!!!", ""],
    ["", ""],
  ])("%j → %j", (name, slug) => {
    expect(suggestSlug(name)).toBe(slug);
  });

  it("обрезает до 64 символов без дефиса в конце", () => {
    const slug = suggestSlug(`${"а".repeat(63)} б`);
    expect(slug).toBe("a".repeat(63));
  });
});
