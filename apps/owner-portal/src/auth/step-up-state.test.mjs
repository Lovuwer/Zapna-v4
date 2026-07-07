import assert from "node:assert/strict";
import { test } from "node:test";
import { ZAPNA_STEP_UP_ACTIONS_BY_KEY } from "../../../../packages/api-client-ts/src/auth-step-up-actions.ts";
import {
  accessibilityStepUpContract,
  selectReturnedProofMethods,
  toZapnaStepUpState,
  validateWebStepUpDisplayCache
} from "./step-up-state.ts";

const payoutConfigAction = ZAPNA_STEP_UP_ACTIONS_BY_KEY.payout_config_change.action_key;

test("owner portal maps V2-026 auth problems to typed non-bypass states", () => {
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_required", meta: { action_key: payoutConfigAction } }).kind, "step_up_required");
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_unavailable" }).bypass_allowed, false);
  assert.deepEqual(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", retry_after_seconds: 60 }, { nowMs: 5000 }), {
    kind: "provider_unavailable",
    bypass_allowed: false,
    retry_disabled_until_ms: 65000
  });
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", meta: { retry_after_seconds: 120 } }, { nowMs: 5000 }).retry_disabled_until_ms, 125000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed" }, { nowMs: 5000, retryAfter: "75" }).retry_disabled_until_ms, 80000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", retry_after_seconds: -1 }, { nowMs: 5000 }).retry_disabled_until_ms, 35000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", retry_after_seconds: "60" }, { nowMs: 5000 }).retry_disabled_until_ms, 35000);
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_token_expired" }).restart_challenge, true);
});

test("owner portal renders only proof methods returned by challenge metadata", () => {
  assert.deepEqual(selectReturnedProofMethods({
    required_proof_methods: ["totp"],
    requested_methods: ["otp", "totp", "webauthn"]
  }), ["totp"]);
  assert.deepEqual(selectReturnedProofMethods({
    required_proof_methods: ["totp", "sms_link"]
  }), ["totp"]);
});

test("owner portal keeps web-readable step-up cache non-secret and expiring", () => {
  assert.equal(validateWebStepUpDisplayCache({ otp: "123456" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ webauthn_payload: { raw: "payload" } }).allowed, false);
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
    action_key: payoutConfigAction,
    expires_at: "2026-06-30T12:02:00.000Z",
    high_text_scale_enabled: true
  }, { now: "2026-06-30T12:00:00.000Z" }), { allowed: true });
});

test("owner portal exposes accessibility state contract metadata", () => {
  assert.equal(accessibilityStepUpContract({ resendDisabled: false, highTextScaleEnabled: false }).error_summary_focus, true);
});
