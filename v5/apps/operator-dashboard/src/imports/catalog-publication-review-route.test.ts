import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { POST as PREVIEW_POST } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-publication-previews/route";
import { POST as ROLLBACK_POST } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-publications/[importId]/rollback/route";

const originalOrigin = process.env.ZAPNA_V5_API_ORIGIN;
const originalFetch = globalThis.fetch;
let paths: string[] = [];

beforeEach(() => {
  process.env.ZAPNA_V5_API_ORIGIN = "https://v5-api.example.test";
  paths = [];
  globalThis.fetch = vi.fn(async (request: Request) => {
    paths.push(new URL(request.url).pathname);
    return Response.json({ code: "auth.operator_required" }, { status: 401 });
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = originalFetch;
  if (originalOrigin === undefined) delete process.env.ZAPNA_V5_API_ORIGIN;
  else process.env.ZAPNA_V5_API_ORIGIN = originalOrigin;
});

describe("deployed catalog import review routes", () => {
  it("keeps preview and rollback behind the protected operator gateway", async () => {
    const preview = await PREVIEW_POST(new Request(
      "https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publication-previews",
      { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({}) },
    ));
    expect(preview.status).toBe(401);
    expect(await preview.json()).toMatchObject({ code: "auth.operator_required" });

    const rollback = await ROLLBACK_POST(new Request(
      `https://operator.test/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publications/${"a".repeat(64)}/rollback`,
      { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({}) },
    ));
    expect(rollback.status).toBe(401);
    expect(await rollback.json()).toMatchObject({ code: "auth.operator_required" });
    expect(paths).toEqual([
      "/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publication-previews",
      `/api/v1/stores/store-1/outlets/outlet-1/operator/catalog-publications/${"a".repeat(64)}/rollback`,
    ]);
  });
});
