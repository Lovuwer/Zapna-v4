import type { OperatorDashboardApiClient, OperatorApiResult } from "../api-client";
import {
  IMPORT_CONTROL_ROOM_CAPABILITIES,
  decideOperatorAccess,
  type OperatorAccessDecision,
  type OperatorSessionFacts
} from "./operator-access";

export type DeviceBindingProofSource = (signal?: AbortSignal) => Promise<string>;

export type OperatorSession = Readonly<{
  facts: OperatorSessionFacts;
  access: OperatorAccessDecision;
  createStepUpChallenge(input: {
    actionKey: string;
    targetType: string;
    targetId: string;
    expectedVersion?: number;
    caseId?: string | null;
    signal?: AbortSignal;
  }): Promise<OperatorApiResult<{
    actionKey: string;
    challengeId: string;
    expiresInSeconds: number;
    nonce: string;
    requiredProofMethods: readonly string[];
  }>>;
  verifyStepUpChallenge(input: {
    challengeId: string;
    nonce: string;
    proofMethod: string;
    proofEvidenceRef: string;
    signal?: AbortSignal;
  }): ReturnType<OperatorDashboardApiClient["verifyAuthStepUpChallenge"]>;
}>;

export type BootstrapFailure = Readonly<{
  code: "device_binding_failed" | "session_invalid" | "capability_denied" | "dependency_unready";
  retryable: boolean;
}>;

export type BootstrapResult = Readonly<{
  ok: true;
  session: OperatorSession;
}> | Readonly<{
  ok: false;
  failure: BootstrapFailure;
}>;

export async function bootstrapOperatorSession(
  api: OperatorDashboardApiClient,
  deviceProofSource: DeviceBindingProofSource,
  options: { signal?: AbortSignal; requiredCapabilities?: readonly string[] } = {}
): Promise<BootstrapResult> {
  let proof: string;
  try {
    proof = await deviceProofSource(options.signal);
  } catch {
    return { ok: false, failure: { code: "device_binding_failed", retryable: true } };
  }
  if (options.signal?.aborted) throw abortError();
  if (typeof proof !== "string" || proof.trim() === "") {
    return { ok: false, failure: { code: "device_binding_failed", retryable: true } };
  }
  const result = await api.getAuthSessionContext({
    idempotencyKey: newIdempotencyKey(),
    deviceBindingProof: proof,
    signal: options.signal
  });
  if (!result.ok) {
    return {
      ok: false,
      failure: {
        code: result.error.code.startsWith("auth.") ? "session_invalid" : "dependency_unready",
        retryable: result.error.retryable
      }
    };
  }
  const safe = result.data as unknown;
  if (!isSafeSessionContext(safe)) {
    return { ok: false, failure: { code: "session_invalid", retryable: false } };
  }
  const facts: OperatorSessionFacts = {
    actorId: safe.actor_id,
    actorType: safe.actor_type,
    tenantId: safe.tenant_id,
    deviceBindingId: safe.device_binding_id,
    assuranceLevel: safe.assurance_level,
    expiresAt: safe.expires_at,
    capabilities: safe.capabilities
  };
  const access = decideOperatorAccess(facts, options.requiredCapabilities ?? IMPORT_CONTROL_ROOM_CAPABILITIES);
  if (!access.allowed) return { ok: false, failure: { code: access.code === "missing_capability" ? "capability_denied" : "session_invalid", retryable: false } };
  const session: OperatorSession = {
    facts,
    access,
    async createStepUpChallenge(input) {
      const freshProof = await deviceProofSource(input.signal);
      if (typeof freshProof !== "string" || freshProof.trim() === "") {
        return { ok: false, error: { code: "auth.device_binding_failed", title: "Device verification is unavailable.", retryable: true } };
      }
      const result = await api.createAuthStepUpChallenge({
        actionKey: input.actionKey,
        targetType: input.targetType,
        targetId: input.targetId,
        expectedVersion: input.expectedVersion,
        caseId: input.caseId ?? null,
        deviceBindingProof: freshProof,
        idempotencyKey: newIdempotencyKey(),
        signal: input.signal
      });
      if (!result.ok) return result;
      return {
        ok: true,
        status: result.status,
        data: {
          actionKey: result.data.action_key,
          challengeId: result.data.challenge_id,
          expiresInSeconds: result.data.expires_in_seconds,
          nonce: result.data.nonce,
          requiredProofMethods: result.data.required_proof_methods
        }
      };
    },
    verifyStepUpChallenge(input) {
      return api.verifyAuthStepUpChallenge({ ...input, idempotencyKey: newIdempotencyKey() });
    }
  };
  return { ok: true, session };
}

export function newIdempotencyKey(): string {
  const cryptoApi = globalThis.crypto;
  if (cryptoApi?.randomUUID) return cryptoApi.randomUUID();
  const bytes = new Uint8Array(16);
  cryptoApi?.getRandomValues(bytes);
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
}

function abortError(): DOMException {
  return new DOMException("The request was aborted.", "AbortError");
}

function isSafeSessionContext(input: unknown): input is {
  actor_id: string;
  actor_type: string;
  assurance_level: string;
  capabilities: string[];
  device_binding_id: string;
  expires_at: string;
  tenant_id: string;
} {
  if (!isRecord(input)) return false;
  const stringFields = [
    "actor_id",
    "actor_type",
    "assurance_level",
    "device_binding_id",
    "expires_at",
    "tenant_id"
  ] as const;
  if (stringFields.some((field) => typeof input[field] !== "string" || input[field].trim() === "")) {
    return false;
  }
  const expiresAtValue = input.expires_at;
  if (typeof expiresAtValue !== "string") return false;
  const expiresAt = Date.parse(expiresAtValue);
  return Number.isFinite(expiresAt) &&
    expiresAt > Date.now() &&
    Array.isArray(input.capabilities) &&
    input.capabilities.every((capability) => typeof capability === "string" && capability.trim() !== "");
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
