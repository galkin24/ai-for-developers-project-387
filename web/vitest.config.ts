import { fileURLToPath } from "node:url";
import { mergeConfig, defineConfig, configDefaults } from "vitest/config";
import viteConfig from "./vite.config.ts";

export default mergeConfig(
  viteConfig,
  defineConfig({
    test: {
      environment: "jsdom",
      exclude: [...configDefaults.exclude, "e2e/**"],
      root: fileURLToPath(new URL("./", import.meta.url)),
      // Пояс браузера нарочно не московский: время на экране должно быть по Москве в любом поясе.
      // В Лос-Анджелесе 09:00 по Москве — ещё предыдущий день.
      env: { TZ: "America/Los_Angeles" },
    },
  }),
);
