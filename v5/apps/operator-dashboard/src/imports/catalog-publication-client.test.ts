import { describe, expect, it, vi } from "vitest";
import { createCatalogPublicationClient } from "./catalog-publication";

const HASH = "a".repeat(64);
const CONFIRMATION = "b".repeat(64);
const MASS_CONFIRMATION = "c".repeat(64);
const PREVIEW_TOKEN = "d".repeat(64);

describe("catalog publication client", () => {
  it("uses the server preview as the exact apply and rollback coordinate", async () => {
    const fetch = vi.fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(new Response(JSON.stringify(previewPayload()), { status: 200, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ summary: { total: 2, published: 2, unpublished: 0 }, rows: [] }), { status: 201, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ importId: HASH, state: "rolled_back" }), { status: 200, headers: { "content-type": "application/json" } }));
    const client = createCatalogPublicationClient({
      authMode: "bearer",
      authToken: async () => "token-1",
      deviceBindingProof: async () => "proof-1",
      fetch,
    });
    const scope = { storeId: "store-1", outletId: "outlet-1" };

    const preview = await client.preview({ scope, mappingProfileId: "profile-1", parseRunId: "parse-1", parseRunVersion: 7, enrichmentReviewId: "review-1" });
    expect(preview.ok).toBe(true);
    if (!preview.ok) return;
    expect(fetch.mock.calls[0]?.[0]).toBe("/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publication-previews");
    expect(JSON.parse(String(fetch.mock.calls[0]?.[1]?.body))).toEqual({
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
      enrichmentReviewId: "review-1",
    });
    expect(new Headers(fetch.mock.calls[0]?.[1]?.headers).get("authorization")).toBe("Bearer token-1");
    expect(new Headers(fetch.mock.calls[0]?.[1]?.headers).get("X-Device-Binding-Proof")).toBe("proof-1");
    expect(preview.data.customerPreview).toMatchObject({
      readyListingCount: 1,
      products: [{ name: "Coca-Cola Original", soldOut: false }],
    });

    const applied = await client.apply({ scope, preview: preview.data, enrichmentReviewId: "review-1" });
    expect(applied).toEqual({ ok: true, data: { importId: HASH } });
    expect(JSON.parse(String(fetch.mock.calls[1]?.[1]?.body))).toEqual({
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
      enrichmentReviewId: "review-1",
      previewToken: PREVIEW_TOKEN,
      disappearanceConfirmationToken: CONFIRMATION,
      massDisappearanceConfirmationToken: MASS_CONFIRMATION,
    });

    const rolledBack = await client.rollback({ scope, importId: HASH });
    expect(rolledBack).toEqual({ ok: true, data: { importId: HASH, state: "rolled_back" } });
    expect(fetch.mock.calls[2]?.[0]).toBe(`/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publications/${HASH}/rollback`);
  });

  it("preserves the mapping-review handoff from the preview route", async () => {
    const client = createCatalogPublicationClient({
      authMode: "cookie",
      deviceBindingProof: async () => "proof-1",
      fetch: async () => new Response(JSON.stringify({
        code: "mapping.profile_drift_requires_review",
        title: "The recurring export changed shape. Review the mapping again.",
        mappingReviewRequired: true,
      }), { status: 409, headers: { "content-type": "application/json" } }),
    });
    const result = await client.preview({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
      enrichmentReviewId: "review-1",
    });
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.problem).toMatchObject({
      code: "mapping.profile_drift_requires_review",
      mappingReviewRequired: true,
      retryable: false,
    });
  });
});

function previewPayload() {
  return {
    importId: HASH,
    previewToken: PREVIEW_TOKEN,
    mappingProfileId: "profile-1",
    parseRunId: "parse-1",
    parseRunVersion: 7,
    summary: {
      createdListings: 1,
      priceMrpChanges: 2,
      stockChanges: 1,
      newlyUnavailable: 4,
      enrichmentExceptions: 1,
      validationFailures: 1,
      quarantinedConflicts: 1,
      anomalies: 1,
    },
    customerPreview: {
      readyListingCount: 1,
      products: [{
        id: "product-1",
        name: "Coca-Cola Original",
        images: [],
        categoryId: "snacks-drinks",
        subcategoryId: "cold-drinks-juices",
        etaMins: 0,
        soldOut: false,
        variants: [{
          id: "listing-1",
          label: "750 ml",
          price: 4200,
          mrp: 4500,
          displayPrice: "₹42",
          displayOriginalPrice: "₹45",
          displayDiscount: "7% OFF",
          unitLabel: "750 ml",
          inStock: true,
        }],
      }],
    },
    rows: [{
      sourceRowNumber: 2,
      sourceProductIdentity: "100482",
      kind: "listing_change",
      before: { sellingPricePaise: 4000, mrpPaise: 4500, stockQuantity: 8, onlineStockQuantity: 8, available: true },
      after: { sellingPricePaise: 400, mrpPaise: 4500, stockQuantity: 8, onlineStockQuantity: 8, available: true },
      changes: ["price_mrp"],
      anomalies: [{ code: "catalog_import.extreme_price_change", message: "Large price change compared with the current listing." }],
    }],
    disappearance: {
      count: 4,
      suspiciousMassDisappearance: true,
      confirmationToken: CONFIRMATION,
      massDisappearanceConfirmationToken: MASS_CONFIRMATION,
    },
  };
}
