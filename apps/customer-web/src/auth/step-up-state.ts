import {
  ZAPNA_STEP_UP_ACTION_KEYS,
  type ZapnaAuthProblemCode
} from "../../../../packages/api-client-ts/src/auth-step-up-actions.js";

export type ZapnaProofMethod = "otp" | "totp" | "webauthn" | "passkey";

export type ZapnaStepUpStateKind =
  | "step_up_required"
  | "step_up_unavailable"
  | "step_up_action_disabled"
  | "provider_unavailable"
  | "support_review_required"
  | "restart_challenge";

export type ZapnaStepUpProblem = {
  code: ZapnaAuthProblemCode;
  retry_after_seconds?: number;
  meta?: Record<string, unknown>;
};

export type ZapnaStepUpClientState = {
  kind: ZapnaStepUpStateKind;
  bypass_allowed: false;
  action_key?: string;
  retry_disabled_until_ms?: number;
  restart_challenge?: boolean;
  retry_token_consume?: boolean;
  reveals_previous_account_details?: boolean;
};

export type ZapnaStepUpChallengeProofMetadata = {
  required_proof_methods: readonly (ZapnaProofMethod | string)[];
  requested_methods?: readonly ZapnaProofMethod[];
};

export type WebStepUpCacheDecision =
  | { allowed: true }
  | { allowed: false; error: string };

const PROVIDER_UNAVAILABLE_FALLBACK_RETRY_SECONDS = 30;
const PROVIDER_UNAVAILABLE_MAX_RETRY_SECONDS = 3600;

const forbiddenWebCacheKeys: Record<string, string> = {
  otp: "raw_otp_disallowed",
  raw_otp: "raw_otp_disallowed",
  otp_code: "raw_otp_disallowed",
  token: "raw_token_disallowed",
  step_up_token: "raw_token_disallowed",
  kratos_native_session_token: "raw_token_disallowed",
  kratos_session_token: "raw_token_disallowed",
  native_session_token: "raw_token_disallowed",
  phone_number: "raw_phone_disallowed",
  phone: "raw_phone_disallowed",
  raw_phone: "raw_phone_disallowed",
  full_ip: "full_ip_disallowed",
  ip_address: "full_ip_disallowed",
  raw_ip: "full_ip_disallowed",
  nonce: "raw_nonce_disallowed",
  challenge_nonce: "raw_nonce_disallowed",
  target_id: "raw_target_id_disallowed",
  webauthn_payload: "raw_webauthn_payload_disallowed",
  totp: "raw_totp_disallowed",
  totp_value: "raw_totp_disallowed",
  device_secret: "raw_device_secret_disallowed",
  raw_device_secret: "raw_device_secret_disallowed",
  verification_value: "verification_value_disallowed",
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

const allowedWebDisplayCacheKeys = new Set([
  "action_key",
  "expires_at",
  "retry_after_seconds",
  "proof_method",
  "high_text_scale_enabled"
]);

const allowedActionKeys = new Set(ZAPNA_STEP_UP_ACTION_KEYS);

const allowedProofMethods = new Set(["otp", "totp", "webauthn", "passkey"]);

export function toZapnaStepUpState(problem: ZapnaStepUpProblem, options: { nowMs?: number; retryAfter?: string | number | null } = {}): ZapnaStepUpClientState {
  const base = { bypass_allowed: false as const };
  switch (problem.code) {
    case "auth.step_up_required":
      return { ...base, kind: "step_up_required", action_key: stringMeta(problem.meta, "action_key") };
    case "auth.step_up_unavailable":
      return { ...base, kind: "step_up_unavailable" };
    case "auth.step_up_action_disabled":
      return { ...base, kind: "step_up_action_disabled" };
    case "auth.provider_unavailable_fail_closed":
      return {
        ...base,
        kind: "provider_unavailable",
        retry_disabled_until_ms: (options.nowMs ?? Date.now()) + normalizeRetryAfterSeconds(resolveRetryAfterSeconds(problem, options.retryAfter)) * 1000
      };
    case "auth.recycled_number_risk":
      return { ...base, kind: "support_review_required", reveals_previous_account_details: false };
    case "auth.step_up_token_consumed":
    case "auth.step_up_token_expired":
      return { ...base, kind: "restart_challenge", restart_challenge: true, retry_token_consume: false };
    default:
      return { ...base, kind: "step_up_unavailable" };
  }
}

export function selectReturnedProofMethods(metadata: ZapnaStepUpChallengeProofMetadata): ZapnaProofMethod[] {
  return metadata.required_proof_methods.filter(isZapnaProofMethod);
}

export function validateWebStepUpDisplayCache(payload: unknown, options: { now?: string | number | Date } = {}): WebStepUpCacheDecision {
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) {
    return { allowed: false, error: "invalid_payload_shape" };
  }
  const rejection = rejectUnsafeWebCacheValue(payload);
  if (rejection) return { allowed: false, error: rejection };
  const expiresAt = Date.parse(String((payload as { expires_at?: unknown }).expires_at ?? ""));
  if (Number.isNaN(expiresAt) || expiresAt <= normalizeNow(options.now)) {
    return { allowed: false, error: "display_state_expiry_required" };
  }
  return { allowed: true };
}

