import { describe, expect, it } from "vitest";
import type { OperatorDashboardApiClient } from "../api-client";
import { OPERATOR_IMPORT_WORKSPACE_CAPABILITIES } from "../auth/operator-access";
import { bootstrapOwnerImport } from "./owner-import-bootstrap";

const actorId = "11111111-1111-4111-8111-111111111111";
const tenantId = "22222222-2222-4222-8222-222222222222";
const storeId = "33333333-3333-4333-8333-333333333333";
const outletId = "44444444-4444-4444-8444-444444444444";

describe("owner import bootstrap", () => {
  it("derives import scope for a non-owner operator from the authenticated workspace", async () => {
    const api = createApi();

    const result = await bootstrapOwnerImport(api, async () => "opaque-device-proof");

    expect(result.bootstrap.ok).toBe(true);
    expect("scope" in result ? result.scope : null).toEqual({ storeId, outletId });
  });

  it("fails closed when the store shell does not belong to the authenticated tenant", async () => {
    const api = createApi({
      actor_id: actorId,
      tenant_id: "55555555-5555-4555-8555-555555555555",
      store_id: storeId,
      outlet_id: outletId,
      name: "Wrong tenant",
      status: "setup"
    });

    const result = await bootstrapOwnerImport(api, async () => "opaque-device-proof");

    expect(result).toEqual({
      bootstrap: {
        ok: false,
        failure: { code: "session_invalid", retryable: false }
      }
    });
  });
});

function createApi(shell = {
  actor_id: actorId,
  tenant_id: tenantId,
  store_id: storeId,
  outlet_id: outletId,
  name: "Pilot supermarket",
  status: "setup"
}): OperatorDashboardApiClient {
  return {
    getAuthSessionContext: async () => ({
      ok: true,
      status: 200,
      data: {
        actor_id: actorId,
        actor_type: "tenant_member",
        assurance_level: "aal2",
        capabilities: [...OPERATOR_IMPORT_WORKSPACE_CAPABILITIES],
        device_binding_id: "66666666-6666-4666-8666-666666666666",
        expires_at: new Date(Date.now() + 60_000).toISOString(),
        session_context_id: "77777777-7777-4777-8777-777777777777",
        tenant_id: tenantId
      }
    }),
    readOperatorWorkspace: async () => ({ ok: true, status: 200, data: shell })
  } as unknown as OperatorDashboardApiClient;
}
