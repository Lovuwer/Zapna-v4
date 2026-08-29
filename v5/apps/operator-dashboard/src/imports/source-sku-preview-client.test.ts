import { describe, expect, it } from "vitest";
import { createSourceSkuPreviewClient } from "./source-sku-preview";

describe("Source SKU preview client", () => {
  it("posts only the confirmed profile and server-issued parse coordinates through the protected same-origin seam", async () => {
    let requestedUrl = "";
    let requestedHeaders = new Headers();
    let requestedBody: Record<string, unknown> | null = null;
    let serializedBody = "";

    const client = createSourceSkuPreviewClient({
      authMode: "cookie",
      deviceBindingProof: async () => "binding-proof-123",
      fetch: async (input, init) => {
        requestedUrl = String(input);
        requestedHeaders = new Headers(init?.headers);
        serializedBody = String(init?.body);
        requestedBody = JSON.parse(serializedBody) as Record<string, unknown>;
        return new Response(JSON.stringify({
          mappingProfileId: "profile-1",
          parseRunId: "parse-run-7",
          parseRunVersion: 7,
          summary: { total: 50_000, ready: 49_990, errors: 10, warnings: 2 },
          rows: [{
            sourceRowNumber: 2,
            status: "ready",
            sourceFacts: { sourceProductIdentity: "100482", itemCode: "100482", barcode: "8901234567890", rawName: "Coca-Cola 750ml", mrp: "45.00", sellingPrice: "42.00", stock: "17.000" },
            normalized: { itemCode: "100482", barcode: "8901234567890", rawName: "Coca-Cola 750ml", mrpPaise: 4500, sellingPricePaise: 4200, stockQuantity: 17, onlineStockQuantity: 17 },
            errors: [],
            warnings: []
          }],
          page: { pageSize: 100, nextCursor: "offset:100" }
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
    });

    const result = await client.preview({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-run-7",
      parseRunVersion: 7
    });

    expect(result.ok).toBe(true);
    expect(requestedUrl).toBe("/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews");
    expect(requestedHeaders.get("x-device-binding-proof")).toBe("binding-proof-123");
    expect(requestedBody).toEqual({
      mappingProfileId: "profile-1",
      parseRunId: "parse-run-7",
      parseRunVersion: 7,
      pageSize: 100
    });
    expect(requestedBody).not.toHaveProperty("rows");
    expect(serializedBody.length).toBeLessThan(512);
  });

  it("rejects a successful response bound to different staged coordinates", async () => {
    const client = createSourceSkuPreviewClient({
      authMode: "cookie",
      deviceBindingProof: async () => "binding-proof-123",
      fetch: async () => new Response(JSON.stringify({
        mappingProfileId: "profile-1",
        parseRunId: "parse-run-other",
        parseRunVersion: 7,
        summary: { total: 0, ready: 0, errors: 0, warnings: 0 },
        rows: [],
        page: { pageSize: 100 }
      }), { status: 200, headers: { "content-type": "application/json" } })
    });

    const result = await client.preview({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-run-7",
      parseRunVersion: 7
    });

    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.problem.code).toBe("contract.incompatible");
  });

  it("preserves the server mapping-review handoff when a trusted profile has drifted", async () => {
    const client = createSourceSkuPreviewClient({
      authMode: "cookie",
      deviceBindingProof: async () => "binding-proof-123",
      fetch: async () => new Response(JSON.stringify({
        code: "mapping.profile_drift_requires_review",
        title: "The inventory shape changed. Review the mapping again.",
        mappingReviewRequired: true,
      }), { status: 409, headers: { "content-type": "application/json" } }),
    });

    const result = await client.preview({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-run-7",
      parseRunVersion: 7,
    });

    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.problem).toMatchObject({
      code: "mapping.profile_drift_requires_review",
      mappingReviewRequired: true,
      retryable: false,
    });
  });
});
