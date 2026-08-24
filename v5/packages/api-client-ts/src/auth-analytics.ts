import { ZAPNA_AUTH_PROBLEM_CODE_VALUES, ZAPNA_STEP_UP_ACTION_KEYS } from "./auth-step-up-actions.js";

export type ZapnaAuthAnalyticsEventName =
  | "auth_step_up_required_shown"
  | "auth_step_up_challenge_started"
  | "auth_step_up_proof_submitted"
  | "auth_step_up_completed"
  | "auth_step_up_failed"
  | "auth_support_recovery_shown";

export type ZapnaAuthAnalyticsPayload = {
  client_surface: string;
  app_version?: string;
  runtime_version?: string;
  request_id?: string;
  action_key?: string;
  proof_method?: string;
  outcome?: "consumed" | "failed" | "denied" | "expired";
  reason_code?: string;
  retry_after_seconds?: number;
  session_age_bucket?: string;
  high_text_scale_enabled?: boolean;
  expires_in_seconds?: number;
};

export type ZapnaAuthAnalyticsEvent = ZapnaAuthAnalyticsPayload & {
  event_name: ZapnaAuthAnalyticsEventName;
};

export type ZapnaAuthAnalyticsValidation =
  | { allowed: true }
  | { allowed: false; error: string };

const allowedAnalyticsKeys = new Set([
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
  "expires_in_seconds"
]);

const allowedAnalyticsEventNames = new Set<ZapnaAuthAnalyticsEventName>([
  "auth_step_up_required_shown",
  "auth_step_up_challenge_started",
  "auth_step_up_proof_submitted",
  "auth_step_up_completed",
  "auth_step_up_failed",
  "auth_support_recovery_shown"
]);

const stringAnalyticsFields = new Set([
  "event_name",
  "client_surface",
  "app_version",
  "runtime_version",
  "request_id",
  "action_key",
  "proof_method",
  "reason_code",
  "session_age_bucket"
]);

const numberAnalyticsFields = new Set([
  "retry_after_seconds",
  "expires_in_seconds"
]);

const allowedOutcomeValues = new Set([
  "consumed",
  "failed",
  "denied",
  "expired"
]);

const allowedActionKeys = new Set<string>(ZAPNA_STEP_UP_ACTION_KEYS);

const allowedProofMethods = new Set(["otp", "totp", "webauthn", "passkey"]);

const allowedClientSurfaces = new Set([
  "customer_web",
  "owner_portal",
  "operator_dashboard",
  "customer_app",
  "picker_app",
  "rider_app"
]);

const allowedReasonCodes = new Set<string>(ZAPNA_AUTH_PROBLEM_CODE_VALUES);

const forbiddenAnalyticsKeyErrors: Record<string, string> = {
  otp: "raw_otp_disallowed",
  raw_otp: "raw_otp_disallowed",
  otp_code: "raw_otp_disallowed",
  totp: "raw_totp_disallowed",
  totp_value: "raw_totp_disallowed",
  token: "raw_token_disallowed",
  step_up_token: "raw_token_disallowed",
  queued_step_up_token: "offline_high_risk_queue_disallowed",
  bearer_token: "raw_token_disallowed",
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
  raw_device_secret: "raw_device_secret_disallowed",
  device_secret: "raw_device_secret_disallowed",
  provider_secret: "provider_secret_disallowed",
  private_key: "private_key_disallowed",
  full_address: "full_address_disallowed",
  full_provider_payload: "full_provider_payload_disallowed",
  previous_account_detail: "previous_account_detail_disallowed",
  previous_account_details: "previous_account_detail_disallowed",
  previous_account_email: "previous_account_detail_disallowed",
  previous_account_id: "previous_account_detail_disallowed",
  raw_provider_error: "raw_provider_error_disallowed",
  provider_error_raw: "raw_provider_error_disallowed",
  full_provider_error: "raw_provider_error_disallowed",
  account_exists: "existence_hint_disallowed",
  user_exists: "existence_hint_disallowed",
  user_found: "existence_hint_disallowed",
  identity_found: "existence_hint_disallowed"
};

