import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { buildApp, createMemoryImportModule } from "@zapna/v5-api";

const API_ORIGIN = "https://api.zapna.test";
const BROWSER_ORIGIN = "http://127.0.0.1:3107";
const CSV = "Item Code,Commodity/Item,MRP,Quantity,Rate\n1001,Milk,30,4,28\n1002,Bread,45,2,42\n1003,Broken source row\n";
const PILOT_AUTHORITY = {
  actorId: "owner:pilot-browser",
  storeId: "store:pilot",
  outletId: "outlet:pilot",
  capabilities: [
    "catalog.import.run.create",
    "catalog.import.run.read",
    "catalog.import.validate",
    "catalog.import.apply",
    "mapping.run.create",
    "mapping.suggestion.review",
    "mapping.profile.create",
    "mapping.profile.read",
  ],
} as const;

let apiApp: ReturnType<typeof buildApp> | null = null;
const originalFetch = globalThis.fetch;
const originalApiKey = process.env.GEMINI_API_KEY;
const originalModel = process.env.GEMINI_MODEL;
let providerCalls = 0;
let enrichmentProviderCalls = 0;
let failFirstEnrichment = false;

test.beforeEach(async () => {
  providerCalls = 0;
  enrichmentProviderCalls = 0;
  failFirstEnrichment = false;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  globalThis.fetch = async (_input, init) => {
    providerCalls += 1;
    const body = JSON.parse(String(init?.body)) as Record<string, unknown>;
    const contents = body.contents as Array<{ parts: Array<{ text: string }> }>;
    const providerInput = JSON.parse(contents[0]!.parts[0]!.text) as Record<string, unknown>;
    if (Array.isArray(providerInput.headers)) {
      const headers = providerInput.headers as string[];
      const targets: Record<string, string> = {
        "Item Code": "item_code",
        "Commodity/Item": "display_name",
        "MRP": "mrp_paise",
        "Quantity": "stock_quantity",
        "Rate": "selling_price_paise",
      };
      return geminiResponse({
        mappings: headers.map((sourceHeader) => ({
          sourceHeader,
          targetField: targets[sourceHeader] ?? null,
          confidence: 0.99,
          explanation: "The source column matches this commerce fact.",
        })),
        uncertainties: [],
      });
    }

    enrichmentProviderCalls += 1;
    const products = Array.isArray(providerInput.products)
      ? providerInput.products as Array<{ productRef: string; sourceName: string }>
      : [];
    if (failFirstEnrichment && enrichmentProviderCalls === 1) {
      return geminiResponse({
        names: [],
        sourceCategories: [],
        individualCategories: [],
        families: [],
      });
    }
    return geminiResponse({
      names: products.map((product) => ({
        productRef: product.productRef,
        displayName: product.sourceName,
        confidence: 0.99,
      })),
      sourceCategories: [],
      individualCategories: products.map((product) => ({
        productRef: product.productRef,
        categoryId: "chips-namkeens",
        confidence: 0.99,
      })),
      families: products.map((product) => ({
        displayName: product.sourceName,
        confidence: 0.99,
        members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
      })),
    });
  };
  apiApp = buildApp({
    importModule: createMemoryImportModule(),
    pilotAuthorityProvider: async () => PILOT_AUTHORITY,
    operatorWebOrigin: BROWSER_ORIGIN,
  });
  await apiApp.ready();
});

test.afterEach(async () => {
  const active = apiApp;
  apiApp = null;
  if (active) await active.close();
  globalThis.fetch = originalFetch;
  if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
  else process.env.GEMINI_API_KEY = originalApiKey;
  if (originalModel === undefined) delete process.env.GEMINI_MODEL;
  else process.env.GEMINI_MODEL = originalModel;
});

