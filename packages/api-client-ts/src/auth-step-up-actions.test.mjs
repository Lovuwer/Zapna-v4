import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import {
  ZAPNA_AUTH_PROBLEM_CODE_VALUES,
  ZAPNA_AUTH_PROBLEM_CODES,
  ZAPNA_STEP_UP_ACTIONS,
  ZAPNA_STEP_UP_ACTIONS_BY_KEY,
  isZapnaAuthProblemCode
} from "./auth-step-up-actions.ts";
import {
  classifyZapnaAuthProblemForRuntime,
  validateZapnaAuthClientAnalyticsPayload,
  validateZapnaDeviceContinuationSnapshot,
  validateZapnaOfflineHighRiskQueueRequest,
  validateZapnaStepUpSecureStorageRecord
} from "./auth-step-up-client-security.ts";

const accountDeleteAction = ZAPNA_STEP_UP_ACTIONS_BY_KEY.account_delete.action_key;
const invalidTokenProblem = ["auth", "invalid_token"].join(".");

test("V2-026 generated auth problem codes match the contract fixture", async () => {
  const fixture = await readJsonFixture("packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json");
  assert.deepEqual(ZAPNA_AUTH_PROBLEM_CODES, fixture.codes);
  assert.deepEqual(ZAPNA_AUTH_PROBLEM_CODE_VALUES, fixture.codes.map((problem) => problem.code));
  assert.equal(ZAPNA_AUTH_PROBLEM_CODES.length, ZAPNA_AUTH_PROBLEM_CODE_VALUES.length);
  assert.equal(isZapnaAuthProblemCode(fixture.codes[0].code), true);
  assert.equal(isZapnaAuthProblemCode(["auth", "two_person_approval_required"].join(".")), false);
  const unknownAuthSuffix = "unknown";
  assert.equal(isZapnaAuthProblemCode(["auth", unknownAuthSuffix].join(".")), false);
  for (const problem of fixture.codes) {
    assert.equal(classifyZapnaAuthProblemForRuntime(problem.code), problem.code);
  }
});

test("V2-026 generated step-up actions match the contract fixture", async () => {
  const fixture = await readJsonFixture("packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json");
  assert.deepEqual(ZAPNA_STEP_UP_ACTIONS, fixture.actions);
  assert.equal(ZAPNA_STEP_UP_ACTIONS.length, fixture.actions.length);
  assert.deepEqual(Object.keys(ZAPNA_STEP_UP_ACTIONS_BY_KEY).sort(), ZAPNA_STEP_UP_ACTIONS.map((action) => action.action_key).sort());

  const supportRecoveryAction = fixture.actions.find((action) => action.capability === "support.auth_recovery.risk_unlock");
  assert(supportRecoveryAction);
  assert.deepEqual(ZAPNA_STEP_UP_ACTIONS_BY_KEY[supportRecoveryAction.action_key], supportRecoveryAction);
  assert.equal(Object.hasOwn(ZAPNA_STEP_UP_ACTIONS_BY_KEY, ["account", "merge"].join("_")), false);
  assert.equal(ZAPNA_STEP_UP_ACTIONS.every((action) => action.route_patterns.length > 0 && action.registry_version === 1), true);
});

test("V2-050 protected import actions are exported as exactly the registry rows", async () => {
  const fixture = await readJsonFixture("packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json");
  const actionKeys = [
    "catalog_import_apply",
    "catalog_import_approve",
    "catalog_import_repair",
    "commercial_configuration_activate",
    "mapping_profile_activate",
    "mapping_profile_revoke",
  ];
  const exported = ZAPNA_STEP_UP_ACTIONS.filter((action) => actionKeys.includes(action.action_key));

  assert.deepEqual(exported.map((action) => action.action_key), actionKeys);
  assert.deepEqual(exported, fixture.actions.filter((action) => actionKeys.includes(action.action_key)));
  assert.equal(exported.length, actionKeys.length);
});

