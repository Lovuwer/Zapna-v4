import { describe, expect, it, vi } from "vitest";
import { createCatalogEnrichmentClient, parseCatalogEnrichmentProgress } from "./catalog-enrichment";

describe("catalog enrichment client", () => {

  it("rejects internally inconsistent durable preparation counters", () => {
    expect(parseCatalogEnrichmentProgress({
      stage: "preparing_products",
      totalProducts: 100,
      completedProducts: 80,
      failedProducts: 30,
      totalBatches: 2,
      completedBatches: 1,
      failedBatches: 2,
      retriedBatches: 0,
      remainingBatches: 1,
    })).toBeNull();
  });

  it("sends only staged coordinates for review and only acceptance flags for bulk acceptance", async () => {
    const fetch = vi.fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(new Response(JSON.stringify(proposalPayload()), { status: 201, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify(proposalPayload()), { status: 200, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify(proposalPayload()), { status: 200, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify(proposalPayload()), { status: 200, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify({
        enrichmentReviewId: "review-1",
        accepted: { names: 2, categories: 2, families: 1, publishableProducts: 2 },
        attention: { names: 1, categories: 1, families: 1 },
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
    expect(proposed.ok ? proposed.data : null).toMatchObject({
      references: {
        summary: { matching: 0, conflicts: 1 },
        conflicts: [{
          sourceProductIdentity: "1002",
          status: "conflict",
          gtin: "3017624010701",
          reason: "The OFF product identity conflicts with the trusted store product evidence.",
        }],
      },
    });

    const firstInit = fetch.mock.calls[0]?.[1];
    expect(JSON.parse(String(firstInit?.body))).toEqual({
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
    });
    expect(new Headers(firstInit?.headers).get("authorization")).toBe("Bearer token-1");
    expect(new Headers(firstInit?.headers).get("X-Device-Binding-Proof")).toBe("proof-1");

    const reviewed = await client.reviewAttention({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      proposalId: "proposal-1",
      review: {
        kind: "name",
        sourceProductIdentity: "1003",
        decision: "keep_source",
      },
    });
    expect(reviewed.ok).toBe(true);
    expect(fetch.mock.calls[1]?.[0]).toBe("/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/proposal-1/review-attention");
    expect(JSON.parse(String(fetch.mock.calls[1]?.[1]?.body))).toEqual({
      kind: "name",
      sourceProductIdentity: "1003",
      decision: "keep_source",
    });

    const reviewedFamily = await client.reviewAttention({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      proposalId: "proposal-1",
      review: {
        kind: "family",
        familyRef: "family-local",
        decision: "keep_separate",
      },
    });
    expect(reviewedFamily.ok).toBe(true);
    expect(JSON.parse(String(fetch.mock.calls[2]?.[1]?.body))).toEqual({
      kind: "family",
      familyRef: "family-local",
      decision: "keep_separate",
    });

    const reviewedFamilyMember = await client.reviewAttention({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      proposalId: "proposal-1",
      review: {
        kind: "family_member",
        familyRef: "family-local",
        sourceProductIdentity: "1003",
        decision: "keep_separate",
      },
    });
    expect(reviewedFamilyMember.ok).toBe(true);
    expect(JSON.parse(String(fetch.mock.calls[3]?.[1]?.body))).toEqual({
      kind: "family_member",
      familyRef: "family-local",
      sourceProductIdentity: "1003",
      decision: "keep_separate",
    });

    const accepted = await client.acceptReady({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      proposalId: "proposal-1",
    });
    expect(accepted.ok).toBe(true);
    expect(JSON.parse(String(fetch.mock.calls[4]?.[1]?.body))).toEqual({
      acceptReadyNames: true,
      acceptReadyCategories: true,
      acceptReadyFamilies: true,
    });
  });

  it("preserves a mapping-review handoff returned before enrichment", async () => {
    const client = createCatalogEnrichmentClient({
      authMode: "cookie",
      deviceBindingProof: async () => "proof-1",
      fetch: async () => new Response(JSON.stringify({
        code: "mapping.profile_drift_requires_review",
        title: "The recurring export changed shape. Review the mapping again.",
        mappingReviewRequired: true,
      }), { status: 409, headers: { "content-type": "application/json" } }),
    });

    const result = await client.propose({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
    });

    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.problem).toMatchObject({
      code: "mapping.profile_drift_requires_review",
      mappingReviewRequired: true,
      retryable: false,
    });
  });

  it("continues server-owned preparation through durable progress responses", async () => {
    const progress = (completedProducts: number, completedBatches: number) => ({
      stage: completedBatches === 3 ? "ready_for_review" : "preparing_products",
      totalProducts: 201,
      completedProducts,
      failedProducts: 0,
      totalBatches: 3,
      completedBatches,
      failedBatches: 0,
      retriedBatches: 0,
      remainingBatches: 3 - completedBatches,
    });
    const fetch = vi.fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(new Response(JSON.stringify({
        state: "processing",
        mappingProfileId: "profile-1",
        parseRunId: "parse-1",
        parseRunVersion: 7,
        progress: progress(100, 1),
      }), { status: 202, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify({
        state: "processing",
        mappingProfileId: "profile-1",
        parseRunId: "parse-1",
        parseRunVersion: 7,
        progress: progress(200, 2),
      }), { status: 202, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify({
        ...proposalPayload(),
        progress: progress(201, 3),
      }), { status: 201, headers: { "content-type": "application/json" } }));
    const onProgress = vi.fn();
    const client = createCatalogEnrichmentClient({
      authMode: "cookie",
      deviceBindingProof: async () => "proof-1",
      fetch,
    });

    const result = await client.propose({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
      onProgress,
    });

    expect(result.ok).toBe(true);
    expect(fetch).toHaveBeenCalledTimes(3);
    expect(onProgress.mock.calls.map(([value]) => value.completedProducts)).toEqual([100, 200, 201]);
    expect(onProgress.mock.calls.map(([value]) => value.stage)).toEqual([
      "preparing_products",
      "preparing_products",
      "ready_for_review",
    ]);
    expect(fetch.mock.calls.map(([, init]) => JSON.parse(String(init?.body)))).toEqual([
      { mappingProfileId: "profile-1", parseRunId: "parse-1", parseRunVersion: 7 },
      { mappingProfileId: "profile-1", parseRunId: "parse-1", parseRunVersion: 7 },
      { mappingProfileId: "profile-1", parseRunId: "parse-1", parseRunVersion: 7 },
    ]);
  });

  it("waits through unchanged durable progress while another request owns preparation", async () => {
    const progress = {
      stage: "preparing_products",
      totalProducts: 201,
      completedProducts: 100,
      failedProducts: 0,
      totalBatches: 3,
      completedBatches: 1,
      failedBatches: 0,
      retriedBatches: 0,
      remainingBatches: 2,
    };
    const fetch = vi.fn<typeof globalThis.fetch>()
      .mockResolvedValueOnce(new Response(JSON.stringify({
        state: "processing",
        mappingProfileId: "profile-1",
        parseRunId: "parse-1",
        parseRunVersion: 7,
        progress,
        retryAfterMs: 1,
      }), { status: 202, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify({
        state: "processing",
        mappingProfileId: "profile-1",
        parseRunId: "parse-1",
        parseRunVersion: 7,
        progress,
        retryAfterMs: 1,
      }), { status: 202, headers: { "content-type": "application/json" } }))
      .mockResolvedValueOnce(new Response(JSON.stringify({
        ...proposalPayload(),
        progress: {
          ...progress,
          stage: "ready_for_review",
          completedProducts: 201,
          completedBatches: 3,
          remainingBatches: 0,
        },
      }), { status: 201, headers: { "content-type": "application/json" } }));
    const onProgress = vi.fn();
    const client = createCatalogEnrichmentClient({
      authMode: "cookie",
      deviceBindingProof: async () => "proof-1",
      fetch,
    });

    const result = await client.propose({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
      onProgress,
    });

    expect(result.ok).toBe(true);
    expect(fetch).toHaveBeenCalledTimes(3);
    expect(onProgress.mock.calls.map(([value]) => value.completedProducts)).toEqual([100, 100, 201]);
  });

  it("accepts completed zero-work progress when every staged product already has trusted presentation", async () => {
    const fetch = vi.fn<typeof globalThis.fetch>().mockResolvedValue(new Response(JSON.stringify({
      ...proposalPayload(),
      progress: {
        stage: "ready_for_review",
        totalProducts: 0,
        completedProducts: 0,
        failedProducts: 0,
        totalBatches: 0,
        completedBatches: 0,
        failedBatches: 0,
        retriedBatches: 0,
        remainingBatches: 0,
      },
    }), { status: 201, headers: { "content-type": "application/json" } }));
    const client = createCatalogEnrichmentClient({
      authMode: "cookie",
      deviceBindingProof: async () => "proof-1",
      fetch,
    });

    const result = await client.propose({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      mappingProfileId: "profile-1",
      parseRunId: "parse-1",
      parseRunVersion: 7,
    });

    expect(result.ok).toBe(true);
    if (result.ok) expect(result.data.progress?.totalProducts).toBe(0);
  });
});

function proposalPayload() {
  return {
    proposalId: "proposal-1",
    mappingProfileId: "profile-1",
    parseRunId: "parse-1",
    parseRunVersion: 7,
    taxonomy: [
      { categoryId: "chips-namkeens", displayName: "Chips and Namkeens", parentCategoryId: "snacks-drinks" },
    ],
    products: {
      summary: { ready: 1, attention: 2, excluded: 0 },
      readyExamples: [{
        sourceProductIdentity: "1001",
        sourceName: "COCACOLA PET 750ML",
        displayName: "Coca-Cola Original",
        categoryId: "cold-drinks-juices",
        familyName: "Coca-Cola Original",
        variantLabel: "750 ml",
      }],
      excludedExamples: [],
    },
    names: {
      summary: { ready: 2, attention: 1 },
      examples: [
        { sourceProductIdentity: "1001", sourceName: "COCACOLA PET 750ML", displayName: "Coca-Cola 750 ml", confidence: 0.99, status: "ready", canAcceptProposal: true },
      ],
      attention: [
        { sourceProductIdentity: "1003", sourceName: "LOCAL MIX", displayName: "Local Mix Organic", confidence: 0.99, status: "attention", canAcceptProposal: false, reason: "Adds source meaning." },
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
    families: {
      summary: {
        sourceSkus: 3,
        proposedProducts: 2,
        additionalVariants: 1,
        confidentFamilies: 1,
        attentionFamilies: 1,
      },
      examples: [
        {
          familyRef: "family-coke",
          displayName: "Coca-Cola Original",
          confidence: 0.99,
          status: "ready",
          canAcceptProposal: true,
          members: [
            { sourceProductIdentity: "1001", sourceName: "COCACOLA PET 750ML", variantLabel: "750 ml", packBaseQuantity: 750, canSeparate: true },
          ],
        },
      ],
      attention: [
        {
          familyRef: "family-local",
          displayName: "Local Mix",
          confidence: 0.55,
          status: "attention",
          canAcceptProposal: true,
          members: [
            { sourceProductIdentity: "1003", sourceName: "LOCAL MIX", variantLabel: "1 pc", packBaseQuantity: 1, canSeparate: true },
          ],
          reason: "Needs family review.",
        },
      ],
    },
    references: {
      summary: { matching: 0, conflicts: 1 },
      examples: [],
      conflicts: [{
        sourceProductIdentity: "1002",
        status: "conflict",
        gtin: "3017624010701",
        metadata: { name: "Nutella", brand: "Ferrero", quantity: "350 g" },
        provenance: {
          source: "Open Food Facts",
          sourceRecordId: "3017624010701",
          dataLicense: "ODbL-1.0",
          attribution: "Open Food Facts contributors",
        },
        reason: "The OFF product identity conflicts with the trusted store product evidence.",
      }],
    },
  };
}
