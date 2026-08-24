import assert from "node:assert/strict";
import { test } from "node:test";
import { ZAPNA_STEP_UP_ACTIONS_BY_KEY } from "./auth-step-up-actions.ts";
import {
  buildZapnaAuthAnalyticsEvent,
  emitZapnaAuthAnalytics,
  validateZapnaAuthAnalyticsPayload
} from "./auth-analytics.ts";

const accountDeleteAction = ZAPNA_STEP_UP_ACTIONS_BY_KEY.account_delete.action_key;

const base = {
  client_surface: "customer_web",
  app_version: "1.2.3",
  runtime_version: "web-2026.06.30",
  request_id: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
};

test("V2-026 auth analytics builders emit only approved safe fields", () => {
  assert.deepEqual(buildZapnaAuthAnalyticsEvent("auth_step_up_required_shown", {
    ...base,
    action_key: accountDeleteAction,
    reason_code: "auth.step_up_required"
  }), {
    event_name: "auth_step_up_required_shown",
    client_surface: "customer_web",
    app_version: "1.2.3",
    runtime_version: "web-2026.06.30",
    request_id: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
    action_key: accountDeleteAction,
    reason_code: "auth.step_up_required"
  });

  assert.deepEqual(buildZapnaAuthAnalyticsEvent("auth_step_up_challenge_started", {
    ...base,
    action_key: accountDeleteAction,
    proof_method: "otp",
    expires_in_seconds: 120
  }), {
    event_name: "auth_step_up_challenge_started",
    client_surface: "customer_web",
    app_version: "1.2.3",
    runtime_version: "web-2026.06.30",
    request_id: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
    action_key: accountDeleteAction,
    proof_method: "otp",
    expires_in_seconds: 120
  });

  assert.deepEqual(buildZapnaAuthAnalyticsEvent("auth_step_up_completed", {
    ...base,
    action_key: accountDeleteAction,
    outcome: "consumed"
  }).outcome, "consumed");

  assert.equal(buildZapnaAuthAnalyticsEvent("auth_step_up_failed", {
    ...base,
    event_name: "auth_step_up_completed",
    action_key: accountDeleteAction,
    reason_code: "auth.step_up_token_expired"
  }).event_name, "auth_step_up_failed");
});

