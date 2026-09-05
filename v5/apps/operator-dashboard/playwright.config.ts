import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "src/imports",
  timeout: 30_000,
  retries: 0,
  use: {
    baseURL: "http://127.0.0.1:3107",
    trace: "retain-on-failure",
    ...devices["Desktop Chrome"]
  },
  webServer: {
    command: "pnpm exec next start --hostname=127.0.0.1 --port=3107",
    url: "http://127.0.0.1:3107/operator/imports",
    env: {
      ...process.env,
      ZAPNA_OPERATOR_API_ORIGIN: "https://api.zapna.test",
      ZAPNA_OPERATOR_AUTH_MODE: "cookie",
      ZAPNA_OPERATOR_UPLOAD_STORAGE_ORIGINS: "https://uploads.zapna.test"
    },
    reuseExistingServer: false,
    timeout: 60_000
  }
});
