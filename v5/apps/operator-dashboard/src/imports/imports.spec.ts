import AxeBuilder from "@axe-core/playwright";
import { test, expect } from "@playwright/test";

test("renders the fail-closed operator import boundary at supported widths", async ({ page }) => {
  for (const width of [375, 390, 768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/operator/imports");
    await expect(page.getByRole("heading", { name: "Workspace configuration is unavailable." })).toBeVisible();
  }
});

test("@a11y keeps the protected boundary keyboard reachable", async ({ page }) => {
  await page.goto("/operator/imports");
  await expect(page.getByRole("heading", { name: "Workspace configuration is unavailable." })).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(page.locator(":focus")).toHaveCount(1);
  const results = await new AxeBuilder({ page }).analyze();
  expect(results.violations).toEqual([]);
});
