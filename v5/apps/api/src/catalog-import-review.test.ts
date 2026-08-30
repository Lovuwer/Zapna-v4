import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, type SourceSkuPreviewBackend } from "./app.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK", "BRAND"] as const;
const TARGETS = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity", "brand"] as const;
const OPERATOR_SCOPE = "/api/v1/stores/store-1/outlets/outlet-1/operator";
const CUSTOMER_HEADERS = { "x-zapna-store-id": "store-1", "x-zapna-outlet-id": "outlet-1" };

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
    const seeded = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-seed", parseRunVersion: 1, enrichmentReviewId,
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

test("golden 38 rolls back exactly one applied batch, retains history, and refuses to overwrite a newer import", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const snapshots = new Map([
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
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(snapshots) });
  try {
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
    } });
    assert.equal(applied.statusCode, 201, applied.body);
    assert.notDeepEqual(await browse(app), baseline);

    const rollback = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications/${badImportId}/rollback`, payload: {} });
    assert.equal(rollback.statusCode, 200, rollback.body);
    assert.equal(rollback.json().state, "rolled_back");
    assert.deepEqual(await browse(app), baseline);
    const repeated = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications/${badImportId}/rollback`, payload: {} });
    assert.equal(repeated.statusCode, 200, repeated.body);
    assert.equal(repeated.json().state, "already_rolled_back");

    const badAgain = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-bad", parseRunVersion: 2,
    } });
    assert.equal(badAgain.statusCode, 201, badAgain.body);
    const newer = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
      mappingProfileId, parseRunId: "parse-newer", parseRunVersion: 3,
    } });
    assert.equal(newer.statusCode, 201, newer.body);
    const newerCatalog = await browse(app);
    const conflict = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications/${badImportId}/rollback`, payload: {} });
    assert.equal(conflict.statusCode, 409, conflict.body);
    assert.equal(conflict.json().code, "catalog.rollback_conflict");
    assert.deepEqual(await browse(app), newerCatalog);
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
) {
  const response = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-publications`, payload: {
    mappingProfileId, parseRunId, parseRunVersion, ...(presentations ? { presentations } : {}),
  } });
  assert.equal(response.statusCode, 201, response.body);
  return response;
}

async function browse(app: ReturnType<typeof buildApp>) {
  const response = await app.inject({ method: "GET", url: "/v1/catalog/products", headers: CUSTOMER_HEADERS });
  assert.equal(response.statusCode, 200, response.body);
  return response.json();
}

async function createConfirmedProfile(app: ReturnType<typeof buildApp>): Promise<string> {
  const proposalResponse = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/mapping-profile-proposals`, payload: {
    aiSampleDisclosureAcknowledged: true,
    sheetName: "Stock",
    headerRowNumber: 1,
    headers: HEADERS,
    rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17", "Coca-Cola"]],
  } });
  assert.equal(proposalResponse.statusCode, 201, proposalResponse.body);
  const profileResponse = await app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/mapping-profiles`, payload: {
    proposalId: proposalResponse.json().proposalId,
    humanConfirmed: true,
    sourceProductIdentity: "ITEMCODE",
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

function stagedBackend(snapshots: ReadonlyMap<string, Readonly<{ version: number; rows: readonly (readonly string[])[] }>>): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return { ok: true, data: { parseRunId, version: snapshot.version, state: "staged", stagedRowCount: snapshot.rows.length } };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor, includeRaw }) => {
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      assert.equal(includeRaw, true);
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
        const targetByHeader = new Map(HEADERS.map((sourceHeader, index) => [sourceHeader, TARGETS[index]]));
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
