import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, type SourceSkuPreviewBackend } from "./app-test-support.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK"];
const TARGETS = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity"];
const PARSE_RUN_ID = "parse-run-7";

test("Source SKU preview reads the immutable staged parse instead of browser row material", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;

  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: singlePageBackend([
      ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17.000"],
    ]),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId,
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: 7,
        pageSize: 100,
        rows: [{
          sourceRowNumber: 999,
          values: ["BROWSER-FAKE", "", "Fabricated", "1", "1", "999"],
        }],
      },
    });

    assert.equal(response.statusCode, 200);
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
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("Source SKU preview rejects a stale parse version before reading staged rows", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  let rowReadCount = 0;

  const backend: SourceSkuPreviewBackend = {
    readParseRunSummary: async () => ({
      ok: true,
      data: {
        parseRunId: PARSE_RUN_ID,
        version: 8,
        state: "staged",
        stagedRowCount: 1,
        createdAt: "2026-08-30T00:00:00.000Z",
      },
    }),
    listParseRows: async () => {
      rowReadCount += 1;
      return { ok: true, data: { items: [] } };
    },
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId,
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: 7,
        pageSize: 100,
      },
    });

    assert.equal(response.statusCode, 409);
    assert.equal(response.json().code, "source_sku.parse_run_version_mismatch");
    assert.equal(rowReadCount, 0);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("Source SKU preview accepts 50,000 staged rows through backend paging while bounding the HTTP response", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const totalRows = 50_000;
  let pageReadCount = 0;

  const backend: SourceSkuPreviewBackend = {
    readParseRunSummary: async ({ parseRunId }) => ({
      ok: true,
      data: {
        parseRunId,
        version: 7,
        state: "staged",
        stagedRowCount: totalRows,
        createdAt: "2026-08-30T00:00:00.000Z",
      },
    }),
    listParseRows: async ({ pageSize, cursor }) => {
      pageReadCount += 1;
      const offset = cursor ? Number(cursor.slice("backend:".length)) : 0;
      const end = Math.min(offset + pageSize, totalRows);
      return {
        ok: true,
        data: {
          items: Array.from({ length: end - offset }, (_, pageIndex) => {
            const index = offset + pageIndex;
            return stagedRow(index);
          }),
          ...(end < totalRows ? { nextCursor: `backend:${end}` } : {}),
        },
      };
    },
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId,
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: 7,
        pageSize: 25,
      },
    });

    assert.equal(response.statusCode, 200);
    assert.deepEqual(response.json().summary, {
      total: totalRows,
      ready: totalRows,
      errors: 0,
      warnings: 0,
    });
    assert.equal(response.json().rows.length, 25);
    assert.deepEqual(response.json().page, {
      pageSize: 25,
      nextCursor: "offset:25",
    });
    assert.equal(pageReadCount, 500);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

function singlePageBackend(rows: readonly (readonly string[])[]): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(parseRunId, PARSE_RUN_ID);
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      return {
        ok: true,
        data: {
          parseRunId,
          version: 7,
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
          items: rows.map((values, index) => stagedRow(index, values)),
        },
      };
    },
  };
}

function stagedRow(index: number, values?: readonly string[]) {
  const rowValues = values ?? [
    `ITEM-${index + 1}`,
    `LOCAL-${index + 1}`,
    `Product ${index + 1}`,
    "45.00",
    "42.00",
    "17",
  ];
  return {
    stagedRowId: `staged-${index + 1}`,
    sourceSheetName: "Stock",
    sourceColumns: HEADERS,
    rowNumber: index + 2,
    rowHash: `row-hash-${index + 1}`,
    normalizedValues: Object.fromEntries(rowValues.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
    issueCodes: [],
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