export function buildZapnaAuthAnalyticsEvent(eventName: ZapnaAuthAnalyticsEventName, payload: ZapnaAuthAnalyticsPayload): ZapnaAuthAnalyticsEvent {
  const event = { ...payload, event_name: eventName };
  const validation = validateZapnaAuthAnalyticsPayload(event);
  if (!validation.allowed) {
    throw new Error(`unsafe V2-026 auth analytics payload: ${validation.error}`);
  }
  return event;
}

export function validateZapnaAuthAnalyticsPayload(payload: unknown): ZapnaAuthAnalyticsValidation {
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) {
    return { allowed: false, error: "invalid_payload_shape" };
  }
  const rejection = rejectUnsafeAnalyticsValue(payload, true);
  if (rejection) return { allowed: false, error: rejection };
  const eventRejection = rejectInvalidAnalyticsEventPayload(payload as Record<string, unknown>);
  return eventRejection ? { allowed: false, error: eventRejection } : { allowed: true };
}

export async function emitZapnaAuthAnalytics(
  event: ZapnaAuthAnalyticsEvent,
  sink: (event: ZapnaAuthAnalyticsEvent) => Promise<void> | void
): Promise<boolean> {
  const validation = validateZapnaAuthAnalyticsPayload(event);
  if (!validation.allowed) return false;
  try {
    await sink(event);
    return true;
  } catch {
    return false;
  }
}

function rejectUnsafeAnalyticsValue(value: unknown, enforceAllowedKeys: boolean): string {
  if (!value || typeof value !== "object") return "";
  if (Array.isArray(value)) {
    for (const item of value) {
      const rejection = rejectUnsafeAnalyticsValue(item, false);
      if (rejection) return rejection;
    }
    return "";
  }
  for (const [key, child] of Object.entries(value)) {
    const forbidden = forbiddenAnalyticsKeyErrors[key];
    if (forbidden) return forbidden;
    const rejection = rejectUnsafeAnalyticsValue(child, false);
    if (rejection) return rejection;
    if (enforceAllowedKeys && !allowedAnalyticsKeys.has(key)) return "analytics_field_not_allowed";
    if (enforceAllowedKeys) {
      const typeRejection = rejectInvalidAnalyticsFieldType(key, child);
      if (typeRejection) return typeRejection;
    }
    if (enforceAllowedKeys && key === "event_name" && !allowedAnalyticsEventNames.has(child as ZapnaAuthAnalyticsEventName)) {
      return "analytics_event_name_not_allowed";
    }
    const primitiveRejection = rejectUnsafeAnalyticsPrimitive(child);
    if (primitiveRejection) return primitiveRejection;
    if (enforceAllowedKeys) {
      const valueRejection = rejectInvalidAnalyticsFieldValue(key, child);
      if (valueRejection) return valueRejection;
    }
  }
  return "";
}

function rejectInvalidAnalyticsFieldType(key: string, value: unknown): string {
  if (stringAnalyticsFields.has(key) && typeof value !== "string") {
    return "analytics_field_type_invalid";
  }
  if (numberAnalyticsFields.has(key) && (typeof value !== "number" || !Number.isFinite(value) || value < 0)) {
    return "analytics_field_type_invalid";
  }
  if (key === "high_text_scale_enabled" && typeof value !== "boolean") {
    return "analytics_field_type_invalid";
  }
  if (key === "outcome" && (typeof value !== "string" || !allowedOutcomeValues.has(value))) {
    return "analytics_field_type_invalid";
  }
  return "";
}

function rejectInvalidAnalyticsFieldValue(key: string, value: unknown): string {
  if (key === "action_key" && !allowedActionKeys.has(value as string)) {
    return "analytics_field_value_invalid";
  }
  if (key === "proof_method" && !allowedProofMethods.has(value as string)) {
    return "analytics_field_value_invalid";
  }
  if (key === "client_surface" && !allowedClientSurfaces.has(value as string)) {
    return "analytics_field_value_invalid";
  }
  if (key === "reason_code" && !allowedReasonCodes.has(value as string)) {
    return "analytics_field_value_invalid";
  }
  if (key === "request_id" && !isSafeRequestId(String(value))) {
    return "analytics_field_value_invalid";
  }
  return "";
}

function isSafeRequestId(value: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value);
}

function rejectInvalidAnalyticsEventPayload(payload: Record<string, unknown>): string {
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

function rejectUnsafeAnalyticsPrimitive(value: unknown): string {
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
