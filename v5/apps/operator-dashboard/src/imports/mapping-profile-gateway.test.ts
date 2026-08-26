import { describe, expect, it } from "vitest";
import { handleMappingProfileGateway } from "./mapping-profile-gateway";

describe("mapping profile gateway", () => {
  it("serves the operator /api/v1 mapping seam and fails closed before mapping logic", async () => {
    const response = await handleMappingProfileGateway(new Request(
      "https://operator.zapna.shop/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
      {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          aiSampleDisclosureAcknowledged: true,
          sheetName: "Stock",
          headerRowNumber: 1,
          headers: ["ITEMCODE", "ITEMNAME"],
          rows: [["100482", "Coca-Cola 750ml"]]
        })
      }
    ));

    expect(response.status).toBe(401);
    expect(await response.json()).toMatchObject({ code: "auth.operator_required" });
  });
});
