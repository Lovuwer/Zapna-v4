import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, type SourceSkuPreviewBackend } from "./app-test-support.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK", "BRAND"] as const;
const TARGETS = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity", "brand"] as const;
const OPERATOR_SCOPE = "/api/v1/stores/store-1/outlets/outlet-1/operator";
const CUSTOMER_HEADERS = { "x-zapna-store-id": "store-1", "x-zapna-outlet-id": "outlet-1" };
const STORE_B_OPERATOR_SCOPE = "/api/v1/stores/store-2/outlets/outlet-2/operator";
const STORE_B_CUSTOMER_HEADERS = { "x-zapna-store-id": "store-2", "x-zapna-outlet-id": "outlet-2" };

test("first-import preview exposes the same customer-facing product facts that publication makes live while exclusions stay out", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-customer-preview", { version: 1, rows: [
      ["A", "8901234567890", "Cola A 750ml", "50.00", "40.00", "8", "Cola A"],
      ["B", "PLU-B", "Local Mix 1 pc", "30.00", "28.00", "-2", "Local"],
      ["BROKEN", "PLU-BROKEN", "Broken Row", "30.00", "oops", "2", "Local"],
    ] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const presentations = [
      { sourceProductIdentity: "A", categoryId: "cold-drinks-juices" },
      { sourceProductIdentity: "B", categoryId: "chips-namkeens" },
    ] as const;
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-customer-preview",
      parseRunVersion: 1,
      presentations,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().summary.validationFailures, 1);
    assert.equal(preview.json().customerPreview.readyListingCount, 2);
    assert.equal(preview.json().customerPreview.products.length, 2);
    assert.deepEqual(
      preview.json().customerPreview.products.map(customerVisibleProductFacts),
      [
        {
          name: "Cola A 750ml",
          categoryId: "snacks-drinks",
          soldOut: false,
          variants: [{ label: "Cola A 750ml", price: 4000, mrp: 5000, unitLabel: "Cola A 750ml", inStock: true }],
        },
        {
          name: "Local Mix 1 pc",
          categoryId: "snacks-drinks",
          soldOut: true,
          variants: [{ label: "Local Mix 1 pc", price: 2800, mrp: 3000, unitLabel: "Local Mix 1 pc", inStock: false }],
        },
      ],
    );
    assert.equal(JSON.stringify(preview.json().customerPreview).includes("Broken Row"), false);

    const applied = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId,
      parseRunId: "parse-customer-preview",
      parseRunVersion: 1,
      presentations,
      previewToken: preview.json().previewToken,
    } });
    assert.equal(applied.statusCode, 201, applied.body);
    const live = await browse(app);
    assert.deepEqual(live.data.products, preview.json().customerPreview.products);
    const publishedRows = applied.json().rows.filter((row: { status: string }) => row.status === "published");
    const localMixRow = publishedRows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "B",
    );
    assert.deepEqual(localMixRow.warnings, [{
      code: "catalog_import.negative_stock_clamped",
      field: "stock",
      message: "The source stock is retained, while online availability is set to zero.",
    }]);
    assert.deepEqual(
      publishedRows.map((row: { productId: string; listingId: string }) => ({
        productId: row.productId,
        listingId: row.listingId,
      })),
      preview.json().customerPreview.products.map((product: { id: string; variants: readonly { id: string }[] }) => ({
        productId: product.id,
        listingId: product.variants[0]!.id,
      })),
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 29 previews an extreme price collapse without mutating the customer catalog", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-baseline", { version: 1, rows: [
      ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17", "Coca-Cola"],
      ["100483", "8901234567891", "Pepsi 1L", "80.00", "72.00", "9", "Pepsi"],
    ] }],
    ["parse-price-change", { version: 2, rows: [
      ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "4.00", "17", "Coca-Cola"],
      ["100483", "8901234567891", "Pepsi 1L", "80.00", "70.00", "9", "Pepsi"],
    ] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    await publish(app, mappingProfileId, "parse-baseline", 1, [
      { sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" },
      { sourceProductIdentity: "100483", categoryId: "cold-drinks-juices" },
    ]);
    const before = await browse(app);

    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-price-change", parseRunVersion: 2,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().summary.priceMrpChanges, 2);
    assert.equal(preview.json().summary.anomalies, 1);
    const cola = preview.json().rows.find((row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100482");
    const pepsi = preview.json().rows.find((row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100483");
    assert.equal(cola.before.sellingPricePaise, 4200);
    assert.equal(cola.after.sellingPricePaise, 400);
    assert.deepEqual(cola.anomalies.map((item: { code: string }) => item.code), ["catalog_import.extreme_price_change"]);
    assert.deepEqual(pepsi.anomalies, []);
    assert.match(preview.json().importId, /^[0-9a-f]{64}$/);

    const afterPreview = await browse(app);
    assert.deepEqual(afterPreview, before);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("Gate Q surfaces invalid price, MRP contradiction and impossible packaged quantity while ordinary changes need no row approval", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-baseline", { version: 1, rows: [
      ["A", "8901234567890", "Cola A 750ml", "50", "40", "8", "A"],
      ["B", "8901234567891", "Cola B 750ml", "50", "40", "8", "B"],
      ["C", "8901234567892", "Cola C 750ml", "50", "40", "8", "C"],
      ["D", "8901234567893", "Cola D 750ml", "50", "40", "8", "D"],
    ] }],
    ["parse-anomalies", { version: 2, rows: [
      ["A", "8901234567890", "Cola A 750ml", "50", "0", "8", "A"],
      ["B", "8901234567891", "Cola B 750ml", "30", "40", "8", "B"],
      ["C", "8901234567892", "Cola C 750ml", "50", "40", "1.5", "C"],
      ["D", "8901234567893", "Cola D 750ml", "50", "39", "7", "D"],
    ] }],
    ["parse-ordinary", { version: 3, rows: [
      ["A", "8901234567890", "Cola A 750ml", "50", "39", "7", "A"],
      ["B", "8901234567891", "Cola B 750ml", "50", "39", "7", "B"],
      ["C", "8901234567892", "Cola C 750ml", "50", "39", "7", "C"],
      ["D", "8901234567893", "Cola D 750ml", "50", "39", "7", "D"],
    ] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    await publish(app, mappingProfileId, "parse-baseline", 1, ["A", "B", "C", "D"].map((sourceProductIdentity) => ({ sourceProductIdentity, categoryId: "cold-drinks-juices" })));
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-anomalies", parseRunVersion: 2,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    const anomalyCodes = new Set(preview.json().rows.flatMap((row: { anomalies: readonly { code: string }[] }) => row.anomalies.map((item) => item.code)));
    assert.ok(anomalyCodes.has("catalog_import.invalid_price"));
    assert.ok(anomalyCodes.has("catalog_import.mrp_contradiction"));
    assert.ok(anomalyCodes.has("catalog_import.impossible_packaged_quantity"));
    assert.equal(preview.json().summary.validationFailures, 3);

    const ordinaryPreview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-ordinary", parseRunVersion: 3,
    } });
    assert.equal(ordinaryPreview.statusCode, 200, ordinaryPreview.body);
    assert.equal(ordinaryPreview.json().summary.anomalies, 0);
    const ordinaryApply = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-ordinary", parseRunVersion: 3,
      previewToken: ordinaryPreview.json().previewToken,
    } });
    assert.equal(ordinaryApply.statusCode, 201, ordinaryApply.body);
    assert.equal(ordinaryApply.json().summary.published, 4);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("preview reports created, enrichment, validation, stock, price and unavailable counts plus mass disappearance", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const baselineRows = [
    ["A", "8901234567890", "Cola A 750ml", "50", "40", "8", "A"],
    ["B", "8901234567891", "Cola B 750ml", "50", "40", "8", "B"],
    ["C", "8901234567892", "Cola C 750ml", "50", "40", "8", "C"],
    ["D", "8901234567893", "Cola D 750ml", "50", "40", "8", "D"],
    ["E", "8901234567894", "Cola E 750ml", "50", "40", "8", "E"],
  ] as const;
  const snapshots = new Map([
    ["parse-baseline", { version: 1, rows: baselineRows }],
    ["parse-mixed", { version: 2, rows: [
      ["A", "8901234567890", "Cola A 750ml", "55", "42", "5", "A"],
      ["NEW-READY", "8901234567990", "New Ready Drink", "60", "55", "3", "N"],
      ["NEW-PENDING", "PLU-NEW", "New Pending Local", "30", "28", "2", "N"],
      ["BROKEN", "PLU-BROKEN", "Broken Row", "30", "oops", "2", "N"],
    ] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    await publish(app, mappingProfileId, "parse-baseline", 1, baselineRows.map((row) => ({ sourceProductIdentity: row[0], categoryId: "cold-drinks-juices" })));
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-mixed",
      parseRunVersion: 2,
      presentations: [{ sourceProductIdentity: "NEW-READY", categoryId: "cold-drinks-juices" }],
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.deepEqual(preview.json().summary, {
      createdListings: 1,
      priceMrpChanges: 1,
      stockChanges: 1,
      newlyUnavailable: 4,
      enrichmentExceptions: 1,
      validationFailures: 1,
      quarantinedConflicts: 0,
      anomalies: 1,
    });
    assert.equal(preview.json().disappearance.suspiciousMassDisappearance, true);
    assert.match(preview.json().disappearance.confirmationToken, /^[0-9a-f]{64}$/);
    assert.match(preview.json().disappearance.massDisappearanceConfirmationToken, /^[0-9a-f]{64}$/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("preview counts an in-snapshot listing that becomes unavailable", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-baseline", { version: 1, rows: [["A", "8901234567890", "Cola A 750ml", "50", "40", "8", "A"]] }],
    ["parse-zero-stock", { version: 2, rows: [["A", "8901234567890", "Cola A 750ml", "50", "40", "0", "A"]] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    await publish(app, mappingProfileId, "parse-baseline", 1, [{ sourceProductIdentity: "A", categoryId: "cold-drinks-juices" }]);
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-zero-stock",
      parseRunVersion: 2,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().summary.newlyUnavailable, 1);
    const row = preview.json().rows.find((item: { sourceProductIdentity: string }) => item.sourceProductIdentity === "A");
    assert.equal(row.before.available, true);
    assert.equal(row.after.available, false);
    assert.ok(row.changes.includes("availability"));
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("apply refuses a preview when the store catalog changed after review", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-baseline", { version: 1, createdAt: "2026-08-30T00:01:00.000Z", rows: [["A", "8901234567890", "Cola A 750ml", "50", "40", "8", "A"]] }],
    ["parse-reviewed", { version: 2, createdAt: "2026-08-30T00:03:00.000Z", rows: [["A", "8901234567890", "Cola A 750ml", "50", "39", "7", "A"]] }],
    ["parse-newer", { version: 3, createdAt: "2026-08-30T00:02:00.000Z", rows: [["A", "8901234567890", "Cola A 750ml", "50", "38", "6", "A"]] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    await publish(app, mappingProfileId, "parse-baseline", 1, [{ sourceProductIdentity: "A", categoryId: "cold-drinks-juices" }]);

    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-reviewed",
      parseRunVersion: 2,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.match(preview.json().previewToken, /^[0-9a-f]{64}$/);

    const newer = await publish(app, mappingProfileId, "parse-newer", 3);
    assert.equal(newer.statusCode, 201, newer.body);
    const newerCatalog = await browse(app);

    const stale = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId,
      parseRunId: "parse-reviewed",
      parseRunVersion: 2,
      previewToken: preview.json().previewToken,
    } });
    assert.equal(stale.statusCode, 409, stale.body);
    assert.equal(stale.json().code, "catalog.preview_stale");
    assert.deepEqual(await browse(app), newerCatalog);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("apply requires the reviewed preview token before mutating catalog state", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-reviewed", { version: 1, rows: [["A", "8901234567890", "Cola A 750ml", "50", "40", "8", "A"]] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-reviewed",
      parseRunVersion: 1,
      presentations: [{ sourceProductIdentity: "A", categoryId: "cold-drinks-juices" }],
    } });
    assert.equal(preview.statusCode, 200, preview.body);

    const unreviewedApply = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId,
      parseRunId: "parse-reviewed",
      parseRunVersion: 1,
      presentations: [{ sourceProductIdentity: "A", categoryId: "cold-drinks-juices" }],
    } });
    assert.equal(unreviewedApply.statusCode, 409, unreviewedApply.body);
    assert.equal(unreviewedApply.json().code, "catalog.preview_required");
    const catalog = await app.inject({ method: "GET", url: "/v1/catalog/products", headers: CUSTOMER_HEADERS });
    assert.equal(catalog.statusCode, 404, catalog.body);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("preview rejects direct presentations that apply would reject", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-invalid-presentation", { version: 1, rows: [["A", "8901234567890", "Cola A 750ml", "50", "40", "8", "A"]] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-invalid-presentation",
      parseRunVersion: 1,
      presentations: [{ sourceProductIdentity: "A", categoryId: "not-a-zapna-category" }],
    } });
    assert.equal(preview.statusCode, 400, preview.body);
    assert.equal(preview.json().code, "catalog.preview_invalid");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("direct-presentation preview and apply use the same deterministic Unicode import identity", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-unicode-identities", { version: 1, rows: [
      ["ä", "8901234567890", "Cola Umlaut 750ml", "50", "40", "8", "A"],
      ["z", "8901234567891", "Cola Zed 750ml", "50", "40", "8", "Z"],
    ] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const payload = {
      mappingProfileId,
      parseRunId: "parse-unicode-identities",
      parseRunVersion: 1,
      presentations: [
        { sourceProductIdentity: "ä", categoryId: "cold-drinks-juices" },
        { sourceProductIdentity: "z", categoryId: "cold-drinks-juices" },
      ],
    };
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload });
    assert.equal(preview.statusCode, 200, preview.body);
    const applied = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      ...payload,
      previewToken: preview.json().previewToken,
    } });
    assert.equal(applied.statusCode, 201, applied.body);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("an exact import that was superseded cannot be applied again without a new import identity", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-a", { version: 1, rows: [["A", "8901234567890", "Cola A 750ml", "50", "40", "8", "A"]] }],
    ["parse-b", { version: 2, rows: [["A", "8901234567890", "Cola A 750ml", "50", "39", "7", "A"]] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const presentation = [{ sourceProductIdentity: "A", categoryId: "cold-drinks-juices" }] as const;
    const firstPreview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-a", parseRunVersion: 1, presentations: presentation,
    } });
    assert.equal(firstPreview.statusCode, 200, firstPreview.body);
    const firstApply = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-a", parseRunVersion: 1, presentations: presentation, previewToken: firstPreview.json().previewToken,
    } });
    assert.equal(firstApply.statusCode, 201, firstApply.body);

    const secondPreview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-b", parseRunVersion: 2,
    } });
    assert.equal(secondPreview.statusCode, 200, secondPreview.body);
    const secondApply = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-b", parseRunVersion: 2, previewToken: secondPreview.json().previewToken,
    } });
    assert.equal(secondApply.statusCode, 201, secondApply.body);

    const replayPreview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-a", parseRunVersion: 1, presentations: presentation,
    } });
    assert.equal(replayPreview.statusCode, 200, replayPreview.body);
    const replay = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-a", parseRunVersion: 1, presentations: presentation, previewToken: replayPreview.json().previewToken,
    } });
    assert.equal(replay.statusCode, 409, replay.body);
    assert.equal(replay.json().code, "catalog.stale_snapshot");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("preview ignores unrelated worksheets and validates only the confirmed mapping sheet", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const stockRow = ["A-COLA", "8901234567890", "Coca-Cola Original 750 ml", "50", "45", "8", "Coca-Cola"] as const;
  const notesRow = ["do not import"] as const;
  const backend: SourceSkuPreviewBackend = {
    readParseRunSummary: async ({ parseRunId }) => ({
      ok: true,
      data: { parseRunId, version: 1, state: "staged", stagedRowCount: 2, createdAt: "2026-08-30T00:01:00.000Z" },
    }),
    listParseRows: async ({ parseRunId }) => ({
      ok: true,
      data: {
        items: [
          {
            stagedRowId: `${parseRunId}-stock`,
            sourceSheetName: "Stock",
            sourceColumns: HEADERS,
            rowNumber: 2,
            rowHash: `${parseRunId}-stock-hash`,
            normalizedValues: Object.fromEntries(stockRow.map((value, index) => [`column:${index + 1}`, value])),
            rawValues: Object.fromEntries(stockRow.map((value, index) => [`column:${index + 1}`, value])),
            issueCodes: [],
          },
          {
            stagedRowId: `${parseRunId}-notes`,
            sourceSheetName: "Notes",
            sourceColumns: ["NOTE"],
            rowNumber: 2,
            rowHash: `${parseRunId}-notes-hash`,
            normalizedValues: { "column:1": notesRow[0] },
            rawValues: { "column:1": notesRow[0] },
            issueCodes: [],
          },
        ],
      },
    }),
  };
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: backend });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-mixed-sheets",
      parseRunVersion: 1,
      presentations: [{ sourceProductIdentity: "A-COLA", categoryId: "cold-drinks-juices" }],
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().summary.createdListings, 1);
    assert.equal(preview.json().rows.length, 1);
    assert.equal(preview.json().rows[0].sourceProductIdentity, "A-COLA");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("preview reopens mapping review for strong commerce type drift even when headers are unchanged", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-stock-type-drift", { version: 2, rows: [
      ["100481", "8901234567889", "Cola A", "45.00", "42.00", "plenty", "Brand"],
      ["100482", "8901234567890", "Cola B", "45.00", "42.00", "none", "Brand"],
      ["100483", "8901234567891", "Cola C", "45.00", "42.00", "unknown", "Brand"],
      ["100484", "8901234567892", "Cola D", "45.00", "42.00", "few", "Brand"],
    ] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-stock-type-drift",
      parseRunVersion: 2,
      presentations: [],
    } });
    assert.equal(preview.statusCode, 409, preview.body);
    assert.equal(preview.json().code, "mapping.profile_drift_requires_review");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("preview rejects staged rows missing raw evidence just like publication", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const backend: SourceSkuPreviewBackend = {
    readParseRunSummary: async ({ parseRunId }) => ({
      ok: true,
      data: { parseRunId, version: 1, state: "staged", stagedRowCount: 1, createdAt: "2026-08-30T00:01:00.000Z" },
    }),
    listParseRows: async ({ parseRunId }) => ({
      ok: true,
      data: {
        items: [{
          stagedRowId: `${parseRunId}-1`,
          sourceSheetName: "Stock",
          sourceColumns: HEADERS,
          rowNumber: 2,
          rowHash: `${parseRunId}-hash-1`,
          normalizedValues: {
            "column:1": "100482",
            "column:2": "8901234567890",
            "column:3": "Coca-Cola 750ml",
            "column:4": "45.00",
            "column:5": "42.00",
            "column:6": "17",
            "column:7": "Coca-Cola",
          },
          issueCodes: [],
        }],
      },
    }),
  };
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: backend });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-missing-raw",
      parseRunVersion: 1,
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    } });
    assert.equal(preview.statusCode, 503, preview.body);
    assert.equal(preview.json().code, "contract.incompatible");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("preview counts a material same-GTIN semantic conflict as quarantined", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-seed", { version: 1, rows: [["A-COLA", "8901234567890", "Coca-Cola Original 750 ml", "50", "45", "8", "Coca-Cola"]] }],
    ["parse-conflict", { version: 2, rows: [
      ["A-COLA", "8901234567890", "Coca-Cola Original 750 ml", "50", "44", "7", "Coca-Cola"],
      ["B-PEPSI", "8901234567890", "Pepsi 750 ml", "50", "47", "5", "Pepsi"],
    ] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const enrichmentReviewId = await createAcceptedEnrichmentReview(app, mappingProfileId, "parse-seed", 1);
    const seedPreview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-seed", parseRunVersion: 1, enrichmentReviewId,
    } });
    assert.equal(seedPreview.statusCode, 200, seedPreview.body);
    const seeded = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-seed", parseRunVersion: 1, enrichmentReviewId,
      previewToken: seedPreview.json().previewToken,
    } });
    assert.equal(seeded.statusCode, 201, seeded.body);
    assert.equal(seeded.json().rows[0].verificationState, "Verified");

    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-conflict", parseRunVersion: 2,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().summary.quarantinedConflicts, 1);
    const conflict = preview.json().rows.find((row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "B-PEPSI");
    assert.equal(conflict.kind, "quarantined_conflict");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("preview models a same-batch Verified GTIN before evaluating a conflicting later row", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-same-batch-conflict", { version: 1, rows: [
      ["A-COLA", "8901234567890", "Coca-Cola Original 750ml", "50", "45", "8", "Coca-Cola"],
      ["B-COLA", "8901234567890", "Coca-Cola Orange 750ml", "50", "45", "8", "Coca-Cola"],
    ] }],
  ] as const);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const enrichmentReviewId = await createAcceptedEnrichmentReview(app, mappingProfileId, "parse-same-batch-conflict", 1);
    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId,
      parseRunId: "parse-same-batch-conflict",
      parseRunVersion: 1,
      enrichmentReviewId,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().summary.createdListings, 1);
    assert.equal(preview.json().summary.quarantinedConflicts, 1);
    const conflict = preview.json().rows.find((row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "B-COLA");
    assert.equal(conflict.kind, "quarantined_conflict");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 38 rolls back exactly one applied batch, retains history, and refuses to overwrite a newer import", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
    ["parse-store-b", { version: 1, rows: [
      ["STORE-B-TEA", "8901234567999", "Store B Tea 250g", "150", "140", "4", "Store B"],
    ] }],
    ["parse-baseline", { version: 1, rows: [
      ["A", "8901234567890", "Cola A 750ml", "50", "40", "8", "A"],
      ["B", "8901234567891", "Cola B 750ml", "60", "50", "6", "B"],
    ] }],
    ["parse-bad", { version: 2, rows: [
      ["A", "8901234567890", "Cola A 750ml", "50", "4", "0", "A"],
      ["B", "8901234567891", "Cola B 750ml", "60", "55", "2", "B"],
    ] }],
    ["parse-newer", { version: 3, rows: [
      ["A", "8901234567890", "Cola A 750ml", "50", "41", "7", "A"],
      ["B", "8901234567891", "Cola B 750ml", "60", "51", "5", "B"],
    ] }],
  ] as const);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(snapshots, new Map([
      ["parse-store-b", { storeId: "store-2", outletId: "outlet-2" }],
    ])),
  });
  try {
    const storeBMappingProfileId = await createConfirmedProfile(app, STORE_B_OPERATOR_SCOPE);
    await publish(
      app,
      storeBMappingProfileId,
      "parse-store-b",
      1,
      [{ sourceProductIdentity: "STORE-B-TEA", categoryId: "tea-coffee-milk-drinks" }],
      STORE_B_OPERATOR_SCOPE,
    );
    const storeBBaseline = await browse(app, STORE_B_CUSTOMER_HEADERS);

    const mappingProfileId = await createConfirmedProfile(app);
    await publish(app, mappingProfileId, "parse-baseline", 1, ["A", "B"].map((sourceProductIdentity) => ({ sourceProductIdentity, categoryId: "cold-drinks-juices" })));
    const baseline = await browse(app);

    const preview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-bad", parseRunVersion: 2,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    const badImportId = preview.json().importId as string;
    const applied = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-bad", parseRunVersion: 2,
      previewToken: preview.json().previewToken,
    } });
    assert.equal(applied.statusCode, 201, applied.body);
    assert.notDeepEqual(await browse(app), baseline);

    const rollback = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications/${badImportId}/rollback`, payload: {} });
    assert.equal(rollback.statusCode, 200, rollback.body);
    assert.equal(rollback.json().state, "rolled_back");
    assert.deepEqual(await browse(app), baseline);
    assert.deepEqual(await browse(app, STORE_B_CUSTOMER_HEADERS), storeBBaseline);
    const repeated = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications/${badImportId}/rollback`, payload: {} });
    assert.equal(repeated.statusCode, 200, repeated.body);
    assert.equal(repeated.json().state, "already_rolled_back");

    const badAgainPreview = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publication-previews`, payload: {
      mappingProfileId, parseRunId: "parse-bad", parseRunVersion: 2,
    } });
    assert.equal(badAgainPreview.statusCode, 200, badAgainPreview.body);
    const badAgain = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-bad", parseRunVersion: 2,
      previewToken: badAgainPreview.json().previewToken,
    } });
    assert.equal(badAgain.statusCode, 201, badAgain.body);
    const newer = await publish(app, mappingProfileId, "parse-newer", 3);
    assert.equal(newer.statusCode, 201, newer.body);
    const newerCatalog = await browse(app);
    const conflict = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications/${badImportId}/rollback`, payload: {} });
    assert.equal(conflict.statusCode, 409, conflict.body);
    assert.equal(conflict.json().code, "catalog.rollback_conflict");
    assert.deepEqual(await browse(app), newerCatalog);
    assert.deepEqual(await browse(app, STORE_B_CUSTOMER_HEADERS), storeBBaseline);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

