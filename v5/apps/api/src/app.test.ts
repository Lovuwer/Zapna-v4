import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, createCatalogState } from "./app.js";
import { createTestCustomerCatalogState } from "./customer-catalog.test-fixtures.js";

const PILOT_SCOPE_HEADERS = {
  "x-zapna-store-id": "store:pilot",
  "x-zapna-outlet-id": "outlet:pilot",
};

const SECONDARY_SCOPE_HEADERS = {
  "x-zapna-store-id": "store:secondary",
  "x-zapna-outlet-id": "outlet:secondary",
};

async function withApp<T>(run: (app: ReturnType<typeof buildApp>) => Promise<T>): Promise<T> {
  const app = buildApp({ catalogState: await createTestCustomerCatalogState() });
  try {
    return await run(app);
  } finally {
    await app.close();
  }
}

test("health reports the v5 API as ready", async () => {
  await withApp(async (app) => {
    const response = await app.inject({ method: "GET", url: "/health" });

    assert.equal(response.statusCode, 200);
    assert.deepEqual(response.json(), {
      status: "ok",
      service: "zapna-v5-api",
    });
  });
});


test("brand facets deduplicate with the same case-folding used by filtering", async () => {
  const catalogState = createCatalogState();
  await catalogState.publishFirstScope("store:case", "outlet:case", {
    publicationKey: "case-brands",
    products: [
      { id: "p1", name: "Cola A", images: [], categoryId: "snacks-drinks", etaMins: 0, brand: "Coca-Cola", variants: [{ id: "v1", label: "1", price: 100, mrp: 100, displayPrice: "Rs 1", unitLabel: "1", inStock: true }] },
      { id: "p2", name: "Cola B", images: [], categoryId: "snacks-drinks", etaMins: 0, brand: "coca-cola", variants: [{ id: "v2", label: "1", price: 100, mrp: 100, displayPrice: "Rs 1", unitLabel: "1", inStock: true }] },
    ],
    result: { summary: { total: 2, published: 2, unpublished: 0 }, rows: [] },
  });
  const app = buildApp({ catalogState });
  try {
    const response = await app.inject({ method: "GET", url: "/v1/catalog/products", headers: { "x-zapna-store-id": "store:case", "x-zapna-outlet-id": "outlet:case" } });
    assert.equal(response.statusCode, 200);
    assert.deepEqual(response.json().data.facets.brands, [{ value: "Coca-Cola", label: "Coca-Cola", count: 2 }]);
  } finally { await app.close(); }
});

test("customer catalog requires a server-recognized store and outlet scope", async () => {
  await withApp(async (app) => {
    const missing = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
    });
    assert.equal(missing.statusCode, 400);
    assert.equal(missing.json().error.code, "catalog_scope_required");

    const unknown = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: {
        "x-zapna-store-id": "store:pilot",
        "x-zapna-outlet-id": "outlet:not-pilot",
      },
    });
    assert.equal(unknown.statusCode, 404);
    assert.equal(unknown.json().error.code, "catalog_scope_not_found");

    const duplicated = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: {
        "x-zapna-store-id": ["store:pilot", "store:secondary"],
        "x-zapna-outlet-id": "outlet:pilot",
      },
    });
    assert.equal(duplicated.statusCode, 400);
    assert.equal(duplicated.json().error.code, "catalog_scope_required");

    const detailWithoutScope = await app.inject({
      method: "GET",
      url: "/v1/catalog/products/product%3Acoca-cola-original",
    });
    assert.equal(detailWithoutScope.statusCode, 400);
    assert.equal(detailWithoutScope.json().error.code, "catalog_scope_required");

    const detailWithUnknownScope = await app.inject({
      method: "GET",
      url: "/v1/catalog/products/product%3Acoca-cola-original",
      headers: {
        "x-zapna-store-id": "store:not-pilot",
        "x-zapna-outlet-id": "outlet:pilot",
      },
    });
    assert.equal(detailWithUnknownScope.statusCode, 404);
    assert.equal(detailWithUnknownScope.json().error.code, "catalog_scope_not_found");
  });
});

test("customer catalog never falls back to demo products when persistence has no catalog", async () => {
  const app = buildApp();
  try {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: PILOT_SCOPE_HEADERS,
    });
    assert.equal(response.statusCode, 404);
    assert.equal(response.json().error.code, "catalog_scope_not_found");
    assert.doesNotMatch(response.body, /product:coca-cola-original/);
  } finally {
    await app.close();
  }
});

