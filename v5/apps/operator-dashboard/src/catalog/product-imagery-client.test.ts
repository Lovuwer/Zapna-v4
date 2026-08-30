import { describe, expect, it, vi } from "vitest";
import { createProductImageryClient } from "./product-imagery-client";

describe("product imagery client", () => {
  it("uses the protected V5 product-image paths and sends the genuine file bytes for review", async () => {
    const requests: Request[] = [];
    const fetch = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const absolute = typeof input === "string" ? new URL(input, "https://operator.test") : input;
      const request = new Request(absolute, init);
      requests.push(request);
      if (request.method === "GET") {
        return Response.json({
          products: [{
            productId: "product:bread",
            listingId: "listing:bread",
            sourceProductIdentity: "BREAD-1",
            displayName: "Store-made Bread",
            brand: null,
            variantLabel: "1 loaf",
            image: { source: "placeholder", ref: null, provenance: null },
          }],
        });
      }
      if (request.url.endsWith("/accept")) {
        return Response.json({
          state: "accepted",
          productId: "product:bread",
          listingId: "listing:bread",
          image: { source: "operator_photo", ref: `/media/product-images/${"c".repeat(64)}.jpg`, provenance: {} },
        });
      }
      return Response.json({
        proposalId: "proposal-1",
        state: "ready_for_review",
        productId: "product:bread",
        listingId: "listing:bread",
        displayName: "Store-made Bread",
        original: {
          ref: `operator-photo-original:sha256:${"a".repeat(64)}`,
          sha256: `sha256:${"a".repeat(64)}`,
          filename: "bread.jpg",
          contentType: "image/jpeg",
        },
        processed: {
          ref: `/media/product-images/${"b".repeat(64)}.webp`,
          sha256: `sha256:${"b".repeat(64)}`,
          contentType: "image/webp",
          previewDataUrl: "data:image/webp;base64,UklGRgQAAABXRUJQ",
        },
        policy: {
          version: "v5-002-image-cleanup-v1",
          allowedEdits: ["crop_or_straighten"],
          prohibitedEdits: ["redesign_packaging"],
        },
      }, { status: 201 });
    });
    const client = createProductImageryClient({
      authMode: "cookie",
      deviceBindingProof: async () => "proof-1",
      fetch: fetch as typeof globalThis.fetch,
    });
    const scope = { storeId: "store-1", outletId: "outlet-1" };

    const listed = await client.list({ scope });
    expect(listed.ok).toBe(true);

    const bytes = Uint8Array.from([0xff, 0xd8, 0xff, 0xd9]);
    const file = new File([bytes], "bread.jpg", { type: "image/jpeg" });
    Object.defineProperty(file, "arrayBuffer", { value: async () => bytes.buffer });
    const staged = await client.propose({
      scope,
      productId: "product:bread",
      listingId: "listing:bread",
      file,
    });
    expect(staged.ok).toBe(true);
    const accepted = await client.accept({ scope, proposalId: "proposal-1" });
    expect(accepted.ok).toBe(true);

    expect(requests.map((request) => new URL(request.url).pathname)).toEqual([
      "/api/v1/stores/store-1/outlets/outlet-1/operator/product-images",
      "/api/v1/stores/store-1/outlets/outlet-1/operator/product-image-proposals",
      "/api/v1/stores/store-1/outlets/outlet-1/operator/product-image-proposals/proposal-1/accept",
    ]);
    expect(requests.every((request) => request.credentials === "include")).toBe(true);
    expect(requests.every((request) => request.headers.get("X-Device-Binding-Proof") === "proof-1")).toBe(true);
    expect(await requests[1]!.clone().json()).toEqual({
      productId: "product:bread",
      listingId: "listing:bread",
      originalFilename: "bread.jpg",
      contentType: "image/jpeg",
      imageBase64: Buffer.from(bytes).toString("base64"),
    });
    expect(await requests[2]!.clone().json()).toEqual({ acceptProcessedImage: true });
  });
});
