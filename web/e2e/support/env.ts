// Окружение браузерных сценариев. Читается и playwright.config.ts, и сценариями.

/** Момент, с которого стартуют часы сервера (APP_NOW): понедельник 21.12.2026, 10:00 МСК. */
export const APP_NOW = "2026-12-21T10:00:00+03:00";

/** Порты отдельные от `mise run server`/`mise run web`, чтобы e2e не цеплялся к dev-серверам. */
export const SERVER_HTTP_PORT = 18080;
export const SERVER_GRPC_PORT = 19090;
export const WEB_PORT = 14173;
