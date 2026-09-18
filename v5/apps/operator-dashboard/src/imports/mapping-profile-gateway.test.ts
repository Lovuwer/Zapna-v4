import { describe, expect, it } from "vitest";
import { createCatalogState } from "@zapna/v5-api";
import { createMappingProfileGateway } from "./mapping-profile-gateway";

const handleMappingProfileGateway = createMappingProfileGateway(createCatalogState());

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

  it("does not forward legacy parse-run rows through the mapping gateway", async () => {
    const originalFetch = globalThis.fetch;
    const originalOrigin = process.env.ZAPNA_OPERATOR_API_ORIGIN;
    const originalMode = process.env.ZAPNA_OPERATOR_AUTH_MODE;
    const originalApiKey = process.env.GEMINI_API_KEY;
    const originalModel = process.env.GEMINI_MODEL;
    process.env.ZAPNA_OPERATOR_API_ORIGIN = "http://localhost:3000";
    process.env.ZAPNA_OPERATOR_AUTH_MODE = "cookie";
    process.env.GEMINI_API_KEY = "test-key";
    process.env.GEMINI_MODEL = "gemini-test";
    const headers = ["ITEMCODE", "BARCODE", "ITEMNAME", "MRP", "SELLINGPRICE", "STOCK"];
    const targets = ["item_code", "barcode", "display_name", "mrp_paise", "selling_price_paise", "stock_quantity"];
    const upstreamPaths: string[] = [];

    globalThis.fetch = async (input) => {
      const request = input instanceof Request ? input : new Request(input);
      const url = new URL(request.url);
      upstreamPaths.push(url.pathname);
      if (url.hostname.includes("generativelanguage.googleapis.com")) {
        return new Response(JSON.stringify({
          candidates: [{ content: { parts: [{ text: JSON.stringify({
            mappings: headers.map((sourceHeader, index) => ({
              sourceHeader,
              targetField: targets[index],
              confidence: 0.99,
              explanation: "The source column matches this field.",
            })),
            uncertainties: [],
          }) }] } }],
        }), { status: 200, headers: { "content-type": "application/json" } });
      }
      if (url.pathname === "/v1/auth/session/context") {
        return new Response(JSON.stringify({ data: {
          actor_id: "actor-1", actor_type: "operator", assurance_level: "aal1",
          capabilities: ["mapping.run.create", "mapping.suggestion.review", "mapping.profile.create", "catalog.import.validate"],
          device_binding_id: "device-1", expires_at: new Date(Date.now() + 60_000).toISOString(), tenant_id: "tenant-1",
        } }), { status: 200, headers: { "content-type": "application/json" } });
      }
      if (url.pathname === "/v1/operator/workspace") {
        return new Response(JSON.stringify({ data: {
          actor_id: "actor-1", tenant_id: "tenant-1", store_id: "store-1", outlet_id: "outlet-1",
        } }), { status: 200, headers: { "content-type": "application/json" } });
      }
      if (url.pathname === "/v1/imports/parse-runs/parse-run-7") {
        return new Response(JSON.stringify({ data: {
          parse_run_id: "parse-run-7", version: 7, state: "staged", row_count_staged: 1,
          created_at: "2026-08-30T04:00:00.000Z",
        } }), { status: 200, headers: { "content-type": "application/json" } });
      }
      if (url.pathname === "/v1/imports/parse-runs/parse-run-7/rows") {
        return new Response(JSON.stringify({ data: {
          rows: [{
            staged_row_id: "row-1", source_sheet_name: "Stock", source_columns: headers, source_row_number: 2,
            row_hash: "hash-1", normalized_values: {
              "column:1": "100482", "column:2": "8901234567890", "column:3": "Coca-Cola 750ml",
              "column:4": "45.00", "column:5": "42.00", "column:6": "17",
            }, parser_errors: [],
          }],
          page: {},
        } }), { status: 200, headers: { "content-type": "application/json" } });
      }
      throw new Error(`unexpected upstream request: ${url.pathname}`);
    };

    const authenticatedHeaders = {
      "content-type": "application/json",
      cookie: "ory_kratos_session=test-session",
      "x-device-binding-proof": "binding-proof-123",
    };
    try {
      const proposal = await handleMappingProfileGateway(new Request(
        "https://operator.zapna.shop/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profile-proposals",
        { method: "POST", headers: authenticatedHeaders, body: JSON.stringify({
          aiSampleDisclosureAcknowledged: true, sheetName: "Stock", headerRowNumber: 1, headers,
          rows: [["100482", "8901234567890", "Coca-Cola 750ml", "45.00", "42.00", "17"]],
          sourceProductIdentity: "ITEMCODE",
        }) },
      ));
      expect(proposal.status).toBe(201);
      const proposalBody = await proposal.json() as { proposalId: string };

      const profile = await handleMappingProfileGateway(new Request(
        "https://operator.zapna.shop/api/v1/stores/store-1/outlets/outlet-1/operator/mapping-profiles",
        { method: "POST", headers: authenticatedHeaders, body: JSON.stringify({
          proposalId: proposalBody.proposalId, humanConfirmed: true,
          mappings: headers.map((sourceHeader, index) => ({ sourceHeader, targetField: targets[index] })),
        }) },
      ));
      expect(profile.status).toBe(201);
      const profileBody = await profile.json() as { mappingProfileId: string };

      const preview = await handleMappingProfileGateway(new Request(
        "https://operator.zapna.shop/api/v1/stores/store-1/outlets/outlet-1/operator/source-sku-previews",
        { method: "POST", headers: authenticatedHeaders, body: JSON.stringify({
          mappingProfileId: profileBody.mappingProfileId, parseRunId: "parse-run-7", parseRunVersion: 7, pageSize: 100,
        }) },
      ));
      expect(preview.status).toBe(503);
      expect(await preview.json()).toMatchObject({ code: "system.dependency_unready" });
      expect(upstreamPaths.some((path) => path.includes("/v1/imports/parse-runs/"))).toBe(false);
    } finally {
      globalThis.fetch = originalFetch;
      if (originalOrigin === undefined) delete process.env.ZAPNA_OPERATOR_API_ORIGIN; else process.env.ZAPNA_OPERATOR_API_ORIGIN = originalOrigin;
      if (originalMode === undefined) delete process.env.ZAPNA_OPERATOR_AUTH_MODE; else process.env.ZAPNA_OPERATOR_AUTH_MODE = originalMode;
      if (originalApiKey === undefined) delete process.env.GEMINI_API_KEY; else process.env.GEMINI_API_KEY = originalApiKey;
      if (originalModel === undefined) delete process.env.GEMINI_MODEL; else process.env.GEMINI_MODEL = originalModel;
    }
  });

  it("binds store and outlet path parameters to the server-issued operator workspace", async () => {
    await withOperatorApi(
      ["mapping.run.create", "mapping.suggestion.review", "mapping.profile.create", "catalog.import.validate"],
      { storeId: "store-owned", outletId: "outlet-owned" },
      async () => {
        const response = await handleMappingProfileGateway(mappingRequest("store-other", "outlet-other", true));
        expect(response.status).toBe(403);
        expect(await response.json()).toMatchObject({ code: "auth.scope_denied" });
      }
    );
  });
});
