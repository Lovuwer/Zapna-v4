import type { ZapnaApiClient } from "@zapna/api-client-ts";
import type { NativeSecureAuthStorage } from "@zapna/api-client-ts/native-secure-auth-storage";

type RiderSessionClient = Pick<ZapnaApiClient, "POST">;
type RiderSessionStorage = Pick<
  NativeSecureAuthStorage,
  "storeZapnaDeviceBindingProof"
>;

const REQUIRED_RIDER_CAPABILITIES = Object.freeze([
  "rider.delivery.claim",
  "rider.delivery.cod.collect",
  "rider.delivery.deliver",
  "rider.delivery.fail",
  "rider.delivery.pickup",
  "rider.delivery.read",
  "rider.delivery.update",
]);

export type RiderSession = Readonly<{
  actorId: string;
  tenantId: string;
  deviceBindingId: string;
  expiresAt: string;
  capabilities: readonly string[];
}>;

export type EstablishRiderSessionOptions = Readonly<{
  client: RiderSessionClient;
  storage: RiderSessionStorage;
  appVersion: string;
  runtimeVersion: string;
  randomUUID?: () => string;
  randomBytes?: (size: number) => Uint8Array;
  nowMs?: number;
  preEnrolledDeviceBindingProof?: string;
  identityContext?: unknown;
}>;

export async function establishRiderSession(
  options: EstablishRiderSessionOptions,
): Promise<RiderSession> {
  const randomUUID = options.randomUUID ?? secureRandomUUID;
  const nowMs = options.nowMs ?? Date.now();
  const preEnrolledProof = options.preEnrolledDeviceBindingProof;
  const preEnrolledDeviceBindingID = preEnrolledBindingID(options);
  if (preEnrolledDeviceBindingID !== null) {
    if (typeof preEnrolledProof !== "string") throw unavailable();
    const verifiedActorID = verifiedIdentityActorID(
      options.identityContext,
      "tenant_member",
      nowMs,
    );
    if (verifiedActorID === null) throw unavailable();
    const session = await requestRiderContext(
      options.client,
      preEnrolledProof,
      randomUUID,
      nowMs,
      preEnrolledDeviceBindingID,
    );
    if (session.actorId !== verifiedActorID) throw unavailable();
    return session;
  }
  const deviceBindingId = randomUUID();
  const deviceBindingSecret = base64Url(
    (options.randomBytes ?? secureRandomBytes)(32),
  );
  const enrollment = await options.client.POST(
    "/v1/auth/session/device-bind",
    {
      params: { header: { "Idempotency-Key": randomUUID() } },
      body: {
        client_surface: "rider_app",
        device_binding_id: deviceBindingId,
        device_binding_secret: deviceBindingSecret,
        app_version: options.appVersion,
        runtime_version: options.runtimeVersion,
      },
    },
  );
  const enrolled = enrollment.data?.data;
  if (
    enrollment.error !== undefined ||
    enrolled?.client_surface !== "rider_app" ||
    enrolled.device_binding_id !== deviceBindingId
  ) {
    throw unavailable();
  }

  const proof = `v1:${deviceBindingId}:${deviceBindingSecret}`;
  const session = await requestRiderContext(
    options.client,
    proof,
    randomUUID,
    options.nowMs,
  );
  await options.storage.storeZapnaDeviceBindingProof(proof);
  return session;
}

function verifiedIdentityActorID(
  context: unknown,
  actorType: "tenant_member",
  nowMs: number,
): string | null {
  if (typeof context !== "object" || context === null || Array.isArray(context)) {
    return null;
  }
  const candidate = context as Record<string, unknown>;
  const expiresAt =
    typeof candidate.expires_at === "string"
      ? Date.parse(candidate.expires_at)
      : Number.NaN;
  return candidate.actor_type === actorType &&
    safeIdentifier(candidate.actor_id) &&
    Number.isFinite(expiresAt) &&
    expiresAt > nowMs
    ? candidate.actor_id
    : null;
}