test("V2-026 auth analytics rejects raw secrets PII and existence hints recursively", () => {
  for (const { payload, error } of [
    { payload: { otp: "123456" }, error: "raw_otp_disallowed" },
    { payload: { token: "step-up-token" }, error: "raw_token_disallowed" },
    { payload: { phone_number: "invalid-fixture-phone-value" }, error: "raw_phone_disallowed" },
    { payload: { nonce: "invalid-fixture-nonce" }, error: "raw_nonce_disallowed" },
    { payload: { target_id: "target-123" }, error: "raw_target_id_disallowed" },
    { payload: { webauthn_payload: { raw: "payload" } }, error: "raw_webauthn_payload_disallowed" },
    { payload: { totp_value: "123456" }, error: "raw_totp_disallowed" },
    { payload: { previous_account_detail: "do-not-store" }, error: "previous_account_detail_disallowed" },
    { payload: { raw_provider_error: "provider stack" }, error: "raw_provider_error_disallowed" },
    { payload: { account_exists: true }, error: "existence_hint_disallowed" },
    { payload: { nested: { full_provider_error: "provider response" } }, error: "raw_provider_error_disallowed" },
    { payload: { nested: { full_ip: "invalid-fixture-ip-address" } }, error: "full_ip_disallowed" },
    { payload: { provider_secret: "invalid-fixture-provider-secret" }, error: "provider_secret_disallowed" },
    { payload: { private_key: "invalid-fixture-private-key" }, error: "private_key_disallowed" },
    { payload: { full_address: "invalid-fixture-address" }, error: "full_address_disallowed" },
    { payload: { full_provider_payload: { raw: "provider body" } }, error: "full_provider_payload_disallowed" },
    { payload: { raw_device_secret: "invalid-fixture-device-secret" }, error: "raw_device_secret_disallowed" },
    { payload: { queued_step_up_token: "invalid-fixture-queued-token" }, error: "offline_high_risk_queue_disallowed" }
  ]) {
    assert.deepEqual(validateZapnaAuthAnalyticsPayload(payload), { allowed: false, error });
  }

  assert.deepEqual(validateZapnaAuthAnalyticsPayload({
    event_name: "auth_step_up_failed",
    client_surface: "customer_web",
    action_key: accountDeleteAction,
    reason_code: "auth.step_up_token_expired",
    request_id: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
    retry_after_seconds: 30,
    high_text_scale_enabled: true
  }), { allowed: true });

  assert.deepEqual(validateZapnaAuthAnalyticsPayload({
    event_name: "auth_unknown_event",
    client_surface: "customer_web"
  }), { allowed: false, error: "analytics_event_name_not_allowed" });

  for (const { payload, error } of [
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", request_id: "+919876543210" }, error: "raw_phone_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", request_id: "192.168.10.25" }, error: "full_ip_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: accountDeleteAction, reason_code: "auth.step_up_required", request_id: "req_v2_026_client_001" }, error: "analytics_field_value_invalid" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "invalid-fixture-step-up-token" }, error: "raw_token_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "acct_12345" }, error: "analytics_field_value_invalid" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "4e9c4c92-6e1e-4d34-9d8f-8e4ff2db65e9" }, error: "analytics_field_value_invalid" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "target-123" }, error: "raw_target_id_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "invalid-fixture-nonce" }, error: "raw_nonce_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "account_exists_for_phone" }, error: "existence_hint_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "phone_registered" }, error: "existence_hint_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "unknown_account" }, error: "existence_hint_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "previous_account_email_present" }, error: "previous_account_detail_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "provider_error_payload" }, error: "raw_provider_error_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "ProviderError: upstream OTP provider returned full response body" }, error: "raw_provider_error_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", request_id: "ory_st_session_token_body" }, error: "raw_token_disallowed" },
    { payload: { event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "123456" }, error: "raw_otp_disallowed" }
  ]) {
    assert.deepEqual(validateZapnaAuthAnalyticsPayload(payload), { allowed: false, error });
  }
});

test("V2-026 auth analytics enforces event-specific safe schemas", () => {
  for (const payload of [
    { event_name: "auth_step_up_required_shown", client_surface: "customer_web", reason_code: "auth.step_up_required" },
    { event_name: "auth_step_up_challenge_started", client_surface: "customer_web", action_key: accountDeleteAction, proof_method: "otp" },
    { event_name: "auth_step_up_proof_submitted", client_surface: "customer_web", action_key: accountDeleteAction },
    { event_name: "auth_step_up_completed", client_surface: "customer_web", action_key: accountDeleteAction, outcome: "failed" },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: accountDeleteAction },
    { event_name: "auth_support_recovery_shown", client_surface: "customer_web" }
  ]) {
    assert.deepEqual(validateZapnaAuthAnalyticsPayload(payload), { allowed: false, error: "analytics_event_payload_invalid" });
  }

  assert.deepEqual(validateZapnaAuthAnalyticsPayload({
    event_name: "auth_step_up_proof_submitted",
    client_surface: "customer_web",
    action_key: accountDeleteAction,
    proof_method: "otp"
  }), { allowed: true });
});

test("V2-026 auth analytics rejects unsafe runtime types for approved fields", () => {
  for (const payload of [
    { event_name: "auth_step_up_failed", client_surface: { value: "customer_web" } },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: { value: accountDeleteAction } },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", proof_method: ["otp"] },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", outcome: "unknown" },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", retry_after_seconds: "30" },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", retry_after_seconds: -1 },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", expires_in_seconds: Number.POSITIVE_INFINITY },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", high_text_scale_enabled: "true" }
  ]) {
    assert.deepEqual(validateZapnaAuthAnalyticsPayload(payload), { allowed: false, error: "analytics_field_type_invalid" });
  }
});

test("V2-026 auth analytics failures drop best-effort events without blocking auth decisions", async () => {
  const event = buildZapnaAuthAnalyticsEvent("auth_support_recovery_shown", {
    ...base,
    reason_code: "auth.recycled_number_risk"
  });
  const emitted = await emitZapnaAuthAnalytics(event, async () => {
    throw new Error("analytics sink unavailable");
  });

  assert.equal(emitted, false);
});
