import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import test from "node:test";
import {
  buildApp,
  createGeminiProductImageProcessor,
  createCatalogState,
  PRODUCT_IMAGE_PROCESSING_POLICY,
  type CatalogState,
  type ProductImageProcessor,
} from "./app.js";

const OPERATOR_SCOPE = "/api/v1/stores/store-1/outlets/outlet-1/operator";
const CUSTOMER_HEADERS = {
  "x-zapna-store-id": "store-1",
  "x-zapna-outlet-id": "outlet-1",
};
const PRODUCT_ID = "product:store-made-bread";
const LISTING_ID = "listing:store-made-bread";
const WEBP_BYTES = Uint8Array.from([
  0x52, 0x49, 0x46, 0x46, 0x04, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50,
]);
const PROCESSED_HASH = createHash("sha256").update(WEBP_BYTES).digest("hex");
const PROCESSED_REF = `/media/product-images/${PROCESSED_HASH}.webp`;

test("AI cleanup sends only the genuine image plus the fixed identity-preserving policy to Gemini", async () => {
  const requests: Request[] = [];
  const processor = createGeminiProductImageProcessor({
    apiKey: "gemini-test-key",
    model: "gemini-image-test",
    fetch: async (input, init) => {
      const request = new Request(input, init);
      requests.push(request);
      return Response.json({
        candidates: [{
          content: {
            parts: [{
              inlineData: {
                mimeType: "image/webp",
                data: Buffer.from(WEBP_BYTES).toString("base64"),
              },
            }],
          },
        }],
      });
    },
  });

  const result = await processor({
    product: {
      productId: PRODUCT_ID,
      listingId: LISTING_ID,
      displayName: "Store-made Bread",
      sourceProductIdentity: "BREAD-1",
    },
    original: {
      filename: "bread.jpg",
      contentType: "image/jpeg",
      bytes: JPEG_BYTES,
      sha256: `sha256:${createHash("sha256").update(JPEG_BYTES).digest("hex")}`,
    },
    policy: PRODUCT_IMAGE_PROCESSING_POLICY,
  });

  assert.equal(requests.length, 1);
  assert.equal(
    requests[0]?.url,
    "https://generativelanguage.googleapis.com/v1beta/models/gemini-image-test:generateContent",
  );
  assert.equal(requests[0]?.headers.get("x-goog-api-key"), "gemini-test-key");
  const body = await requests[0]!.json() as {
    contents: Array<{ parts: Array<{ text?: string; inlineData?: { mimeType: string; data: string } }> }>;
    generationConfig: { responseModalities: string[] };
  };
  const prompt = body.contents[0]?.parts[0]?.text ?? "";
  assert.match(prompt, /Preserve the exact product/i);
  assert.match(prompt, /never change.*logo.*printed text.*flavo[u]?r.*size.*container/i);
  assert.match(prompt, /crop|straighten/i);
  assert.match(prompt, /remove shelf clutter|background/i);
  assert.match(prompt, /do not invent|fabricate/i);
  assert.deepEqual(body.contents[0]?.parts[1]?.inlineData, {
    mimeType: "image/jpeg",
    data: Buffer.from(JPEG_BYTES).toString("base64"),
  });
  assert.deepEqual(body.generationConfig.responseModalities, ["IMAGE"]);
  assert.deepEqual(result, {
    processedBytes: WEBP_BYTES,
    processedContentType: "image/webp",
  });
});