test("customer catalog serves one Product family with multiple exact sellable Variants", async () => {
  await withApp(async (app) => {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?category_id=cold-drinks-juices",
      headers: PILOT_SCOPE_HEADERS,
    });

    assert.equal(response.statusCode, 200);
    const payload = response.json();
    assert.equal(payload.data.products.length, 1);

    const product = payload.data.products[0];
    assert.equal(product.id, "product:coca-cola-original");
    assert.equal(product.name, "Coca-Cola Original Taste");
    assert.deepEqual(
      product.variants.map((variant: { id: string }) => variant.id),
      [
        "listing:coca-cola-original:250ml",
        "listing:coca-cola-original:750ml",
        "listing:coca-cola-original:2l",
      ],
    );
    assert.equal(product.variants[0].label, "250 ml");
    assert.equal(product.variants[0].inStock, true);
    assert.notEqual(product.id, product.variants[0].id);
  });
});

test("customer catalog uses the canonical Ice Creams taxonomy at the public HTTP seam", async () => {
  await withApp(async (app) => {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?category_id=ice-creams-frozen-desserts",
      headers: PILOT_SCOPE_HEADERS,
    });

    assert.equal(response.statusCode, 200);
    const products = response.json().data.products;
    assert.equal(products.length, 1);
    assert.equal(products[0].id, "product:orange-sorbet");
    assert.equal(products[0].categoryId, "ice-creams-frozen-desserts");
    assert.equal(products[0].subcategoryId, undefined);
  });
});

test("customer catalog rejects repeated scalar filters instead of throwing", async () => {
  await withApp(async (app) => {
    const repeatedCategory = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?category_id=cold-drinks-juices&category_id=sweet-corner",
      headers: PILOT_SCOPE_HEADERS,
    });
    assert.equal(repeatedCategory.statusCode, 400);
    assert.equal(repeatedCategory.json().error.code, "invalid_catalog_query");

    const repeatedSearch = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?search=coke&search=sorbet",
      headers: PILOT_SCOPE_HEADERS,
    });
    assert.equal(repeatedSearch.statusCode, 400);
    assert.equal(repeatedSearch.json().error.code, "invalid_catalog_query");
  });
});

test("discount recommendations apply stock and cart exclusions before the page limit", async () => {
  const catalogState = createCatalogState();
  const products = Array.from({ length: 11 }, (_, index) => ({
    id: `product:deal-${index}`,
    name: `Deal ${index}`,
    images: [],
    categoryId: "snacks-drinks",
    etaMins: 0,
    variants: [{
      id: `listing:deal-${index}`,
      label: "1 pack",
      price: 100 + index,
      mrp: 1000,
      displayPrice: `Rs ${100 + index}`,
      displayOriginalPrice: "Rs 1000",
      displayDiscount: `${90 - index}% OFF`,
      unitLabel: "1 pack",
      inStock: index !== 0,
      packBaseQuantity: 1,
    }],
  }));
  await catalogState.publishFirstScope("store:deals", "outlet:deals", {
    publicationKey: "deal-recommendations",
    products,
    result: { summary: { total: products.length, published: products.length, unpublished: 0 }, rows: [] },
  });
  const app = buildApp({ catalogState });
  try {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?price_drop=true&in_stock=true&sort=discount&limit=8&exclude_product_id=product%3Adeal-1&exclude_product_id=product%3Adeal-2",
      headers: {
        "x-zapna-store-id": "store:deals",
        "x-zapna-outlet-id": "outlet:deals",
      },
    });

    assert.equal(response.statusCode, 200, response.body);
    assert.deepEqual(
      response.json().data.products.map((product: { id: string }) => product.id),
      Array.from({ length: 8 }, (_, index) => `product:deal-${index + 3}`),
    );
    assert.equal(response.json().data.products.length, 8);
    assert.equal(response.json().data.total, 8);
    assert.equal(response.json().data.page.has_more, false);
  } finally {
    await app.close();
  }
});

