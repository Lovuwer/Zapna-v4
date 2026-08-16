import assert from "node:assert/strict";
import { test } from "node:test";
import { ZAPNA_STEP_UP_ACTION_KEYS } from "@zapna/api-client-ts/auth-step-up-actions";
import {
  canQueueOfflineHighRiskAction,
  createExpoSecureAuthStorage,
  createNativeSecureAuthStorage,
  validateNativeAuthLocalCachePayload
} from "./secure-auth-storage.ts";

const accountDeleteAction = ZAPNA_STEP_UP_ACTION_KEYS[0];

test("customer app stores auth secrets only in approved OS-backed storage", async () => {
  const writes = [];
  const storage = createNativeSecureAuthStorage({
    provider: "expo-secure-store",
    osBacked: true,
    async setItemAsync(key, value, options) {
      writes.push({ key, value, options });
    }
  }, { surface: "customer-app" });

  await storage.storeKratosNativeSessionToken("invalid-fixture-kratos-native-token");
  await storage.storeZapnaDeviceSecret("invalid-fixture-device-secret");
  await storage.storeZapnaDeviceBindingProof(
    "v1:10000000-0000-4000-8000-000000000001:invalid-fixture-device-secret"
  );

  assert.deepEqual(writes.map((write) => write.key), [
    "zapna.customer-app.kratos_native_session_token",
    "zapna.customer-app.device_secret",
    "zapna.customer-app.device_binding_proof"
  ]);
  assert.deepEqual(writes.map((write) => write.options.requireAuthentication), [false, true, false]);
  assert.throws(() => createNativeSecureAuthStorage({
    provider: "async-storage",
    osBacked: false,
    async setItemAsync() {}
  }, { surface: "customer-app" }), /OS-backed secure storage/);
});

test("customer app production auth storage binds to Expo SecureStore", async () => {
  const writes = [];
  const reads = [];
  const deletes = [];
  const storage = await createExpoSecureAuthStorage({ surface: "customer-app" }, async () => ({
    AFTER_FIRST_UNLOCK_THIS_DEVICE_ONLY: "after-first-unlock-device-only",
    async setItemAsync(key, value, options) {
      writes.push({ key, value, options });
    },
    async getItemAsync(key) {
      reads.push(key);
      return "current-session";
    },
    async deleteItemAsync(key) {
      deletes.push(key);
    }
  }));

  await storage.storeKratosNativeSessionToken("invalid-fixture-kratos-native-token");
  assert.equal(await storage.getKratosNativeSessionToken(), "current-session");
  assert.equal(await storage.getZapnaDeviceBindingProof(), "current-session");
  await storage.clearAuthSession();

  assert.deepEqual(writes, [{
    key: "zapna.customer-app.kratos_native_session_token",
    value: "invalid-fixture-kratos-native-token",
    options: {
      requireAuthentication: false,
      keychainAccessible: "after-first-unlock-device-only"
    }
  }]);
  assert.deepEqual(reads, [
    "zapna.customer-app.kratos_native_session_token",
    "zapna.customer-app.device_binding_proof"
  ]);
  assert.deepEqual(deletes, [
    "zapna.customer-app.kratos_native_session_token",
    "zapna.customer-app.device_secret",
    "zapna.customer-app.device_binding_proof"
  ]);
});

test("customer app reads and deletes its current session", async () => {
  const deletes = [];
  const storage = createNativeSecureAuthStorage({
    provider: "expo-secure-store",
    osBacked: true,
    async setItemAsync() {},
    async getItemAsync(key) {
      return key.endsWith("kratos_native_session_token") ? "current-session" : null;
    },
    async deleteItemAsync(key) {
      deletes.push(key);
    }
  }, { surface: "customer-app" });

  assert.equal(await storage.getKratosNativeSessionToken(), "current-session");
  await storage.clearAuthSession();
  assert.deepEqual(deletes, [
    "zapna.customer-app.kratos_native_session_token",
    "zapna.customer-app.device_secret",
    "zapna.customer-app.device_binding_proof"
  ]);
});

test("customer app local auth cache rejects raw secrets and PII", () => {
  for (const payload of [
    { otp: "123456" },
    { step_up_token: "invalid-fixture-step-up-token" },
    { kratos_native_session_token: "invalid-fixture-kratos-token" },
    { device_secret: "invalid-fixture-device-secret" },
    { challenge_display_state: { verification_value: "invalid-fixture-code-or-token" } },
    { phone_number: "invalid-fixture-phone-value" },
    { nonce: "invalid-fixture-nonce" },
    { target_id: "target-123" },
    { webauthn_payload: { raw: "payload" } },
    { totp_value: "123456" },
    { full_provider_error: "provider stack" },
    { challenge_display_state: { action_key: "+919876543210", expires_at: "2026-06-30T12:03:00.000Z" } },
    { challenge_display_state: { action_key: "invalid-fixture-step-up-token", expires_at: "2026-06-30T12:03:00.000Z" } },
    { challenge_display_state: { action_key: "target-123", expires_at: "2026-06-30T12:03:00.000Z" } },
    { challenge_display_state: { action_key: "invalid-fixture-nonce", expires_at: "2026-06-30T12:03:00.000Z" } },
    { challenge_display_state: { action_key: "account_exists_for_phone", expires_at: "2026-06-30T12:03:00.000Z" } },
    { challenge_display_state: { action_key: "previous_account_email_present", expires_at: "2026-06-30T12:03:00.000Z" } },
    { challenge_display_state: { action_key: "provider_error_payload", expires_at: "2026-06-30T12:03:00.000Z" } }
  ]) {
    assert.equal(validateNativeAuthLocalCachePayload(payload).allowed, false);
  }
  assert.deepEqual(validateNativeAuthLocalCachePayload({ action_key: accountDeleteAction }, { now: "2026-06-30T12:00:00.000Z" }), { allowed: false, error: "cache_expiry_required" });
  assert.deepEqual(validateNativeAuthLocalCachePayload({ retry_after_seconds: 30 }, { now: "2026-06-30T12:00:00.000Z" }), { allowed: false, error: "cache_expiry_required" });
  assert.deepEqual(validateNativeAuthLocalCachePayload({ challenge_display_state: { action_key: accountDeleteAction } }, { now: "2026-06-30T12:00:00.000Z" }), { allowed: false, error: "cache_expiry_required" });
  assert.deepEqual(validateNativeAuthLocalCachePayload({ challenge_display_state: { action_key: accountDeleteAction, expires_at: "2026-06-30T11:59:59.000Z" } }, { now: "2026-06-30T12:00:00.000Z" }), { allowed: false, error: "cache_expiry_required" });
  assert.deepEqual(validateNativeAuthLocalCachePayload({
    challenge_display_state: {
      action_key: accountDeleteAction,
      expires_at: "2026-06-30T12:03:00.000Z"
    }
  }, { now: "2026-06-30T12:00:00.000Z" }), { allowed: true });
});

test("customer app cannot queue offline high-risk protected actions without fresh online challenge", () => {
  assert.deepEqual(canQueueOfflineHighRiskAction({
    action_key: accountDeleteAction,
    protected_mutation: true,
    requires_step_up: true,
    has_fresh_online_challenge: false
  }), { allowed: false, reason: "offline_mutations_forbidden" });

  assert.deepEqual(canQueueOfflineHighRiskAction({
    action_key: accountDeleteAction,
    protected_mutation: true,
    requires_step_up: true,
    has_fresh_online_challenge: true
  }), { allowed: false, reason: "offline_mutations_forbidden" });
});
