import assert from "node:assert/strict";
import test from "node:test";
import {
  buildApp,
  createCatalogState,
  createPostgresCatalogState,
  type CatalogState,
  type SourceSkuPreviewBackend,
} from "./app.js";

const HEADERS = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK", "BRAND"];
const TARGETS = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity", "brand"];
const PARSE_RUN_ID = "parse-run-publish-1";
const PARSE_RUN_VERSION = 7;
const OPERATOR_SCOPE = "/api/v1/stores/store-1/outlets/outlet-1/operator";
const CUSTOMER_HEADERS = {
  "x-zapna-store-id": "store-1",
  "x-zapna-outlet-id": "outlet-1",
};
const DEFAULT_ROWS = [
  ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
  ["", "8901234567891", "Broken Cola 1L", "80", "72", "4"],
  ["100488", "PLU-42", "Store-made Bread", "30", "28", "0"],
] as const;
const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;

test("ready Source SKUs publish while invalid rows stay unpublished and customer-safe", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(DEFAULT_ROWS),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const publish = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: publicationPayload(mappingProfileId),
    });

    assert.equal(publish.statusCode, 201);
    const publication = publish.json();
    assert.deepEqual(publication.summary, {
      total: 3,
      published: 2,
      unpublished: 1,
    });
    const invalid = publication.rows.find(
      (row: { sourceRowNumber: number }) => row.sourceRowNumber === 3,
    );
    assert.equal(invalid.status, "unpublished");
    assert.match(JSON.stringify(invalid.errors), /product identifier/i);

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    const products = browse.json().data.products;
    assert.equal(products.length, 2);

    const cola = products.find((product: { name: string }) => product.name === "Coca-Cola 750ml");
    assert.ok(cola);
    assert.deepEqual(cola.images, []);
    assert.equal(cola.categoryId, "snacks-drinks");
    assert.equal(cola.subcategoryId, "cold-drinks-juices");
    assert.equal(cola.soldOut, false);
    assert.equal(cola.variants.length, 1);
    assert.notEqual(cola.id, cola.variants[0].id);
    assert.equal(cola.variants[0].price, 4200);
    assert.equal(cola.variants[0].mrp, 4500);
    assert.equal(cola.variants[0].displayPrice, "₹42");
    assert.equal(cola.variants[0].displayOriginalPrice, "₹45");
    assert.equal(cola.variants[0].inStock, true);

    const bread = products.find((product: { name: string }) => product.name === "Store-made Bread");
    assert.ok(bread);
    assert.equal(bread.categoryId, "grocery-kitchen");
    assert.equal(bread.subcategoryId, undefined);
    assert.equal(bread.soldOut, true);
    assert.equal(bread.variants[0].price, 2800);
    assert.equal(bread.variants[0].inStock, false);

    assert.doesNotMatch(JSON.stringify(products), /100482|100488|PLU-42/);
    assert.doesNotMatch(JSON.stringify(products), /Broken Cola/);

    const priceAscending = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?sort=price_asc",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(priceAscending.statusCode, 200);
    assert.deepEqual(
      priceAscending.json().data.products.map((product: { name: string }) => product.name),
      ["Store-made Bread", "Coca-Cola 750ml"],
    );

    const detail = await app.inject({
      method: "GET",
      url: `/v1/catalog/products/${encodeURIComponent(cola.id)}`,
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(detail.statusCode, 200);
    assert.equal(detail.json().data.product.id, cola.id);
    assert.equal(detail.json().data.product.variants[0].id, cola.variants[0].id);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden case 44: customer catalog preserves the imported search/sort/filter contract", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const rows = [
    ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17", "Coca-Cola"],
    ["100488", "PLU-42", "Store-made Bread", "30", "25", "0", "Premium Bakery"],
    ["100490", "8901234567892", "Premium Tea", "150", "120", "4", "Mountain Leaf"],
  ] as const;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const publish = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: publicationPayload(mappingProfileId, {
        presentations: [
          { sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" },
          { sourceProductIdentity: "100488", categoryId: "grocery-kitchen" },
          { sourceProductIdentity: "100490", categoryId: "tea-coffee-milk-drinks" },
        ],
      }),
    });
    assert.equal(publish.statusCode, 201);

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.total, 3);
    assert.deepEqual(
      browse.json().data.facets.brands.map((option: { value: string }) => option.value),
      ["Coca-Cola", "Mountain Leaf", "Premium Bakery"],
    );
    assert.deepEqual(
      browse.json().data.facets.priceCaps.map((option: { value: number }) => option.value),
      [2500, 4200, 12000],
    );
    assert.ok(
      browse.json().data.facets.priceCaps.every((option: { label: string }) => option.label.includes("₹")),
    );
    assert.deepEqual(browse.json().data.browse[0], { value: null, label: "All", count: 3 });
    assert.deepEqual(
      browse.json().data.browse.find((option: { value: string | null }) => option.value === "tea-coffee-milk-drinks"),
      { value: "tea-coffee-milk-drinks", label: "Tea, Coffee and Milk drinks", count: 1 },
    );
    assert.equal(
      browse.json().data.products.find((product: { name: string }) => product.name === "Coca-Cola 750ml")?.brand,
      "Coca-Cola",
    );

    const displayNameSearch = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=Store-made&sort=relevance",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(displayNameSearch.statusCode, 200);
    assert.deepEqual(
      displayNameSearch.json().data.products.map((product: { name: string }) => product.name),
      ["Store-made Bread"],
    );

    const brandSearch = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=Mountain%20Leaf&sort=relevance",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(brandSearch.statusCode, 200);
    assert.deepEqual(
      brandSearch.json().data.products.map((product: { name: string }) => product.name),
      ["Premium Tea"],
    );

    const rootCategory = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?category_id=snacks-drinks",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(rootCategory.statusCode, 200);
    assert.deepEqual(
      rootCategory.json().data.products.map((product: { name: string }) => product.name),
      ["Coca-Cola 750ml", "Premium Tea"],
    );

    const subcategory = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?category_id=tea-coffee-milk-drinks",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(subcategory.statusCode, 200);
    assert.deepEqual(
      subcategory.json().data.products.map((product: { name: string }) => product.name),
      ["Premium Tea"],
    );

    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?sort=price_desc",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(response.statusCode, 200);
    assert.deepEqual(
      response.json().data.products.map((product: { name: string }) => product.name),
      ["Premium Tea", "Coca-Cola 750ml", "Store-made Bread"],
    );

    const discount = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?sort=discount",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(discount.statusCode, 200);
    assert.deepEqual(
      discount.json().data.products.map((product: { name: string }) => product.name),
      ["Premium Tea", "Store-made Bread", "Coca-Cola 750ml"],
    );

    const brand = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?brand=Mountain%20Leaf",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(brand.statusCode, 200);
    assert.deepEqual(
      brand.json().data.products.map((product: { name: string }) => product.name),
      ["Premium Tea"],
    );

    const maximumPrice = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?max_price=4200",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(maximumPrice.statusCode, 200);
    assert.deepEqual(
      maximumPrice.json().data.products.map((product: { name: string }) => product.name),
      ["Coca-Cola 750ml", "Store-made Bread"],
    );

    const inStock = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?in_stock=true",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(inStock.statusCode, 200);
    assert.deepEqual(
      inStock.json().data.products.map((product: { name: string }) => product.name),
      ["Coca-Cola 750ml", "Premium Tea"],
    );

    const bestseller = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?bestseller=true",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(bestseller.statusCode, 200);
    assert.deepEqual(bestseller.json().data.products, []);

    const relevance = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=Premium&sort=relevance",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(relevance.statusCode, 200);
    assert.deepEqual(
      relevance.json().data.products.map((product: { name: string }) => product.name),
      ["Premium Tea", "Store-made Bread"],
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("publication requests raw staged evidence while keeping customer display normalized", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const normalizedRows = [
    ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
  ] as const;
  const rawRows = [
    ["100482", "8901234567890", "COCACOLA PET 750ML", "45.00", "42.00", "17"],
  ] as const;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(normalizedRows, {}, rawRows, true),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const publish = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: PARSE_RUN_ID,
        parseRunVersion: PARSE_RUN_VERSION,
        presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
      },
    });
    assert.equal(publish.statusCode, 201);

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.products[0]?.name, "Coca-Cola 750ml");
    assert.doesNotMatch(JSON.stringify(browse.json()), /COCACOLA PET 750ML/);

    const sourceNameSearch = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=COCACOLA%20PET",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(sourceNameSearch.statusCode, 200);
    assert.equal(sourceNameSearch.json().data.products[0]?.name, "Coca-Cola 750ml");
    assert.doesNotMatch(JSON.stringify(sourceNameSearch.json()), /COCACOLA PET 750ML/);

    const barcodeSearch = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=8901234567890",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(barcodeSearch.statusCode, 200);
    assert.equal(barcodeSearch.json().data.products[0]?.name, "Coca-Cola 750ml");
    assert.doesNotMatch(JSON.stringify(barcodeSearch.json()), /8901234567890/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("staged parser issueCodes remain blocking while unrelated valid rows can publish", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(
      [
        ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
        ["100488", "PLU-42", "Store-made Bread", "30", "28", "0"],
      ],
      { 0: ["parser.invalid_cell"] },
    ),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const publish = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: publicationPayload(mappingProfileId),
    });

    assert.equal(publish.statusCode, 201);
    const publication = publish.json();
    assert.deepEqual(publication.summary, { total: 2, published: 1, unpublished: 1 });
    const blocked = publication.rows.find(
      (row: { sourceProductIdentity: string | null }) => row.sourceProductIdentity === "100482",
    );
    assert.equal(blocked.status, "unpublished");
    assert.ok(blocked.errors.some(
      (issue: { code: string }) => issue.code === "parser.invalid_cell",
    ));

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    const products = browse.json().data.products;
    assert.equal(products.length, 1);
    assert.equal(products[0].name, "Store-made Bread");
    assert.doesNotMatch(JSON.stringify(products), /Coca-Cola|100482/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("an exact publication retry reuses Product and Store Listing identities without staged dependencies", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const catalogState = createCatalogState();
  const firstApp = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(
      [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"]],
    ),
    catalogState,
  });
  let firstClosed = false;
  let retryApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProfileId = await createConfirmedProfile(firstApp);
    const payload = publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    });
    const first = await firstApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload,
    });
    assert.equal(first.statusCode, 201);
    const firstPublication = first.json();
    const firstPublishedRow = firstPublication.rows[0];
    assert.equal(firstPublishedRow.status, "published");

    await firstApp.close();
    firstClosed = true;
    retryApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      catalogState,
    });

    const retry = await retryApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload,
    });
    assert.equal(retry.statusCode, 201);
    assert.deepEqual(retry.json(), firstPublication);
    assert.equal(retry.json().rows[0].productId, firstPublishedRow.productId);
    assert.equal(retry.json().rows[0].listingId, firstPublishedRow.listingId);

    const browse = await retryApp.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.products[0].id, firstPublishedRow.productId);
    assert.equal(browse.json().data.products[0].variants[0].id, firstPublishedRow.listingId);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (retryApp) await retryApp.close();
    else if (!firstClosed) await firstApp.close();
  }
});

