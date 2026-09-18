import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, createCatalogState, type CatalogState, type SourceSkuPreviewBackend } from "./app-test-support.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "GROUP", "MRP", "SELLINGPRICE", "STOCK"];
const TARGETS = ["item_code", "barcode", "display_name", "category", "mrp_paise", "selling_price_paise", "stock_quantity"];
const PARSE_RUN_ID = "parse-run-enrichment-1";
const PARSE_RUN_VERSION = 9;
const OPERATOR_SCOPE = "/api/v1/stores/store-1/outlets/outlet-1/operator";
const CUSTOMER_HEADERS = {
  "x-zapna-store-id": "store-1",
  "x-zapna-outlet-id": "outlet-1",
};
const ROWS = [
  ["1001", "8901234567890", "COCACOLA PET 750ML", "COOLDRINK", "45.00", "42.00", "17"],
  ["1002", "8901234567891", "GOOD DAY 100GM", "BISCUIT", "20.00", "18.00", "5"],
  ["1003", "8901234567892", "LOCAL MIX 1 PC", "LOCAL MIX", "30.00", "28.00", "2"],
  ["1004", "8901234567893", "MYSORE PAK 200GM", "", "90.00", "85.00", "3"],
] as const;

test("golden 19, 20 and 42 propose safe customer names and fixed-taxonomy mappings", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });

    assert.equal(response.statusCode, 201);
    const proposal = response.json();
    assert.deepEqual(proposal.names.summary, { ready: 3, attention: 1 });
    assert.deepEqual(proposal.categories.summary, { ready: 4, attention: 1 });
    assert.equal(proposal.names.examples[0].sourceName, "COCACOLA PET 750ML");
    assert.equal(proposal.names.examples[0].displayName, "Coca-Cola 750 ml");
    assert.equal(proposal.names.examples[0].status, "ready");
    assert.equal(proposal.names.attention[0].sourceProductIdentity, "1003");
    assert.match(proposal.names.attention[0].reason, /adds or changes source meaning/i);

    type SourceMapping = { sourceCategory: string; categoryId: string | null; status: string };
    const sourceMappings = new Map<string, SourceMapping>(
      proposal.categories.sourceCategoryMappings.map((item: SourceMapping) => [item.sourceCategory, item] as const),
    );
    assert.equal(sourceMappings.get("COOLDRINK")?.categoryId, "cold-drinks-juices");
    assert.equal(sourceMappings.get("BISCUIT")?.categoryId, "biscuits-cakes");
    assert.equal(sourceMappings.get("LOCAL MIX")?.categoryId, null);
    assert.equal(sourceMappings.get("LOCAL MIX")?.status, "attention");
    assert.deepEqual(proposal.categories.individualMappings, [
      {
        sourceProductIdentity: "1003",
        sourceName: "LOCAL MIX 1 PC",
        categoryId: "chips-namkeens",
        confidence: 0.91,
        status: "ready",
      },
      {
        sourceProductIdentity: "1004",
        sourceName: "MYSORE PAK 200GM",
        categoryId: "sweet-corner",
        confidence: 0.95,
        status: "ready",
      },
    ]);

    assert.equal(provider.enrichmentInputs.length, 1);
    const input = provider.enrichmentInputs[0]!;
    assert.deepEqual(Object.keys(input).sort(), ["allowedTaxonomy", "products", "sourceCategories"]);
    assert.deepEqual(
      input.products.map((product: Record<string, unknown>) => Object.keys(product).sort()),
      [
        ["productRef", "sourceCategory", "sourceName"],
        ["productRef", "sourceCategory", "sourceName"],
        ["productRef", "sourceCategory", "sourceName"],
        ["productRef", "sourceName"],
      ],
    );
    assert.doesNotMatch(JSON.stringify(input), /ITEMCODE|BARCODE|MRP|SELLINGPRICE|STOCK|890123456789|"1001"|"1002"|"1003"|"1004"/);
    assert.equal(provider.fallbackInputs.length, 1);
    assert.deepEqual(provider.fallbackInputs[0]?.products, [{
      productRef: "p3",
      sourceName: "LOCAL MIX 1 PC",
      sourceCategory: "LOCAL MIX",
    }]);
    assert.deepEqual(Object.keys(provider.fallbackInputs[0] ?? {}).sort(), ["allowedTaxonomy", "products"]);
    const primaryConfig = provider.generationConfigs[0]!;
    assert.equal(primaryConfig.responseMimeType, "application/json");
    assert.equal(primaryConfig.responseSchema?.type, "OBJECT");
    assert.deepEqual(primaryConfig.responseSchema?.required, ["names", "sourceCategories", "individualCategories", "families"]);
    assert.deepEqual(
      primaryConfig.responseSchema?.properties?.names?.items?.properties?.productRef?.enum,
      ["p1", "p2", "p3", "p4"],
    );
    assert.deepEqual(
      primaryConfig.responseSchema?.properties?.sourceCategories?.items?.properties?.sourceCategory?.enum,
      ["BISCUIT", "COOLDRINK", "LOCAL MIX"],
    );
    const fallbackConfig = provider.generationConfigs[1]!;
    assert.deepEqual(fallbackConfig.responseSchema?.required, ["individualCategories"]);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("regression 46 batches 6,000 unknown products into bounded provider work with durable progress", async () => {
  const rows = Array.from({ length: 6_000 }, (_, index) => [
    `SKU-${String(index + 1).padStart(4, "0")}`,
    "",
    `LOCAL PRODUCT ${index + 1} 100GM`,
    `GROUP-${index % 25}`,
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    let response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    let lastCompleted = -1;
    while (response.statusCode === 202) {
      const body = response.json();
      const progress = body.progress;
      assert.equal(progress.totalProducts, 6_000);
      assert.equal(
        progress.stage,
        progress.remainingBatches > 0 ? "preparing_products" : "final_checks",
        response.body,
      );
      if (progress.completedProducts === lastCompleted) {
        assert.ok(body.retryAfterMs > 0, response.body);
        await new Promise((resolve) => setTimeout(resolve, body.retryAfterMs));
      } else {
        assert.ok(progress.completedProducts > lastCompleted, response.body);
        lastCompleted = progress.completedProducts;
      }
      response = await app.inject({
        method: "POST",
        url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
        payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
      });
    }

    assert.equal(response.statusCode, 201, response.body);
    assert.equal(response.json().progress.stage, "ready_for_review");
    assert.equal(response.json().progress.completedProducts, 6_000);
    assert.equal(response.json().progress.completedBatches, 60);
    assert.equal(provider.enrichmentInputs.length, 60);
    assert.ok(provider.enrichmentInputs.every((input) => input.products.length > 0 && input.products.length <= 100));
    assert.ok(provider.maxConcurrent <= 3, `observed ${provider.maxConcurrent} concurrent Gemini requests`);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("catalog preparation keeps advancing on the server after the client stops polling", async () => {
  const rows = Array.from({ length: 301 }, (_, index) => [
    `SERVER-${index + 1}`,
    "",
    `SERVER OWNED PRODUCT ${index + 1} 100GM`,
    "SERVER OWNED GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(first.statusCode, 202, first.body);
    assert.equal(first.json().progress.completedProducts, 300);

    await eventually(async () => {
      const batches = await catalogState.readEnrichmentBatches(
        "store-1",
        "outlet-1",
        mappingProfileId,
        PARSE_RUN_ID,
        PARSE_RUN_VERSION,
      );
      assert.equal(batches.filter((batch) => batch.state === "completed").length, 4);
    });
    assert.equal(provider.enrichmentInputs.length, 4, "the server should finish the untouched batch without another client request");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("graceful API close stops scheduled continuation at the last durable checkpoint", async () => {
  const rows = Array.from({ length: 301 }, (_, index) => [
    `RESTART-${index + 1}`,
    "",
    `RESTART PRODUCT ${index + 1} 100GM`,
    "RESTART GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });
  let closed = false;

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const partial = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(partial.statusCode, 202, partial.body);
    assert.equal(partial.json().progress.completedProducts, 300);
    assert.equal(provider.enrichmentInputs.length, 3);

    await app.close();
    closed = true;
    assert.equal(provider.enrichmentInputs.length, 3, "graceful close must not drain the scheduled unfinished batch");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (!closed) await app.close();
  }
});

test("durable preparation resumes the saved batch plan when canonical GTIN state changes between API processes", async () => {
  const raceGtin = "4006381333931";
  const canonicalRaceGtin = "04006381333931";
  const rows = Array.from({ length: 301 }, (_, index) => [
    `PLAN-${index + 1}`,
    index === 0 ? raceGtin : "",
    `DURABLE PLAN PRODUCT ${index + 1} 100GM`,
    "DURABLE PLAN GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const baseState = createCatalogState();
  let canonicalVerified = false;
  const catalogState: CatalogState = {
    ...baseState,
    async readCanonicalVariants(gtins) {
      const current = new Map(await baseState.readCanonicalVariants(gtins));
      if (canonicalVerified && gtins.includes(canonicalRaceGtin)) {
        current.set(canonicalRaceGtin, {
          canonicalVariantId: "race-canonical-variant",
          gtin: canonicalRaceGtin,
          verificationState: "Verified",
          product: {
            id: "race-canonical-product",
            name: "Durable Plan Product 1",
            images: [],
            categoryId: "grocery-kitchen",
          },
          variant: {
            label: "100 g",
            unitLabel: "100 g",
            packBaseQuantity: 100,
          },
        });
      }
      return current;
    },
  };
  const backend = pagedStagedBackend(rows);
  let firstApp: ReturnType<typeof buildApp> | null = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });
  let secondApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProfileId = await createConfirmedProfile(firstApp);
    const partial = await firstApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(partial.statusCode, 202, partial.body);
    assert.equal(partial.json().progress.completedProducts, 300);
    assert.equal(provider.enrichmentInputs.length, 3);

    await firstApp.close();
    firstApp = null;
    canonicalVerified = true;

    secondApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: backend,
      catalogState,
    });
    const resumed = await secondApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(resumed.statusCode, 201, resumed.body);
    assert.equal(resumed.json().progress.completedProducts, 300);
    assert.equal(provider.enrichmentInputs.length, 4, "completed durable batches must not replay after canonical state changes");
    const persisted = await catalogState.readEnrichmentProposalByCoordinates(
      "store-1",
      "outlet-1",
      mappingProfileId,
      PARSE_RUN_ID,
      PARSE_RUN_VERSION,
    );
    assert.ok(persisted);
    const canonicalFamily = (persisted.proposal as {
      families: readonly {
        canonicalProductId?: string;
        members: readonly { sourceProductIdentity: string }[];
      }[];
    }).families.find((family) =>
      family.members.some((member) => member.sourceProductIdentity === "PLAN-1"));
    assert.ok(canonicalFamily);
    assert.equal(canonicalFamily.canonicalProductId, "race-canonical-product",
      "a newly Verified canonical relationship must win over stale provider grouping after durable resume");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (firstApp) await firstApp.close();
    if (secondApp) await secondApp.close();
  }
});

test("a newly Verified unattempted SKU does not leave phantom preparation progress after resume", async () => {
  const raceGtin = "4006381333931";
  const canonicalRaceGtin = "04006381333931";
  const rows = Array.from({ length: 301 }, (_, index) => [
    `PLAN-LAST-${index + 1}`,
    index === 300 ? raceGtin : "",
    `DURABLE LAST PRODUCT ${index + 1} 100GM`,
    "DURABLE LAST GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const baseState = createCatalogState();
  let canonicalVerified = false;
  const catalogState: CatalogState = {
    ...baseState,
    async readCanonicalVariants(gtins) {
      const current = new Map(await baseState.readCanonicalVariants(gtins));
      if (canonicalVerified && gtins.includes(canonicalRaceGtin)) {
        current.set(canonicalRaceGtin, {
          canonicalVariantId: "race-last-canonical-variant",
          gtin: canonicalRaceGtin,
          verificationState: "Verified",
          product: {
            id: "race-last-canonical-product",
            name: "Durable Last Product 301",
            images: [],
            categoryId: "grocery-kitchen",
          },
          variant: { label: "100 g", unitLabel: "100 g", packBaseQuantity: 100 },
        });
      }
      return current;
    },
  };
  const backend = pagedStagedBackend(rows);
  let firstApp: ReturnType<typeof buildApp> | null = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });
  let secondApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProfileId = await createConfirmedProfile(firstApp);
    const partial = await firstApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(partial.statusCode, 202, partial.body);
    assert.equal(partial.json().progress.completedProducts, 300);
    assert.equal(provider.enrichmentInputs.length, 3);

    await firstApp.close();
    firstApp = null;
    canonicalVerified = true;
    secondApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: backend,
      catalogState,
    });
    const resumed = await secondApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(resumed.statusCode, 201, resumed.body);
    assert.equal(provider.enrichmentInputs.length, 3, "a newly Verified unfinished SKU should not be sent to Gemini");

    const ownerSession = await secondApp.inject({
      method: "GET",
      url: `${OPERATOR_SCOPE}/owner-import-session?parseRunId=${PARSE_RUN_ID}&parseRunVersion=${PARSE_RUN_VERSION}`,
    });
    assert.equal(ownerSession.statusCode, 200, ownerSession.body);
    assert.deepEqual(ownerSession.json().enrichmentProposal.progress, {
      stage: "ready_for_review",
      totalProducts: 300,
      completedProducts: 300,
      failedProducts: 0,
      totalBatches: 3,
      completedBatches: 3,
      failedBatches: 0,
      retriedBatches: 0,
      remainingBatches: 0,
    });
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (firstApp) await firstApp.close();
    if (secondApp) await secondApp.close();
  }
});

test("graceful API close aborts an active server-owned provider call without recording a failed batch", async () => {
  const rows = Array.from({ length: 301 }, (_, index) => [
    `ABORT-${index + 1}`,
    "",
    `ABORT PRODUCT ${index + 1} 100GM`,
    "ABORT GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubShutdownBlockingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
    catalogState,
  });
  let closed = false;

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const partial = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(partial.statusCode, 202, partial.body);
    assert.equal(partial.json().progress.completedProducts, 300);

    await provider.blockingCallStarted;
    const startedAt = Date.now();
    await app.close();
    closed = true;
    assert.ok(Date.now() - startedAt < 1_000, "graceful close should abort the active provider call instead of waiting for it to time out");
    assert.equal(provider.abortedCalls, 1);

    const batches = await catalogState.readEnrichmentBatches(
      "store-1",
      "outlet-1",
      mappingProfileId,
      PARSE_RUN_ID,
      PARSE_RUN_VERSION,
    );
    assert.equal(batches.filter((batch) => batch.state === "completed").length, 3);
    assert.equal(batches.filter((batch) => batch.state === "failed").length, 0, "shutdown cancellation must leave the unfinished batch retryable after restart");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (!closed) await app.close();
  }
});

test("large product evidence shrinks provider batches below the ordinary 100-product target", async () => {
  const rows = Array.from({ length: 120 }, (_, index) => [
    `LONG-${index + 1}`,
    "",
    `LONG PRODUCT ${index + 1} ${"DESCRIPTOR ".repeat(8)}100GM`,
    "LONG GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    let response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    while (response.statusCode === 202) {
      response = await app.inject({
        method: "POST",
        url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
        payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
      });
    }

    assert.equal(response.statusCode, 201, response.body);
    assert.ok(provider.enrichmentInputs.length > 1);
    assert.equal(
      provider.enrichmentInputs.reduce((total, input) => total + input.products.length, 0),
      120,
    );
    assert.ok(
      provider.enrichmentInputs.every((input) => input.products.length < 100),
      `expected payload-aware batches below 100 products, got ${provider.enrichmentInputs.map((input) => input.products.length).join(",")}`,
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("one oversized product stays in attention without sending oversized evidence to the provider", async () => {
  const rows = [[
    "OVERSIZED-1",
    "",
    `OVERSIZED PRODUCT ${"X".repeat(20 * 1024)} 100GM`,
    "OVERSIZED GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const];
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });

    assert.equal(response.statusCode, 201, response.body);
    assert.equal(provider.enrichmentInputs.length, 0, "oversized evidence must never reach the provider");
    assert.equal(response.json().names.summary.ready, 0);
    assert.equal(response.json().names.summary.attention, 1);
    assert.equal(response.json().families.summary.attentionFamilies, 1);
    assert.equal(response.json().progress.totalProducts, 1);
    assert.equal(response.json().progress.completedProducts, 0);
    assert.equal(response.json().progress.remainingBatches, 0);
    const batches = await catalogState.readEnrichmentBatches(
      "store-1",
      "outlet-1",
      mappingProfileId,
      PARSE_RUN_ID,
      PARSE_RUN_VERSION,
    );
    assert.equal(batches.length, 0);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("one oversized product does not block safe products from durable preparation", async () => {
  const rows = [
    ["SAFE-1", "", "SAFE PRODUCT 100GM", "SAFE GROUP", "20.00", "18.00", "5"] as const,
    [
      "OVERSIZED-1",
      "",
      `OVERSIZED PRODUCT ${"X".repeat(20 * 1024)} 100GM`,
      "OVERSIZED GROUP",
      "20.00",
      "18.00",
      "5",
    ] as const,
  ];
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });

    assert.equal(response.statusCode, 201, response.body);
    assert.equal(provider.enrichmentInputs.length, 1);
    assert.deepEqual(
      provider.enrichmentInputs[0]!.products.map((product: { productRef: string }) => product.productRef),
      ["p1"],
      "only the safe product may be sent to the provider",
    );
    assert.equal(response.json().names.summary.ready, 1);
    assert.equal(response.json().names.summary.attention, 1);
    assert.equal(response.json().progress.totalProducts, 2);
    assert.equal(response.json().progress.completedProducts, 1);
    assert.equal(response.json().progress.remainingBatches, 0);

    const oversizedName = response.json().names.attention.find(
      (item: { sourceProductIdentity: string }) => item.sourceProductIdentity === "OVERSIZED-1",
    );
    assert.ok(oversizedName);
    assert.match(oversizedName.reason, /too much presentation text/i);

    const batches = await catalogState.readEnrichmentBatches(
      "store-1",
      "outlet-1",
      mappingProfileId,
      PARSE_RUN_ID,
      PARSE_RUN_VERSION,
    );
    assert.equal(batches.length, 1);
    assert.deepEqual(batches[0]!.expectedProducts, [{ productRef: "p1", sourceProductIdentity: "SAFE-1" }]);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("concurrent API requests claim one enrichment wave instead of duplicating Gemini work", async () => {
  const rows = Array.from({ length: 301 }, (_, index) => [
    `CLAIM-${index + 1}`,
    "",
    `CLAIM PRODUCT ${index + 1} 100GM`,
    "CLAIM GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const options = {
    authorizeMappingProfile: async () => ({ ok: true as const }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
    catalogState,
  };
  const leftApp = buildApp(options);
  const rightApp = buildApp(options);

  try {
    const mappingProfileId = await createConfirmedProfile(leftApp);
    const payload = { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION };
    const [left, right] = await Promise.all([
      leftApp.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`, payload }),
      rightApp.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`, payload }),
    ]);

    assert.deepEqual([left.statusCode, right.statusCode].sort(), [202, 202]);
    assert.equal(provider.enrichmentInputs.length, 3, "one claimed wave must make exactly three provider calls");
    assert.ok(provider.maxConcurrent <= 3, `observed ${provider.maxConcurrent} concurrent Gemini requests`);
    const completed = Math.max(left.json().progress.completedProducts, right.json().progress.completedProducts);
    assert.equal(completed, 300);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await Promise.all([leftApp.close(), rightApp.close()]);
  }
});

test("concurrent batch completion never exposes a sparse durable resume prefix", async () => {
  const rows = Array.from({ length: 301 }, (_, index) => [
    `PREFIX-${index + 1}`,
    "",
    `PREFIX PRODUCT ${index + 1} 100GM`,
    "PREFIX GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const backingState = createCatalogState();
  let releaseFirstSave = () => {};
  let announceFirstSave = () => {};
  const firstSaveStarted = new Promise<void>((resolve) => { announceFirstSave = resolve; });
  const firstSaveRelease = new Promise<void>((resolve) => { releaseFirstSave = resolve; });
  let firstSaveObserved = false;
  const catalogState: CatalogState = {
    ...backingState,
    async saveEnrichmentBatch(record) {
      if (record.batchIndex === 0 && !firstSaveObserved) {
        firstSaveObserved = true;
        announceFirstSave();
        await firstSaveRelease;
      }
      return backingState.saveEnrichmentBatch(record);
    },
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const payload = { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION };
    const firstRequest = app.inject({ method: "POST", url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`, payload });
    await firstSaveStarted;
    await new Promise((resolve) => setTimeout(resolve, 20));

    const visibleWhileFirstSaveBlocked = await backingState.readEnrichmentBatches(
      "store-1",
      "outlet-1",
      mappingProfileId,
      PARSE_RUN_ID,
      PARSE_RUN_VERSION,
    );
    assert.deepEqual(
      visibleWhileFirstSaveBlocked.map((batch) => batch.batchIndex),
      [],
      "later concurrent provider results must not become durable before the lowest pending batch index",
    );

    const concurrentResume = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload,
    });
    assert.equal(concurrentResume.statusCode, 202, concurrentResume.body);
    assert.equal(concurrentResume.json().retryAfterMs, 100);

    releaseFirstSave();
    const first = await firstRequest;
    assert.equal(first.statusCode, 202, first.body);
  } finally {
    releaseFirstSave();
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("regression 47 rejects one invalid batch atomically and retries only unfinished work", async () => {
  const rows = Array.from({ length: 201 }, (_, index) => [
    `SKU-${index + 1}`,
    "",
    `RETRY PRODUCT ${index + 1} 100GM`,
    "RETRY GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  let failSecondBatch = true;
  const callsByFirstRef = new Map<string, number>();
  const provider = stubBoundedBatchGemini((input) => {
    const firstRef = input.products[0]?.productRef as string;
    callsByFirstRef.set(firstRef, (callsByFirstRef.get(firstRef) ?? 0) + 1);
    const payload = validBatchResponse(input);
    if (failSecondBatch && firstRef === "p101") {
      return { ...payload, names: payload.names.slice(1) };
    }
    return payload;
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(first.statusCode, 502, first.body);
    assert.deepEqual(first.json().progress, {
      stage: "preparing_products",
      totalProducts: 201,
      completedProducts: 101,
      failedProducts: 100,
      totalBatches: 3,
      completedBatches: 2,
      failedBatches: 1,
      retriedBatches: 0,
      remainingBatches: 1,
    });
    assert.equal(callsByFirstRef.get("p1"), 1);
    assert.equal(callsByFirstRef.get("p101"), 1);
    assert.equal(callsByFirstRef.get("p201"), 1);

    failSecondBatch = false;
    const retried = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(retried.statusCode, 201, retried.body);
    assert.equal(retried.json().progress.completedProducts, 201);
    assert.equal(retried.json().progress.failedBatches, 0);
    assert.equal(callsByFirstRef.get("p1"), 1, "completed first batch must not rerun");
    assert.equal(callsByFirstRef.get("p101"), 2, "failed batch must be retried exactly once");
    assert.equal(callsByFirstRef.get("p201"), 1, "completed tail batch must not rerun");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("persistently failed batches do not block never-attempted catalog preparation", async () => {
  const rows = Array.from({ length: 601 }, (_, index) => [
    `ADVANCE-${index + 1}`,
    "",
    `ADVANCE PRODUCT ${index + 1} 100GM`,
    "ADVANCE GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const callsByFirstRef = new Map<string, number>();
  const persistentlyFailed = new Set(["p1", "p101", "p201"]);
  const provider = stubBoundedBatchGemini((input) => {
    const firstRef = String(input.products[0]?.productRef);
    callsByFirstRef.set(firstRef, (callsByFirstRef.get(firstRef) ?? 0) + 1);
    const payload = validBatchResponse(input);
    if (persistentlyFailed.has(firstRef)) {
      return { ...payload, names: payload.names.slice(1) };
    }
    return payload;
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const payload = { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION };

    const first = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload,
    });
    assert.equal(first.statusCode, 502, first.body);
    assert.equal(first.json().progress.failedBatches, 3);

    await eventually(async () => {
      const batches = await catalogState.readEnrichmentBatches(
        "store-1",
        "outlet-1",
        mappingProfileId,
        PARSE_RUN_ID,
        PARSE_RUN_VERSION,
      );
      assert.equal(batches.filter((batch) => batch.state === "completed").length, 4);
      assert.equal(batches.filter((batch) => batch.state === "failed").length, 3);
    });
    assert.equal(callsByFirstRef.get("p1"), 1, "failed batch 1 must yield to never-attempted work");
    assert.equal(callsByFirstRef.get("p101"), 1, "failed batch 2 must yield to never-attempted work");
    assert.equal(callsByFirstRef.get("p201"), 1, "failed batch 3 must yield to never-attempted work");
    assert.equal(callsByFirstRef.get("p301"), 1);
    assert.equal(callsByFirstRef.get("p401"), 1);
    assert.equal(callsByFirstRef.get("p501"), 1);
    assert.equal(callsByFirstRef.get("p601"), 1);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("provider categories outside the fixed taxonomy reject the whole batch before durable completion", async () => {
  const rows = [["BAD-TAXONOMY", "", "BAD TAXONOMY PRODUCT 100GM", "BAD GROUP", "20.00", "18.00", "5"]] as const;
  let validTaxonomy = false;
  const provider = stubBoundedBatchGemini((input) => {
    const payload = validBatchResponse(input);
    return {
      ...payload,
      sourceCategories: payload.sourceCategories.map((category: Record<string, unknown>) => ({
        ...category,
        categoryId: validTaxonomy ? "grocery-kitchen" : "invented-category",
      })),
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(first.statusCode, 502, first.body);
    assert.equal(first.json().code, "catalog.enrichment_provider_invalid_response");
    assert.deepEqual(first.json().progress, {
      stage: "preparing_products",
      totalProducts: 1,
      completedProducts: 0,
      failedProducts: 1,
      totalBatches: 1,
      completedBatches: 0,
      failedBatches: 1,
      retriedBatches: 0,
      remainingBatches: 1,
    });

    validTaxonomy = true;
    const retry = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(retry.statusCode, 201, retry.body);
    assert.equal(retry.json().progress.completedProducts, 1);
    assert.equal(provider.enrichmentInputs.length, 2, "only the failed batch should retry");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("batch boundaries do not become Product-family boundaries", async () => {
  const rows = Array.from({ length: 101 }, (_, index) => [
    `SKU-${index + 1}`,
    "",
    index === 0 ? "COLA ORIGINAL 500ML" : index === 100 ? "COLA ORIGINAL 1L" : `UNIQUE PRODUCT ${index + 1} 100GM`,
    "DRINKS",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini((input) => {
    const payload = validBatchResponse(input);
    return {
      ...payload,
      families: input.products.map((product: { productRef: string; sourceName: string }) => {
        const cola = product.sourceName.startsWith("COLA ORIGINAL");
        return {
          displayName: cola ? "Cola Original" : product.sourceName,
          confidence: 0.99,
          members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
        };
      }),
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.equal(provider.enrichmentInputs.length, 2);
    const colaFamily = [...proposed.json().families.examples, ...proposed.json().families.attention]
      .find((family: { displayName: string }) => family.displayName === "Cola Original");
    assert.ok(colaFamily);
    assert.equal(colaFamily.members.length, 2);
    assert.deepEqual(
      colaFamily.members.map((member: { sourceProductIdentity: string }) => member.sourceProductIdentity).sort(),
      ["SKU-1", "SKU-101"],
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("GM pack aliases reconcile the same Product family across provider batches", async () => {
  const rows = Array.from({ length: 101 }, (_, index) => [
    `GM-${index + 1}`,
    "",
    index === 0 ? "GOOD DAY 100GM" : index === 100 ? "GOOD DAY 200GM" : `UNIQUE GM PRODUCT ${index + 1} 100GM`,
    "BISCUIT",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini((input) => {
    const payload = validBatchResponse(input);
    return {
      ...payload,
      families: input.products.map((product: { productRef: string; sourceName: string }) => ({
        displayName: product.sourceName.startsWith("GOOD DAY") ? "Good Day" : product.sourceName,
        confidence: 0.99,
        members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
      })),
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.equal(provider.enrichmentInputs.length, 2);
    assert.equal(proposed.json().families.summary.proposedProducts, 100);
    assert.equal(proposed.json().families.summary.additionalVariants, 1);
    const goodDay = proposed.json().families.examples
      .find((family: { displayName: string }) => family.displayName === "Good Day");
    assert.ok(goodDay);
    assert.deepEqual(
      goodDay.members.map((member: { sourceProductIdentity: string }) => member.sourceProductIdentity).sort(),
      ["GM-1", "GM-101"],
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("long identity tokens stay out of typo reconciliation even below the legacy key-length limit", async () => {
  const longIdentity = `${"A".repeat(250)}B${"A".repeat(260)}`;
  const oneCharacterShorterIdentity = `${"A".repeat(510)}`;
  const rows = [
    ["LONG-1", "", `${longIdentity} 100G`, "LONG GROUP", "20.00", "18.00", "5"],
    ["LONG-2", "", `${oneCharacterShorterIdentity} 200G`, "LONG GROUP", "20.00", "18.00", "5"],
  ] as const;
  const provider = stubBoundedBatchGemini((input) => {
    const payload = validBatchResponse(input);
    return {
      ...payload,
      names: input.products.map((product: { productRef: string }) => ({
        productRef: product.productRef,
        displayName: product.productRef === "p1" ? "Long Identity One 100 g" : "Long Identity Two 200 g",
        confidence: 0.99,
      })),
      families: input.products.map((product: { productRef: string; sourceName: string }) => ({
        displayName: product.productRef === "p1" ? "Long Identity One" : "Long Identity Two",
        confidence: 0.99,
        members: [{ productRef: product.productRef, variantLabel: product.sourceName.endsWith("100G") ? "100 g" : "200 g" }],
      })),
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.equal(provider.enrichmentInputs.length, 1, "the long products still fit inside one bounded provider batch");
    assert.equal(proposed.json().families.summary.confidentFamilies, 0, "suppressed typo matching must not leave long singleton families Ready");
    assert.equal(proposed.json().families.summary.attentionFamilies, 2);
    assert.equal(proposed.json().families.attention.length, 2);
    const families = proposed.json().families.attention;
    assert.equal(families.length, 2, "long tokens must not receive unbounded one-character typo indexing");
    assert.deepEqual(
      families.map((family: { members: readonly { sourceProductIdentity: string }[] }) =>
        family.members.map((member) => member.sourceProductIdentity)),
      [["LONG-1"], ["LONG-2"]],
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("near-provider-limit identities with few typo variants stay out of typo reconciliation", async () => {
  const longStableToken = "7".repeat(14_000);
  const rows = [
    ["LONG-LOW-VARIANT-1", "", `${longStableToken} PRODUCTX 100G`, "LONG GROUP", "20.00", "18.00", "5"],
    ["LONG-LOW-VARIANT-2", "", `${longStableToken} PRODUTX 200G`, "LONG GROUP", "20.00", "18.00", "5"],
  ] as const;
  const provider = stubBoundedBatchGemini((input) => {
    const payload = validBatchResponse(input);
    return {
      ...payload,
      names: input.products.map((product: { productRef: string }) => ({
        productRef: product.productRef,
        displayName: product.productRef === "p1" ? "Long Low Variant One 100 g" : "Long Low Variant Two 200 g",
        confidence: 0.99,
      })),
      families: input.products.map((product: { productRef: string; sourceName: string }) => ({
        displayName: product.productRef === "p1" ? "Long Low Variant One" : "Long Low Variant Two",
        confidence: 0.99,
        members: [{ productRef: product.productRef, variantLabel: product.sourceName.endsWith("100G") ? "100 g" : "200 g" }],
      })),
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.equal(provider.enrichmentInputs.length, 2, "near-limit products should remain one bounded provider input each");
    assert.equal(proposed.json().families.summary.confidentFamilies, 0, "suppressed typo matching must not leave near-limit singleton families Ready");
    assert.equal(proposed.json().families.summary.attentionFamilies, 2);
    assert.equal(proposed.json().families.attention.length, 2);
    const families = proposed.json().families.attention;
    assert.equal(families.length, 2, "near-limit identities must not duplicate full-length typo lookup keys");
    assert.deepEqual(
      families.map((family: { members: readonly { sourceProductIdentity: string }[] }) =>
        family.members.map((member) => member.sourceProductIdentity)),
      [["LONG-LOW-VARIANT-1"], ["LONG-LOW-VARIANT-2"]],
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("cross-batch family reconciliation does not chain non-transitive spelling cleanup", async () => {
  const rows = Array.from({ length: 102 }, (_, index) => [
    `CHAIN-${index + 1}`,
    "",
    index === 0
      ? "BRAND PRODUCT 100G"
      : index === 100
        ? "BRAND PROODUCT 200G"
        : index === 101
          ? "BRAND PROOODUCT 300G"
          : `UNIQUE CHAIN FILLER ${index + 1} 100GM`,
    "CHAIN GROUP",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubBoundedBatchGemini((input) => {
    const payload = validBatchResponse(input);
    const chained = input.products.filter((product: { sourceName: string }) =>
      product.sourceName.startsWith("BRAND PRO"));
    const chainedRefs = new Set(chained.map((product: { productRef: string }) => product.productRef));
    return {
      ...payload,
      families: [
        ...payload.families.filter((family: { members: readonly { productRef: string }[] }) =>
          !family.members.some((member) => chainedRefs.has(member.productRef))),
        ...(chained.length > 0 ? [{
          displayName: "Brand Product",
          confidence: 0.99,
          members: chained.map((product: { productRef: string; sourceName: string }) => ({
            productRef: product.productRef,
            variantLabel: product.sourceName,
          })),
        }] : []),
      ],
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: pagedStagedBackend(rows),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.equal(provider.enrichmentInputs.length, 2);

    const persisted = await catalogState.readEnrichmentProposalByCoordinates(
      "store-1",
      "outlet-1",
      mappingProfileId,
      PARSE_RUN_ID,
      PARSE_RUN_VERSION,
    );
    assert.ok(persisted);
    const families = (persisted.proposal as { families: readonly { members: readonly { sourceProductIdentity: string }[] }[] }).families;
    const chainFamilies = families.filter((family: { members: readonly { sourceProductIdentity: string }[] }) =>
      family.members.some((member) => member.sourceProductIdentity === "CHAIN-1" || member.sourceProductIdentity === "CHAIN-101" || member.sourceProductIdentity === "CHAIN-102"));
    assert.equal(chainFamilies.length, 2, "A~B and B~C must not imply A~C across provider batches");
    assert.ok(chainFamilies.some((family: { members: readonly { sourceProductIdentity: string }[] }) =>
      family.members.length === 1 && family.members[0]!.sourceProductIdentity === "CHAIN-1"));
    assert.ok(chainFamilies.some((family: { members: readonly { sourceProductIdentity: string }[] }) =>
      family.members.map((member) => member.sourceProductIdentity).sort().join(",") === "CHAIN-101,CHAIN-102"));
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("bulk acceptance publishes only reviewed presentation metadata while source commerce stays authoritative", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposalResponse = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposalResponse.statusCode, 201);
    assert.deepEqual(proposalResponse.json().products.summary, { ready: 3, attention: 1, excluded: 0 });
    assert.equal(proposalResponse.json().products.readyExamples.length, 3);
    assert.equal(proposalResponse.json().products.excludedExamples.length, 0);

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalResponse.json().proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201);
    assert.deepEqual(accepted.json().accepted, { names: 3, categories: 4, families: 4, publishableProducts: 3 });
    assert.deepEqual(accepted.json().attention, { names: 1, categories: 1, families: 0 });

    const publication = await applyReviewedPublication(app, {
      mappingProfileId,
      parseRunId: PARSE_RUN_ID,
      parseRunVersion: PARSE_RUN_VERSION,
      enrichmentReviewId: accepted.json().enrichmentReviewId,
    });
    assert.equal(publication.statusCode, 201);
    assert.deepEqual(publication.json().summary, { total: 4, published: 3, unpublished: 1 });

    const ownerSession = await app.inject({
      method: "GET",
      url: `${OPERATOR_SCOPE}/owner-import-session?parseRunId=${PARSE_RUN_ID}&parseRunVersion=${PARSE_RUN_VERSION}`,
    });
    assert.equal(ownerSession.statusCode, 200, ownerSession.body);
    assert.match(ownerSession.json().currentPublication.importId, /^[0-9a-f]{64}$/);

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    const products = browse.json().data.products;
    assert.equal(products.length, 3);

    const cola = products.find((product: { name: string }) => product.name === "Coca-Cola 750 ml");
    assert.ok(cola);
    assert.equal(cola.categoryId, "snacks-drinks");
    assert.equal(cola.subcategoryId, "cold-drinks-juices");
    assert.equal(cola.variants[0].price, 4200);
    assert.equal(cola.variants[0].mrp, 4500);
    assert.equal(cola.variants[0].inStock, true);

    const biscuit = products.find((product: { name: string }) => product.name === "Good Day 100GM");
    assert.ok(biscuit);
    assert.equal(biscuit.subcategoryId, "biscuits-cakes");
    assert.equal(biscuit.variants[0].price, 1800);

    const sweet = products.find((product: { name: string }) => product.name === "Mysore Pak 200GM");
    assert.ok(sweet);
    assert.equal(sweet.subcategoryId, "sweet-corner");
    assert.equal(sweet.variants[0].price, 8500);

    const customerJson = JSON.stringify(products);
    assert.doesNotMatch(customerJson, /LOCAL MIX|COOLDRINK|BISCUIT|1001|1002|1004|890123456789/);
    assert.doesNotMatch(customerJson, /Organic Premium/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("accepting Ready again after resolving an exception persists the newer proposal revision", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201);
    const proposalId = proposed.json().proposalId as string;

    const firstAcceptance = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(firstAcceptance.statusCode, 201);
    assert.equal(firstAcceptance.json().accepted.publishableProducts, 3);
    const firstReviewId = firstAcceptance.json().enrichmentReviewId as string;

    const reviewedCategory = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/review-attention`,
      payload: { kind: "source_category", sourceCategory: "LOCAL MIX", categoryId: "chips-namkeens" },
    });
    assert.equal(reviewedCategory.statusCode, 200);
    const reviewedName = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/review-attention`,
      payload: { kind: "name", sourceProductIdentity: "1003", decision: "keep_source" },
    });
    assert.equal(reviewedName.statusCode, 200);

    const resumedBeforeReaccept = await app.inject({
      method: "GET",
      url: `${OPERATOR_SCOPE}/owner-import-session?parseRunId=${PARSE_RUN_ID}&parseRunVersion=${PARSE_RUN_VERSION}`,
    });
    assert.equal(resumedBeforeReaccept.statusCode, 200, resumedBeforeReaccept.body);
    assert.equal(resumedBeforeReaccept.json().enrichmentProposal.proposalId, proposalId);
    assert.equal(resumedBeforeReaccept.json().enrichmentReview, null, "a review from an older proposal revision must not resume as current authority");

    const stalePublication = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: PARSE_RUN_VERSION,
        enrichmentReviewId: firstReviewId,
      },
    });
    assert.equal(stalePublication.statusCode, 404, stalePublication.body);
    assert.equal(stalePublication.json().code, "catalog.enrichment_review_not_found");

    const secondAcceptance = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(secondAcceptance.statusCode, 201, secondAcceptance.body);
    assert.equal(secondAcceptance.json().accepted.publishableProducts, 4);
    assert.notEqual(secondAcceptance.json().enrichmentReviewId, firstReviewId);

    const replay = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(replay.statusCode, 200, replay.body);
    assert.equal(replay.json().enrichmentReviewId, secondAcceptance.json().enrichmentReviewId);
    assert.equal(replay.json().accepted.publishableProducts, 4);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("browser-supplied rows and commerce mutations are rejected at the enrichment seams", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const injectedRows = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: {
        mappingProfileId,
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: PARSE_RUN_VERSION,
        rows: [{ itemCode: "attacker", price: 1, stock: 999 }],
      },
    });
    assert.equal(injectedRows.statusCode, 400);
    assert.equal(injectedRows.json().code, "catalog.enrichment_request_invalid");
    assert.equal(provider.enrichmentInputs.length, 0);

    const proposal = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposal.statusCode, 201);

    const mutation = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
      payload: {
        acceptReadyNames: true,
        acceptReadyCategories: true,
        itemCode: "attacker",
        gtin: "attacker",
        price: 1,
        mrp: 1,
        stock: 999,
      },
    });
    assert.equal(mutation.statusCode, 400);
    assert.equal(mutation.json().code, "catalog.enrichment_bulk_request_invalid");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("catalog enrichment rejects strong recurring mapping drift before sending product evidence to Gemini", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend([
      ["1001", "8901234567890", "Cola A", "COOLDRINK", "45.00", "42.00", "plenty"],
      ["1002", "8901234567891", "Cola B", "COOLDRINK", "45.00", "42.00", "none"],
      ["1003", "8901234567892", "Cola C", "COOLDRINK", "45.00", "42.00", "unknown"],
      ["1004", "8901234567893", "Cola D", "COOLDRINK", "45.00", "42.00", "few"],
    ]),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    assert.equal(provider.enrichmentInputs.length, 0);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });

    assert.equal(response.statusCode, 409);
    assert.equal(response.json().code, "mapping.profile_drift_requires_review");
    assert.equal(response.json().mappingReviewRequired, true);
    assert.equal(provider.enrichmentInputs.length, 0);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("catalog enrichment rejects a changed header row before sending product evidence to Gemini", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend([
      ["1001", "8901234567890", "Cola A", "COOLDRINK", "45.00", "42.00", "5"],
    ], { firstDataRowNumber: 6 }),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    assert.equal(provider.enrichmentInputs.length, 0);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });

    assert.equal(response.statusCode, 409);
    assert.equal(response.json().code, "mapping.profile_drift_requires_review");
    assert.equal(response.json().mappingReviewRequired, true);
    assert.equal(provider.enrichmentInputs.length, 0);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("recurring enrichment sends only genuinely new store products to Gemini", async () => {
  const providerInputs: Record<string, any>[] = [];
  const provider = stubGeminiWithResponder((input) => {
    providerInputs.push(structuredClone(input));
    return {
      names: input.products.map((product: { productRef: string; sourceName: string }) => ({
        productRef: product.productRef,
        displayName: product.sourceName,
        confidence: 0.99,
      })),
      sourceCategories: [{ sourceCategory: "NEW", categoryId: "cold-drinks-juices", confidence: 0.99 }],
      individualCategories: [],
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;

  const baseState = createCatalogState();
  const catalogState: CatalogState = {
    ...baseState,
    async readScope(storeId, outletId) {
      if (storeId !== "store-1" || outletId !== "outlet-1") return null;
      return {
        publicationKey: "existing-publication",
        products: [{
          id: "known-product",
          name: "Known Local Product",
          images: [],
          categoryId: "grocery-kitchen",
          etaMins: 0,
          variants: [{
            id: "known-listing",
            label: "Known Local Product",
            price: 2800,
            mrp: 3000,
            displayPrice: "₹28",
            displayOriginalPrice: "₹30",
            unitLabel: "Known Local Product",
            inStock: true,
            source: {
              sourceProductIdentity: "KNOWN-LOCAL",
              itemCode: "KNOWN-LOCAL",
              barcode: null,
              rawName: "KNOWN LOCAL PRODUCT",
              rawCategory: "LOCAL",
              sellingPricePaise: 2800,
              mrpPaise: 3000,
              stockQuantity: 4,
              onlineStockQuantity: 4,
              available: true,
            },
          }],
        }],
        result: { summary: { total: 1, published: 1, unpublished: 0 }, rows: [] },
      };
    },
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
    sourceSkuPreviewBackend: stagedBackend([
      ["KNOWN-LOCAL", "", "KNOWN LOCAL PRODUCT", "LOCAL", "30.00", "28.00", "4"],
      ["NEW-100", "8901234567890", "NEW COLA 750ML", "NEW", "45.00", "42.00", "6"],
    ]),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });

    assert.equal(response.statusCode, 201, response.body);
    assert.equal(response.json().families.summary.sourceSkus, 1);
    assert.equal(providerInputs.length, 1);
    assert.deepEqual(providerInputs[0]?.products, [{
      productRef: "p2",
      sourceName: "NEW COLA 750ML",
      sourceCategory: "NEW",
    }]);
    assert.doesNotMatch(JSON.stringify(providerInputs[0]), /KNOWN LOCAL PRODUCT|KNOWN-LOCAL/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("attention review fails closed through the same protected operator seam", async () => {
  const authorizationCalls: string[][] = [];
  const app = buildApp({
    authorizeMappingProfile: async ({ requiredCapabilities }) => {
      authorizationCalls.push([...requiredCapabilities]);
      return {
        ok: false,
        statusCode: 401,
        code: "auth.operator_required",
        title: "An authenticated operator session is required.",
      };
    },
  });

  try {
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/proposal-1/review-attention`,
      payload: {
        kind: "name",
        sourceProductIdentity: "1003",
        decision: "keep_source",
      },
    });

    assert.equal(response.statusCode, 401);
    assert.equal(response.json().code, "auth.operator_required");
    assert.deepEqual(authorizationCalls, [["mapping.suggestion.review"]]);
  } finally {
    await app.close();
  }
});

test("operator attention review resolves uncertain names and source categories before publication", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201);
    const proposalId = proposed.json().proposalId as string;

    const reviewedCategory = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/review-attention`,
      payload: {
        kind: "source_category",
        sourceCategory: "LOCAL MIX",
        categoryId: "chips-namkeens",
      },
    });
    assert.equal(reviewedCategory.statusCode, 200);
    const reviewedCategoryBody = reviewedCategory.json();
    assert.deepEqual(reviewedCategoryBody.categories.summary, { ready: 4, attention: 0 });
    assert.equal(
      reviewedCategoryBody.categories.sourceCategoryMappings.find(
        (item: { sourceCategory: string }) => item.sourceCategory === "LOCAL MIX",
      )?.status,
      "ready",
    );
    assert.equal(
      reviewedCategoryBody.categories.individualMappings.some(
        (item: { sourceProductIdentity: string }) => item.sourceProductIdentity === "1003",
      ),
      false,
    );

    const reviewedName = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/review-attention`,
      payload: {
        kind: "name",
        sourceProductIdentity: "1003",
        decision: "keep_source",
      },
    });
    assert.equal(reviewedName.statusCode, 200);
    assert.deepEqual(reviewedName.json().names.summary, { ready: 4, attention: 0 });

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201);
    assert.deepEqual(accepted.json().accepted, { names: 4, categories: 4, families: 4, publishableProducts: 4 });
    assert.deepEqual(accepted.json().attention, { names: 0, categories: 0, families: 0 });

    const publication = await applyReviewedPublication(app, {
      mappingProfileId,
      parseRunId: PARSE_RUN_ID,
      parseRunVersion: PARSE_RUN_VERSION,
      enrichmentReviewId: accepted.json().enrichmentReviewId,
    });
    assert.equal(publication.statusCode, 201);
    assert.deepEqual(publication.json().summary, { total: 4, published: 4, unpublished: 0 });

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    const localMix = browse.json().data.products.find((product: { name: string }) => product.name === "LOCAL MIX 1 PC");
    assert.ok(localMix);
    assert.equal(localMix.subcategoryId, "chips-namkeens");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("concurrent attention reviews do not silently overwrite each other", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const baseState = createCatalogState();
  let synchronizeReviewReads = false;
  let reviewReads = 0;
  let releaseReviews!: () => void;
  const reviewsMayContinue = new Promise<void>((resolve) => { releaseReviews = resolve; });
  const catalogState: CatalogState = {
    ...baseState,
    async readEnrichmentProposal(proposalId) {
      const record = await baseState.readEnrichmentProposal(proposalId);
      if (!synchronizeReviewReads || !record) return record;
      reviewReads += 1;
      if (reviewReads === 2) releaseReviews();
      await reviewsMayContinue;
      return record;
    },
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201);
    const proposalId = proposed.json().proposalId as string;
    synchronizeReviewReads = true;

    const reviews = [
      {
        kind: "source_category",
        sourceCategory: "LOCAL MIX",
        categoryId: "chips-namkeens",
      },
      {
        kind: "name",
        sourceProductIdentity: "1003",
        decision: "keep_source",
      },
    ] as const;
    const responses = await Promise.all(reviews.map((payload) => app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/review-attention`,
      payload,
    })));

    assert.deepEqual(responses.map((response) => response.statusCode).sort(), [200, 200]);
    assert.ok(responses.some((response) => {
      const body = response.json();
      return body.names.summary.ready === 4 && body.categories.summary.ready === 4;
    }), "one completed response must include both independently reviewed decisions");

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201, accepted.body);
    assert.deepEqual(accepted.json().attention, { names: 0, categories: 0, families: 0 });
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("attention review rejects unsupported AI wording instead of turning it into a ready name", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201);

    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/review-attention`,
      payload: {
        kind: "name",
        sourceProductIdentity: "1003",
        decision: "accept_proposal",
      },
    });
    assert.equal(response.statusCode, 409);
    assert.equal(response.json().code, "catalog.enrichment_name_unsupported");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 20 lets an uncertain product category resolve only to the fixed taxonomy", async () => {
  const rows = [
    ["2101", "8901234567801", "MYSTERY SNACK 100GM", "", "20.00", "18.00", "5"],
  ] as const;
  const provider = stubGeminiWithResponder(() => ({
    names: [{ productRef: "p1", displayName: "Mystery Snack 100 g", confidence: 0.99 }],
    sourceCategories: [],
    individualCategories: [{ productRef: "p1", categoryId: null, confidence: 0.45 }],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201);
    assert.deepEqual(proposed.json().categories.summary, { ready: 0, attention: 1 });

    const invalid = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/review-attention`,
      payload: { kind: "category", sourceProductIdentity: "2101", categoryId: "invented-snacks" },
    });
    assert.equal(invalid.statusCode, 400);
    assert.equal(invalid.json().code, "catalog.enrichment_taxonomy_category_invalid");

    const reviewed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/review-attention`,
      payload: { kind: "category", sourceProductIdentity: "2101", categoryId: "chips-namkeens" },
    });
    assert.equal(reviewed.statusCode, 200);
    assert.deepEqual(reviewed.json().categories.summary, { ready: 1, attention: 0 });
    assert.equal(reviewed.json().categories.individualMappings[0].categoryId, "chips-namkeens");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("supported source spelling cleanup remains eligible for bulk name acceptance", async () => {
  const rows = [
    ["2001", "8901234567800", "COLGATE MAXFRSH RED 150GM", "", "120.00", "110.00", "10"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => {
    assert.equal(input.products?.[0]?.sourceName, "COLGATE MAXFRSH RED 150GM");
    return {
      names: [{ productRef: "p1", displayName: "Colgate MaxFresh Red 150 g", confidence: 0.99 }],
      sourceCategories: [],
      individualCategories: [{ productRef: "p1", categoryId: "health-pharma", confidence: 0.99 }],
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(response.statusCode, 201);
    assert.deepEqual(response.json().names.summary, { ready: 1, attention: 0 });
    assert.equal(response.json().names.examples[0].displayName, "Colgate MaxFresh Red 150 g");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("V5-002A documented product-name expansion remains eligible for bulk acceptance", async () => {
  const rows = [
    ["2002", "8901234567801", "MAGGI MASALA 70G", "", "15.00", "14.00", "12"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => {
    assert.equal(input.products?.[0]?.sourceName, "MAGGI MASALA 70G");
    return {
      names: [{ productRef: "p1", displayName: "Maggi Masala Noodles 70 g", confidence: 0.99 }],
      sourceCategories: [],
      individualCategories: [{ productRef: "p1", categoryId: "noodles-pasta-vermicelli", confidence: 0.99 }],
    };
  });
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(response.statusCode, 201);
    assert.deepEqual(response.json().names.summary, { ready: 1, attention: 0 });
    assert.equal(response.json().names.examples[0].displayName, "Maggi Masala Noodles 70 g");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 42 keeps dozens of ordinary names bulk-reviewable while isolating a small ambiguous subset", async () => {
  const rows = Array.from({ length: 32 }, (_, index) => [
    `3${String(index + 1).padStart(3, "0")}`,
    `89012345${String(index + 1).padStart(5, "0")}`,
    index < 10
      ? `MAGGI MASALA PACK ${String(index + 1).padStart(2, "0")} 70G`
      : `GOOD DAY PACK ${String(index + 1).padStart(2, "0")} 100GM`,
    "BISCUIT",
    "20.00",
    "18.00",
    "5",
  ] as const);
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }, index: number) => ({
      productRef: product.productRef,
      displayName: index < 30
        ? product.sourceName.startsWith("MAGGI MASALA")
          ? product.sourceName.replace("MAGGI MASALA", "Maggi Masala Noodles").replace("70G", "70 g")
          : product.sourceName.replace("GOOD DAY", "Good Day").replace("100GM", "100 g")
        : product.sourceName.replace("GOOD DAY", "Good Day Organic").replace("100GM", "100 g"),
      confidence: 0.99,
    })),
    sourceCategories: [{ sourceCategory: "BISCUIT", categoryId: "biscuits-cakes", confidence: 0.99 }],
    individualCategories: [],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(response.statusCode, 201);
    const proposal = response.json();
    assert.deepEqual(proposal.names.summary, { ready: 30, attention: 2 });
    assert.equal(proposal.names.examples.length, 5);
    assert.equal(proposal.names.attention.length, 2);

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposal.proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201);
    assert.deepEqual(accepted.json().accepted, { names: 30, categories: 1, families: 32, publishableProducts: 30 });
    assert.deepEqual(accepted.json().attention, { names: 2, categories: 0, families: 0 });
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 17 bulk-accepts an obvious pack family and publishes distinct sellable variants", async () => {
  const rows = [
    ["COKE-250", "", "COCA-COLA ORIGINAL 250ML", "COOLDRINK", "25.00", "20.00", "8"],
    ["COKE-750", "", "COCA-COLA ORIGINAL 750ML", "COOLDRINK", "50.00", "45.00", "3"],
    ["COKE-1250", "", "COCA-COLA ORIGINAL 1.25L", "COOLDRINK", "80.00", "75.00", "0"],
    ["COKE-ZERO-750", "", "COCA-COLA ZERO 750ML", "COOLDRINK", "55.00", "50.00", "6"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({
      productRef: product.productRef,
      displayName: product.sourceName
        .replace("COCA-COLA", "Coca-Cola")
        .replace("ORIGINAL", "Original")
        .replace("ZERO", "Zero")
        .replace("250ML", "250 ml")
        .replace("750ML", "750 ml")
        .replace("1.25L", "1.25 L"),
      confidence: 0.99,
    })),
    sourceCategories: [{ sourceCategory: "COOLDRINK", categoryId: "cold-drinks-juices", confidence: 0.99 }],
    individualCategories: [],
    families: [
      {
        displayName: "Coca-Cola Original",
        confidence: 0.99,
        members: [
          { productRef: "p1", variantLabel: "250 ml" },
          { productRef: "p2", variantLabel: "750 ml" },
          { productRef: "p3", variantLabel: "1.25 L" },
        ],
      },
      {
        displayName: "Coca-Cola Zero",
        confidence: 0.99,
        members: [{ productRef: "p4", variantLabel: "750 ml" }],
      },
    ],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201);
    assert.deepEqual(proposed.json().families.summary, {
      sourceSkus: 4,
      proposedProducts: 2,
      additionalVariants: 2,
      confidentFamilies: 2,
      attentionFamilies: 0,
    });
    assert.deepEqual(
      proposed.json().families.examples[0].members.map((member: { variantLabel: string }) => member.variantLabel),
      ["250 ml", "750 ml", "1.25 L"],
    );

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201);
    assert.equal(accepted.json().accepted.families, 2);

    const publication = await applyReviewedPublication(app, {
      mappingProfileId,
      parseRunId: PARSE_RUN_ID,
      parseRunVersion: PARSE_RUN_VERSION,
      enrichmentReviewId: accepted.json().enrichmentReviewId,
    });
    assert.equal(publication.statusCode, 201);
    assert.deepEqual(publication.json().summary, { total: 4, published: 4, unpublished: 0 });

    const browse = await app.inject({ method: "GET", url: "/v1/catalog/products", headers: CUSTOMER_HEADERS });
    assert.equal(browse.statusCode, 200);
    const products = browse.json().data.products;
    assert.equal(products.length, 2);
    const original = products.find((product: { name: string }) => product.name === "Coca-Cola Original");
    const zero = products.find((product: { name: string }) => product.name === "Coca-Cola Zero");
    assert.ok(original);
    assert.ok(zero);
    assert.deepEqual(
      original.variants.map((variant: { label: string }) => variant.label),
      ["250 ml", "750 ml", "1.25 L"],
    );
    assert.deepEqual(
      original.variants.map((variant: { price: number; mrp: number; inStock: boolean }) => ({
        price: variant.price,
        mrp: variant.mrp,
        inStock: variant.inStock,
      })),
      [
        { price: 2000, mrp: 2500, inStock: true },
        { price: 4500, mrp: 5000, inStock: true },
        { price: 7500, mrp: 8000, inStock: false },
      ],
    );
    assert.equal(zero.variants.length, 1);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("family customer text stays source-backed even when Gemini invents marketing wording", async () => {
  const rows = [
    ["COKE-250", "", "COCA-COLA ORIGINAL 250ML", "COOLDRINK", "25.00", "20.00", "8"],
    ["COKE-750", "", "COCA-COLA ORIGINAL 750ML", "COOLDRINK", "50.00", "45.00", "3"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({
      productRef: product.productRef,
      displayName: product.sourceName
        .replace("COCA-COLA", "Coca-Cola")
        .replace("ORIGINAL", "Original")
        .replace("250ML", "250 ml")
        .replace("750ML", "750 ml"),
      confidence: 0.99,
    })),
    sourceCategories: [{ sourceCategory: "COOLDRINK", categoryId: "cold-drinks-juices", confidence: 0.99 }],
    individualCategories: [],
    families: [{
      displayName: "Coca-Cola Original Heart Healthy Organic",
      confidence: 0.99,
      members: [
        { productRef: "p1", variantLabel: "Mega Saver 250 ml" },
        { productRef: "p2", variantLabel: "Family Value 750 ml" },
      ],
    }],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.equal(proposed.json().families.examples[0].displayName, "Coca-Cola Original");
    assert.deepEqual(
      proposed.json().families.examples[0].members.map((member: { variantLabel: string }) => member.variantLabel),
      ["250 ml", "750 ml"],
    );
    assert.doesNotMatch(JSON.stringify(proposed.json().families), /heart healthy|organic|mega saver|family value/i);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("same words with incompatible pack dimensions cannot become one Product family", async () => {
  const rows = [
    ["MIX-250G", "", "ACME MIX 250G", "LOCAL", "25.00", "20.00", "8"],
    ["MIX-250ML", "", "ACME MIX 250ML", "LOCAL", "50.00", "45.00", "3"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({
      productRef: product.productRef,
      displayName: product.sourceName,
      confidence: 0.99,
    })),
    sourceCategories: [{ sourceCategory: "LOCAL", categoryId: "grocery-kitchen", confidence: 0.99 }],
    individualCategories: [],
    families: [{
      displayName: "Acme Mix",
      confidence: 0.99,
      members: [
        { productRef: "p1", variantLabel: "250 g" },
        { productRef: "p2", variantLabel: "250 ml" },
      ],
    }],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.equal(proposed.json().families.summary.confidentFamilies, 0);
    assert.equal(proposed.json().families.summary.attentionFamilies, 1);
    assert.equal(proposed.json().families.attention[0].canAcceptProposal, false);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("equal-total multipack configurations remain distinct valid Variants in one Product family", async () => {
  const rows = [
    ["MIX-2X100", "", "ACME MIX 2 X 100G", "LOCAL", "25.00", "20.00", "8"],
    ["MIX-200", "", "ACME MIX 200G", "LOCAL", "50.00", "45.00", "3"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({
      productRef: product.productRef,
      displayName: product.sourceName,
      confidence: 0.99,
    })),
    sourceCategories: [{ sourceCategory: "LOCAL", categoryId: "grocery-kitchen", confidence: 0.99 }],
    individualCategories: [],
    families: [{
      displayName: "Acme Mix",
      confidence: 0.99,
      members: [
        { productRef: "p1", variantLabel: "2 × 100 g" },
        { productRef: "p2", variantLabel: "200 g" },
      ],
    }],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(rows) });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.deepEqual(proposed.json().families.summary, {
      sourceSkus: 2,
      proposedProducts: 1,
      additionalVariants: 1,
      confidentFamilies: 1,
      attentionFamilies: 0,
    });
    assert.deepEqual(
      proposed.json().families.examples[0].members.map((member: { variantLabel: string; packBaseQuantity: number }) => ({
        variantLabel: member.variantLabel,
        packBaseQuantity: member.packBaseQuantity,
      })),
      [
        { variantLabel: "2 × 100 g", packBaseQuantity: 200 },
        { variantLabel: "200 g", packBaseQuantity: 200 },
      ],
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 18 routes materially different flavor families to attention even when AI is confident", async () => {
  const rows = [
    ["CHIPS-SALTED", "", "LAYS CLASSIC SALTED 50G", "CHIPS", "20.00", "18.00", "8"],
    ["CHIPS-MASALA", "", "LAYS INDIA MASALA 50G", "CHIPS", "20.00", "18.00", "9"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({
      productRef: product.productRef,
      displayName: product.sourceName,
      confidence: 0.99,
    })),
    sourceCategories: [{ sourceCategory: "CHIPS", categoryId: "chips-namkeens", confidence: 0.99 }],
    individualCategories: [],
    families: [{
      displayName: "Lay's Chips",
      confidence: 0.99,
      members: [
        { productRef: "p1", variantLabel: "50 g" },
        { productRef: "p2", variantLabel: "50 g" },
      ],
    }],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201);
    assert.deepEqual(proposed.json().families.summary, {
      sourceSkus: 2,
      proposedProducts: 1,
      additionalVariants: 1,
      confidentFamilies: 0,
      attentionFamilies: 1,
    });
    assert.match(proposed.json().families.attention[0].reason, /materially different/i);
    assert.equal(proposed.json().families.attention[0].canAcceptProposal, false);

    const rejectedMerge = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/review-attention`,
      payload: {
        kind: "family",
        familyRef: proposed.json().families.attention[0].familyRef,
        decision: "accept_proposal",
      },
    });
    assert.equal(rejectedMerge.statusCode, 409);
    assert.equal(rejectedMerge.json().code, "catalog.enrichment_family_conflict_requires_separation");

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201);
    assert.equal(accepted.json().accepted.publishableProducts, 0);
    assert.equal(accepted.json().attention.families, 1);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("a plausible substantially-same family can be human-confirmed despite minor source spelling variation", async () => {
  const rows = [
    ["KETCHUP-100", "", "ACME TOMATO KETCHUP 100G", "SAUCES", "30.00", "28.00", "5"],
    ["KETCHUP-200", "", "ACME TOMATO KETCHUPP 200G", "SAUCES", "55.00", "52.00", "3"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({
      productRef: product.productRef,
      displayName: product.sourceName,
      confidence: 0.99,
    })),
    sourceCategories: [{ sourceCategory: "SAUCES", categoryId: "grocery-kitchen", confidence: 0.99 }],
    individualCategories: [],
    families: [{
      displayName: "Acme Tomato Ketchup",
      confidence: 0.55,
      members: [
        { productRef: "p1", variantLabel: "100 g" },
        { productRef: "p2", variantLabel: "200 g" },
      ],
    }],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(rows) });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    const family = proposed.json().families.attention[0];
    assert.ok(family);
    assert.equal(family.canAcceptProposal, true);

    const reviewed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/review-attention`,
      payload: { kind: "family", familyRef: family.familyRef, decision: "accept_proposal" },
    });
    assert.equal(reviewed.statusCode, 200, reviewed.body);
    assert.deepEqual(reviewed.json().families.summary, {
      sourceSkus: 2,
      proposedProducts: 1,
      additionalVariants: 1,
      confidentFamilies: 1,
      attentionFamilies: 0,
    });
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("family exception review can separate one Source SKU while preserving the safe remaining variant family", async () => {
  const rows = [
    ["MIX-1", "", "LOCAL MIX 1 PC", "LOCAL", "30.00", "28.00", "2"],
    ["MIX-2", "", "LOCAL MIX 2 PC", "LOCAL", "55.00", "52.00", "1"],
    ["MIX-3", "", "LOCAL MIX 3 PC", "LOCAL", "75.00", "70.00", "4"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({ productRef: product.productRef, displayName: product.sourceName, confidence: 0.99 })),
    sourceCategories: [{ sourceCategory: "LOCAL", categoryId: "grocery-kitchen", confidence: 0.99 }],
    individualCategories: [],
    families: [{
      displayName: "Local Mix",
      confidence: 0.55,
      members: [
        { productRef: "p1", variantLabel: "1 pc" },
        { productRef: "p2", variantLabel: "2 pc" },
        { productRef: "p3", variantLabel: "3 pc" },
      ],
    }],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(rows) });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    const family = proposed.json().families.attention[0];
    const memberToSeparate = family.members.find((member: { variantLabel: string }) => member.variantLabel === "3 pc");
    assert.ok(memberToSeparate);
    assert.equal(memberToSeparate.canSeparate, true);

    const reviewed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/review-attention`,
      payload: {
        kind: "family_member",
        familyRef: family.familyRef,
        sourceProductIdentity: memberToSeparate.sourceProductIdentity,
        decision: "keep_separate",
      },
    });
    assert.equal(reviewed.statusCode, 200, reviewed.body);
    assert.deepEqual(reviewed.json().families.summary, {
      sourceSkus: 3,
      proposedProducts: 2,
      additionalVariants: 1,
      confidentFamilies: 2,
      attentionFamilies: 0,
    });
    assert.ok(reviewed.json().families.examples.some(
      (candidate: { members: readonly unknown[] }) => candidate.members.length === 2,
    ));
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("representative family examples prioritize actual grouped variants over singleton Products", async () => {
  const rows = [
    ["ONE", "", "ALPHA ONE 1 PC", "LOCAL", "10", "9", "1"],
    ["TWO", "", "BETA TWO 1 PC", "LOCAL", "10", "9", "1"],
    ["THREE", "", "GAMMA THREE 1 PC", "LOCAL", "10", "9", "1"],
    ["FOUR", "", "DELTA FOUR 1 PC", "LOCAL", "10", "9", "1"],
    ["FIVE", "", "EPSILON FIVE 1 PC", "LOCAL", "10", "9", "1"],
    ["COKE-250", "", "COCA-COLA ORIGINAL 250ML", "COOLDRINK", "25", "20", "2"],
    ["COKE-750", "", "COCA-COLA ORIGINAL 750ML", "COOLDRINK", "50", "45", "2"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({ productRef: product.productRef, displayName: product.sourceName, confidence: 0.99 })),
    sourceCategories: [
      { sourceCategory: "LOCAL", categoryId: "grocery-kitchen", confidence: 0.99 },
      { sourceCategory: "COOLDRINK", categoryId: "cold-drinks-juices", confidence: 0.99 },
    ],
    individualCategories: [],
    families: [
      ...input.products.slice(0, 5).map((product: { productRef: string; sourceName: string }) => ({
        displayName: product.sourceName,
        confidence: 0.99,
        members: [{ productRef: product.productRef, variantLabel: "1 pc" }],
      })),
      {
        displayName: "Coca-Cola Original",
        confidence: 0.99,
        members: [{ productRef: "p6", variantLabel: "250 ml" }, { productRef: "p7", variantLabel: "750 ml" }],
      },
    ],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), sourceSkuPreviewBackend: stagedBackend(rows) });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.equal(proposed.json().families.examples[0].displayName, "Coca-Cola Original");
    assert.equal(proposed.json().families.examples[0].members.length, 2);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 43 bulk-groups obvious size and count families while keeping ambiguity in the exception queue", async () => {
  const rows = [
    ["COKE-250", "", "COCA-COLA ORIGINAL 250ML", "COOLDRINK", "25.00", "20.00", "8"],
    ["COKE-750", "", "COCA-COLA ORIGINAL 750ML", "COOLDRINK", "50.00", "45.00", "3"],
    ["SOAP-2", "", "LUX SOAP BAR 2 PC", "SOAP", "80.00", "75.00", "4"],
    ["SOAP-4", "", "LUX SOAP BAR 4 PC", "SOAP", "150.00", "140.00", "2"],
    ["COKE-ZERO", "", "COCA-COLA ZERO 750ML", "COOLDRINK", "55.00", "50.00", "6"],
    ["CHIPS-SALTED", "", "LAYS CLASSIC SALTED 50G", "CHIPS", "20.00", "18.00", "8"],
    ["CHIPS-MASALA", "", "LAYS INDIA MASALA 50G", "CHIPS", "20.00", "18.00", "9"],
    ["LOCAL-1", "", "LOCAL MIX 1 PC", "LOCAL", "30.00", "28.00", "2"],
    ["LOCAL-2", "", "LOCAL MIX 2 PC", "LOCAL", "55.00", "52.00", "1"],
  ] as const;
  const provider = stubGeminiWithResponder((input) => ({
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({
      productRef: product.productRef,
      displayName: product.sourceName,
      confidence: 0.99,
    })),
    sourceCategories: [
      { sourceCategory: "COOLDRINK", categoryId: "cold-drinks-juices", confidence: 0.99 },
      { sourceCategory: "SOAP", categoryId: "bath-body", confidence: 0.99 },
      { sourceCategory: "CHIPS", categoryId: "chips-namkeens", confidence: 0.99 },
      { sourceCategory: "LOCAL", categoryId: "grocery-kitchen", confidence: 0.99 },
    ],
    individualCategories: [],
    families: [
      {
        displayName: "Coca-Cola Original",
        confidence: 0.99,
        members: [
          { productRef: "p1", variantLabel: "250 ml" },
          { productRef: "p2", variantLabel: "750 ml" },
        ],
      },
      {
        displayName: "Lux Soap Bar",
        confidence: 0.99,
        members: [
          { productRef: "p3", variantLabel: "2 pc" },
          { productRef: "p4", variantLabel: "4 pc" },
        ],
      },
      {
        displayName: "Coca-Cola Zero",
        confidence: 0.99,
        members: [{ productRef: "p5", variantLabel: "750 ml" }],
      },
      {
        displayName: "Lay's Classic Salted",
        confidence: 0.99,
        members: [{ productRef: "p6", variantLabel: "50 g" }],
      },
      {
        displayName: "Lay's India Masala",
        confidence: 0.99,
        members: [{ productRef: "p7", variantLabel: "50 g" }],
      },
      {
        displayName: "Local Mix",
        confidence: 0.55,
        members: [
          { productRef: "p8", variantLabel: "1 pc" },
          { productRef: "p9", variantLabel: "2 pc" },
        ],
      },
    ],
  }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposed.statusCode, 201, proposed.body);
    assert.deepEqual(proposed.json().families.summary, {
      sourceSkus: 9,
      proposedProducts: 6,
      additionalVariants: 3,
      confidentFamilies: 5,
      attentionFamilies: 1,
    });
    assert.ok(proposed.json().families.examples.some(
      (family: { displayName: string; members: readonly unknown[] }) =>
        family.displayName === "Coca-Cola Original" && family.members.length === 2,
    ));
    assert.ok(proposed.json().families.examples.some(
      (family: { displayName: string; members: readonly unknown[] }) =>
        family.displayName === "Lux Soap Bar" && family.members.length === 2,
    ));

    const ambiguous = proposed.json().families.attention[0];
    const reviewed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/review-attention`,
      payload: { kind: "family", familyRef: ambiguous.familyRef, decision: "keep_separate" },
    });
    assert.equal(reviewed.statusCode, 200, reviewed.body);
    assert.deepEqual(reviewed.json().families.summary, {
      sourceSkus: 9,
      proposedProducts: 7,
      additionalVariants: 2,
      confidentFamilies: 7,
      attentionFamilies: 0,
    });

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposed.json().proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(accepted.statusCode, 201, accepted.body);
    assert.equal(accepted.json().accepted.publishableProducts, 9);

    const publication = await applyReviewedPublication(app, {
      mappingProfileId,
      parseRunId: PARSE_RUN_ID,
      parseRunVersion: PARSE_RUN_VERSION,
      enrichmentReviewId: accepted.json().enrichmentReviewId,
    });
    assert.equal(publication.statusCode, 201, publication.body);
    assert.deepEqual(publication.json().summary, { total: 9, published: 9, unpublished: 0 });

    const browse = await app.inject({ method: "GET", url: "/v1/catalog/products", headers: CUSTOMER_HEADERS });
    assert.equal(browse.statusCode, 200);
    const products = browse.json().data.products;
    assert.equal(products.length, 7);
    assert.equal(products.find((product: { name: string }) => product.name === "Coca-Cola Original")?.variants.length, 2);
    assert.equal(products.find((product: { name: string }) => product.name === "Lux Soap Bar")?.variants.length, 2);
    assert.ok(products.some((product: { name: string }) => product.name === "Coca-Cola Zero"));
    assert.ok(products.some((product: { name: string }) => product.name === "Lay's Classic Salted"));
    assert.ok(products.some((product: { name: string }) => product.name === "Lay's India Masala"));
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

async function applyReviewedPublication(
  app: ReturnType<typeof buildApp>,
  payload: Readonly<Record<string, unknown>>,
) {
  const preview = await app.inject({
    method: "POST",
    url: `${OPERATOR_SCOPE}/catalog-publication-previews`,
    payload,
  });
  assert.equal(preview.statusCode, 200, preview.body);
  return app.inject({
    method: "POST",
    url: `${OPERATOR_SCOPE}/catalog-publications`,
    payload: { ...payload, previewToken: preview.json().previewToken },
  });
}

function stagedBackend(
  rows: readonly (readonly string[])[] = ROWS,
  options: Readonly<{ firstDataRowNumber?: number }> = {},
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(parseRunId, PARSE_RUN_ID);
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      return {
        ok: true,
        data: {
          parseRunId,
          version: PARSE_RUN_VERSION,
          state: "staged",
          stagedRowCount: rows.length,
          createdAt: "2026-08-30T00:00:00.000Z",
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(parseRunId, PARSE_RUN_ID);
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      return {
        ok: true,
        data: {
          items: rows.map((values, index) => ({
            stagedRowId: `staged-${index + 1}`,
            sourceSheetName: "Stock",
            sourceColumns: HEADERS,
            rowNumber: (options.firstDataRowNumber ?? 2) + index,
            rowHash: `hash-${index + 1}`,
            normalizedValues: Object.fromEntries(
              values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            rawValues: Object.fromEntries(
              values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            issueCodes: [],
          })),
        },
      };
    },
  };
}

function pagedStagedBackend(rows: readonly (readonly string[])[]): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(parseRunId, PARSE_RUN_ID);
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      return {
        ok: true,
        data: {
          parseRunId,
          version: PARSE_RUN_VERSION,
          state: "staged",
          stagedRowCount: rows.length,
          createdAt: "2026-08-30T00:00:00.000Z",
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(parseRunId, PARSE_RUN_ID);
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      assert.equal(pageSize, 100);
      const start = cursor ? Number(cursor) : 0;
      assert.ok(Number.isSafeInteger(start) && start >= 0);
      const page = rows.slice(start, start + pageSize);
      const next = start + page.length;
      return {
        ok: true,
        data: {
          items: page.map((values, offset) => {
            const index = start + offset;
            return {
              stagedRowId: `staged-${index + 1}`,
              sourceSheetName: "Stock",
              sourceColumns: HEADERS,
              rowNumber: index + 2,
              rowHash: `hash-${index + 1}`,
              normalizedValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
              rawValues: Object.fromEntries(values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value])),
              issueCodes: [],
            };
          }),
          ...(next < rows.length ? { nextCursor: String(next) } : {}),
        },
      };
    },
  };
}

function validBatchResponse(input: Record<string, any>) {
  return {
    names: input.products.map((product: { productRef: string; sourceName: string }) => ({
      productRef: product.productRef,
      displayName: product.sourceName,
      confidence: 0.99,
    })),
    sourceCategories: input.sourceCategories.map((sourceCategory: string) => ({
      sourceCategory,
      categoryId: "grocery-kitchen",
      confidence: 0.99,
    })),
    individualCategories: input.products
      .filter((product: { sourceCategory?: string }) => !product.sourceCategory)
      .map((product: { productRef: string }) => ({
        productRef: product.productRef,
        categoryId: "grocery-kitchen",
        confidence: 0.99,
      })),
    families: input.products.map((product: { productRef: string; sourceName: string }) => ({
      displayName: product.sourceName,
      confidence: 0.99,
      members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
    })),
  };
}

async function eventually(assertion: () => void | Promise<void>, timeoutMs = 1_000): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  let failure: unknown;
  while (Date.now() < deadline) {
    try {
      await assertion();
      return;
    } catch (error) {
      failure = error;
      await new Promise((resolve) => setTimeout(resolve, 10));
    }
  }
  throw failure ?? new Error("condition did not become true before timeout");
}

function stubShutdownBlockingGemini(): {
  fetch: typeof globalThis.fetch;
  blockingCallStarted: Promise<void>;
  readonly abortedCalls: number;
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  let enrichmentCalls = 0;
  let abortedCalls = 0;
  let markBlockingCallStarted!: () => void;
  const blockingCallStarted = new Promise<void>((resolve) => {
    markBlockingCallStarted = resolve;
  });

  const fetchImpl = async (_url: string | URL | Request, init?: RequestInit): Promise<Response> => {
    const request = JSON.parse(String(init?.body ?? "{}")) as {
      contents?: readonly { parts?: readonly { text?: string }[] }[];
    };
    const input = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as Record<string, any>;
    if (Array.isArray(input.headers)) {
      return new Response(JSON.stringify({
        candidates: [{ content: { parts: [{ text: JSON.stringify({
          mappings: HEADERS.map((sourceHeader, index) => ({
            sourceHeader,
            targetField: TARGETS[index],
            confidence: 0.99,
            explanation: "The source column matches this confirmed field.",
          })),
          uncertainties: [],
        }) }] } }],
      }), { status: 200, headers: { "content-type": "application/json" } });
    }

    enrichmentCalls += 1;
    if (enrichmentCalls <= 3) {
      return new Response(JSON.stringify({
        candidates: [{ content: { parts: [{ text: JSON.stringify(validBatchResponse(input)) }] } }],
      }), { status: 200, headers: { "content-type": "application/json" } });
    }

    markBlockingCallStarted();
    return new Promise<Response>((resolve, reject) => {
      const signal = init?.signal ?? undefined;
      const timeout = setTimeout(() => {
        signal?.removeEventListener("abort", onAbort);
        resolve(new Response(JSON.stringify({
          candidates: [{ content: { parts: [{ text: JSON.stringify(validBatchResponse(input)) }] } }],
        }), { status: 200, headers: { "content-type": "application/json" } }));
      }, 2_000);
      const onAbort = () => {
        clearTimeout(timeout);
        signal?.removeEventListener("abort", onAbort);
        abortedCalls += 1;
        reject(signal?.reason ?? Object.assign(new Error("aborted"), { name: "AbortError" }));
      };
      if (signal?.aborted) {
        onAbort();
        return;
      }
      signal?.addEventListener("abort", onAbort, { once: true });
    });
  };

  return {
    fetch: fetchImpl as typeof globalThis.fetch,
    blockingCallStarted,
    get abortedCalls() { return abortedCalls; },
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };
}

function stubBoundedBatchGemini(
  responder: (input: Record<string, any>) => Record<string, any> = validBatchResponse,
): {
  fetch: typeof globalThis.fetch;
  enrichmentInputs: Record<string, any>[];
  maxConcurrent: number;
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  const enrichmentInputs: Record<string, any>[] = [];
  let active = 0;
  const state = {
    fetch: async (_url: string | URL | Request, init?: RequestInit) => {
      const request = JSON.parse(String(init?.body ?? "{}")) as {
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      };
      const input = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as Record<string, any>;
      if (Array.isArray(input.headers)) {
        return new Response(JSON.stringify({
          candidates: [{ content: { parts: [{ text: JSON.stringify({
            mappings: HEADERS.map((sourceHeader, index) => ({
              sourceHeader,
              targetField: TARGETS[index],
              confidence: 0.99,
              explanation: "The source column matches this confirmed field.",
            })),
            uncertainties: [],
          }) }] } }],
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
      enrichmentInputs.push(structuredClone(input));
      active += 1;
      state.maxConcurrent = Math.max(state.maxConcurrent, active);
      await new Promise((resolve) => setTimeout(resolve, 1));
      try {
        const payload = responder(input);
        return new Response(JSON.stringify({
          candidates: [{ content: { parts: [{ text: JSON.stringify(payload) }] } }],
        }), { status: 200, headers: { "content-type": "application/json" } });
      } finally {
        active -= 1;
      }
    },
    enrichmentInputs,
    maxConcurrent: 0,
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };
  return state;
}

function stubGeminiWithResponder(
  responder: (input: Record<string, any>) => Record<string, unknown>,
): { fetch: typeof globalThis.fetch; restoreEnvironment(): void } {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";

  return {
    fetch: async (_url, init) => {
      const request = JSON.parse(String(init?.body ?? "{}")) as {
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      };
      const input = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as Record<string, any>;
      const payload = Array.isArray(input.headers)
        ? {
            mappings: HEADERS.map((sourceHeader, index) => ({
              sourceHeader,
              targetField: TARGETS[index],
              confidence: 0.99,
              explanation: "The source column matches this confirmed field.",
            })),
            uncertainties: [],
          }
        : withDefaultSingletonFamilies(responder(input), input);
      return new Response(JSON.stringify({
        candidates: [{ content: { parts: [{ text: JSON.stringify(payload) }] } }],
      }), { status: 200, headers: { "content-type": "application/json" } });
    },
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };
}

function stubGemini(): {
  fetch: typeof globalThis.fetch;
  enrichmentInputs: Record<string, any>[];
  fallbackInputs: Record<string, any>[];
  generationConfigs: Record<string, any>[];
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  const enrichmentInputs: Record<string, any>[] = [];
  const fallbackInputs: Record<string, any>[] = [];
  const generationConfigs: Record<string, any>[] = [];

  return {
    enrichmentInputs,
    fallbackInputs,
    generationConfigs,
    fetch: async (_url, init) => {
      const request = JSON.parse(String(init?.body ?? "{}")) as {
        contents?: readonly { parts?: readonly { text?: string }[] }[];
        generationConfig?: Record<string, any>;
      };
      const input = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as Record<string, any>;
      const isMapping = Array.isArray(input.headers);
      if (!isMapping) generationConfigs.push(structuredClone(request.generationConfig ?? {}));
      const payload = isMapping
        ? {
            mappings: HEADERS.map((sourceHeader, index) => ({
              sourceHeader,
              targetField: TARGETS[index],
              confidence: 0.99,
              explanation: "The source column matches this confirmed field.",
            })),
            uncertainties: [],
          }
        : Array.isArray(input.sourceCategories)
          ? enrichmentResponse(input, enrichmentInputs)
          : fallbackEnrichmentResponse(input, fallbackInputs);
      return new Response(JSON.stringify({
        candidates: [{ content: { parts: [{ text: JSON.stringify(payload) }] } }],
      }), { status: 200, headers: { "content-type": "application/json" } });
    },
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
  };
}

function fallbackEnrichmentResponse(input: Record<string, any>, captures: Record<string, any>[]) {
  captures.push(structuredClone(input));
  assert.deepEqual(input.products, [{
    productRef: "p3",
    sourceName: "LOCAL MIX 1 PC",
    sourceCategory: "LOCAL MIX",
  }]);
  return {
    individualCategories: [
      { productRef: "p3", categoryId: "chips-namkeens", confidence: 0.91 },
    ],
  };
}

function enrichmentResponse(input: Record<string, any>, captures: Record<string, any>[]) {
  captures.push(structuredClone(input));
  assert.deepEqual(input.sourceCategories, ["BISCUIT", "COOLDRINK", "LOCAL MIX"]);
  return withDefaultSingletonFamilies({
    names: [
      { productRef: "p1", displayName: "Coca-Cola 750 ml", confidence: 0.99 },
      { productRef: "p2", displayName: "Good Day 100GM", confidence: 0.99 },
      { productRef: "p3", displayName: "Local Mix Organic Premium 1 pc", confidence: 0.99 },
      { productRef: "p4", displayName: "Mysore Pak 200GM", confidence: 0.99 },
    ],
    sourceCategories: [
      { sourceCategory: "BISCUIT", categoryId: "biscuits-cakes", confidence: 0.99 },
      { sourceCategory: "COOLDRINK", categoryId: "cold-drinks-juices", confidence: 0.99 },
      { sourceCategory: "LOCAL MIX", categoryId: null, confidence: 0.55 },
    ],
    individualCategories: [
      { productRef: "p4", categoryId: "sweet-corner", confidence: 0.95 },
    ],
  }, input);
}

function withDefaultSingletonFamilies(
  payload: Record<string, unknown>,
  input: Record<string, any>,
): Record<string, unknown> {
  if (Array.isArray(payload.families)) return payload;
  const proposedNames = new Map(
    (Array.isArray(payload.names) ? payload.names : []).map((name: any) => [name.productRef, name.displayName] as const),
  );
  return {
    ...payload,
    families: (input.products ?? []).map((product: { productRef: string; sourceName: string }) => ({
      displayName: proposedNames.get(product.productRef) ?? product.sourceName,
      confidence: 0.99,
      members: [{ productRef: product.productRef, variantLabel: proposedNames.get(product.productRef) ?? product.sourceName }],
    })),
  };
}

async function createConfirmedProfile(app: ReturnType<typeof buildApp>): Promise<string> {
  const proposalResponse = await app.inject({
    method: "POST",
    url: `${OPERATOR_SCOPE}/mapping-profile-proposals`,
    payload: {
      aiSampleDisclosureAcknowledged: true,
      sheetName: "Stock",
      headerRowNumber: 1,
      headers: HEADERS,
      rows: [ROWS[0]],
      sourceProductIdentity: "ITEMCODE",
    },
  });
  assert.equal(proposalResponse.statusCode, 201);

  const profileResponse = await app.inject({
    method: "POST",
    url: `${OPERATOR_SCOPE}/mapping-profiles`,
    payload: {
      proposalId: proposalResponse.json().proposalId,
      humanConfirmed: true,
      mappings: HEADERS.map((sourceHeader, index) => ({
        sourceHeader,
        targetField: TARGETS[index],
      })),
    },
  });
  assert.equal(profileResponse.statusCode, 201);
  return profileResponse.json().mappingProfileId as string;
}
