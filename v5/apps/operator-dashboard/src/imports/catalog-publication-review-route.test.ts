import { describe, expect, it } from "vitest";
import { POST as PREVIEW_POST } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-publication-previews/route";
import { POST as ROLLBACK_POST } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-publications/[importId]/rollback/route";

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
  });
});
