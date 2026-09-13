import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { POST } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-publications/route";

const originalOrigin = process.env.ZAPNA_V5_API_ORIGIN;
const originalFetch = globalThis.fetch;
let seenPath = "";

beforeEach(() => {
  process.env.ZAPNA_V5_API_ORIGIN = "https://v5-api.example.test";
  seenPath = "";
  globalThis.fetch = vi.fn(async (request: Request) => {
    seenPath = new URL(request.url).pathname;
    return Response.json({ code: "auth.operator_required" }, { status: 401 });
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = originalFetch;
  if (originalOrigin === undefined) delete process.env.ZAPNA_V5_API_ORIGIN;
  else process.env.ZAPNA_V5_API_ORIGIN = originalOrigin;
});

describe("deployed catalog publication route", () => {
  it("delegates the public operator path through the protected gateway", async () => {
    const response = await POST(new Request(
      "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publications",
      {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({}),
      },
    ));

    expect(response.status).toBe(401);
    expect(await response.json()).toMatchObject({
      code: "auth.operator_required",
    });
    expect(seenPath).toBe("/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publications");
  });
});