function preEnrolledBindingID(options: EstablishRiderSessionOptions): string | null {
  if (options.preEnrolledDeviceBindingProof === undefined && options.identityContext === undefined) {
    return null;
  }
  if (typeof options.preEnrolledDeviceBindingProof !== "string" || options.identityContext === undefined) {
    throw unavailable();
  }
  const deviceBindingID = bindingIDFromProof(options.preEnrolledDeviceBindingProof);
  if (deviceBindingID === null) throw unavailable();
  return deviceBindingID;
}

export async function restoreRiderSession(options: Readonly<{
  client: RiderSessionClient;
  deviceBindingProof: string;
  randomUUID?: () => string;
  nowMs?: number;
}>): Promise<RiderSession | null> {
  const deviceBindingID = bindingIDFromProof(options.deviceBindingProof);
  if (deviceBindingID === null) return null;
  try {
    return await requestRiderContext(
      options.client,
      options.deviceBindingProof,
      options.randomUUID ?? secureRandomUUID,
      options.nowMs,
      deviceBindingID,
    );
  } catch {
    return null;
  }
}

async function requestRiderContext(
  client: RiderSessionClient,
  proof: string,
  randomUUID: () => string,
  nowMs = Date.now(),
  expectedDeviceBindingID?: string,
): Promise<RiderSession> {
  const result = await client.POST("/v1/auth/session/context", {
    params: { header: { "Idempotency-Key": randomUUID() } },
    body: {
      client_surface: "rider_app",
      device_binding_proof: proof,
    },
  });
  const context = result.data?.data;
  if (
    result.error !== undefined ||
    !validRiderContext(context, expectedDeviceBindingID, nowMs)
  ) {
    throw unavailable();
  }
  return riderSessionFromContext(context);
}

function riderSessionFromContext(context: {
  actor_id: string;
  actor_type: "tenant_member";
  capabilities: string[];
  device_binding_id: string;
  expires_at: string;
  tenant_id: string;
}): RiderSession {
  return Object.freeze({
    actorId: context.actor_id,
    tenantId: context.tenant_id,
    deviceBindingId: context.device_binding_id,
    expiresAt: context.expires_at,
    capabilities: Object.freeze([...context.capabilities].sort()),
  });
}

function validRiderContext(
  context: unknown,
  expectedDeviceBindingID: string | undefined,
  nowMs: number,
): context is {
  actor_id: string;
  actor_type: "tenant_member";
  capabilities: string[];
  device_binding_id: string;
  expires_at: string;
  tenant_id: string;
} {
  if (typeof context !== "object" || context === null || Array.isArray(context)) {
    return false;
  }
  const candidate = context as Record<string, unknown>;
  const capabilities = Array.isArray(candidate.capabilities)
    ? candidate.capabilities.filter(
        (capability): capability is string => typeof capability === "string",
      )
    : [];
  const expiresAt =
    typeof candidate.expires_at === "string"
      ? Date.parse(candidate.expires_at)
      : Number.NaN;
  return (
    candidate.actor_type === "tenant_member" &&
    safeIdentifier(candidate.actor_id) &&
    safeIdentifier(candidate.tenant_id) &&
    safeIdentifier(candidate.device_binding_id) &&
    (expectedDeviceBindingID === undefined ||
      candidate.device_binding_id === expectedDeviceBindingID) &&
    Number.isFinite(expiresAt) &&
    expiresAt > nowMs &&
    exactCapabilities(capabilities)
  );
}

function exactCapabilities(capabilities: readonly string[]): boolean {
  const sorted = [...new Set(capabilities)].sort();
  return (
    sorted.length === REQUIRED_RIDER_CAPABILITIES.length &&
    sorted.every(
      (capability, index) => capability === REQUIRED_RIDER_CAPABILITIES[index],
    )
  );
}

function bindingIDFromProof(proof: string): string | null {
  const match = /^v1:([0-9a-f-]{36}):[A-Za-z0-9_-]{16,}$/i.exec(proof);
  return match?.[1] ?? null;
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
  return globalThis
    .btoa(binary)
    .replaceAll("+", "-")
    .replaceAll("/", "_")
    .replaceAll("=", "");
}

function safeIdentifier(value: unknown): value is string {
  return typeof value === "string" && value.trim() !== "" && value.length <= 128;
}

function unavailable(): Error {
  return new Error("rider_session_unavailable");
}
