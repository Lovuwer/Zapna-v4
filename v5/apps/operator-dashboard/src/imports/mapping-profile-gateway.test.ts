import { describe, expect, it } from "vitest";
import { handleMappingProfileGateway } from "./mapping-profile-gateway";

function mappingRequest(storeId: string, outletId: string, authenticated = false): Request {
  return new Request(
    `https://operator.zapna.shop/api/v1/stores/${storeId}/outlets/${outletId}/operator/mapping-profile-proposals`,
    {
      method: "POST",
      headers: {
        "content-type": "application/json",
        ...(authenticated ? {
          cookie: "ory_kratos_session=test-session",
          "x-device-binding-proof": "binding-proof-123"
        } : {})
      },
      body: JSON.stringify({
        aiSampleDisclosureAcknowledged: true,
        sheetName: "Stock",
        headerRowNumber: 1,
        headers: ["ITEMCODE", "ITEMNAME"],
        rows: [["100482", "Coca-Cola 750ml"]]
      })
    }
  );
}

async function withOperatorApi(
  capabilities: readonly string[],
  workspace: Readonly<{ storeId: string; outletId: string }>,
  run: () => Promise<void>
): Promise<void> {
  const originalFetch = globalThis.fetch;
  const originalOrigin = process.env.ZAPNA_OPERATOR_API_ORIGIN;
  const originalMode = process.env.ZAPNA_OPERATOR_AUTH_MODE;
  process.env.ZAPNA_OPERATOR_API_ORIGIN = "http://localhost:3000";
  process.env.ZAPNA_OPERATOR_AUTH_MODE = "cookie";
  const upstreamPaths: string[] = [];

  globalThis.fetch = async (input) => {
    const request = input instanceof Request ? input : new Request(input);
    const path = new URL(request.url).pathname;
    upstreamPaths.push(path);
    if (path === "/v1/auth/session/context") {
      return new Response(JSON.stringify({
        data: {
          actor_id: "actor-1",
          actor_type: "operator",
          assurance_level: "aal1",
          capabilities: [...capabilities],
          device_binding_id: "device-1",
          expires_at: new Date(Date.now() + 60_000).toISOString(),
          tenant_id: "tenant-1"
        }
      }), { status: 200, headers: { "content-type": "application/json" } });
    }
    if (path === "/v1/operator/workspace") {
      return new Response(JSON.stringify({
        data: {
          actor_id: "actor-1",
          tenant_id: "tenant-1",
          store_id: workspace.storeId,
          outlet_id: workspace.outletId
        }
      }), { status: 200, headers: { "content-type": "application/json" } });
    }
    throw new Error(`unexpected upstream request: ${path}`);
  };

  try {
    await run();
    expect(upstreamPaths.some((path) => path.includes("generativelanguage"))).toBe(false);
  } finally {
    globalThis.fetch = originalFetch;
    if (originalOrigin === undefined) delete process.env.ZAPNA_OPERATOR_API_ORIGIN;
    else process.env.ZAPNA_OPERATOR_API_ORIGIN = originalOrigin;
    if (originalMode === undefined) delete process.env.ZAPNA_OPERATOR_AUTH_MODE;
    else process.env.ZAPNA_OPERATOR_AUTH_MODE = originalMode;
  }
}

describe("mapping profile gateway", () => {
  it("serves the operator /api/v1 mapping seam and fails closed before mapping logic", async () => {
    const response = await handleMappingProfileGateway(mappingRequest("store-1", "outlet-1"));

    expect(response.status).toBe(401);
    expect(await response.json()).toMatchObject({ code: "auth.operator_required" });
  });

  it("requires the mapping capabilities before invoking mapping logic", async () => {
    await withOperatorApi(["mapping.run.create"], { storeId: "store-1", outletId: "outlet-1" }, async () => {
      const response = await handleMappingProfileGateway(mappingRequest("store-1", "outlet-1", true));
      expect(response.status).toBe(403);
      expect(await response.json()).toMatchObject({ code: "auth.capability_denied" });
    });
  });

  it("binds store and outlet path parameters to the server-issued operator workspace", async () => {
    await withOperatorApi(
      ["mapping.run.create", "mapping.suggestion.review"],
      { storeId: "store-owned", outletId: "outlet-owned" },
      async () => {
        const response = await handleMappingProfileGateway(mappingRequest("store-other", "outlet-other", true));
        expect(response.status).toBe(403);
        expect(await response.json()).toMatchObject({ code: "auth.scope_denied" });
      }
    );
  });
});
