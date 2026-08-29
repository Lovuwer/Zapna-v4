import { describe, expect, it, vi } from "vitest";
import { createCatalogEnrichmentClient } from "./catalog-enrichment";

describe("catalog enrichment client", () => {
  it("sends only staged coordinates for review and only acceptance flags for bulk acceptance", async () => {
    const fetch = vi.fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(new Response(JSON.stringify(proposalPayload()), { status: 201, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify({
        enrichmentReviewId: "review-1",
        accepted: { names: 2, categories: 2, publishableProducts: 2 },
        attention: { names: 1, categories: 1 },
      }), { status: 201, headers: { "content-type": "application/json" } }));

    const client = createCatalogEnrichmentClient({
      authMode: "bearer",
      authToken: async () => "token-1",
      deviceBindingProof: async () => "proof-1",
      fetch,
    });

    const proposed = await client.propose({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
    });
    expect(proposed.ok).toBe(true);

    const firstInit = fetch.mock.calls[0]?.[1];
    expect(JSON.parse(String(firstInit?.body))).toEqual({
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
    });
    expect(new Headers(firstInit?.headers).get("authorization")).toBe("Bearer token-1");
    expect(new Headers(firstInit?.headers).get("X-Device-Binding-Proof")).toBe("proof-1");

    const accepted = await client.acceptReady({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      proposalId: "proposal-1",
    });
    expect(accepted.ok).toBe(true);
    expect(JSON.parse(String(fetch.mock.calls[1]?.[1]?.body))).toEqual({
      acceptReadyNames: true,
      acceptReadyCategories: true,
    });
  });
});

function proposalPayload() {
  return {
    proposalId: "proposal-1",
    mappingProfileId: "profile-1",
    parseRunId: "parse-1",
    parseRunVersion: 7,
    names: {
      summary: { ready: 2, attention: 1 },
      examples: [
        { sourceProductIdentity: "1001", sourceName: "COCACOLA PET 750ML", displayName: "Coca-Cola 750 ml", confidence: 0.99, status: "ready" },
      ],
      attention: [
        { sourceProductIdentity: "1003", sourceName: "LOCAL MIX", displayName: "Local Mix Organic", confidence: 0.99, status: "attention", reason: "Adds source meaning." },
      ],
    },
    categories: {
      summary: { ready: 2, attention: 1 },
      sourceCategoryMappings: [
        { sourceCategory: "COOLDRINK", categoryId: "cold-drinks-juices", confidence: 0.99, status: "ready" },
        { sourceCategory: "LOCAL MIX", categoryId: null, confidence: 0.5, status: "attention", reason: "No safe category." },
      ],
      individualMappings: [],
      attention: [
        { sourceCategory: "LOCAL MIX", categoryId: null, confidence: 0.5, status: "attention", reason: "No safe category." },
      ],
    },
  };
}
