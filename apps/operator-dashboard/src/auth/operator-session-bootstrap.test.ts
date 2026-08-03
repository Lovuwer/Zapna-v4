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

  it("forwards the authoritative expected version and exposes verify through the same session facade", async () => {
    const createCalls: unknown[] = [];
    const verifyCalls: unknown[] = [];
    const api = {
      getAuthSessionContext: async () => ({ ok: true as const, data: response, status: 200 }),
      createAuthStepUpChallenge: async (input: unknown) => {
        createCalls.push(input);
        return {
          ok: true as const,
          status: 201,
          data: {
            action_key: "catalog_import_apply",
            challenge_id: "challenge-1",
            expires_in_seconds: 120,
            nonce: "nonce-1",
            required_proof_methods: ["totp"]
          }
        };
      },
      verifyAuthStepUpChallenge: async (input: unknown) => {
        verifyCalls.push(input);
        return { ok: true as const, status: 200, data: { step_up_token: "token-1", action_key: "catalog_import_apply", expires_in_seconds: 120, token_claims: { aud: "step_up", capability: "catalog.import.apply", target_hash: "target-1", nonce_hash: "nonce-1" } } };
      }
    } as any;
    const result = await bootstrapOperatorSession(api, async () => "opaque-device-proof");
    expect(result.ok).toBe(true);
    if (!result.ok) return;
    await result.session.createStepUpChallenge({ actionKey: "catalog_import_apply", targetType: "catalog_import_run", targetId: "import-1", expectedVersion: 17, caseId: null });
    await result.session.verifyStepUpChallenge({ challengeId: "challenge-1", nonce: "nonce-1", proofMethod: "totp", proofEvidenceRef: "opaque-evidence-ref" });
    expect(createCalls).toEqual([expect.objectContaining({ expectedVersion: 17 })]);
    expect(verifyCalls).toEqual([expect.objectContaining({ challengeId: "challenge-1", nonce: "nonce-1", proofMethod: "totp", proofEvidenceRef: "opaque-evidence-ref", idempotencyKey: expect.any(String) })]);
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

  it("accepts the V2-026 tenant_member actor type without inventing owner authority", async () => {
    const api = {
      getAuthSessionContext: async () => ({
        ok: true as const,
        data: { ...response, actor_type: "tenant_member" },
        status: 200
      })
    } as any;

    const result = await bootstrapOperatorSession(api, async () => "opaque-device-proof");

    expect(result.ok).toBe(true);
    if (result.ok) expect(result.session.access).toMatchObject({ allowed: true, role: "operator" });
  });

  it("projects owner UI authority only when both owner mapping capabilities are server-issued", async () => {
    const api = {
      getAuthSessionContext: async () => ({
        ok: true as const,
        data: {
          ...response,
          actor_type: "tenant_member",
          capabilities: [
            ...IMPORT_CONTROL_ROOM_CAPABILITIES,
            "mapping.profile.activate",
            "mapping.profile.revoke"
          ]
        },
        status: 200
      })
    } as any;

    const result = await bootstrapOperatorSession(api, async () => "opaque-device-proof");

    expect(result.ok).toBe(true);
    if (result.ok) expect(result.session.access).toMatchObject({ allowed: true, role: "owner" });
  });
});
