import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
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

test("golden 40: sanitized real pilot export completes the first import into native customer Product families", async () => {
  const supportUrl = new URL("../../operator-dashboard/src/imports/golden40-fixture.test-support.mjs", import.meta.url);
  const { detectGolden40Table, detectedGolden40SnapshotsBackend } = await import(supportUrl.href);
  const fixtureUrl = new URL("../../../fixtures/catalog/40-real-pilot-export.xlsx", import.meta.url);
  const [table, metadataText] = await Promise.all([
    detectGolden40Table(fixtureUrl),
    readFile(new URL("../../../fixtures/catalog/40-real-pilot-export.meta.json", import.meta.url), "utf8"),
  ]);
  const metadata = JSON.parse(metadataText) as {
    schema_version: string;
    source_binding: {
      sha256: string;
      size_bytes: number;
      source_type: string;
      sheet_count: number;
      detected_header_row_number: number;
      data_row_count: number;
      headers: string[];
    };
    sanitization: { fixture: string; sha256: string; size_bytes: number; sheet_name: string; row_count: number };
  };
  const pilotHeaders = table.headers;
  const pilotRows = table.rows;
  assert.equal(metadata.schema_version, "v5.phase1.real-pilot-export.v1");
  assert.equal(metadata.source_binding.sha256, "sha256:d252fd612083376cec15a455a6af1875200f47703698f741591e2e9aa4df62e0");
  assert.equal(metadata.source_binding.size_bytes, 407434);
  assert.equal(metadata.source_binding.source_type, "xlsx");
  assert.equal(metadata.source_binding.sheet_count, 1);
  assert.equal(metadata.source_binding.detected_header_row_number, 1);
  assert.equal(metadata.source_binding.data_row_count, 6144);
  assert.equal(metadata.sanitization.fixture, "40-real-pilot-export.xlsx");
  assert.equal(metadata.sanitization.sha256, "sha256:8b5554edf2c3e8b64ba5413cd129e357ae3b47628f3c541c200d5841da40da5c");
  assert.equal(metadata.sanitization.size_bytes, 224634);
  assert.equal(metadata.sanitization.sheet_name, "FRESH637");
  assert.equal(table.sourceType, "xlsx");
  assert.equal(table.sheetName, metadata.sanitization.sheet_name);
  assert.equal(table.headerRowNumber, 1);
  assert.deepEqual(pilotHeaders, metadata.source_binding.headers);
  assert.equal(pilotRows.length, 6144);
  assert.equal(pilotRows.length, metadata.sanitization.row_count);

  const parseRunId = "parse-run-real-pilot-40";
  const parseRunVersion = 40;
  const recurringParseRunId = "parse-run-real-pilot-40-recurring";
  const recurringParseRunVersion = 41;
  const recurringPilotRows = pilotRows.map((row: readonly string[]) => [...row]);
  recurringPilotRows[0]![5] = "0";
  recurringPilotRows[0]![6] = "43.00";
  recurringPilotRows[0]![7] = "0.00";
  recurringPilotRows[6]![5] = "2";
  recurringPilotRows[6]![6] = "140.00";
  recurringPilotRows[6]![7] = "280.00";
  const provider = stubPilotGemini(pilotHeaders);
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: detectedGolden40SnapshotsBackend({
      scope: { storeId: "store-1", outletId: "outlet-1" },
      snapshots: new Map([
      [parseRunId, {
        table,
        parseRunVersion,
        createdAt: "2026-08-31T00:00:00.000Z",
      }],
      [recurringParseRunId, {
        table: { ...table, rows: recurringPilotRows },
        parseRunVersion: recurringParseRunVersion,
        createdAt: "2026-08-31T01:00:00.000Z",
      }],
      ]),
    }),
  });

  try {
    const proposal = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: table.sheetName,
        headerRowNumber: 1,
        headers: pilotHeaders,
        rows: pilotRows.slice(0, 5),
      },
    });
    assert.equal(proposal.statusCode, 201, proposal.body);
    assert.equal(proposal.json().sourceProductIdentity.recommendedSourceHeader, "Item Code");
    assert.equal(
      proposal.json().mappingRows.find((row: { sourceHeader: string }) => row.sourceHeader === "Rate")?.providerSuggestedField,
      "selling_price_paise",
    );

    const profile = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/mapping-profiles`,
      payload: {
        proposalId: proposal.json().proposalId,
        humanConfirmed: true,
        sourceProductIdentity: "Item Code",
        mappings: [
          { sourceHeader: "Slno", targetField: null },
          { sourceHeader: "Item Code", targetField: "item_code" },
          { sourceHeader: "Commodity/Item", targetField: "display_name" },
          { sourceHeader: "MRP", targetField: "mrp_paise" },
          { sourceHeader: "Tx%", targetField: null },
          { sourceHeader: "Quantity", targetField: "stock_quantity" },
          { sourceHeader: "Rate", targetField: "selling_price_paise" },
          { sourceHeader: "Stk. Value", targetField: null },
        ],
      },
    });
    assert.equal(profile.statusCode, 201, profile.body);
    const mappingProfileId = profile.json().mappingProfileId as string;

    const sourceSkus = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/source-sku-previews`,
      payload: { mappingProfileId, parseRunId, parseRunVersion, pageSize: 100 },
    });
    assert.equal(sourceSkus.statusCode, 200, sourceSkus.body);
    assert.deepEqual(sourceSkus.json().summary, { total: 6144, ready: 6144, errors: 0, warnings: 0 });
    assert.deepEqual(sourceSkus.json().rows[0].sourceFacts, {
      sourceProductIdentity: "100482",
      itemCode: "100482",
      barcode: null,
      rawName: "Coca-Cola Original 750 ml",
      mrp: "45",
      sellingPrice: "42",
      stock: "17",
    });

    const enrichmentProposal = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals`,
      payload: { mappingProfileId, parseRunId, parseRunVersion },
    });
    assert.equal(enrichmentProposal.statusCode, 201, enrichmentProposal.body);
    const enrichmentReview = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-enrichment-proposals/${enrichmentProposal.json().proposalId}/accept-ready`,
      payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
    });
    assert.equal(enrichmentReview.statusCode, 201, enrichmentReview.body);
    assert.equal(enrichmentReview.json().accepted.publishableProducts, 6144);

    const publish = await publishReviewed(app, {
      mappingProfileId,
      parseRunId,
      parseRunVersion,
      enrichmentReviewId: enrichmentReview.json().enrichmentReviewId,
    });
    assert.equal(publish.statusCode, 201, publish.body);
    assert.deepEqual(publish.json().summary, { total: 6144, published: 6144, unpublished: 0 });

    const categories = await app.inject({ method: "GET", url: "/v1/catalog/categories", headers: CUSTOMER_HEADERS });
    assert.equal(categories.statusCode, 200);
    assert.ok(categories.json().data.categories.length > 0);

    const browse = await app.inject({ method: "GET", url: "/v1/catalog/products?search=Coca-Cola%20Original&sort=relevance", headers: CUSTOMER_HEADERS });
    assert.equal(browse.statusCode, 200, browse.body);
    assert.equal(browse.json().data.total, 1);
    const products = browse.json().data.products as Array<any>;

    const cola = products.find((product) => product.name === "Coca-Cola Original");
    assert.ok(cola);
    assert.equal(cola.subcategoryId, "cold-drinks-juices");
    assert.equal(cola.soldOut, false);
    assert.deepEqual(
      cola.variants.map((variant: any) => [variant.label, variant.price, variant.mrp, variant.inStock]),
      [
        ["250 ml", 2000, 2000, true],
        ["750 ml", 4200, 4500, true],
        ["2 L", 9500, 10000, false],
      ],
    );

    const sorbetResponse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=Orange%20Sorbet&sort=relevance",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(sorbetResponse.statusCode, 200, sorbetResponse.body);
    const sorbet = sorbetResponse.json().data.products.find((product: any) => product.name === "Orange Sorbet");
    assert.ok(sorbet);
    assert.equal(sorbet.soldOut, true);
    assert.deepEqual(sorbet.variants.map((variant: any) => variant.label).sort(), ["100 ml", "500 ml"]);

    const search = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=Premium%20Tea&sort=relevance&in_stock=true",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(search.statusCode, 200);
    assert.deepEqual(search.json().data.products.map((product: any) => product.name), ["Premium Tea"]);

    const priceDrops = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?price_drop=true&sort=discount",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(priceDrops.statusCode, 200);
    assert.deepEqual(priceDrops.json().data.products.map((product: any) => product.name), ["Premium Tea"]);
    assert.equal(priceDrops.json().data.facets.priceDropCount, 1);

    const detail = await app.inject({
      method: "GET",
      url: `/v1/catalog/products/${encodeURIComponent(cola.id)}`,
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(detail.statusCode, 200);
    assert.deepEqual(
      detail.json().data.product.variants.map((variant: any) => variant.id),
      cola.variants.map((variant: any) => variant.id),
    );
    assert.equal(provider.mappingCalls, 1);
    assert.ok(provider.enrichmentCalls >= 1);

    const enrichmentCallsAfterFirstImport = provider.enrichmentCalls;
    globalThis.fetch = async () => {
      throw new Error("Gemini must not be needed for a normal same-shape recurring pilot snapshot");
    };
    const recurringPreview = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/source-sku-previews`,
      payload: {
        mappingProfileId,
        parseRunId: recurringParseRunId,
        parseRunVersion: recurringParseRunVersion,
        pageSize: 100,
      },
    });
    assert.equal(recurringPreview.statusCode, 200, recurringPreview.body);
    assert.deepEqual(recurringPreview.json().summary, { total: 6144, ready: 6144, errors: 0, warnings: 0 });

    const recurring = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: recurringParseRunId,
      parseRunVersion: recurringParseRunVersion,
    });
    assert.equal(recurring.statusCode, 201, recurring.body);
    assert.deepEqual(recurring.json().summary, { total: 6144, published: 6144, unpublished: 0 });
    assert.equal(provider.mappingCalls, 1);
    assert.equal(provider.enrichmentCalls, enrichmentCallsAfterFirstImport);

    const recurringBrowse = await app.inject({ method: "GET", url: "/v1/catalog/products?search=Coca-Cola%20Original&sort=relevance", headers: CUSTOMER_HEADERS });
    assert.equal(recurringBrowse.statusCode, 200, recurringBrowse.body);
    const recurringCola = recurringBrowse.json().data.products.find((product: any) => product.name === "Coca-Cola Original");
    assert.ok(recurringCola);
    assert.deepEqual(
      recurringCola.variants.find((variant: any) => variant.label === "750 ml"),
      {
        ...cola.variants.find((variant: any) => variant.label === "750 ml"),
        price: 4300,
        displayPrice: "₹43",
        displayOriginalPrice: "₹45",
        displayDiscount: "4% OFF",
        inStock: false,
      },
    );
    const recurringTea = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=Premium%20Tea&sort=relevance",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(recurringTea.statusCode, 200, recurringTea.body);
    const recurringTeaProduct = recurringTea.json().data.products.find((product: any) => product.name === "Premium Tea");
    assert.ok(recurringTeaProduct);
    assert.equal(recurringTeaProduct.variants.find((variant: any) => variant.label === "250 g")?.price, 14000);
    assert.equal(recurringTeaProduct.variants.find((variant: any) => variant.label === "250 g")?.inStock, true);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 23 and 34: valid Source SKUs publish while identity, duplicate, money, and stock failures stay unpublished", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const partialRows = [
    ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
    ["", "8901234567891", "Pepsi 1L", "80", "72", "0"],
    ["100483", "8901234567892", "Sprite 750ml", "45", "42", "17.000"],
    ["100483", "8901234567893", "Sprite 1L", "50", "48", "14"],
    ["100484", "8901234567894", "Milk 1L", "60", "42.005", "-2"],
    ["100485", "8901234567895", "Bread 400g", "40", "38", "17.5"],
    ["100486", "8901234567896", "Curd 500g", "36", "35", "N/A"],
    ["100487", "8901234567897", "Rice 5kg", "450", "410", "--"],
    ["100488", "PLU-42", "Store-made Bread", "30", "28", "4"],
    ["100489", "8901234567898", "Tea 250g", "0", "10", "3"],
    ["100490", "8901234567899", "Coffee 250g", "-1", "10", "3"],
  ] as const;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(partialRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const publish = await publishReviewed(app, publicationPayload(mappingProfileId));

    assert.equal(publish.statusCode, 201);
    const publication = publish.json();
    assert.deepEqual(publication.summary, {
      total: 11,
      published: 2,
      unpublished: 9,
    });
    const missingIdentity = publication.rows.find(
      (row: { sourceRowNumber: number }) => row.sourceRowNumber === 3,
    );
    assert.equal(missingIdentity.status, "unpublished");
    assert.match(JSON.stringify(missingIdentity.errors), /product identifier/i);
    const duplicateRows = publication.rows.filter((row: { sourceRowNumber: number }) => row.sourceRowNumber === 4 || row.sourceRowNumber === 5);
    assert.equal(duplicateRows.length, 2);
    assert.ok(duplicateRows.every((row: { status: string; errors: unknown[] }) => row.status === "unpublished" && /duplicate/i.test(JSON.stringify(row.errors))));
    const invalidMoney = publication.rows.find((row: { sourceRowNumber: number }) => row.sourceRowNumber === 6);
    assert.equal(invalidMoney.status, "unpublished");
    assert.match(JSON.stringify(invalidMoney.errors), /selling price|stock/i);
    const invalidStock = publication.rows.find((row: { sourceRowNumber: number }) => row.sourceRowNumber === 8);
    assert.equal(invalidStock.status, "unpublished");
    assert.match(JSON.stringify(invalidStock.errors), /stock/i);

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
    assert.equal(bread.soldOut, false);
    assert.equal(bread.variants[0].price, 2800);
    assert.equal(bread.variants[0].inStock, true);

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
    const publish = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [
        { sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" },
        { sourceProductIdentity: "100488", categoryId: "grocery-kitchen" },
        { sourceProductIdentity: "100490", categoryId: "tea-coffee-milk-drinks" },
      ],
    }));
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

test("Gate X keeps price-drop filtering and facet counts server-authored", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const rows = [
    ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17", "Coca-Cola"],
    ["100488", "PLU-42", "Store-made Bread", "30", "30", "5", "Premium Bakery"],
  ] as const;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: stagedBackend(rows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const publish = await publishReviewed(app, publicationPayload(mappingProfileId));
    assert.equal(publish.statusCode, 201);

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.facets.priceDropCount, 1);

    const priceDrops = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?price_drop=true",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(priceDrops.statusCode, 200);
    assert.deepEqual(
      priceDrops.json().data.products.map((product: { name: string }) => product.name),
      ["Coca-Cola 750ml"],
    );
    assert.equal(priceDrops.json().data.facets.priceDropCount, 1);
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
    const publish = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: PARSE_RUN_ID,
      parseRunVersion: PARSE_RUN_VERSION,
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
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

test("publication fails closed when the parse projection omits snapshot ordering", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const baseBackend = stagedBackend(DEFAULT_ROWS);
  const backend = {
    ...baseBackend,
    readParseRunSummary: async () => ({
      ok: true as const,
      data: {
        parseRunId: PARSE_RUN_ID,
        version: PARSE_RUN_VERSION,
        state: "staged",
        stagedRowCount: DEFAULT_ROWS.length,
      },
    }),
  } as unknown as SourceSkuPreviewBackend;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: backend,
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const publish = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: publicationPayload(mappingProfileId),
    });
    assert.equal(publish.statusCode, 503, publish.body);
    assert.equal(publish.json().code, "contract.incompatible");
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
    const publish = await publishReviewed(app, publicationPayload(mappingProfileId));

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
    const reviewedPayload = await reviewedPublicationPayload(firstApp, payload);
    const first = await firstApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: reviewedPayload,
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
    const first = await publishReviewed(app, firstPayload);
    assert.equal(first.statusCode, 201);
    const firstPublishedRow = first.json().rows[0];
    assert.equal(firstPublishedRow.status, "published");

    globalThis.fetch = async () => {
      throw new Error("Gemini is unavailable during recurring stock sync");
    };

    const recurring = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-run-publish-2",
      parseRunVersion: PARSE_RUN_VERSION + 1,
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

test("a delayed older snapshot cannot overwrite a newer recurring catalog even when its parse version is higher", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
    createdAt?: string;
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      createdAt: "2026-08-30T01:00:00.000Z",
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"]],
    }],
    ["parse-newer-b", {
      version: 8,
      createdAt: "2026-08-30T03:00:00.000Z",
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "50.00", "49.00", "9"]],
    }],
    ["parse-delayed-a", {
      version: 99,
      createdAt: "2026-08-30T02:00:00.000Z",
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "47.00", "46.00", "3"]],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    }));
    assert.equal(first.statusCode, 201, first.body);

    const newer = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-newer-b",
      parseRunVersion: 8,
    });
    assert.equal(newer.statusCode, 201, newer.body);

    const stalePayload = await reviewedPublicationPayload(app, {
      mappingProfileId,
      parseRunId: "parse-delayed-a",
      parseRunVersion: 99,
    });
    const stale = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: stalePayload,
    });
    assert.equal(stale.statusCode, 409, stale.body);
    assert.equal(stale.json().code, "catalog.stale_snapshot");

    const browse = await app.inject({ method: "GET", url: "/v1/catalog/products", headers: CUSTOMER_HEADERS });
    assert.equal(browse.statusCode, 200, browse.body);
    assert.equal(browse.json().data.products[0].variants[0].price, 4900);
    assert.equal(browse.json().data.products[0].variants[0].source, undefined);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 25 and 45 keep a malformed-present known row Not updated while valid recurring rows continue", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      rows: [
        ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
        ["100483", "8901234567891", "Pepsi 1L", "80.00", "72.00", "9"],
        ["100484", "PLU-42", "Store-made Bread", "30.00", "28.00", "5"],
      ],
    }],
    ["parse-run-malformed-present", {
      version: PARSE_RUN_VERSION + 1,
      rows: [
        ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "40.00", "10"],
        ["100483", "8901234567891", "Pepsi 1L", "80.00", "7oops", "N/A"],
        ["100484", "PLU-42", "Store-made Bread", "30.00", "27.00", "3"],
      ],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [
        { sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" },
        { sourceProductIdentity: "100483", categoryId: "cold-drinks-juices" },
        { sourceProductIdentity: "100484", categoryId: "grocery-kitchen" },
      ],
    }));
    assert.equal(first.statusCode, 201);
    const pepsiListingId = first.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100483",
    ).listingId;

    const recurring = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-run-malformed-present",
      parseRunVersion: PARSE_RUN_VERSION + 1,
    });
    assert.equal(recurring.statusCode, 201);
    assert.deepEqual(recurring.json().summary, {
      total: 3,
      published: 2,
      unpublished: 0,
      notUpdated: 1,
    });
    const notUpdated = recurring.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100483",
    );
    assert.equal(notUpdated.status, "not_updated");
    assert.equal(notUpdated.listingId, pepsiListingId);
    assert.ok(notUpdated.errors.some((issue: { field: string }) => issue.field === "sellingPrice"));
    assert.ok(notUpdated.errors.some((issue: { field: string }) => issue.field === "stock"));

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    const cola = browse.json().data.products.find((product: { name: string }) => product.name === "Coca-Cola 750ml");
    const pepsi = browse.json().data.products.find((product: { name: string }) => product.name === "Pepsi 1L");
    const bread = browse.json().data.products.find((product: { name: string }) => product.name === "Store-made Bread");
    assert.equal(cola.variants[0].price, 4000);
    assert.equal(cola.variants[0].inStock, true);
    assert.equal(pepsi.variants[0].price, 7200);
    assert.equal(pepsi.variants[0].inStock, true);
    assert.equal(bread.variants[0].price, 2700);
    assert.equal(bread.variants[0].inStock, true);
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
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    }));
    assert.equal(first.statusCode, 201);
    const firstPublishedRow = first.json().rows[0];

    globalThis.fetch = async () => {
      throw new Error("Gemini is unavailable during recurring stock sync");
    };

    const recurring = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-run-publish-2",
      parseRunVersion: PARSE_RUN_VERSION + 1,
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

test("golden 26 immediately reuses Verified canonical metadata for a new recurring Source SKU", async () => {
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
    ["parse-run-known-gtin-new-sku", {
      version: PARSE_RUN_VERSION + 1,
      rows: [
        ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "41.00", "10"],
        ["100499", "8901234567890", "COCACOLA PET 750ML", "45.00", "40.00", "6"],
      ],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const enrichmentReviewId = await createAcceptedEnrichmentReview(
      app,
      mappingProfileId,
      PARSE_RUN_ID,
      PARSE_RUN_VERSION,
    );
    const first = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: PARSE_RUN_ID,
      parseRunVersion: PARSE_RUN_VERSION,
      enrichmentReviewId,
    });
    assert.equal(first.statusCode, 201);
    const canonicalProductId = first.json().rows[0].productId;
    const originalListingId = first.json().rows[0].listingId;
    assert.equal(first.json().rows[0].verificationState, "Verified");

    globalThis.fetch = async () => {
      throw new Error("Gemini must not be needed for a new row with a Verified GTIN");
    };
    const recurring = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-run-known-gtin-new-sku",
      parseRunVersion: PARSE_RUN_VERSION + 1,
    });
    assert.equal(recurring.statusCode, 201);
    assert.deepEqual(recurring.json().summary, { total: 2, published: 2, unpublished: 0 });
    const reused = recurring.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100499",
    );
    assert.equal(reused.status, "published");
    assert.equal(reused.verificationState, "Verified");
    assert.equal(reused.productId, canonicalProductId);
    assert.notEqual(reused.listingId, originalListingId);

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.products.length, 1);
    assert.equal(browse.json().data.products[0].id, canonicalProductId);
    assert.equal(browse.json().data.products[0].name, "Coca-Cola 750ml");
    assert.equal(browse.json().data.products[0].variants.length, 2);
    assert.doesNotMatch(JSON.stringify(browse.json()), /100499|COCACOLA PET/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 26 enriches unknown recurring GTINs while no-GTIN rows stay store-local", async () => {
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
    ["parse-run-new-enrichment", {
      version: PARSE_RUN_VERSION + 1,
      rows: [
        ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "41.00", "10"],
        ["100499", "8901234567999", "New Bottled Drink 750ml", "55.00", "50.00", "6"],
        ["100500", "PLU-500", "Store-made Lemonade", "35.00", "30.00", "4"],
      ],
    }],
    ["parse-run-reuse-enriched-gtin", {
      version: PARSE_RUN_VERSION + 2,
      rows: [
        ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "41.00", "9"],
        ["100499", "8901234567999", "New Bottled Drink 750ml", "55.00", "49.00", "5"],
        ["100500", "PLU-500", "Store-made Lemonade", "35.00", "30.00", "3"],
        ["100599", "8901234567999", "NEW BOTTLED DRINK PET 750ML", "55.00", "48.00", "2"],
      ],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    }));
    assert.equal(first.statusCode, 201);

    const pending = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-run-new-enrichment",
      parseRunVersion: PARSE_RUN_VERSION + 1,
    });
    assert.equal(pending.statusCode, 201);
    assert.deepEqual(pending.json().summary, { total: 3, published: 1, unpublished: 2 });
    for (const identity of ["100499", "100500"]) {
      const row = pending.json().rows.find(
        (candidate: { sourceProductIdentity: string }) => candidate.sourceProductIdentity === identity,
      );
      assert.equal(row.status, "unpublished");
      assert.equal(row.errors[0].code, "catalog.recurring_new_product_pending");
    }

    const enrichmentReviewId = await createAcceptedEnrichmentReview(
      app,
      mappingProfileId,
      "parse-run-new-enrichment",
      PARSE_RUN_VERSION + 1,
    );
    const enriched = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-run-new-enrichment",
      parseRunVersion: PARSE_RUN_VERSION + 1,
      enrichmentReviewId,
    });
    assert.equal(enriched.statusCode, 201);
    assert.deepEqual(enriched.json().summary, { total: 3, published: 3, unpublished: 0 });
    const canonical = enriched.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100499",
    );
    const storeLocal = enriched.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100500",
    );
    assert.equal(canonical.verificationState, "Verified");
    assert.equal(storeLocal.verificationState, undefined);
    assert.notEqual(canonical.productId, storeLocal.productId);

    globalThis.fetch = async () => {
      throw new Error("Verified recurring GTIN enrichment must be reusable without Gemini");
    };
    const reused = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-run-reuse-enriched-gtin",
      parseRunVersion: PARSE_RUN_VERSION + 2,
    });
    assert.equal(reused.statusCode, 201);
    const reusedCanonical = reused.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100599",
    );
    assert.equal(reusedCanonical.status, "published");
    assert.equal(reusedCanonical.verificationState, "Verified");
    assert.equal(reusedCanonical.productId, canonical.productId);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 27 and 45 surface a genuinely absent listing before a confirmed complete snapshot makes it unavailable", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      rows: [
        ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"],
        ["100483", "8901234567891", "Pepsi 1L", "80.00", "72.00", "9"],
        ["100484", "PLU-42", "Store-made Bread", "30.00", "28.00", "5"],
      ],
    }],
    ["parse-run-one-absent", {
      version: PARSE_RUN_VERSION + 1,
      rows: [
        ["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "40.00", "10"],
        ["100484", "PLU-42", "Store-made Bread", "30.00", "27.00", "3"],
      ],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [
        { sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" },
        { sourceProductIdentity: "100483", categoryId: "cold-drinks-juices" },
        { sourceProductIdentity: "100484", categoryId: "grocery-kitchen" },
      ],
    }));
    assert.equal(first.statusCode, 201);
    const firstRows = first.json().rows;
    const missingBefore = firstRows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "100483",
    );

    const confirmationRequired = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-one-absent",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(confirmationRequired.statusCode, 409);
    assert.equal(confirmationRequired.json().code, "catalog.recurring_disappearance_confirmation_required");
    assert.equal(confirmationRequired.json().disappearance.count, 1);
    assert.equal(confirmationRequired.json().disappearance.suspiciousMassDisappearance, false);
    assert.match(confirmationRequired.json().disappearance.consequence, /unavailable/i);
    assert.equal(typeof confirmationRequired.json().disappearance.confirmationToken, "string");

    const preview = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publication-previews`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-one-absent",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().disappearance.count, 1);
    assert.equal(preview.json().disappearance.suspiciousMassDisappearance, false);
    assert.equal(typeof preview.json().disappearance.confirmationToken, "string");

    const unchanged = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(unchanged.statusCode, 200);
    const unchangedCola = unchanged.json().data.products.find((product: { name: string }) => product.name === "Coca-Cola 750ml");
    const unchangedPepsi = unchanged.json().data.products.find((product: { name: string }) => product.name === "Pepsi 1L");
    assert.equal(unchangedCola.variants[0].price, 4200);
    assert.equal(unchangedPepsi.soldOut, false);

    const confirmed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-one-absent",
        parseRunVersion: PARSE_RUN_VERSION + 1,
        previewToken: preview.json().previewToken,
        disappearanceConfirmationToken: preview.json().disappearance.confirmationToken,
      },
    });
    assert.equal(confirmed.statusCode, 201);
    assert.equal(confirmed.json().summary.madeUnavailable, 1);
    assert.equal(confirmed.json().rows.some((row: { status: string }) => row.status === "not_updated"), false);

    const applied = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(applied.statusCode, 200);
    const appliedCola = applied.json().data.products.find((product: { name: string }) => product.name === "Coca-Cola 750ml");
    const appliedPepsi = applied.json().data.products.find((product: { name: string }) => product.name === "Pepsi 1L");
    assert.equal(appliedCola.variants[0].price, 4000);
    assert.equal(appliedPepsi.id, missingBefore.productId);
    assert.equal(appliedPepsi.variants[0].id, missingBefore.listingId);
    assert.equal(appliedPepsi.soldOut, true);
    assert.equal(appliedPepsi.variants[0].inStock, false);

    const exactRetryWithoutToken = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-one-absent",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(exactRetryWithoutToken.statusCode, 201);
    assert.deepEqual(exactRetryWithoutToken.json(), confirmed.json());
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 28 blocks suspicious mass disappearance until the stronger exact-snapshot confirmation is supplied", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const firstRows = [
    ["100481", "8901234567889", "Cola A 750ml", "45.00", "42.00", "10"],
    ["100482", "8901234567890", "Cola B 750ml", "45.00", "42.00", "10"],
    ["100483", "8901234567891", "Cola C 750ml", "45.00", "42.00", "10"],
    ["100484", "8901234567892", "Cola D 750ml", "45.00", "42.00", "10"],
    ["100485", "8901234567893", "Cola E 750ml", "45.00", "42.00", "10"],
  ] as const;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>([
    [PARSE_RUN_ID, { version: PARSE_RUN_VERSION, rows: firstRows }],
    ["parse-run-mass-disappearance", {
      version: PARSE_RUN_VERSION + 1,
      rows: [["100481", "8901234567889", "Cola A 750ml", "45.00", "40.00", "8"]],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: firstRows.map((row) => ({
        sourceProductIdentity: row[0],
        categoryId: "cold-drinks-juices",
      })),
    }));
    assert.equal(first.statusCode, 201);

    const anomaly = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-mass-disappearance",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(anomaly.statusCode, 409);
    assert.equal(anomaly.json().code, "catalog.recurring_mass_disappearance_confirmation_required");
    assert.equal(anomaly.json().disappearance.count, 4);
    assert.equal(anomaly.json().disappearance.suspiciousMassDisappearance, true);
    assert.equal(typeof anomaly.json().disappearance.confirmationToken, "string");
    assert.equal(typeof anomaly.json().disappearance.massDisappearanceConfirmationToken, "string");

    const preview = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publication-previews`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-mass-disappearance",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(preview.statusCode, 200, preview.body);
    assert.equal(preview.json().disappearance.count, 4);
    assert.equal(preview.json().disappearance.suspiciousMassDisappearance, true);
    assert.equal(typeof preview.json().disappearance.confirmationToken, "string");
    assert.equal(typeof preview.json().disappearance.massDisappearanceConfirmationToken, "string");

    const ordinaryConfirmationOnly = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-mass-disappearance",
        parseRunVersion: PARSE_RUN_VERSION + 1,
        previewToken: preview.json().previewToken,
        disappearanceConfirmationToken: preview.json().disappearance.confirmationToken,
      },
    });
    assert.equal(ordinaryConfirmationOnly.statusCode, 409);
    assert.equal(ordinaryConfirmationOnly.json().code, "catalog.recurring_mass_disappearance_confirmation_required");

    const unchanged = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?in_stock=true",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(unchanged.statusCode, 200);
    assert.equal(unchanged.json().data.products.length, 5);

    const confirmed = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-mass-disappearance",
        parseRunVersion: PARSE_RUN_VERSION + 1,
        previewToken: preview.json().previewToken,
        disappearanceConfirmationToken: preview.json().disappearance.confirmationToken,
        massDisappearanceConfirmationToken: preview.json().disappearance.massDisappearanceConfirmationToken,
      },
    });
    assert.equal(confirmed.statusCode, 201);
    assert.equal(confirmed.json().summary.madeUnavailable, 4);

    const applied = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?in_stock=true",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(applied.statusCode, 200);
    assert.equal(applied.json().data.products.length, 1);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 30 material mapped-column drift requires a fresh deterministic Gemini and human mapping confirmation", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const driftedHeaders = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "ONHAND", "BRAND"] as const;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
    sourceColumns?: readonly string[];
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17", "Coca-Cola"]],
    }],
    ["parse-run-drifted-stock-header", {
      version: PARSE_RUN_VERSION + 1,
      sourceColumns: driftedHeaders,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "40.00", "8", "Coca-Cola"]],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    }));
    assert.equal(first.statusCode, 201);

    const drifted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-drifted-stock-header",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(drifted.statusCode, 409);
    assert.equal(drifted.json().code, "mapping.profile_drift_requires_review");
    assert.equal(drifted.json().mappingReviewRequired, true);

    const unchanged = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(unchanged.statusCode, 200);
    assert.equal(unchanged.json().data.products[0].variants[0].price, 4200);
    assert.equal(unchanged.json().data.products[0].variants[0].source, undefined);

    const proposal = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/mapping-profile-proposals`,
      payload: {
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: driftedHeaders,
        rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "40.00", "8", "Coca-Cola"]],
      },
    });
    assert.equal(proposal.statusCode, 201, proposal.body);
    const onHand = proposal.json().mappingRows.find((row: { sourceHeader: string }) => row.sourceHeader === "ONHAND");
    assert.equal(onHand.suggestedField, null);
    assert.equal(onHand.providerSuggestedField, "stock_quantity");
    assert.equal(onHand.needsReview, true);

    const rejectedWithoutHuman = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/mapping-profiles`,
      payload: {
        proposalId: proposal.json().proposalId,
        humanConfirmed: false,
        sourceProductIdentity: "ITEMCODE",
        mappings: driftedHeaders.map((sourceHeader) => ({
          sourceHeader,
          targetField: sourceHeader === "ONHAND"
            ? "stock_quantity"
            : TARGETS[HEADERS.indexOf(sourceHeader as (typeof HEADERS)[number])],
        })),
      },
    });
    assert.equal(rejectedWithoutHuman.statusCode, 400);
    assert.equal(rejectedWithoutHuman.json().code, "mapping.human_confirmation_required");

    const remapped = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/mapping-profiles`,
      payload: {
        proposalId: proposal.json().proposalId,
        humanConfirmed: true,
        sourceProductIdentity: "ITEMCODE",
        mappings: driftedHeaders.map((sourceHeader) => ({
          sourceHeader,
          targetField: sourceHeader === "ONHAND"
            ? "stock_quantity"
            : TARGETS[HEADERS.indexOf(sourceHeader as (typeof HEADERS)[number])],
        })),
      },
    });
    assert.equal(remapped.statusCode, 201, remapped.body);
    assert.notEqual(remapped.json().mappingProfileId, mappingProfileId);

    const applied = await publishReviewed(app, {
      mappingProfileId: remapped.json().mappingProfileId,
      parseRunId: "parse-run-drifted-stock-header",
      parseRunVersion: PARSE_RUN_VERSION + 1,
    });
    assert.equal(applied.statusCode, 201, applied.body);
    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.json().data.products[0].variants[0].price, 4000);
    assert.equal(browse.json().data.products[0].variants[0].inStock, true);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("recurring publication rejects the same headers when the authoritative header row changed", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
    firstDataRowNumber?: number;
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17", "Coca-Cola"]],
    }],
    ["parse-run-header-row-drift", {
      version: PARSE_RUN_VERSION + 1,
      firstDataRowNumber: 6,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "40.00", "8", "Coca-Cola"]],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    }));
    assert.equal(first.statusCode, 201);

    const drifted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-header-row-drift",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(drifted.statusCode, 409);
    assert.equal(drifted.json().code, "mapping.profile_drift_requires_review");
    assert.equal(drifted.json().mappingReviewRequired, true);

    const unchanged = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(unchanged.statusCode, 200);
    assert.equal(unchanged.json().data.products[0].variants[0].price, 4200);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("golden 31 ignores an added irrelevant column while rebinding mapped columns by current header", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const recurringHeaders = ["ITEMCODE", "COMMENT", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK", "BRAND"] as const;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
    sourceColumns?: readonly string[];
  }>>([
    [PARSE_RUN_ID, {
      version: PARSE_RUN_VERSION,
      rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17", "Coca-Cola"]],
    }],
    ["parse-run-extra-irrelevant-column", {
      version: PARSE_RUN_VERSION + 1,
      sourceColumns: recurringHeaders,
      rows: [["100482", "promo-only", "8901234567890", "COCACOLA PET 750ML", "45.00", "40.00", "6", "Coca-Cola"]],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    }));
    assert.equal(first.statusCode, 201);

    globalThis.fetch = async () => {
      throw new Error("an irrelevant added column must not reopen Gemini mapping review");
    };
    const recurring = await publishReviewed(app, {
      mappingProfileId,
      parseRunId: "parse-run-extra-irrelevant-column",
      parseRunVersion: PARSE_RUN_VERSION + 1,
    });
    assert.equal(recurring.statusCode, 201, recurring.body);
    assert.deepEqual(recurring.json().summary, { total: 1, published: 1, unpublished: 0 });

    const browse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(browse.statusCode, 200);
    assert.equal(browse.json().data.products[0].name, "Coca-Cola 750ml");
    assert.equal(browse.json().data.products[0].variants[0].price, 4000);
    assert.equal(browse.json().data.products[0].variants[0].mrp, 4500);
    assert.equal(browse.json().data.products[0].variants[0].inStock, true);
    assert.doesNotMatch(JSON.stringify(browse.json()), /promo-only|COCACOLA PET/);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("material recurring commerce type drift reopens Mapping Profile review instead of treating every row as malformed", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const baselineRows = [
    ["100481", "8901234567889", "Cola A", "45.00", "42.00", "10", "Brand"],
    ["100482", "8901234567890", "Cola B", "45.00", "42.00", "10", "Brand"],
    ["100483", "8901234567891", "Cola C", "45.00", "42.00", "10", "Brand"],
    ["100484", "8901234567892", "Cola D", "45.00", "42.00", "10", "Brand"],
  ] as const;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>([
    [PARSE_RUN_ID, { version: PARSE_RUN_VERSION, rows: baselineRows }],
    ["parse-run-stock-type-drift", {
      version: PARSE_RUN_VERSION + 1,
      rows: [
        ["100481", "8901234567889", "Cola A", "45.00", "42.00", "plenty", "Brand"],
        ["100482", "8901234567890", "Cola B", "45.00", "42.00", "none", "Brand"],
        ["100483", "8901234567891", "Cola C", "45.00", "42.00", "unknown", "Brand"],
        ["100484", "8901234567892", "Cola D", "45.00", "42.00", "few", "Brand"],
      ],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: baselineRows.map((row) => ({
        sourceProductIdentity: row[0],
        categoryId: "cold-drinks-juices",
      })),
    }));
    assert.equal(first.statusCode, 201);

    const drifted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-stock-type-drift",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(drifted.statusCode, 409);
    assert.equal(drifted.json().code, "mapping.profile_drift_requires_review");

    const unchanged = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?in_stock=true",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(unchanged.statusCode, 200);
    assert.equal(unchanged.json().data.products.length, 4);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    await app.close();
  }
});

test("material recurring source-identity drift reopens Mapping Profile review before disappearance logic", async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const baselineRows = [
    ["100481", "8901234567889", "Cola A", "45.00", "42.00", "10", "Brand"],
    ["100482", "8901234567890", "Cola B", "45.00", "42.00", "10", "Brand"],
    ["100483", "8901234567891", "Cola C", "45.00", "42.00", "10", "Brand"],
    ["100484", "8901234567892", "Cola D", "45.00", "42.00", "10", "Brand"],
  ] as const;
  const recurringRows = new Map<string, Readonly<{
    version: number;
    rows: readonly (readonly string[])[];
  }>>([
    [PARSE_RUN_ID, { version: PARSE_RUN_VERSION, rows: baselineRows }],
    ["parse-run-identity-drift", {
      version: PARSE_RUN_VERSION + 1,
      rows: [
        ["", "8901234567889", "Cola A", "45.00", "40.00", "8", "Brand"],
        ["", "8901234567890", "Cola B", "45.00", "40.00", "8", "Brand"],
        ["", "8901234567891", "Cola C", "45.00", "40.00", "8", "Brand"],
        ["", "8901234567892", "Cola D", "45.00", "40.00", "8", "Brand"],
      ],
    }],
  ]);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(recurringRows),
  });

  try {
    const mappingProfileId = await createConfirmedProfile(app);
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: baselineRows.map((row) => ({
        sourceProductIdentity: row[0],
        categoryId: "cold-drinks-juices",
      })),
    }));
    assert.equal(first.statusCode, 201);

    const drifted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: {
        mappingProfileId,
        parseRunId: "parse-run-identity-drift",
        parseRunVersion: PARSE_RUN_VERSION + 1,
      },
    });
    assert.equal(drifted.statusCode, 409);
    assert.equal(drifted.json().code, "mapping.profile_drift_requires_review");

    const unchanged = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?in_stock=true",
      headers: CUSTOMER_HEADERS,
    });
    assert.equal(unchanged.statusCode, 200);
    assert.equal(unchanged.json().data.products.length, 4);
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
    const first = await publishReviewed(app, publicationPayload(mappingProfileId, {
      presentations: [{ sourceProductIdentity: "100482", categoryId: "cold-drinks-juices" }],
    }));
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
    const reviewedRequests = await Promise.all(requests.map((payload) => reviewedPublicationPayload(app, payload)));
    const responses = await Promise.all(reviewedRequests.map((payload) => app.inject({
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


test("Postgres recurring replacement persists a newly Verified GTIN for reuse by another store", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const runToken = `${process.pid}-${Date.now()}`;
  const firstScope = { storeId: `store-pg-recurring-a-${runToken}`, outletId: `outlet-pg-recurring-a-${runToken}` };
  const secondScope = { storeId: `store-pg-recurring-b-${runToken}`, outletId: `outlet-pg-recurring-b-${runToken}` };
  const firstOperatorScope = `/api/v1/stores/${firstScope.storeId}/outlets/${firstScope.outletId}/operator`;
  const secondOperatorScope = `/api/v1/stores/${secondScope.storeId}/outlets/${secondScope.outletId}/operator`;
  const gtinSeed = Date.now() % 1_000_000_000;
  const seedGtin = testGtin13(`890${String(gtinSeed).padStart(9, "0")}`);
  const recurringGtin = testGtin13(`890${String((gtinSeed + 1) % 1_000_000_000).padStart(9, "0")}`);
  const firstSnapshots = new Map<string, Readonly<{ version: number; rows: readonly (readonly string[])[] }>>([
    ["parse-pg-recurring-seed", {
      version: 1,
      rows: [["pg-seed", seedGtin, "Seed Cola 750ml", "45.00", "42.00", "10", "Seed Brand"]],
    }],
    ["parse-pg-recurring-new", {
      version: 2,
      rows: [
        ["pg-seed", seedGtin, "Seed Cola 750ml", "45.00", "40.00", "8", "Seed Brand"],
        ["pg-new", recurringGtin, "Recurring Verified Drink 1L", "80.00", "75.00", "3", "New Brand"],
      ],
    }],
  ]);
  const firstApp = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(firstSnapshots, firstScope),
    catalogState: createPostgresCatalogState(TEST_DATABASE_URL),
  });
  let secondApp: ReturnType<typeof buildApp> | null = null;

  try {
    const firstProfile = await createConfirmedProfile(firstApp, firstOperatorScope);
    const seeded = await publishReviewed(firstApp, {
      mappingProfileId: firstProfile,
      parseRunId: "parse-pg-recurring-seed",
      parseRunVersion: 1,
      presentations: [{ sourceProductIdentity: "pg-seed", categoryId: "cold-drinks-juices" }],
    }, firstOperatorScope);
    assert.equal(seeded.statusCode, 201, seeded.body);

    const enrichmentReviewId = await createAcceptedEnrichmentReview(
      firstApp,
      firstProfile,
      "parse-pg-recurring-new",
      2,
      firstOperatorScope,
    );
    const recurring = await publishReviewed(firstApp, {
      mappingProfileId: firstProfile,
      parseRunId: "parse-pg-recurring-new",
      parseRunVersion: 2,
      enrichmentReviewId,
    }, firstOperatorScope);
    assert.equal(recurring.statusCode, 201, recurring.body);
    const verified = recurring.json().rows.find(
      (row: { sourceProductIdentity: string }) => row.sourceProductIdentity === "pg-new",
    );
    assert.equal(verified?.verificationState, "Verified");
    assert.equal(verified?.status, "published");

    await firstApp.close();

    const secondSnapshots = new Map<string, Readonly<{ version: number; rows: readonly (readonly string[])[] }>>([
      ["parse-pg-reuse", {
        version: 1,
        rows: [["other-store-sku", recurringGtin, "Recurring Verified Drink 1L", "80.00", "74.00", "5", "New Brand"]],
      }],
    ]);
    secondApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: recurringStagedBackend(secondSnapshots, secondScope),
      catalogState: createPostgresCatalogState(TEST_DATABASE_URL),
    });
    const secondProfile = await createConfirmedProfile(secondApp, secondOperatorScope);
    const reused = await publishReviewed(secondApp, {
      mappingProfileId: secondProfile,
      parseRunId: "parse-pg-reuse",
      parseRunVersion: 1,
      presentations: [],
    }, secondOperatorScope);
    assert.equal(reused.statusCode, 201, reused.body);
    assert.equal(reused.json().rows[0].status, "published");
    assert.equal(reused.json().rows[0].verificationState, "Verified");
    assert.equal(reused.json().rows[0].productId, verified.productId);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (secondApp) await secondApp.close();
    else await firstApp.close().catch(() => {});
  }
});

