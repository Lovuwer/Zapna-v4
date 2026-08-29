import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, createCatalogState, type SourceSkuPreviewBackend } from "./app.js";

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
    assert.deepEqual(proposal.categories.summary, { ready: 3, attention: 1 });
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
    assert.deepEqual(proposal.categories.individualMappings, [{
      sourceProductIdentity: "1004",
      sourceName: "MYSORE PAK 200GM",
      categoryId: "sweet-corner",
      confidence: 0.95,
      status: "ready",
    }]);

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
  const catalogState = createCatalogState();
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const proposalResponse = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId: PARSE_RUN_ID, parseRunVersion: PARSE_RUN_VERSION },
    });
    assert.equal(proposalResponse.statusCode, 201);

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${proposalResponse.json().proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true },
    });
    assert.equal(accepted.statusCode, 201);
    assert.deepEqual(accepted.json().accepted, { names: 3, categories: 3, publishableProducts: 3 });
    assert.deepEqual(accepted.json().attention, { names: 1, categories: 1 });

    const publication = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: PARSE_RUN_VERSION,
        enrichmentReviewId: accepted.json().enrichmentReviewId,
      },
    });
    assert.equal(publication.statusCode, 201);
    assert.deepEqual(publication.json().summary, { total: 4, published: 3, unpublished: 1 });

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

    const stored = await catalogState.readScope("store-1", "outlet-1");
    assert.ok(stored);
    const storedCola = stored.products.find((product) => product.name === "Coca-Cola 750 ml");
    assert.ok(storedCola?.variants[0]?.source);
    assert.equal(storedCola.variants[0].source.rawName, "COCACOLA PET 750ML");
    assert.equal(storedCola.variants[0].source.rawCategory, "COOLDRINK");
    assert.equal(storedCola.variants[0].source.itemCode, "1001");
    assert.equal(storedCola.variants[0].source.barcode, "8901234567890");
    assert.equal(storedCola.variants[0].source.sellingPricePaise, 4200);
    assert.equal(storedCola.variants[0].source.mrpPaise, 4500);
    assert.equal(storedCola.variants[0].source.stockQuantity, 17);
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

function stagedBackend(): SourceSkuPreviewBackend {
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
          stagedRowCount: ROWS.length,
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
          items: ROWS.map((values, index) => ({
            stagedRowId: `staged-${index + 1}`,
            sourceSheetName: "Stock",
            rowNumber: index + 2,
            rowHash: `hash-${index + 1}`,
            normalizedValues: Object.fromEntries(
              values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            issueCodes: [],
          })),
        },
      };
    },
  };
}

function stubGemini(): {
  fetch: typeof globalThis.fetch;
  enrichmentInputs: Record<string, any>[];
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  const enrichmentInputs: Record<string, any>[] = [];

  return {
    enrichmentInputs,
    fetch: async (_url, init) => {
      const request = JSON.parse(String(init?.body ?? "{}")) as {
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      };
      const input = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as Record<string, any>;
      const isMapping = Array.isArray(input.headers);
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
        : enrichmentResponse(input, enrichmentInputs);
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

function enrichmentResponse(input: Record<string, any>, captures: Record<string, any>[]) {
  captures.push(structuredClone(input));
  assert.deepEqual(input.sourceCategories, ["BISCUIT", "COOLDRINK", "LOCAL MIX"]);
  return {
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
    },
  });
  assert.equal(proposalResponse.statusCode, 201);

  const profileResponse = await app.inject({
    method: "POST",
    url: `${OPERATOR_SCOPE}/mapping-profiles`,
    payload: {
      proposalId: proposalResponse.json().proposalId,
      humanConfirmed: true,
      sourceProductIdentity: "ITEMCODE",
      mappings: HEADERS.map((sourceHeader, index) => ({
        sourceHeader,
        targetField: TARGETS[index],
      })),
    },
  });
  assert.equal(profileResponse.statusCode, 201);
  return profileResponse.json().mappingProfileId as string;
}
