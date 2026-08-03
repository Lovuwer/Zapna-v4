import { expect, test } from "@playwright/test";

test("reports design-review resource failures", async ({ page }) => {
  const notFoundUrls = new Set<string>();
  const consoleErrors = new Set<string>();
  page.on("response", (response) => {
    if (response.status() === 404) notFoundUrls.add(response.url());
  });
  page.on("console", (message) => {
    if (message.type() === "error") {
      consoleErrors.add(`${message.location().url}:${message.text()}`);
    }
  });
  await page.goto("/operator/imports/design-review?state=published");
  await page.waitForTimeout(1_000);
  expect({ notFoundUrls: [...notFoundUrls], consoleErrors: [...consoleErrors] }).toEqual({
    notFoundUrls: [],
    consoleErrors: []
  });
});