test("golden 37: a genuine operator photo is staged for processed review before customer imagery changes", async () => {
  const catalogState = createCatalogState();
  await seedStoreLocalProduct(catalogState);
  const processorCalls: Parameters<ProductImageProcessor>[0][] = [];
  const processor: ProductImageProcessor = async (input) => {
    processorCalls.push(input);
    return {
      processedBytes: WEBP_BYTES,
      processedContentType: "image/webp",
    };
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
    productImageProcessor: processor,
  });

  try {
    const before = await readCustomerProduct(app);
    assert.deepEqual(before.images, []);

    const staged = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: {
        productId: PRODUCT_ID,
        listingId: LISTING_ID,
        originalFilename: "bread.jpg",
        contentType: "image/jpeg",
        imageBase64: Buffer.from(JPEG_BYTES).toString("base64"),
      },
    });

    assert.equal(staged.statusCode, 201, staged.body);
    const proposal = staged.json();
    assert.equal(proposal.state, "ready_for_review");
    assert.equal(proposal.productId, PRODUCT_ID);
    assert.equal(proposal.listingId, LISTING_ID);
    assert.equal(proposal.displayName, "Store-made Bread");
    assert.equal(proposal.original.ref, `operator-photo-original:${proposal.original.sha256}`);
    assert.match(proposal.original.sha256, /^sha256:[0-9a-f]{64}$/);
    assert.equal(proposal.processed.ref, PROCESSED_REF);
    assert.equal(
      proposal.processed.previewDataUrl,
      `data:image/webp;base64,${Buffer.from(WEBP_BYTES).toString("base64")}`,
    );
    assert.equal(processorCalls.length, 1);
    assert.deepEqual(processorCalls[0]?.policy.allowedEdits, [
      "crop_or_straighten",
      "isolate_product",
      "remove_shelf_clutter",
      "correct_lighting_or_contrast",
      "improve_framing_or_resolution",
      "replace_or_add_neutral_or_category_background",
      "add_non_deceptive_shadows_or_reflections",
    ]);
    assert.deepEqual(processorCalls[0]?.policy.prohibitedEdits, [
      "redesign_packaging",
      "change_logo_or_brand_marks",
      "change_printed_text",
      "change_flavor_size_quantity_or_container",
      "add_claims_or_certifications",
      "fabricate_branded_packshot",
    ]);

    const beforeAccept = await readCustomerProduct(app);
    assert.deepEqual(beforeAccept.images, []);
  } finally {
    await app.close();
  }
});

test("operator photo staging accepts ordinary multi-megabyte phone photos within the explicit 10 MB limit", async () => {
  const catalogState = createCatalogState();
  await seedStoreLocalProduct(catalogState);
  const largeJpeg = new Uint8Array(2 * 1024 * 1024);
  largeJpeg[0] = 0xff;
  largeJpeg[1] = 0xd8;
  largeJpeg[largeJpeg.length - 2] = 0xff;
  largeJpeg[largeJpeg.length - 1] = 0xd9;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
    productImageProcessor: async (input) => ({
      processedBytes: input.original.bytes,
      processedContentType: input.original.contentType,
    }),
  });

  try {
    const staged = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: {
        productId: PRODUCT_ID,
        listingId: LISTING_ID,
        originalFilename: "phone-photo.jpg",
        contentType: "image/jpeg",
        imageBase64: Buffer.from(largeJpeg).toString("base64"),
      },
    });
    assert.equal(staged.statusCode, 201, staged.body);
  } finally {
    await app.close();
  }
});

test("operator photo staging rejects an unbounded user-supplied filename", async () => {
  const catalogState = createCatalogState();
  await seedStoreLocalProduct(catalogState);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
  });

  try {
    const response = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: {
        ...proposalPayload(PRODUCT_ID, LISTING_ID),
        originalFilename: `${"x".repeat(256)}.jpg`,
      },
    });
    assert.equal(response.statusCode, 400, response.body);
    assert.equal(response.json().code, "product_image.invalid_photo");
  } finally {
    await app.close();
  }
});

