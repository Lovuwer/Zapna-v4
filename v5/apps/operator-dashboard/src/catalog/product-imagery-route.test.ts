import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { POST as propose } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/product-image-proposals/route";
import { POST as accept } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/product-image-proposals/[proposalId]/accept/route";
import { GET as list } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/product-images/route";
import { GET as original } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/product-images/[productId]/original/route";
import { GET as publicImage } from "../app/media/product-images/[filename]/route";

const originalOrigin = process.env.ZAPNA_V5_API_ORIGIN;
const originalFetch = globalThis.fetch;

beforeEach(() => {
  process.env.ZAPNA_V5_API_ORIGIN = "https://v5-api.example.test";
});

afterEach(() => {
  globalThis.fetch = originalFetch;
  if (originalOrigin === undefined) delete process.env.ZAPNA_V5_API_ORIGIN;
  else process.env.ZAPNA_V5_API_ORIGIN = originalOrigin;
});

describe("deployed product imagery routes", () => {
  it("thin-proxies protected imagery operations to the standalone V5 API", async () => {
    const paths: string[] = [];
    globalThis.fetch = vi.fn(async (request: Request) => {
      paths.push(new URL(request.url).pathname);
      return Response.json({ code: "auth.operator_required" }, { status: 401 });
    }) as typeof fetch;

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

    expect(paths).toEqual([
      "/api/v1/stores/store-1/outlets/outlet-1/operator/product-images",
      "/api/v1/stores/store-1/outlets/outlet-1/operator/product-image-proposals",
      "/api/v1/stores/store-1/outlets/outlet-1/operator/product-images/product%3Abread/original",
      "/api/v1/stores/store-1/outlets/outlet-1/operator/product-image-proposals/proposal-1/accept",
    ]);
  });

  it("forwards accepted public product-image bytes and immutable cache metadata", async () => {
    const processedBytes = Uint8Array.from([
      0x52, 0x49, 0x46, 0x46, 0x04, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50,
    ]);
    const processedSha256 = "b".repeat(64);
    let seenPath = "";
    globalThis.fetch = vi.fn(async (request: Request) => {
      seenPath = new URL(request.url).pathname;
      return new Response(processedBytes, {
        status: 200,
        headers: {
          "cache-control": "public, max-age=31536000, immutable",
          "content-type": "image/webp",
        },
      });
    }) as typeof fetch;

    const response = await publicImage(new Request(
      `https://operator.test/media/product-images/${processedSha256}.webp`,
    ));

    expect(seenPath).toBe(`/media/product-images/${processedSha256}.webp`);
    expect(response.status).toBe(200);
    expect(response.headers.get("content-type")).toBe("image/webp");
    expect(response.headers.get("cache-control")).toBe("public, max-age=31536000, immutable");
    expect(new Uint8Array(await response.arrayBuffer())).toEqual(processedBytes);
  });
});
