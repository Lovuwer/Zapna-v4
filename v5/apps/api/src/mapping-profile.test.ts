import { afterEach, describe, expect, it, vi } from "vitest";
import { buildApp } from "./app.js";

describe("mapping profile learning", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("rejects mapping review before AI sample disclosure without contacting the provider", async () => {
    const providerFetch = vi.fn();
    vi.stubGlobal("fetch", providerFetch);
    const app = buildApp();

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

    expect(response.statusCode).toBe(400);
    expect(response.json()).toMatchObject({
      code: "mapping.ai_disclosure_required"
    });
    expect(providerFetch).not.toHaveBeenCalled();

    await app.close();
  });
});
