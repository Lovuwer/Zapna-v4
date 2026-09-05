import assert from "node:assert/strict";
import test from "node:test";
import {
  buildApp,
  createPostgresCatalogState,
  type SourceSkuPreviewBackend,
} from "./app.js";

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;
const HEADERS = ["ITEMCODE", "ITEMNAME", "SELLINGPRICE", "STOCK", "NOTES"] as const;
const TARGETS = ["item_code", "display_name", "selling_price_paise", "stock_quantity", null] as const;

test("owner import setup survives API recreation, remains scoped, and reuses a matching Mapping Profile without Gemini", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const token = `${process.pid}-${Date.now()}`;
  const scope = { storeId: `t15-store-${token}`, outletId: `t15-outlet-${token}` };
  const otherScope = { storeId: `t15-other-store-${token}`, outletId: `t15-other-outlet-${token}` };
  const operator = operatorScope(scope);
  const otherOperator = operatorScope(otherScope);
  const backend = stagedBackend(scope, new Map([
    ["parse-first", { version: 1, rows: [["SKU-1", "Cola 750ml", "42", "14", "promo"]] }],
    ["parse-recurring", { version: 2, rows: [["SKU-1", "Cola 750ml", "43", "12", "changed note"]] }],
    ["parse-enrich-concurrent", { version: 3, rows: [["SKU-2", "Orange Soda 1L", "60", "9", ""]] }],
  ]));
  const firstApp = buildTestApp(backend);
  let firstClosed = false;
  let secondApp: ReturnType<typeof buildApp> | null = null;
  let thirdApp: ReturnType<typeof buildApp> | null = null;

  try {
    const proposal = await firstApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-first",
        parseRunVersion: 1,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: HEADERS,
        rows: [["SKU-1", "Cola 750ml", "42", "14", "promo"]],
      },
    });
    assert.equal(proposal.statusCode, 201, proposal.body);
    const proposalId = proposal.json().proposalId as string;
    assert.equal(provider.mappingCalls, 1);

    await firstApp.close();
    firstClosed = true;

    secondApp = buildTestApp(backend);
    const crossScopeConfirmation = await secondApp.inject({
      method: "POST",
      url: `${otherOperator}/mapping-profiles`,
      payload: confirmation(proposalId),
    });
    assert.equal(crossScopeConfirmation.statusCode, 404, crossScopeConfirmation.body);

    const confirmed = await secondApp.inject({
      method: "POST",
      url: `${operator}/mapping-profiles`,
      payload: confirmation(proposalId),
    });
    assert.equal(confirmed.statusCode, 201, confirmed.body);
    const mappingProfileId = confirmed.json().mappingProfileId as string;

    const confirmationRetryApp = buildTestApp(backend);
    try {
      const retriedConfirmation = await confirmationRetryApp.inject({
        method: "POST",
        url: `${operator}/mapping-profiles`,
        payload: confirmation(proposalId),
      });
      assert.equal(retriedConfirmation.statusCode, 200, retriedConfirmation.body);
      assert.equal(retriedConfirmation.json().mappingProfileId, mappingProfileId);
    } finally {
      await confirmationRetryApp.close();
    }

    const resumedMapping = await secondApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-first&parseRunVersion=1`,
    });
    assert.equal(resumedMapping.statusCode, 200, resumedMapping.body);
    assert.equal(resumedMapping.json().mappingProposal.proposalId, proposalId);
    assert.equal(resumedMapping.json().mappingProfile.mappingProfileId, mappingProfileId);
    assert.equal(resumedMapping.json().enrichmentProposal, null);
    assert.equal(resumedMapping.json().enrichmentReview, null);

    const crossScopeResume = await secondApp.inject({
      method: "GET",
      url: `${otherOperator}/owner-import-session?parseRunId=parse-first&parseRunVersion=1`,
    });
    assert.equal(crossScopeResume.statusCode, 404, crossScopeResume.body);

    const recurring = await secondApp.inject({
      method: "POST",
      url: `${operator}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-recurring",
        parseRunVersion: 2,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: [...HEADERS, "BRAND"],
        rows: [["SKU-1", "Cola 750ml", "43", "12", "changed note", ""]],
      },
    });
    assert.equal(recurring.statusCode, 200, recurring.body);
    assert.equal(recurring.json().reusedMappingProfile.mappingProfileId, mappingProfileId);
    assert.equal(provider.mappingCalls, 1, "matching trusted shape must not invoke Gemini again");

    const concurrentMappingA = buildTestApp(backend);
    const concurrentMappingB = buildTestApp(backend);
    try {
      const concurrentPayload = {
        aiSampleDisclosureAcknowledged: true,
        parseRunId: "parse-mapping-concurrent",
        parseRunVersion: 9,
        sheetName: "Alternate",
        headerRowNumber: 1,
        headers: ["ALTID", "ALTNAME"],
        rows: [["ALT-1", "Alternate product"]],
      };
      const [left, right] = await Promise.all([
        concurrentMappingA.inject({ method: "POST", url: `${operator}/mapping-profile-proposals`, payload: concurrentPayload }),
        concurrentMappingB.inject({ method: "POST", url: `${operator}/mapping-profile-proposals`, payload: concurrentPayload }),
      ]);
      assert.deepEqual([left.statusCode, right.statusCode].sort(), [200, 201]);
      assert.equal(left.json().proposalId, right.json().proposalId, "concurrent retries must converge on one durable mapping proposal");
    } finally {
      await Promise.all([concurrentMappingA.close(), concurrentMappingB.close()]);
    }

    const recurringSession = await secondApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-recurring&parseRunVersion=2`,
    });
    assert.equal(recurringSession.statusCode, 200, recurringSession.body);
    assert.equal(recurringSession.json().mappingProposal, null);
    assert.equal(recurringSession.json().mappingProfile.mappingProfileId, mappingProfileId);

    const enrichmentProposal = await secondApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: "parse-recurring", parseRunVersion: 2 },
    });
    assert.equal(enrichmentProposal.statusCode, 201, enrichmentProposal.body);
    const enrichmentProposalId = enrichmentProposal.json().proposalId as string;
    assert.equal(provider.enrichmentCalls, 1);

    const concurrentEnrichmentA = buildTestApp(backend);
    const concurrentEnrichmentB = buildTestApp(backend);
    try {
      const concurrentPayload = { mappingProfileId, parseRunId: "parse-enrich-concurrent", parseRunVersion: 3 };
      const [left, right] = await Promise.all([
        concurrentEnrichmentA.inject({ method: "POST", url: `${operator}/catalog-enrichment-proposals`, payload: concurrentPayload }),
        concurrentEnrichmentB.inject({ method: "POST", url: `${operator}/catalog-enrichment-proposals`, payload: concurrentPayload }),
      ]);
      assert.deepEqual([left.statusCode, right.statusCode].sort(), [200, 201]);
      assert.equal(left.json().proposalId, right.json().proposalId, "concurrent retries must converge on one durable enrichment proposal");
    } finally {
      await Promise.all([concurrentEnrichmentA.close(), concurrentEnrichmentB.close()]);
    }

    const crossScopeEnrichmentAcceptance = await secondApp.inject({
      method: "POST",
      url: `${otherOperator}/catalog-enrichment-proposals/${enrichmentProposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(crossScopeEnrichmentAcceptance.statusCode, 404, crossScopeEnrichmentAcceptance.body);

    await secondApp.close();
    secondApp = null;

    thirdApp = buildTestApp(backend);
    const accepted = await thirdApp.inject({
      method: "POST",
      url: `${operator}/catalog-enrichment-proposals/${enrichmentProposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201, accepted.body);
    const enrichmentReviewId = accepted.json().enrichmentReviewId as string;

    await thirdApp.close();
    thirdApp = buildTestApp(backend);

    const resumedEnrichment = await thirdApp.inject({
      method: "GET",
      url: `${operator}/owner-import-session?parseRunId=parse-recurring&parseRunVersion=2`,
    });
    assert.equal(resumedEnrichment.statusCode, 200, resumedEnrichment.body);
    assert.equal(resumedEnrichment.json().mappingProfile.mappingProfileId, mappingProfileId);
    assert.equal(resumedEnrichment.json().enrichmentProposal.proposalId, enrichmentProposalId);
    assert.equal(resumedEnrichment.json().enrichmentReview.enrichmentReviewId, enrichmentReviewId);

    const crossScopeEnrichmentResume = await thirdApp.inject({
      method: "GET",
      url: `${otherOperator}/owner-import-session?parseRunId=parse-recurring&parseRunVersion=2`,
    });
    assert.equal(crossScopeEnrichmentResume.statusCode, 404, crossScopeEnrichmentResume.body);

    const preview = await thirdApp.inject({
      method: "POST",
      url: `${operator}/catalog-publication-previews`,
      payload: { mappingProfileId, parseRunId: "parse-recurring", parseRunVersion: 2, enrichmentReviewId },
    });
    assert.equal(preview.statusCode, 200, preview.body);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (thirdApp) await thirdApp.close();
    if (secondApp) await secondApp.close();
    if (!firstClosed) await firstApp.close();
  }
});

function buildTestApp(sourceSkuPreviewBackend: SourceSkuPreviewBackend) {
  return buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend,
    catalogState: createPostgresCatalogState(TEST_DATABASE_URL),
  });
}

function confirmation(proposalId: string) {
  return {
    proposalId,
    humanConfirmed: true,
    sourceProductIdentity: "ITEMCODE",
    mappings: HEADERS.map((sourceHeader, index) => ({ sourceHeader, targetField: TARGETS[index] })),
  };
}

function operatorScope(scope: Readonly<{ storeId: string; outletId: string }>): string {
  return `/api/v1/stores/${scope.storeId}/outlets/${scope.outletId}/operator`;
}

function stagedBackend(
  scope: Readonly<{ storeId: string; outletId: string }>,
  snapshots: ReadonlyMap<string, Readonly<{ version: number; rows: readonly (readonly string[])[] }>>,
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(storeId, scope.storeId);
      assert.equal(outletId, scope.outletId);
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return { ok: true, data: {
        parseRunId,
        version: snapshot.version,
        state: "staged",
        stagedRowCount: snapshot.rows.length,
        createdAt: new Date(Date.UTC(2026, 8, 5, 12, snapshot.version, 0)).toISOString(),
      } };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(storeId, scope.storeId);
      assert.equal(outletId, scope.outletId);
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return { ok: true, data: { items: snapshot.rows.map((values, index) => ({
        stagedRowId: `${parseRunId}-${index + 1}`,
        sourceSheetName: "Stock",
        sourceColumns: HEADERS,
        rowNumber: index + 2,
        rowHash: `${parseRunId}-hash-${index + 1}`,
        normalizedValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
        rawValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
        issueCodes: [],
      })) } };
    },
  };
}

function stubGemini(): {
  fetch: typeof globalThis.fetch;
  readonly mappingCalls: number;
  readonly enrichmentCalls: number;
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  let mappingCalls = 0;
  let enrichmentCalls = 0;
  return {
    get mappingCalls() { return mappingCalls; },
    get enrichmentCalls() { return enrichmentCalls; },
    fetch: async (_input, init) => {
      const request = typeof init?.body === "string" ? JSON.parse(init.body) as {
        systemInstruction?: { parts?: readonly { text?: string }[] };
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      } : {};
      const instruction = request.systemInstruction?.parts?.[0]?.text ?? "";
      const userInput = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as {
        headers?: readonly string[];
        products?: readonly { productRef: string; sourceName: string }[];
      };
      if (instruction.includes("supermarket presentation metadata only")) {
        enrichmentCalls += 1;
        const products = userInput.products ?? [];
        return geminiResponse({
          names: products.map((product) => ({ productRef: product.productRef, displayName: product.sourceName, confidence: 0.99 })),
          sourceCategories: [],
          individualCategories: products.map((product) => ({ productRef: product.productRef, categoryId: "cold-drinks-juices", confidence: 0.99 })),
          families: products.map((product) => ({
            displayName: product.sourceName,
            confidence: 0.99,
            members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
          })),
        });
      }
      mappingCalls += 1;
      const targetByHeader = new Map<string, string | null>(HEADERS.map((header, index) => [header, TARGETS[index]]));
      return geminiResponse({
        mappings: (userInput.headers ?? HEADERS).map((sourceHeader) => ({
          sourceHeader,
          targetField: targetByHeader.get(sourceHeader) ?? null,
          confidence: 0.99,
          explanation: "The source column matches this commerce fact.",
        })),
        uncertainties: [],
      });
    },
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY; else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL; else process.env.GEMINI_MODEL = originalModel;
    },
  };
}

function geminiResponse(payload: unknown): Response {
  return new Response(JSON.stringify({ candidates: [{ content: { parts: [{ text: JSON.stringify(payload) }] } }] }), {
    status: 200,
    headers: { "content-type": "application/json" },
  });
}
