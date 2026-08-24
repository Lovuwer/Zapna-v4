import type { ZapnaApiClient } from "@zapna/api-client-ts";
import type { NativeSecureAuthStorage } from "@zapna/api-client-ts/native-secure-auth-storage";

type CustomerSessionClient = Pick<ZapnaApiClient, "POST">;
type CustomerSessionStorage = Pick<NativeSecureAuthStorage, "storeZapnaDeviceBindingProof">;

export type CustomerSession = Readonly<{
  actorId: string;
  tenantId: string;
  deviceBindingId: string;
  expiresAt: string;
}>;

export type EstablishCustomerSessionOptions = Readonly<{
  client: CustomerSessionClient;
  storage: CustomerSessionStorage;
  appVersion: string;
  runtimeVersion: string;
  randomUUID?: () => string;
  randomBytes?: (size: number) => Uint8Array;
  nowMs?: number;
  preEnrolledDeviceBindingProof?: string;
  identityContext?: unknown;
}>;

export async function establishCustomerSession(
  options: EstablishCustomerSessionOptions
): Promise<CustomerSession> {
  const randomUUID = options.randomUUID ?? secureRandomUUID;
  const nowMs = options.nowMs ?? Date.now();
  const preEnrolledProof = options.preEnrolledDeviceBindingProof;
  const preEnrolledDeviceBindingID = preEnrolledBindingID(options);
  if (preEnrolledDeviceBindingID !== null) {
    if (typeof preEnrolledProof !== "string") throw unavailable("customer_session_context_contract");
    const verifiedActorID = verifiedIdentityActorID(
      options.identityContext,
      "customer",
      nowMs
    );
    if (verifiedActorID === null) {
      throw unavailable("customer_session_context_contract");
    }
    let contextResult;
    try {
      contextResult = await options.client.POST("/v1/auth/session/context", {
        params: { header: { "Idempotency-Key": randomUUID() } },
        body: {
          client_surface: "customer_app",
          device_binding_proof: preEnrolledProof
        }
      });
    } catch {
      throw unavailable("customer_session_context_transport");
    }
    const context = contextResult.data?.data;
    if (contextResult.error !== undefined) {
      throw unavailable("customer_session_context_response");
    }
    if (
      !validCustomerContext(context, preEnrolledDeviceBindingID, nowMs) ||
      context.actor_id !== verifiedActorID
    ) {
      throw unavailable("customer_session_context_contract");
    }
    return customerSessionFromContext(context);
  }
  const randomBytes = options.randomBytes ?? secureRandomBytes;
  const deviceBindingId = randomUUID();
  const deviceBindingSecret = base64Url(randomBytes(32));
  const enrollment = await options.client.POST("/v1/auth/session/device-bind", {
    params: { header: { "Idempotency-Key": randomUUID() } },
    body: {
      client_surface: "customer_app",
      device_binding_id: deviceBindingId,
      device_binding_secret: deviceBindingSecret,
      app_version: options.appVersion,
      runtime_version: options.runtimeVersion
    }
  });
  const enrolled = enrollment.data?.data;
  if (
    enrollment.error !== undefined ||
    enrolled?.client_surface !== "customer_app" ||
    enrolled.device_binding_id !== deviceBindingId
  ) {
    throw unavailable();
  }

  const proof = `v1:${deviceBindingId}:${deviceBindingSecret}`;
  const contextResult = await options.client.POST("/v1/auth/session/context", {
    params: { header: { "Idempotency-Key": randomUUID() } },
    body: {
      client_surface: "customer_app",
      device_binding_proof: proof
    }
  });
  const context = contextResult.data?.data;
  if (
    contextResult.error !== undefined ||
    !validCustomerContext(context, deviceBindingId, options.nowMs ?? Date.now())
  ) {
    throw unavailable();
  }

  await options.storage.storeZapnaDeviceBindingProof(proof);
  return customerSessionFromContext(context);
}

function verifiedIdentityActorID(
  context: unknown,
  actorType: "customer",
  nowMs: number
): string | null {
  if (typeof context !== "object" || context === null || Array.isArray(context)) return null;
  const candidate = context as Record<string, unknown>;
  const expiresAt = typeof candidate.expires_at === "string"
    ? Date.parse(candidate.expires_at)
    : Number.NaN;
  return candidate.actor_type === actorType &&
    typeof candidate.actor_id === "string" &&
    candidate.actor_id.trim() !== "" &&
    Number.isFinite(expiresAt) &&
    expiresAt > nowMs
    ? candidate.actor_id
    : null;
}

function preEnrolledBindingID(options: EstablishCustomerSessionOptions): string | null {
  if (options.preEnrolledDeviceBindingProof === undefined && options.identityContext === undefined) {
    return null;
  }
  if (typeof options.preEnrolledDeviceBindingProof !== "string" || options.identityContext === undefined) {
    throw unavailable();
  }
  const match = /^v1:([0-9a-f-]{36}):[A-Za-z0-9_-]{16,}$/i.exec(options.preEnrolledDeviceBindingProof);
  if (match === null) throw unavailable();
  return match[1];
}

function customerSessionFromContext(context: {
  actor_id: string;
  actor_type: "customer";
  capabilities: string[];
  device_binding_id: string;
  expires_at: string;
  tenant_id: string;
}): CustomerSession {
  return Object.freeze({
    actorId: context.actor_id,
    tenantId: context.tenant_id,
    deviceBindingId: context.device_binding_id,
    expiresAt: context.expires_at
  });
}

function validCustomerContext(
  context: unknown,
  deviceBindingId: string,
  nowMs: number
): context is {
  actor_id: string;
  actor_type: "customer";
  capabilities: string[];
  device_binding_id: string;
  expires_at: string;
  tenant_id: string;
} {
  if (typeof context !== "object" || context === null || Array.isArray(context)) return false;
  const candidate = context as Record<string, unknown>;
  const expiresAt = typeof candidate.expires_at === "string"
    ? Date.parse(candidate.expires_at)
    : Number.NaN;
  return candidate.actor_type === "customer" &&
    typeof candidate.actor_id === "string" &&
    candidate.actor_id.trim() !== "" &&
    typeof candidate.tenant_id === "string" &&
    candidate.tenant_id.trim() !== "" &&
    candidate.device_binding_id === deviceBindingId &&
    Number.isFinite(expiresAt) &&
    expiresAt > nowMs &&
    Array.isArray(candidate.capabilities) &&
    candidate.capabilities.includes("auth.session.context");
}

function secureRandomUUID(): string {
  if (!globalThis.crypto?.randomUUID) throw unavailable();
  return globalThis.crypto.randomUUID();
}

function secureRandomBytes(size: number): Uint8Array {
  if (!globalThis.crypto?.getRandomValues) throw unavailable();
  return globalThis.crypto.getRandomValues(new Uint8Array(size));
}

function base64Url(bytes: Uint8Array): string {
  let binary = "";
  for (const byte of bytes) binary += String.fromCharCode(byte);
  return globalThis.btoa(binary)
    .replaceAll("+", "-")
    .replaceAll("/", "_")
    .replaceAll("=", "");
}

function unavailable(code = "customer_session_unavailable"): Error {
  return new Error(code);
}