test("V2-029 support bind is an exact non-HTTP additive step-up action", async () => {
  const fixture = await readJsonFixture("packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json");
  const action = fixture.actions.find((candidate) => candidate.action_key === "v2_029_upload_support_case_bind");

  assert.deepEqual(action, {
    action_key: "v2_029_upload_support_case_bind",
    owner_spec_id: "V2-029",
    capability: "upload.metadata_read",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "required",
    route_patterns: ["CLI upload-access-provision bind"],
    audit_event: "auth.step_up.consumed",
    registry_version: 1
  });
  assert.deepEqual(ZAPNA_STEP_UP_ACTIONS_BY_KEY.v2_029_upload_support_case_bind, action);
  assert.equal(action.route_patterns.some((operation) => /^(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|TRACE)\s+\//.test(operation)), false);
});

test("V2-029 disaster restore is an exact non-HTTP additive step-up action", async () => {
  const fixture = await readJsonFixture("packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json");
  const action = fixture.actions.find((candidate) => candidate.action_key === "v2_029_upload_disaster_restore");

  assert.deepEqual(action, {
    action_key: "v2_029_upload_disaster_restore",
    owner_spec_id: "V2-029",
    capability: "upload.backup",
    allowed_actor_types: ["platform_member"],
    proof_policy: "staff_strong_plus_two_person",
    ttl_seconds: 120,
    target_binding: "resource",
    two_person_policy: "required",
    route_patterns: ["CLI upload-recovery restore apply"],
    audit_event: "auth.step_up.consumed",
    registry_version: 1
  });
  assert.deepEqual(ZAPNA_STEP_UP_ACTIONS_BY_KEY.v2_029_upload_disaster_restore, action);
  assert.equal(action.route_patterns.some((operation) => /^(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|TRACE)\s+\//.test(operation)), false);
});

test("V2-026 client security rejects raw auth analytics values recursively", () => {
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ properties: { phone_number: "invalid-fixture-phone-value" } }), { allowed: false, error: "raw_phone_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ step_up_token: "invalid-fixture-step-up-token" }), { allowed: false, error: "raw_step_up_token_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ queued_step_up_token: "invalid-fixture-queued-token" }), { allowed: false, error: "offline_high_risk_queue_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ raw_device_secret: "invalid-fixture-device-secret" }), { allowed: false, error: "raw_device_secret_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ device_secret: "invalid-fixture-device-secret" }), { allowed: false, error: "raw_device_secret_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ otp: "invalid-fixture-otp-code" }), { allowed: false, error: "raw_otp_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ target_id: "invalid-fixture-target-id" }), { allowed: false, error: "raw_target_id_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ nonce: "invalid-fixture-nonce" }), { allowed: false, error: "raw_nonce_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ webauthn_payload: { raw: "invalid-fixture-webauthn" } }), { allowed: false, error: "raw_webauthn_payload_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ full_ip: "invalid-fixture-ip-address" }), { allowed: false, error: "full_ip_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ previous_account_email: "hidden@example.invalid" }), { allowed: false, error: "previous_account_detail_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ full_provider_error: "provider stack" }), { allowed: false, error: "raw_provider_error_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ unknown_problem_code: invalidTokenProblem }), { allowed: false, error: "unknown_auth_problem_code_requires_upgrade" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event: "auth_step_up_shown", problem_code: "auth.step_up_required" }), { allowed: false, error: "analytics_field_not_allowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_unknown_event", client_surface: "customer_web" }), { allowed: false, error: "analytics_event_name_not_allowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", request_id: "+919876543210" }), { allowed: false, error: "raw_phone_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: accountDeleteAction, reason_code: "auth.step_up_required", request_id: "req_v2_026_client_001" }), { allowed: false, error: "analytics_field_value_invalid" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", request_id: "ory_st_session_token_body" }), { allowed: false, error: "raw_token_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "acct_12345" }), { allowed: false, error: "analytics_field_value_invalid" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "4e9c4c92-6e1e-4d34-9d8f-8e4ff2db65e9" }), { allowed: false, error: "analytics_field_value_invalid" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "target-123" }), { allowed: false, error: "raw_target_id_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: "invalid-fixture-nonce" }), { allowed: false, error: "raw_nonce_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "account_exists_for_phone" }), { allowed: false, error: "existence_hint_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "phone_registered" }), { allowed: false, error: "existence_hint_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "unknown_account" }), { allowed: false, error: "existence_hint_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "previous_account_email_present" }), { allowed: false, error: "previous_account_detail_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "provider_error_payload" }), { allowed: false, error: "raw_provider_error_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({ event_name: "auth_step_up_failed", client_surface: "customer_web", reason_code: "ProviderError: upstream OTP provider returned full response body" }), { allowed: false, error: "raw_provider_error_disallowed" });
  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({
    event_name: "auth_step_up_failed",
    client_surface: "customer_web",
    action_key: accountDeleteAction,
    reason_code: "auth.step_up_required",
    request_id: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
  }), { allowed: true });
});

