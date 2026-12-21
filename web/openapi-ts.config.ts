import { defineConfig } from "@hey-api/openapi-ts";

export default defineConfig({
  input: "../api/generated/openapi.yaml",
  output: "src/api/generated",
  plugins: [
    // Без baseUrl из `servers` OpenAPI: запросы идут на относительный /api на том же origin
    // (в dev — через прокси Vite), а не напрямую на :8080, где браузер упрётся в CORS.
    { name: "@hey-api/client-fetch", baseUrl: false },
  ],
});