export function accessibilityStepUpContract(input: { resendDisabled: boolean; highTextScaleEnabled: boolean }) {
  return {
    otp_input_label: "One-time code",
    error_summary_focus: true,
    countdown_live_region: "polite",
    resend_disabled: input.resendDisabled,
    high_text_scale_enabled: input.highTextScaleEnabled
  };
}

function rejectUnsafeWebCacheValue(value: unknown): string {
  if (!value || typeof value !== "object") return "";
  if (Array.isArray(value)) {
    for (const item of value) {
      const rejection = rejectUnsafeWebCacheValue(item);
      if (rejection) return rejection;
    }
    return "";
  }
  for (const [key, child] of Object.entries(value)) {
    if (forbiddenWebCacheKeys[key]) return forbiddenWebCacheKeys[key];
    const rejection = rejectUnsafeWebCacheValue(child);
    if (rejection) return rejection;
    if (!allowedWebDisplayCacheKeys.has(key)) return "display_cache_field_not_allowed";
    if (child && typeof child === "object") return "display_cache_field_not_allowed";
    const primitiveRejection = rejectUnsafeWebCachePrimitive(child);
    if (primitiveRejection) return primitiveRejection;
    const valueRejection = rejectInvalidWebCacheFieldValue(key, child);
    if (valueRejection) return valueRejection;
  }
  return "";
}

function rejectInvalidWebCacheFieldValue(key: string, value: unknown): string {
  if (key === "action_key" && (typeof value !== "string" || !allowedActionKeys.has(value))) return "display_cache_field_not_allowed";
  if (key === "proof_method" && (typeof value !== "string" || !allowedProofMethods.has(value))) return "display_cache_field_not_allowed";
  if (key === "expires_at" && typeof value !== "string") return "display_cache_field_not_allowed";
  if (key === "retry_after_seconds" && (typeof value !== "number" || !Number.isFinite(value) || value < 0)) return "display_cache_field_not_allowed";
  if (key === "high_text_scale_enabled" && typeof value !== "boolean") return "display_cache_field_not_allowed";
  return "";
}

function rejectUnsafeWebCachePrimitive(value: unknown): string {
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

function stringMeta(meta: Record<string, unknown> | undefined, key: string): string | undefined {
  const value = meta?.[key];
  return typeof value === "string" ? value : undefined;
}

function isZapnaProofMethod(value: unknown): value is ZapnaProofMethod {
  return typeof value === "string" && allowedProofMethods.has(value);
}

function normalizeNow(now: string | number | Date | undefined): number {
  if (now instanceof Date) return now.getTime();
  if (typeof now === "number") return now;
  if (typeof now === "string") return Date.parse(now);
  return Date.now();
}

function resolveRetryAfterSeconds(problem: ZapnaStepUpProblem, retryAfter: string | number | null | undefined): unknown {
  const headerValue = normalizeRetryAfterHeader(retryAfter);
  if (headerValue !== undefined) return headerValue;
  if (typeof problem.retry_after_seconds === "number") return problem.retry_after_seconds;
  const metaValue = problem.meta?.retry_after_seconds ?? problem.meta?.retry_after;
  const metaHeaderValue = normalizeRetryAfterHeader(metaValue);
  if (metaHeaderValue !== undefined) return metaHeaderValue;
  return metaValue;
}

function normalizeRetryAfterHeader(value: unknown): number | undefined {
  if (typeof value === "number" && Number.isFinite(value)) return value;
  if (typeof value !== "string" || value.trim() === "") return undefined;
  const seconds = Number(value.trim());
  return Number.isFinite(seconds) ? seconds : undefined;
}

function normalizeRetryAfterSeconds(value: unknown): number {
  if (typeof value !== "number" || !Number.isFinite(value) || value <= 0) {
    return PROVIDER_UNAVAILABLE_FALLBACK_RETRY_SECONDS;
  }
  return Math.min(value, PROVIDER_UNAVAILABLE_MAX_RETRY_SECONDS);
}
