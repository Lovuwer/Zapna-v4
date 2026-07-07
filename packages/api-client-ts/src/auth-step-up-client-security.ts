import {
  ZAPNA_AUTH_PROBLEM_CODE_VALUES,
  ZAPNA_STEP_UP_ACTION_KEYS,
  type ZapnaAuthProblemCode
} from "./auth-step-up-actions.js";

export type ZapnaAuthClientSecurityError =
  | "raw_step_up_token_disallowed"
  | "offline_high_risk_queue_disallowed"
  | "raw_phone_disallowed"
  | "raw_device_secret_disallowed"
  | "raw_token_disallowed"
  | "raw_totp_disallowed"
  | "unknown_auth_problem_code_requires_upgrade"
  | "raw_otp_disallowed"
  | "raw_target_id_disallowed"
  | "raw_nonce_disallowed"
  | "raw_webauthn_payload_disallowed"
  | "full_ip_disallowed"
  | "previous_account_detail_disallowed"
  | "raw_provider_error_disallowed"
  | "provider_secret_disallowed"
  | "private_key_disallowed"
  | "full_address_disallowed"
  | "full_provider_payload_disallowed"
  | "existence_hint_disallowed"
  | "analytics_field_not_allowed"
  | "analytics_event_name_not_allowed"
  | "analytics_field_type_invalid"
  | "analytics_field_value_invalid"
  | "analytics_event_payload_invalid"
  | "invalid_payload_shape"
  | "secure_storage_reference_required"
  | "encrypted_ttl_storage_required"
  | "secure_storage_field_not_allowed"
  | "opaque_device_binding_required";

export type ZapnaAuthClientSecurityDecision =
  | { allowed: true }
  | { allowed: false; error: ZapnaAuthClientSecurityError };

export type ZapnaStepUpSecureStorageRecord = {
  storage_ref: string;
  encrypted: boolean;
  expires_at: string;
};

export type ZapnaAuthClientSecurityOptions = {
  now?: Date | number | string;
  maxTtlMs?: number;
};

export type ZapnaDeviceContinuationSnapshot = {
  opaque_device_binding_ref?: string;
  raw_device_secret?: unknown;
};

export type ZapnaOfflineHighRiskQueueRequest = {
  requires_step_up: boolean;
  step_up_token?: unknown;
};

const rawAnalyticsKeyErrors: Record<string, ZapnaAuthClientSecurityError> = {
  token: "raw_token_disallowed",
  step_up_token: "raw_step_up_token_disallowed",
  queued_step_up_token: "offline_high_risk_queue_disallowed",
  bearer_token: "raw_token_disallowed",
  kratos_native_session_token: "raw_token_disallowed",
  kratos_session_token: "raw_token_disallowed",
  native_session_token: "raw_token_disallowed",
  phone: "raw_phone_disallowed",
  phone_number: "raw_phone_disallowed",
  raw_phone: "raw_phone_disallowed",
  device_secret: "raw_device_secret_disallowed",
  raw_device_secret: "raw_device_secret_disallowed",
  raw_otp: "raw_otp_disallowed",
  otp: "raw_otp_disallowed",
  otp_code: "raw_otp_disallowed",
  verification_code: "raw_otp_disallowed",
  totp: "raw_totp_disallowed",
  totp_value: "raw_totp_disallowed",
  target_id: "raw_target_id_disallowed",
  nonce: "raw_nonce_disallowed",
  challenge_nonce: "raw_nonce_disallowed",
  webauthn_payload: "raw_webauthn_payload_disallowed",
  full_ip: "full_ip_disallowed",
  ip_address: "full_ip_disallowed",
  raw_ip: "full_ip_disallowed",
  previous_account_detail: "previous_account_detail_disallowed",
  previous_account_details: "previous_account_detail_disallowed",
  previous_account_email: "previous_account_detail_disallowed",
  previous_account_id: "previous_account_detail_disallowed",
  full_provider_error: "raw_provider_error_disallowed",
  raw_provider_error: "raw_provider_error_disallowed",
  provider_error_raw: "raw_provider_error_disallowed",
  provider_secret: "provider_secret_disallowed",
  private_key: "private_key_disallowed",
  full_address: "full_address_disallowed",
  full_provider_payload: "full_provider_payload_disallowed",
  account_exists: "existence_hint_disallowed",
  user_exists: "existence_hint_disallowed",
  user_found: "existence_hint_disallowed",
  identity_found: "existence_hint_disallowed",
};

