import assert from "node:assert/strict";
import test from "node:test";
import { buildApp } from "./app.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK"];
const TARGETS = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity"];

test("a confirmed mapping previews ready Source SKUs with raw facts and deterministic normalized values", async () => {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  let providerCallCount = 0;
  globalThis.fetch = async () => {
    providerCallCount += 1;
    return new Response(JSON.stringify({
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
  };

  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true })
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const providerCallsAfterProfile = providerCallCount;

    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId,
        rows: [{
          sourceRowNumber: 2,
          values: ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17.000"],
          normalized: { itemCode: "AI-invented", sellingPricePaise: 1, stockQuantity: 999 }
        }]
      }
    });

    assert.equal(response.statusCode, 200);
    assert.equal(providerCallCount, providerCallsAfterProfile);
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

test("Source SKU preview fails closed when the operator capability is missing", async () => {
  const app = buildApp();
  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId: "profile-1",
        rows: [{ sourceRowNumber: 2, values: ["100482"] }]
      }
    });

    assert.equal(response.statusCode, 401);
    assert.equal(response.json().code, "auth.operator_required");
  } finally {
    await app.close();
  }
});

test("partial Source SKU previews keep valid rows ready and surface identity, money, and stock exceptions per row", async () => {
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

  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true })
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
      payload: {
        mappingProfileId,
        rows: [
          { sourceRowNumber: 2, values: ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"] },
          { sourceRowNumber: 3, values: ["", "8901234567891", "Pepsi 1L", "80", "72", "0"] },
          { sourceRowNumber: 4, values: ["100483", "8901234567892", "Sprite 750ml", "45", "42", "17.000"] },
          { sourceRowNumber: 5, values: ["100483", "8901234567893", "Sprite 1L", "50", "48", "14"] },
          { sourceRowNumber: 6, values: ["100484", "8901234567894", "Milk 1L", "60", "42.005", "-2"] },
          { sourceRowNumber: 7, values: ["100485", "8901234567895", "Bread 400g", "40", "38", "17.5"] },
          { sourceRowNumber: 8, values: ["100486", "8901234567896", "Curd 500g", "36", "35", "N/A"] },
          { sourceRowNumber: 9, values: ["100487", "8901234567897", "Rice 5kg", "450", "410", "--"] },
          { sourceRowNumber: 10, values: ["100488", "PLU-42", "Store-made Bread", "30", "28", "4"] },
          { sourceRowNumber: 11, values: ["100489", "8901234567898", "Tea 250g", "0", "10", "3"] },
          { sourceRowNumber: 12, values: ["100490", "8901234567899", "Coffee 250g", "-1", "10", "3"] }
        ]
      }
    });

    assert.equal(response.statusCode, 200);
    assert.deepEqual(response.json().summary, {
      total: 11,
      ready: 2,
      errors: 9,
      warnings: 1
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
      stock: "17.000"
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
      onlineStockQuantity: 0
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
      stock: "4"
    });
    assert.equal(rows[9]?.status, "error");
    assert.equal(rows[10]?.status, "error");
    assert.match(JSON.stringify(rows[9]?.errors), /positive amount/i);
    assert.match(JSON.stringify(rows[10]?.errors), /positive amount/i);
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
