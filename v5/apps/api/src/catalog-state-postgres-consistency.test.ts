import assert from "node:assert/strict";
import { setTimeout as delay } from "node:timers/promises";
import test from "node:test";
import postgres from "postgres";
import { createPostgresCatalogState } from "./app.js";
import type { CatalogProductRecord, CatalogScopeRecord } from "./catalog-state.js";

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;

test("Postgres customer catalog reads publication, products, and listings from one snapshot during a concurrent import", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  assert.ok(TEST_DATABASE_URL);
  const token = `${process.pid}-${Date.now()}`;
  const storeId = `read-snapshot-store-${token}`;
  const outletId = `read-snapshot-outlet-${token}`;
  const stateApplicationName = `zapna-t14-read-state-${token}`;
  const baseline = scopeRecord("publication-old", "Baseline Cola", 4000, "parse-old", "2026-08-30T00:01:00.000Z");
  const next = scopeRecord("publication-new", "New Cola", 4200, "parse-new", "2026-08-30T00:02:00.000Z");
  const state = createPostgresCatalogState(withApplicationName(TEST_DATABASE_URL, stateApplicationName));
  await state.publishFirstScope(storeId, outletId, baseline);

  const locker = postgres(TEST_DATABASE_URL, {
    max: 1,
    connection: { application_name: `zapna-t14-read-locker-${token}` },
  });
  const writer = postgres(TEST_DATABASE_URL, {
    max: 1,
    connection: { application_name: `zapna-t14-read-writer-${token}` },
  });
  const control = postgres(TEST_DATABASE_URL, {
    max: 1,
    connection: { application_name: `zapna-t14-read-control-${token}` },
  });

  let releaseOuterLock!: () => void;
  const outerLockRelease = new Promise<void>((resolve) => { releaseOuterLock = resolve; });
  let outerLockHeld!: () => void;
  const outerLockReady = new Promise<void>((resolve) => { outerLockHeld = resolve; });

  const lockerRun = locker.begin(async (tx) => {
    await tx`LOCK TABLE zapna_v5_catalog_products IN ACCESS EXCLUSIVE MODE`;
    outerLockHeld();
    await outerLockRelease;
  });

  try {
    await outerLockReady;
    let publicationUpdated!: () => void;
    const publicationUpdateReady = new Promise<void>((resolve) => { publicationUpdated = resolve; });
    const nextProduct = next.products[0]!;
    const { variants: nextVariants, ...nextPresentation } = nextProduct;
    const nextVariant = nextVariants[0]!;

    const writerRun = writer.begin(async (tx) => {
      await tx`
        UPDATE zapna_v5_catalog_publications
        SET publication_key = ${next.publicationKey},
            result_json = ${tx.json(next.result)},
            source_parse_run_id = ${next.sourceSnapshot?.parseRunId ?? null},
            source_snapshot_created_at = ${next.sourceSnapshot?.createdAt ?? null}
        WHERE store_id = ${storeId} AND outlet_id = ${outletId}
      `;
      publicationUpdated();
      await tx`LOCK TABLE zapna_v5_catalog_products IN ACCESS EXCLUSIVE MODE`;
      await tx`
        UPDATE zapna_v5_catalog_products
        SET presentation_json = ${tx.json(jsonValue(nextPresentation))}
        WHERE store_id = ${storeId} AND outlet_id = ${outletId} AND product_id = ${nextProduct.id}
      `;
      await tx`
        UPDATE zapna_v5_store_listings
        SET listing_json = ${tx.json(jsonValue(nextVariant))}
        WHERE store_id = ${storeId} AND outlet_id = ${outletId} AND listing_id = ${nextVariant.id}
      `;
    });

    await publicationUpdateReady;
    await waitForBlockedQuery(control, `zapna-t14-read-writer-${token}`, "LOCK TABLE zapna_v5_catalog_products");

    const readRun = state.readScope(storeId, outletId);
    await waitForBlockedApplication(control, stateApplicationName);
    releaseOuterLock();

    const [read] = await Promise.all([readRun, writerRun, lockerRun]);
    assert.ok(read);
    assert.equal(read.publicationKey, baseline.publicationKey);
    assert.equal(read.sourceSnapshot?.parseRunId, baseline.sourceSnapshot?.parseRunId);
    assert.equal(read.products[0]?.name, baseline.products[0]?.name);
    assert.equal(read.products[0]?.variants[0]?.price, baseline.products[0]?.variants[0]?.price);

    const current = await state.readScope(storeId, outletId);
    assert.ok(current);
    assert.equal(current.publicationKey, next.publicationKey);
    assert.equal(current.products[0]?.name, next.products[0]?.name);
    assert.equal(current.products[0]?.variants[0]?.price, next.products[0]?.variants[0]?.price);
  } finally {
    releaseOuterLock();
    await Promise.allSettled([
      state.close(),
      locker.end({ timeout: 5 }),
      writer.end({ timeout: 5 }),
      control.end({ timeout: 5 }),
    ]);
  }
});