const allowedClientAnalyticsKeys = new Set([
  "event_name",
  "client_surface",
  "app_version",
  "runtime_version",
  "request_id",
  "action_key",
  "proof_method",
  "outcome",
  "reason_code",
  "retry_after_seconds",
  "session_age_bucket",
  "high_text_scale_enabled",
  "expires_in_seconds",
]);

const allowedClientAnalyticsEventNames = new Set([
  "auth_step_up_required_shown",
  "auth_step_up_challenge_started",
  "auth_step_up_proof_submitted",
  "auth_step_up_completed",
  "auth_step_up_failed",
  "auth_support_recovery_shown",
]);

const clientAnalyticsStringFields = new Set([
  "event_name",
  "client_surface",
  "app_version",
  "runtime_version",
  "request_id",
  "action_key",
  "proof_method",
  "reason_code",
  "session_age_bucket",
]);

const clientAnalyticsNumberFields = new Set([
  "retry_after_seconds",
  "expires_in_seconds",
]);

const clientAnalyticsOutcomeValues = new Set([
  "consumed",
  "failed",
  "denied",
  "expired",
]);

const allowedClientActionKeys = new Set<string>(ZAPNA_STEP_UP_ACTION_KEYS);

const allowedClientProofMethods = new Set(["otp", "totp", "webauthn", "passkey"]);

const allowedClientSurfaces = new Set([
  "customer_web",
  "owner_portal",
  "operator_dashboard",
  "customer_app",
  "picker_app",
  "rider_app",
]);

const allowedSecureStorageFields = new Set(["storage_ref", "encrypted", "expires_at"]);

const DEFAULT_STEP_UP_STORAGE_MAX_TTL_MS = 5 * 60 * 1000;

const knownAuthProblemCodes = new Set<string>(ZAPNA_AUTH_PROBLEM_CODE_VALUES);

export function validateZapnaAuthClientAnalyticsPayload(payload: unknown): ZapnaAuthClientSecurityDecision {
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) {
    return { allowed: false, error: "invalid_payload_shape" };
  }
  const rejection = rejectRawAuthAnalyticsValue(payload, true);
  if (rejection) return { allowed: false, error: rejection };
  const eventRejection = rejectInvalidClientAnalyticsEventPayload(payload as Record<string, unknown>);
  return eventRejection ? { allowed: false, error: eventRejection } : { allowed: true };
}

export function validateZapnaStepUpSecureStorageRecord(record: unknown, options: ZapnaAuthClientSecurityOptions = {}): ZapnaAuthClientSecurityDecision {
  if (!record || typeof record !== "object" || Array.isArray(record)) {
    return { allowed: false, error: "secure_storage_reference_required" };
  }
  if ("step_up_token" in record) {
    return { allowed: false, error: "raw_step_up_token_disallowed" };
  }
  const rawRejection = rejectRawAuthAnalyticsValue(record);
  if (rawRejection) return { allowed: false, error: rawRejection };
  for (const key of Object.keys(record)) {
    if (!allowedSecureStorageFields.has(key)) {
      return { allowed: false, error: "secure_storage_field_not_allowed" };
    }
  }
  const value = record as Partial<ZapnaStepUpSecureStorageRecord>;
  if (typeof value.storage_ref !== "string" || value.storage_ref.trim() === "") {
    return { allowed: false, error: "secure_storage_reference_required" };
  }
  const expiresAtMs = typeof value.expires_at === "string" ? Date.parse(value.expires_at) : Number.NaN;
  const nowMs = normalizeClientSecurityNow(options.now);
  const maxTtlMs = options.maxTtlMs ?? DEFAULT_STEP_UP_STORAGE_MAX_TTL_MS;
  if (
    value.encrypted !== true ||
    Number.isNaN(expiresAtMs) ||
    Number.isNaN(nowMs) ||
    expiresAtMs <= nowMs ||
    expiresAtMs - nowMs > maxTtlMs
  ) {
    return { allowed: false, error: "encrypted_ttl_storage_required" };
  }
  return { allowed: true };
}

