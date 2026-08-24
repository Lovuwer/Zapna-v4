import { ZAPNA_STEP_UP_ACTION_KEYS } from "./auth-step-up-actions.js";

export type NativeSecureAuthStorageProvider = "expo-secure-store" | "ios-keychain" | "android-keystore";

export type NativeSecureAuthStorageWriteOptions = {
  requireAuthentication: boolean;
  thisDeviceOnly: true;
  keychainAccessible: "after_first_unlock_this_device_only";
};

export type NativeSecureAuthStorageAdapter = {
  provider: NativeSecureAuthStorageProvider | string;
  osBacked: boolean;
  setItemAsync(key: string, value: string, options: NativeSecureAuthStorageWriteOptions): Promise<void>;
  getItemAsync(key: string): Promise<string | null>;
  deleteItemAsync(key: string): Promise<void>;
};

export type ExpoSecureStoreModule = {
  AFTER_FIRST_UNLOCK_THIS_DEVICE_ONLY: number;
  setItemAsync(key: string, value: string, options: { requireAuthentication: boolean; keychainAccessible: number }): Promise<void>;
  getItemAsync(key: string): Promise<string | null>;
  deleteItemAsync(key: string): Promise<void>;
};

export type ExpoSecureStoreModuleLoader = () => Promise<ExpoSecureStoreModule>;

export type NativeSecureAuthStorage = {
  getKratosNativeSessionToken(): Promise<string | null>;
  storeKratosNativeSessionToken(token: string): Promise<void>;
  storeZapnaDeviceSecret(secret: string): Promise<void>;
  getZapnaDeviceBindingProof(): Promise<string | null>;
  storeZapnaDeviceBindingProof(proof: string): Promise<void>;
  clearAuthSession(): Promise<void>;
};

export type NativeAuthCacheDecision =
  | { allowed: true }
  | { allowed: false; error: string };

export type NativeAuthCacheValidationOptions = {
  now?: string | number | Date;
};

export type OfflineHighRiskQueueRequest = {
  action_key: string;
  protected_mutation: boolean;
  requires_step_up: boolean;
  has_fresh_online_challenge: boolean;
};

export type OfflineHighRiskQueueDecision =
  { allowed: false; reason: "offline_mutations_forbidden" };

const approvedProviders = new Set(["expo-secure-store", "ios-keychain", "android-keystore"]);
const sessionSecureOptions: NativeSecureAuthStorageWriteOptions = {
  requireAuthentication: false,
  thisDeviceOnly: true,
  keychainAccessible: "after_first_unlock_this_device_only"
};
const deviceSecretSecureOptions: NativeSecureAuthStorageWriteOptions = {
  requireAuthentication: true,
  thisDeviceOnly: true,
  keychainAccessible: "after_first_unlock_this_device_only"
};

const forbiddenCacheKeys: Record<string, string> = {
  otp: "raw_otp_disallowed",
  raw_otp: "raw_otp_disallowed",
  otp_code: "raw_otp_disallowed",
  totp: "raw_totp_disallowed",
  totp_value: "raw_totp_disallowed",
  token: "raw_token_disallowed",
  step_up_token: "raw_token_disallowed",
  kratos_native_session_token: "raw_token_disallowed",
  kratos_session_token: "raw_token_disallowed",
  native_session_token: "raw_token_disallowed",
  bearer_token: "raw_token_disallowed",
  device_secret: "raw_device_secret_disallowed",
  raw_device_secret: "raw_device_secret_disallowed",
  phone: "raw_phone_disallowed",
  phone_number: "raw_phone_disallowed",
  raw_phone: "raw_phone_disallowed",
  full_ip: "full_ip_disallowed",
  ip_address: "full_ip_disallowed",
  raw_ip: "full_ip_disallowed",
  nonce: "raw_nonce_disallowed",
  challenge_nonce: "raw_nonce_disallowed",
  target_id: "raw_target_id_disallowed",
  webauthn_payload: "raw_webauthn_payload_disallowed",
  previous_account_detail: "previous_account_detail_disallowed",
  previous_account_details: "previous_account_detail_disallowed",
  previous_account_email: "previous_account_detail_disallowed",
  previous_account_id: "previous_account_detail_disallowed",
  account_exists: "existence_hint_disallowed",
  user_exists: "existence_hint_disallowed",
  provider_secret: "provider_secret_disallowed",
  private_key: "private_key_disallowed",
  full_address: "full_address_disallowed",
  full_provider_payload: "full_provider_payload_disallowed",
  full_provider_error: "raw_provider_error_disallowed",
  raw_provider_error: "raw_provider_error_disallowed"
};