async function publish(
  app: ReturnType<typeof buildApp>,
  mappingProfileId: string,
  parseRunId: string,
  parseRunVersion: number,
  presentations?: readonly Readonly<{ sourceProductIdentity: string; categoryId: string }>[],
  operatorScope = OPERATOR_SCOPE,
) {
  const payload = {
    mappingProfileId, parseRunId, parseRunVersion, ...(presentations ? { presentations } : {}),
  };
  const preview = await app.inject({ method: "POST", url: `${operatorScope}/catalog-publication-previews`, payload });
  assert.equal(preview.statusCode, 200, preview.body);
  const reviewed = preview.json();
  const response = await app.inject({ method: "POST", url: `${operatorScope}/catalog-publications`, payload: {
    ...payload,
    previewToken: reviewed.previewToken,
    ...(reviewed.disappearance ? { disappearanceConfirmationToken: reviewed.disappearance.confirmationToken } : {}),
    ...(reviewed.disappearance?.massDisappearanceConfirmationToken
      ? { massDisappearanceConfirmationToken: reviewed.disappearance.massDisappearanceConfirmationToken }
      : {}),
  } });
  assert.equal(response.statusCode, 201, response.body);
  return response;
}

async function browse(app: ReturnType<typeof buildApp>, customerHeaders = CUSTOMER_HEADERS) {
  const response = await app.inject({ method: "GET", url: "/v1/catalog/products", headers: customerHeaders });
  assert.equal(response.statusCode, 200, response.body);
  return response.json();
}

