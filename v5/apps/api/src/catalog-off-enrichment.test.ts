import assert from "node:assert/strict";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import {
  buildApp,
  createCatalogState,
  type SourceSkuPreviewBackend,
} from "./app-test-support.js";
import {
  openOpenFoodFactsReferenceIndex,
  prepareOpenFoodFactsReferenceIndex,
} from "./open-food-facts-reference.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "BRAND", "GROUP", "MRP", "SELLINGPRICE", "STOCK"];
const TARGETS = [
  "item_code",
  "barcode",
  "display_name",
  "brand",
  "category",
  "mrp_paise",
  "selling_price_paise",
  "stock_quantity",
];
const GTIN = "3017624010701";
const SECOND_GTIN = "8901030895487";
const IMAGE_URL = "https://images.openfoodfacts.org/images/products/301/762/401/0701/front_en.123.400.jpg";

test("golden 35 uses a semantically matching local OFF candidate without changing store commerce", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-enrichment-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");
  const originalFetch = globalThis.fetch;
  const provider = stubGemini();
  globalThis.fetch = provider.fetch;
  let reference: ReturnType<typeof openOpenFoodFactsReferenceIndex> | undefined;
  let referenceClosed = false;

  try {
    await writeFile(
      sourcePath,
      await readFile(new URL("./fixtures/open-food-facts-products.csv", import.meta.url)),
    );
    await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });
    reference = openOpenFoodFactsReferenceIndex(indexPath);
    let lookupCount = 0;
    const app = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend([
        ["NUT-1", GTIN, "FERRERO NUTELLA 350 G", "", "CHOCOLATE SPREAD", "400", "380", "6"],
      ]),
      catalogState: createCatalogState(),
      gtinReferenceLookup: {
        lookupByGtin(gtin) {
          lookupCount += 1;
          return reference!.lookupByGtin(gtin);
        },
        close() {
          reference!.close();
          referenceClosed = true;
        },
      },
    });

    try {
      const mappingProfileId = await createConfirmedProfile(app);
      const proposal = await app.inject({
        method: "POST",
        url: "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals",
        payload: { mappingProfileId, parseRunId: "parse-off-match", parseRunVersion: 1 },
      });
      assert.equal(proposal.statusCode, 201, proposal.body);
      assert.equal(lookupCount, 1);
      assert.deepEqual(proposal.json().references.summary, { matching: 1, conflicts: 0 });
      assert.deepEqual(proposal.json().references.examples[0], {
        sourceProductIdentity: "NUT-1",
        status: "matching",
        gtin: "03017624010701",
        metadata: { name: "Nutella", brand: "Ferrero", quantity: "350 g" },
        image: {
          url: IMAGE_URL,
          source: "Open Food Facts",
          license: "CC-BY-SA-3.0",
        },
        provenance: {
          source: "Open Food Facts",
          sourceRecordId: GTIN,
          dataLicense: "ODbL-1.0",
          attribution: "Open Food Facts contributors",
        },
      });
      assert.deepEqual(provider.enrichmentInputs[0]?.products, [{
        productRef: "p1",
        sourceName: "FERRERO NUTELLA 350 G",
        sourceCategory: "CHOCOLATE SPREAD",
        referenceCandidate: {
          source: "Open Food Facts",
          name: "Nutella",
          brand: "Ferrero",
          quantity: "350 g",
        },
      }]);

      const accepted = await app.inject({
        method: "POST",
        url: `/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
        payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      });
      assert.equal(accepted.statusCode, 201, accepted.body);
      assert.equal(accepted.json().accepted.publishableProducts, 1);

      const publication = await publishReviewed(
        app,
        "/api/v1/stores/store-1/outlets/outlet-1/operator",
        {
          mappingProfileId,
          parseRunId: "parse-off-match",
          parseRunVersion: 1,
          enrichmentReviewId: accepted.json().enrichmentReviewId,
        },
      );
      assert.equal(publication.statusCode, 201, publication.body);
      assert.equal(publication.json().rows[0].verificationState, "Verified");

      const browse = await app.inject({
        method: "GET",
        url: "/v1/catalog/products",
        headers: { "x-zapna-store-id": "store-1", "x-zapna-outlet-id": "outlet-1" },
      });
      assert.equal(browse.statusCode, 200, browse.body);
      const product = browse.json().data.products[0];
      assert.equal(product.name, "Nutella");
      assert.equal(product.brand, "Ferrero");
      assert.deepEqual(product.images, [IMAGE_URL]);
      assert.equal(product.variants[0].label, "350 g");
      assert.equal(product.variants[0].price, 38_000);
      assert.equal(product.variants[0].mrp, 40_000);
      assert.equal(product.variants[0].inStock, true);
    } finally {
      await app.close();
    }
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (reference && !referenceClosed) reference.close();
    await rm(directory, { recursive: true, force: true });
  }
});

test("golden 36 surfaces a semantic OFF conflict and falls back to trusted store evidence", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-conflict-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");
  const originalFetch = globalThis.fetch;
  const provider = stubGemini();
  globalThis.fetch = provider.fetch;
  let reference: ReturnType<typeof openOpenFoodFactsReferenceIndex> | undefined;
  let referenceClosed = false;

  try {
    await writeFile(
      sourcePath,
      await readFile(new URL("./fixtures/open-food-facts-products.csv", import.meta.url)),
    );
    await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });
    reference = openOpenFoodFactsReferenceIndex(indexPath);
    const app = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend([
        ["SURF-1", GTIN, "SURF EXCEL LIQUID 1 L", "Surf Excel", "LAUNDRY", "220", "210", "8"],
      ]),
      catalogState: createCatalogState(),
      gtinReferenceLookup: {
        lookupByGtin: (gtin) => reference!.lookupByGtin(gtin),
        close() {
          reference!.close();
          referenceClosed = true;
        },
      },
    });

    try {
      const mappingProfileId = await createConfirmedProfile(app);
      const proposal = await app.inject({
        method: "POST",
        url: "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals",
        payload: { mappingProfileId, parseRunId: "parse-off-conflict", parseRunVersion: 1 },
      });
      assert.equal(proposal.statusCode, 201, proposal.body);
      assert.deepEqual(proposal.json().references.summary, { matching: 0, conflicts: 1 });
      assert.equal(proposal.json().references.conflicts[0].sourceProductIdentity, "SURF-1");
      assert.match(proposal.json().references.conflicts[0].reason, /conflict/i);
      assert.equal(provider.enrichmentInputs.length, 1);
      assert.equal("referenceCandidate" in provider.enrichmentInputs[0]!.products[0]!, false);

      const accepted = await app.inject({
        method: "POST",
        url: `/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
        payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      });
      assert.equal(accepted.statusCode, 201, accepted.body);
      assert.equal(accepted.json().accepted.publishableProducts, 1);

      const publication = await publishReviewed(
        app,
        "/api/v1/stores/store-1/outlets/outlet-1/operator",
        {
          mappingProfileId,
          parseRunId: "parse-off-conflict",
          parseRunVersion: 1,
          enrichmentReviewId: accepted.json().enrichmentReviewId,
        },
      );
      assert.equal(publication.statusCode, 201, publication.body);

      const browse = await app.inject({
        method: "GET",
        url: "/v1/catalog/products",
        headers: { "x-zapna-store-id": "store-1", "x-zapna-outlet-id": "outlet-1" },
      });
      assert.equal(browse.statusCode, 200, browse.body);
      const product = browse.json().data.products[0];
      assert.equal(product.name, "Surf Excel Liquid");
      assert.equal(product.brand, "Surf Excel");
      assert.deepEqual(product.images, []);
      assert.equal(product.variants[0].label, "1 L");
      assert.equal(product.variants[0].price, 21_000);
      assert.equal(product.variants[0].mrp, 22_000);
      assert.equal(product.variants[0].inStock, true);
    } finally {
      await app.close();
    }
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (reference && !referenceClosed) reference.close();
    await rm(directory, { recursive: true, force: true });
  }
});

