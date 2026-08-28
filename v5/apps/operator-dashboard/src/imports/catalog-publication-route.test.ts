import { describe, expect, it } from "vitest";
import { POST } from "../app/api/v1/stores/[storeId]/outlets/[outletId]/operator/catalog-publications/route";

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
  });
});