test("customer catalog isolates exact listing identity, price, and stock by store scope", async () => {
  await withApp(async (app) => {
    const [pilotResponse, secondaryResponse] = await Promise.all([
      app.inject({
        method: "GET",
        url: "/v1/catalog/products?category_id=cold-drinks-juices",
        headers: PILOT_SCOPE_HEADERS,
      }),
      app.inject({
        method: "GET",
        url: "/v1/catalog/products?category_id=cold-drinks-juices",
        headers: SECONDARY_SCOPE_HEADERS,
      }),
    ]);

    assert.equal(pilotResponse.statusCode, 200);
    assert.equal(secondaryResponse.statusCode, 200);

    const pilot = pilotResponse.json().data.products[0];
    const secondary = secondaryResponse.json().data.products[0];
    assert.equal(pilot.id, secondary.id);
    assert.equal(pilot.variants[0].id, "listing:coca-cola-original:250ml");
    assert.equal(pilot.variants[0].price, 2000);
    assert.equal(pilot.variants[0].inStock, true);
    assert.equal(secondary.variants[0].id, "listing:secondary:coca-cola-original:250ml");
    assert.equal(secondary.variants[0].price, 2300);
    assert.equal(secondary.variants[0].inStock, false);
    assert.notDeepEqual(pilot.variants, secondary.variants);
  });
});

test("customer catalog applies every deterministic default-variant fallback through HTTP", async () => {
  await withApp(async (app) => {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products",
      headers: PILOT_SCOPE_HEADERS,
    });

    assert.equal(response.statusCode, 200);
    const products = response.json().data.products;

    const unknownPack = products.find(
      (product: { id: string }) => product.id === "product:festival-sweets",
    );
    assert.equal(unknownPack.variants[0].id, "listing:festival-sweets:value-box");
    assert.equal(unknownPack.variants[0].price, 9900);

    const unavailable = products.find(
      (product: { id: string }) => product.id === "product:orange-sorbet",
    );
    assert.deepEqual(
      unavailable.variants.map((variant: { id: string }) => variant.id),
      [
        "listing:orange-sorbet:a",
        "listing:orange-sorbet:b",
      ],
    );
    assert.equal(unavailable.soldOut, true);
  });
});

test("product detail is addressed by Product identity and scoped to the requested store", async () => {
  await withApp(async (app) => {
    const productResponse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products/product%3Acoca-cola-original",
      headers: PILOT_SCOPE_HEADERS,
    });
    assert.equal(productResponse.statusCode, 200);
    assert.equal(productResponse.json().data.product.id, "product:coca-cola-original");
    assert.equal(
      productResponse.json().data.product.variants[0].id,
      "listing:coca-cola-original:250ml",
    );

    const secondaryResponse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products/product%3Acoca-cola-original",
      headers: SECONDARY_SCOPE_HEADERS,
    });
    assert.equal(secondaryResponse.statusCode, 200);
    assert.equal(
      secondaryResponse.json().data.product.variants[0].id,
      "listing:secondary:coca-cola-original:250ml",
    );

    const listingAsProduct = await app.inject({
      method: "GET",
      url: "/v1/catalog/products/listing%3Acoca-cola-original%3A250ml",
      headers: PILOT_SCOPE_HEADERS,
    });
    assert.equal(listingAsProduct.statusCode, 404);
  });
});

test("product detail reads only the requested Product instead of loading the whole catalog", async () => {
  const backingState = await createTestCustomerCatalogState();
  const catalogState = {
    ...backingState,
    async readScope() {
      throw new Error("whole-catalog read must not be used for Product detail");
    },
  };
  const app = buildApp({ catalogState });
  try {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products/product%3Acoca-cola-original",
      headers: PILOT_SCOPE_HEADERS,
    });

    assert.equal(response.statusCode, 200);
    assert.equal(response.json().data.product.id, "product:coca-cola-original");
    assert.deepEqual(
      response.json().data.product.variants.map((variant: { id: string }) => variant.id),
      [
        "listing:coca-cola-original:250ml",
        "listing:coca-cola-original:750ml",
        "listing:coca-cola-original:2l",
      ],
    );
  } finally {
    await app.close();
  }
});

test("catalog pagination rejects an invalid cursor at the public HTTP seam", async () => {
  await withApp(async (app) => {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?cursor=not-a-cursor",
      headers: PILOT_SCOPE_HEADERS,
    });

    assert.equal(response.statusCode, 400);
    assert.equal(response.json().error.code, "invalid_catalog_pagination");
  });
});
