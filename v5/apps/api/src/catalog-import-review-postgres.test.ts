import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, createPostgresCatalogState, type SourceSkuPreviewBackend } from "./app-test-support.js";

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;
const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK", "BRAND"] as const;
const TARGETS = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity", "brand"] as const;

test("Postgres rollback survives restart while a canonical variant created by the bad import remains reusable", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const runToken = `${process.pid}-${Date.now()}`;
  const firstScope = { storeId: `t12-store-a-${runToken}`, outletId: `t12-outlet-a-${runToken}` };
  const secondScope = { storeId: `t12-store-b-${runToken}`, outletId: `t12-outlet-b-${runToken}` };
  const firstOperator = operatorScope(firstScope);
  const secondOperator = operatorScope(secondScope);
  const gtinSeed = Date.now() % 1_000_000_000;
  const baselineGtin = testGtin13(`890${String(gtinSeed).padStart(9, "0")}`);
  const badImportGtin = testGtin13(`890${String((gtinSeed + 1) % 1_000_000_000).padStart(9, "0")}`);
  const snapshots = new Map<string, Readonly<{ version: number; rows: readonly (readonly string[])[]; createdAt?: string }>>([
    [snapshotKey(firstScope, "parse-baseline"), {
      version: 1,
      createdAt: "2026-08-30T00:01:00.000Z",
      rows: [["BASE", baselineGtin, "Baseline Cola 750ml", "50", "40", "8", "Base"]],
    }],
    [snapshotKey(firstScope, "parse-bad"), { version: 2, rows: [
      ["BASE", baselineGtin, "Baseline Cola 750ml", "50", "4", "0", "Base"],
      ["NEW", badImportGtin, "New Verified Drink 1L", "80", "75", "3", "New"],
    ], createdAt: "2026-08-30T00:02:00.000Z" }],
    [snapshotKey(firstScope, "parse-after-rollback"), {
      version: 3,
      createdAt: "2026-08-30T00:01:30.000Z",
      rows: [["BASE", baselineGtin, "Baseline Cola 750ml", "50", "39", "7", "Base"]],
    }],
    [snapshotKey(secondScope, "parse-reuse"), { version: 1, rows: [["OTHER", badImportGtin, "New Verified Drink 1L", "80", "74", "5", "New"]] }],
  ]);
  const backend = stagedBackend(snapshots);
  const firstApp = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: backend, catalogState: createPostgresCatalogState(TEST_DATABASE_URL) });
  let firstClosed = false;
  let secondApp: ReturnType<typeof buildApp> | null = null;

  try {
    const firstProfile = await createConfirmedProfile(firstApp, firstOperator);
    const seeded = await applyReviewedPublication(firstApp, firstOperator, {
      mappingProfileId: firstProfile,
      parseRunId: "parse-baseline",
      parseRunVersion: 1,
      presentations: [{ sourceProductIdentity: "BASE", categoryId: "cold-drinks-juices" }],
    });
    assert.equal(seeded.statusCode, 201, seeded.body);
    const baselineCatalog = await browse(firstApp, firstScope);

    const enrichmentReviewId = await createAcceptedEnrichmentReview(firstApp, firstOperator, firstProfile, "parse-bad", 2);
    const preview = await firstApp.inject({ method: "POST", url: `${firstOperator}/catalog-publication-previews`, payload: {
      mappingProfileId: firstProfile,
      parseRunId: "parse-bad",
      parseRunVersion: 2,
      enrichmentReviewId,
    } });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().summary.createdListings, 1);
    const importId = preview.json().importId as string;

    const applied = await firstApp.inject({ method: "POST", url: `${firstOperator}/catalog-publications`, payload: {
      mappingProfileId: firstProfile,
      parseRunId: "parse-bad",
      parseRunVersion: 2,
      enrichmentReviewId,
      previewToken: preview.json().previewToken,
    } });
    assert.equal(applied.statusCode, 201, applied.body);
    const verified = applied.json().rows.find((row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "NEW");
    assert.equal(verified?.verificationState, "Verified");

    const rollbackBeforeRestart = await firstApp.inject({ method: "POST", url: `${firstOperator}/catalog-publications/${importId}/rollback`, payload: {} });
    assert.equal(rollbackBeforeRestart.statusCode, 200, rollbackBeforeRestart.body);
    assert.equal(rollbackBeforeRestart.json().state, "rolled_back");
    assert.deepEqual(await browse(firstApp, firstScope), baselineCatalog);

    const reapplied = await applyReviewedPublication(firstApp, firstOperator, {
      mappingProfileId: firstProfile,
      parseRunId: "parse-bad",
      parseRunVersion: 2,
      enrichmentReviewId,
    });
    assert.equal(reapplied.statusCode, 201, reapplied.body);

    await firstApp.close();
    firstClosed = true;

    secondApp = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: backend, catalogState: createPostgresCatalogState(TEST_DATABASE_URL) });
    const rollback = await secondApp.inject({ method: "POST", url: `${firstOperator}/catalog-publications/${importId}/rollback`, payload: {} });
    assert.equal(rollback.statusCode, 200, rollback.body);
    assert.equal(rollback.json().state, "rolled_back");
    assert.deepEqual(await browse(secondApp, firstScope), baselineCatalog);

    const recurringAfterRollback = await applyReviewedPublication(secondApp, firstOperator, {
      mappingProfileId: firstProfile,
      parseRunId: "parse-after-rollback",
      parseRunVersion: 3,
    });
    assert.equal(recurringAfterRollback.statusCode, 201, recurringAfterRollback.body);
    const afterRollbackCatalog = await browse(secondApp, firstScope);
    const baselineVariant = afterRollbackCatalog.data.products[0]?.variants[0];
    assert.equal(baselineVariant?.price, 3900);
    assert.equal(baselineVariant?.inStock, true);

    const secondProfile = await createConfirmedProfile(secondApp, secondOperator);
    const reused = await applyReviewedPublication(secondApp, secondOperator, {
      mappingProfileId: secondProfile,
      parseRunId: "parse-reuse",
      parseRunVersion: 1,
      presentations: [],
    });
    assert.equal(reused.statusCode, 201, reused.body);
    assert.equal(reused.json().rows[0].verificationState, "Verified");
    assert.equal(reused.json().rows[0].productId, verified.productId);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (secondApp) await secondApp.close();
    else if (!firstClosed) await firstApp.close();
  }
});