test("Postgres Product lookup returns only the requested Product and preserves scope-not-found semantics", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  assert.ok(TEST_DATABASE_URL);
  const token = `${process.pid}-${Date.now()}`;
  const storeId = `product-lookup-store-${token}`;
  const outletId = `product-lookup-outlet-${token}`;
  const baseline = scopeRecord(
    "product-lookup-publication",
    "Lookup Cola",
    4000,
    "parse-product-lookup",
    "2026-08-30T00:01:00.000Z",
  );
  const requested: CatalogProductRecord = {
    id: "product:lookup-tea",
    name: "Lookup Tea",
    images: [],
    categoryId: "tea-coffee",
    etaMins: 0,
    variants: [{
      id: "listing:lookup-tea:250g",
      label: "250 g",
      price: 14000,
      mrp: 15000,
      displayPrice: "Rs 140",
      displayOriginalPrice: "Rs 150",
      displayDiscount: "7% OFF",
      unitLabel: "250 g",
      inStock: true,
      packBaseQuantity: 250,
      source: {
        sourceProductIdentity: "LOOKUP-TEA",
        itemCode: "LOOKUP-TEA",
        barcode: null,
        rawName: "Lookup Tea 250 g",
        rawCategory: "TEA",
        sellingPricePaise: 14000,
        mrpPaise: 15000,
        stockQuantity: 4,
        onlineStockQuantity: 4,
        available: true,
      },
    }],
  };
  const state = createPostgresCatalogState(TEST_DATABASE_URL);
  try {
    await state.publishFirstScope(storeId, outletId, {
      ...baseline,
      products: [...baseline.products, requested],
      result: { summary: { total: 2, published: 2, unpublished: 0 }, rows: [] },
    });

    const found = await state.readProduct(storeId, outletId, requested.id);
    assert.equal(found.scopeExists, true);
    assert.equal(found.product?.id, requested.id);
    assert.deepEqual(found.product?.variants.map((variant) => variant.id), ["listing:lookup-tea:250g"]);

    const missingProduct = await state.readProduct(storeId, outletId, "product:not-here");
    assert.deepEqual(missingProduct, { scopeExists: true, product: null });

    const missingScope = await state.readProduct("store:not-here", outletId, requested.id);
    assert.deepEqual(missingScope, { scopeExists: false, product: null });
  } finally {
    await state.close();
  }
});

function scopeRecord(
  publicationKey: string,
  name: string,
  price: number,
  parseRunId: string,
  createdAt: string,
): CatalogScopeRecord {
  const product: CatalogProductRecord = {
    id: "product:read-consistency-cola",
    name,
    images: [],
    categoryId: "snacks-drinks",
    subcategoryId: "cold-drinks-juices",
    etaMins: 0,
    variants: [{
      id: "listing:read-consistency-cola",
      label: "750 ml",
      price,
      mrp: 4500,
      displayPrice: `Rs ${price / 100}`,
      unitLabel: "750 ml",
      inStock: true,
      packBaseQuantity: 750,
      source: {
        sourceProductIdentity: "READ-COLA",
        itemCode: "READ-COLA",
        barcode: null,
        rawName: name,
        rawCategory: "BEVERAGES",
        sellingPricePaise: price,
        mrpPaise: 4500,
        stockQuantity: 10,
        onlineStockQuantity: 10,
        available: true,
      },
    }],
  };
  return {
    publicationKey,
    products: [product],
    result: {
      summary: { total: 1, published: 1, unpublished: 0 },
      rows: [],
    },
    sourceSnapshot: { parseRunId, createdAt },
  };
}

function jsonValue(value: unknown): any {
  return JSON.parse(JSON.stringify(value));
}

async function waitForBlockedQuery(
  control: ReturnType<typeof postgres>,
  applicationName: string,
  queryFragment: string,
): Promise<void> {
  for (let attempt = 0; attempt < 200; attempt += 1) {
    const rows = await control<Readonly<{ query: string; wait_event_type: string | null }>[]>`
      SELECT query, wait_event_type
      FROM pg_stat_activity
      WHERE application_name = ${applicationName} AND state = 'active'
    `;
    if (rows.some((row) => row.wait_event_type === "Lock" && row.query.includes(queryFragment))) return;
    await delay(10);
  }
  throw new Error(`Timed out waiting for blocked query from ${applicationName}`);
}

async function waitForBlockedApplication(
  control: ReturnType<typeof postgres>,
  applicationName: string,
): Promise<void> {
  for (let attempt = 0; attempt < 200; attempt += 1) {
    const rows = await control<Readonly<{ wait_event_type: string | null }>[]>`
      SELECT wait_event_type
      FROM pg_stat_activity
      WHERE application_name = ${applicationName}
        AND state = 'active'
    `;
    if (rows.some((row) => row.wait_event_type === "Lock")) return;
    await delay(10);
  }
  throw new Error(`Timed out waiting for blocked catalog read from ${applicationName}`);
}

function withApplicationName(connectionString: string, applicationName: string): string {
  const url = new URL(connectionString);
  url.searchParams.set("application_name", applicationName);
  return url.toString();
}
