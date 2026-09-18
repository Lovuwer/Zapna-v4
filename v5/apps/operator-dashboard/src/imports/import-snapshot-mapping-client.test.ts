import { describe, expect, it, vi } from "vitest";
import { createImportSnapshotClient, type ImportSnapshot } from "./import-snapshot-client";

const snapshot: ImportSnapshot = {
  snapshotId: "11111111-1111-4111-8111-111111111111",
  version: 2,
  state: "ready_for_mapping",
  scope: { storeId: "store:pilot", outletId: "outlet:pilot" },
  file: {
    name: "stock.csv",
    contentType: "text/csv",
    sizeBytes: 80,
    sha256: `sha256:${"a".repeat(64)}`,
  },
  detection: {
    tables: [{
      sheetName: "CSV",
      suggestedHeaderRowNumber: 1,
      headers: ["Item Code", "Item Name", "MRP", "Rate", "Stock"],
      detectedRowCount: 2,
    }],
    suggestedSheetName: "CSV",
    ambiguous: false,
  },
  selection: {
    sheetName: "CSV",
    headerRowNumber: 1,
    headers: ["Item Code", "Item Name", "MRP", "Rate", "Stock"],
    sourceShapeHash: `sha256:${"b".repeat(64)}`,
    counts: { detected: 2, parseValid: 2, parserError: 0 },
  },
};

const proposal = {
  proposalId: "proposal-1",
  mappingRows: [
    { sourceHeader: "Item Code", examples: ["1001"], valueShape: "integer-like", suggestedField: "item_code", providerSuggestedField: "item_code", explanation: "Item code.", providerExplanation: "Item code.", needsReview: false, canIgnore: true },
    { sourceHeader: "Item Name", examples: ["Milk"], valueShape: "text", suggestedField: "display_name", providerSuggestedField: "display_name", explanation: "Name.", providerExplanation: "Name.", needsReview: false, canIgnore: true },
    { sourceHeader: "MRP", examples: ["30"], valueShape: "integer-like", suggestedField: "mrp_paise", providerSuggestedField: "mrp_paise", explanation: "MRP.", providerExplanation: "MRP.", needsReview: false, canIgnore: true },
    { sourceHeader: "Rate", examples: ["28"], valueShape: "integer-like", suggestedField: null, providerSuggestedField: "selling_price_paise", explanation: "Review.", providerExplanation: "Selling price.", needsReview: true, canIgnore: true },
    { sourceHeader: "Stock", examples: ["4"], valueShape: "integer-like", suggestedField: "stock_quantity", providerSuggestedField: "stock_quantity", explanation: "Stock.", providerExplanation: "Stock.", needsReview: false, canIgnore: true },
  ],
  sourceProductIdentity: {
    sourceHeader: "Item Code",
    recommendedSourceHeader: "Item Code",
    recommendation: "Confirmed: Item Code",
    explanation: "Stable source identity.",
    example: "1001",
  },
};

const profile = {
  mappingProfileId: "profile-1",
  profileVersion: 1,
  confirmationState: "human_confirmed",
  importSnapshot: {
    snapshotId: snapshot.snapshotId,
    version: snapshot.version,
    sourceShapeHash: snapshot.selection!.sourceShapeHash,
  },
  sourceShape: {
    sheetName: "CSV",
    headerRowNumber: 1,
    headers: snapshot.selection!.headers,
  },
  sourceProductIdentity: { sourceHeader: "Item Code", mappedFact: "item_code" },
  mappings: [
    { sourceHeader: "Item Code", targetField: "item_code", ignored: false },
    { sourceHeader: "Item Name", targetField: "display_name", ignored: false },
    { sourceHeader: "MRP", targetField: "mrp_paise", ignored: false },
    { sourceHeader: "Rate", targetField: "selling_price_paise", ignored: false },
    { sourceHeader: "Stock", targetField: "stock_quantity", ignored: false },
  ],
} as const;

const preview = {
  mappingProfileId: "profile-1",
  mappingProfileVersion: 1,
  importSnapshotId: snapshot.snapshotId,
  importSnapshotVersion: snapshot.version,
  sourceShapeHash: snapshot.selection!.sourceShapeHash,
  reconciliation: {
    detected: 2,
    parseValid: 2,
    parserError: 0,
    materialized: 2,
    ready: 2,
    errors: 0,
  },
  summary: { total: 2, ready: 2, errors: 0, warnings: 0 },
  rows: [{
    sourceRowNumber: 2,
    status: "ready",
    sourceFacts: { sourceProductIdentity: "1001", itemCode: "1001", barcode: null, rawName: "Milk", mrp: "30", sellingPrice: "28", stock: "4" },
    normalized: { itemCode: "1001", barcode: null, rawName: "Milk", mrpPaise: 3000, sellingPricePaise: 2800, stockQuantity: 4, onlineStockQuantity: 4 },
    errors: [],
    warnings: [],
  }],
  page: { pageSize: 100 },
};

