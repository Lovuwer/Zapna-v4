import assert from "node:assert/strict";
import { test } from "node:test";
import {
  VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS,
  ZAPNA_VERSION_POLICY_I18N_KEYS,
  ZapnaMobileVersionPolicyController,
  createZapnaApiClient,
  mobileHeadersFromMetadata,
  mobileNativeRuntimeMetadataFromExpoModules,
  protectedApiCallsAllowedByPolicy,
  resolveMobileAppMetadata,
  shouldFetchVersionPolicy
} from "./client.ts";

const metadata = {
  app: "customer",
  platformSource: "runtime_platform",
  nativeVersion: "1.0.0",
  buildNumber: "100",
  runtimeVersion: "1.0.0",
  updateChannel: "production",
  apiClientVersion: "1.0.0"
};

test("version policy helpers use exact V2-041 keys", () => {
  assert.deepEqual(Object.values(ZAPNA_VERSION_POLICY_I18N_KEYS), [
    "mobile.update.soft.title",
    "mobile.update.soft.body",
    "mobile.update.deadline.title",
    "mobile.update.deadline.body",
    "mobile.update.force.title",
    "mobile.update.force.body",
    "mobile.update.open_store",
    "mobile.update.check_again",
    "mobile.update.support"
  ]);
});

test("version policy fetch triggers include cold start login deep link and 12 hour foreground resume", () => {
  assert.equal(shouldFetchVersionPolicy("cold_start", Date.now()), true);
  assert.equal(shouldFetchVersionPolicy("login_complete", Date.now()), true);
  assert.equal(shouldFetchVersionPolicy("protected_deep_link", Date.now()), true);
  assert.equal(shouldFetchVersionPolicy("foreground_resume", 1_000, 1_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS - 1), false);
  assert.equal(shouldFetchVersionPolicy("foreground_resume", 1_000, 1_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS), true);
});

test("mobile version policy controller gates protected calls from latest policy decision", async () => {
  const calls = [];
  const client = {
    async GET(path, init) {
      calls.push({ path, init });
      return { data: { decision: calls.length === 1 ? "force_upgrade" : "allow" } };
    }
  };
  const controller = new ZapnaMobileVersionPolicyController(client, metadata, { platform: "ios" });

  const blocked = await controller.refresh("cold_start", 10_000);
  assert.equal(blocked.protectedCallsAllowed, false);
  assert.equal(controller.canCallProtectedAPI(), false);
  assert.equal(calls[0].init.params.query.platform, "ios");

  await controller.refresh("foreground_resume", 10_000 + 60_000);
  assert.equal(calls.length, 1);

  const allowed = await controller.refresh("foreground_resume", 10_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS);
  assert.equal(allowed.protectedCallsAllowed, true);
  assert.equal(controller.canCallProtectedAPI(), true);
});

test("mobile app metadata prefers native runtime values over stale config fallbacks", () => {
  const resolved = resolveMobileAppMetadata({
    app: "customer",
    fallback: {
      nativeVersion: "0.0.0",
      buildNumber: "100",
      runtimeVersion: "0.0.0",
      updateChannel: "production",
      apiClientVersion: "0.0.0"
    },
    runtime: {
      nativeApplicationVersion: "2.7.1",
      nativeBuildVersion: "207010",
      runtimeVersion: "2.7.1",
      updateChannel: "production"
    }
  });

  assert.equal(resolved.nativeVersion, "2.7.1");
  assert.equal(resolved.buildNumber, "207010");
  assert.equal(resolved.runtimeVersion, "2.7.1");
  assert.equal(resolved.apiClientVersion, "0.0.0");
});

