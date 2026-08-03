import { mkdir } from "node:fs/promises";
import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

const states = [
  "empty",
  "scanning",
  "staged",
  "mapping",
  "validation_blocked",
  "partial_acceptance",
  "awaiting_approval",
  "applying",
  "repair_required",
  "published"
] as const;
const widths = [375, 768, 1024, 1440] as const;
const screenshotRoot = "/var/tmp/v2-013-design-review-40ef0f3b/screenshots";

test("audits every material import state at the required responsive widths", async ({ page }) => {
  test.setTimeout(120_000);
  await mkdir(screenshotRoot, { recursive: true });
  const consoleErrors: string[] = [];
  page.on("console", (message) => {
    if (message.type() === "error") consoleErrors.push(message.text());
  });

  for (const width of widths) {
    await page.setViewportSize({ width, height: 1000 });
    for (const state of states) {
      await page.goto(`/operator/imports/design-review?state=${state}`);
      await expect(page.getByRole("heading", { name: "Import control room" })).toBeVisible();
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(overflow, `${state} at ${width}px has horizontal overflow`).toBeLessThanOrEqual(1);
      const accessibility = await new AxeBuilder({ page }).analyze();
      expect(accessibility.violations, `${state} at ${width}px has accessibility violations`).toEqual([]);
      await page.screenshot({
        path: `${screenshotRoot}/${state}-${width}.png`,
        fullPage: true
      });
    }
  }

  expect(consoleErrors).toEqual([]);
});