function customerVisibleProductFacts(product: {
  name: string;
  categoryId: string;
  soldOut: boolean;
  variants: readonly Readonly<{ label: string; price: number; mrp: number; unitLabel: string; inStock: boolean }>[];
}) {
  return {
    name: product.name,
    categoryId: product.categoryId,
    soldOut: product.soldOut,
    variants: product.variants.map((variant) => ({
      label: variant.label,
      price: variant.price,
      mrp: variant.mrp,
      unitLabel: variant.unitLabel,
      inStock: variant.inStock,
    })),
  };
}

async function createConfirmedProfile(app: ReturnType<typeof buildApp>, operatorScope = OPERATOR_SCOPE): Promise<string> {
  const proposalResponse = await app.inject({ method: "POST", url: `${operatorScope}/mapping-profile-proposals`, payload: {
    aiSampleDisclosureAcknowledged: true,
    sheetName: "Stock",
    headerRowNumber: 1,
    headers: HEADERS,
    rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17", "Coca-Cola"]],
    sourceProductIdentity: "ITEMCODE",
  } });
  assert.equal(proposalResponse.statusCode, 201, proposalResponse.body);
  const profileResponse = await app.inject({ method: "POST", url: `${operatorScope}/mapping-profiles`, payload: {
    proposalId: proposalResponse.json().proposalId,
    humanConfirmed: true,
    mappings: HEADERS.map((sourceHeader, index) => ({ sourceHeader, targetField: TARGETS[index] })),
  } });
  assert.equal(profileResponse.statusCode, 201, profileResponse.body);
  return profileResponse.json().mappingProfileId as string;
}

