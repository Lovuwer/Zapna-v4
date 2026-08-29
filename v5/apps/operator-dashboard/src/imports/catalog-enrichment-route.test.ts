import { describe, expect, it } from "vitest";
import { POST as propose } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-enrichment-proposals/route";
import { POST as acceptReady } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-enrichment-proposals/[proposalId]/accept-ready/route";
import { POST as reviewAttention } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-enrichment-proposals/[proposalId]/review-attention/route";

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
  });
});