describe("snapshot-bound Operator mapping client", () => {
  it("sends only server-issued snapshot coordinates and explicit mapping decisions", async () => {
    const requests: Request[] = [];
    const fetch = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const request = new Request(input, init);
      requests.push(request);
      const url = new URL(request.url);
      if (request.method === "GET" && url.pathname.endsWith("/import-snapshot-mapping")) {
        return json({
          importSnapshotId: snapshot.snapshotId,
          importSnapshotVersion: snapshot.version,
          sourceProductIdentityRecommendation: {
            sourceHeader: "Item Code",
            recommendation: "Recommended: Item Code",
            explanation: "Use this stable store identifier to recognize the same sellable product across exports. You can change it before AI review.",
            example: "Example from this export: 1001",
          },
          mappingProposal: null,
          mappingProfile: null,
        });
      }
      if (url.pathname.endsWith("/mapping-profile-proposals")) return json(proposal, 201);
      if (url.pathname.endsWith("/mapping-profiles")) return json(profile, 201);
      if (url.pathname.endsWith("/source-sku-previews")) return json(preview);
      return json({ code: "test.unexpected", title: "Unexpected request." }, 500);
    });
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: fetch as typeof globalThis.fetch,
    });

    const state = await client.readMappingState({ snapshot });
    expect(state.ok).toBe(true);
    expect(state).toEqual({
      ok: true,
      data: {
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        sourceProductIdentityRecommendation: {
          sourceHeader: "Item Code",
          recommendation: "Recommended: Item Code",
          explanation: "Use this stable store identifier to recognize the same sellable product across exports. You can change it before AI review.",
          example: "Example from this export: 1001",
        },
        mappingProposal: null,
        mappingProfile: null,
      },
    });

    const reviewed = await client.proposeMapping({
      snapshot,
      sourceProductIdentity: "Item Code",
      aiSampleDisclosureAcknowledged: true,
    });
    expect(reviewed.ok).toBe(true);

    const decisions = profile.mappings.map(({ sourceHeader, targetField }) => ({ sourceHeader, targetField }));
    const confirmed = await client.confirmMapping({
      snapshot,
      proposalId: proposal.proposalId,
      mappings: decisions,
    });
    expect(confirmed.ok).toBe(true);

    const materialized = await client.materializeSourceSkus({
      snapshot,
      mappingProfileId: profile.mappingProfileId,
    });
    expect(materialized.ok).toBe(true);

    const proposalRequest = requests.find((request) => new URL(request.url).pathname.endsWith("/mapping-profile-proposals"))!;
    expect(new URL(proposalRequest.url).pathname).toBe(
      "/api/v1/stores/store%3Apilot/outlets/outlet%3Apilot/operator/mapping-profile-proposals",
    );
    expect(await proposalRequest.clone().json()).toEqual({
      aiSampleDisclosureAcknowledged: true,
      importSnapshotId: snapshot.snapshotId,
      importSnapshotVersion: snapshot.version,
      sourceProductIdentity: "Item Code",
    });

    for (const request of requests) {
      expect(request.headers.get("authorization")).toBeNull();
      expect(request.headers.get("x-device-binding-proof")).toBeNull();
      expect(request.headers.get("x-zapna-actor-id")).toBeNull();
      expect(request.headers.get("x-zapna-store-id")).toBeNull();
      expect(request.headers.get("x-zapna-outlet-id")).toBeNull();
      const body = request.method === "GET" ? "" : await request.clone().text();
      expect(body).not.toContain("Milk");
      expect(body).not.toContain("1001");
      expect(body).not.toContain('"rows"');
      expect(body).not.toContain('"headers"');
    }
  });

  it("rejects a Mapping Profile or Source SKU response bound to another snapshot", async () => {
    const fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = new URL(String(input));
      if (url.pathname.endsWith("/mapping-profiles")) {
        return json({
          ...profile,
          importSnapshot: { ...profile.importSnapshot, snapshotId: "other-snapshot" },
        }, 201);
      }
      return json({
        ...preview,
        importSnapshotId: "other-snapshot",
      });
    });
    const client = createImportSnapshotClient({
      baseUrl: "https://api.example.test",
      fetch: fetch as typeof globalThis.fetch,
    });

    const confirmed = await client.confirmMapping({
      snapshot,
      proposalId: proposal.proposalId,
      mappings: profile.mappings.map(({ sourceHeader, targetField }) => ({ sourceHeader, targetField })),
    });
    expect(confirmed).toEqual({
      ok: false,
      problem: {
        code: "contract.incompatible",
        title: "The catalog mapping response is not usable.",
        retryable: false,
      },
    });

    const materialized = await client.materializeSourceSkus({
      snapshot,
      mappingProfileId: profile.mappingProfileId,
    });
    expect(materialized.ok).toBe(false);
  });
});

function json(value: unknown, status = 200): Response {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "content-type": "application/json" },
  });
}