test("Verified Zapna GTIN identity wins before OFF lookup and a conflicting later store is quarantined", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-verified-precedence-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");
  const originalFetch = globalThis.fetch;
  const provider = stubGemini();
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  let reference: ReturnType<typeof openOpenFoodFactsReferenceIndex> | undefined;
  let referenceClosed = false;

  const firstApp = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend([
      ["SURF-1", GTIN, "SURF EXCEL LIQUID 1 L", "Surf Excel", "LAUNDRY", "220", "210", "8"],
    ]),
    catalogState,
  });

  try {
    const firstProfile = await createConfirmedProfile(firstApp, "store-a", "outlet-a");
    const firstScope = "/api/v1/stores/store-a/outlets/outlet-a/operator";
    const firstProposal = await firstApp.inject({
      method: "POST",
      url: `${firstScope}/catalog-enrichment-proposals`,
      payload: { mappingProfileId: firstProfile, parseRunId: "parse-first", parseRunVersion: 1 },
    });
    assert.equal(firstProposal.statusCode, 201, firstProposal.body);
    const firstAccepted = await firstApp.inject({
      method: "POST",
      url: `${firstScope}/catalog-enrichment-proposals/${firstProposal.json().proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(firstAccepted.statusCode, 201, firstAccepted.body);
    const firstPublication = await publishReviewed(
      firstApp,
      firstScope,
      {
        mappingProfileId: firstProfile,
        parseRunId: "parse-first",
        parseRunVersion: 1,
        enrichmentReviewId: firstAccepted.json().enrichmentReviewId,
      },
    );
    assert.equal(firstPublication.statusCode, 201, firstPublication.body);
    assert.equal(firstPublication.json().rows[0].verificationState, "Verified");

    await writeFile(
      sourcePath,
      await readFile(new URL("./fixtures/open-food-facts-products.csv", import.meta.url)),
    );
    await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });
    reference = openOpenFoodFactsReferenceIndex(indexPath);
    let lookupCount = 0;
    const secondApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend([
        ["NUT-2", GTIN, "NUTELLA 350 G", "Ferrero", "CHOCOLATE SPREAD", "410", "390", "4"],
      ]),
      catalogState,
      gtinReferenceLookup: {
        lookupByGtin(gtin) {
          lookupCount += 1;
          return reference!.lookupByGtin(gtin);
        },
        close() {
          reference!.close();
          referenceClosed = true;
        },
      },
    });

    try {
      const secondProfile = await createConfirmedProfile(secondApp, "store-b", "outlet-b");
      const secondScope = "/api/v1/stores/store-b/outlets/outlet-b/operator";
      const secondProposal = await secondApp.inject({
        method: "POST",
        url: `${secondScope}/catalog-enrichment-proposals`,
        payload: { mappingProfileId: secondProfile, parseRunId: "parse-second", parseRunVersion: 1 },
      });
      assert.equal(secondProposal.statusCode, 201, secondProposal.body);
      assert.equal(lookupCount, 1, "an image-less Verified canonical may consult OFF only for validated image fallback");
      assert.deepEqual(secondProposal.json().references.summary, { matching: 0, conflicts: 1 });

      const secondAccepted = await secondApp.inject({
        method: "POST",
        url: `${secondScope}/catalog-enrichment-proposals/${secondProposal.json().proposalId}/accept-ready`,
        payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      });
      assert.equal(secondAccepted.statusCode, 201, secondAccepted.body);
      const secondPublication = await publishReviewed(
        secondApp,
        secondScope,
        {
          mappingProfileId: secondProfile,
          parseRunId: "parse-second",
          parseRunVersion: 1,
          enrichmentReviewId: secondAccepted.json().enrichmentReviewId,
        },
      );
      assert.equal(secondPublication.statusCode, 201, secondPublication.body);
      assert.equal(secondPublication.json().rows[0].status, "unpublished");
      assert.equal(secondPublication.json().rows[0].verificationState, "Quarantined");
      assert.equal(secondPublication.json().rows[0].errors[0].code, "catalog.gtin_conflict_quarantined");
    } finally {
      await secondApp.close();
    }
  } finally {
    await firstApp.close();
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (reference && !referenceClosed) reference.close();
    await rm(directory, { recursive: true, force: true });
  }
});

test("OFF near-identity evidence cannot turn Colgate Total into MaxFresh", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-near-identity-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");
  const originalFetch = globalThis.fetch;
  const provider = stubGemini();
  globalThis.fetch = provider.fetch;
  let reference: ReturnType<typeof openOpenFoodFactsReferenceIndex> | undefined;
  let referenceClosed = false;

  try {
    await writeFile(sourcePath, [
      "code\turl\tproduct_name\tbrands\tquantity\timage_front_url",
      `${GTIN}\thttps://world.openfoodfacts.org/product/${GTIN}\tColgate MaxFresh Toothpaste\tColgate\t150 g\thttps://images.openfoodfacts.org/colgate-maxfresh.jpg`,
      "",
    ].join("\n"));
    await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });
    reference = openOpenFoodFactsReferenceIndex(indexPath);
    const app = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend([
        ["COL-1", GTIN, "COLGATE TOTAL TOOTHPASTE 150 G", "Colgate", "ORAL CARE", "120", "110", "4"],
      ]),
      catalogState: createCatalogState(),
      gtinReferenceLookup: {
        lookupByGtin: (gtin) => reference!.lookupByGtin(gtin),
        close() {
          reference!.close();
          referenceClosed = true;
        },
      },
    });

    try {
      const mappingProfileId = await createConfirmedProfile(app);
      const proposal = await app.inject({
        method: "POST",
        url: "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals",
        payload: { mappingProfileId, parseRunId: "parse-off-near-identity", parseRunVersion: 1 },
      });
      assert.equal(proposal.statusCode, 201, proposal.body);
      assert.deepEqual(proposal.json().references.summary, { matching: 0, conflicts: 1 });
      assert.equal(proposal.json().references.conflicts[0].sourceProductIdentity, "COL-1");
      assert.equal("referenceCandidate" in provider.enrichmentInputs[0]!.products[0]!, false);

      const accepted = await app.inject({
        method: "POST",
        url: `/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
        payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      });
      assert.equal(accepted.statusCode, 201, accepted.body);
      const publication = await publishReviewed(
        app,
        "/api/v1/stores/store-1/outlets/outlet-1/operator",
        {
          mappingProfileId,
          parseRunId: "parse-off-near-identity",
          parseRunVersion: 1,
          enrichmentReviewId: accepted.json().enrichmentReviewId,
        },
      );
      assert.equal(publication.statusCode, 201, publication.body);

      const browse = await app.inject({
        method: "GET",
        url: "/v1/catalog/products",
        headers: { "x-zapna-store-id": "store-1", "x-zapna-outlet-id": "outlet-1" },
      });
      assert.equal(browse.statusCode, 200, browse.body);
      assert.equal(browse.json().data.products[0].name, "Colgate Total Toothpaste");
      assert.deepEqual(browse.json().data.products[0].images, []);
    } finally {
      await app.close();
    }
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (reference && !referenceClosed) reference.close();
    await rm(directory, { recursive: true, force: true });
  }
});

test("OFF pack evidence must agree with explicit mapped pack size and unit", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-explicit-pack-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");
  const originalFetch = globalThis.fetch;
  const provider = stubGemini();
  globalThis.fetch = provider.fetch;
  let reference: ReturnType<typeof openOpenFoodFactsReferenceIndex> | undefined;
  let referenceClosed = false;

  const headers = [
    "ITEMCODE",
    "BARCODE",
    "ITEMNAME",
    "BRAND",
    "GROUP",
    "PACKSIZE",
    "UNIT",
    "MRP",
    "SELLINGPRICE",
    "STOCK",
  ];
  const targets = [
    "item_code",
    "barcode",
    "display_name",
    "brand",
    "category",
    "pack_size",
    "unit",
    "mrp_paise",
    "selling_price_paise",
    "stock_quantity",
  ];

  try {
    await writeFile(
      sourcePath,
      await readFile(new URL("./fixtures/open-food-facts-products.csv", import.meta.url)),
    );
    await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });
    reference = openOpenFoodFactsReferenceIndex(indexPath);
    const app = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend([
        ["NUT-750", GTIN, "NUTELLA", "Ferrero", "CHOCOLATE SPREAD", "750", "g", "800", "750", "3"],
      ], headers),
      catalogState: createCatalogState(),
      gtinReferenceLookup: {
        lookupByGtin: (gtin) => reference!.lookupByGtin(gtin),
        close() {
          reference!.close();
          referenceClosed = true;
        },
      },
    });

    try {
      const mappingProfileId = await createConfirmedProfile(app, "store-1", "outlet-1", {
        headers,
        targets,
        sampleRow: ["SAMPLE", GTIN, "NUTELLA", "Ferrero", "CHOCOLATE SPREAD", "750", "g", "800", "750", "1"],
      });
      const proposal = await app.inject({
        method: "POST",
        url: "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals",
        payload: { mappingProfileId, parseRunId: "parse-off-explicit-pack", parseRunVersion: 1 },
      });
      assert.equal(proposal.statusCode, 201, proposal.body);
      assert.deepEqual(proposal.json().references.summary, { matching: 0, conflicts: 1 });
      assert.equal(proposal.json().references.conflicts[0].sourceProductIdentity, "NUT-750");
      assert.match(proposal.json().references.conflicts[0].reason, /pack/i);
      assert.equal("referenceCandidate" in provider.enrichmentInputs[0]!.products[0]!, false);

      const accepted = await app.inject({
        method: "POST",
        url: `/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
        payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      });
      assert.equal(accepted.statusCode, 201, accepted.body);
      const publication = await publishReviewed(
        app,
        "/api/v1/stores/store-1/outlets/outlet-1/operator",
        {
          mappingProfileId,
          parseRunId: "parse-off-explicit-pack",
          parseRunVersion: 1,
          enrichmentReviewId: accepted.json().enrichmentReviewId,
        },
      );
      assert.equal(publication.statusCode, 201, publication.body);

      const browse = await app.inject({
        method: "GET",
        url: "/v1/catalog/products",
        headers: { "x-zapna-store-id": "store-1", "x-zapna-outlet-id": "outlet-1" },
      });
      assert.equal(browse.statusCode, 200, browse.body);
      assert.deepEqual(browse.json().data.products[0].images, []);
      assert.equal(browse.json().data.products[0].variants[0].price, 75_000);
      assert.equal(browse.json().data.products[0].variants[0].mrp, 80_000);
    } finally {
      await app.close();
    }
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (reference && !referenceClosed) reference.close();
    await rm(directory, { recursive: true, force: true });
  }
});