test("mobile app metadata reads concrete Expo runtime modules before config fallbacks", () => {
  const runtime = mobileNativeRuntimeMetadataFromExpoModules(
    {
      nativeApplicationVersion: "2.7.1",
      nativeBuildVersion: "207010"
    },
    {
      runtimeVersion: "2.7.1",
      channel: "production"
    }
  );
  const resolved = resolveMobileAppMetadata({
    app: "customer",
    fallback: {
      nativeVersion: "0.0.0",
      buildNumber: "100",
      runtimeVersion: "0.0.0",
      updateChannel: "staging",
      apiClientVersion: "1.0.0"
    },
    runtime
  });

  assert.deepEqual(runtime, {
    nativeApplicationVersion: "2.7.1",
    nativeBuildVersion: "207010",
    runtimeVersion: "2.7.1",
    updateChannel: "production"
  });
  assert.equal(resolved.nativeVersion, "2.7.1");
  assert.equal(resolved.buildNumber, "207010");
  assert.equal(resolved.runtimeVersion, "2.7.1");
  assert.equal(resolved.updateChannel, "production");
});

test("mobile app metadata rejects absent Expo runtime values when production bootstrap requires native metadata", () => {
  assert.throws(
    () => mobileNativeRuntimeMetadataFromExpoModules(null, null, { app: "customer", requireComplete: true }),
    /Expo native modules/
  );
  assert.throws(
    () => mobileNativeRuntimeMetadataFromExpoModules(
      { nativeApplicationVersion: "2.7.1", nativeBuildVersion: null },
      { runtimeVersion: "2.7.1", channel: "production" },
      { app: "customer", requireComplete: true }
    ),
    /Application\.nativeBuildVersion/
  );
});

test("version policy controller keeps cached allow for fetch failures under 12 hours", async () => {
  let mode = "allow";
  const client = {
    async GET() {
      if (mode === "throw") {
        throw new Error("version policy unavailable");
      }
      if (mode === "empty") {
        return {};
      }
      return { data: { decision: "allow" } };
    }
  };
  const controller = new ZapnaMobileVersionPolicyController(client, metadata, { platform: "ios" });

  const allowed = await controller.refresh("cold_start", 1_000);
  assert.equal(allowed.protectedCallsAllowed, true);

  mode = "throw";
  const cached = await controller.refresh("foreground_resume", 1_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS);
  assert.equal(cached.protectedCallsAllowed, true);
  assert.equal(cached.decision, "allow");

  mode = "empty";
  const closed = await controller.refresh("protected_deep_link", 1_000 + VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS + 1);
  assert.equal(closed.protectedCallsAllowed, false);
  assert.equal(closed.decision, null);
});

test("protected call decisions fail closed for blocking policy states", () => {
  assert.equal(protectedApiCallsAllowedByPolicy("allow"), true);
  assert.equal(protectedApiCallsAllowedByPolicy("soft_upgrade"), true);
  assert.equal(protectedApiCallsAllowedByPolicy("deadline_upgrade"), true);
  assert.equal(protectedApiCallsAllowedByPolicy("force_upgrade"), false);
  assert.equal(protectedApiCallsAllowedByPolicy("runtime_blocked"), false);
  assert.equal(protectedApiCallsAllowedByPolicy("unsupported_api_client"), false);
  assert.equal(protectedApiCallsAllowedByPolicy("kill_switch_blocked"), false);
});

test("generated client blocks protected requests through latest version policy state", async () => {
  let networkCalled = false;
  let observedMetadata = null;
  const client = createZapnaApiClient({
    baseUrl: "https://api.zapna.invalid",
    fetch: async () => {
      networkCalled = true;
      return new Response("{}", { status: 200 });
    },
    mobileHeaders: mobileHeadersFromMetadata(metadata, { platform: "android" }),
    versionPolicyState: () => ({
      decision: "force_upgrade",
      lastFetchedAtMs: 10_000,
      lastTrigger: "cold_start",
      protectedCallsAllowed: false
    }),
    onMetadata: metadata => {
      observedMetadata = metadata;
    }
  });

  const result = await client.GET(["", "v1", "_meta", "routes"].join("/"));

  assert.equal(networkCalled, false);
  assert.equal(result.response.status, 426);
  assert.equal(result.response.headers.get("X-Zapna-Compatibility-Decision"), "force_upgrade");
  assert.equal(observedMetadata.block_kind, "force_upgrade");
});
