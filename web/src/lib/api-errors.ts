import type { Error as ApiError } from "@/api/generated";

/** Ошибка API, разложенная для формы: тексты у полей и общий текст для остального. */
export type FormErrors = {
  fields: Record<string, string>;
  message?: string;
};

const FALLBACK_MESSAGE = "Не удалось сохранить. Проверьте соединение и попробуйте ещё раз.";

function isApiError(error: unknown): error is ApiError {
  return typeof error === "object" && error !== null && "code" in error && "message" in error;
}

/**
 * Раскладывает ошибку API (ADR-0002) по полям формы. `fieldByCode` переносит ошибку с кодом
 * к полю (например, `slug_taken` → `slug`). Ошибка без полей и не по ADR-0002 — общий текст.
 */
export function toFormErrors(
  error: unknown,
  fieldByCode: Partial<Record<ApiError["code"], string>> = {},
): FormErrors {
  if (!isApiError(error)) return { fields: {}, message: FALLBACK_MESSAGE };

  const field = fieldByCode[error.code];
  if (field) return { fields: { [field]: error.message } };

  const fields = Object.fromEntries((error.fields ?? []).map((f) => [f.field, f.message]));
  return Object.keys(fields).length > 0 ? { fields } : { fields, message: error.message };
}
