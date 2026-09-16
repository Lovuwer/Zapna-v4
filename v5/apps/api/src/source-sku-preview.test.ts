import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, type SourceSkuPreviewBackend } from "./app-test-support.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK"];
const TARGETS = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity"];
const PARSE_RUN_ID = "parse-run-7";
const PARSE_RUN_VERSION = 7;

test("a confirmed mapping previews ready Source SKUs with raw facts and deterministic normalized values", async () => {
  const restoreProvider = stubGemini();
  let providerCallCount = 0;
  const originalFetch = globalThis.fetch;
  globalThis.fetch = async (...args) => {
    providerCallCount += 1;
    return restoreProvider.fetch(...args);
  };

  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend([
      ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17.000"],
    ]),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const providerCallsAfterProfile = providerCallCount;

    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: previewRequest(mappingProfileId),
    });

    assert.equal(response.statusCode, 200);
    assert.equal(providerCallCount, providerCallsAfterProfile);
    assert.deepEqual(response.json().summary, {
      total: 1,
      ready: 1,
      errors: 0,
      warnings: 0,
    });
    assert.deepEqual(response.json().rows[0], {
      sourceRowNumber: 2,
      status: "ready",
      sourceFacts: {
        sourceProductIdentity: "100482",
        itemCode: "100482",
        barcode: "8901234567890",
        rawName: "Coca-Cola 750ml",
        mrp: "45.00",
        sellingPrice: "42.00",
        stock: "17.000",
      },
      normalized: {
        itemCode: "100482",
        barcode: "8901234567890",
        rawName: "Coca-Cola 750ml",
        mrpPaise: 4500,
        sellingPricePaise: 4200,
        stockQuantity: 17,
        onlineStockQuantity: 17,
      },
      errors: [],
      warnings: [],
    });
    assert.deepEqual(response.json().page, { pageSize: 100 });
  } finally {
    globalThis.fetch = originalFetch;
    restoreProvider.restoreEnvironment();
    await app.close();
  }
});

test("Source SKU preview fails closed when the operator capability is missing", async () => {
  const app = buildApp();
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: previewRequest("profile-1"),
    });

    assert.equal(response.statusCode, 401);
    assert.equal(response.json().code, "auth.operator_required");
  } finally {
    await app.close();
  }
});

test("partial Source SKU previews keep valid rows ready and surface identity, money, and stock exceptions per row", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;

  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend([
      ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
      ["", "8901234567891", "Pepsi 1L", "80", "72", "0"],
      ["100483", "8901234567892", "Sprite 750ml", "45", "42", "17.000"],
      ["100483", "8901234567893", "Sprite 1L", "50", "48", "14"],
      ["100484", "8901234567894", "Milk 1L", "60", "42.005", "-2"],
      ["100485", "8901234567895", "Bread 400g", "40", "38", "17.5"],
      ["100486", "8901234567896", "Curd 500g", "36", "35", "N/A"],
      ["100487", "8901234567897", "Rice 5kg", "450", "410", "--"],
      ["100488", "PLU-42", "Store-made Bread", "30", "28", "4"],
      ["100489", "8901234567898", "Tea 250g", "0", "10", "3"],
      ["100490", "8901234567899", "Coffee 250g", "-1", "10", "3"],
    ]),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: previewRequest(mappingProfileId),
    });

    assert.equal(response.statusCode, 200);
    assert.deepEqual(response.json().summary, {
      total: 11,
      ready: 2,
      errors: 9,
      warnings: 1,
    });

    const rows = response.json().rows as Array<Record<string, unknown>>;
    assert.equal(rows[0]?.status, "ready");
    assert.equal(rows[1]?.status, "error");
    assert.match(JSON.stringify(rows[1]?.errors), /product identifier/i);
    assert.deepEqual(rows[2]?.sourceFacts, {
      sourceProductIdentity: "100483",
      itemCode: "100483",
      barcode: "8901234567892",
      rawName: "Sprite 750ml",
      mrp: "45",
      sellingPrice: "42",
      stock: "17.000",
    });
    assert.equal(rows[2]?.status, "error");
    assert.equal(rows[3]?.status, "error");
    assert.match(JSON.stringify(rows[2]?.errors), /duplicate/i);
    assert.match(JSON.stringify(rows[3]?.errors), /duplicate/i);
    assert.deepEqual(rows[4]?.normalized, {
      itemCode: "100484",
      barcode: "8901234567894",
      rawName: "Milk 1L",
      mrpPaise: 6000,
      sellingPricePaise: null,
      stockQuantity: -2,
      onlineStockQuantity: 0,
    });
    assert.match(JSON.stringify(rows[4]?.errors), /positive amount/i);
    assert.match(JSON.stringify(rows[4]?.warnings), /online availability is set to zero/i);
    assert.equal(rows[5]?.status, "error");
    assert.equal(rows[6]?.status, "error");
    assert.equal(rows[7]?.status, "error");
    assert.match(JSON.stringify(rows[5]?.errors), /whole quantity/i);
    assert.match(JSON.stringify(rows[6]?.errors), /whole quantity/i);
    assert.match(JSON.stringify(rows[7]?.errors), /whole quantity/i);
    assert.equal(rows[8]?.status, "ready");
    assert.deepEqual(rows[8]?.sourceFacts, {
      sourceProductIdentity: "100488",
      itemCode: "100488",
      barcode: "PLU-42",
      rawName: "Store-made Bread",
      mrp: "30",
      sellingPrice: "28",
      stock: "4",
    });
    assert.equal(rows[9]?.status, "error");
    assert.equal(rows[10]?.status, "error");
    assert.match(JSON.stringify(rows[9]?.errors), /positive amount/i);
    assert.match(JSON.stringify(rows[10]?.errors), /positive amount/i);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("Source SKU preview reopens mapping review before trusting a profile after strong commerce type drift", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  let providerCallCount = 0;
  globalThis.fetch = async (...args) => {
    providerCallCount += 1;
    return provider.fetch(...args);
  };

  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend([
      ["100481", "8901234567889", "Cola A", "45.00", "42.00", "plenty"],
      ["100482", "8901234567890", "Cola B", "45.00", "42.00", "none"],
      ["100483", "8901234567891", "Cola C", "45.00", "42.00", "unknown"],
      ["100484", "8901234567892", "Cola D", "45.00", "42.00", "few"],
    ]),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const providerCallsAfterProfile = providerCallCount;
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: previewRequest(mappingProfileId),
    });

    assert.equal(response.statusCode, 409);
    assert.equal(response.json().code, "mapping.profile_drift_requires_review");
    assert.equal(response.json().mappingReviewRequired, true);
    assert.equal(providerCallCount, providerCallsAfterProfile);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("Source SKU preview treats a changed selected source sheet as mapping drift", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend([
      ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
    ], { sourceSheetName: "Inventory" }),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: previewRequest(mappingProfileId),
    });

    assert.equal(response.statusCode, 409);
    assert.equal(response.json().code, "mapping.profile_drift_requires_review");
    assert.equal(response.json().mappingReviewRequired, true);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("Source SKU preview treats the same headers on a different header row as mapping drift", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend([
      ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
    ], { firstDataRowNumber: 6 }),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: previewRequest(mappingProfileId),
    });

    assert.equal(response.statusCode, 409);
    assert.equal(response.json().code, "mapping.profile_drift_requires_review");
    assert.equal(response.json().mappingReviewRequired, true);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

