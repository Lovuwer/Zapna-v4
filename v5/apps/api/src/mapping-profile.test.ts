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