async function createAcceptedEnrichmentReview(app: ReturnType<typeof buildApp>, mappingProfileId: string, parseRunId: string, parseRunVersion: number): Promise<string> {
  const proposal = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`, payload: { mappingProfileId, parseRunId, parseRunVersion } });
  assert.equal(proposal.statusCode, 201, proposal.body);
  const accepted = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`, payload: {
    acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true,
  } });
  assert.equal(accepted.statusCode, 201, accepted.body);
  return accepted.json().enrichmentReviewId as string;
}

function stagedBackend(
  snapshots: ReadonlyMap<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
    createdAt?: string;
  }>>,
  scopesByParseRun: ReadonlyMap<string, Readonly<{ storeId: string; outletId: string }>> = new Map(),
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      const expectedScope = scopesByParseRun.get(parseRunId) ?? { storeId: "store-1", outletId: "outlet-1" };
      assert.equal(storeId, expectedScope.storeId);
      assert.equal(outletId, expectedScope.outletId);
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return {
        ok: true,
        data: {
          parseRunId,
          version: snapshot.version,
          state: "staged",
          stagedRowCount: snapshot.rows.length,
          createdAt: snapshot.createdAt ?? new Date(Date.UTC(2026, 7, 30, 0, snapshot.version, 0)).toISOString(),
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      const expectedScope = scopesByParseRun.get(parseRunId) ?? { storeId: "store-1", outletId: "outlet-1" };
      assert.equal(storeId, expectedScope.storeId);
      assert.equal(outletId, expectedScope.outletId);
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return { ok: true, data: { items: snapshot.rows.map((values, index) => ({
        stagedRowId: `${parseRunId}-${index + 1}`,
        sourceSheetName: "Stock",
        sourceColumns: HEADERS,
        rowNumber: index + 2,
        rowHash: `${parseRunId}-hash-${index + 1}`,
        normalizedValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
        rawValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
        issueCodes: [],
      })) } };
    },
  };
}

