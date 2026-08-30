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