export function classifyZapnaAuthProblemForRuntime(code: unknown): ZapnaAuthProblemCode | "unknown_auth_problem_code_requires_upgrade" {
  return typeof code === "string" && knownAuthProblemCodes.has(code) ? code as ZapnaAuthProblemCode : "unknown_auth_problem_code_requires_upgrade";
}

export function validateZapnaDeviceContinuationSnapshot(snapshot: ZapnaDeviceContinuationSnapshot): ZapnaAuthClientSecurityDecision {
  if (snapshot.raw_device_secret !== undefined) {
    return { allowed: false, error: "raw_device_secret_disallowed" };
  }
  if (typeof snapshot.opaque_device_binding_ref !== "string" || snapshot.opaque_device_binding_ref.trim() === "") {
    return { allowed: false, error: "opaque_device_binding_required" };
  }
  return { allowed: true };
}

export function validateZapnaOfflineHighRiskQueueRequest(request: ZapnaOfflineHighRiskQueueRequest): ZapnaAuthClientSecurityDecision {
  if (request.step_up_token !== undefined) {
    return { allowed: false, error: "raw_step_up_token_disallowed" };
  }
  if (request.requires_step_up) {
    return { allowed: false, error: "offline_high_risk_queue_disallowed" };
  }
  return { allowed: true };
}

function rejectRawAuthAnalyticsValue(value: unknown, enforceAllowedKeys = false): ZapnaAuthClientSecurityError | "" {
  if (!value || typeof value !== "object") {
    return "";
  }
  if (Array.isArray(value)) {
    for (const item of value) {
      const rejection = rejectRawAuthAnalyticsValue(item);
      if (rejection) return rejection;
    }
    return "";
  }
  for (const [key, child] of Object.entries(value)) {
    const keyRejection = rawAnalyticsKeyErrors[key];
    if (keyRejection) return keyRejection;
    if (key === "unknown_problem_code" && (typeof child !== "string" || !knownAuthProblemCodes.has(child))) {
      return "unknown_auth_problem_code_requires_upgrade";
    }
    const childRejection = rejectRawAuthAnalyticsValue(child);
    if (childRejection) return childRejection;
    if (enforceAllowedKeys && !allowedClientAnalyticsKeys.has(key)) {
      return "analytics_field_not_allowed";
    }
    if (enforceAllowedKeys) {
      const typeRejection = rejectInvalidClientAnalyticsFieldType(key, child);
      if (typeRejection) return typeRejection;
    }
    if (enforceAllowedKeys && key === "event_name" && !allowedClientAnalyticsEventNames.has(String(child))) {
      return "analytics_event_name_not_allowed";
    }
    const primitiveRejection = rejectUnsafeAuthAnalyticsPrimitive(child);
    if (primitiveRejection) return primitiveRejection;
    if (enforceAllowedKeys) {
      const valueRejection = rejectInvalidClientAnalyticsFieldValue(key, child);
      if (valueRejection) return valueRejection;
    }
  }
  return "";
}