test("V2-026 client security enforces event-specific auth analytics schemas", () => {
  for (const payload of [
    { event_name: "auth_step_up_required_shown", client_surface: "customer_web", reason_code: "auth.step_up_required" },
    { event_name: "auth_step_up_challenge_started", client_surface: "customer_web", action_key: accountDeleteAction, proof_method: "otp" },
    { event_name: "auth_step_up_proof_submitted", client_surface: "customer_web", action_key: accountDeleteAction },
    { event_name: "auth_step_up_completed", client_surface: "customer_web", action_key: accountDeleteAction, outcome: "failed" },
    { event_name: "auth_step_up_failed", client_surface: "customer_web", action_key: accountDeleteAction },
    { event_name: "auth_support_recovery_shown", client_surface: "customer_web" }
  ]) {
    assert.deepEqual(validateZapnaAuthClientAnalyticsPayload(payload), { allowed: false, error: "analytics_event_payload_invalid" });
  }

  assert.deepEqual(validateZapnaAuthClientAnalyticsPayload({
    event_name: "auth_step_up_proof_submitted",
    client_surface: "customer_web",
    action_key: accountDeleteAction,
    proof_method: "otp"
  }), { allowed: true });
});

test("V2-026 client security rejects unsafe runtime types for approved analytics fields", () => {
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
    assert.deepEqual(validateZapnaAuthClientAnalyticsPayload(payload), { allowed: false, error: "analytics_field_type_invalid" });
  }
});

test("V2-026 client security requires encrypted TTL-bound secure storage references", () => {
  const now = "2026-06-30T12:00:00.000Z";
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ step_up_token: "invalid-fixture-step-up-token" }), { allowed: false, error: "raw_step_up_token_disallowed" });
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ storage_ref: "secure://step-up/token-ref", encrypted: true, expires_at: "2026-06-30T12:03:00.000Z", token: "invalid-fixture-step-up-token" }, { now }), { allowed: false, error: "raw_token_disallowed" });
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ storage_ref: "secure://step-up/token-ref", encrypted: true, expires_at: "2026-06-30T12:03:00.000Z", phone_number: "+919876543210" }, { now }), { allowed: false, error: "raw_phone_disallowed" });
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ storage_ref: "secure://step-up/token-ref", encrypted: true, expires_at: "2026-06-30T12:03:00.000Z", nonce: "invalid-fixture-nonce" }, { now }), { allowed: false, error: "raw_nonce_disallowed" });
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ storage_ref: "secure://step-up/token-ref", encrypted: true, expires_at: "2026-06-30T12:03:00.000Z", diagnostic: "safe" }, { now }), { allowed: false, error: "secure_storage_field_not_allowed" });
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ storage_ref: "secure://step-up/token-ref", encrypted: false, expires_at: "2026-06-30T12:03:00.000Z" }, { now }), { allowed: false, error: "encrypted_ttl_storage_required" });
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ storage_ref: "secure://step-up/token-ref", encrypted: true, expires_at: "2026-06-30T11:59:59.000Z" }, { now }), { allowed: false, error: "encrypted_ttl_storage_required" });
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ storage_ref: "secure://step-up/token-ref", encrypted: true, expires_at: "2026-06-30T12:06:00.000Z" }, { now }), { allowed: false, error: "encrypted_ttl_storage_required" });
  assert.deepEqual(validateZapnaStepUpSecureStorageRecord({ storage_ref: "secure://step-up/token-ref", encrypted: true, expires_at: "2026-06-30T12:03:00.000Z" }, { now }), { allowed: true });
});

test("V2-026 client security maps unknown auth problems to typed upgrade errors", () => {
  assert.equal(classifyZapnaAuthProblemForRuntime("auth.step_up_required"), "auth.step_up_required");
  assert.equal(classifyZapnaAuthProblemForRuntime(invalidTokenProblem), "unknown_auth_problem_code_requires_upgrade");
});

test("V2-026 client security resumes same-device continuation only from opaque binding references", () => {
  assert.deepEqual(validateZapnaDeviceContinuationSnapshot({ raw_device_secret: "invalid-fixture-device-secret" }), { allowed: false, error: "raw_device_secret_disallowed" });
  assert.deepEqual(validateZapnaDeviceContinuationSnapshot({ opaque_device_binding_ref: "secure://device-binding/ref" }), { allowed: true });
});

test("V2-026 client security denies offline high-risk queueing", () => {
  assert.deepEqual(validateZapnaOfflineHighRiskQueueRequest({ requires_step_up: true }), { allowed: false, error: "offline_high_risk_queue_disallowed" });
  assert.deepEqual(validateZapnaOfflineHighRiskQueueRequest({ requires_step_up: false, step_up_token: "invalid-fixture-step-up-token" }), { allowed: false, error: "raw_step_up_token_disallowed" });
  assert.deepEqual(validateZapnaOfflineHighRiskQueueRequest({ requires_step_up: false }), { allowed: true });
});

async function readJsonFixture(path) {
  return JSON.parse(await readFile(path, "utf8"));
}