test("first catalog reviews, previews, publishes only Ready products, and restores success after reload", async ({ page }) => {
  const boundary = await installRealApiAlias(page);
  await page.goto("/operator/imports");

  await expect(page.getByRole("heading", { level: 1, name: "Upload your inventory" })).toBeVisible();
  await page.getByLabel("Inventory file").setInputFiles({
    name: "stock.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(CSV),
  });

  await expect(page.getByRole("heading", { name: "Detected inventory table" })).toBeVisible();
  await expect(page.getByRole("columnheader", { name: "Item Code" })).toBeVisible();
  await expect(page.getByText("3 products detected")).toBeVisible();
  expect(boundary.uploadBody?.equals(Buffer.from(CSV))).toBe(true);
  expect(boundary.uploadHeaders["content-type"]).toContain("text/csv");
  expect(boundary.uploadHeaders["x-zapna-file-name"]).toBe("stock.csv");
  expect(boundary.uploadHeaders["idempotency-key"]).toBeTruthy();
  expect(boundary.uploadHeaders["authorization"]).toBeUndefined();
  expect(boundary.uploadHeaders["x-device-binding-proof"]).toBeUndefined();
  expect(boundary.uploadHeaders["x-zapna-actor-id"]).toBeUndefined();
  expect(boundary.uploadHeaders["x-zapna-store-id"]).toBeUndefined();
  expect(boundary.uploadHeaders["x-zapna-outlet-id"]).toBeUndefined();

  await page.getByRole("button", { name: "Use this table" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeVisible();
  await expect(page.getByText("2 products parsed cleanly")).toBeVisible();
  await expect(page.getByText("1 product has a parser issue")).toBeVisible();
  expect(boundary.selectionPayload).toEqual({
    expectedVersion: 1,
    sheetName: "CSV",
    headerRowNumber: 1,
  });

  await expect(page.getByRole("combobox", { name: "Source Product Identity" })).toContainText("Item Code");
  await page.getByRole("checkbox", { name: /I understand what sample data will be sent/i }).check();
  await page.getByRole("button", { name: "Review mapping with AI" }).click();

  await expect(page.getByRole("heading", { name: /We think we understood your inventory file/i })).toBeVisible();
  await chooseMapping(page, "Commodity/Item meaning", "Product name");
  await chooseMapping(page, "Quantity meaning", "Current stock");
  await chooseMapping(page, "Rate meaning", "Selling price");
  await page.getByRole("button", { name: "Confirm mapping" }).click();

  await expect(page.getByRole("heading", { level: 1, name: "Source SKUs ready for preparation" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Preview validated Source SKUs" })).toBeVisible();
  await expect(page.getByText(/2 ready/).first()).toBeVisible();
  await expect(page.getByText(/1 needs attention/)).toBeVisible();
  await expect(page.getByText(/does not match the selected header column count/i)).toBeVisible();
  await expect(page.getByText(/AI does not create or change item identity, price, MRP, or stock/i)).toBeVisible();
  expect(providerCalls).toBe(1);
  expect(boundary.mappingProposalPayload).toEqual(expect.objectContaining({
    aiSampleDisclosureAcknowledged: true,
    sourceProductIdentity: "Item Code",
  }));
  expect(boundary.mappingProposalPayload).not.toHaveProperty("rows");
  expect(boundary.mappingProposalPayload).not.toHaveProperty("headers");
  expect(JSON.stringify(boundary.mappingProposalPayload)).not.toContain("Milk");
  expect(boundary.sourceSkuPayload).toEqual(expect.objectContaining({
    pageSize: 100,
  }));

  await page.getByRole("button", { name: "Prepare catalog" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Review products" })).toBeVisible();
  const outcomes = page.getByLabel("Catalog product outcomes");
  await expect(outcomes).toContainText("Ready2 products");
  await expect(outcomes).toContainText("Needs attention0 products");
  await expect(outcomes).toContainText("Excluded1 row");
  await expect(page.getByText(/column count mismatch/i).last()).toBeVisible();
  await expect(page.getByText(/missing price/i).last()).toBeVisible();
  await expect(page.getByText(/missing stock/i).last()).toBeVisible();
  expect(enrichmentProviderCalls).toBe(1);
  expect(
    boundary.apiCalls.some((call) =>
      call.method === "POST" && call.path.endsWith("/catalog-enrichment-proposals")
    ),
  ).toBe(true);
  expect(boundary.catalogPreparationPayload).toEqual({
    mappingProfileId: expect.any(String),
    importSnapshotId: expect.any(String),
    importSnapshotVersion: 2,
  });
  expect(boundary.catalogPreparationPayload).not.toHaveProperty("parseRunId");

  await page.getByRole("button", { name: "Continue with 2 Ready products" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Preview and publish" })).toBeVisible();
  await page.getByRole("button", { name: "Preview customer catalog" }).click();
  await expect(page.getByRole("heading", { name: "Preview your customer store" })).toBeVisible();
  const previewSummary = page.getByLabel("Catalog review summary");
  await expect(previewSummary).toContainText("Ready2");
  await expect(previewSummary).toContainText("Needs attention0");
  await expect(previewSummary).toContainText("Excluded1");
  await expect(page.getByText("Milk", { exact: true }).last()).toBeVisible();
  await expect(page.getByText("Bread", { exact: true }).last()).toBeVisible();
  await expect(page.getByText("₹28", { exact: true })).toBeVisible();
  await expect(page.getByText("In stock", { exact: true }).first()).toBeVisible();
  await expect(page.getByRole("button", { name: "Publish 2 products" })).toBeVisible();

  await page.getByRole("button", { name: "Publish 2 products" }).click();
  await expect(page.getByText("2 products are live", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Undo this import" })).toHaveCount(0);
  const publicationCallsBeforeReload = boundary.apiCalls.filter(
    (call) => call.method === "POST" && call.path.endsWith("/catalog-publications"),
  ).length;

  await page.reload();
  await expect(page.getByRole("heading", { level: 1, name: "Your catalog is live" })).toBeVisible();
  await expect(page.getByText("2 products are live", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Undo this import" })).toHaveCount(0);
  await expect(page.getByText("stock.csv", { exact: true }).first()).toBeVisible();
  await expect(page.getByText(/2 ready/).first()).toBeVisible();
  expect(boundary.currentReads).toBeGreaterThanOrEqual(2);
  expect(boundary.ownerPreparationReads).toBeGreaterThanOrEqual(2);
  expect(providerCalls).toBe(2);
  expect(enrichmentProviderCalls).toBe(1);
  expect(
    boundary.apiCalls.filter(
      (call) => call.method === "POST" &&
        call.path === "/api/v1/operator/import-snapshots",
    ),
  ).toHaveLength(1);
  expect(boundary.apiCalls.filter(
    (call) => call.method === "POST" && call.path.endsWith("/catalog-publications"),
  )).toHaveLength(publicationCallsBeforeReload);
  expect(
    boundary.apiCalls.some(({ path }) =>
      /\/uploads(?:\/|$)|parse-runs/.test(path)
    ),
  ).toBe(false);
});

test("failed durable preparation survives reload and waits for explicit retry", async ({ page }) => {
  failFirstEnrichment = true;
  const boundary = await installRealApiAlias(page);
  await page.goto("/operator/imports");

  await page.getByLabel("Inventory file").setInputFiles({
    name: "stock.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(CSV),
  });
  await page.getByRole("button", { name: "Use this table" }).click();
  await page.getByRole("checkbox", { name: /I understand what sample data will be sent/i }).check();
  await page.getByRole("button", { name: "Review mapping with AI" }).click();
  await chooseMapping(page, "Commodity/Item meaning", "Product name");
  await chooseMapping(page, "Quantity meaning", "Current stock");
  await chooseMapping(page, "Rate meaning", "Selling price");
  await page.getByRole("button", { name: "Confirm mapping" }).click();

  await expect(page.getByRole("heading", { level: 1, name: "Source SKUs ready for preparation" })).toBeVisible();
  await page.getByRole("button", { name: "Prepare catalog" }).click();
  await expect(page.getByRole("button", { name: "Try preparation again" })).toBeVisible();
  await expect(page.getByText(/products? need another try/i)).toBeVisible();
  expect(enrichmentProviderCalls).toBe(1);

  await page.reload();
  await expect(page.getByRole("button", { name: "Try preparation again" })).toBeVisible();
  expect(enrichmentProviderCalls).toBe(1);

  await page.getByRole("button", { name: "Try preparation again" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Review products" })).toBeVisible();
  await expect(page.getByLabel("Catalog product outcomes")).toContainText("Ready2 products");
  expect(enrichmentProviderCalls).toBe(2);
  expect(
    boundary.apiCalls.filter((call) =>
      call.method === "POST" && call.path.endsWith("/catalog-enrichment-proposals")
    ),
  ).toHaveLength(2);
});

test("selected header preview follows server-owned evidence and a saved table can be replaced", async ({ page }) => {
  const boundary = await installRealApiAlias(page);
  await page.goto("/operator/imports");
  const selectableCsv = [
    "Item Code,Commodity/Item,MRP,Quantity",
    "Store SKU,Item Name,Price,Stock",
    "1001,Milk,30,4",
  ].join("\n");

  await page.getByLabel("Inventory file").setInputFiles({
    name: "selectable.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(selectableCsv),
  });
  await expect(page.getByRole("columnheader", { name: "Item Code" })).toBeVisible();

  await page.getByLabel("Header row").fill("2");
  await expect(page.getByRole("columnheader", { name: "Store SKU" })).toBeVisible();
  await expect(page.getByRole("columnheader", { name: "Item Code" })).toHaveCount(0);
  await expect(page.getByText("1 product detected")).toBeVisible();
  expect(boundary.apiCalls.some((call) =>
    call.method === "GET" && call.path.endsWith("/table-preview")
  )).toBe(true);

  await page.getByRole("button", { name: "Use this table" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Inventory ready for mapping" })).toBeVisible();
  expect(boundary.selectionPayload).toEqual({
    expectedVersion: 1,
    sheetName: "CSV",
    headerRowNumber: 2,
  });

  await page.getByText("Choose another inventory file").click();
  await page.getByLabel("Inventory file").setInputFiles({
    name: "selectable.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(selectableCsv),
  });
  await expect(page.getByRole("heading", { name: "Detected inventory table" })).toBeVisible();
  await expect(page.getByText("selectable.csv", { exact: true }).first()).toBeVisible();
  expect(
    boundary.apiCalls.filter((call) =>
      call.method === "POST" && call.path === "/api/v1/operator/import-snapshots"
    ),
  ).toHaveLength(2);
});

test("@a11y real V5 detected-table review has no serious accessibility violations", async ({ page }) => {
  await installRealApiAlias(page);
  await page.goto("/operator/imports");
  await page.getByLabel("Inventory file").setInputFiles({
    name: "stock.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(CSV),
  });
  await expect(page.getByRole("heading", { name: "Detected inventory table" })).toBeVisible();

  const results = await new AxeBuilder({ page }).analyze();
  expect(
    results.violations.filter((violation) =>
      violation.impact === "serious" || violation.impact === "critical"
    ),
  ).toEqual([]);
});

test("@a11y completed review and customer preview have no serious accessibility violations", async ({ page }) => {
  await installRealApiAlias(page);
  await page.goto("/operator/imports");
  await page.getByLabel("Inventory file").setInputFiles({
    name: "stock.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(CSV),
  });
  await page.getByRole("button", { name: "Use this table" }).click();
  await page.getByRole("checkbox", { name: /I understand what sample data will be sent/i }).check();
  await page.getByRole("button", { name: "Review mapping with AI" }).click();
  await chooseMapping(page, "Commodity/Item meaning", "Product name");
  await chooseMapping(page, "Quantity meaning", "Current stock");
  await chooseMapping(page, "Rate meaning", "Selling price");
  await page.getByRole("button", { name: "Confirm mapping" }).click();
  await expect(page.getByRole("heading", { name: "Preview validated Source SKUs" })).toBeVisible();
  await page.getByRole("button", { name: "Prepare catalog" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Review products" })).toBeVisible();
  await page.getByRole("button", { name: "Continue with 2 Ready products" }).click();
  await page.getByRole("button", { name: "Preview customer catalog" }).click();
  await expect(page.getByRole("heading", { name: "Preview your customer store" })).toBeVisible();

  const results = await new AxeBuilder({ page }).analyze();
  expect(
    results.violations.filter((violation) =>
      violation.impact === "serious" || violation.impact === "critical"
    ),
  ).toEqual([]);
});

function geminiResponse(payload: Record<string, unknown>): Response {
  return new Response(JSON.stringify({
    candidates: [{
      content: {
        parts: [{ text: JSON.stringify(payload) }],
      },
    }],
  }), { status: 200, headers: { "content-type": "application/json" } });
}

async function chooseMapping(page: Page, label: string, option: string) {
  await page.getByRole("combobox", { name: label }).click();
  await page.getByRole("option", { name: option, exact: true }).click();
}

async function installRealApiAlias(page: Page) {
  const state = {
    apiCalls: [] as Array<{ method: string; path: string }>,
    uploadBody: null as Buffer | null,
    uploadHeaders: {} as Record<string, string>,
    selectionPayload: null as Record<string, unknown> | null,
    mappingProposalPayload: null as Record<string, unknown> | null,
    sourceSkuPayload: null as Record<string, unknown> | null,
    catalogPreparationPayload: null as Record<string, unknown> | null,
    ownerPreparationReads: 0,
    currentReads: 0,
  };

  await page.route(
    /^https:\/\/api\.zapna\.test\/api\/v1\/(?:operator\/import-snapshots(?:\/.*)?|stores\/.*)$/,
    async (route) => {
      const request = route.request();
      const url = new URL(request.url());
      const method = request.method();
      if (method !== "OPTIONS") {
        state.apiCalls.push({ method, path: url.pathname });
      }
      if (method === "GET" && url.pathname === "/api/v1/operator/import-snapshots/current") {
        state.currentReads += 1;
      }
      if (method === "POST" && url.pathname === "/api/v1/operator/import-snapshots") {
        state.uploadBody = request.postDataBuffer();
        state.uploadHeaders = await request.allHeaders();
      }
      if (method === "PUT" && url.pathname.endsWith("/table-selection")) {
        state.selectionPayload = JSON.parse(request.postData() ?? "{}") as Record<string, unknown>;
      }
      if (method === "POST" && url.pathname.endsWith("/mapping-profile-proposals")) {
        state.mappingProposalPayload = JSON.parse(request.postData() ?? "{}") as Record<string, unknown>;
      }
      if (method === "POST" && url.pathname.endsWith("/source-sku-previews")) {
        state.sourceSkuPayload = JSON.parse(request.postData() ?? "{}") as Record<string, unknown>;
      }
      if (method === "POST" && url.pathname.endsWith("/catalog-enrichment-proposals")) {
        state.catalogPreparationPayload = JSON.parse(request.postData() ?? "{}") as Record<string, unknown>;
      }
      if (method === "GET" && url.pathname.endsWith("/owner-import-session")) {
        state.ownerPreparationReads += 1;
      }

      if (!apiApp) throw new Error("test API app is unavailable");
      const headers = await request.allHeaders();
      const body = request.postDataBuffer();
      const response = await apiApp.inject({
        method: method as "GET" | "POST" | "PUT" | "OPTIONS",
        url: `${url.pathname}${url.search}`,
        headers,
        ...(body ? { payload: body } : {}),
      });
      await route.fulfill({
        status: response.statusCode,
        headers: Object.fromEntries(
          Object.entries(response.headers).flatMap(([name, value]) =>
            value === undefined
              ? []
              : [[name, Array.isArray(value) ? value.join(", ") : String(value)]],
          ),
        ),
        body: response.rawPayload,
      });
    },
  );

  return state;
}
