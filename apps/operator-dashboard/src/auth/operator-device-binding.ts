import type { OperatorDashboardApiClient } from "../api-client";
import { newIdempotencyKey } from "./operator-session-bootstrap";

type RuntimeBinding = Readonly<{
  apiOrigin: string;
  deviceBindingId: string;
  proof: string;
}>;

let runtimeBinding: RuntimeBinding | null = null;

/**
 * Retain the exact proof enrolled by the verified OTP flow. It is deliberately
 * process-memory only: browser storage would turn a bounded device proof into
 * a durable credential.
 */
export function retainOperatorDeviceBindingProof(apiOrigin: string, proof: string): void {
  const match = /^v1:([0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}):([A-Za-z0-9_-]{43})$/i.exec(
    proof
  );
  if (!match) throw new Error("device_binding_proof_invalid");
  runtimeBinding = Object.freeze({
    apiOrigin,
    deviceBindingId: match[1]!,
    proof
  });
}

export async function ensureOperatorDeviceBindingProof(
  api: OperatorDashboardApiClient,
  apiOrigin: string,
  signal?: AbortSignal
): Promise<string> {
  if (runtimeBinding?.apiOrigin === apiOrigin) return runtimeBinding.proof;
  if (signal?.aborted) throw abortError();

  const deviceBindingId = randomUUID();
  const secret = randomSecret();
  const result = await api.enrollAuthDeviceBinding({
    deviceBindingId,
    deviceBindingSecret: secret,
    idempotencyKey: newIdempotencyKey(),
    signal
  });
  if (!result.ok || result.data.device_binding_id !== deviceBindingId) {
    throw new Error(result.ok ? "device_binding_mismatch" : result.error.code);
  }
  const proof = `v1:${deviceBindingId}:${secret}`;
  runtimeBinding = Object.freeze({ apiOrigin, deviceBindingId, proof });
  return proof;
}

export function clearOperatorDeviceBindingProof(): void {
  runtimeBinding = null;
}

function randomUUID(): string {
  if (!globalThis.crypto?.randomUUID) throw new Error("secure_random_unavailable");
  return globalThis.crypto.randomUUID();
}

function randomSecret(): string {
  if (!globalThis.crypto?.getRandomValues) throw new Error("secure_random_unavailable");
  const bytes = globalThis.crypto.getRandomValues(new Uint8Array(32));
  let binary = "";
  for (const byte of bytes) binary += String.fromCharCode(byte);
  return globalThis.btoa(binary)
    .replaceAll("+", "-")
    .replaceAll("/", "_")
    .replaceAll("=", "");
}

function abortError(): DOMException {
  return new DOMException("The request was aborted.", "AbortError");
}