test("golden 24 and 32 reuse the confirmed profile to update known Store Listings while Gemini is unavailable", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"]],
    }],
    ["parse-run-publish-2", {
      version: PARSE_RUN_VERSION + 1,
      rows: [["100482", "8901234567890", "COCACOLA PET 750ML", "44.00", "44.00", "0"]],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const firstPayload = publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    });
    const first = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: firstPayload,
    });
    assert.equal(first.statusCode, 201);
    const firstPublishedRow = first.json().rows[0];
    assert.equal(firstPublishedRow.status, "published");

    globalThis.fetch = async () => {
      throw new Error("Gemini is unavailable during recurring stock sync");
    };

    const recurring = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-publish-2",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(recurring.statusCode, 201);
    assert.deepEqual(recurring.json().summary, { total: 1, published: 1, unpublished: 0 });
    assert.equal(recurring.json().rows[0].productId, firstPublishedRow.productId);
    assert.equal(recurring.json().rows[0].listingId, firstPublishedRow.listingId);

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.products.length, 1);
    assert.equal(browse.json().data.products[0].id, firstPublishedRow.productId);
    assert.equal(browse.json().data.products[0].name, "Coca-Cola 750ml");
    assert.equal(browse.json().data.products[0].variants[0].id, firstPublishedRow.listingId);
    assert.equal(browse.json().data.products[0].variants[0].price, 4400);
    assert.equal(browse.json().data.products[0].variants[0].mrp, 4400);
    assert.equal(browse.json().data.products[0].variants[0].displayPrice, "₹44");
    assert.equal(browse.json().data.products[0].variants[0].displayOriginalPrice, undefined);
    assert.equal(browse.json().data.products[0].variants[0].displayDiscount, undefined);
    assert.equal(browse.json().data.products[0].variants[0].inStock, false);
    assert.equal(browse.json().data.products[0].soldOut, true);
    assert.doesNotMatch(JSON.stringify(browse.json()), /COCACOLA PET 750ML/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 33 keeps unknown new rows pending without blocking known recurring updates", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"]],
    }],
    ["parse-run-publish-2", {
      version: PARSE_RUN_VERSION + 1,
      rows: [
        ["100482", "8901234567890", "Coca-Cola 750ml", "47.00", "43.00", "2"],
        ["100499", "8901234567999", "Unknown New Product", "25.00", "22.00", "6"],
      ],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: publicationPayload(mappingProfileId, {
        presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
      }),
    });
    assert.equal(first.statusCode, 201);
    const firstPublishedRow = first.json().rows[0];

    globalThis.fetch = async () => {
      throw new Error("Gemini is unavailable during recurring stock sync");
    };

    const recurring = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-publish-2",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(recurring.statusCode, 201);
    assert.deepEqual(recurring.json().summary, { total: 2, published: 1, unpublished: 1 });

    const known = recurring.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100482",
    );
    assert.equal(known.status, "published");
    assert.equal(known.productId, firstPublishedRow.productId);
    assert.equal(known.listingId, firstPublishedRow.listingId);

    const pending = recurring.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100499",
    );
    assert.equal(pending.status, "unpublished");
    assert.equal(pending.errors[0].code, "catalog.recurring_new_product_pending");

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.products.length, 1);
    assert.equal(browse.json().data.products[0].id, firstPublishedRow.productId);
    assert.equal(browse.json().data.products[0].variants[0].price, 4300);
    assert.equal(browse.json().data.products[0].variants[0].mrp, 4700);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("overlapping recurring snapshots use the catalog publication key as an optimistic concurrency boundary", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"]],
    }],
    ["parse-run-concurrent-a", {
      version: PARSE_RUN_VERSION + 1,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "46.00", "43.00", "8"]],
    }],
    ["parse-run-concurrent-b", {
      version: PARSE_RUN_VERSION + 1,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "47.00", "44.00", "9"]],
    }],
  ]);
  const catalogState = concurrentReplacementCatalogState(createCatalogState());
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
    catalogState,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: publicationPayload(mappingProfileId, {
        presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
      }),
    });
    assert.equal(first.statusCode, 201);

    globalThis.fetch = async () => {
      throw new Error("Gemini is unavailable during recurring stock sync");
    };

    const requests = [
      {
        mappingProfileId,
        parseRunId: "parse-run-concurrent-a",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
      {
        mappingProfileId,
        parseRunId: "parse-run-concurrent-b",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    ] as const;
    const responses = await Promise.all(requests.map((payload) => app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload,
    })));
    assert.deepEqual(
      responses.map((response) => response.statusCode).sort(),
      [201, 409],
    );
    const conflict = responses.find((response) => response.statusCode === 409);
    assert.equal(conflict?.json().code, "catalog.publication_changed");

    const winnerIndex = responses.findIndex((response) => response.statusCode === 201);
    assert.notEqual(winnerIndex, -1);
    const winnerRetry = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: requests[winnerIndex]!,
    });
    assert.equal(winnerRetry.statusCode, 201);

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(
      browse.json().data.products[0].variants[0].price,
      winnerIndex === 0 ? 4300 : 4400,
    );
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("Postgres-backed catalog survives a fresh app instance with stable identities", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const firstApp = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(
      [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"]],
    ),
    catalogState: createPostgresCatalogState(TEST_DATABASE_URL),
  });
  let firstClosed = false;
  let secondApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProfileId = await createConfirmedProfile(firstApp);
    const payload = publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    });
    const first = await firstApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload,
    });
    assert.equal(first.statusCode, 201);
    const firstPublication = first.json();
    const firstPublishedRow = firstPublication.rows[0];
    assert.equal(firstPublishedRow.status, "published");

    await firstApp.close();
    firstClosed = true;

    secondApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      catalogState: createPostgresCatalogState(TEST_DATABASE_URL),
    });

    const retry = await secondApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload,
    });
    assert.equal(retry.statusCode, 201);
    assert.deepEqual(retry.json(), firstPublication);

    const browse = await secondApp.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.products.length, 1);
    assert.equal(browse.json().data.products[0].id, firstPublishedRow.productId);
    assert.equal(browse.json().data.products[0].variants[0].id, firstPublishedRow.listingId);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (secondApp) await secondApp.close();
    else if (!firstClosed) await firstApp.close();
  }
});

