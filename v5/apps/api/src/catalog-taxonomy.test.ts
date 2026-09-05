import assert from "node:assert/strict";
import test from "node:test";
import { buildApp } from "./app.js";
import { createTestCustomerCatalogState } from "./customer-catalog.test-fixtures.js";

const PILOT_SCOPE_HEADERS = {
  "x-zapna-store-id": "store:pilot",
  "x-zapna-outlet-id": "outlet:pilot",
};

test("customer catalog returns the seeded Phase 1 taxonomy through the native HTTP seam", async () => {
  const app = buildApp({ catalogState: await createTestCustomerCatalogState() });
  try {
    const response = await app.inject({
      method: "GET",
      url: "/v1/catalog/categories?limit=100",
      headers: PILOT_SCOPE_HEADERS,
    });

    assert.equal(response.statusCode, 200);
    const payload = response.json();
    const snacks = payload.data.categories.find(
      (category: { category_id: string }) => category.category_id === "snacks-drinks",
    );
    const coldDrinks = payload.data.categories.find(
      (category: { category_id: string }) => category.category_id === "cold-drinks-juices",
    );

    assert.equal(snacks.display_name, "Snacks & drinks");
    assert.equal(snacks.parent_category_id, undefined);
    assert.equal(coldDrinks.display_name, "Cold Drinks and Juices");
    assert.equal(coldDrinks.parent_category_id, "snacks-drinks");
    assert.equal(payload.data.page.has_more, false);
    assert.equal(payload.data.page.next_cursor, null);
  } finally {
    await app.close();
  }
});
