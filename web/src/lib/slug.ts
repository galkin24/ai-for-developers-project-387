/** Наибольшая длина Слага (ADR-0001). */
export const SLUG_MAX_LENGTH = 64;

const CYRILLIC_TO_LATIN: Record<string, string> = {
  а: "a",
  б: "b",
  в: "v",
  г: "g",
  д: "d",
  е: "e",
  ё: "e",
  ж: "zh",
  з: "z",
  и: "i",
  й: "y",
  к: "k",
  л: "l",
  м: "m",
  н: "n",
  о: "o",
  п: "p",
  р: "r",
  с: "s",
  т: "t",
  у: "u",
  ф: "f",
  х: "h",
  ц: "c",
  ч: "ch",
  ш: "sh",
  щ: "shch",
  ъ: "",
  ы: "y",
  ь: "",
  э: "e",
  ю: "yu",
  я: "ya",
};

/**
 * Подсказка Слага по названию Типа встречи: транслитерация кириллицы, всё, кроме a-z и 0-9, —
 * одиночные дефисы между словами, не длиннее 64 символов. Пустая строка, если подсказать нечего.
 */
export function suggestSlug(name: string): string {
  const latin = Array.from(name.toLowerCase(), (char) => CYRILLIC_TO_LATIN[char] ?? char).join("");
  return latin
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+/, "")
    .slice(0, SLUG_MAX_LENGTH)
    .replace(/-+$/, "");
}
