import type { ZapnaApiClient } from "@zapna/api-client-ts";
import type { NativeSecureAuthStorage } from "@zapna/api-client-ts/native-secure-auth-storage";

type PickerSessionClient = Pick<ZapnaApiClient, "POST">;
type PickerSessionStorage = Pick<
  NativeSecureAuthStorage,
  "storeZapnaDeviceBindingProof"
>;

const REQUIRED_PICKER_CAPABILITIES = Object.freeze([
  "picker.task.claim",
  "picker.task.pack",
  "picker.task.read",
  "picker.task.update",
]);

export type PickerSession = Readonly<{
  actorId: string;
  tenantId: string;
  deviceBindingId: string;
  expiresAt: string;
  capabilities: readonly string[];
}>;

export type EstablishPickerSessionOptions = Readonly<{
  client: PickerSessionClient;
  storage: PickerSessionStorage;
  appVersion: string;
  runtimeVersion: string;
  randomUUID?: () => string;
  randomBytes?: (size: number) => Uint8Array;
  nowMs?: number;
  preEnrolledDeviceBindingProof?: string;
  identityContext?: unknown;
}>;

export async function establishPickerSession(
  options: EstablishPickerSessionOptions,
): Promise<PickerSession> {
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
    const session = await requestPickerContext(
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
        client_surface: "picker_app",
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
    enrolled?.client_surface !== "picker_app" ||
    enrolled.device_binding_id !== deviceBindingId
  ) {
    throw unavailable();
  }

  const proof = `v1:${deviceBindingId}:${deviceBindingSecret}`;
  const session = await requestPickerContext(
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

function preEnrolledBindingID(options: EstablishPickerSessionOptions): string | null {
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

export async function restorePickerSession(options: Readonly<{
  client: PickerSessionClient;
  deviceBindingProof: string;
  randomUUID?: () => string;
  nowMs?: number;
}>): Promise<PickerSession | null> {
  const deviceBindingID = bindingIDFromProof(options.deviceBindingProof);
  if (deviceBindingID === null) return null;
  try {
    return await requestPickerContext(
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

async function requestPickerContext(
  client: PickerSessionClient,
  proof: string,
  randomUUID: () => string,
  nowMs = Date.now(),
  expectedDeviceBindingID?: string,
): Promise<PickerSession> {
  const result = await client.POST("/v1/auth/session/context", {
    params: { header: { "Idempotency-Key": randomUUID() } },
    body: {
      client_surface: "picker_app",
      device_binding_proof: proof,
    },
  });
  const context = result.data?.data;
  if (
    result.error !== undefined ||
    !validPickerContext(context, expectedDeviceBindingID, nowMs)
  ) {
    throw unavailable();
  }
  return pickerSessionFromContext(context);
}

function pickerSessionFromContext(context: {
  actor_id: string;
  actor_type: "tenant_member";
  capabilities: string[];
  device_binding_id: string;
  expires_at: string;
  tenant_id: string;
}): PickerSession {
  return Object.freeze({
    actorId: context.actor_id,
    tenantId: context.tenant_id,
    deviceBindingId: context.device_binding_id,
    expiresAt: context.expires_at,
    capabilities: Object.freeze([...context.capabilities].sort()),
  });
}

function validPickerContext(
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
    sorted.length === REQUIRED_PICKER_CAPABILITIES.length &&
    sorted.every(
      (capability, index) => capability === REQUIRED_PICKER_CAPABILITIES[index],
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
  return new Error("picker_session_unavailable");
}
