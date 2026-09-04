import { describe, expect, it } from "vitest";
import { createCatalogState } from "@zapna/v5-api";
import { createMappingProfileGateway } from "../imports/mapping-profile-gateway";
import { POST as propose } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/product-image-proposals/route";
import { POST as accept } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/product-image-proposals/[proposalId]/accept/route";
import { GET as list } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/product-images/route";
import { GET as original } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/product-images/[productId]/original/route";

describe("deployed product imagery routes", () => {
  it("protects list, proposal, original provenance and acceptance through the operator gateway", async () => {
    const inputs: Array<[typeof list | typeof propose, string, string]> = [
      [list, "GET", "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/product-images"],
      [propose, "POST", "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/product-image-proposals"],
      [original, "GET", "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/product-images/product%3Abread/original"],
      [accept, "POST", "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/product-image-proposals/proposal-1/accept"],
    ];

    for (const [handler, method, url] of inputs) {
      const response = await handler(new Request(url, {
        method,
        ...(method === "POST" ? {
          headers: { "content-type": "application/json" },
          body: JSON.stringify({}),
        } : {}),
      }));
      expect(response.status, url).toBe(401);
      expect(await response.json()).toMatchObject({ code: "auth.operator_required" });
    }
  });

  it("forwards accepted public product-image bytes and immutable cache metadata without text conversion", async () => {
    const state = createCatalogState();
    const processedBytes = Uint8Array.from([
      0x52, 0x49, 0x46, 0x46, 0x04, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50,
    ]);
    const processedSha256 = "b".repeat(64);
    await state.publishFirstScope("store-1", "outlet-1", {
      publicationKey: "initial",
      result: { summary: { total: 0, published: 0, unpublished: 0 }, rows: [] },
      products: [{
        id: "product-1",
        name: "Bread",
        images: [],
        categoryId: "grocery-kitchen",
        etaMins: 0,
        variants: [{
          id: "listing-1",
          label: "1 loaf",
          price: 100,
          mrp: 100,
          displayPrice: "₹1",
          unitLabel: "1 loaf",
          inStock: true,
          source: {
            sourceProductIdentity: "BREAD-1",
            itemCode: "BREAD-1",
            barcode: null,
            rawName: "BREAD",
            rawCategory: "BAKERY",
            sellingPricePaise: 100,
            mrpPaise: 100,
            stockQuantity: 1,
            onlineStockQuantity: 1,
            available: true,
          },
        }],
      }],
    });
    const accepted = await state.acceptOperatorProductImage?.("store-1", "outlet-1", {
      proposalId: "proposal-1",
      expectedPublicationKey: "initial",
      productId: "product-1",
      processedRef: `/media/product-images/${processedSha256}.webp`,
      provenance: {
        source: "operator_photo",
        original: {
          ref: `operator-photo-original:sha256:${"a".repeat(64)}`,
          sha256: `sha256:${"a".repeat(64)}`,
          filename: "bread.jpg",
          contentType: "image/jpeg",
        },
        processed: {
          ref: `/media/product-images/${processedSha256}.webp`,
          contentType: "image/webp",
          policyVersion: "v5-002-image-cleanup-v1",
        },
      },
      asset: {
        productId: "product-1",
        listingId: "listing-1",
        original: {
          sha256: `sha256:${"a".repeat(64)}`,
          filename: "bread.jpg",
          contentType: "image/jpeg",
          bytes: Uint8Array.from([0xff, 0xd8, 0xff, 0xd9]),
        },
        processed: {
          sha256: processedSha256,
          contentType: "image/webp",
          bytes: processedBytes,
        },
      },
    });
    expect(accepted?.state).toBe("accepted");

    const gateway = createMappingProfileGateway(state);
    const response = await gateway(new Request(
      `https://operator.test/media/product-images/${processedSha256}.webp`,
    ));
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toBe("image/webp");
    expect(response.headers.get("cache-control")).toBe("public, max-age=31536000, immutable");
    expect(new Uint8Array(await response.arrayBuffer())).toEqual(processedBytes);
  });
});