async function browse(app: ReturnType<typeof buildApp>, scope: Readonly<{ storeId: string; outletId: string }>) {
  const response = await app.inject({ method: "GET", url: "/v1/catalog/products", headers: { "x-zapna-store-id": scope.storeId, "x-zapna-outlet-id": scope.outletId } });
  assert.equal(response.statusCode, 200, response.body);
  return response.json();
}

async function applyReviewedPublication(
  app: ReturnType<typeof buildApp>,
  operator: string,
  payload: Readonly<Record<string, unknown>>,
) {
  const preview = await app.inject({
    method: "POST",
    url: `${operator}/catalog-publication-previews`,
    payload,
  });
  assert.equal(preview.statusCode, 200, preview.body);
  return app.inject({
    method: "POST",
    url: `${operator}/catalog-publications`,
    payload: { ...payload, previewToken: preview.json().previewToken },
  });
}

async function createConfirmedProfile(app: ReturnType<typeof buildApp>, operator: string): Promise<string> {
  const proposal = await app.inject({ method: "POST", url: `${operator}/mapping-profile-proposals`, payload: {
    aiSampleDisclosureAcknowledged: true,
    sheetName: "Stock",
    headerRowNumber: 1,
    headers: HEADERS,
    rows: [["SAMPLE", "8901234567890", "Sample Drink 750ml", "50", "40", "8", "Sample"]],
    sourceProductIdentity: "ITEMCODE",
  } });
  assert.equal(proposal.statusCode, 201, proposal.body);
  const profile = await app.inject({ method: "POST", url: `${operator}/mapping-profiles`, payload: {
    proposalId: proposal.json().proposalId,
    humanConfirmed: true,
    mappings: HEADERS.map((sourceHeader, index) => ({ sourceHeader, targetField: TARGETS[index] })),
  } });
  assert.equal(profile.statusCode, 201, profile.body);
  return profile.json().mappingProfileId as string;
}

