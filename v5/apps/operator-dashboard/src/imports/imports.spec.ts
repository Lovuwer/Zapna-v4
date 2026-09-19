import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page, type Route } from "@playwright/test";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { detectGolden40Table } from "./golden40-fixture.test-support.mjs";

const FIXTURE = resolve(process.cwd(), "../../fixtures/catalog/40-real-pilot-export.xlsx");
const UPLOAD_ID = "11111111-1111-4111-8111-111111111111";
const PARSE_RUN_ID = "22222222-2222-4222-8222-222222222222";
const PROFILE_ID = "profile-golden-40";
const IMPORT_ID = "a".repeat(64);
const PREVIEW_TOKEN = "b".repeat(64);
const HEADERS = ["Slno", "Item Code", "Commodity/Item", "MRP", "Tx%", "Quantity", "Rate", "Stk. Value"] as const;
const TARGETS = [null, "item_code", "display_name", "mrp_paise", null, "stock_quantity", "selling_price_paise", null] as const;

test.describe.configure({ timeout: 60_000 });

test("focused setup fits laptop, tablet and mobile and keeps dropdowns keyboard usable", async ({ page }, testInfo) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await installGolden40Boundary(page);
  for (const [name, width, height] of [["laptop", 1366, 768], ["tablet", 820, 1180], ["mobile", 390, 844]] as const) {
    await page.setViewportSize({ width, height });
    await page.goto("/operator/imports");
    const upload = page.getByRole("button", { name: "Choose a file or drop it here" });
    await expect(upload).toBeVisible();
    const box = await upload.boundingBox();
    expect(box!.y + box!.height).toBeLessThan(height);
    expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);
    await page.screenshot({ path: testInfo.outputPath(`catalog-upload-${name}.png`), fullPage: true });
  }
  await page.locator('input[type="file"]').setInputFiles({ name: "inventory.csv", mimeType: "text/csv", buffer: Buffer.from("Report\nItem Code,Item Name,Price,Stock\nA,Milk,30,2") });
  const header = page.getByRole("combobox", { name: "Header row" });
  await expect(header).toContainText("Row 2");
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(1);
  await header.focus();
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Home");
  await page.keyboard.press("Enter");
  await expect(header).toContainText("Row 1");
  await expect(header).toBeFocused();
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({ path: testInfo.outputPath("catalog-table-mobile-reduced-motion.png"), fullPage: true });
  expect(errors).toEqual([]);
});

const WORKSPACE_CAPABILITIES = [
  "upload.request",
  "upload.finalize.request",
  "upload.metadata_read",
  "import.parser.parse.start",
  "import.parser.parse.read",
  "mapping.run.create",
  "mapping.run.read",
  "mapping.suggestion.review",
  "mapping.profile.create",
  "mapping.profile.read",
  "catalog.import.run.create",
  "catalog.import.run.read",
  "catalog.import.validate",
  "catalog.import.decision.write",
  "catalog.import.approve",
  "catalog.import.apply",
  "catalog.import.repair",
  "commercial.configuration.read",
  "commercial.configuration.activate"
] as const;

test("golden 40 completes the real first-import UX through publication", async ({ page }, testInfo) => {
  const calls = await installGolden40Boundary(page);
  await driveToPublicationPreview(page);
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({ path: testInfo.outputPath("catalog-customer-preview-laptop.png"), fullPage: true });

  await page.getByRole("button", { name: "Back to product review" }).click();
  await expect(page.getByRole("heading", { name: "Review products" })).toBeVisible();
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({ path: testInfo.outputPath("catalog-product-review-laptop.png"), fullPage: true });
  await page.getByRole("button", { name: "Return to customer preview" }).click();
  await expect(page.getByRole("heading", { name: "Preview your customer store" })).toBeVisible();

  await expect(page.getByText("Setup in progress", { exact: true })).toBeVisible();
  await expect(page.getByRole("navigation", { name: "Operator workspace" })).toHaveCount(0);

  await page.getByRole("button", { name: "Publish 6,144 products" }).click();
  await expect(page.getByText("6,144 products are live", { exact: true })).toBeVisible();
  await expect(page.getByText(/customers now see the reviewed catalog/i)).toBeVisible();

  await page.getByRole("button", { name: "Review remaining products" }).click();
  await expect(page.getByRole("heading", { name: "Review products" })).toBeVisible();
  await page.getByRole("button", { name: "Return to customer preview" }).click();
  await expect(page.getByText("6,144 products are live", { exact: true })).toBeVisible();

  expect(calls).toContain("POST /v1/uploads/stock-sheets");
  expect(calls).toContain("POST /v1/imports/parse-runs");
  expect(calls).toContain("POST /api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals");
  expect(calls).toContain("POST /api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews");
  expect(calls).toContain("POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals");
  expect(calls).toContain("POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publication-previews");
  expect(calls).toContain("POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publications");
});

