import assert from "node:assert/strict";
import { test } from "node:test";
import { ZAPNA_STEP_UP_ACTIONS_BY_KEY } from "../../../../packages/api-client-ts/src/auth-step-up-actions.ts";
import {
  accessibilityStepUpContract,
  selectReturnedProofMethods,
  toZapnaStepUpState,
  validateWebStepUpDisplayCache
} from "./step-up-state.ts";

const accountDeleteAction = ZAPNA_STEP_UP_ACTIONS_BY_KEY.account_delete.action_key;

test("customer web maps V2-026 auth problems to typed non-bypass states", () => {
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_required", meta: { action_key: accountDeleteAction } }).kind, "step_up_required");
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_unavailable" }).kind, "step_up_unavailable");
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_action_disabled" }).kind, "step_up_action_disabled");
  assert.deepEqual(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", retry_after_seconds: 45 }, { nowMs: 1000 }), {
    kind: "provider_unavailable",
    bypass_allowed: false,
    retry_disabled_until_ms: 46000
  });
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", meta: { retry_after_seconds: 120 } }, { nowMs: 1000 }).retry_disabled_until_ms, 121000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed" }, { nowMs: 1000, retryAfter: "75" }).retry_disabled_until_ms, 76000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", retry_after_seconds: 0 }, { nowMs: 1000 }).retry_disabled_until_ms, 31000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", retry_after_seconds: "45" }, { nowMs: 1000 }).retry_disabled_until_ms, 31000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", retry_after_seconds: 7200 }, { nowMs: 1000 }).retry_disabled_until_ms, 3601000);
  assert.deepEqual(toZapnaStepUpState({ code: "auth.recycled_number_risk", meta: { previous_account_email: "hidden@example.invalid" } }), {
    kind: "support_review_required",
    bypass_allowed: false,
    reveals_previous_account_details: false
  });
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_token_consumed" }).restart_challenge, true);
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_token_expired" }).retry_token_consume, false);
});

test("customer web renders only proof methods returned by challenge metadata", () => {
  assert.deepEqual(selectReturnedProofMethods({
    required_proof_methods: ["otp", "webauthn"],
    requested_methods: ["otp", "totp", "webauthn"]
  }), ["otp", "webauthn"]);
  assert.deepEqual(selectReturnedProofMethods({
    required_proof_methods: ["otp", "sms_link"]
  }), ["otp"]);
});

test("customer web keeps web-readable step-up cache non-secret and expiring", () => {
  assert.equal(validateWebStepUpDisplayCache({ nonce: "invalid-fixture-nonce" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ target_id: "target-123" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ device_secret: "invalid-fixture-device-secret", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ verification_value: "invalid-fixture-code-or-token", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ kratos_native_session_token: "invalid-fixture-kratos-token", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ previous_account_email: "hidden@example.invalid", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ account_exists: true, expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ full_ip: "invalid-fixture-ip-address", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ provider_secret: "invalid-fixture-secret", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ extra: "not-display-state", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ action_key: "+919876543210", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ action_key: "invalid-fixture-step-up-token", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ action_key: "target-123", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ action_key: "invalid-fixture-nonce", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ action_key: "account_exists_for_phone", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ action_key: "previous_account_email_present", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ action_key: "provider_error_payload", expires_at: "2026-06-30T12:03:00.000Z" }, { now: "2026-06-30T12:00:00.000Z" }).allowed, false);
  assert.deepEqual(validateWebStepUpDisplayCache({
    action_key: accountDeleteAction,
    expires_at: "2026-06-30T12:03:00.000Z",
    retry_after_seconds: 30
  }, { now: "2026-06-30T12:00:00.000Z" }), { allowed: true });
});

test("customer web exposes accessibility state contract metadata", () => {
  assert.deepEqual(accessibilityStepUpContract({ resendDisabled: true, highTextScaleEnabled: true }), {
    otp_input_label: "One-time code",
    error_summary_focus: true,
    countdown_live_region: "polite",
    resend_disabled: true,
    high_text_scale_enabled: true
  });
});
