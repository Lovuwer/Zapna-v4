import assert from "node:assert/strict";
import test from "node:test";
import { buildApp, createPostgresCatalogState } from "./app.js";

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;
const PILOT_SCOPE_HEADERS = {
  "x-zapna-store-id": "store:pilot",
  "x-zapna-outlet-id": "outlet:pilot",
};

test("Postgres-backed customer catalog initializes the durable Phase 1 taxonomy seed", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const catalogState = createPostgresCatalogState(TEST_DATABASE_URL);
  await catalogState.publishFirstScope("store:pilot", "outlet:pilot", {
    publicationKey: `taxonomy-seed-${process.pid}-${Date.now()}`,
    products: [],
    result: { summary: { total: 0, published: 0, unpublished: 0 }, rows: [] },
  });
  const firstApp = buildApp({ catalogState });

  try {
    const response = await firstApp.inject({
      method: "GET",
      url: "/v1/catalog/categories?limit=100",
      headers: PILOT_SCOPE_HEADERS,
    });

    assert.equal(response.statusCode, 200);
    const categories = response.json().data.categories;
    assert.ok(categories.some(
      (category: { category_id: string }) => category.category_id === "snacks-drinks",
    ));
    assert.ok(categories.some(
      (category: { category_id: string; parent_category_id?: string }) =>
        category.category_id === "cold-drinks-juices" &&
        category.parent_category_id === "snacks-drinks",
    ));
  } finally {
    await firstApp.close();
  }
});
