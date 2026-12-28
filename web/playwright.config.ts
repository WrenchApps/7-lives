import { defineConfig } from "@playwright/test";

export default defineConfig({
  globalSetup: "./tests/global-setup.ts",
  timeout: 60000,
  expect: { timeout: 10000 },
  testDir: "./tests",
  // All scenarios in the container share one IP and one request budget.
  workers: 1,
  use: { launchOptions: { slowMo: 120 } },
});