test("restaging the same product supersedes the older pending photo proposal", async () => {
  const catalogState = createCatalogState();
  await seedStoreLocalProduct(catalogState);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
  });

  try {
    const stage = () => app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: {
        productId: PRODUCT_ID,
        listingId: LISTING_ID,
        originalFilename: "bread.jpg",
        contentType: "image/jpeg",
        imageBase64: Buffer.from(JPEG_BYTES).toString("base64"),
      },
    });
    const first = await stage();
    const second = await stage();
    assert.equal(first.statusCode, 201, first.body);
    assert.equal(second.statusCode, 201, second.body);
    assert.notEqual(first.json().proposalId, second.json().proposalId);

    const staleAccept = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals/${first.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(staleAccept.statusCode, 404, staleAccept.body);

    const currentAccept = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals/${second.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(currentAccept.statusCode, 200, currentAccept.body);
  } finally {
    await app.close();
  }
});

for (const scenario of [
  {
    name: "different stores and outlets",
    reviewing: { storeId: "store-reviewing", outletId: "outlet-reviewing" },
    busy: { storeId: "store-busy", outletId: "outlet-busy" },
  },
  {
    name: "the same store with different outlets",
    reviewing: { storeId: "store-shared", outletId: "outlet-reviewing" },
    busy: { storeId: "store-shared", outletId: "outlet-busy" },
  },
  {
    name: "different stores with the same outlet id",
    reviewing: { storeId: "store-reviewing", outletId: "outlet-shared" },
    busy: { storeId: "store-busy", outletId: "outlet-shared" },
  },
] as const) {
  test(`pending product-image proposal count capacity isolates ${scenario.name}`, async () => {
    await assertProposalCountIsolation(scenario.reviewing, scenario.busy);
  });
}

