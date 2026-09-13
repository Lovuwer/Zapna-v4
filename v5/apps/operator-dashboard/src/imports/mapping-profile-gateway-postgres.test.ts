import { afterEach, describe, expect, it } from "vitest";
import { createPostgresCatalogState } from "@zapna/v5-api";
import { createMappingProfileGateway } from "./mapping-profile-gateway";

const TEST_DATABASE_URL = process.env.ZAPNA_V5_TEST_DATABASE_URL;
const postgresIt = TEST_DATABASE_URL ? it : it.skip;
const originalFetch = globalThis.fetch;
const originalOrigin = process.env.ZAPNA_OPERATOR_API_ORIGIN;
const originalMode = process.env.ZAPNA_OPERATOR_AUTH_MODE;
const originalApiKey = process.env.GEMINI_API_KEY;
const originalModel = process.env.GEMINI_MODEL;

afterEach(() => {
  globalThis.fetch = originalFetch;
  restore("ZAPNA_OPERATOR_API_ORIGIN", originalOrigin);
  restore("ZAPNA_OPERATOR_AUTH_MODE", originalMode);
  restore("GEMINI_API_KEY", originalApiKey);
  restore("GEMINI_MODEL", originalModel);
});

describe("mapping profile gateway durable owner session", () => {
  postgresIt("shares proposal, confirmed profile, resume, and matching-profile reuse across independently composed gateways", async () => {
    process.env.ZAPNA_OPERATOR_API_ORIGIN = "http://localhost:3000";
    process.env.ZAPNA_OPERATOR_AUTH_MODE = "cookie";
    process.env.GEMINI_API_KEY = "test-key";
    process.env.GEMINI_MODEL = "gemini-test";

    const token = `${process.pid}-${Date.now()}`;
    const storeId = `gateway-store-${token}`;
    const outletId = `gateway-outlet-${token}`;
    const headers = ["ITEMCODE", "ITEMNAME", "SELLINGPRICE", "STOCK"];
    const targets = ["item_code", "display_name", "selling_price_paise", "stock_quantity"];
    let mappingProviderCalls = 0;

    globalThis.fetch = async (input, init) => {
      const request = input instanceof Request ? input : new Request(input, init);
      const url = new URL(request.url);
      if (url.hostname.includes("generativelanguage.googleapis.com")) {
        mappingProviderCalls += 1;
        const body = JSON.parse(await request.text()) as { contents?: readonly { parts?: readonly { text?: string }[] }[] };
        const providerInput = JSON.parse(body.contents?.[0]?.parts?.[0]?.text ?? "{}") as { headers?: readonly string[] };
        return new Response(JSON.stringify({ candidates: [{ content: { parts: [{ text: JSON.stringify({
          mappings: (providerInput.headers ?? headers).map((sourceHeader) => ({
            sourceHeader,
            targetField: sourceHeader === "BRAND" ? "brand" : targets[headers.indexOf(sourceHeader)] ?? null,
            confidence: 0.99,
            explanation: "The source column matches this commerce fact.",
          })),
          uncertainties: [],
        }) }] } }] }), { status: 200, headers: { "content-type": "application/json" } });
      }
      if (url.pathname === "/v1/auth/session/context") {
        return new Response(JSON.stringify({ data: {
          actor_id: "actor-1",
          actor_type: "operator",
          assurance_level: "aal1",
          capabilities: ["mapping.run.create", "mapping.suggestion.review", "mapping.profile.create", "mapping.profile.read"],
          device_binding_id: "device-1",
          expires_at: new Date(Date.now() + 60_000).toISOString(),
          tenant_id: "tenant-1",
        } }), { status: 200, headers: { "content-type": "application/json" } });
      }
      if (url.pathname === "/v1/operator/workspace") {
        return new Response(JSON.stringify({ data: {
          actor_id: "actor-1",
          tenant_id: "tenant-1",
          store_id: storeId,
          outlet_id: outletId,
        } }), { status: 200, headers: { "content-type": "application/json" } });
      }
      throw new Error(`unexpected upstream request: ${url}`);
    };

    const stateA = createPostgresCatalogState(TEST_DATABASE_URL);
    const stateB = createPostgresCatalogState(TEST_DATABASE_URL);
    const stateC = createPostgresCatalogState(TEST_DATABASE_URL);
    const gatewayA = createMappingProfileGateway(stateA);
    const gatewayB = createMappingProfileGateway(stateB);
    const gatewayC = createMappingProfileGateway(stateC);
    const authHeaders = {
      "content-type": "application/json",
      cookie: "ory_kratos_session=test-session",
      "x-device-binding-proof": "binding-proof-123",
    };
    const base = `https://operator.zapna.shop/api/v1/stores/${storeId}/outlets/${outletId}/operator`;

    try {
      const proposal = await gatewayA(new Request(`${base}/mapping-profile-proposals`, {
        method: "POST",
        headers: authHeaders,
        body: JSON.stringify({
          aiSampleDisclosureAcknowledged: true,
          parseRunId: "parse-gateway-1",
          parseRunVersion: 1,
          sheetName: "Stock",
          headerRowNumber: 1,
          headers,
          rows: [["SKU-1", "Cola 750ml", "42", "14"]],
          sourceProductIdentity: "ITEMCODE",
        }),
      }));
      expect(proposal.status).toBe(201);
      const proposalId = (await proposal.json() as { proposalId: string }).proposalId;

      const confirmed = await gatewayB(new Request(`${base}/mapping-profiles`, {
        method: "POST",
        headers: authHeaders,
        body: JSON.stringify({
          proposalId,
          humanConfirmed: true,
          mappings: headers.map((sourceHeader, index) => ({ sourceHeader, targetField: targets[index] })),
        }),
      }));
      expect(confirmed.status).toBe(201);
      const mappingProfileId = (await confirmed.json() as { mappingProfileId: string }).mappingProfileId;

      const resumed = await gatewayC(new Request(`${base}/owner-import-session?parseRunId=parse-gateway-1&parseRunVersion=1`, {
        method: "GET",
        headers: authHeaders,
      }));
      expect(resumed.status).toBe(200);
      expect(await resumed.json()).toMatchObject({
        parseRunId: "parse-gateway-1",
        parseRunVersion: 1,
        mappingProposal: { proposalId },
        mappingProfile: { mappingProfileId },
      });

      const recurring = await gatewayC(new Request(`${base}/mapping-profile-proposals`, {
        method: "POST",
        headers: authHeaders,
        body: JSON.stringify({
          aiSampleDisclosureAcknowledged: true,
          parseRunId: "parse-gateway-2",
          parseRunVersion: 2,
          sheetName: "Stock",
          headerRowNumber: 1,
          headers: [...headers, "BRAND"],
          rows: [["SKU-1", "Cola 750ml", "43", "12", ""]],
          sourceProductIdentity: "ITEMCODE",
        }),
      }));
      expect(recurring.status).toBe(200);
      expect(await recurring.json()).toMatchObject({ reusedMappingProfile: { mappingProfileId } });
      expect(mappingProviderCalls).toBe(1);
    } finally {
      await Promise.all([stateA.close(), stateB.close(), stateC.close()]);
    }
  }, 15_000);
});

function restore(name: string, value: string | undefined): void {
  if (value === undefined) delete process.env[name];
  else process.env[name] = value;
}
