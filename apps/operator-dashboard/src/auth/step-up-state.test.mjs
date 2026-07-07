import assert from "node:assert/strict";
import { test } from "node:test";
import { ZAPNA_STEP_UP_ACTIONS_BY_KEY } from "../../../../packages/api-client-ts/src/auth-step-up-actions.ts";
import {
  accessibilityStepUpContract,
  selectReturnedProofMethods,
  toZapnaStepUpState,
  validateWebStepUpDisplayCache
} from "./step-up-state.ts";

const complianceQueryAction = ZAPNA_STEP_UP_ACTIONS_BY_KEY.compliance_query_run.action_key;

test("operator dashboard maps V2-026 auth problems to typed non-bypass states", () => {
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_required", meta: { action_key: complianceQueryAction } }).kind, "step_up_required");
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_action_disabled" }).kind, "step_up_action_disabled");
  assert.equal(toZapnaStepUpState({ code: "auth.recycled_number_risk" }).reveals_previous_account_details, false);
  assert.equal(toZapnaStepUpState({ code: "auth.step_up_token_consumed" }).retry_token_consume, false);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed" }, { nowMs: 9000 }).retry_disabled_until_ms, 39000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", meta: { retry_after_seconds: 120 } }, { nowMs: 9000 }).retry_disabled_until_ms, 129000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed" }, { nowMs: 9000, retryAfter: "75" }).retry_disabled_until_ms, 84000);
  assert.equal(toZapnaStepUpState({ code: "auth.provider_unavailable_fail_closed", retry_after_seconds: Number.NaN }, { nowMs: 9000 }).retry_disabled_until_ms, 39000);
});

test("operator dashboard renders only proof methods returned by challenge metadata", () => {
  assert.deepEqual(selectReturnedProofMethods({
    required_proof_methods: ["webauthn"],
    requested_methods: ["otp", "totp"]
  }), ["webauthn"]);
  assert.deepEqual(selectReturnedProofMethods({
    required_proof_methods: ["webauthn", "sms_link"]
  }), ["webauthn"]);
});

test("operator dashboard keeps web-readable step-up cache non-secret and expiring", () => {
  assert.equal(validateWebStepUpDisplayCache({ phone_number: "invalid-fixture-phone-value" }).allowed, false);
  assert.equal(validateWebStepUpDisplayCache({ full_provider_error: "provider stack" }).allowed, false);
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
    action_key: complianceQueryAction,
    expires_at: "2026-06-30T12:01:00.000Z",
    retry_after_seconds: 30
  }, { now: "2026-06-30T12:00:00.000Z" }), { allowed: true });
});

test("operator dashboard exposes accessibility state contract metadata", () => {
  assert.equal(accessibilityStepUpContract({ resendDisabled: true, highTextScaleEnabled: false }).countdown_live_region, "polite");
});