test("pending product-image byte capacity cannot evict another store/outlet review", async () => {
  const catalogState = createCatalogState();
  const reviewing = { storeId: "store-byte-reviewing", outletId: "outlet-byte-reviewing" };
  const busyScopes = Array.from({ length: 3 }, (_, index) => ({
    storeId: `store-byte-busy-${index + 1}`,
    outletId: `outlet-byte-busy-${index + 1}`,
    productId: `product:byte-busy-${index + 1}`,
    listingId: `listing:byte-busy-${index + 1}`,
  }));
  await seedScopedProducts(catalogState, reviewing.storeId, reviewing.outletId, [{
    productId: "product:byte-reviewing",
    listingId: "listing:byte-reviewing",
  }]);
  for (const scope of busyScopes) {
    await seedScopedProducts(catalogState, scope.storeId, scope.outletId, [{
      productId: scope.productId,
      listingId: scope.listingId,
    }]);
  }
  const largeProcessedJpeg = new Uint8Array(16 * 1024 * 1024);
  largeProcessedJpeg[0] = 0xff;
  largeProcessedJpeg[1] = 0xd8;
  largeProcessedJpeg[largeProcessedJpeg.length - 2] = 0xff;
  largeProcessedJpeg[largeProcessedJpeg.length - 1] = 0xd9;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
    productImageProcessor: async () => ({
      processedBytes: largeProcessedJpeg,
      processedContentType: "image/jpeg",
    }),
  });

  try {
    const reviewingStage = await app.inject({
      method: "POST",
      url: operatorScope(reviewing.storeId, reviewing.outletId) + "/product-image-proposals",
      payload: proposalPayload("product:byte-reviewing", "listing:byte-reviewing"),
    });
    assert.equal(reviewingStage.statusCode, 201, reviewingStage.body);

    const busyStatuses: number[] = [];
    for (const scope of busyScopes) {
      const staged = await app.inject({
        method: "POST",
        url: operatorScope(scope.storeId, scope.outletId) + "/product-image-proposals",
        payload: proposalPayload(scope.productId, scope.listingId),
      });
      busyStatuses.push(staged.statusCode);
    }
    assert.deepEqual(busyStatuses, [201, 201, 429]);

    const accepted = await app.inject({
      method: "POST",
      url: `${operatorScope(reviewing.storeId, reviewing.outletId)}/product-image-proposals/${reviewingStage.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(accepted.statusCode, 200, accepted.body);
  } finally {
    await app.close();
  }
});

test("a rejected replacement stage preserves the already-reviewed proposal in its own scope", async () => {
  const catalogState = createCatalogState();
  const reviewing = { storeId: "store-capacity-reviewing", outletId: "outlet-capacity-reviewing" };
  const busy = { storeId: "store-capacity-busy", outletId: "outlet-capacity-busy" };
  await seedScopedProducts(catalogState, reviewing.storeId, reviewing.outletId, [{
    productId: "product:capacity-reviewing",
    listingId: "listing:capacity-reviewing",
  }]);
  const busyProducts = Array.from({ length: 3 }, (_, index) => ({
    productId: `product:capacity-busy-${index + 1}`,
    listingId: `listing:capacity-busy-${index + 1}`,
  }));
  await seedScopedProducts(catalogState, busy.storeId, busy.outletId, busyProducts);

  const jpegOfSize = (size: number): Uint8Array => {
    const bytes = new Uint8Array(size);
    bytes[0] = 0xff;
    bytes[1] = 0xd8;
    bytes[bytes.length - 2] = 0xff;
    bytes[bytes.length - 1] = 0xd9;
    return bytes;
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
    productImageProcessor: async (input) => ({
      processedBytes: jpegOfSize(
        input.original.filename === "replacement.jpg"
          ? 18 * 1024 * 1024
          : input.product.productId === "product:capacity-reviewing"
            ? 4 * 1024 * 1024
            : 16 * 1024 * 1024,
      ),
      processedContentType: "image/jpeg",
    }),
  });

  try {
    const first = await app.inject({
      method: "POST",
      url: operatorScope(reviewing.storeId, reviewing.outletId) + "/product-image-proposals",
      payload: proposalPayload("product:capacity-reviewing", "listing:capacity-reviewing"),
    });
    assert.equal(first.statusCode, 201, first.body);

    for (const product of busyProducts) {
      const staged = await app.inject({
        method: "POST",
        url: operatorScope(busy.storeId, busy.outletId) + "/product-image-proposals",
        payload: proposalPayload(product.productId, product.listingId),
      });
      assert.equal(staged.statusCode, 201, staged.body);
    }

    const replacement = await app.inject({
      method: "POST",
      url: operatorScope(reviewing.storeId, reviewing.outletId) + "/product-image-proposals",
      payload: {
        ...proposalPayload("product:capacity-reviewing", "listing:capacity-reviewing"),
        originalFilename: "replacement.jpg",
      },
    });
    assert.equal(replacement.statusCode, 429, replacement.body);
    assert.equal(replacement.json().code, "product_image.review_capacity_reached");

    const accepted = await app.inject({
      method: "POST",
      url: `${operatorScope(reviewing.storeId, reviewing.outletId)}/product-image-proposals/${first.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(accepted.statusCode, 200, accepted.body);
  } finally {
    await app.close();
  }
});

test("accepting the same reviewed product image is replayable after the first success", async () => {
  const catalogState = createCatalogState();
  await seedStoreLocalProduct(catalogState);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
  });

  try {
    const staged = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: proposalPayload(PRODUCT_ID, LISTING_ID),
    });
    assert.equal(staged.statusCode, 201, staged.body);

    const accept = () => app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals/${staged.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    const first = await accept();
    const retry = await accept();

    assert.equal(first.statusCode, 200, first.body);
    assert.equal(retry.statusCode, 200, retry.body);
    assert.deepEqual(retry.json(), first.json());
    assert.deepEqual((await readCustomerProduct(app)).images, [first.json().image.ref]);
  } finally {
    await app.close();
  }
});