test("OFF cannot erase trusted product-defining source detail", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-source-detail-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");
  const originalFetch = globalThis.fetch;
  const provider = stubGemini();
  globalThis.fetch = provider.fetch;
  let reference: ReturnType<typeof openOpenFoodFactsReferenceIndex> | undefined;
  let referenceClosed = false;

  try {
    await writeFile(
      sourcePath,
      await readFile(new URL("./fixtures/open-food-facts-products.csv", import.meta.url)),
    );
    await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });
    reference = openOpenFoodFactsReferenceIndex(indexPath);
    const app = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend([
        ["NUT-BIS", GTIN, "FERRERO NUTELLA BISCUITS 350 G", "Ferrero", "BISCUITS", "450", "430", "6"],
      ]),
      catalogState: createCatalogState(),
      gtinReferenceLookup: {
        lookupByGtin: (gtin) => reference!.lookupByGtin(gtin),
        close() {
          reference!.close();
          referenceClosed = true;
        },
      },
    });

    try {
      const mappingProfileId = await createConfirmedProfile(app);
      const proposal = await app.inject({
        method: "POST",
        url: "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals",
        payload: { mappingProfileId, parseRunId: "parse-off-source-detail", parseRunVersion: 1 },
      });
      assert.equal(proposal.statusCode, 201, proposal.body);
      assert.deepEqual(proposal.json().references.summary, { matching: 0, conflicts: 1 });
      assert.equal(proposal.json().references.conflicts[0].sourceProductIdentity, "NUT-BIS");
      assert.equal("referenceCandidate" in provider.enrichmentInputs[0]!.products[0]!, false);

      const accepted = await app.inject({
        method: "POST",
        url: `/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
        payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      });
      assert.equal(accepted.statusCode, 201, accepted.body);
      const publication = await publishReviewed(
        app,
        "/api/v1/stores/store-1/outlets/outlet-1/operator",
        {
          mappingProfileId,
          parseRunId: "parse-off-source-detail",
          parseRunVersion: 1,
          enrichmentReviewId: accepted.json().enrichmentReviewId,
        },
      );
      assert.equal(publication.statusCode, 201, publication.body);

      const browse = await app.inject({
        method: "GET",
        url: "/v1/catalog/products",
        headers: { "x-zapna-store-id": "store-1", "x-zapna-outlet-id": "outlet-1" },
      });
      assert.equal(browse.statusCode, 200, browse.body);
      assert.equal(browse.json().data.products[0].name, "Ferrero Nutella Biscuits");
      assert.deepEqual(browse.json().data.products[0].images, []);
    } finally {
      await app.close();
    }
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (reference && !referenceClosed) reference.close();
    await rm(directory, { recursive: true, force: true });
  }
});

test("OFF candidates without a product identity name fail closed", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-nameless-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");
  const originalFetch = globalThis.fetch;
  const provider = stubGemini();
  globalThis.fetch = provider.fetch;
  let reference: ReturnType<typeof openOpenFoodFactsReferenceIndex> | undefined;
  let referenceClosed = false;

  try {
    await writeFile(sourcePath, [
      "code\turl\tproduct_name\tbrands\tquantity\timage_front_url",
      `${GTIN}\thttps://world.openfoodfacts.org/product/${GTIN}\t\tFerrero\t350 g\t`,
      "",
    ].join("\n"));
    await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });
    reference = openOpenFoodFactsReferenceIndex(indexPath);
    const app = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend([
        ["NUT-NAMELESS", GTIN, "FERRERO NUTELLA 350 G", "Ferrero", "CHOCOLATE SPREAD", "400", "380", "2"],
      ]),
      catalogState: createCatalogState(),
      gtinReferenceLookup: {
        lookupByGtin: (gtin) => reference!.lookupByGtin(gtin),
        close() {
          reference!.close();
          referenceClosed = true;
        },
      },
    });

    try {
      const mappingProfileId = await createConfirmedProfile(app);
      const proposal = await app.inject({
        method: "POST",
        url: "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-enrichment-proposals",
        payload: { mappingProfileId, parseRunId: "parse-off-nameless", parseRunVersion: 1 },
      });
      assert.equal(proposal.statusCode, 201, proposal.body);
      assert.deepEqual(proposal.json().references.summary, { matching: 0, conflicts: 1 });
      assert.match(proposal.json().references.conflicts[0].reason, /identity/i);
      assert.equal("referenceCandidate" in provider.enrichmentInputs[0]!.products[0]!, false);
    } finally {
      await app.close();
    }
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (reference && !referenceClosed) reference.close();
    await rm(directory, { recursive: true, force: true });
  }
});