function previewRequest(mappingProfileId: string) {
  return {
    mappingProfileId,
    parseRunId: PARSE_RUN_ID,
    parseRunVersion: PARSE_RUN_VERSION,
    pageSize: 100,
  };
}

function stagedBackend(
  rows: readonly (readonly string[])[],
  options: Readonly<{
    sourceSheetName?: string;
    sourceColumns?: readonly string[];
    firstDataRowNumber?: number;
  }> = {},
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(parseRunId, PARSE_RUN_ID);
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      return {
        ok: true,
        data: {
          parseRunId,
          version: PARSE_RUN_VERSION,
          state: "staged",
          stagedRowCount: rows.length,
          createdAt: "2026-08-30T00:00:00.000Z",
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(parseRunId, PARSE_RUN_ID);
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      return {
        ok: true,
        data: {
          items: rows.map((values, index) => ({
            stagedRowId: `staged-${index + 1}`,
            sourceSheetName: options.sourceSheetName ?? "Stock",
            sourceColumns: options.sourceColumns ?? HEADERS,
            rowNumber: (options.firstDataRowNumber ?? 2) + index,
            rowHash: `row-hash-${index + 1}`,
            normalizedValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
            issueCodes: [],
          })),
        },
      };
    },
  };
}

function stubGemini(): {
  fetch: typeof globalThis.fetch;
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";

  return {
    fetch: async () => new Response(JSON.stringify({
      candidates: [{
        content: {
          parts: [{
            text: JSON.stringify({
              mappings: HEADERS.map((sourceHeader, index) => ({
                sourceHeader,
                targetField: TARGETS[index],
                confidence: 0.99,
                explanation: "The source column matches this commerce fact.",
              })),
              uncertainties: [],
            }),
          }],
        },
      }],
    }), { status: 200, headers: { "content-type": "application/json" } }),
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };
}

async function createConfirmedProfile(app: ReturnType<typeof buildApp>): Promise<string> {
  const proposalResponse = await app.inject({
    method: "POST",
    url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
    payload: {
      aiSampleDisclosureAcknowledged: true,
      sheetName: "Stock",
      headerRowNumber: 1,
      headers: HEADERS,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17.000"]],
      sourceProductIdentity: "ITEMCODE",
    },
  });
  assert.equal(proposalResponse.statusCode, 201);

  const profileResponse = await app.inject({
    method: "POST",
    url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles",
    payload: {
      proposalId: proposalResponse.json().proposalId,
      humanConfirmed: true,
      mappings: HEADERS.map((sourceHeader, index) => ({
        sourceHeader,
        targetField: TARGETS[index],
      })),
    },
  });
  assert.equal(profileResponse.statusCode, 201);
  return profileResponse.json().mappingProfileId as string;
}