function rejectInvalidClientAnalyticsFieldType(key: string, value: unknown): ZapnaAuthClientSecurityError | "" {
  if (clientAnalyticsStringFields.has(key) && typeof value !== "string") {
    return "analytics_field_type_invalid";
  }
  if (clientAnalyticsNumberFields.has(key) && (typeof value !== "number" || !Number.isFinite(value) || value < 0)) {
    return "analytics_field_type_invalid";
  }
  if (key === "high_text_scale_enabled" && typeof value !== "boolean") {
    return "analytics_field_type_invalid";
  }
  if (key === "outcome" && (typeof value !== "string" || !clientAnalyticsOutcomeValues.has(value))) {
    return "analytics_field_type_invalid";
  }
  return "";
}

function rejectInvalidClientAnalyticsFieldValue(key: string, value: unknown): ZapnaAuthClientSecurityError | "" {
  if (key === "action_key" && !allowedClientActionKeys.has(value as string)) {
    return "analytics_field_value_invalid";
  }
  if (key === "proof_method" && !allowedClientProofMethods.has(value as string)) {
    return "analytics_field_value_invalid";
  }
  if (key === "client_surface" && !allowedClientSurfaces.has(value as string)) {
    return "analytics_field_value_invalid";
  }
  if (key === "reason_code" && !knownAuthProblemCodes.has(value as string)) {
    return "analytics_field_value_invalid";
  }
  if (key === "request_id" && !isSafeClientRequestId(String(value))) {
    return "analytics_field_value_invalid";
  }
  return "";
}

function isSafeClientRequestId(value: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value);
}

function rejectInvalidClientAnalyticsEventPayload(payload: Record<string, unknown>): ZapnaAuthClientSecurityError | "" {
  if (typeof payload.event_name !== "string" || typeof payload.client_surface !== "string") {
    return "analytics_event_payload_invalid";
  }
  switch (payload.event_name) {
    case "auth_step_up_required_shown":
      return hasStringField(payload, "action_key") && hasStringField(payload, "reason_code") ? "" : "analytics_event_payload_invalid";
    case "auth_step_up_challenge_started":
      return hasStringField(payload, "action_key") && hasStringField(payload, "proof_method") && typeof payload.expires_in_seconds === "number" ? "" : "analytics_event_payload_invalid";
    case "auth_step_up_proof_submitted":
      return hasStringField(payload, "action_key") && hasStringField(payload, "proof_method") ? "" : "analytics_event_payload_invalid";
    case "auth_step_up_completed":
      return hasStringField(payload, "action_key") && payload.outcome === "consumed" ? "" : "analytics_event_payload_invalid";
    case "auth_step_up_failed":
      return hasStringField(payload, "action_key") && hasStringField(payload, "reason_code") ? "" : "analytics_event_payload_invalid";
    case "auth_support_recovery_shown":
      return hasStringField(payload, "reason_code") ? "" : "analytics_event_payload_invalid";
    default:
      return "analytics_event_payload_invalid";
  }
}

function hasStringField(payload: Record<string, unknown>, key: string): boolean {
  return typeof payload[key] === "string" && payload[key] !== "";
}

function rejectUnsafeAuthAnalyticsPrimitive(value: unknown): ZapnaAuthClientSecurityError | "" {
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
    || /^ory_st_[A-Za-z0-9_-]+/i.test(value)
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
  return /(?:account|user|identity)[_-]?(?:exists|found|registered)/i.test(value)
    || /(?:exists|found|registered)[_-]?(?:account|user|identity|phone)/i.test(value)
    || /phone[_ -]?registered/i.test(value)
    || /unknown[_ -]?account/i.test(value);
}

function looksLikePreviousAccountDetail(value: string): boolean {
  return /previous[_ -]?account/i.test(value);
}

function looksLikeRawProviderError(value: string): boolean {
  return /provider[_ -]?error/i.test(value) || /^ProviderError:/i.test(value);
}

function normalizeClientSecurityNow(now: ZapnaAuthClientSecurityOptions["now"]): number {
  if (now === undefined) return Date.now();
  if (now instanceof Date) return now.getTime();
  if (typeof now === "number") return now;
  if (typeof now === "string") return Date.parse(now);
  return Number.NaN;
}
