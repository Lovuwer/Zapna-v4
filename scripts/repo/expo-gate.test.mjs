import assert from "node:assert/strict";
import { mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

const expoGate = await import("./expo-gate.ts");

test("validates Expo app baselines and keeps production submission blocked", async () => {
  const root = join(tmpdir(), "zapna-expo-gate-test");
  const appRoot = join(root, "apps/customer-app");
  await mkdir(join(appRoot, "app"), { recursive: true });
  await mkdir(join(appRoot, "src"), { recursive: true });
  await writeFile(join(appRoot, "package.json"), JSON.stringify({
    name: "@zapna/customer-app",
    zapna: { baseline: { expoSdk: "54", react: "19.1.0", reactNative: "0.81", newArchitecture: true } },
    scripts: { "expo:doctor": "node ../../scripts/repo/expo-gate.ts doctor" }
  }));
  await writeFile(join(appRoot, "app.config.ts"), "export default { expo: { newArchEnabled: true, extra: { bd001StoreSubmission: 'blocked' } } };\n");
  await writeFile(join(appRoot, "tsconfig.json"), "{}\n");
  await writeFile(join(appRoot, "app/index.tsx"), "export default function App() { return null; }\n");
  await writeFile(join(appRoot, "src/app-metadata.ts"), "export const appMetadata = {};\n");
  await writeFile(join(appRoot, "eas.json"), JSON.stringify({
    build: { development: {}, preview: {}, production: {} },
    submit: { production: { storeSubmissionBlockedBy: "BD-001" } }
  }));

  const checks = await expoGate.collectExpoChecks(root, ["customer-app"]);
  assert.equal(checks.some((check) => check.code === "EVIDENCE-BD-001-STORE-SUBMISSION" && check.status === "pass"), true);
  assert.equal(checks.every((check) => check.status !== "fail"), true);
});

test("accepts an Expo Router layout as the application entry route", async () => {
  const root = join(tmpdir(), "zapna-expo-layout-entry-test");
  const appRoot = join(root, "apps/customer-app");
  await mkdir(join(appRoot, "app"), { recursive: true });
  await mkdir(join(appRoot, "src"), { recursive: true });
  await writeFile(join(appRoot, "package.json"), JSON.stringify({
    name: "@zapna/customer-app",
    zapna: { baseline: { expoSdk: "54", react: "19.1.0", reactNative: "0.81", newArchitecture: true } },
  }));
  await writeFile(join(appRoot, "app.config.ts"), "export default { expo: { newArchEnabled: true } };\n");
  await writeFile(join(appRoot, "tsconfig.json"), "{}\n");
  await writeFile(join(appRoot, "app/_layout.tsx"), "export default function Layout() { return null; }\n");
  await writeFile(join(appRoot, "src/app-metadata.ts"), "export const appMetadata = {};\n");
  await writeFile(join(appRoot, "eas.json"), JSON.stringify({
    build: { development: {}, preview: {}, production: {} },
    submit: { production: { storeSubmissionBlockedBy: "BD-001" } },
  }));

  const checks = await expoGate.collectExpoChecks(root, ["customer-app"]);
  assert.equal(checks.some((item) =>
    item.code === "V2-001-POLICY-EXPO-PATH"
      && item.message === "customer-app has an Expo Router entry route."
      && item.status === "pass"), true);
});

test("validates V2-050 EAS profiles channels runtime policy and remote versioning", async () => {
  const root = join(tmpdir(), "zapna-expo-v2-050-gate-test");
  const appRoot = join(root, "apps/customer-app");
  await mkdir(join(appRoot, "app"), { recursive: true });
  await mkdir(join(appRoot, "src"), { recursive: true });
  await writeFile(join(appRoot, "package.json"), JSON.stringify({
    name: "@zapna/customer-app",
    zapna: { baseline: { expoSdk: "54", react: "19.1.0", reactNative: "0.81", newArchitecture: true } },
    scripts: {
      "expo:doctor": "node ../../scripts/repo/expo-gate.ts doctor customer-app",
      "eas:validate": "node ../../scripts/repo/expo-gate.ts eas customer-app"
    }
  }));
  await writeFile(join(appRoot, "app.config.ts"), `export default {
    expo: {
      newArchEnabled: true,
      version: "1.2.3",
      runtimeVersion: { policy: "appVersion" },
      extra: {
        eas: { projectId: "fixture-customer-app" },
        zapna: {
          bd001StoreSubmission: "blocked",
          environmentChannels: { development: "development", preview: "preview", staging: "staging", production: "production" }
        }
      }
    }
  };\n`);
  await writeFile(join(appRoot, "tsconfig.json"), "{}\n");
  await writeFile(join(appRoot, "app/index.tsx"), "import { bootstrapCustomerAppRuntime, registerCustomerLoginCompletionPolicyCheck } from '../src/api-client.js';\nregisterCustomerLoginCompletionPolicyCheck();\nvoid bootstrapCustomerAppRuntime();\nexport default function App() { return null; }\n");
  await writeFile(join(appRoot, "src/api-client.ts"), `
import { Linking } from "react-native";
export function installCustomerAppLifecycleHandlers(runtime) {
  return Linking.addEventListener("url", async event => {
    await handleCustomerProtectedDeepLink(event.url, runtime);
  });
}
function isCustomerBlockedClientSupportDeepLink(parsed) {
  return parsed.pathname === "/support/blocked-client" ||
    (parsed.hostname === "support" && parsed.pathname === "/blocked-client");
}
export function triggerCustomerLoginComplete() { return Promise.resolve(null); }
export function registerCustomerLoginCompletionPolicyCheck() {
  globalThis.__ZAPNA_AUTH_LIFECYCLE__ = { customer: { onLoginComplete: triggerCustomerLoginComplete } };
}
export function handleCustomerProtectedDeepLink() { return Promise.resolve(true); }
`);
  await writeFile(join(appRoot, "src/app-metadata.ts"), "export const appMetadata = { apiClientVersion: '1.0.0' };\n");
  await writeFile(join(appRoot, "eas.json"), JSON.stringify({
    cli: { version: ">= 13.0.0", appVersionSource: "remote" },
    build: {
      development: { environment: "development", developmentClient: true, distribution: "internal", channel: "development" },
      preview: { environment: "preview", distribution: "internal", channel: "preview" },
      staging: { environment: "preview", distribution: "internal", channel: "staging" },
      production: { environment: "production", distribution: "store", channel: "production", autoIncrement: true }
    },
    submit: { production: { storeSubmissionBlockedBy: "BD-001" } }
  }));
  await writeV2050EvidenceFixtures(root);

  const checks = await expoGate.collectExpoChecks(root, ["customer-app"], { spec: "V2-050" });
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-EAS-PROFILE" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-EAS-REMOTE-VERSION" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-RUNTIME-POLICY" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-EAS-ROLLOUT-EVIDENCE" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-MOBILE-RELEASE-ROWS" && check.status === "pass"), true);
  assert.equal(checks.every((check) => check.status !== "fail"), true);
});

test("accepts the customer Router layout hook and Android Maps build-key reference", async () => {
  const root = join(tmpdir(), "zapna-expo-v2-050-router-maps-test");
  const appRoot = join(root, "apps/customer-app");
  await rm(root, { recursive: true, force: true });
  await mkdir(join(appRoot, "app"), { recursive: true });
  await mkdir(join(appRoot, "src"), { recursive: true });
  await writeFile(join(appRoot, "package.json"), JSON.stringify({
    name: "@zapna/customer-app",
    zapna: { baseline: { expoSdk: "54", react: "19.1.0", reactNative: "0.81", newArchitecture: true } },
    scripts: { "eas:validate": "node ../../scripts/repo/expo-gate.ts eas customer-app" }
  }));
  await writeFile(join(appRoot, "app.config.ts"), `
declare const process: { env?: { GOOGLE_MAPS_ANDROID_API_KEY?: string } };
const googleMapsAndroidAPIKey = process.env?.GOOGLE_MAPS_ANDROID_API_KEY ?? "";
export default {
  expo: {
    newArchEnabled: true,
    version: "1.2.3",
    runtimeVersion: { policy: "appVersion" },
    android: { config: { googleMaps: { apiKey: googleMapsAndroidAPIKey } } },
    extra: {
      eas: { projectId: "fixture-customer-app" },
      zapna: {
        bd001StoreSubmission: "blocked",
        environmentChannels: { development: "development", preview: "preview", staging: "staging", production: "production" }
      }
    }
  }
};\n`);
  await writeFile(join(appRoot, "tsconfig.json"), "{}\n");
  await writeFile(join(appRoot, "app/_layout.tsx"), `
import { registerCustomerLoginCompletionPolicyCheck } from "../src/api-client";
registerCustomerLoginCompletionPolicyCheck();
export default function Layout() { return null; }\n`);
  await writeFile(join(appRoot, "src/api-client.ts"), `
import { Linking } from "react-native";
export function installCustomerAppLifecycleHandlers(runtime) {
  return Linking.addEventListener("url", async event => {
    await handleCustomerProtectedDeepLink(event.url, runtime);
  });
}
function isCustomerBlockedClientSupportDeepLink(parsed) {
  return parsed.pathname === "/support/blocked-client" ||
    (parsed.hostname === "support" && parsed.pathname === "/blocked-client");
}
export function triggerCustomerLoginComplete() { return Promise.resolve(null); }
export function registerCustomerLoginCompletionPolicyCheck() {
  globalThis.__ZAPNA_AUTH_LIFECYCLE__ = { customer: { onLoginComplete: triggerCustomerLoginComplete } };
}
export function handleCustomerProtectedDeepLink() { return Promise.resolve(true); }\n`);
  await writeFile(join(appRoot, "src/app-metadata.ts"), "export const appMetadata = { apiClientVersion: '1.0.0' };\n");
  await writeFile(join(appRoot, "eas.json"), JSON.stringify({
    cli: { version: ">= 13.0.0", appVersionSource: "remote" },
    build: {
      development: { environment: "development", developmentClient: true, distribution: "internal", channel: "development" },
      preview: { environment: "preview", distribution: "internal", channel: "preview" },
      staging: { environment: "preview", distribution: "internal", channel: "staging" },
      production: { environment: "production", distribution: "store", channel: "production", autoIncrement: true }
    },
    submit: { production: { storeSubmissionBlockedBy: "BD-001" } }
  }));
  await writeV2050EvidenceFixtures(root);

  const checks = await expoGate.collectExpoChecks(root, ["customer-app"], { spec: "V2-050" });
  assert.equal(checks.find((check) => check.code === "EVIDENCE-V2-050-SECRET-EXPOSURE")?.status, "pass");
  assert.equal(checks.find((check) => check.code === "EVIDENCE-V2-050-LOGIN-COMPLETION-HOOK")?.status, "pass");
});

test("fails V2-050 Expo validation when rollout fixture omits rollback update group evidence", async () => {
  const root = join(tmpdir(), "zapna-expo-v2-050-evidence-fail-test");
  const appRoot = join(root, "apps/customer-app");
  await mkdir(join(appRoot, "app"), { recursive: true });
  await mkdir(join(appRoot, "src"), { recursive: true });
  await writeFile(join(appRoot, "package.json"), JSON.stringify({
    name: "@zapna/customer-app",
    zapna: { baseline: { expoSdk: "54", react: "19.1.0", reactNative: "0.81", newArchitecture: true } },
    scripts: { "eas:validate": "node ../../scripts/repo/expo-gate.ts eas customer-app --spec V2-050 --report json" }
  }));
  await writeFile(join(appRoot, "app.config.ts"), `export default {
    expo: {
      newArchEnabled: true,
      version: "1.2.3",
      runtimeVersion: { policy: "appVersion" },
      extra: { zapna: { environmentChannels: { development: "development", preview: "preview", staging: "staging", production: "production" } } }
    }
  };\n`);
  await writeFile(join(appRoot, "tsconfig.json"), "{}\n");
  await writeFile(join(appRoot, "app/index.tsx"), "export default function App() { return null; }\n");
  await writeFile(join(appRoot, "src/app-metadata.ts"), "export const appMetadata = { apiClientVersion: '1.0.0' };\n");
  await writeFile(join(appRoot, "eas.json"), JSON.stringify({
    cli: { version: ">= 13.0.0", appVersionSource: "remote" },
    build: {
      development: { environment: "development", developmentClient: true, distribution: "internal", channel: "development" },
      preview: { environment: "preview", distribution: "internal", channel: "preview" },
      staging: { environment: "preview", distribution: "internal", channel: "staging" },
      production: { environment: "production", distribution: "store", channel: "production", autoIncrement: true }
    },
    submit: { production: { storeSubmissionBlockedBy: "BD-001" } }
  }));
  await writeV2050EvidenceFixtures(root, { omitRevertUpdateGroup: true });

  const checks = await expoGate.collectExpoChecks(root, ["customer-app"], { spec: "V2-050" });
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-EAS-ROLLOUT-EVIDENCE" && check.status === "fail"), true);
});

test("fails V2-050 Expo validation when dry-run rollout fixture claims live production proof", async () => {
  const root = join(tmpdir(), "zapna-expo-v2-050-live-proof-fail-test");
  const appRoot = join(root, "apps/customer-app");
  await mkdir(join(appRoot, "app"), { recursive: true });
  await mkdir(join(appRoot, "src"), { recursive: true });
  await writeFile(join(appRoot, "package.json"), JSON.stringify({
    name: "@zapna/customer-app",
    zapna: { baseline: { expoSdk: "54", react: "19.1.0", reactNative: "0.81", newArchitecture: true } },
    scripts: { "eas:validate": "node ../../scripts/repo/expo-gate.ts eas customer-app --spec V2-050 --report json" }
  }));
  await writeFile(join(appRoot, "app.config.ts"), `export default {
    expo: {
      newArchEnabled: true,
      version: "1.2.3",
      runtimeVersion: { policy: "appVersion" },
      extra: { zapna: { environmentChannels: { development: "development", preview: "preview", staging: "staging", production: "production" } } }
    }
  };\n`);
  await writeFile(join(appRoot, "tsconfig.json"), "{}\n");
  await writeFile(join(appRoot, "app/index.tsx"), "export default function App() { return null; }\n");
  await writeFile(join(appRoot, "src/app-metadata.ts"), "export const appMetadata = { apiClientVersion: '1.0.0' };\n");
  await writeFile(join(appRoot, "eas.json"), JSON.stringify({
    cli: { version: ">= 13.0.0", appVersionSource: "remote" },
    build: {
      development: { environment: "development", developmentClient: true, distribution: "internal", channel: "development" },
      preview: { environment: "preview", distribution: "internal", channel: "preview" },
      staging: { environment: "preview", distribution: "internal", channel: "staging" },
      production: { environment: "production", distribution: "store", channel: "production", autoIncrement: true }
    },
    submit: { production: { storeSubmissionBlockedBy: "BD-001" } }
  }));
  await writeV2050EvidenceFixtures(root);
  const fixturePath = join(root, "docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json");
  const fixture = JSON.parse(await readFile(fixturePath, "utf8"));
  fixture.covered_surfaces[0].production_rollout_evidence_id = "live_eas_production_customer_android_proof";
  await writeFile(fixturePath, JSON.stringify(fixture));

  const checks = await expoGate.collectExpoChecks(root, ["customer-app"], { spec: "V2-050" });
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-EAS-SURFACE-COVERAGE" && check.status === "fail"), true);
});

test("fails V2-050 Expo validation for prefixed production channel and public secrets", async () => {
  const root = join(tmpdir(), "zapna-expo-v2-050-fail-test");
  const appRoot = join(root, "apps/customer-app");
  await mkdir(join(appRoot, "app"), { recursive: true });
  await mkdir(join(appRoot, "src"), { recursive: true });
  await writeFile(join(appRoot, "package.json"), JSON.stringify({
    name: "@zapna/customer-app",
    zapna: { baseline: { expoSdk: "54", react: "19.1.0", reactNative: "0.81", newArchitecture: true } },
    scripts: { "eas:validate": "node ../../scripts/repo/expo-gate.ts eas customer-app" }
  }));
  await writeFile(join(appRoot, "app.config.ts"), `export default {
    expo: {
      newArchEnabled: true,
      runtimeVersion: { policy: "sdkVersion" },
      extra: { zapna: { EAS_TOKEN: "leaked", environmentChannels: { production: "customer-production" } } }
    }
  };\n`);
  await writeFile(join(appRoot, "tsconfig.json"), "{}\n");
  await writeFile(join(appRoot, "app/index.tsx"), "export default function App() { return null; }\n");
  await writeFile(join(appRoot, "src/app-metadata.ts"), "export const appMetadata = {};\n");
  await writeFile(join(appRoot, "eas.json"), JSON.stringify({
    cli: { version: ">= 13.0.0" },
    build: {
      development: { channel: "customer-development" },
      preview: { channel: "customer-preview" },
      production: { channel: "customer-production" }
    },
    submit: { production: { storeSubmissionBlockedBy: "BD-001" } }
  }));

  const checks = await expoGate.collectExpoChecks(root, ["customer-app"], { spec: "V2-050" });
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-EAS-PROFILE" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-EAS-REMOTE-VERSION" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-RUNTIME-POLICY" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "EVIDENCE-V2-050-SECRET-EXPOSURE" && check.status === "fail"), true);
});

async function writeV2050EvidenceFixtures(root, options = {}) {
  const evidenceRoot = join(root, "docs/release/production-readiness/v2-050/evidence");
  await mkdir(evidenceRoot, { recursive: true });
  const baseEvidence = {
    metrics_window_start: "2026-06-29T10:00:00Z",
    metrics_window_end: "2026-06-29T10:05:00Z",
    crash_free_sessions_percent: 99.95,
    api_error_rate_percent: 0.01,
    version_policy_error_rate_percent: 0,
    update_failure_rate_percent: 0,
    support_note: "No support spike observed.",
    eas_artifact_url: "https://expo.dev/accounts/zapna/projects/customer/updates/easupd_fixture"
  };
  const decisions = [
    { decision: "publish_staging", from_state: "planned", to_state: "staging_published" },
    {
      decision: "start_production_rollout",
      from_state: "staging_published",
      to_state: "production_rollout_started",
      from_percentage: 0,
      to_percentage: 10,
      evidence: { staging_smoke_id: "smoke_fixture", staging_runtime_version: "1.2.3", production_runtime_version: "1.2.3" }
    },
    { decision: "increase_rollout", from_state: "production_rollout_started", to_state: "production_rollout_increased", from_percentage: 10, to_percentage: 25, evidence: { monitor_evidence_id: "monitor_fixture_1" } },
    { decision: "freeze_rollout", from_state: "production_rollout_increased", to_state: "frozen", from_percentage: 25, to_percentage: 25 },
    { decision: "revert_update", from_state: "production_rollout_started", to_state: "reverted", from_percentage: 10, to_percentage: 10, rollback_artifact_id: "rollback_fixture", evidence: { rollback_artifact_url: "https://expo.dev/accounts/zapna/projects/customer/updates/rollback_fixture" } },
    { decision: "republish_previous", from_state: "reverted", to_state: "production_rollout_started", from_percentage: 10, to_percentage: 10, rollback_artifact_id: "republish_fixture", evidence: { rollback_artifact_url: "https://expo.dev/accounts/zapna/projects/customer/updates/republish_fixture" } },
    { decision: "increase_rollout", from_state: "production_rollout_increased", to_state: "production_rollout_increased", from_percentage: 25, to_percentage: 100, evidence: { monitor_evidence_id: "monitor_fixture_2" } },
    { decision: "mark_production_active", from_state: "production_rollout_increased", to_state: "production_active", from_percentage: 100, to_percentage: 100, evidence: { monitor_evidence_id: "monitor_fixture_3" } },
    { decision: "rollback_binary", from_state: "production_active", to_state: "rolled_back", from_percentage: 100, to_percentage: 0, rollback_artifact_id: "binary_rollback_fixture", evidence: { rollback_artifact_url: "https://expo.dev/accounts/zapna/projects/customer/builds/binary_rollback_fixture" } }
  ].map((decision) => ({
    eas_update_group_id: "easupd_fixture",
    approved_by_actor_id: "role:release_owner",
    ...decision,
    evidence: { ...baseEvidence, ...(decision.evidence ?? {}) }
  }));
  if (options.omitRevertUpdateGroup) {
    delete decisions.find((decision) => decision.decision === "revert_update").eas_update_group_id;
  }
  await writeFile(join(evidenceRoot, "eas-rollout.fixture.json"), JSON.stringify({
    schema_version: "v2-050.eas-rollout-evidence.v1",
    privacy_classification: "internal_operational",
    rollout_id: "rollout_fixture",
    app: "customer",
    platform: "android",
    channel: "production",
    runtime_version: "1.2.3",
    evidence_class: "dry_run_fixture",
    production_enablement_status: "gated_until_live_eas_device_lab_evidence",
    covered_surfaces: ["customer", "picker", "rider"].flatMap((app) => ["android", "ios"].map((platform) => ({
      app,
      platform,
      staging_smoke_id: `smoke_fixture_${app}_${platform}`,
      production_rollout_evidence_id: `dryrun_fixture_${app}_${platform}`,
      device_lab_evidence_status: "required_before_production_enablement",
    }))),
    monitor_thresholds: {
      minimum_crash_free_sessions_percent: 99.8,
      maximum_api_error_rate_percent: 0.1,
      maximum_version_policy_error_rate_percent: 0.05,
      maximum_update_failure_rate_percent: 0.05
    },
    decisions
  }));

  const releases = [];
  let index = 1;
  for (const app of ["customer", "picker", "rider"]) {
    for (const platform of ["android", "ios"]) {
      for (const channel of ["development", "preview", "staging", "production"]) {
        releases.push({
          release_id: `00000000-0000-0000-0000-${String(index).padStart(12, "0")}`,
          app,
          platform,
          native_version: "1.2.3",
          build_number: String(100 + index),
          runtime_version: "1.2.3",
          update_channel: channel,
          api_client_version: "1.0.0",
          eas_build_id: `eas_build_${app}_${platform}_${channel}`,
          store_release_track: channel === "production" ? "production" : "internal",
          status: channel === "production" ? "production_active" : "internal_test",
          production_release_sequence: channel === "production" ? 1 : null,
          production_activated_at: channel === "production" ? "2026-06-29T10:00:00Z" : null,
          released_at: "2026-06-29T10:00:00Z",
          store_url: channel === "production" ? `https://store.example/${app}/${platform}` : null
        });
        index += 1;
      }
    }
  }
  await writeFile(join(evidenceRoot, "mobile-release.fixture.json"), JSON.stringify({
    schema_version: "v2-050.mobile-release-facts.v1",
    privacy_classification: "internal_operational",
    source_of_truth: "mobile_app_release",
    releases
  }));
}