function publicationPayload(
  mappingProfileId: string,
  overrides: Readonly<{
    presentations?: readonly Readonly<{ sourceProductIdentity: string; categoryId: string }>[];
  }> = {},
) {
  return {
    mappingProfileId,
    parseRunId: PARSE_RUN_ID,
    parseRunVersion: PARSE_RUN_VERSION,
    presentations: overrides.presentations ?? [
      { sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" },
      { sourceProductIdentity: "100488", categoryId: "grocery-kitchen" },
    ],
  };
}

function stagedBackend(
  rows: readonly (readonly string[])[],
  issueCodesByRow: Readonly<Record<number, readonly string[]>> = {},
  rawRows: readonly (readonly string[])[] = rows,
  expectIncludeRaw = false,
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
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor, includeRaw }) => {
      assert.equal(parseRunId, PARSE_RUN_ID);
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      if (expectIncludeRaw) assert.equal(includeRaw, true);
      return {
        ok: true,
        data: {
          items: rows.map((values, index) => ({
            stagedRowId: `staged-${index + 1}`,
            sourceSheetName: "Stock",
            rowNumber: index + 2,
            rowHash: `row-hash-${index + 1}`,
            normalizedValues: Object.fromEntries(
              values.map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            rawValues: Object.fromEntries(
              (rawRows[index] ?? values).map((value, columnIndex) => [`column:${columnIndex + 1}`, value]),
            ),
            issueCodes: issueCodesByRow[index] ?? [],
          })),
        },
      };
    },
  };
}