test("validated OFF images fill an image-less Verified family but never replace an existing Verified image", async () => {
  const directory = await mkdtemp(join(tmpdir(), "zapna-off-image-precedence-"));
  const sourcePath = join(directory, "open-food-facts-products.csv");
  const indexPath = join(directory, "open-food-facts.sqlite");
  const originalFetch = globalThis.fetch;
  const provider = stubGemini();
  globalThis.fetch = provider.fetch;
  const verifiedImage = "https://images.openfoodfacts.org/nutella-350.jpg";
  const laterImage = "https://images.openfoodfacts.org/nutella-750.jpg";

  await writeFile(sourcePath, [
    "code\turl\tproduct_name\tbrands\tquantity\timage_front_url",
    `${GTIN}\thttps://world.openfoodfacts.org/product/${GTIN}\tNutella\tFerrero\t350 g\t${verifiedImage}`,
    `${SECOND_GTIN}\thttps://world.openfoodfacts.org/product/${SECOND_GTIN}\tNutella\tFerrero\t750 g\t${laterImage}`,
    "",
  ].join("\n"));
  await prepareOpenFoodFactsReferenceIndex({ sourcePath, indexPath });

  async function exercise(
    firstPublicationUsesOff: boolean,
    offBackedVariantFirst = false,
  ): Promise<readonly string[]> {
    const catalogState = createCatalogState();
    const firstReference = firstPublicationUsesOff ? openOpenFoodFactsReferenceIndex(indexPath) : undefined;
    const firstApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend([
        ["NUT-A350", GTIN, "NUTELLA", "Ferrero", "CHOCOLATE SPREAD", "400", "380", "5"],
      ]),
      catalogState,
      ...(firstReference ? { gtinReferenceLookup: firstReference } : {}),
    });

    try {
      const firstProfile = await createConfirmedProfile(firstApp, "store-a", "outlet-a");
      const firstProposal = await firstApp.inject({
        method: "POST",
        url: "/api/v1/stores/store-a/outlets/outlet-a/operator/catalog-enrichment-proposals",
        payload: { mappingProfileId: firstProfile, parseRunId: "parse-image-a", parseRunVersion: 1 },
      });
      assert.equal(firstProposal.statusCode, 201, firstProposal.body);
      const firstAccepted = await firstApp.inject({
        method: "POST",
        url: `/api/v1/stores/store-a/outlets/outlet-a/operator/catalog-enrichment-proposals/${firstProposal.json().proposalId}/accept-ready`,
        payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      });
      assert.equal(firstAccepted.statusCode, 201, firstAccepted.body);
      const firstPublication = await publishReviewed(
        firstApp,
        "/api/v1/stores/store-a/outlets/outlet-a/operator",
        {
          mappingProfileId: firstProfile,
          parseRunId: "parse-image-a",
          parseRunVersion: 1,
          enrichmentReviewId: firstAccepted.json().enrichmentReviewId,
        },
      );
      assert.equal(firstPublication.statusCode, 201, firstPublication.body);
      assert.equal(firstPublication.json().rows[0].verificationState, "Verified", firstPublication.body);
    } finally {
      await firstApp.close();
    }

    const normalizedGtin = GTIN.padStart(14, "0");
    const canonicalBeforeSecondStore = (await catalogState.readCanonicalVariants([normalizedGtin])).get(normalizedGtin);
    assert.ok(canonicalBeforeSecondStore);
    assert.deepEqual(canonicalBeforeSecondStore.product.images, firstPublicationUsesOff ? [verifiedImage] : []);

    const secondReference = openOpenFoodFactsReferenceIndex(indexPath);
    const secondRows = [
      ["NUT-B350", GTIN, "NUTELLA 350 G", "Ferrero", "CHOCOLATE SPREAD", "410", "390", "3"],
      ["NUT-B750", SECOND_GTIN, "NUTELLA 750 G", "Ferrero", "CHOCOLATE SPREAD", "760", "730", "4"],
    ] as const;
    const secondApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: stagedBackend(
        offBackedVariantFirst ? [secondRows[1], secondRows[0]] : secondRows,
      ),
      catalogState,
      gtinReferenceLookup: secondReference,
    });

    try {
      const secondProfile = await createConfirmedProfile(secondApp, "store-b", "outlet-b");
      const secondProposal = await secondApp.inject({
        method: "POST",
        url: "/api/v1/stores/store-b/outlets/outlet-b/operator/catalog-enrichment-proposals",
        payload: { mappingProfileId: secondProfile, parseRunId: "parse-image-b", parseRunVersion: 1 },
      });
      assert.equal(secondProposal.statusCode, 201, secondProposal.body);
      assert.deepEqual(secondProposal.json().references.summary, {
        matching: firstPublicationUsesOff ? 1 : 2,
        conflicts: 0,
      });
      const secondAccepted = await secondApp.inject({
        method: "POST",
        url: `/api/v1/stores/store-b/outlets/outlet-b/operator/catalog-enrichment-proposals/${secondProposal.json().proposalId}/accept-ready`,
        payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      });
      assert.equal(secondAccepted.statusCode, 201, secondAccepted.body);
      const secondPublication = await publishReviewed(
        secondApp,
        "/api/v1/stores/store-b/outlets/outlet-b/operator",
        {
          mappingProfileId: secondProfile,
          parseRunId: "parse-image-b",
          parseRunVersion: 1,
          enrichmentReviewId: secondAccepted.json().enrichmentReviewId,
        },
      );
      assert.equal(secondPublication.statusCode, 201, secondPublication.body);
      const canonicalAfterSecondStore = (await catalogState.readCanonicalVariants([normalizedGtin])).get(normalizedGtin);
      assert.ok(canonicalAfterSecondStore);
      assert.deepEqual(canonicalAfterSecondStore.product.images, [verifiedImage]);
      assert.deepEqual(
        { ...canonicalAfterSecondStore, product: { ...canonicalAfterSecondStore.product, images: [] } },
        { ...canonicalBeforeSecondStore, product: { ...canonicalBeforeSecondStore.product, images: [] } },
        "validated OFF image enrichment must preserve canonical identity and metadata",
      );
      if (firstPublicationUsesOff) {
        assert.deepEqual(
          canonicalAfterSecondStore,
          canonicalBeforeSecondStore,
          "an existing Verified canonical image must keep precedence over later OFF evidence",
        );
      }
      const browse = await secondApp.inject({
        method: "GET",
        url: "/v1/catalog/products",
        headers: { "x-zapna-store-id": "store-b", "x-zapna-outlet-id": "outlet-b" },
      });
      assert.equal(browse.statusCode, 200, browse.body);
      return browse.json().data.products[0].images;
    } finally {
      await secondApp.close();
    }
  }

  try {
    assert.deepEqual(await exercise(false), [verifiedImage]);
    assert.deepEqual(await exercise(false, true), [verifiedImage]);
    assert.deepEqual(await exercise(true), [verifiedImage]);
    assert.deepEqual(await exercise(true, true), [verifiedImage]);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await rm(directory, { recursive: true, force: true });
  }
});

