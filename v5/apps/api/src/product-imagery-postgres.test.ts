import assert from "node:assert/strict";
import test from "node:test";
import {
  buildApp,
  createPostgresCatalogState,
  type CatalogState,
} from "./app.js";

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;
const JPEG_BYTES = Uint8Array.from([
  0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01, 0xff, 0xd9,
]);

test("golden 37 Postgres: accepted operator imagery survives restart and recurring snapshots until higher precedence wins", {
  skip: !TEST_DATABASE_URL,
}, async () => {
  const token = `${process.pid}-${Date.now()}`;
  const storeId = `store-image-${token}`;
  const outletId = `outlet-image-${token}`;
  const productId = `product:image-${token}`;
  const listingId = `listing:image-${token}`;
  const operatorScope = `/api/v1/stores/${storeId}/outlets/${outletId}/operator`;
  const customerHeaders = {
    "x-zapna-store-id": storeId,
    "x-zapna-outlet-id": outletId,
  };

  const firstState = createPostgresCatalogState(TEST_DATABASE_URL);
  const firstApp = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState: firstState,
  });
  let secondApp: ReturnType<typeof buildApp> | null = null;

  try {
    await seed(firstState, storeId, outletId, productId, listingId);
    const staged = await firstApp.inject({
      method: "POST",
      url: `${operatorScope}/product-image-proposals`,
      payload: {
        productId,
        listingId,
        originalFilename: "daily-bread.jpg",
        contentType: "image/jpeg",
        imageBase64: Buffer.from(JPEG_BYTES).toString("base64"),
      },
    });
    assert.equal(staged.statusCode, 201, staged.body);
    const processedRef = staged.json().processed.ref as string;

    const accepted = await firstApp.inject({
      method: "POST",
      url: `${operatorScope}/product-image-proposals/${staged.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(accepted.statusCode, 200, accepted.body);
    assert.equal(accepted.json().image.ref, processedRef);

    await firstApp.close();

    const secondState = createPostgresCatalogState(TEST_DATABASE_URL);
    secondApp = buildApp({
      authorizeMappingProfile: async () => ({ ok: true }),
      catalogState: secondState,
    });

    const publicationBeforeRetry = await secondState.readScope(storeId, outletId);
    assert.ok(publicationBeforeRetry);
    const acceptedRetry = await secondApp.inject({
      method: "POST",
      url: `${operatorScope}/product-image-proposals/${staged.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(acceptedRetry.statusCode, 200, acceptedRetry.body);
    assert.deepEqual(acceptedRetry.json(), accepted.json());
    const publicationAfterRetry = await secondState.readScope(storeId, outletId);
    assert.equal(publicationAfterRetry?.publicationKey, publicationBeforeRetry.publicationKey);

    const afterRestart = await customerProduct(secondApp, customerHeaders, productId);
    assert.deepEqual(afterRestart.images, [processedRef]);

    const original = await secondApp.inject({
      method: "GET",
      url: `${operatorScope}/product-images/${encodeURIComponent(productId)}/original`,
    });
    assert.equal(original.statusCode, 200, original.body);
    assert.deepEqual(original.rawPayload, Buffer.from(JPEG_BYTES));

    const publicMedia = await secondApp.inject({ method: "GET", url: processedRef });
    assert.equal(publicMedia.statusCode, 200, publicMedia.body);
    assert.deepEqual(publicMedia.rawPayload, Buffer.from(JPEG_BYTES));

    const rollbackAfterImageAcceptance = await secondApp.inject({
      method: "POST",
      url: `${operatorScope}/catalog-publications/first-import/rollback`,
      payload: {},
    });
    assert.equal(rollbackAfterImageAcceptance.statusCode, 409, rollbackAfterImageAcceptance.body);
    assert.equal(rollbackAfterImageAcceptance.json().code, "catalog.rollback_conflict");
    assert.deepEqual((await customerProduct(secondApp, customerHeaders, productId)).images, [processedRef]);

    const current = await secondState.readScope(storeId, outletId);
    assert.ok(current);
    const recurring = {
      ...current,
      publicationKey: "recurring-import",
      products: current.products.map((product) => ({
        ...product,
        images: [],
        imageProvenance: undefined,
        variants: product.variants.map((variant) => ({
          ...variant,
          price: 2900,
          displayPrice: "₹29",
          source: variant.source ? {
            ...variant.source,
            sellingPricePaise: 2900,
            stockQuantity: 6,
            onlineStockQuantity: 6,
          } : undefined,
        })),
      })),
    };
    const replaced = await secondState.replaceScopeIfCurrent(
      storeId,
      outletId,
      current.publicationKey,
      recurring,
    );
    assert.equal(replaced.replaced, true);
    const afterRecurring = await customerProduct(secondApp, customerHeaders, productId);
    assert.deepEqual(afterRecurring.images, [processedRef]);
    assert.equal(afterRecurring.variants[0].price, 2900);

    const canonicalRef = "https://images.openfoodfacts.org/verified-bread.webp";
    const canonicalRecord = {
      ...replaced.record,
      publicationKey: "canonical-image-import",
      products: replaced.record.products.map((product) => ({
        ...product,
        images: [canonicalRef],
        imageProvenance: undefined,
      })),
    };
    const canonicalReplacement = await secondState.replaceScopeIfCurrent(
      storeId,
      outletId,
      replaced.record.publicationKey,
      canonicalRecord,
    );
    assert.equal(canonicalReplacement.replaced, true);
    const afterCanonical = await customerProduct(secondApp, customerHeaders, productId);
    assert.deepEqual(afterCanonical.images, [canonicalRef]);
  } finally {
    if (secondApp) await secondApp.close();
    else await firstApp.close().catch(() => {});
  }
});

async function seed(
  state: CatalogState,
  storeId: string,
  outletId: string,
  productId: string,
  listingId: string,
) {
  await state.publishFirstScope(storeId, outletId, {
    publicationKey: "first-import",
    result: {
      summary: { total: 1, published: 1, unpublished: 0 },
      rows: [{
        sourceRowNumber: 2,
        sourceProductIdentity: "BREAD-1",
        status: "published",
        productId,
        listingId,
        errors: [],
        warnings: [],
      }],
    },
    products: [{
      id: productId,
      name: "Daily Store Bread",
      images: [],
      categoryId: "grocery-kitchen",
      etaMins: 0,
      variants: [{
        id: listingId,
        label: "1 loaf",
        price: 2800,
        mrp: 3000,
        displayPrice: "₹28",
        displayOriginalPrice: "₹30",
        unitLabel: "1 loaf",
        inStock: true,
        source: {
          sourceProductIdentity: "BREAD-1",
          itemCode: "BREAD-1",
          barcode: null,
          rawName: "DAILY STORE BREAD",
          rawCategory: "BAKERY",
          sellingPricePaise: 2800,
          mrpPaise: 3000,
          stockQuantity: 4,
          onlineStockQuantity: 4,
          available: true,
        },
      }],
    }],
  });
}

async function customerProduct(
  app: ReturnType<typeof buildApp>,
  headers: Record<string, string>,
  productId: string,
) {
  const response = await app.inject({
    method: "GET",
    url: `/v1/catalog/products/${encodeURIComponent(productId)}`,
    headers,
  });
  assert.equal(response.statusCode, 200, response.body);
  return response.json().data.product as { images: string[]; variants: Array<{ price: number }> };
}