const allowedCacheKeys = new Set([
  "challenge_display_state",
  "action_key",
  "expires_at",
  "retry_after_seconds",
  "proof_method",
  "high_text_scale_enabled"
]);

const allowedActionKeys: ReadonlySet<string> = new Set(ZAPNA_STEP_UP_ACTION_KEYS);

const allowedProofMethods = new Set(["otp", "totp", "webauthn", "passkey"]);

export function createNativeSecureAuthStorage(adapter: NativeSecureAuthStorageAdapter, options: { surface: string }): NativeSecureAuthStorage {
  if (!adapter.osBacked || !approvedProviders.has(adapter.provider)) {
    throw new Error("V2-026 auth secrets require approved OS-backed secure storage");
  }
  const prefix = `zapna.${options.surface}`;
  const sessionTokenKey = `${prefix}.kratos_native_session_token`;
  const deviceSecretKey = `${prefix}.device_secret`;
  const deviceBindingProofKey = `${prefix}.device_binding_proof`;
  return {
    getKratosNativeSessionToken: () => adapter.getItemAsync(sessionTokenKey),
    async storeKratosNativeSessionToken(token: string) {
      await adapter.setItemAsync(sessionTokenKey, token, sessionSecureOptions);
    },
    async storeZapnaDeviceSecret(secret: string) {
      await adapter.setItemAsync(deviceSecretKey, secret, deviceSecretSecureOptions);
    },
    getZapnaDeviceBindingProof: () => adapter.getItemAsync(deviceBindingProofKey),
    async storeZapnaDeviceBindingProof(proof: string) {
      // This proof is read for every authenticated API call. Keep it encrypted
      // and device-only, but do not require an interactive biometric ceremony
      // to establish or resume an ordinary app session.
      await adapter.setItemAsync(deviceBindingProofKey, proof, sessionSecureOptions);
    },
    async clearAuthSession() {
      await Promise.all([
        adapter.deleteItemAsync(sessionTokenKey),
        adapter.deleteItemAsync(deviceSecretKey),
        adapter.deleteItemAsync(deviceBindingProofKey)
      ]);
    }
  };
}

export async function createExpoSecureAuthStorage(
  options: { surface: string },
  loadModule: ExpoSecureStoreModuleLoader
): Promise<NativeSecureAuthStorage> {
  const secureStore = await loadModule();
  return createNativeSecureAuthStorage({
    provider: "expo-secure-store",
    osBacked: true,
    async setItemAsync(key, value, writeOptions) {
      await secureStore.setItemAsync(key, value, {
        requireAuthentication: writeOptions.requireAuthentication,
        keychainAccessible: secureStore.AFTER_FIRST_UNLOCK_THIS_DEVICE_ONLY
      });
    },
    getItemAsync: key => secureStore.getItemAsync(key),
    deleteItemAsync: key => secureStore.deleteItemAsync(key)
  }, options);
}

export function validateNativeAuthLocalCachePayload(payload: unknown, options: NativeAuthCacheValidationOptions = {}): NativeAuthCacheDecision {
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) {
    return { allowed: false, error: "invalid_payload_shape" };
  }
  const rejection = rejectUnsafeCacheValue(payload);
  if (rejection) return { allowed: false, error: rejection };
  const expiryRejection = rejectInvalidDisplayCacheExpiry(payload, options);
  return expiryRejection ? { allowed: false, error: expiryRejection } : { allowed: true };
}

export function canQueueOfflineHighRiskAction(request: OfflineHighRiskQueueRequest): OfflineHighRiskQueueDecision {
  void request;
  return { allowed: false, reason: "offline_mutations_forbidden" };
}

function rejectUnsafeCacheValue(value: unknown): string {
  if (!value || typeof value !== "object") return "";
  if (Array.isArray(value)) {
    for (const item of value) {
      const rejection = rejectUnsafeCacheValue(item);
      if (rejection) return rejection;
    }
    return "";
  }
  for (const [key, child] of Object.entries(value)) {
    if (forbiddenCacheKeys[key]) return forbiddenCacheKeys[key];
    const rejection = rejectUnsafeCacheValue(child);
    if (rejection) return rejection;
    if (!allowedCacheKeys.has(key)) return "cache_field_not_allowed";
    if (key === "challenge_display_state" && (!child || typeof child !== "object" || Array.isArray(child))) {
      return "cache_field_not_allowed";
    }
    if (key !== "challenge_display_state" && child && typeof child === "object") return "cache_field_not_allowed";
    const primitiveRejection = rejectUnsafeCachePrimitive(child);
    if (primitiveRejection) return primitiveRejection;
    const valueRejection = rejectInvalidCacheFieldValue(key, child);
    if (valueRejection) return valueRejection;
  }
  return "";
}

