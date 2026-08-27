import assert from "node:assert/strict";
import test from "node:test";
import { buildApp } from "./app.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK"];
const TARGETS = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity"];

test("Source SKU preview reads the immutable staged parse instead of browser row material", async () => {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  globalThis.fetch = async () => new Response(JSON.stringify({
    candidates: [{
      content: {
        parts: [{
          text: JSON.stringify({
            mappings: HEADERS.map((sourceHeader, index) => ({
              sourceHeader,
              targetField: TARGETS[index],
              confidence: 0.99,
              explanation: "The source column matches this commerce fact."
            })),
            uncertainties: []
          })
        }]
      }
    }]
  }), { status: 200, headers: { "content-type": "application/json" } });

  const buildAppWithStagedRows = buildApp as unknown as (options: {
    authorizeMappingProfile: () => Promise<{ ok: true }>;
    sourceSkuPreviewBackend: {
      readParseRunSummary(input: { parseRunId: string; storeId: string; outletId: string }): Promise<unknown>;
      listParseRows(input: { parseRunId: string; storeId: string; outletId: string; pageSize: number; cursor?: string }): Promise<unknown>;
    };
  }) => ReturnType<typeof buildApp>;

  const app = buildAppWithStagedRows({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: {
      readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
        assert.equal(parseRunId, "parse-run-7");
        assert.equal(storeId, "store-1");
        assert.equal(outletId, "outlet-1");
        return {
          ok: true,
          data: {
            parseRunId,
            version: 7,
            state: "staged",
            stagedRowCount: 1
          }
        };
      },
      listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
        assert.equal(parseRunId, "parse-run-7");
        assert.equal(storeId, "store-1");
        assert.equal(outletId, "outlet-1");
        assert.equal(pageSize, 100);
        assert.equal(cursor, undefined);
        return {
          ok: true,
          data: {
            items: [{
              stagedRowId: "00000000-0000-4000-8000-000000000001",
              sourceSheetName: "Stock",
              rowNumber: 2,
              rowHash: "a".repeat(64),
              normalizedValues: {
                "column:1": "100482",
                "column:2": "8901234567890",
                "column:3": "Coca-Cola 750ml",
                "column:4": "45.00",
                "column:5": "42.00",
                "column:6": "17.000"
              },
              issueCodes: []
            }]
          }
        };
      }
    }
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-7",
        parseRunVersion: 7,
        pageSize: 100,
        rows: [{
          sourceRowNumber: 999,
          values: ["BROWSER-FAKE", "", "Fabricated", "1", "1", "999"]
        }]
      }
    });

    assert.equal(response.statusCode, 200);
    assert.deepEqual(response.json().summary, {
      total: 1,
      ready: 1,
      errors: 0,
      warnings: 0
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
        stock: "17.000"
      },
      normalized: {
        itemCode: "100482",
        barcode: "8901234567890",
        rawName: "Coca-Cola 750ml",
        mrpPaise: 4500,
        sellingPricePaise: 4200,
        stockQuantity: 17,
        onlineStockQuantity: 17
      },
      errors: [],
      warnings: []
    });
  } finally {
    globalThis.fetch = originalFetch;
    if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
    else process.env.GEMINI_API_KEY = originalApiKey;
    if (originalModel === undefined) delete process.env.GEMINI_MODEL;
    else process.env.GEMINI_MODEL = originalModel;
    await app.close();
  }
});

async function createConfirmedProfile(app: ReturnType<typeof buildApp>): Promise<string> {
  const proposalResponse = await app.inject({
    method: "POST",
    url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
    payload: {
      aiSampleDisclosureAcknowledged: true,
      sheetName: "Stock",
      headerRowNumber: 1,
      headers: HEADERS,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17.000"]]
    }
  });
  assert.equal(proposalResponse.statusCode, 201);

  const profileResponse = await app.inject({
    method: "POST",
    url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles",
    payload: {
      proposalId: proposalResponse.json().proposalId,
      humanConfirmed: true,
      sourceProductIdentity: "ITEMCODE",
      mappings: HEADERS.map((sourceHeader, index) => ({
        sourceHeader,
        targetField: TARGETS[index]
      }))
    }
  });
  assert.equal(profileResponse.statusCode, 201);
  return profileResponse.json().mappingProfileId as string;
}
