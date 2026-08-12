import { describe, expect, it, vi } from "vitest";
import {
  createOperatorStepUpCoordinator,
  obtainOperatorStepUpProof
} from "./operator-step-up-coordinator";

const sessionFacts = {
  actorId: "actor-1",
  actorType: "operator",
  tenantId: "tenant-1",
  deviceBindingId: "device-1",
  assuranceLevel: "strong",
  expiresAt: "2999-01-01T00:00:00.000Z",
  capabilities: []
};

function session(overrides: Record<string, unknown> = {}) {
  return {
    facts: sessionFacts,
    access: { allowed: true, role: "owner", capabilities: new Set<string>() },
    createStepUpChallenge: vi.fn(async () => ({
      ok: true as const,
      status: 201,
      data: {
        actionKey: "catalog_import_apply",
        challengeId: "challenge-1",
        expiresInSeconds: 120,
        nonce: "nonce-1",
        requiredProofMethods: ["totp"]
      }
    })),
    verifyStepUpChallenge: vi.fn(async () => ({
      ok: true as const,
      status: 200,
      data: {
        action_key: "catalog_import_apply",
        expires_in_seconds: 90,
        step_up_token: "opaque-step-up-token",
        token_claims: {
          aud: "step_up",
          capability: "catalog.import.apply",
          target_hash: "v1:target-hash",
          nonce_hash: "v1:nonce-hash"
        }
      }
    })),
    ...overrides
  } as any;
}

describe("operator step-up coordinator", () => {
  it("binds challenge creation and the returned proof to the exact expected version", async () => {
    const current = session();
    const evidenceSource = vi.fn(async (input: unknown) => ({ proofMethod: "totp", proofEvidenceRef: "opaque-proof-evidence" }));
    const coordinator = createOperatorStepUpCoordinator(current, evidenceSource);

    const result = await coordinator({ actionKey: "catalog_import_apply", targetType: "catalog_import_run", targetId: "import-1", expectedVersion: 17 });

    expect(result).toMatchObject({
      opaqueProof: "opaque-step-up-token",
      action: "catalog_import_apply",
      actorReference: "actor-1",
      scopeReference: "tenant-1",
      targetHash: "v1:target-hash",
      expectedVersion: 17
    });
    expect(current.createStepUpChallenge).toHaveBeenCalledWith(expect.objectContaining({ actionKey: "catalog_import_apply", expectedVersion: 17, caseId: null }));
    expect(evidenceSource).toHaveBeenCalledWith(expect.objectContaining({ challengeId: "challenge-1", nonce: "nonce-1", requiredProofMethods: ["totp"] }));
    expect(current.verifyStepUpChallenge).toHaveBeenCalledWith(expect.objectContaining({ challengeId: "challenge-1", nonce: "nonce-1", proofMethod: "totp", proofEvidenceRef: "opaque-proof-evidence" }));
  });

  it("fails closed when the host returns a proof method outside challenge policy", async () => {
    const current = session();
    const coordinator = createOperatorStepUpCoordinator(current, async () => ({ proofMethod: "otp", proofEvidenceRef: "opaque-proof-evidence" }));
    await expect(coordinator({ actionKey: "catalog_import_apply", targetType: "catalog_import_run", targetId: "import-1", expectedVersion: 17 })).resolves.toBeUndefined();
    expect(current.verifyStepUpChallenge).not.toHaveBeenCalled();
  });

  it("propagates cancellation without leaving a proof result", async () => {
    const current = session();
    const controller = new AbortController();
    const coordinator = createOperatorStepUpCoordinator(current, async () => {
      controller.abort();
      return { proofMethod: "totp", proofEvidenceRef: "opaque-proof-evidence" };
    });
    await expect(coordinator({ actionKey: "catalog_import_apply", targetType: "catalog_import_run", targetId: "import-1", expectedVersion: 17, signal: controller.signal })).rejects.toMatchObject({ name: "AbortError" });
    expect(current.verifyStepUpChallenge).not.toHaveBeenCalled();
  });

  it("permits the server-owned zero version for initial commercial activation only", async () => {
    const current = session({
      createStepUpChallenge: vi.fn(async () => ({
        ok: true as const,
        status: 201,
        data: {
          actionKey: "commercial_configuration_activate",
          challengeId: "challenge-1",
          expiresInSeconds: 120,
          nonce: "nonce-1",
          requiredProofMethods: ["totp"]
        }
      })),
      verifyStepUpChallenge: vi.fn(async () => ({
        ok: true as const,
        status: 200,
        data: {
          action_key: "commercial_configuration_activate",
          expires_in_seconds: 90,
          step_up_token: "opaque-step-up-token",
          token_claims: {
            aud: "step_up",
            capability: "commercial.configuration.activate",
            target_hash: "v1:target-hash",
            nonce_hash: "v1:nonce-hash"
          }
        }
      }))
    });
    const result = await obtainOperatorStepUpProof(
      current,
      async () => ({ proofMethod: "totp", proofEvidenceRef: "opaque-proof-evidence" }),
      {
        actionKey: "commercial_configuration_activate",
        targetType: "commercial_configuration",
        targetId: "commercial-configuration-v1:store-1:outlet-1",
        expectedVersion: 0
      }
    );
    expect(result).toMatchObject({
      action: "commercial_configuration_activate",
      expectedVersion: 0
    });
  });
});
