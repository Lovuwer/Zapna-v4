import assert from "node:assert/strict";
import test from "node:test";
import { buildApp } from "./app.js";

test("mapping review requires AI sample disclosure before provider use", async () => {
  const originalFetch = globalThis.fetch;
  let providerCallCount = 0;
  globalThis.fetch = async () => {
    providerCallCount += 1;
    return new Response("{}", { status: 200, headers: { "content-type": "application/json" } });
  };
  const app = buildApp();

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: false,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITMCODE", "ITMDESC", "NRPRICE", "BALQTY"],
        rows: [["100482", "Coca-Cola 750ml", "42", "14"]]
      }
    });

    assert.equal(response.statusCode, 400);
    assert.equal(response.json().code, "mapping.ai_disclosure_required");
    assert.equal(providerCallCount, 0);
  } finally {
    globalThis.fetch = originalFetch;
    await app.close();
  }
});

test("golden 06 and 41 create a bounded independently-reviewed mapping proposal", async () => {
  const originalFetch = globalThis.fetch;
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  let providerBody: Record<string, unknown> | undefined;

  globalThis.fetch = async (_input, init) => {
    providerBody = JSON.parse(String(init?.body)) as Record<string, unknown>;
    return new Response(JSON.stringify({
      candidates: [{
        content: {
          parts: [{
            text: JSON.stringify({
              mappings: [
                { sourceHeader: "ITMCODE", targetField: "item_code", confidence: 0.99, explanation: "Stable item identifier." },
                { sourceHeader: "ITMDESC", targetField: "display_name", confidence: 0.99, explanation: "Product description." },
                { sourceHeader: "NRPRICE", targetField: "selling_price_paise", confidence: 0.98, explanation: "Retail selling price." },
                { sourceHeader: "MAXPRICE", targetField: "mrp_paise", confidence: 0.98, explanation: "Maximum retail price." },
                { sourceHeader: "BALQTY", targetField: "stock_quantity", confidence: 0.98, explanation: "Closing balance quantity." },
                { sourceHeader: "GRPCODE", targetField: "category", confidence: 0.95, explanation: "Source category code." }
              ],
              uncertainties: []
            })
          }]
        }
      }]
    }), { status: 200, headers: { "content-type": "application/json" } });
  };

  const app = buildApp();
  const rows = [
    ["100482", "Coca-Cola 750ml", "42", "45", "14", "BEVERAGES"],
    ["100483", "Pepsi 1L", "72", "80", "32", "BEVERAGES"],
    ["100484", "Sprite 750ml", "40", "45", "8", "BEVERAGES"],
    ["100485", "Milk 1L", "54", "56", "21", "DAIRY"],
    ["100486", "Bread 400g", "38", "40", "11", "BAKERY"],
    ["100487", "Curd 500g", "35", "36", "17", "DAIRY"],
    ["100488", "Rice 5kg", "410", "450", "6", "GROCERY"]
  ];

  try {
    const response = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 5,
        headers: ["ITMCODE", "ITMDESC", "NRPRICE", "MAXPRICE", "BALQTY", "GRPCODE"],
        rows
      }
    });

    assert.equal(response.statusCode, 201);
    const body = response.json();
    assert.equal(typeof body.proposalId, "string");
    assert.deepEqual(
      body.mappingRows.map((row: { sourceHeader: string; suggestedField: string | null }) => [row.sourceHeader, row.suggestedField]),
      [
        ["ITMCODE", "item_code"],
        ["ITMDESC", "display_name"],
        ["NRPRICE", "selling_price_paise"],
        ["MAXPRICE", "mrp_paise"],
        ["BALQTY", "stock_quantity"],
        ["GRPCODE", "category"]
      ]
    );
    assert.deepEqual(body.mappingRows[0].examples, ["100482", "100483", "100484"]);
    assert.equal(body.mappingRows[0].valueShape, "integer-like");
    assert.equal(body.sourceProductIdentity.recommendedSourceHeader, "ITMCODE");
    assert.match(body.sourceProductIdentity.explanation, /same product the next time/i);
    assert.match(body.sourceProductIdentity.example, /100482/);

    assert.ok(providerBody);
    const contents = providerBody.contents as Array<{ parts: Array<{ text: string }> }>;
    const providerInput = JSON.parse(contents[0].parts[0].text) as Record<string, unknown>;
    assert.deepEqual(Object.keys(providerInput).sort(), [
      "allowedTargetSchema",
      "columnStats",
      "deterministicProposal",
      "headers",
      "representativeRows",
      "sheetMetadata"
    ]);
    assert.deepEqual(providerInput.sheetMetadata, { sheetName: "Stock", headerRowNumber: 5 });
    assert.equal((providerInput.representativeRows as unknown[]).length, 5);
    assert.deepEqual(providerInput.headers, ["ITMCODE", "ITMDESC", "NRPRICE", "MAXPRICE", "BALQTY", "GRPCODE"]);
    assert.equal(JSON.stringify(providerInput).includes("store-1"), false);
    assert.equal(JSON.stringify(providerInput).includes("outlet-1"), false);
  } finally {
    globalThis.fetch = originalFetch;
    if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
    else process.env.GEMINI_API_KEY = originalApiKey;
    if (originalModel === undefined) delete process.env.GEMINI_MODEL;
    else process.env.GEMINI_MODEL = originalModel;
    await app.close();
  }
});