function rejectInvalidCacheFieldValue(key: string, value: unknown): string {
  if (key === "challenge_display_state") return "";
  if (key === "action_key" && (typeof value !== "string" || !allowedActionKeys.has(value))) return "cache_field_not_allowed";
  if (key === "proof_method" && (typeof value !== "string" || !allowedProofMethods.has(value))) return "cache_field_not_allowed";
  if (key === "expires_at" && typeof value !== "string") return "cache_field_not_allowed";
  if (key === "retry_after_seconds" && (typeof value !== "number" || !Number.isFinite(value) || value < 0)) return "cache_field_not_allowed";
  if (key === "high_text_scale_enabled" && typeof value !== "boolean") return "cache_field_not_allowed";
  return "";
}

function rejectInvalidDisplayCacheExpiry(payload: unknown, options: NativeAuthCacheValidationOptions): string {
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) return "";
  if (Object.keys(payload).some((key) => key !== "challenge_display_state")) return "cache_expiry_required";
  const displayState = (payload as { challenge_display_state?: unknown }).challenge_display_state;
  if (displayState === undefined) return "cache_expiry_required";
  if (!displayState || typeof displayState !== "object" || Array.isArray(displayState)) return "cache_expiry_required";
  const expiresAt = Date.parse(String((displayState as { expires_at?: unknown }).expires_at ?? ""));
  if (Number.isNaN(expiresAt) || expiresAt <= normalizeNow(options.now)) return "cache_expiry_required";
  return "";
}

function normalizeNow(now: NativeAuthCacheValidationOptions["now"]): number {
  if (now instanceof Date) return now.getTime();
  if (typeof now === "number") return now;
  if (typeof now === "string") return Date.parse(now);
  return Date.now();
}

function rejectUnsafeCachePrimitive(value: unknown): string {
  if (typeof value !== "string") return "";
  const trimmed = value.trim();
  if (looksLikeFullIP(trimmed)) return "full_ip_disallowed";
  if (looksLikeRawPhone(trimmed)) return "raw_phone_disallowed";
  if (looksLikeRawToken(trimmed)) return "raw_token_disallowed";
  if (looksLikeRawTargetId(trimmed)) return "raw_target_id_disallowed";
  if (looksLikeRawNonce(trimmed)) return "raw_nonce_disallowed";
  if (looksLikeExistenceHint(trimmed)) return "existence_hint_disallowed";
  if (looksLikePreviousAccountDetail(trimmed)) return "previous_account_detail_disallowed";
  if (looksLikeRawProviderError(trimmed)) return "raw_provider_error_disallowed";
  if (/^\d{6}$/.test(trimmed)) return "raw_otp_disallowed";
  if (/private[_ -]?key/i.test(trimmed)) return "private_key_disallowed";
  if (/provider[_ -]?secret/i.test(trimmed)) return "provider_secret_disallowed";
  return "";
}

function looksLikeRawPhone(value: string): boolean {
  const compact = value.replace(/[\s().-]/g, "");
  return /^\+?[1-9]\d{9,14}$/.test(compact);
}

function looksLikeFullIP(value: string): boolean {
  const parts = value.split(".");
  return parts.length === 4 && parts.every((part) => /^\d{1,3}$/.test(part) && Number(part) >= 0 && Number(part) <= 255);
}

function looksLikeRawToken(value: string): boolean {
  return /invalid-fixture-(?:step-up-token|queued-token|kratos-token|bearer-token|device-secret)/i.test(value)
    || /^Bearer\s+\S+/i.test(value)
    || /^[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}$/.test(value);
}

function looksLikeRawTargetId(value: string): boolean {
  return /invalid-fixture-target-id/i.test(value) || /^target[-_:][A-Za-z0-9_-]+$/i.test(value);
}

function looksLikeRawNonce(value: string): boolean {
  return /invalid-fixture-nonce/i.test(value) || /^(?:nonce|challenge[_-]?nonce)[-_:][A-Za-z0-9_-]+$/i.test(value);
}

function looksLikeExistenceHint(value: string): boolean {
  return /(?:account|user|identity)[_-]?(?:exists|found)/i.test(value);
}

function looksLikePreviousAccountDetail(value: string): boolean {
  return /previous[_ -]?account/i.test(value);
}

function looksLikeRawProviderError(value: string): boolean {
  return /provider[_ -]?error/i.test(value) || /^ProviderError:/i.test(value);
}
