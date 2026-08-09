import type { OperatorDashboardApiClient } from "../api-client";
import { newIdempotencyKey } from "./operator-session-bootstrap";

type RuntimeBinding = Readonly<{
  apiOrigin: string;
  deviceBindingId: string;
  proof: string;
}>;

let runtimeBinding: RuntimeBinding | null = null;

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