function stagedBackend(
  rows: readonly (readonly string[])[],
  sourceColumns: readonly string[] = HEADERS,
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId }) => ({
      ok: true,
      data: { parseRunId, version: 1, state: "staged", stagedRowCount: rows.length, createdAt: "2026-08-30T00:00:00.000Z" },
    }),
    listParseRows: async ({ storeId, pageSize, cursor }) => {
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      return {
        ok: true,
        data: {
          items: rows.map((values, index) => ({
            stagedRowId: `${storeId}-row-${index + 1}`,
            sourceSheetName: "Stock",
            sourceColumns,
            rowNumber: index + 2,
            rowHash: `${storeId}-hash-${index + 1}`,
            normalizedValues: Object.fromEntries(values.map((value, column) => [`column:${column + 1}`, value])),
            rawValues: Object.fromEntries(values.map((value, column) => [`column:${column + 1}`, value])),
            issueCodes: [],
          })),
        },
      };
    },
  };
}

function stubGemini(): {
  fetch: typeof globalThis.fetch;
  enrichmentInputs: Array<{ products: Array<Record<string, unknown>> }>;
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";
  const enrichmentInputs: Array<{ products: Array<Record<string, unknown>> }> = [];

  return {
    enrichmentInputs,
    fetch: async (_input, init) => {
      const request = JSON.parse(String(init?.body ?? "{}")) as {
        systemInstruction?: { parts?: readonly { text?: string }[] };
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      };
      const instruction = request.systemInstruction?.parts?.[0]?.text ?? "";
      let response: unknown;
      if (instruction.includes("supermarket presentation metadata only")) {
        const input = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as {
          products: Array<Record<string, unknown>>;
          sourceCategories: string[];
        };
        enrichmentInputs.push({ products: input.products });
        const productResponses = input.products.map((product) => {
          const sourceName = String(product.sourceName ?? "");
          const productRef = String(product.productRef ?? "p1");
          const surf = sourceName.includes("SURF EXCEL");
          const colgate = sourceName.includes("COLGATE TOTAL");
          const biscuits = sourceName.includes("NUTELLA BISCUITS");
          return {
            productRef,
            displayName: surf
              ? "Surf Excel Liquid 1 L"
              : colgate
                ? "Colgate Total Toothpaste 150 g"
                : biscuits
                  ? "Ferrero Nutella Biscuits 350 g"
                  : "Nutella",
            familyDisplayName: surf
              ? "Surf Excel Liquid"
              : colgate
                ? "Colgate Total Toothpaste"
                : biscuits
                  ? "Ferrero Nutella Biscuits"
                  : "Nutella",
            variantLabel: surf ? "1 L" : colgate ? "150 g" : biscuits ? "350 g" : "Nutella",
            categoryId: surf ? "cleaners-repellents" : "grocery-kitchen",
          };
        });
        response = {
          names: productResponses.map((product) => ({
            productRef: product.productRef,
            displayName: product.displayName,
            confidence: 0.99,
          })),
          sourceCategories: input.sourceCategories.map((sourceCategory) => ({
            sourceCategory,
            categoryId: productResponses.find((product) =>
              String(input.products.find((inputProduct) => inputProduct.productRef === product.productRef)?.sourceCategory ?? "") === sourceCategory,
            )?.categoryId ?? "grocery-kitchen",
            confidence: 0.99,
          })),
          individualCategories: [],
          families: productResponses.map((product) => ({
            displayName: product.familyDisplayName,
            confidence: 0.99,
            members: [{
              productRef: product.productRef,
              variantLabel: product.variantLabel,
            }],
          })),
        };
      } else {
        const input = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as {
          headers?: string[];
        };
        const targetByHeader = new Map([
          ...HEADERS.map((header, index) => [header, TARGETS[index]!] as const),
          ["PACKSIZE", "pack_size"] as const,
          ["UNIT", "unit"] as const,
        ]);
        response = {
          mappings: (input.headers ?? HEADERS).map((sourceHeader) => ({
            sourceHeader,
            targetField: targetByHeader.get(sourceHeader),
            confidence: 0.99,
            explanation: "Matches the source column.",
          })),
          uncertainties: [],
        };
      }
      return new Response(JSON.stringify({
        candidates: [{ content: { parts: [{ text: JSON.stringify(response) }] } }],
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

async function createConfirmedProfile(
  app: ReturnType<typeof buildApp>,
  storeId = "store-1",
  outletId = "outlet-1",
  shape: Readonly<{
    headers?: readonly string[];
    targets?: readonly string[];
    sampleRow?: readonly string[];
  }> = {},
): Promise<string> {
  const scope = `/api/v1/stores/${storeId}/outlets/${outletId}/operator`;
  const headers = shape.headers ?? HEADERS;
  const targets = shape.targets ?? TARGETS;
  const proposal = await app.inject({
    method: "POST",
    url: `${scope}/mapping-profile-proposals`,
    payload: {
      aiSampleDisclosureAcknowledged: true,
      sheetName: "Stock",
      headerRowNumber: 1,
      headers,
      rows: [shape.sampleRow ?? ["SAMPLE", GTIN, "NUTELLA 350 G", "", "CHOCOLATE SPREAD", "400", "380", "1"]],
      sourceProductIdentity: "ITEMCODE",
    },
  });
  assert.equal(proposal.statusCode, 201, proposal.body);
  const profile = await app.inject({
    method: "POST",
    url: `${scope}/mapping-profiles`,
    payload: {
      proposalId: proposal.json().proposalId,
      humanConfirmed: true,
      mappings: headers.map((sourceHeader, index) => ({ sourceHeader, targetField: targets[index] })),
    },
  });
  assert.equal(profile.statusCode, 201, profile.body);
  return profile.json().mappingProfileId as string;
}

async function publishReviewed(
  app: ReturnType<typeof buildApp>,
  operatorScope: string,
  payload: Readonly<Record<string, unknown>>,
) {
  const preview = await app.inject({
    method: "POST",
    url: `${operatorScope}/catalog-publication-previews`,
    payload,
  });
  assert.equal(preview.statusCode, 200, preview.body);
  assert.match(preview.json().previewToken, /^[0-9a-f]{64}$/);

  return app.inject({
    method: "POST",
    url: `${operatorScope}/catalog-publications`,
    payload: { ...payload, previewToken: preview.json().previewToken },
  });
}
