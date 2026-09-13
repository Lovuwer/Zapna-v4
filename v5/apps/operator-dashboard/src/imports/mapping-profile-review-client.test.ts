import { describe, expect, it } from "vitest";
import { createMappingProfileReviewClient } from "./mapping-profile-review-client";

describe("mapping profile review client", () => {
  it("durably saves the bounded detected-table sample before mapping review", async () => {
    let requestedUrl = "";
    let requestedBody: Record<string, unknown> | null = null;
    const sample = {
      sheetName: "Stock",
      headerRowNumber: 1,
      headers: ["ITEMCODE", "ITEMNAME"],
      rows: [["100482", "Coca-Cola 750ml"]],
      sourceProductIdentity: "ITEMCODE",
    } as const;
    const client = createMappingProfileReviewClient({
      authMode: "cookie",
      deviceBindingProof: async () => "binding-proof-123",
      fetch: async (input, init) => {
        requestedUrl = String(input);
        requestedBody = JSON.parse(String(init?.body)) as Record<string, unknown>;
        return new Response(JSON.stringify(sample), { status: 201, headers: { "content-type": "application/json" } });
      },
    });

    const result = await client.saveDraft({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      sample,
      parseRunId: "parse-1",
      parseRunVersion: 2,
    });

    expect(result).toEqual({ ok: true, data: sample });
    expect(requestedUrl).toBe("/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session/mapping-draft");
    expect(requestedBody).toMatchObject({ parseRunId: "parse-1", parseRunVersion: 2, sourceProductIdentity: "ITEMCODE" });
  });

  it("uses the deployed same-origin operator seam with a fresh device-binding proof", async () => {
    let requestedUrl = "";
    let requestedHeaders = new Headers();

    const client = createMappingProfileReviewClient({
      authMode: "cookie",
      deviceBindingProof: async () => "binding-proof-123",
      fetch: async (input, init) => {
        requestedUrl = String(input);
        requestedHeaders = new Headers(init?.headers);
        return new Response(JSON.stringify({
          code: "auth.operator_required",
          title: "An authenticated operator session is required."
        }), {
          status: 401,
          headers: { "content-type": "application/json" }
        });
      }
    });

    const result = await client.propose({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      sample: {
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITEMCODE", "ITEMNAME"],
        rows: [["100482", "Coca-Cola 750ml"]],
        sourceProductIdentity: "ITEMCODE"
      },
      aiSampleDisclosureAcknowledged: true
    });

    expect(result.ok).toBe(false);
    expect(requestedUrl).toBe(
      "/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals"
    );
    expect(requestedHeaders.get("x-device-binding-proof")).toBe("binding-proof-123");
  });

  it("reads durable owner-import setup by staged parse coordinates", async () => {
    let requestedUrl = "";
    let requestedMethod = "";
    const client = createMappingProfileReviewClient({
      authMode: "cookie",
      deviceBindingProof: async () => "binding-proof-123",
      fetch: async (input, init) => {
        requestedUrl = String(input);
        requestedMethod = String(init?.method);
        return new Response(JSON.stringify({
          parseRunId: "parse-7",
          parseRunVersion: 7,
          mappingDraft: null,
          mappingProposal: null,
          mappingProfile: {
            mappingProfileId: "profile-7",
            profileVersion: 1,
            confirmationState: "human_confirmed",
            sourceShape: { sheetName: "Stock", headerRowNumber: 1, headers: ["ITEMCODE", "ITEMNAME"] },
            sourceProductIdentity: { sourceHeader: "ITEMCODE", mappedFact: "item_code" },
            mappings: [
              { sourceHeader: "ITEMCODE", targetField: "item_code", ignored: false },
              { sourceHeader: "ITEMNAME", targetField: "display_name", ignored: false },
            ],
          },
          enrichmentProposal: null,
          enrichmentReview: null,
          currentPublication: { importId: "a".repeat(64) },
        }), { status: 200, headers: { "content-type": "application/json" } });
      },
    });

    const result = await client.resume({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      parseRunId: "parse-7",
      parseRunVersion: 7,
    });

    expect(result).toMatchObject({
      ok: true,
      data: {
        mappingProfile: { mappingProfileId: "profile-7" },
        currentPublication: { importId: "a".repeat(64) },
      },
    });
    expect(requestedMethod).toBe("GET");
    expect(requestedUrl).toBe("/api/v1/stores/store-1/outlets/outlet-1/operator/owner-import-session?parseRunId=parse-7&parseRunVersion=7");
  });
});