test("concurrent retries of the same image acceptance converge on one successful result", async () => {
  const baseCatalogState = createCatalogState();
  await seedStoreLocalProduct(baseCatalogState);
  let persistenceCalls = 0;
  const catalogState: CatalogState = {
    ...baseCatalogState,
    async acceptOperatorProductImage(...args) {
      persistenceCalls += 1;
      await new Promise((resolve) => setTimeout(resolve, 20));
      return baseCatalogState.acceptOperatorProductImage!(...args);
    },
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
  });

  try {
    const staged = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: proposalPayload(PRODUCT_ID, LISTING_ID),
    });
    assert.equal(staged.statusCode, 201, staged.body);

    const url = `${OPERATOR_SCOPE}/product-image-proposals/${staged.json().proposalId}/accept`;
    const [first, duplicate] = await Promise.all([
      app.inject({ method: "POST", url, payload: { acceptProcessedImage: true } }),
      app.inject({ method: "POST", url, payload: { acceptProcessedImage: true } }),
    ]);

    assert.equal(first.statusCode, 200, first.body);
    assert.equal(duplicate.statusCode, 200, duplicate.body);
    assert.deepEqual(duplicate.json(), first.json());
    assert.equal(persistenceCalls, 1);
  } finally {
    await app.close();
  }
});

test("a concurrent retry joins the in-flight acceptance before starting another durable replay read", async () => {
  const baseCatalogState = createCatalogState();
  await seedStoreLocalProduct(baseCatalogState);
  let durableReadCalls = 0;
  let signalAcceptanceStarted!: () => void;
  let releaseAcceptance!: () => void;
  const acceptanceStarted = new Promise<void>((resolve) => { signalAcceptanceStarted = resolve; });
  const acceptanceMayFinish = new Promise<void>((resolve) => { releaseAcceptance = resolve; });
  const catalogState: CatalogState = {
    ...baseCatalogState,
    async readOperatorProductImageAcceptance(...args) {
      durableReadCalls += 1;
      return baseCatalogState.readOperatorProductImageAcceptance!(...args);
    },
    async acceptOperatorProductImage(...args) {
      signalAcceptanceStarted();
      await acceptanceMayFinish;
      return baseCatalogState.acceptOperatorProductImage!(...args);
    },
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
  });

  try {
    const staged = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: proposalPayload(PRODUCT_ID, LISTING_ID),
    });
    assert.equal(staged.statusCode, 201, staged.body);
    const url = `${OPERATOR_SCOPE}/product-image-proposals/${staged.json().proposalId}/accept`;

    const firstRequest = app.inject({ method: "POST", url, payload: { acceptProcessedImage: true } });
    await acceptanceStarted;
    const racingRetry = app.inject({ method: "POST", url, payload: { acceptProcessedImage: true } });
    await new Promise<void>((resolve) => setImmediate(resolve));
    assert.equal(durableReadCalls, 1);

    releaseAcceptance();
    const first = await firstRequest;
    assert.equal(first.statusCode, 200, first.body);
    const retry = await racingRetry;

    assert.equal(retry.statusCode, 200, retry.body);
    assert.deepEqual(retry.json(), first.json());
  } finally {
    releaseAcceptance?.();
    await app.close();
  }
});

