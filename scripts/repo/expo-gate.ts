import { access, readFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";

const DEFAULT_APPS = ["customer-app", "picker-app", "rider-app"];
const V2_050_PROFILES = {
  development: { environment: "development", channel: "development", distributions: ["internal"] },
  preview: { environment: "preview", channel: "preview", distributions: ["internal"] },
  staging: { environment: "preview", channel: "staging", distributions: ["internal", "store"] },
  production: { environment: "production", channel: "production", distributions: ["store"] },
};
const V2_050_APPS = ["customer", "picker", "rider"];
const V2_050_PLATFORMS = ["android", "ios"];
const V2_050_CHANNELS = ["development", "preview", "staging", "production"];
const V2_050_SURFACE_KEYS = V2_050_APPS.flatMap((app) => V2_050_PLATFORMS.map((platform) => `${app}/${platform}`));
const V2_050_DECISIONS = [
  "publish_staging",
  "start_production_rollout",
  "increase_rollout",
  "freeze_rollout",
  "revert_update",
  "republish_previous",
  "mark_production_active",
  "rollback_binary",
];
const V2_050_ROLLBACK_DECISIONS = new Set(["revert_update", "republish_previous", "rollback_binary"]);
const V2_050_MONITORED_DECISIONS = new Set(["increase_rollout", "mark_production_active"]);
const V2_050_DEFAULT_THRESHOLDS = {
  minimum_crash_free_sessions_percent: 99.8,
  maximum_api_error_rate_percent: 0.1,
  maximum_version_policy_error_rate_percent: 0.05,
  maximum_update_failure_rate_percent: 0.05,
};

export async function collectExpoChecks(root, apps = DEFAULT_APPS, options = {}) {
  const checks = [];
  const spec = options.spec ?? "V2-001";
  for (const app of apps) {
    const appRoot = join(root, "apps", app);
    const packageJson = await readJson(join(appRoot, "package.json"));
    const configText = await readFile(join(appRoot, "app.config.ts"), "utf8");
    const eas = await readJson(join(appRoot, "eas.json"));

    checks.push(check(packageJson.zapna?.baseline?.expoSdk === "54", "V2-001-POLICY-EXPO-SDK", `${app} records Expo SDK 54.`, `${app} must record Expo SDK 54.`, [`apps/${app}/package.json`]));
    checks.push(check(packageJson.zapna?.baseline?.reactNative === "0.81", "V2-001-POLICY-REACT-NATIVE", `${app} records React Native 0.81.`, `${app} must record React Native 0.81.`, [`apps/${app}/package.json`]));
    checks.push(check(packageJson.zapna?.baseline?.newArchitecture === true, "V2-001-POLICY-NEW-ARCHITECTURE", `${app} requires New Architecture.`, `${app} must require New Architecture.`, [`apps/${app}/package.json`]));
    checks.push(check(!configText.includes("newArchEnabled: false"), "V2-001-POLICY-NEW-ARCHITECTURE", `${app} config does not disable New Architecture.`, `${app} config must not disable New Architecture.`, [`apps/${app}/app.config.ts`]));

    for (const file of ["app.config.ts", "eas.json", "tsconfig.json", "src/app-metadata.ts"]) {
      checks.push(check(await pathExists(join(appRoot, file)), "V2-001-POLICY-EXPO-PATH", `${app}/${file} exists.`, `Create apps/${app}/${file}.`, [`apps/${app}/${file}`]));
    }
    const routeEntryPaths = ["app/index.tsx", "app/_layout.tsx"];
    const routeEntryExists = (await Promise.all(routeEntryPaths.map((file) => pathExists(join(appRoot, file))))).some(Boolean);
    checks.push(check(
      routeEntryExists,
      "V2-001-POLICY-EXPO-PATH",
      `${app} has an Expo Router entry route.`,
      `Create apps/${app}/app/index.tsx or apps/${app}/app/_layout.tsx.`,
      routeEntryPaths.map((file) => `apps/${app}/${file}`),
    ));
    for (const profile of ["development", "preview", "production"]) {
      checks.push(check(Boolean(eas.build?.[profile]), "EVIDENCE-EAS-PROFILE", `${app} has ${profile} EAS profile.`, `Add ${profile} EAS profile for ${app}.`, [`apps/${app}/eas.json`]));
    }
    checks.push(check(eas.submit?.production?.storeSubmissionBlockedBy === "BD-001", "EVIDENCE-BD-001-STORE-SUBMISSION", `${app} production store submission is blocked by BD-001.`, `${app} must keep production store submission blocked by BD-001.`, [`apps/${app}/eas.json`]));
    checks.push({
      code: "EVIDENCE-EAS-BUILD-IDS",
      status: "not_applicable",
      message: `${app} has no native-module release evidence requirement in the V2-001 scaffold fixture.`,
      owner: "Mobile",
      action: "Attach EAS development and preview build evidence before native-module release readiness.",
      paths: [`apps/${app}/eas.json`],
    });
    if (spec === "V2-050") {
      const apiClientText = await readTextIfExists(join(appRoot, "src/api-client.ts"));
      const appIndexText = await readTextIfExists(join(appRoot, "app/index.tsx"));
      const appLayoutText = await readTextIfExists(join(appRoot, "app/_layout.tsx"));
      checks.push(...collectV2050ExpoChecks(
        app,
        configText,
        eas,
        apiClientText,
        [appIndexText, appLayoutText].join("\n"),
      ));
    }
  }
  if (spec === "V2-050") {
    checks.push(...await collectV2050EvidenceChecks(root));
  }
  return checks;
}

function collectV2050ExpoChecks(app, configText, eas, apiClientText, appIndexText) {
  const checks = [];
  const surface = mobileSurfaceForApp(app);
  const pascalSurface = surface.charAt(0).toUpperCase() + surface.slice(1);
  const profileFindings = Object.entries(V2_050_PROFILES).map(([profileName, expected]) => {
    const profile = eas.build?.[profileName] ?? {};
    const distribution = profile.distribution ?? (profile.developmentClient ? "internal" : undefined);
    return {
      profile: profileName,
      expected_environment: expected.environment,
      actual_environment: profile.environment ?? null,
      expected_channel: expected.channel,
      actual_channel: profile.channel ?? null,
      expected_distribution: expected.distributions.join("|"),
      actual_distribution: distribution ?? null,
      valid: Boolean(profile)
        && profile.environment === expected.environment
        && profile.channel === expected.channel
        && expected.distributions.includes(distribution),
    };
  });
  checks.push(check(
    profileFindings.every((finding) => finding.valid),
    "EVIDENCE-V2-050-EAS-PROFILE",
    `${app} EAS profiles use V2-050 environments, channels, and distributions.`,
    `${app} must define development/preview/staging/production EAS profiles with exact V2-050 environments and channels.`,
    [`apps/${app}/eas.json`],
    profileFindings,
  ));

  checks.push(check(
    eas.cli?.appVersionSource === "remote" && eas.build?.production?.autoIncrement === true,
    "EVIDENCE-V2-050-EAS-REMOTE-VERSION",
    `${app} production build uses remote app version source and auto-increment.`,
    `${app} must set cli.appVersionSource = "remote" and build.production.autoIncrement = true.`,
    [`apps/${app}/eas.json`],
    [{ app, app_version_source: eas.cli?.appVersionSource ?? null, production_auto_increment: eas.build?.production?.autoIncrement ?? null }],
  ));

  const runtimePolicy = runtimePolicyFromConfig(configText);
  checks.push(check(
    runtimePolicy === "appVersion",
    "EVIDENCE-V2-050-RUNTIME-POLICY",
    `${app} runtimeVersion uses appVersion policy.`,
    `${app} runtimeVersion must use { policy: "appVersion" } unless approval evidence is attached.`,
    [`apps/${app}/app.config.ts`],
    [{ app, runtime_policy: runtimePolicy ?? "unknown" }],
  ));

  const exactChannels = ["development", "preview", "staging", "production"].every((channel) => configText.includes(`${channel}: "${channel}"`));
  checks.push(check(
    exactChannels,
    "EVIDENCE-V2-050-CHANNEL-PINNING",
    `${app} app config pins public channel names without production channel switching.`,
    `${app} app config must expose only the approved development/preview/staging/production channel names.`,
    [`apps/${app}/app.config.ts`],
    [{ app, expected_channels: ["development", "preview", "staging", "production"] }],
  ));

  const secretFindings = collectSecretFindings(configText);
  checks.push(check(
    secretFindings.length === 0,
    "EVIDENCE-V2-050-SECRET-EXPOSURE",
    `${app} app config exposes no private EAS secrets or private environment values.`,
    `${app} app config must not expose EAS secrets or private environment values in public Expo config.`,
    [`apps/${app}/app.config.ts`],
    secretFindings,
  ));
  checks.push(check(
    apiClientText.includes(`Linking.addEventListener("url", async event =>`)
      && apiClientText.includes(`await handle${pascalSurface}ProtectedDeepLink(event.url, runtime)`)
      && !apiClientText.includes("void runtime.beforeProtectedDeepLink"),
    "EVIDENCE-V2-050-PROTECTED-DEEP-LINK-AWAITED",
    `${app} awaits the version-policy guard before protected deep-link processing.`,
    `${app} must await the version-policy guard before protected deep-link processing.`,
    [`apps/${app}/src/api-client.ts`],
    [{ app, expected_handler: `handle${pascalSurface}ProtectedDeepLink` }],
  ));
  checks.push(check(
    apiClientText.includes(`parsed.hostname === "support"`)
      && apiClientText.includes(`parsed.pathname === "/blocked-client"`)
      && apiClientText.includes(`parsed.pathname === "/support/blocked-client"`),
    "EVIDENCE-V2-050-SUPPORT-DEEP-LINK-ALLOWLIST",
    `${app} excludes blocked-client support deep links from protected deep-link gating.`,
    `${app} must treat zapna-${surface}://support/blocked-client and path-style support links as support routes, not protected routes.`,
    [`apps/${app}/src/api-client.ts`],
    [{ app, support_route: `zapna-${surface}://support/blocked-client` }],
  ));
  checks.push(check(
    apiClientText.includes("__ZAPNA_AUTH_LIFECYCLE__")
      && apiClientText.includes(`register${pascalSurface}LoginCompletionPolicyCheck`)
      && apiClientText.includes(`trigger${pascalSurface}LoginComplete`)
      && appIndexText.includes(`register${pascalSurface}LoginCompletionPolicyCheck()`),
    "EVIDENCE-V2-050-LOGIN-COMPLETION-HOOK",
    `${app} registers a login-completion version-policy refresh hook.`,
    `${app} must register a login-completion version-policy refresh hook from the app entrypoint.`,
    [`apps/${app}/src/api-client.ts`, `apps/${app}/app/index.tsx`, `apps/${app}/app/_layout.tsx`],
    [{ app, expected_hook: `register${pascalSurface}LoginCompletionPolicyCheck` }],
  ));
  return checks;
}

function mobileSurfaceForApp(app) {
  return app.replace(/-app$/, "");
}

async function collectV2050EvidenceChecks(root) {
  return [
    ...await collectV2050EASRolloutEvidenceChecks(root),
    ...await collectV2050MobileReleaseEvidenceChecks(root),
  ];
}

async function collectV2050EASRolloutEvidenceChecks(root) {
  const fixturePath = "docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json";
  let fixture;
  try {
    fixture = await readJson(join(root, fixturePath));
  } catch (error) {
    return [check(false, "EVIDENCE-V2-050-EAS-ROLLOUT-FIXTURE", "V2-050 EAS rollout evidence fixture is readable.", `Read ${fixturePath}: ${error.message}`, [fixturePath])];
  }

  const decisions = Array.isArray(fixture.decisions) ? fixture.decisions : [];
  const present = new Set(decisions.map((decision) => decision.decision));
  const missing = V2_050_DECISIONS.filter((decision) => !present.has(decision));
  const thresholds = { ...V2_050_DEFAULT_THRESHOLDS, ...(fixture.monitor_thresholds ?? {}) };
  const invalid = decisions.flatMap((decision) => validateV2050DecisionEvidence(decision, fixture, thresholds));
  const surfaceCoverage = validateV2050SurfaceCoverage(fixture);

  return [
    check(
      fixture.evidence_class === "dry_run_fixture"
        && fixture.production_enablement_status === "gated_until_live_eas_device_lab_evidence",
      "EVIDENCE-V2-050-EAS-DRY-RUN-SCOPE",
      "V2-050 EAS rollout fixture is explicitly dry-run evidence and production enablement remains gated.",
      "V2-050 EAS rollout evidence must not be presented as live production proof without device-lab and live EAS evidence.",
      [fixturePath],
      [{ evidence_class: fixture.evidence_class ?? null, production_enablement_status: fixture.production_enablement_status ?? null }],
    ),
    check(
      surfaceCoverage.missing.length === 0 && surfaceCoverage.invalid.length === 0,
      "EVIDENCE-V2-050-EAS-SURFACE-COVERAGE",
      "V2-050 EAS rollout fixture covers customer, picker, and rider on Android and iOS.",
      "V2-050 EAS rollout fixture must cover customer, picker, and rider on Android and iOS.",
      [fixturePath],
      [...surfaceCoverage.missing.map((surface) => ({ missing_surface: surface })), ...surfaceCoverage.invalid],
    ),
    check(
      missing.length === 0,
      "EVIDENCE-V2-050-EAS-ROLLOUT-DECISIONS",
      "V2-050 EAS rollout fixture covers every rollout decision kind.",
      "Attach fixture evidence for every V2-050 EAS rollout decision kind.",
      [fixturePath],
      missing.map((decision) => ({ missing_decision: decision })),
    ),
    check(
      invalid.length === 0,
      "EVIDENCE-V2-050-EAS-ROLLOUT-EVIDENCE",
      "V2-050 EAS rollout fixture has required artifact, approval, monitor, and rollback evidence.",
      "Fix V2-050 EAS rollout evidence fixture fields.",
      [fixturePath],
      invalid,
    ),
  ];
}

function validateV2050SurfaceCoverage(fixture) {
  const rows = Array.isArray(fixture.covered_surfaces) ? fixture.covered_surfaces : [];
  const seen = new Set();
  const invalid = [];
  for (const row of rows) {
    const key = `${row.app}/${row.platform}`;
    seen.add(key);
    for (const field of ["app", "platform", "staging_smoke_id", "production_rollout_evidence_id", "device_lab_evidence_status"]) {
      if (row[field] === undefined || row[field] === null || row[field] === "") {
        invalid.push({ surface_key: key, missing: field });
      }
    }
    if (row.device_lab_evidence_status !== "required_before_production_enablement") {
      invalid.push({ surface_key: key, expected_device_lab_status: "required_before_production_enablement", actual: row.device_lab_evidence_status ?? null });
    }
    if (!isDryRunEvidenceID(row.production_rollout_evidence_id)) {
      invalid.push({
        surface_key: key,
        expected_dry_run_production_rollout_evidence_id: "dryrun_*",
        actual: row.production_rollout_evidence_id ?? null,
      });
    }
  }
  return {
    missing: V2_050_SURFACE_KEYS.filter((surface) => !seen.has(surface)),
    invalid,
  };
}

function isDryRunEvidenceID(value) {
  const text = String(value ?? "").toLowerCase();
  return text.startsWith("dryrun_") || text.startsWith("dry-run-") || text.includes("_dryrun_") || text.includes("_dry-run_");
}

function validateV2050DecisionEvidence(decision, fixture, thresholds) {
  const findings = [];
  const evidence = decision.evidence ?? {};
  if (!decision.decision) findings.push({ decision: null, missing: "decision" });
  if (!decision.approved_by_actor_id) findings.push({ decision: decision.decision, missing: "approved_by_actor_id" });
  if (!decision.eas_update_group_id) findings.push({ decision: decision.decision, missing: "eas_update_group_id" });
  if (!evidence.eas_artifact_url) findings.push({ decision: decision.decision, missing: "evidence.eas_artifact_url" });
  if (!evidence.support_note) findings.push({ decision: decision.decision, missing: "evidence.support_note" });
  if (!evidence.metrics_window_start || !evidence.metrics_window_end) {
    findings.push({ decision: decision.decision, missing: "metrics_window" });
  }
  if (decision.decision === "start_production_rollout") {
    if (!evidence.staging_smoke_id) findings.push({ decision: decision.decision, missing: "evidence.staging_smoke_id" });
    if (evidence.staging_runtime_version !== fixture.runtime_version || evidence.production_runtime_version !== fixture.runtime_version) {
      findings.push({
        decision: decision.decision,
        expected_runtime_version: fixture.runtime_version,
        staging_runtime_version: evidence.staging_runtime_version ?? null,
        production_runtime_version: evidence.production_runtime_version ?? null,
      });
    }
  }
  if (V2_050_MONITORED_DECISIONS.has(decision.decision)) {
    if (!evidence.monitor_evidence_id) findings.push({ decision: decision.decision, missing: "evidence.monitor_evidence_id" });
    if (!v2050MetricsPass(evidence, thresholds)) {
      findings.push({ decision: decision.decision, failing_monitor_thresholds: true });
    }
  }
  if (V2_050_ROLLBACK_DECISIONS.has(decision.decision)) {
    if (!decision.rollback_artifact_id) findings.push({ decision: decision.decision, missing: "rollback_artifact_id" });
    if (!evidence.rollback_artifact_url) findings.push({ decision: decision.decision, missing: "evidence.rollback_artifact_url" });
  }
  return findings;
}

function v2050MetricsPass(evidence, thresholds) {
  return Number(evidence.crash_free_sessions_percent) >= thresholds.minimum_crash_free_sessions_percent
    && Number(evidence.api_error_rate_percent) <= thresholds.maximum_api_error_rate_percent
    && Number(evidence.version_policy_error_rate_percent) <= thresholds.maximum_version_policy_error_rate_percent
    && Number(evidence.update_failure_rate_percent) <= thresholds.maximum_update_failure_rate_percent;
}

async function collectV2050MobileReleaseEvidenceChecks(root) {
  const fixturePath = "docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json";
  let fixture;
  try {
    fixture = await readJson(join(root, fixturePath));
  } catch (error) {
    return [check(false, "EVIDENCE-V2-050-MOBILE-RELEASE-FIXTURE", "V2-050 mobile release fixture is readable.", `Read ${fixturePath}: ${error.message}`, [fixturePath])];
  }

  const rows = Array.isArray(fixture.releases) ? fixture.releases : [];
  const expectedKeys = new Set();
  for (const app of V2_050_APPS) {
    for (const platform of V2_050_PLATFORMS) {
      for (const channel of V2_050_CHANNELS) {
        expectedKeys.add(`${app}/${platform}/${channel}`);
      }
    }
  }
  const seenKeys = new Set();
  const invalid = [];
  for (const row of rows) {
    const key = `${row.app}/${row.platform}/${row.update_channel}`;
    if (seenKeys.has(key)) invalid.push({ duplicate_release_key: key });
    seenKeys.add(key);
    for (const field of ["release_id", "app", "platform", "native_version", "build_number", "runtime_version", "update_channel", "api_client_version", "eas_build_id", "store_release_track", "status"]) {
      if (row[field] === undefined || row[field] === null || row[field] === "") invalid.push({ release_key: key, missing: field });
    }
    if (row.update_channel === "production") {
      for (const field of ["production_release_sequence", "production_activated_at", "released_at", "store_url"]) {
        if (row[field] === undefined || row[field] === null || row[field] === "") invalid.push({ release_key: key, missing: field });
      }
      if (row.status !== "production_active") invalid.push({ release_key: key, expected_status: "production_active", actual_status: row.status ?? null });
    }
  }
  const missing = [...expectedKeys].filter((key) => !seenKeys.has(key));
  return [check(
    rows.length === 24 && missing.length === 0 && invalid.length === 0,
    "EVIDENCE-V2-050-MOBILE-RELEASE-ROWS",
    "V2-050 mobile release fixture has one mobile_app_release row per app/platform/update channel.",
    "Fix V2-050 mobile release fixture row coverage and required release fields.",
    [fixturePath],
    [...missing.map((key) => ({ missing_release_key: key })), ...invalid],
  )];
}

function runtimePolicyFromConfig(configText) {
  const match = configText.match(/runtimeVersion\s*:\s*\{\s*policy\s*:\s*["']([^"']+)["']/);
  return match?.[1] ?? null;
}

function collectSecretFindings(configText) {
  const findings = [];
  for (const token of ["EAS_TOKEN", "EXPO_TOKEN"]) {
    if (new RegExp(`\\b${token}\\b`, "u").test(configText)) {
      findings.push({ identifier: token });
    }
  }
  const permittedPublicBuildIdentifiers = new Set([
    // Android Maps keys are embedded in the application manifest by design.
    // They must be Android application/API restricted at the provider rather
    // than treated as server credentials by this source-only gate.
    "GOOGLE_MAPS_ANDROID_API_KEY",
  ]);
  const secretIdentifierPattern = /\b[A-Z0-9_]*(?:SECRET|PASSWORD|PRIVATE_KEY|ACCESS_TOKEN|API_KEY)[A-Z0-9_]*\b/gu;
  for (const identifier of configText.match(secretIdentifierPattern) ?? []) {
    if (!permittedPublicBuildIdentifiers.has(identifier)
      && !findings.some((finding) => finding.identifier === identifier)) {
      findings.push({ identifier });
    }
  }
  return findings;
}

function check(condition, code, passMessage, failAction, paths, findings = []) {
  return {
    code,
    status: condition ? "pass" : "fail",
    message: condition ? passMessage : failAction,
    owner: "Mobile",
    action: condition ? "No action required." : failAction,
    paths,
    findings,
  };
}

async function pathExists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

async function readJson(path) {
  return JSON.parse(await readFile(path, "utf8"));
}

async function readTextIfExists(path) {
  try {
    return await readFile(path, "utf8");
  } catch {
    return "";
  }
}

async function main() {
  const mode = process.argv.find((arg) => ["gate", "doctor", "eas"].includes(arg)) ?? "gate";
  const requestedApp = process.argv.find((arg) => DEFAULT_APPS.includes(arg));
  const spec = requestedSpec();
  const root = await findRepoRoot(process.cwd());
  const checks = await collectExpoChecks(root, requestedApp ? [requestedApp] : DEFAULT_APPS, { spec });
  const artifacts = spec === "V2-050"
    ? [
        { path: "docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json", privacy_classification: "internal_operational" },
        { path: "docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json", privacy_classification: "internal_operational" },
      ]
    : [];
  const output = formatGateOutput(mode === "gate" ? "repo:expo" : `expo:${mode}`, checks, { owner: "Mobile", artifacts });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

function requestedSpec() {
  const index = process.argv.indexOf("--spec");
  if (index >= 0 && process.argv[index + 1]) return process.argv[index + 1];
  return process.env.ZAPNA_SPEC ?? "V2-001";
}

async function findRepoRoot(start) {
  let current = start;
  while (true) {
    if (await pathExists(join(current, "pnpm-workspace.yaml"))) return current;
    const parent = dirname(current);
    if (parent === current) return start;
    current = parent;
  }
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const output = formatGateOutput("repo:expo", [
      { code: "EVIDENCE-EXPO-GATE-ERROR", status: "fail", message: error.message, owner: "Mobile", action: "Fix Expo gate execution.", paths: ["scripts/repo/expo-gate.ts"] },
    ]);
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