async function createAcceptedEnrichmentReview(app: ReturnType<typeof buildApp>, operator: string, mappingProfileId: string, parseRunId: string, parseRunVersion: number): Promise<string> {
  const proposal = await app.inject({ method: "POST", url: `${operator}/catalog-enrichment-proposals`, payload: { mappingProfileId, parseRunId, parseRunVersion } });
  assert.equal(proposal.statusCode, 201, proposal.body);
  const accepted = await app.inject({ method: "POST", url: `${operator}/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`, payload: {
    acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true,
  } });
  assert.equal(accepted.statusCode, 201, accepted.body);
  return accepted.json().enrichmentReviewId as string;
}

function operatorScope(scope: Readonly<{ storeId: string; outletId: string }>): string {
  return `/api/v1/stores/${scope.storeId}/outlets/${scope.outletId}/operator`;
}

function snapshotKey(scope: Readonly<{ storeId: string; outletId: string }>, parseRunId: string): string {
  return `${scope.storeId}/${scope.outletId}/${parseRunId}`;
}

function stagedBackend(snapshots: ReadonlyMap<string, Readonly<{
  version: number;
  rows: readonly (readonly string[])[];
  createdAt?: string;
}>>): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      const snapshot = snapshots.get(`${storeId}/${outletId}/${parseRunId}`);
      assert.ok(snapshot, `unexpected parse run ${storeId}/${outletId}/${parseRunId}`);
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
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      const snapshot = snapshots.get(`${storeId}/${outletId}/${parseRunId}`);
      assert.ok(snapshot, `unexpected parse run ${storeId}/${outletId}/${parseRunId}`);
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

function testGtin13(prefix12: string): string {
  assert.match(prefix12, /^\d{12}$/);
  let sum = 0;
  for (let index = prefix12.length - 1, weight = 3; index >= 0; index -= 1, weight = weight === 3 ? 1 : 3) sum += Number(prefix12[index]) * weight;
  return `${prefix12}${(10 - (sum % 10)) % 10}`;
}

function stubGemini(): { fetch: typeof globalThis.fetch; restoreEnvironment(): void } {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  return {
    fetch: async (_input, init) => {
      const request = typeof init?.body === "string" ? JSON.parse(init.body) as { systemInstruction?: { parts?: readonly { text?: string }[] }; contents?: readonly { parts?: readonly { text?: string }[] }[] } : {};
      const instruction = request.systemInstruction?.parts?.[0]?.text ?? "";
      const userInput = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as { headers?: readonly string[]; products?: readonly { productRef: string; sourceName: string }[] };
      let text: string;
      if (instruction.includes("supermarket presentation metadata only")) {
        const products = userInput.products ?? [];
        text = JSON.stringify({
          names: products.map((product) => ({ productRef: product.productRef, displayName: product.sourceName, confidence: 0.99 })),
          sourceCategories: [],
          individualCategories: products.map((product) => ({ productRef: product.productRef, categoryId: "cold-drinks-juices", confidence: 0.99 })),
          families: products.map((product) => ({ displayName: product.sourceName, confidence: 0.99, members: [{ productRef: product.productRef, variantLabel: product.sourceName }] })),
        });
      } else {
        const targetByHeader = new Map<string, (typeof TARGETS)[number]>(
          HEADERS.map((sourceHeader, index) => [sourceHeader, TARGETS[index]]),
        );
        text = JSON.stringify({ mappings: (userInput.headers ?? HEADERS).map((sourceHeader) => ({ sourceHeader, targetField: targetByHeader.get(sourceHeader) ?? null, confidence: 0.99, explanation: "The source column matches this commerce fact." })), uncertainties: [] });
      }
      return new Response(JSON.stringify({ candidates: [{ content: { parts: [{ text }] } }] }), { status: 200, headers: { "content-type": "application/json" } });
    },
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY; else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL; else process.env.GEMINI_MODEL = originalModel;
    },
  };
}