test("a retry whose durable replay read races the first acceptance commit still replays the accepted result", async () => {
  const baseCatalogState = createCatalogState();
  await seedStoreLocalProduct(baseCatalogState);
  let readCalls = 0;
  let signalFirstReadStarted!: () => void;
  let signalSecondReadStarted!: () => void;
  let releaseFirstRead!: () => void;
  let releaseSecondRead!: () => void;
  const firstReadStarted = new Promise<void>((resolve) => { signalFirstReadStarted = resolve; });
  const secondReadStarted = new Promise<void>((resolve) => { signalSecondReadStarted = resolve; });
  const firstReadMayFinish = new Promise<void>((resolve) => { releaseFirstRead = resolve; });
  const secondReadMayFinish = new Promise<void>((resolve) => { releaseSecondRead = resolve; });
  const catalogState: CatalogState = {
    ...baseCatalogState,
    async readOperatorProductImageAcceptance(...args) {
      const snapshot = await baseCatalogState.readOperatorProductImageAcceptance!(...args);
      readCalls += 1;
      if (readCalls === 1) {
        signalFirstReadStarted();
        await firstReadMayFinish;
      } else if (readCalls === 2) {
        signalSecondReadStarted();
        await secondReadMayFinish;
      }
      return snapshot;
    },
  };
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
  });

  try {
    const staged = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: proposalPayload(PRODUCT_ID, LISTING_ID),
    });
    assert.equal(staged.statusCode, 201, staged.body);
    const url = `${OPERATOR_SCOPE}/product-image-proposals/${staged.json().proposalId}/accept`;

    const firstRequest = app.inject({ method: "POST", url, payload: { acceptProcessedImage: true } });
    await firstReadStarted;
    const racingRetry = app.inject({ method: "POST", url, payload: { acceptProcessedImage: true } });
    await secondReadStarted;

    releaseFirstRead();
    const first = await firstRequest;
    assert.equal(first.statusCode, 200, first.body);

    releaseSecondRead();
    const retry = await racingRetry;
    assert.equal(retry.statusCode, 200, retry.body);
    assert.deepEqual(retry.json(), first.json());
  } finally {
    releaseFirstRead?.();
    releaseSecondRead?.();
    await app.close();
  }
});