test("customer preview stays usable at a phone viewport", async ({ page }, testInfo) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await installGolden40Boundary(page);
  await driveToPublicationPreview(page);

  await page.getByRole("button", { name: "Mobile" }).click();
  await expect(page.getByRole("region", { name: "Mobile customer catalog preview" })).toBeVisible();
  await expect(page.locator(".customer-preview-phone-bar")).toBeVisible();
  await expect(page.locator(".customer-preview-browser-bar")).toHaveCount(0);
  await expect(page.getByRole("navigation", { name: "Preview categories" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Publish 6,144 products" })).toBeVisible();
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({ path: testInfo.outputPath("catalog-customer-preview-mobile.png"), fullPage: true });

  const overflowState = await page.evaluate(() => {
    const viewportWidth = document.documentElement.clientWidth;
    const isInsideHorizontalScroller = (element: HTMLElement) => {
      let parent = element.parentElement;
      while (parent && parent !== document.body) {
        const overflowX = getComputedStyle(parent).overflowX;
        if (["auto", "scroll", "hidden", "clip"].includes(overflowX)) return true;
        parent = parent.parentElement;
      }
      return false;
    };
    const offenders = [...document.querySelectorAll<HTMLElement>("body *")]
      .map((element) => {
        const rect = element.getBoundingClientRect();
        return {
          tag: element.tagName.toLowerCase(),
          className: element.className,
          text: element.textContent?.trim().slice(0, 80) ?? "",
          left: Math.round(rect.left),
          right: Math.round(rect.right),
          width: Math.round(rect.width),
          insideHorizontalScroller: isInsideHorizontalScroller(element),
        };
      })
      .filter((element) => !element.insideHorizontalScroller && (element.right > viewportWidth + 1 || element.left < -1))
      .sort((left, right) => (right.right - viewportWidth) - (left.right - viewportWidth))
      .slice(0, 8);
    return {
      horizontalOverflow: document.documentElement.scrollWidth - viewportWidth,
      offenders,
    };
  });
  expect(overflowState.horizontalOverflow, JSON.stringify(overflowState.offenders)).toBeLessThanOrEqual(1);
});

test("owner catalog setup resumes after browser refresh without remapping or rerunning enrichment", async ({ page }) => {
  const calls = await installGolden40Boundary(page);
  await driveToAcceptedCatalogReview(page);

  await expect(page).toHaveURL(new RegExp(`parse_run_id=${PARSE_RUN_ID}`));
  await expect(page).toHaveURL(/parse_run_version=40/);
  const mappingCallsBeforeRefresh = calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals").length;
  const enrichmentCallsBeforeRefresh = calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals").length;

  await page.reload();

  await expect(page.getByRole("heading", { name: "Preview your customer store" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Preview customer catalog" })).toBeVisible();

  expect(calls).toContain("GET /api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session");
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals")).toHaveLength(mappingCallsBeforeRefresh);
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals")).toHaveLength(enrichmentCallsBeforeRefresh);
});

test("detected table and Source Product Identity resume after reload before mapping proposal", async ({ page }) => {
  const calls = await installGolden40Boundary(page);
  await page.goto("/operator/imports");
  await page.locator('input[type="file"]').setInputFiles(FIXTURE);
  await expect(page.getByRole("combobox", { name: "Source Product Identity" })).toContainText("Item Code");
  await page.getByRole("button", { name: "Use this table and upload" }).click();
  await expect(page.getByRole("heading", { name: "File ready", exact: true }).first()).toBeVisible();
  await page.getByRole("button", { name: "Prepare products" }).click();

  await expect(page.getByRole("heading", { name: "Review the sample-data disclosure" })).toBeVisible();
  await expect.poll(() => calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session/mapping-draft").length).toBe(1);

  await page.reload();

  await expect(page.getByRole("heading", { name: "Review the sample-data disclosure" })).toBeVisible();
  await page.getByRole("checkbox", { name: /I understand what sample data will be sent/i }).check();
  await page.getByRole("button", { name: "Review mapping with AI" }).click();
  await expect(page.getByRole("heading", { name: "We think we understood your inventory file" })).toBeVisible();
  await expect(page.getByText("Product identifier confirmed")).toBeVisible();
  await expect(page.getByText("Item Code", { exact: true })).toBeVisible();

  expect(calls.filter((call) => call === "POST /v1/uploads/stock-sheets")).toHaveLength(1);
  expect(calls.filter((call) => call === "POST /v1/imports/parse-runs")).toHaveLength(1);
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session/mapping-draft")).toHaveLength(1);
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals")).toHaveLength(1);
});

test("transient mapping-draft save failure can be retried without re-uploading the inventory", async ({ page }) => {
  const calls = await installGolden40Boundary(page, { mappingDraftFailureOnce: true });
  await page.goto("/operator/imports");
  await page.locator('input[type="file"]').setInputFiles(FIXTURE);
  await page.getByRole("button", { name: "Use this table and upload" }).click();
  await expect(page.getByRole("heading", { name: "File ready", exact: true }).first()).toBeVisible();
  await page.getByRole("button", { name: "Prepare products" }).click();

  const retryDraft = page.getByRole("button", { name: "Retry saving table choice" });
  await expect(retryDraft).toBeVisible();
  await expect(page.getByRole("button", { name: "Review mapping with AI" })).toBeDisabled();
  await retryDraft.click();
  await expect.poll(() => calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session/mapping-draft").length).toBe(2);
  await expect(retryDraft).toHaveCount(0);

  await page.getByRole("checkbox", { name: /I understand what sample data will be sent/i }).check();
  await page.getByRole("button", { name: "Review mapping with AI" }).click();
  await expect(page.getByRole("heading", { name: "We think we understood your inventory file" })).toBeVisible();
  expect(calls.filter((call) => call === "POST /v1/uploads/stock-sheets")).toHaveLength(1);
  expect(calls.filter((call) => call === "POST /v1/imports/parse-runs")).toHaveLength(1);
});

test("published catalog success restores from durable server state after browser reload", async ({ page }) => {
  const calls = await installGolden40Boundary(page);
  await driveToPublicationPreview(page);

  await page.getByRole("button", { name: "Publish 6,144 products" }).click();
  await expect(page.getByText("6,144 products are live", { exact: true })).toBeVisible();
  const applyCallsBeforeReload = calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publications").length;

  await page.reload();

  await expect(page.getByText("6,144 products are live", { exact: true })).toBeVisible();
  await expect(page.getByText(/customers now see the reviewed catalog/i)).toBeVisible();
  await expect(page.getByRole("button", { name: "Undo this import" })).toBeVisible();
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publications")).toHaveLength(applyCallsBeforeReload);
  expect(calls).toContain("GET /api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session");
});

test("partial publication renders Ready products while attention and excluded rows stay hidden", async ({ page }) => {
  await installGolden40Boundary(page, { partialPublication: true });
  await driveToAcceptedCatalogReview(page, { ready: 6142, attention: 1, excluded: 1 });

  await page.getByRole("button", { name: "Preview customer catalog" }).click();
  await expect(page.getByRole("heading", { name: "Preview your customer store" })).toBeVisible();
  const summary = page.getByLabel("Catalog review summary");
  await expect(summary.locator("div").filter({ hasText: "Ready" })).toContainText("6,142");
  await expect(summary.locator("div").filter({ hasText: "Needs attention" })).toContainText("1");
  await expect(summary.locator("div").filter({ hasText: "Excluded" })).toContainText("1");

  const customerPreview = page.getByRole("region", { name: "Desktop customer catalog preview" });
  await expect(customerPreview.getByText("Coca-Cola Original", { exact: true })).toBeVisible();
  await expect(customerPreview.getByText("NEEDS-REVIEW", { exact: true })).toHaveCount(0);
  await expect(customerPreview.getByText("EXCLUDED-ROW", { exact: true })).toHaveCount(0);

  await page.getByRole("button", { name: "Publish 6,142 products" }).click();
  await expect(page.getByText("6,142 products are live", { exact: true })).toBeVisible();
  await expect(page.getByText(/products that still need attention or source correction remain hidden/i)).toBeVisible();
});

test("catalog preparation restores persisted 202 progress after reload and resumes without remapping", async ({ page }) => {
  const calls = await installGolden40Boundary(page, { durableEnrichmentProgress: true });
  await driveToCatalogPreparationReady(page);

  const mappingCallsBeforePreparation = calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals").length;
  await page.getByRole("button", { name: "Prepare catalog" }).click();

  await expect(page.getByRole("heading", { name: "Preparing your catalog" })).toBeVisible();
  await expect(page.getByText(/300 of 6,144 products prepared and saved/i)).toBeVisible();
  await expect(page.getByText(/leave or close this page.*zapna will keep preparing your catalog/i)).toBeVisible();
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals")).toHaveLength(1);

  await page.reload();

  await expect(page.getByRole("heading", { name: "Preparing your catalog" })).toBeVisible();
  await expect(page.getByText(/300 of 6,144 products prepared and saved/i)).toBeVisible();
  await expect(page.getByRole("heading", { name: "Review products" })).toBeVisible();
  expect(calls).toContain("GET /api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session");
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals")).toHaveLength(mappingCallsBeforePreparation);
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals")).toHaveLength(3);
});

test("failed catalog preparation reload restores retry-required state without claiming background continuation", async ({ page }) => {
  const calls = await installGolden40Boundary(page, { durableEnrichmentFailure: true });
  await driveToCatalogPreparationReady(page);

  await page.getByRole("button", { name: "Prepare catalog" }).click();
  await expect(page.getByText(/we couldn't finish preparing 100 products/i)).toBeVisible();
  await expect(page.getByRole("button", { name: "Try preparation again" })).toBeVisible();
  const enrichmentCallsBeforeReload = calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals").length;

  await page.reload();

  await expect(page.getByText(/300 of 6,144 products prepared and saved/i)).toBeVisible();
  await expect(page.getByText(/we couldn't finish preparing 100 products/i)).toBeVisible();
  await expect(page.getByText(/zapna will keep preparing your catalog/i)).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Try preparation again" })).toBeVisible();
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals")).toHaveLength(enrichmentCallsBeforeReload);

  await page.getByRole("button", { name: "Try preparation again" }).click();
  await expect(page.getByRole("heading", { name: "Review products" })).toBeVisible();
  expect(calls.filter((call) => call === "POST /api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals")).toHaveLength(enrichmentCallsBeforeReload + 1);
});

test("Refresh retries a transient durable owner-session read after browser reload", async ({ page }) => {
  await installGolden40Boundary(page);
  await driveToAcceptedCatalogReview(page);

  let ownerSessionAttempts = 0;
  let failNextOwnerSessionRead = true;
  await page.route("**/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session?*", async (route) => {
    ownerSessionAttempts += 1;
    if (failNextOwnerSessionRead) {
      failNextOwnerSessionRead = false;
      return fulfillJson(route, {
        code: "catalog.persistence_unavailable",
        title: "Saved catalog setup is temporarily unavailable.",
      }, 503);
    }
    return route.fallback();
  });

  await page.reload();
  await expect(page.getByText("Saved catalog setup is temporarily unavailable.")).toBeVisible();
  await page.getByRole("button", { name: "Refresh" }).click();

  await expect(page.getByRole("heading", { name: "Preview your customer store" })).toBeVisible();
  expect(ownerSessionAttempts).toBeGreaterThanOrEqual(2);
});

test("@a11y keeps the real Golden 40 review workspace keyboard reachable", async ({ page }) => {
  await installGolden40Boundary(page);
  await driveToPublicationPreview(page);

  await page.keyboard.press("Tab");
  await expect(page.locator(":focus")).toHaveCount(1);
  const results = await new AxeBuilder({ page }).analyze();
  expect(results.violations).toEqual([]);
});

async function driveToPublicationPreview(page: Page) {
  await driveToAcceptedCatalogReview(page);
  await page.getByRole("button", { name: "Preview customer catalog" }).click();
  await expect(page.getByRole("heading", { name: "Preview your customer store" })).toBeVisible();
  const desktopPreview = page.getByRole("region", { name: "Desktop customer catalog preview" });
  await expect(desktopPreview.getByText("Coca-Cola Original", { exact: true })).toBeVisible();
  await expect(desktopPreview.getByText("₹42", { exact: true })).toBeVisible();
  await expect(desktopPreview.getByText("2 L", { exact: true })).toBeVisible();
  await expect(desktopPreview.getByText("₹76", { exact: true })).toBeVisible();
  await expect(desktopPreview.getByText("In stock", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("6,144", { exact: true }).first()).toBeVisible();
  await page.getByRole("button", { name: "Mobile" }).click();
  await expect(page.getByRole("region", { name: "Mobile customer catalog preview" })).toBeVisible();
  await page.getByRole("button", { name: "Desktop" }).click();
  await expect(page.getByRole("region", { name: "Desktop customer catalog preview" })).toBeVisible();
  await page.getByText("Import change details", { exact: true }).click();
  await expect(page.getByText("6,144 new listings", { exact: true })).toBeVisible();
  await expect(page.getByText(/Product 100482.*new listing at ₹42, stock 17, available/)).toBeVisible();
  await expect(page.getByText("No unusual commercial changes were detected.")).toBeVisible();
}

async function driveToAcceptedCatalogReview(
  page: Page,
  expected: Readonly<{ ready: number; attention: number; excluded: number }> = { ready: 6144, attention: 0, excluded: 0 },
) {
  await driveToCatalogPreparationReady(page);

  await page.getByRole("button", { name: "Prepare catalog" }).click();
  await expect(page.getByRole("heading", { name: "Review products" })).toBeVisible();
  const outcomes = page.getByLabel("Catalog product outcomes");
  await expect(outcomes).toContainText("Ready");
  await expect(outcomes).toContainText(`${expected.ready.toLocaleString()} product${expected.ready === 1 ? "" : "s"}`);
  await expect(outcomes).toContainText("Needs attention");
  await expect(outcomes).toContainText(`${expected.attention.toLocaleString()} product${expected.attention === 1 ? "" : "s"}`);
  await expect(outcomes).toContainText("Excluded");
  await expect(outcomes).toContainText(`${expected.excluded.toLocaleString()} row${expected.excluded === 1 ? "" : "s"}`);
  await expect(page.locator('[aria-current="step"]')).toContainText("Review");
  await page.getByRole("button", { name: "Inspect prepared examples and evidence" }).click();
  await expect(page.getByText("Known GTIN reuse")).toBeVisible();
  await expect(page.getByText(/Confirmed Verified catalog Product/)).toBeVisible();
  await expect(page.getByText("0", { exact: true }).first()).toBeVisible();

  await page.getByRole("button", { name: `Continue with ${expected.ready.toLocaleString()} Ready product${expected.ready === 1 ? "" : "s"}` }).click();
  await expect(page.getByRole("heading", { name: "Preview your customer store" })).toBeVisible();
  await expect(page.locator('[aria-current="step"]')).toContainText("Go live");
}

async function driveToCatalogPreparationReady(page: Page) {
  await page.goto("/operator/imports");
  await expect(page.getByRole("heading", { name: "Upload your inventory" })).toBeVisible();

  await expect(page.getByRole("radio")).toHaveCount(0);
  await page.locator('input[type="file"]').setInputFiles(FIXTURE);
  await expect(page.getByRole("heading", { name: "Detected inventory table" })).toBeVisible();
  await expect(page.getByText("Sheet FRESH637")).toBeVisible();
  await expect(page.getByText("Header row 1")).toBeVisible();
  await expect(page.getByText("Data rows 2–6145")).toBeVisible();
  await expect(page.getByRole("cell", { name: "Commodity/Item" })).toBeVisible();
  await expect(page.getByRole("combobox", { name: "Source Product Identity" })).toContainText("Item Code");
  await expect(page.getByText(/Recommended from this table/i)).toBeVisible();

  await page.getByRole("button", { name: "Use this table and upload" }).click();
  await expect(page.getByRole("heading", { name: "File ready", exact: true }).first()).toBeVisible();
  await page.getByRole("button", { name: "Prepare products" }).click();

  await expect(page.getByRole("heading", { name: "Review the sample-data disclosure" })).toBeVisible();
  await page.getByRole("checkbox", { name: /I understand what sample data will be sent/i }).check();
  await page.getByRole("button", { name: "Review mapping with AI" }).click();

  await expect(page.getByRole("heading", { name: "We think we understood your inventory file" })).toBeVisible();
  await expect(page.getByText("Product identifier confirmed")).toBeVisible();
  await expect(page.getByText("Item Code", { exact: true })).toBeVisible();
  for (const ignoredHeader of ["Slno", "Tx%", "Stk. Value"]) {
    await page.getByRole("combobox", { name: `${ignoredHeader} meaning` }).click();
    await page.getByRole("option", { name: "Ignore this column", exact: true }).click();
  }
  await page.getByRole("button", { name: "Confirm mapping" }).click();

  await expect(page.getByRole("heading", { name: "This export format is confirmed" })).toBeVisible();
  await page.getByRole("button", { name: "Preview validated Source SKUs" }).click();
  await expect(page.getByRole("button", { name: "Prepare catalog" })).toBeVisible();
  await expect(page.locator('[aria-current="step"]')).toContainText("Products");
}

async function installGolden40Boundary(
  page: Page,
  options: Readonly<{ durableEnrichmentProgress?: boolean; durableEnrichmentFailure?: boolean; partialPublication?: boolean; mappingDraftFailureOnce?: boolean }> = {},
): Promise<string[]> {
  const calls: string[] = [];
  let mappingConfirmed = false;
  let mappingDraft: ReturnType<typeof mappingDraftPayload> | null = null;
  let mappingDraftAttempt = 0;
  let enrichmentProposed = false;
  let enrichmentAccepted = false;
  let enrichmentAttempt = 0;
  let enrichmentProgress: ReturnType<typeof catalogPreparationProgress> | null = null;
  let currentPublicationImportId: string | null = null;
  const table = await detectGolden40Table(pathToFileURL(FIXTURE));
  const headers = [...table.headers];
  const rows = table.rows.map((row) => [...row]);
  expect(table.sheetName).toBe("FRESH637");
  expect(table.headerRowNumber).toBe(1);
  expect(headers).toEqual(HEADERS);
  expect(rows).toHaveLength(6144);

  await page.addInitScript(() => {
    (globalThis as typeof globalThis & {
      __ZAPNA_OPERATOR_IMPORT_HOST__?: { deviceBindingProofSource: () => Promise<string> };
    }).__ZAPNA_OPERATOR_IMPORT_HOST__ = {
      deviceBindingProofSource: async () => "browser-device-binding-proof"
    };
  });

  await page.route("https://uploads.zapna.test/**", async (route) => {
    calls.push(`${route.request().method()} ${new URL(route.request().url()).pathname}`);
    await route.fulfill({
      status: 204,
      headers: corsHeaders(),
    });
  });

  await page.route("https://api.zapna.test/**", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    calls.push(`${request.method()} ${url.pathname}`);
    if (request.method() === "OPTIONS") return fulfillPreflight(route);

    if (url.pathname === "/v1/auth/session/context") {
      return fulfillApi(route, {
        actor_id: "actor-1",
        actor_type: "owner",
        assurance_level: "aal2",
        capabilities: [...WORKSPACE_CAPABILITIES],
        device_binding_id: "device-1",
        expires_at: new Date(Date.now() + 60 * 60_000).toISOString(),
        tenant_id: "tenant-1",
      });
    }
    if (url.pathname === "/v1/operator/workspace") {
      return fulfillApi(route, {
        actor_id: "actor-1",
        tenant_id: "tenant-1",
        store_id: "store-1",
        outlet_id: "outlet-1",
      });
    }
    if (url.pathname === "/v1/uploads/stock-sheets") {
      return fulfillApi(route, {
        upload_id: UPLOAD_ID,
        transfer: {
          url: "https://uploads.zapna.test/post",
          expires_at: new Date(Date.now() + 5 * 60_000).toISOString(),
          fields: { policy: "golden-40", signature: "signed" },
        },
      }, 201);
    }
    if (url.pathname === `/v1/uploads/${UPLOAD_ID}/finalize` || url.pathname === `/v1/uploads/${UPLOAD_ID}`) {
      return fulfillApi(route, {
        upload_id: UPLOAD_ID,
        state: "ready",
        scan_state: "clean",
        processing_state: "complete",
      });
    }
    if (url.pathname === "/v1/imports/parse-runs") {
      const body = request.postDataJSON() as Record<string, unknown>;
      expect(body).toMatchObject({
        upload_id: UPLOAD_ID,
        store_id: "store-1",
        outlet_id: "outlet-1",
        source_sheet_name: "FRESH637",
        header_row_number: 1,
      });
      return fulfillApi(route, {
        parse_run_id: PARSE_RUN_ID,
        upload_id: UPLOAD_ID,
        import_kind: "stock_sheet",
        version: 40,
        state: "staged",
        row_count_staged: 6144,
      }, 201);
    }
    if (url.pathname === `/v1/imports/parse-runs/${PARSE_RUN_ID}`) {
      return fulfillApi(route, {
        parse_run_id: PARSE_RUN_ID,
        upload_id: UPLOAD_ID,
        import_kind: "stock_sheet",
        version: 40,
        state: "staged",
        row_count_staged: 6144,
        created_at: "2026-09-05T12:40:00.000Z",
      });
    }
    throw new Error(`Unexpected API request ${request.method()} ${url.pathname}`);
  });

  await page.route("**/api/v1/stores/store-1/outlets/outlet-1/operator/**", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    calls.push(`${request.method()} ${url.pathname}`);

    if (request.method() === "GET" && url.pathname.endsWith("/owner-import-session")) {
      expect(url.searchParams.get("parseRunId")).toBe(PARSE_RUN_ID);
      expect(url.searchParams.get("parseRunVersion")).toBe("40");
      if (!mappingConfirmed && !mappingDraft) {
        return fulfillJson(route, {
          code: "catalog.owner_import_session_not_found",
          title: "No saved catalog setup exists for this staged import yet.",
        }, 404);
      }
      return fulfillJson(route, {
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: 40,
        mappingDraft: mappingConfirmed ? null : mappingDraft,
        mappingProposal: null,
        mappingProfile: mappingConfirmed ? confirmedMapping() : null,
        enrichmentProposal: enrichmentProposed ? enrichmentProposal(Boolean(options.partialPublication)) : null,
        enrichmentReview: enrichmentAccepted ? enrichmentAcceptance(Boolean(options.partialPublication)) : null,
        enrichmentProgress,
        currentPublication: currentPublicationImportId ? { importId: currentPublicationImportId } : null,
      });
    }
    if (url.pathname.endsWith("/owner-import-session/mapping-draft")) {
      mappingDraftAttempt += 1;
      const body = request.postDataJSON() as Record<string, unknown>;
      expect(body).toMatchObject({
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: 40,
        sheetName: "FRESH637",
        headerRowNumber: 1,
        sourceProductIdentity: "Item Code",
      });
      expect(body.headers).toEqual(HEADERS);
      expect(Array.isArray(body.rows) ? body.rows.length : 0).toBe(100);
      if (options.mappingDraftFailureOnce && mappingDraftAttempt === 1) {
        return fulfillJson(route, {
          code: "system.dependency_unready",
          title: "The detected table choice could not be saved yet.",
        }, 503);
      }
      mappingDraft = mappingDraftPayload(rows);
      return fulfillJson(route, mappingDraft, 201);
    }
    if (url.pathname.endsWith("/mapping-profile-proposals")) {
      const body = request.postDataJSON() as { headers?: unknown; rows?: unknown; parseRunId?: unknown; parseRunVersion?: unknown; sourceProductIdentity?: unknown };
      expect(body.headers).toEqual(HEADERS);
      expect(Array.isArray(body.rows) ? body.rows.length : 0).toBe(100);
      expect(body.parseRunId).toBe(PARSE_RUN_ID);
      expect(body.parseRunVersion).toBe(40);
      expect(body.sourceProductIdentity).toBe("Item Code");
      return fulfillJson(route, mappingProposal(rows));
    }
    if (url.pathname.endsWith("/mapping-profiles")) {
      const body = request.postDataJSON() as { sourceProductIdentity?: string; mappings?: Array<{ sourceHeader: string; targetField: string | null }> };
      expect(body.sourceProductIdentity).toBeUndefined();
      expect(body.mappings).toEqual(HEADERS.map((sourceHeader, index) => ({ sourceHeader, targetField: TARGETS[index] })));
      mappingConfirmed = true;
      mappingDraft = null;
      return fulfillJson(route, confirmedMapping(), 201);
    }
    if (url.pathname.endsWith("/source-sku-previews")) {
      return fulfillJson(route, sourceSkuPreview(rows));
    }
    if (url.pathname.endsWith("/catalog-enrichment-proposals")) {
      if (options.durableEnrichmentFailure && !enrichmentProposed) {
        enrichmentAttempt += 1;
        if (enrichmentAttempt === 1) {
          enrichmentProgress = {
            ...catalogPreparationProgress(300, 3),
            failedProducts: 100,
            failedBatches: 1,
            retriedBatches: 0,
            remainingBatches: 59,
          };
          return fulfillJson(route, {
            code: "catalog.enrichment_batch_failed",
            title: "Catalog preparation needs another try.",
            progress: enrichmentProgress,
          }, 503);
        }
      }
      if (options.durableEnrichmentProgress && !enrichmentProposed) {
        enrichmentAttempt += 1;
        if (enrichmentAttempt <= 2) {
          enrichmentProgress = catalogPreparationProgress(300, 3);
          return fulfillJson(route, {
            state: "processing",
            mappingProfileId: PROFILE_ID,
            parseRunId: PARSE_RUN_ID,
            parseRunVersion: 40,
            progress: enrichmentProgress,
            retryAfterMs: enrichmentAttempt === 1 ? 5_000 : 1_000,
          }, 202);
        }
      }
      enrichmentProposed = true;
      enrichmentProgress = catalogPreparationProgress(6144, 62);
      return fulfillJson(route, { ...enrichmentProposal(Boolean(options.partialPublication)), progress: enrichmentProgress });
    }
    if (url.pathname.endsWith("/catalog-enrichment-proposals/enrichment-golden-40/accept-ready")) {
      enrichmentAccepted = true;
      return fulfillJson(route, enrichmentAcceptance(Boolean(options.partialPublication)), 201);
    }
    if (url.pathname.endsWith("/catalog-publication-previews")) {
      return fulfillJson(route, publicationPreview(Boolean(options.partialPublication)));
    }
    if (url.pathname.endsWith("/catalog-publications")) {
      const body = request.postDataJSON() as Record<string, unknown>;
      expect(body).toMatchObject({
        mappingProfileId: PROFILE_ID,
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: 40,
        enrichmentReviewId: "review-golden-40",
        previewToken: PREVIEW_TOKEN,
      });
      currentPublicationImportId = IMPORT_ID;
      return fulfillJson(route, {
        summary: options.partialPublication
          ? { total: 6144, published: 6142, unpublished: 2 }
          : { total: 6144, published: 6144, unpublished: 0 },
        rows: [],
      }, 201);
    }
    throw new Error(`Unexpected operator gateway request ${request.method()} ${url.pathname}`);
  });

  return calls;
}

function enrichmentAcceptance(partial = false) {
  return {
    enrichmentReviewId: "review-golden-40",
    accepted: { names: 6144, categories: 6144, families: 4, publishableProducts: partial ? 6142 : 6144 },
    attention: { names: 0, categories: 0, families: 0 },
  };
}

function catalogPreparationProgress(completedProducts: number, completedBatches: number) {
  const totalBatches = 62;
  return {
    stage: completedBatches === totalBatches ? "ready_for_review" : "preparing_products",
    totalProducts: 6144,
    completedProducts,
    failedProducts: 0,
    totalBatches,
    completedBatches,
    failedBatches: 0,
    retriedBatches: 0,
    remainingBatches: totalBatches - completedBatches,
  };
}

function mappingProposal(rows: string[][]) {
  return {
    proposalId: "mapping-proposal-golden-40",
    mappingRows: HEADERS.map((sourceHeader, index) => ({
      sourceHeader,
      examples: rows.slice(0, 3).map((row) => row[index] ?? ""),
      valueShape: "text",
      suggestedField: TARGETS[index],
      providerSuggestedField: TARGETS[index],
      explanation: TARGETS[index] ? "The header and sample values match this commerce field." : "This source column is not needed for customer commerce.",
      providerExplanation: null,
      needsReview: false,
      canIgnore: TARGETS[index] === null,
    })),
    sourceProductIdentity: {
      sourceHeader: "Item Code",
      recommendedSourceHeader: "Item Code",
      recommendation: "Use Item Code as the stable Source Product Identity.",
      explanation: "Item Code remains stable across stock snapshots.",
      example: "Example: 100482",
    },
  };
}

function confirmedMapping() {
  return {
    mappingProfileId: PROFILE_ID,
    profileVersion: 1,
    confirmationState: "human_confirmed",
    sourceShape: { sheetName: "FRESH637", headerRowNumber: 1, headers: [...HEADERS] },
    sourceProductIdentity: { sourceHeader: "Item Code", mappedFact: "item_code" },
    mappings: HEADERS.map((sourceHeader, index) => ({
      sourceHeader,
      targetField: TARGETS[index],
      ignored: TARGETS[index] === null,
    })),
  };
}

function sourceSkuPreview(rows: string[][]) {
  return {
    mappingProfileId: PROFILE_ID,
    parseRunId: PARSE_RUN_ID,
    parseRunVersion: 40,
    summary: { total: 6144, ready: 6144, errors: 0, warnings: 0 },
    rows: rows.slice(0, 100).map((row, index) => ({
      sourceRowNumber: index + 2,
      status: "ready",
      sourceFacts: {
        sourceProductIdentity: row[1] ?? null,
        itemCode: row[1] ?? null,
        barcode: null,
        rawName: row[2] ?? null,
        mrp: row[3] ?? null,
        sellingPrice: row[6] ?? null,
        stock: row[5] ?? null,
      },
      normalized: {
        itemCode: row[1] ?? null,
        barcode: null,
        rawName: row[2] ?? null,
        mrpPaise: moneyPaise(row[3]),
        sellingPricePaise: moneyPaise(row[6]),
        stockQuantity: Number(row[5]),
        onlineStockQuantity: Number(row[5]),
      },
      errors: [],
      warnings: [],
    })),
    page: { pageSize: 100 },
  };
}

function enrichmentProposal(partial = false) {
  return {
    proposalId: "enrichment-golden-40",
    mappingProfileId: PROFILE_ID,
    parseRunId: PARSE_RUN_ID,
    parseRunVersion: 40,
    taxonomy: [
      { categoryId: "cold-drinks-juices", displayName: "Cold Drinks & Juices", parentCategoryId: "snacks-drinks" },
      { categoryId: "grocery-kitchen", displayName: "Grocery & Kitchen", parentCategoryId: null },
      { categoryId: "ice-creams-frozen-desserts", displayName: "Ice Creams & Frozen Desserts", parentCategoryId: null },
      { categoryId: "tea-coffee-milk-drinks", displayName: "Tea, Coffee & Milk Drinks", parentCategoryId: null },
    ],
    products: partial ? {
      summary: { ready: 6142, attention: 1, excluded: 1 },
      readyExamples: [
        { sourceProductIdentity: "100482", sourceName: "Coca-Cola Original 750 ml", displayName: "Coca-Cola Original", categoryId: "cold-drinks-juices", familyName: "Coca-Cola Original", variantLabel: "750 ml" },
        { sourceProductIdentity: "100485", sourceName: "Store-made Wheat Bread 400 g", displayName: "Store-made Wheat Bread", categoryId: "grocery-kitchen", familyName: "Store-made Wheat Bread", variantLabel: "400 g" },
      ],
      excludedExamples: [
        { sourceRowNumber: 6145, sourceProductIdentity: "EXCLUDED-ROW", sourceName: "Invalid source row", issueCodes: ["catalog_import.missing_required_field"] },
      ],
    } : {
      summary: { ready: 6144, attention: 0, excluded: 0 },
      readyExamples: [
        { sourceProductIdentity: "100482", sourceName: "Coca-Cola Original 750 ml", displayName: "Coca-Cola Original", categoryId: "cold-drinks-juices", familyName: "Coca-Cola Original", variantLabel: "750 ml" },
        { sourceProductIdentity: "100485", sourceName: "Store-made Wheat Bread 400 g", displayName: "Store-made Wheat Bread", categoryId: "grocery-kitchen", familyName: "Store-made Wheat Bread", variantLabel: "400 g" },
      ],
      excludedExamples: [],
    },
    names: {
      summary: { ready: 6144, attention: 0 },
      examples: [
        { sourceProductIdentity: "100482", sourceName: "Coca-Cola Original 750 ml", displayName: "Coca-Cola Original", confidence: 1, status: "ready", canAcceptProposal: true },
        { sourceProductIdentity: "100485", sourceName: "Store-made Wheat Bread 400 g", displayName: "Store-made Wheat Bread", confidence: 1, status: "ready", canAcceptProposal: true },
      ],
      attention: [],
    },
    categories: {
      summary: { ready: 6144, attention: 0 },
      sourceCategoryMappings: [],
      individualMappings: [
        { sourceProductIdentity: "100482", sourceName: "Coca-Cola Original 750 ml", categoryId: "cold-drinks-juices", confidence: 1, status: "ready" },
      ],
      attention: [],
    },
    families: {
      summary: { sourceSkus: 6144, proposedProducts: 6140, additionalVariants: 4, confidentFamilies: 4, attentionFamilies: 0 },
      examples: [
        {
          familyRef: "family-coke",
          displayName: "Coca-Cola Original",
          confidence: 1,
          status: "ready",
          canAcceptProposal: true,
          canonicalProductId: "canonical-coke",
          members: [
            { sourceProductIdentity: "100482", sourceName: "Coca-Cola Original 750 ml", variantLabel: "750 ml", packBaseQuantity: 750, canSeparate: false },
            { sourceProductIdentity: "100483", sourceName: "Coca-Cola Original 2 L", variantLabel: "2 L", packBaseQuantity: 2000, canSeparate: true },
            { sourceProductIdentity: "100484", sourceName: "Coca-Cola Original 250 ml", variantLabel: "250 ml", packBaseQuantity: 250, canSeparate: true },
          ],
        },
        {
          familyRef: "family-sorbet",
          displayName: "Orange Sorbet",
          confidence: 1,
          status: "ready",
          canAcceptProposal: true,
          members: [
            { sourceProductIdentity: "100486", sourceName: "Orange Sorbet 100 ml", variantLabel: "100 ml", packBaseQuantity: 100, canSeparate: true },
            { sourceProductIdentity: "100487", sourceName: "Orange Sorbet 500 ml", variantLabel: "500 ml", packBaseQuantity: 500, canSeparate: true },
          ],
        },
      ],
      attention: [],
    },
    references: { summary: { matching: 0, conflicts: 0 }, examples: [], conflicts: [] },
  };
}

function mappingDraftPayload(rows: readonly (readonly string[])[]) {
  return {
    sheetName: "FRESH637",
    headerRowNumber: 1,
    headers: [...HEADERS],
    rows: rows.slice(0, 100).map((row) => [...row]),
    sourceProductIdentity: "Item Code",
  };
}

function publicationPreview(partial = false) {
  return {
    importId: IMPORT_ID,
    previewToken: PREVIEW_TOKEN,
    mappingProfileId: PROFILE_ID,
    parseRunId: PARSE_RUN_ID,
    parseRunVersion: 40,
    summary: {
      createdListings: partial ? 6142 : 6144,
      priceMrpChanges: 0,
      stockChanges: 0,
      newlyUnavailable: 0,
      enrichmentExceptions: partial ? 1 : 0,
      validationFailures: partial ? 1 : 0,
      quarantinedConflicts: 0,
      anomalies: 0,
    },
    customerPreview: {
      readyListingCount: partial ? 6142 : 6144,
      products: [
        {
          id: "canonical-coke",
          name: "Coca-Cola Original",
          images: [],
          categoryId: "snacks-drinks",
          subcategoryId: "cold-drinks-juices",
          etaMins: 0,
          brand: "Coca-Cola",
          soldOut: false,
          variants: [
            { id: "listing-100482", label: "750 ml", price: 4200, mrp: 4500, displayPrice: "₹42", displayOriginalPrice: "₹45", displayDiscount: "7% OFF", unitLabel: "750 ml", inStock: true },
            { id: "listing-100483", label: "2 L", price: 7600, mrp: 8000, displayPrice: "₹76", displayOriginalPrice: "₹80", displayDiscount: "5% OFF", unitLabel: "2 L", inStock: true },
          ],
        },
        {
          id: "product-bread",
          name: "Store-made Wheat Bread",
          images: [],
          categoryId: "grocery-kitchen",
          etaMins: 0,
          soldOut: true,
          variants: [
            { id: "listing-100485", label: "400 g", price: 3800, mrp: 4000, displayPrice: "₹38", displayOriginalPrice: "₹40", displayDiscount: "5% OFF", unitLabel: "400 g", inStock: false },
          ],
        },
      ],
    },
    rows: [
      {
        sourceRowNumber: 2,
        sourceProductIdentity: "100482",
        kind: "created_listing",
        before: null,
        after: { sellingPricePaise: 4200, mrpPaise: 4500, stockQuantity: 17, onlineStockQuantity: 17, available: true },
        changes: [],
        anomalies: [],
      },
      ...(partial ? [
        { sourceRowNumber: 6144, sourceProductIdentity: "NEEDS-REVIEW", kind: "enrichment_exception", before: null, after: null, changes: [], anomalies: [] },
        { sourceRowNumber: 6145, sourceProductIdentity: "EXCLUDED-ROW", kind: "validation_failure", before: null, after: null, changes: [], anomalies: [] },
      ] : []),
    ],
  };
}

async function fulfillApi(route: Route, data: unknown, status = 200) {
  return fulfillJson(route, {
    data,
    meta: { api_version: "v1", request_id: "golden-40", served_at: new Date().toISOString() },
  }, status, corsHeaders());
}

async function fulfillPreflight(route: Route) {
  await route.fulfill({ status: 204, headers: corsHeaders() });
}

async function fulfillJson(route: Route, json: unknown, status = 200, headers: Record<string, string> = {}) {
  await route.fulfill({
    status,
    contentType: "application/json",
    headers,
    body: JSON.stringify(json),
  });
}

function corsHeaders(): Record<string, string> {
  return {
    "access-control-allow-origin": "http://127.0.0.1:3107",
    "access-control-allow-credentials": "true",
    "access-control-allow-headers": "content-type,idempotency-key,x-zapna-client-surface,x-zapna-store-id,x-zapna-outlet-id,x-device-binding-proof",
    "access-control-allow-methods": "GET,POST,OPTIONS",
  };
}

function moneyPaise(value: string | undefined): number | null {
  if (value === undefined) return null;
  const numeric = Number(value);
  return Number.isFinite(numeric) ? Math.round(numeric * 100) : null;
}
