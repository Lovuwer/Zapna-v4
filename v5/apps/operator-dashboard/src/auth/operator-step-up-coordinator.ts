import {
  ZAPNA_STEP_UP_ACTIONS_BY_KEY,
  type ZapnaStepUpActionKey
} from "@zapna/api-client-ts";
import type { ImportControlRoomStepUpCoordinator } from "../imports/import-control-room-controller";
import type { ServerIssuedStepUpProof } from "../imports/import-control-room-port";
import type { OperatorSession } from "./operator-session-bootstrap";

const MAX_STEP_UP_LIFETIME_SECONDS = 900;
const MAX_OPAQUE_REFERENCE_LENGTH = 1024;

/**
 * The host owns the actual Kratos/WebAuthn/TOTP interaction. It returns only
 * the opaque evidence reference accepted by V2-026; raw proof material never
 * crosses this boundary.
 */
export type StepUpProofEvidenceSource = (input: Readonly<{
  actionKey: ZapnaStepUpActionKey;
  challengeId: string;
  nonce: string;
  requiredProofMethods: readonly string[];
  expiresInSeconds: number;
  signal?: AbortSignal;
}>) => Promise<Readonly<{
  proofMethod: string;
  proofEvidenceRef: string;
}> | undefined>;

/**
 * Compose the route-local step-up flow from the already-bootstrapped session
 * and the deployment-owned proof UI callback. The coordinator has no browser
 * credential authority and never caches challenge, nonce, evidence, or token
 * material outside the active call closure.
 */
export function createOperatorStepUpCoordinator(
  session: OperatorSession,
  evidenceSource: StepUpProofEvidenceSource
): ImportControlRoomStepUpCoordinator {
  return (input) => obtainOperatorStepUpProof(session, evidenceSource, input);
}

export async function obtainOperatorStepUpProof(
  session: OperatorSession,
  evidenceSource: StepUpProofEvidenceSource,
  input: Readonly<{
    actionKey: ZapnaStepUpActionKey;
    targetType: string;
    targetId: string;
    expectedVersion: number;
    signal?: AbortSignal;
  }>
): Promise<ServerIssuedStepUpProof | undefined> {
    if (input.signal?.aborted) throw abortError();
    if (
      !Number.isSafeInteger(input.expectedVersion) ||
      input.expectedVersion < 0 ||
      (input.expectedVersion === 0 && input.actionKey !== "commercial_configuration_activate")
    ) return undefined;
    if (input.targetType.trim() === "" || input.targetId.trim() === "") return undefined;

    let challenge: {
      actionKey: string;
      challengeId: string;
      expiresInSeconds: number;
      nonce: string;
      requiredProofMethods: readonly string[];
    } | undefined;
    let challengeDeadline = 0;
    let evidence: { proofMethod: string; proofEvidenceRef: string } | undefined;

    try {
      const challengeResult = await session.createStepUpChallenge({
        actionKey: input.actionKey,
        targetType: input.targetType,
        targetId: input.targetId,
        expectedVersion: input.expectedVersion,
        caseId: null,
        signal: input.signal
      });
      if (!challengeResult.ok || !isValidChallenge(challengeResult.data, input.actionKey)) return undefined;
      challenge = challengeResult.data;
      challengeDeadline = Date.now() + challenge.expiresInSeconds * 1000;

      evidence = await evidenceSource({
        actionKey: input.actionKey,
        challengeId: challenge.challengeId,
        nonce: challenge.nonce,
        requiredProofMethods: challenge.requiredProofMethods,
        expiresInSeconds: challenge.expiresInSeconds,
        signal: input.signal
      });
      if (input.signal?.aborted) throw abortError();
      if (Date.now() >= challengeDeadline) return undefined;
      if (!challenge || !isValidEvidence(evidence, challenge.requiredProofMethods)) return undefined;
      evidence = {
        proofMethod: evidence.proofMethod.trim(),
        proofEvidenceRef: evidence.proofEvidenceRef.trim()
      };

      const verifyResult = await session.verifyStepUpChallenge({
        challengeId: challenge.challengeId,
        nonce: challenge.nonce,
        proofMethod: evidence.proofMethod,
        proofEvidenceRef: evidence.proofEvidenceRef,
        signal: input.signal
      });
      if (!verifyResult.ok) return undefined;

      const value = verifyResult.data as unknown;
      if (!isValidVerifyResponse(value, input.actionKey)) return undefined;
      const claims = value.token_claims;
      return {
        opaqueProof: value.step_up_token,
        action: input.actionKey,
        actorReference: session.facts.actorId,
        scopeReference: session.facts.tenantId,
        targetHash: claims.target_hash,
        expectedVersion: input.expectedVersion,
        expiresAt: new Date(Date.now() + value.expires_in_seconds * 1000).toISOString()
      };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return undefined;
    } finally {
      // These assignments release the only references held by this call once
      // the mutation has consumed (or rejected) the one-use proof.
      evidence = undefined;
      challenge = undefined;
      challengeDeadline = 0;
    }
}

function isValidChallenge(
  value: unknown,
  expectedAction: ZapnaStepUpActionKey
): value is {
  actionKey: string;
  challengeId: string;
  expiresInSeconds: number;
  nonce: string;
  requiredProofMethods: readonly string[];
} {
  if (!isRecord(value) || value.actionKey !== expectedAction) return false;
  if (!isOpaqueReference(value.challengeId) || !isOpaqueReference(value.nonce)) return false;
  if (!isSafeLifetime(value.expiresInSeconds)) return false;
  if (!Array.isArray(value.requiredProofMethods) || value.requiredProofMethods.length === 0) return false;
  const methods = value.requiredProofMethods;
  return methods.every((method) => typeof method === "string" && method.trim() !== "" && method.length <= 80) &&
    new Set(methods).size === methods.length;
}

function isValidEvidence(
  value: unknown,
  requiredProofMethods: readonly string[]
): value is { proofMethod: string; proofEvidenceRef: string } {
  if (!isRecord(value) || typeof value.proofMethod !== "string" || typeof value.proofEvidenceRef !== "string") return false;
  const proofMethod = value.proofMethod.trim();
  const proofEvidenceRef = value.proofEvidenceRef.trim();
  return proofMethod !== "" && requiredProofMethods.includes(proofMethod) && isOpaqueReference(proofEvidenceRef);
}

function isValidVerifyResponse(
  value: unknown,
  expectedAction: ZapnaStepUpActionKey
): value is {
  action_key: string;
  expires_in_seconds: number;
  step_up_token: string;
  token_claims: { aud: string; capability: string; target_hash: string; nonce_hash: string };
} {
  if (!isRecord(value) || value.action_key !== expectedAction || !isSafeLifetime(value.expires_in_seconds) || !isOpaqueReference(value.step_up_token)) return false;
  if (!isRecord(value.token_claims) || value.token_claims.aud !== "step_up") return false;
  const metadata = ZAPNA_STEP_UP_ACTIONS_BY_KEY[expectedAction];
  if (!metadata || value.token_claims.capability !== metadata.capability) return false;
  return isOpaqueReference(value.token_claims.target_hash) && isOpaqueReference(value.token_claims.nonce_hash);
}

function isSafeLifetime(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value > 0 && value <= MAX_STEP_UP_LIFETIME_SECONDS;
}

function isOpaqueReference(value: unknown): value is string {
  return typeof value === "string" && value.trim() !== "" && value.length <= MAX_OPAQUE_REFERENCE_LENGTH;
}

function isRecord(value: unknown): value is Record<string, any> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}

function abortError(): DOMException {
  return new DOMException("The request was aborted.", "AbortError");
}