test("a confirmed Mapping Profile survives API restart and powers a new Postgres-backed recurring snapshot", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const provider = stubGemini();
  const originalFetch = globalThis.fetch;
  globalThis.fetch = provider.fetch;
  const runToken = `${process.pid}-${Date.now()}`;
  const scope = { storeId: `store-pg-profile-${runToken}`, outletId: `outlet-pg-profile-${runToken}` };
  const operatorScope = `/api/v1/stores/${scope.storeId}/outlets/${scope.outletId}/operator`;
  const customerHeaders = {
    "x-zapna-store-id": scope.storeId,
    "x-zapna-outlet-id": scope.outletId,
  };
  const gtin = testGtin13(`890${String(Date.now() % 1_000_000_000).padStart(9, "0")}`);
  const initialSnapshots = new Map<string, Readonly<{ version: number; rows: readonly (readonly string[])[] }>>([
    ["parse-pg-profile-initial", {
      version: 1,
      rows: [["pg-profile-sku", gtin, "Restart Cola 750ml", "45.00", "42.00", "10", "Restart Brand"]],
    }],
  ]);
  const firstApp = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    sourceSkuPreviewBackend: recurringStagedBackend(initialSnapshots, scope),
    catalogState: createPostgresCatalogState(TEST_DATABASE_URL),
  });
  let firstClosed = false;
  let secondApp: ReturnType<typeof buildApp> | null = null;

  try {
    const mappingProfileId = await createConfirmedProfile(firstApp, operatorScope);
    const first = await publishReviewed(firstApp, {
      mappingProfileId,
      parseRunId: "parse-pg-profile-initial",
      parseRunVersion: 1,
      presentations: [{ sourceProductIdentity: "pg-profile-sku", categoryId: "cold-drinks-juices" }],
    }, operatorScope);
    assert.equal(first.statusCode, 201, first.body);
    const firstRow = first.json().rows[0];

    await firstApp.close();
    firstClosed = true;

    globalThis.fetch = async () => {
      throw new Error("Recurring publication after restart must reuse the durable Mapping Profile without Gemini");
    };
    const recurringSnapshots = new Map<string, Readonly<{ version: number; rows: readonly (readonly string[])[] }>>([
      ["parse-pg-profile-recurring", {
        version: 2,
        rows: [["pg-profile-sku", gtin, "Restart Cola 750ml", "45.00", "39.00", "4", "Restart Brand"]],
      }],
    ]);
    secondApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      sourceSkuPreviewBackend: recurringStagedBackend(recurringSnapshots, scope),
      catalogState: createPostgresCatalogState(TEST_DATABASE_URL),
    });

    const readBack = await secondApp.inject({
      method: "GET",
      url: `${operatorScope}/mapping-profiles/${mappingProfileId}`,
    });
    assert.equal(readBack.statusCode, 200, readBack.body);
    assert.equal(readBack.json().mappingProfileId, mappingProfileId);

    const recurring = await publishReviewed(secondApp, {
      mappingProfileId,
      parseRunId: "parse-pg-profile-recurring",
      parseRunVersion: 2,
    }, operatorScope);
    assert.equal(recurring.statusCode, 201, recurring.body);
    assert.equal(recurring.json().rows[0].productId, firstRow.productId);
    assert.equal(recurring.json().rows[0].listingId, firstRow.listingId);

    const browse = await secondApp.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: customerHeaders,
    });
    assert.equal(browse.statusCode, 200, browse.body);
    assert.equal(browse.json().data.products[0].id, firstRow.productId);
    assert.equal(browse.json().data.products[0].variants[0].id, firstRow.listingId);
    assert.equal(browse.json().data.products[0].variants[0].price, 3900);
    assert.equal(browse.json().data.products[0].variants[0].inStock, true);
  } finally {
    globalThis.fetch = originalFetch;
    provider.restoreEnvironment();
    if (secondApp) await secondApp.close();
    else if (!firstClosed) await firstApp.close();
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
    const reviewedPayload = await reviewedPublicationPayload(firstApp, payload);
    const first = await firstApp.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications`,
      payload: reviewedPayload,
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

async function reviewedPublicationPayload(
  app: ReturnType<typeof buildApp>,
  payload: Readonly<Record<string, unknown>>,
  operatorScope = OPERATOR_SCOPE,
): Promise<Record<string, unknown>> {
  const preview = await app.inject({
    method: "POST",
    url: `${operatorScope}/catalog-publication-previews`,
    payload,
  });
  assert.equal(preview.statusCode, 200, preview.body);
  assert.match(preview.json().previewToken, /^[0-9a-f]{64}$/);
  return { ...payload, previewToken: preview.json().previewToken };
}

async function publishReviewed(
  app: ReturnType<typeof buildApp>,
  payload: Readonly<Record<string, unknown>>,
  operatorScope = OPERATOR_SCOPE,
) {
  const reviewedPayload = await reviewedPublicationPayload(app, payload, operatorScope);
  return app.inject({
    method: "POST",
    url: `${operatorScope}/catalog-publications`,
    payload: reviewedPayload,
  });
}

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
          createdAt: "2026-08-30T00:00:00.000Z",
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
            sourceColumns: HEADERS,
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
    sourceColumns?: readonly string[];
    firstDataRowNumber?: number;
    createdAt?: string;
  }>>,
  scope: Readonly<{ storeId: string; outletId: string }> = { storeId: "store-1", outletId: "outlet-1" },
): SourceSkuPreviewBackend {
  return {
    readParseRunSummary: async ({ parseRunId, storeId, outletId }) => {
      assert.equal(storeId, scope.storeId);
      assert.equal(outletId, scope.outletId);
      const snapshot = snapshots.get(parseRunId);
      assert.ok(snapshot, `unexpected parse run ${parseRunId}`);
      return {
        ok: true,
        data: {
          parseRunId,
          version: snapshot.version,
          state: "staged",
          stagedRowCount: snapshot.rows.length,
          createdAt: snapshot.createdAt ?? new Date(Date.UTC(2026, 7, 30, 0, 0, snapshot.version)).toISOString(),
        },
      };
    },
    listParseRows: async ({ parseRunId, storeId, outletId, pageSize, cursor }) => {
      assert.equal(storeId, scope.storeId);
      assert.equal(outletId, scope.outletId);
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
            sourceColumns: snapshot.sourceColumns ?? HEADERS,
            rowNumber: (snapshot.firstDataRowNumber ?? 2) + index,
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
    readProduct: (storeId, outletId, productId) => state.readProduct(storeId, outletId, productId),
    readMappingProfile: (mappingProfileId) => state.readMappingProfile(mappingProfileId),
    saveMappingProfile: (record) => state.saveMappingProfile(record),
    readCanonicalVariants: (gtins) => state.readCanonicalVariants(gtins),
    publishFirstScope: (storeId, outletId, record, decisions) =>
      state.publishFirstScope(storeId, outletId, record, decisions),
    async replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record, decisions) {
      arrivals += 1;
      if (arrivals === 2) release();
      await bothArrived;
      return state.replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record, decisions);
    },
    close: () => state.close(),
  };
}

function stubPilotGemini(pilotHeaders: readonly string[]): {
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
  const mappingTargets = new Map<string, string | null>([
    ["Slno", null],
    ["Item Code", "item_code"],
    ["Commodity/Item", "display_name"],
    ["MRP", "mrp_paise"],
    ["Tx%", null],
    ["Quantity", "stock_quantity"],
    ["Rate", "selling_price_paise"],
    ["Stk. Value", null],
  ]);

  return {
    get mappingCalls() { return mappingCalls; },
    get enrichmentCalls() { return enrichmentCalls; },
    fetch: async (_input, init) => {
      const request = typeof init?.body === "string" ? JSON.parse(init.body) as {
        contents?: readonly { parts?: readonly { text?: string }[] }[];
      } : {};
      const providerInput = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as {
        headers?: readonly string[];
        products?: readonly { productRef: string; sourceName: string }[];
      };
      let responseText: string;
      if (Array.isArray(providerInput.headers)) {
        mappingCalls += 1;
        assert.deepEqual(providerInput.headers, pilotHeaders);
        responseText = JSON.stringify({
          mappings: pilotHeaders.map((sourceHeader) => ({
            sourceHeader,
            targetField: mappingTargets.get(sourceHeader) ?? null,
            confidence: sourceHeader === "Rate" || sourceHeader === "Quantity" || sourceHeader === "Commodity/Item" ? 0.9 : 0.99,
            explanation: "The sampled pilot export shape supports this operator-reviewable mapping.",
          })),
          uncertainties: ["Commodity/Item", "Quantity", "Rate"],
        });
      } else {
        enrichmentCalls += 1;
        const products = providerInput.products ?? [];
        const refByName = new Map(products.map((product) => [product.sourceName, product.productRef] as const));
        const ref = (name: string) => {
          const value = refByName.get(name);
          assert.ok(value, `pilot enrichment input omitted ${name}`);
          return value;
        };
        const categoryFor = (name: string) => {
          if (name.startsWith("Coca-Cola")) return "cold-drinks-juices";
          if (name.startsWith("Orange Sorbet")) return "ice-creams-frozen-desserts";
          if (name.startsWith("Premium Tea")) return "tea-coffee-milk-drinks";
          return "grocery-kitchen";
        };
        const namedFamilyMembers = new Set([
          "Coca-Cola Original 750 ml",
          "Coca-Cola Original 2 L",
          "Coca-Cola Original 250 ml",
          "Store-made Wheat Bread 400 g",
          "Orange Sorbet 100 ml",
          "Orange Sorbet 500 ml",
          "Premium Tea 250 g",
          "Premium Tea 500 g",
        ]);
        responseText = JSON.stringify({
          names: products.map((product) => ({
            productRef: product.productRef,
            displayName: product.sourceName,
            confidence: 0.99,
          })),
          sourceCategories: [],
          individualCategories: products.map((product) => ({
            productRef: product.productRef,
            categoryId: categoryFor(product.sourceName),
            confidence: 0.99,
          })),
          families: [
            {
              displayName: "Coca-Cola Original",
              confidence: 0.99,
              members: [
                { productRef: ref("Coca-Cola Original 750 ml"), variantLabel: "750 ml" },
                { productRef: ref("Coca-Cola Original 2 L"), variantLabel: "2 L" },
                { productRef: ref("Coca-Cola Original 250 ml"), variantLabel: "250 ml" },
              ],
            },
            {
              displayName: "Store-made Wheat Bread",
              confidence: 0.99,
              members: [{ productRef: ref("Store-made Wheat Bread 400 g"), variantLabel: "400 g" }],
            },
            {
              displayName: "Orange Sorbet",
              confidence: 0.99,
              members: [
                { productRef: ref("Orange Sorbet 100 ml"), variantLabel: "100 ml" },
                { productRef: ref("Orange Sorbet 500 ml"), variantLabel: "500 ml" },
              ],
            },
            {
              displayName: "Premium Tea",
              confidence: 0.99,
              members: [
                { productRef: ref("Premium Tea 250 g"), variantLabel: "250 g" },
                { productRef: ref("Premium Tea 500 g"), variantLabel: "500 g" },
              ],
            },
            ...products
              .filter((product) => !namedFamilyMembers.has(product.sourceName))
              .map((product) => ({
                displayName: product.sourceName,
                confidence: 0.99,
                members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
              })),
          ],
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

function stubGemini(): {
  fetch: typeof globalThis.fetch;
  restoreEnvironment(): void;
} {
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
          products?: readonly { productRef: string; sourceName: string }[];
        };
        const products = providerInput.products ?? [];
        responseText = JSON.stringify({
          names: products.map((product) => ({
            productRef: product.productRef,
            displayName: product.sourceName,
            confidence: 0.99,
          })),
          sourceCategories: [],
          individualCategories: products.map((product) => ({
            productRef: product.productRef,
            categoryId: "cold-drinks-juices",
            confidence: 0.99,
          })),
          families: products.map((product) => ({
            displayName: product.sourceName,
            confidence: 0.99,
            members: [{ productRef: product.productRef, variantLabel: product.sourceName }],
          })),
        });
      } else {
        const providerInput = JSON.parse(request.contents?.[0]?.parts?.[0]?.text ?? "{}") as {
          headers?: readonly string[];
        };
        const providerHeaders = providerInput.headers ?? HEADERS;
        const targetByHeader = new Map(HEADERS.map((sourceHeader, index) => [sourceHeader, TARGETS[index]]));
        responseText = JSON.stringify({
          mappings: providerHeaders.map((sourceHeader) => ({
            sourceHeader,
            targetField: sourceHeader === "ONHAND"
              ? "stock_quantity"
              : targetByHeader.get(sourceHeader) ?? null,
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

function testGtin13(prefix12: string): string {
  assert.match(prefix12, /^\d{12}$/);
  let sum = 0;
  for (let index = prefix12.length - 1, weight = 3; index >= 0; index -= 1, weight = weight === 3 ? 1 : 3) {
    sum += Number(prefix12[index]) * weight;
  }
  return `${prefix12}${(10 - (sum % 10)) % 10}`;
}

async function createAcceptedEnrichmentReview(
  app: ReturnType<typeof buildApp>,
  mappingProfileId: string,
  parseRunId: string,
  parseRunVersion: number,
  operatorScope = OPERATOR_SCOPE,
): Promise<string> {
  const proposal = await app.inject({
    method: "POST",
    url: `${operatorScope}/catalog-enrichment-proposals`,
    payload: { mappingProfileId, parseRunId, parseRunVersion },
  });
  assert.equal(proposal.statusCode, 201, proposal.body);
  const accepted = await app.inject({
    method: "POST",
    url: `${operatorScope}/catalog-enrichment-proposals/${proposal.json().proposalId}/accept-ready`,
    payload: { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
  });
  assert.equal(accepted.statusCode, 201, accepted.body);
  return accepted.json().enrichmentReviewId as string;
}

async function createConfirmedProfile(
  app: ReturnType<typeof buildApp>,
  operatorScope = OPERATOR_SCOPE,
): Promise<string> {
  const proposalResponse = await app.inject({
    method: "POST",
    url: `${operatorScope}/mapping-profile-proposals`,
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
    url: `${operatorScope}/mapping-profiles`,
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