function stubGemini(): { fetch: typeof globalThis.fetch; restoreEnvironment(): void } {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  return {
    fetch: async (_input, init) => {
      const request = typeof init?.body === "string" ? JSON.parse(init.body) as {
        systemInstruction?: { parts?: readonly { text?: string }[] };
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      } : {};
      const instruction = request.systemInstruction?.parts?.[0]?.text ?? "";
      const userInput = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as {
        headers?: readonly string[];
        products?: readonly { productRef: string; sourceName: string }[];
      };
      let responseText: string;
      if (instruction.includes("supermarket presentation metadata only")) {
        const products = userInput.products ?? [];
        responseText = JSON.stringify({
          names: products.map((product) => ({ productRef: product.productRef, displayName: product.sourceName, confidence: 0.99 })),
          sourceCategories: [],
          individualCategories: products.map((product) => ({ productRef: product.productRef, categoryId: "cold-drinks-juices", confidence: 0.99 })),
          families: products.map((product) => ({ displayName: product.sourceName, confidence: 0.99, members: [{ productRef: product.productRef, variantLabel: product.sourceName }] })),
        });
      } else {
        const targetByHeader = new Map<string, (typeof TARGETS)[number]>(
          HEADERS.map((sourceHeader, index) => [sourceHeader, TARGETS[index]]),
        );
        responseText = JSON.stringify({ mappings: (userInput.headers ?? HEADERS).map((sourceHeader) => ({
          sourceHeader,
          targetField: targetByHeader.get(sourceHeader) ?? null,
          confidence: 0.99,
          explanation: "The source column matches this commerce fact.",
        })), uncertainties: [] });
      }
      return new Response(JSON.stringify({ candidates: [{ content: { parts: [{ text: responseText }] } }] }), { status: 200, headers: { "content-type": "application/json" } });
    },
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY; else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL; else process.env.GEMINI_MODEL = originalModel;
    },
  };
}
