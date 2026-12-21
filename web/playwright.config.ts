import { defineConfig, devices } from "@playwright/test";

import { APP_NOW, SERVER_GRPC_PORT, SERVER_HTTP_PORT, WEB_PORT } from "./e2e/support/env.ts";

const isCI = Boolean(process.env.CI);
// PW_TRACE=on — trace и скриншоты и для успешных сценариев (артефакт browser-check в CI).
const recordAll = process.env.PW_TRACE === "on";

// Браузерные сценарии против настоящего Go-сервера: ответы API не подменяются.
export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  forbidOnly: isCI,
  retries: 0,
  reporter: isCI ? [["list"], ["github"]] : "list",
  use: {
    baseURL: `http://127.0.0.1:${WEB_PORT}`,
    trace: recordAll ? "on" : "retain-on-failure",
    screenshot: recordAll ? "on" : "off",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: [
    {
      name: "server",
      cwd: "../server",
      command:
        "go build -o ../web/node_modules/.e2e/api ./cmd/api && exec ../web/node_modules/.e2e/api",
      env: {
        APP_NOW,
        HTTP_PORT: String(SERVER_HTTP_PORT),
        GRPC_PORT: String(SERVER_GRPC_PORT),
      },
      url: `http://127.0.0.1:${SERVER_HTTP_PORT}/api/health`,
      reuseExistingServer: false,
      timeout: 120_000,
      stdout: "pipe",
    },
    {
      name: "web",
      command: `pnpm exec vite build && exec pnpm exec vite preview --host 127.0.0.1 --port ${WEB_PORT} --strictPort`,
      env: { API_PROXY_TARGET: `http://127.0.0.1:${SERVER_HTTP_PORT}` },
      url: `http://127.0.0.1:${WEB_PORT}`,
      reuseExistingServer: false,
      timeout: 120_000,
    },
  ],
});
