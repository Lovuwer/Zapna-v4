import { describe, expect, it } from "vitest";
import { bootstrapOperatorSession } from "./operator-session-bootstrap";
import { IMPORT_CONTROL_ROOM_CAPABILITIES } from "./operator-access";

const response = {
  actor_id: "actor-1",
  actor_type: "operator",
  assurance_level: "strong",
  capabilities: [...IMPORT_CONTROL_ROOM_CAPABILITIES],
  device_binding_id: "device-1",
  expires_at: "2999-01-01T00:00:00.000Z",
  tenant_id: "tenant-1"
};

describe("operator session bootstrap", () => {
  it("uses a fresh proof and returns only safe session facts", async () => {
    const calls: unknown[] = [];
    const api = { getAuthSessionContext: async (input: unknown) => { calls.push(input); return { ok: true as const, data: response, status: 200 }; }, createAuthStepUpChallenge: async () => ({ ok: false as const, status: 403, error: { code: "auth.step_up_required", title: "Step up", retryable: false } }) } as any;
    const result = await bootstrapOperatorSession(api, async () => "opaque-device-proof");
    expect(result.ok).toBe(true);
    expect(calls).toHaveLength(1);
    expect(result.ok && "deviceBindingProof" in result.session.facts).toBe(false);
  });

  it("fails closed when the device proof is absent", async () => {
    const api = { getAuthSessionContext: async () => { throw new Error("must not call"); } } as any;
    const result = await bootstrapOperatorSession(api, async () => "");
    expect(result).toEqual({ ok: false, failure: { code: "device_binding_failed", retryable: true } });
  });

  it.each([
    ["malformed expiry", { ...response, expires_at: "not-a-date" }],
    ["non-string tenant", { ...response, tenant_id: 123 }],
    ["blank actor", { ...response, actor_id: " " }],
    ["malformed capabilities", { ...response, capabilities: ["upload.request", 7] }]
  ])("fails closed for a %s safe response", async (_label, malformed) => {
    const api = {
      getAuthSessionContext: async () => ({ ok: true as const, data: malformed, status: 200 })
    } as any;
    await expect(bootstrapOperatorSession(api, async () => "opaque-device-proof")).resolves.toEqual({
      ok: false,
      failure: { code: "session_invalid", retryable: false }
    });
  });
});