function recurringStagedBackend(
  snapshots: ReadonlyMap<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>,
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return {
        ok: true,
        data: {
          parseRunId,
          version: snapshot.version,
          state: "staged",
          stagedRowCount: snapshot.rows.length,
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(storeId, "store-1");
      assert.equal(outletId, "outlet-1");
      assert.equal(pageSize, 100);
      assert.equal(cursor, undefined);
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return {
        ok: true,
        data: {
          items: snapshot.rows.map((values, index) => ({
            stagedRowId: `${parseRunId}-staged-${index + 1}`,
            sourceSheetName: "Stock",
            rowNumber: index + 2,
            rowHash: `${parseRunId}-row-hash-${index + 1}`,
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

function concurrentReplacementCatalogState(state: CatalogState): CatalogState {
  let arrivals = 0;
  let release!: () => void;
  const bothArrived = new Promise<void>((resolve) => {
    release = resolve;
  });

  return {
    readScope: (storeId, outletId) => state.readScope(storeId, outletId),
    readCanonicalVariants: (gtins) => state.readCanonicalVariants(gtins),
    publishFirstScope: (storeId, outletId, record, decisions) =>
      state.publishFirstScope(storeId, outletId, record, decisions),
    async replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record) {
      arrivals += 1;
      if (arrivals === 2) release();
      await bothArrived;
      return state.replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record);
    },
    close: () => state.close(),
  };
}

function stubGemini(): {
  fetch: typeof globalThis.fetch;
  restoreEnvironment(): void;
} {
  const originalApiKey = process.env.GEMINI_API_KEY;
  const originalModel = process.env.GEMINI_MODEL;
  process.env.GEMINI_API_KEY = "test-key";
  process.env.GEMINI_MODEL = "gemini-test";

  return {
    fetch: async () => new Response(JSON.stringify({
      candidates: [{
        content: {
          parts: [{
            text: JSON.stringify({
              mappings: HEADERS.map((sourceHeader, index) => ({
                sourceHeader,
                targetField: TARGETS[index],
                confidence: 0.99,
                explanation: "The source column matches this commerce fact.",
              })),
              uncertainties: [],
            }),
          }],
        },
      }],
    }), { status: 200, headers: { "content-type": "application/json" } }),
    restoreEnvironment() {
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY;
      else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL;
      else process.env.GEMINI_MODEL = originalModel;
    },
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
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"]],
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
