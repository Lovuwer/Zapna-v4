import assert from "node:assert/strict";
import test from "node:test";
import { buildApp } from "./app.js";

async function withApp<T>(run: (app: ReturnType<typeof buildApp>) => Promise<T>): Promise<T> {
  const app = buildApp();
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

test("customer catalog serves one Product family with multiple exact sellable Variants", async () => {
  await withApp(async (app) => {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?category_id=cold-drinks-juices",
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

test("customer catalog applies every deterministic default-variant fallback through HTTP", async () => {
  await withApp(async (app) => {
    const response = await app.inject({ method: "GET", url: "/v1/catalog/products" });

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

test("product detail is addressed by Product identity while Variants retain listing identity", async () => {
  await withApp(async (app) => {
    const productResponse = await app.inject({
      method: "GET",
      url: "/v1/catalog/products/product%3Acoca-cola-original",
    });
    assert.equal(productResponse.statusCode, 200);
    assert.equal(productResponse.json().data.product.id, "product:coca-cola-original");
    assert.equal(
      productResponse.json().data.product.variants[0].id,
      "listing:coca-cola-original:250ml",
    );

    const listingAsProduct = await app.inject({
      method: "GET",
      url: "/v1/catalog/products/listing%3Acoca-cola-original%3A250ml",
    });
    assert.equal(listingAsProduct.statusCode, 404);
  });
});

test("catalog pagination rejects an invalid cursor at the public HTTP seam", async () => {
  await withApp(async (app) => {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/products?cursor=not-a-cursor",
    });

    assert.equal(response.statusCode, 400);
    assert.equal(response.json().error.code, "invalid_catalog_pagination");
  });
});
