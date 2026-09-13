import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { POST as propose } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-enrichment-proposals/route";
import { POST as acceptReady } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-enrichment-proposals/[proposalId]/accept-ready/route";
import { POST as reviewAttention } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-enrichment-proposals/[proposalId]/review-attention/route";

const originalOrigin = process.env.ZAPNA_V5_API_ORIGIN;
const originalFetch = globalThis.fetch;
let paths: string[] = [];

beforeEach(() => {
  process.env.ZAPNA_V5_API_ORIGIN = "https://v5-api.example.test";
  paths = [];
  globalThis.fetch = vi.fn(async (request: Request) => {
    paths.push(new URL(request.url).pathname);
    return Response.json({ code: "auth.operator_required" }, { status: 401 });
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = originalFetch;
  if (originalOrigin === undefined) delete process.env.ZAPNA_V5_API_ORIGIN;
  else process.env.ZAPNA_V5_API_ORIGIN = originalOrigin;
});

describe("deployed catalog enrichment routes", () => {
  it("protects proposal and bulk-acceptance paths through the operator gateway", async () => {
    const proposalResponse = await propose(new Request(
      "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals",
      {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({}),
      },
    ));
    expect(proposalResponse.status).toBe(401);
    expect(await proposalResponse.json()).toMatchObject({ code: "auth.operator_required" });

    const acceptanceResponse = await acceptReady(new Request(
      "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/proposal-1/accept-ready",
      {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({}),
      },
    ));
    expect(acceptanceResponse.status).toBe(401);
    expect(await acceptanceResponse.json()).toMatchObject({ code: "auth.operator_required" });

    const reviewResponse = await reviewAttention(new Request(
      "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/proposal-1/review-attention",
      {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          kind: "name",
          sourceProductIdentity: "1003",
          decision: "keep_source",
        }),
      },
    ));
    expect(reviewResponse.status).toBe(401);
    expect(await reviewResponse.json()).toMatchObject({ code: "auth.operator_required" });
    expect(paths).toEqual([
      "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals",
      "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/proposal-1/accept-ready",
      "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/proposal-1/review-attention",
    ]);
  });
});
