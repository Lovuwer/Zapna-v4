import assert from "node:assert/strict";
import test from "node:test";
import {
  buildApp,
  createCatalogState,
  type SourceSkuPreviewBackend,
} from "./app.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "CATEGORY", "MRP", "SELLINGPRICE", "STOCK"];
const TARGETS = [
  "item_code",
  "barcode",
  "display_name",
  "category",
  "mrp_paise",
  "selling_price_paise",
  "stock_quantity",
];
const TRUSTWORTHY_GTIN = "4006381333931";

test("Store B reuses Verified GTIN presentation while receiving its own Store Listing", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-a", [
      ["A-100", TRUSTWORTHY_GTIN, "Coca-Cola Original 750 ml", "Soft Drinks", "45", "42", "17"],
    ], [
      ["A-100", TRUSTWORTHY_GTIN, "COCACOLA PET 750ML INTERNAL", "POS-COLD-01", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-b", [
      ["B-991", TRUSTWORTHY_GTIN, "COKE PET 750 ml", "Beverages", "50", "47", "3"],
    ], [
      ["B-991", TRUSTWORTHY_GTIN, "B RAW COKE EXPORT 750ML", "B-SOURCE-CAT", "50", "47", "3"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201);
    assert.equal(publishA.json().rows[0].status, "published");
    assert.equal(publishA.json().rows[0].verificationState, "Verified");

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201);
    assert.equal(publishB.json().rows[0].status, "published");
    assert.equal(publishB.json().rows[0].verificationState, "Verified");

    const [storeA, storeB] = await Promise.all([
      browse(app, "store-a", "outlet-a"),
      browse(app, "store-b", "outlet-b"),
    ]);
    assert.equal(storeA.statusCode, 200);
    assert.equal(storeB.statusCode, 200);
    const productA = storeA.json().data.products[0];
    const productB = storeB.json().data.products[0];

    assert.equal(productB.id, productA.id);
    assert.equal(productB.name, "Coca-Cola Original 750 ml");
    assert.equal(productB.name, productA.name);
    assert.equal(productB.categoryId, productA.categoryId);
    assert.equal(productB.subcategoryId, productA.subcategoryId);
    assert.deepEqual(productB.images, productA.images);
    assert.equal(productB.variants[0].label, productA.variants[0].label);
    assert.equal(productB.variants[0].unitLabel, productA.variants[0].unitLabel);

    assert.notEqual(productB.variants[0].id, productA.variants[0].id);
    assert.equal(productA.variants[0].price, 4200);
    assert.equal(productB.variants[0].price, 4700);
    assert.equal(productB.variants[0].mrp, 5000);
    assert.equal(productB.variants[0].inStock, true);

    const storeBJson = JSON.stringify(storeB.json());
    assert.doesNotMatch(storeBJson, /A-100|COCACOLA PET 750ML INTERNAL|POS-COLD-01/);
    assert.doesNotMatch(storeBJson, /"price":4200|"mrp":4500|"stockQuantity":17/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("invalid GTINs, local barcodes, and no-barcode products remain store-scoped", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-local-a", [
      ["A-BAD", "4006381333932", "Store A Invalid GTIN", "Grocery", "20", "18", "5"],
      ["A-PLU", "PLU-42", "Store A Local Barcode", "Grocery", "30", "28", "4"],
      ["A-RC", "2000000000008", "Store A Restricted Barcode", "Grocery", "35", "33", "4"],
      ["SHARED-CODE", "", "Store A No Barcode", "Grocery", "40", "38", "3"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-local-b", [
      ["B-BAD", "4006381333932", "Store B Invalid GTIN", "Grocery", "21", "19", "5"],
      ["B-PLU", "PLU-42", "Store B Local Barcode", "Grocery", "31", "29", "4"],
      ["B-RC", "2000000000008", "Store B Restricted Barcode", "Grocery", "36", "34", "4"],
      ["SHARED-CODE", "", "Store B No Barcode", "Grocery", "41", "39", "3"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-local-a",
      presentations: [
        { sourceProductIdentity: "A-BAD", categoryId: "grocery-kitchen" },
        { sourceProductIdentity: "A-PLU", categoryId: "grocery-kitchen" },
        { sourceProductIdentity: "A-RC", categoryId: "grocery-kitchen" },
        { sourceProductIdentity: "SHARED-CODE", categoryId: "grocery-kitchen" },
      ],
    });
    assert.equal(publishA.statusCode, 201);
    assert.equal(publishA.json().summary.published, 4);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-local-b",
      presentations: [
        { sourceProductIdentity: "B-BAD", categoryId: "grocery-kitchen" },
        { sourceProductIdentity: "B-PLU", categoryId: "grocery-kitchen" },
        { sourceProductIdentity: "B-RC", categoryId: "grocery-kitchen" },
        { sourceProductIdentity: "SHARED-CODE", categoryId: "grocery-kitchen" },
      ],
    });
    assert.equal(publishB.statusCode, 201);
    assert.equal(publishB.json().summary.published, 4);

    const [storeA, storeB] = await Promise.all([
      browse(app, "store-a", "outlet-a"),
      browse(app, "store-b", "outlet-b"),
    ]);
    const productsA = storeA.json().data.products;
    const productsB = storeB.json().data.products;
    assert.deepEqual(
      productsA.map((product: { name: string }) => product.name),
      ["Store A Invalid GTIN", "Store A Local Barcode", "Store A Restricted Barcode", "Store A No Barcode"],
    );
    assert.deepEqual(
      productsB.map((product: { name: string }) => product.name),
      ["Store B Invalid GTIN", "Store B Local Barcode", "Store B Restricted Barcode", "Store B No Barcode"],
    );
    assert.equal(
      productsA.some((left: { id: string }) => productsB.some((right: { id: string }) => left.id === right.id)),
      false,
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("material same-GTIN semantic conflicts are quarantined instead of silently attached", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-conflict-a", [
      ["A-COLA", TRUSTWORTHY_GTIN, "Coca-Cola Original 750 ml", "Soft Drinks", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-conflict-b", [
      ["B-PEPSI", TRUSTWORTHY_GTIN, "Pepsi 750 ml", "Soft Drinks", "50", "47", "5"],
    ])],
    ["store-c/outlet-c", stagedScope("parse-conflict-c", [
      ["C-COLA", TRUSTWORTHY_GTIN, "Coca-Cola 750 ml", "Soft Drinks", "48", "46", "6"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-conflict-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-conflict-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201);
    assert.equal(publishA.json().summary.published, 1);
    const canonicalProductId = publishA.json().rows[0].productId;

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-conflict-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201);
    assert.deepEqual(publishB.json().summary, { total: 1, published: 0, unpublished: 1 });
    assert.equal(publishB.json().rows[0].status, "unpublished");
    assert.equal(publishB.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishB.json().rows[0].errors[0].code, "catalog.gtin_conflict_quarantined");
    assert.equal(publishB.json().rows[0].productId, undefined);
    assert.equal(publishB.json().rows[0].listingId, undefined);

    const storeA = await browse(app, "store-a", "outlet-a");
    assert.equal(storeA.statusCode, 200);
    assert.equal(storeA.json().data.products[0].id, canonicalProductId);
    assert.equal(storeA.json().data.products[0].name, "Coca-Cola Original 750 ml");
    assert.doesNotMatch(JSON.stringify(storeA.json()), /Pepsi|B-PEPSI/);

    const profileC = await createConfirmedProfile(app, "store-c", "outlet-c");
    const publishC = await publish(app, "store-c", "outlet-c", {
      mappingProfileId: profileC,
      parseRunId: "parse-conflict-c",
      presentations: [],
    });
    assert.equal(publishC.statusCode, 201);
    assert.equal(publishC.json().rows[0].status, "unpublished");
    assert.equal(publishC.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishC.json().rows[0].errors[0].code, "catalog.gtin_quarantined");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("product-defining water wording cannot disappear as generic GTIN evidence", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-water-conflict-a", [
      ["A-SURF", TRUSTWORTHY_GTIN, "Surf Excel Liquid 1 L", "Laundry", "220", "210", "5"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-water-conflict-b", [
      ["B-WATER", TRUSTWORTHY_GTIN, "Mineral Water 1 L", "", "30", "28", "10"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-water-conflict-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-water-conflict-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-water-conflict-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "unpublished");
    assert.equal(publishB.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishB.json().rows[0].errors[0].code, "catalog.gtin_conflict_quarantined");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("same-brand formulation contradictions for a Verified GTIN are quarantined", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-formulation-a", [
      ["A-COLA", TRUSTWORTHY_GTIN, "Coca-Cola Original 750 ml", "Soft Drinks", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-formulation-b", [
      ["B-ZERO", TRUSTWORTHY_GTIN, "Coca-Cola Zero 750 ml", "Soft Drinks", "50", "47", "5"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(
      app,
      "store-a",
      "outlet-a",
      profileA,
      "parse-formulation-a",
    );
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-formulation-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-formulation-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "unpublished");
    assert.equal(publishB.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishB.json().rows[0].errors[0].code, "catalog.gtin_conflict_quarantined");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("an explicit flavor cannot silently replace an Original Verified GTIN", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-original-a", [
      ["A-ORIGINAL", TRUSTWORTHY_GTIN, "Coca-Cola Original 750 ml", "Soft Drinks", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-cherry-b", [
      ["B-CHERRY", TRUSTWORTHY_GTIN, "Coca-Cola Cherry 750 ml", "Soft Drinks", "50", "47", "5"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-original-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-original-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-cherry-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "unpublished");
    assert.equal(publishB.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishB.json().rows[0].errors[0].code, "catalog.gtin_conflict_quarantined");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("different same-brand flavor wording is quarantined without a flavor dictionary entry", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-lays-a", [
      ["A-LAYS", TRUSTWORTHY_GTIN, "Lay's Magic Masala 52 g", "Chips", "20", "18", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-lays-b", [
      ["B-LAYS", TRUSTWORTHY_GTIN, "Lay's Cream & Onion 52 g", "Chips", "22", "20", "5"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-lays-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-lays-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-lays-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "unpublished");
    assert.equal(publishB.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishB.json().rows[0].errors[0].code, "catalog.gtin_conflict_quarantined");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("an unknown explicit flavor cannot hide behind a Verified brand-only identity", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-raspberry-a", [
      ["A-COLA", TRUSTWORTHY_GTIN, "Coca-Cola Original 750 ml", "Soft Drinks", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-raspberry-b", [
      ["B-RASPBERRY", TRUSTWORTHY_GTIN, "Coca-Cola Original Raspberry 750 ml", "Soft Drinks", "50", "47", "5"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-raspberry-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-raspberry-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-raspberry-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "unpublished");
    assert.equal(publishB.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishB.json().rows[0].errors[0].code, "catalog.gtin_conflict_quarantined");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("minor ERP spelling compression does not quarantine a Verified GTIN", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-maxfresh-a", [
      ["A-PASTE", TRUSTWORTHY_GTIN, "Colgate MaxFresh 150 g", "Oral Care", "95", "90", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-maxfrsh-b", [
      ["B-PASTE", TRUSTWORTHY_GTIN, "COLGATE MAXFRSH 150GM", "Oral Care", "100", "94", "5"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-maxfresh-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-maxfresh-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-maxfrsh-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "published");
    assert.equal(publishB.json().rows[0].verificationState, "Verified");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("a less detailed ERP name can reuse richer Verified canonical wording", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-maggi-a", [
      ["A-MAGGI", TRUSTWORTHY_GTIN, "Maggi Masala Noodles 70 g", "Grocery", "16", "14", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-maggi-b", [
      ["B-MAGGI", TRUSTWORTHY_GTIN, "MAGGI MASALA 70G", "Grocery", "18", "16", "5"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-maggi-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-maggi-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-maggi-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "published");
    assert.equal(publishB.json().rows[0].verificationState, "Verified");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("one-character semantic substitutions do not inherit typo tolerance from a shared brand", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-amul-milk-a", [
      ["A-AMUL", TRUSTWORTHY_GTIN, "Amul Milk 1 L", "Grocery", "70", "68", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-amul-mild-b", [
      ["B-AMUL", TRUSTWORTHY_GTIN, "Amul Mild 1 L", "Grocery", "72", "70", "5"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-amul-milk-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-amul-milk-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-amul-mild-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "unpublished");
    assert.equal(publishB.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishB.json().rows[0].errors[0].code, "catalog.gtin_conflict_quarantined");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("matching baseline and flavor evidence does not self-conflict during Verified GTIN reuse", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-flavor-a", [
      ["A-CHERRY", TRUSTWORTHY_GTIN, "Coca-Cola Original Cherry 750 ml", "Soft Drinks", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-flavor-b", [
      ["B-CHERRY", TRUSTWORTHY_GTIN, "Coke Original Cherry 750 ml", "Soft Drinks", "50", "47", "5"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-flavor-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-flavor-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-flavor-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "published");
    assert.equal(publishB.json().rows[0].verificationState, "Verified");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("known Verified GTINs complete operator enrichment without another Gemini product call", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-known-a", [
      ["A-100", TRUSTWORTHY_GTIN, "Coca-Cola Original 750 ml", "Soft Drinks", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-known-b", [
      ["B-991", TRUSTWORTHY_GTIN, "COKE PET 750ML", "Beverages", "50", "47", "3"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-known-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-known-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    globalThis.fetch = async () => {
      throw new Error("Gemini product enrichment must not run for a known Verified GTIN");
    };

    const proposal = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-b/outlets/outlet-b/operator/catalog-enrichment-proposals",
      payload: {
        mappingProfileId: profileB,
        parseRunId: "parse-known-b",
        parseRunVersion: 1,
      },
    });
    assert.equal(proposal.statusCode, 201, proposal.body);
    assert.deepEqual(proposal.json().names.summary, { ready: 0, attention: 0 });
    assert.deepEqual(proposal.json().categories.summary, { ready: 0, attention: 0 });

    const accepted = await app.inject({
      method: "POST",
      url: `/api/v1/stores/store-b/outlets/outlet-b/operator/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true },
    });
    assert.equal(accepted.statusCode, 201, accepted.body);
    assert.equal(accepted.json().accepted.publishableProducts, 0);

    const publishB = await app.inject({
      method: "POST",
      url: "/api/v1/stores/store-b/outlets/outlet-b/operator/catalog-publications",
      payload: {
        mappingProfileId: profileB,
        parseRunId: "parse-known-b",
        parseRunVersion: 1,
        enrichmentReviewId: accepted.json().enrichmentReviewId,
      },
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "published");

    const storeB = await browse(app, "store-b", "outlet-b");
    assert.equal(storeB.json().data.products[0].name, "Coca-Cola Original 750 ml");
    assert.equal(storeB.json().data.products[0].variants[0].price, 4700);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("a trustworthy GTIN is not shared until customer presentation metadata is explicitly accepted", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-candidate-a", [
      ["A-PRIVATE", TRUSTWORTHY_GTIN, "STORE A PRIVATE COLA WORDING 750 ml", "Soft Drinks", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-candidate-b", [
      ["B-PRIVATE", TRUSTWORTHY_GTIN, "STORE B OWN COLA WORDING 750 ml", "Beverages", "50", "47", "3"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-candidate-a",
      presentations: [{ sourceProductIdentity: "A-PRIVATE", categoryId: "cold-drinks-juices" }],
    });
    assert.equal(publishA.statusCode, 201, publishA.body);
    assert.equal(publishA.json().rows[0].verificationState, "Candidate");

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-candidate-b",
      presentations: [{ sourceProductIdentity: "B-PRIVATE", categoryId: "cold-drinks-juices" }],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].verificationState, "Candidate");

    const storeB = await browse(app, "store-b", "outlet-b");
    assert.equal(storeB.statusCode, 200);
    assert.equal(storeB.json().data.products[0].name, "STORE B OWN COLA WORDING 750 ml");
    assert.doesNotMatch(JSON.stringify(storeB.json()), /STORE A PRIVATE COLA WORDING/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("automatic GTIN reuse fails closed when canonical trust changes before the store publication commits", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const durableState = createCatalogState();
  let injectQuarantineBeforeReuse = true;
  const catalogState: ReturnType<typeof createCatalogState> = {
    readScope: (storeId, outletId) => durableState.readScope(storeId, outletId),
    readCanonicalVariants: (gtins) => durableState.readCanonicalVariants(gtins),
    async publishFirstScope(storeId, outletId, record, decisions = []) {
      const reuse = decisions.find((decision) => decision.type === "reuse");
      if (reuse && injectQuarantineBeforeReuse) {
        injectQuarantineBeforeReuse = false;
        await durableState.publishFirstScope(
          "race-store",
          "race-outlet",
          {
            publicationKey: "race-quarantine",
            products: [],
            result: { summary: { total: 0, published: 0, unpublished: 0 }, rows: [] },
          },
          [{
            type: "quarantine",
            gtin: reuse.gtin,
            canonicalVariantId: reuse.canonicalVariantId,
          }],
        );
      }
      return durableState.publishFirstScope(storeId, outletId, record, decisions);
    },
    replaceScopeIfCurrent: (storeId, outletId, expectedPublicationKey, record) =>
      durableState.replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record),
    close: () => durableState.close(),
  };
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-race-a", [
      ["A-RACE", TRUSTWORTHY_GTIN, "Coca-Cola Original 750 ml", "Soft Drinks", "45", "42", "17"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-race-b", [
      ["B-RACE", TRUSTWORTHY_GTIN, "Coke PET 750 ml", "Beverages", "50", "47", "3"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(app, "store-a", "outlet-a", profileA, "parse-race-a");
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-race-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-race-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 503, publishB.body);
    assert.equal(publishB.json().code, "catalog.persistence_unavailable");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("contradictory same-GTIN rows in the first publication leave the canonical GTIN quarantined", async () => {
  const provider = stubMappingGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const backend = stagedBackend(new Map([
    ["store-a/outlet-a", stagedScope("parse-batch-conflict-a", [
      ["A-COLA", TRUSTWORTHY_GTIN, "Coca-Cola Original 750 ml", "Soft Drinks", "45", "42", "17"],
      ["A-DETERGENT", TRUSTWORTHY_GTIN, "Surf Excel Liquid 750 ml", "Laundry", "220", "210", "5"],
    ])],
    ["store-b/outlet-b", stagedScope("parse-batch-conflict-b", [
      ["B-COLA", TRUSTWORTHY_GTIN, "Coca-Cola 750 ml", "Beverages", "50", "47", "3"],
    ])],
  ]));
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
    catalogState,
  });

  try {
    const profileA = await createConfirmedProfile(app, "store-a", "outlet-a");
    const reviewA = await createAcceptedEnrichmentReview(
      app,
      "store-a",
      "outlet-a",
      profileA,
      "parse-batch-conflict-a",
    );
    const publishA = await publish(app, "store-a", "outlet-a", {
      mappingProfileId: profileA,
      parseRunId: "parse-batch-conflict-a",
      enrichmentReviewId: reviewA,
    });
    assert.equal(publishA.statusCode, 201, publishA.body);
    assert.deepEqual(publishA.json().summary, { total: 2, published: 1, unpublished: 1 });
    assert.equal(publishA.json().rows[1].errors[0].code, "catalog.gtin_conflict_quarantined");

    const profileB = await createConfirmedProfile(app, "store-b", "outlet-b");
    const publishB = await publish(app, "store-b", "outlet-b", {
      mappingProfileId: profileB,
      parseRunId: "parse-batch-conflict-b",
      presentations: [],
    });
    assert.equal(publishB.statusCode, 201, publishB.body);
    assert.equal(publishB.json().rows[0].status, "unpublished");
    assert.equal(publishB.json().rows[0].verificationState, "Quarantined");
    assert.equal(publishB.json().rows[0].errors[0].code, "catalog.gtin_quarantined");
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

type ScopeRows = Readonly<{
  parseRunId: string;
  normalizedRows: readonly (readonly string[])[];
  rawRows: readonly (readonly string[])[];
}>;

function stagedScope(
  parseRunId: string,
  normalizedRows: readonly (readonly string[])[],
  rawRows: readonly (readonly string[])[] = normalizedRows,
): ScopeRows {
  return { parseRunId, normalizedRows, rawRows };
}

function stagedBackend(scopes: ReadonlyMap<string, ScopeRows>): SourceSkuPreviewBackend {
  const resolveScope = (storeId: string, outletId: string): ScopeRows => {
    const scope = scopes.get(`${storeId}/${outletId}`);
    assert.ok(scope, `No staged test data exists for ${storeId}/${outletId}`);
    return scope;
  };

  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      const scope = resolveScope(storeId, outletId);
      assert.equal(parseRunId, scope.parseRunId);
      return {
        ok: true,
        data: {
          parseRunId,
          version: 1,
          state: "staged",
          stagedRowCount: scope.normalizedRows.length,
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      const scope = resolveScope(storeId, outletId);
      assert.equal(parseRunId, scope.parseRunId);
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      return {
        ok: true,
        data: {
          items: scope.normalizedRows.map((values, index) => ({
            stagedRowId: `${storeId}-row-${index + 1}`,
            sourceSheetName: "Stock",
            rowNumber: index + 2,
            rowHash: `${storeId}-hash-${index + 1}`,
            normalizedValues: Object.fromEntries(
              values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            rawValues: Object.fromEntries(
              scope.rawRows[index]!.map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            issueCodes: [],
          })),
        },
      };
    },
  };
}

function stubMappingGemini(): { fetch: typeof globalThis.fetch; restoreEnvironment(): void } {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";

  return {
    fetch: async (_input, init) => {
      const request = typeof init?.body === "string" ? JSON.parse(init.body) as {
        systemInstruction?: { parts?: readonly { text?: string }[] };
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      } : {};
      const systemInstruction = request.systemInstruction?.parts?.[0]?.text ?? "";
      let responseText: string;
      if (systemInstruction.includes("supermarket presentation metadata only")) {
        const providerInput = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as {
          products?: readonly { productRef: string; sourceName: string; sourceCategory?: string }[];
          sourceCategories?: readonly string[];
        };
        const products = providerInput.products ?? [];
        responseText = JSON.stringify({
          names: products.map((product) => ({
            productRef: product.productRef,
            displayName: product.sourceName,
            confidence: 0.99,
          })),
          sourceCategories: (providerInput.sourceCategories ?? []).map((sourceCategory) => ({
            sourceCategory,
            categoryId: /soft drinks?|beverages?/i.test(sourceCategory)
              ? "cold-drinks-juices"
              : /laundry/i.test(sourceCategory)
                ? "cleaners-repellents"
                : "grocery-kitchen",
            confidence: 0.99,
          })),
          individualCategories: products
            .filter((product) => product.sourceCategory === undefined)
            .map((product) => ({ productRef: product.productRef, categoryId: "grocery-kitchen", confidence: 0.99 })),
        });
      } else {
        responseText = JSON.stringify({
          mappings: HEADERS.map((sourceHeader, index) => ({
            sourceHeader,
            targetField: TARGETS[index],
            confidence: 0.99,
            explanation: "The source column matches this commerce fact.",
          })),
          uncertainties: [],
        });
      }
      return new Response(JSON.stringify({
        candidates: [{ content: { parts: [{ text: responseText }] } }],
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

async function createAcceptedEnrichmentReview(
  app: ReturnType<typeof buildApp>,
  storeId: string,
  outletId: string,
  mappingProfileId: string,
  parseRunId: string,
): Promise<string> {
  const scope = `/api/v1/stores/${storeId}/outlets/${outletId}/operator`;
  const proposal = await app.inject({
    method: "POST",
    url: `${scope}/catalog-enrichment-proposals`,
    payload: { mappingProfileId, parseRunId, parseRunVersion: 1 },
  });
  assert.equal(proposal.statusCode, 201, proposal.body);
  const accepted = await app.inject({
    method: "POST",
    url: `${scope}/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
    payload: { acceptReadyNames: true, acceptReadyCategories: true },
  });
  assert.equal(accepted.statusCode, 201, accepted.body);
  return accepted.json().enrichmentReviewId as string;
}

async function createConfirmedProfile(
  app: ReturnType<typeof buildApp>,
  storeId: string,
  outletId: string,
): Promise<string> {
  const operatorScope = `/api/v1/stores/${storeId}/outlets/${outletId}/operator`;
  const proposal = await app.inject({
    method: "POST",
    url: `${operatorScope}/mapping-profile-proposals`,
    payload: {
      aiSampleDisclosureAcknowledged: true,
      sheetName: "Stock",
      headerRowNumber: 1,
      headers: HEADERS,
      rows: [["SAMPLE", TRUSTWORTHY_GTIN, "Sample Product 750 ml", "Soft Drinks", "45", "42", "1"]],
    },
  });
  assert.equal(proposal.statusCode, 201, proposal.body);

  const profile = await app.inject({
    method: "POST",
    url: `${operatorScope}/mapping-profiles`,
    payload: {
      proposalId: proposal.json().proposalId,
      humanConfirmed: true,
      sourceProductIdentity: "ITEMCODE",
      mappings: HEADERS.map((sourceHeader, index) => ({
        sourceHeader,
        targetField: TARGETS[index],
      })),
    },
  });
  assert.equal(profile.statusCode, 201, profile.body);
  return profile.json().mappingProfileId as string;
}

function publish(
  app: ReturnType<typeof buildApp>,
  storeId: string,
  outletId: string,
  input: Readonly<{
    mappingProfileId: string;
    parseRunId: string;
    presentations?: readonly Readonly<{ sourceProductIdentity: string; categoryId: string }>[];
    enrichmentReviewId?: string;
  }>,
) {
  return app.inject({
    method: "POST",
    url: `/api/v1/stores/${storeId}/outlets/${outletId}/operator/catalog-publications`,
    payload: {
      mappingProfileId: input.mappingProfileId,
      parseRunId: input.parseRunId,
      parseRunVersion: 1,
      ...(input.enrichmentReviewId
        ? { enrichmentReviewId: input.enrichmentReviewId }
        : { presentations: input.presentations ?? [] }),
    },
  });
}

function browse(app: ReturnType<typeof buildApp>, storeId: string, outletId: string) {
  return app.inject({
    method: "GET",
    url: "/v1/catalog/products",
    headers: {
      "x-zapna-store-id": storeId,
      "x-zapna-outlet-id": outletId,
    },
  });
}