test("golden 37: accepting the reviewed processed photo retains original provenance and replaces the placeholder", async () => {
  const catalogState = createCatalogState();
  await seedStoreLocalProduct(catalogState);
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
    productImageProcessor: async () => ({
      processedBytes: WEBP_BYTES,
      processedContentType: "image/webp",
    }),
  });

  try {
    const staged = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: {
        productId: PRODUCT_ID,
        listingId: LISTING_ID,
        originalFilename: "bread.jpg",
        contentType: "image/jpeg",
        imageBase64: Buffer.from(JPEG_BYTES).toString("base64"),
      },
    });
    assert.equal(staged.statusCode, 201, staged.body);

    const accepted = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals/${staged.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(accepted.statusCode, 200, accepted.body);
    assert.equal(accepted.json().state, "accepted");
    assert.equal(accepted.json().image.ref, PROCESSED_REF);
    assert.equal(accepted.json().image.source, "operator_photo");

    const afterAccept = await readCustomerProduct(app);
    assert.deepEqual(afterAccept.images, [PROCESSED_REF]);
    assert.equal((afterAccept as { imageProvenance?: unknown }).imageProvenance, undefined);

    const rollbackAfterImageAcceptance = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/catalog-publications/initial-import/rollback`,
      payload: {},
    });
    assert.equal(rollbackAfterImageAcceptance.statusCode, 409, rollbackAfterImageAcceptance.body);
    assert.equal(rollbackAfterImageAcceptance.json().code, "catalog.rollback_conflict");
    assert.deepEqual((await readCustomerProduct(app)).images, [PROCESSED_REF]);

    const workspace = await app.inject({
      method: "GET",
      url: `${OPERATOR_SCOPE}/product-images`,
    });
    assert.equal(workspace.statusCode, 200, workspace.body);
    const bread = workspace.json().products.find((product: { productId: string }) => product.productId === PRODUCT_ID);
    assert.ok(bread);
    assert.deepEqual(bread.image, {
      source: "operator_photo",
      ref: PROCESSED_REF,
      provenance: {
        original: {
          ref: `operator-photo-original:${staged.json().original.sha256}`,
          sha256: staged.json().original.sha256,
          filename: "bread.jpg",
          contentType: "image/jpeg",
        },
        processed: {
          ref: PROCESSED_REF,
          contentType: "image/webp",
          policyVersion: "v5-002-image-cleanup-v1",
        },
      },
    });

    const publicMedia = await app.inject({ method: "GET", url: PROCESSED_REF });
    assert.equal(publicMedia.statusCode, 200, publicMedia.body);
    assert.equal(publicMedia.headers["content-type"], "image/webp");
    assert.deepEqual(publicMedia.rawPayload, Buffer.from(WEBP_BYTES));

    const originalMedia = await app.inject({
      method: "GET",
      url: `${OPERATOR_SCOPE}/product-images/${encodeURIComponent(PRODUCT_ID)}/original`,
    });
    assert.equal(originalMedia.statusCode, 200, originalMedia.body);
    assert.equal(originalMedia.headers["content-type"], "image/jpeg");
    assert.deepEqual(originalMedia.rawPayload, Buffer.from(JPEG_BYTES));
  } finally {
    await app.close();
  }
});

test("image precedence: an existing Verified or validated OFF image prevents operator-photo replacement", async () => {
  const catalogState = createCatalogState();
  await seedStoreLocalProduct(catalogState, ["https://media.zapna.test/products/verified-bread.webp"]);
  let processorCalls = 0;
  const app = buildApp({
    authorizeMappingProfile: async () => ({ ok: true }),
    catalogState,
    productImageProcessor: async () => {
      processorCalls += 1;
      return {
        processedBytes: WEBP_BYTES,
        processedContentType: "image/webp",
      };
    },
  });

  try {
    const staged = await app.inject({
      method: "POST",
      url: `${OPERATOR_SCOPE}/product-image-proposals`,
      payload: {
        productId: PRODUCT_ID,
        listingId: LISTING_ID,
        originalFilename: "bread.jpg",
        contentType: "image/jpeg",
        imageBase64: Buffer.from(JPEG_BYTES).toString("base64"),
      },
    });

    assert.equal(staged.statusCode, 409, staged.body);
    assert.equal(staged.json().code, "product_image.higher_precedence_present");
    assert.equal(processorCalls, 0);
    const product = await readCustomerProduct(app);
    assert.deepEqual(product.images, ["https://media.zapna.test/products/verified-bread.webp"]);
  } finally {
    await app.close();
  }
});

async function assertProposalCountIsolation(
  reviewing: Readonly<{ storeId: string; outletId: string }>,
  busy: Readonly<{ storeId: string; outletId: string }>,
): Promise<void> {
  const catalogState = createCatalogState();
  const busyProducts = Array.from({ length: 32 }, (_, index) => ({
    productId: `product:busy-${index + 1}`,
    listingId: `listing:busy-${index + 1}`,
  }));
  await seedScopedProducts(catalogState, busy.storeId, busy.outletId, busyProducts);
  await seedScopedProducts(catalogState, reviewing.storeId, reviewing.outletId, [{
    productId: "product:reviewing",
    listingId: "listing:reviewing",
  }]);
  const app = buildApp({ authorizeMappingProfile: async () => ({ ok: true }), catalogState });

  try {
    const reviewingStage = await app.inject({
      method: "POST",
      url: operatorScope(reviewing.storeId, reviewing.outletId) + "/product-image-proposals",
      payload: proposalPayload("product:reviewing", "listing:reviewing"),
    });
    assert.equal(reviewingStage.statusCode, 201, reviewingStage.body);

    const busyStageStatuses: number[] = [];
    for (const product of busyProducts) {
      const staged = await app.inject({
        method: "POST",
        url: operatorScope(busy.storeId, busy.outletId) + "/product-image-proposals",
        payload: proposalPayload(product.productId, product.listingId),
      });
      busyStageStatuses.push(staged.statusCode);
    }
    assert.deepEqual(busyStageStatuses, [...Array(31).fill(201), 429]);

    const accepted = await app.inject({
      method: "POST",
      url: `${operatorScope(reviewing.storeId, reviewing.outletId)}/product-image-proposals/${reviewingStage.json().proposalId}/accept`,
      payload: { acceptProcessedImage: true },
    });
    assert.equal(accepted.statusCode, 200, accepted.body);
    assert.equal(accepted.json().productId, "product:reviewing");
  } finally {
    await app.close();
  }
}

function operatorScope(storeId: string, outletId: string): string {
  return `/api/v1/stores/${storeId}/outlets/${outletId}/operator`;
}

async function seedStoreLocalProduct(
  catalogState: CatalogState,
  images: readonly string[] = [],
): Promise<void> {
  await catalogState.publishFirstScope("store-1", "outlet-1", {
    publicationKey: "initial-import",
    result: {
      summary: { total: 1, published: 1, unpublished: 0 },
      rows: [
        {
          sourceRowNumber: 2,
          sourceProductIdentity: "BREAD-1",
          status: "published",
          productId: PRODUCT_ID,
          listingId: LISTING_ID,
          errors: [],
          warnings: [],
        },
      ],
    },
    products: [
      {
        id: PRODUCT_ID,
        name: "Store-made Bread",
        images,
        categoryId: "grocery-kitchen",
        etaMins: 0,
        variants: [
          {
            id: LISTING_ID,
            label: "1 loaf",
            price: 2800,
            mrp: 3000,
            displayPrice: "₹28",
            displayOriginalPrice: "₹30",
            displayDiscount: "7% OFF",
            unitLabel: "1 loaf",
            inStock: true,
            source: {
              sourceProductIdentity: "BREAD-1",
              itemCode: "BREAD-1",
              barcode: null,
              rawName: "STORE MADE BREAD",
              rawCategory: "BAKERY",
              sellingPricePaise: 2800,
              mrpPaise: 3000,
              stockQuantity: 4,
              onlineStockQuantity: 4,
              available: true,
            },
          },
        ],
      },
    ],
  });
}

async function seedScopedProducts(
  catalogState: CatalogState,
  storeId: string,
  outletId: string,
  products: readonly Readonly<{ productId: string; listingId: string }>[],
): Promise<void> {
  await catalogState.publishFirstScope(storeId, outletId, {
    publicationKey: `initial-import:${storeId}:${outletId}`,
    result: {
      summary: { total: products.length, published: products.length, unpublished: 0 },
      rows: products.map((product, index) => ({
        sourceRowNumber: index + 2,
        sourceProductIdentity: `SKU-${index + 1}`,
        status: "published" as const,
        productId: product.productId,
        listingId: product.listingId,
        errors: [],
        warnings: [],
      })),
    },
    products: products.map((product, index) => ({
      id: product.productId,
      name: `Scoped product ${index + 1}`,
      images: [],
      categoryId: "grocery-kitchen",
      etaMins: 0,
      variants: [{
        id: product.listingId,
        label: "1 unit",
        price: 1000,
        mrp: 1000,
        displayPrice: "₹10",
        displayOriginalPrice: "₹10",
        unitLabel: "1 unit",
        inStock: true,
        source: {
          sourceProductIdentity: `SKU-${index + 1}`,
          itemCode: `SKU-${index + 1}`,
          barcode: null,
          rawName: `SCOPED PRODUCT ${index + 1}`,
          rawCategory: "GROCERY",
          sellingPricePaise: 1000,
          mrpPaise: 1000,
          stockQuantity: 1,
          onlineStockQuantity: 1,
          available: true,
        },
      }],
    })),
  });
}

function proposalPayload(productId: string, listingId: string) {
  return {
    productId,
    listingId,
    originalFilename: "product.jpg",
    contentType: "image/jpeg",
    imageBase64: Buffer.from(JPEG_BYTES).toString("base64"),
  };
}

async function readCustomerProduct(app: ReturnType<typeof buildApp>) {
  const response = await app.inject({
    method: "GET",
    url: `/v1/catalog/products/${encodeURIComponent(PRODUCT_ID)}`,
    headers: CUSTOMER_HEADERS,
  });
  assert.equal(response.statusCode, 200, response.body);
  return response.json().data.product as { images: string[] };
}

const JPEG_BYTES = Uint8Array.from([
  0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01, 0xff, 0xd9,
]);
