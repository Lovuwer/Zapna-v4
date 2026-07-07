import { execFile } from "node:child_process";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import process from "node:process";
import { promisify } from "node:util";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";
import { currentV2004ReviewedCheckout } from "./production-readiness-gate.ts";

const execFileAsync = promisify(execFile);

const spec = valueAfter("--spec") ?? "V2-001";

if (spec.toUpperCase() === "V2-050") {
  await runV2050ReleaseDryRun();
} else if (spec.toUpperCase() === "V2-004") {
  await runV2004ReleaseDryRun();
} else {
  await runV2001ReleaseDryRun();
}

async function runV2001ReleaseDryRun() {
  const root = process.cwd();
  const candidate = valueAfter("--candidate") ?? "fixture-v2-001";
  const env = valueAfter("--env") ?? "staging";
  const manifestPath = `docs/release/production-readiness/v2-001/evidence/release-manifest.${candidate}.json`;
  const manifest = {
    schema_version: "release-manifest.v1",
    release_candidate_id: candidate,
    spec_id: "V2-001",
    environment: env,
    commit_sha: process.env.GITHUB_SHA ?? "local-uncommitted",
    artifacts: [
      { name: "api-client-manifest", path: "packages/api-client-ts/openapi-client-manifest.json", sha256: "sha256:recorded-by-api-generate" },
    ],
    rollback_pointer: { type: "fixture", path: "docs/release/production-readiness/v2-001/evidence/rollback-pointer.fixture.json" },
    waivers: [],
    telemetry_links: ["infra/observability/repo-release-dashboard.grafana.json"],
    smoke_links: ["scripts/launch/smoke.ts"],
    created_at: new Date().toISOString(),
  };

  await mkdir(join(root, "docs/release/production-readiness/v2-001/evidence"), { recursive: true });
  await writeFile(join(root, manifestPath), `${JSON.stringify(manifest, null, 2)}\n`);
  await writeFile(join(root, "docs/release/production-readiness/v2-001/evidence/rollback-pointer.fixture.json"), `${JSON.stringify({ schema_version: "rollback-pointer.v1", previous_release_candidate_id: "fixture-previous", method: "restore-recorded-artifacts" }, null, 2)}\n`);

  const checks = [
    { code: "EVIDENCE-RELEASE-MANIFEST", status: "pass", message: "Release dry-run manifest generated without promotion.", owner: "Release", action: "No action required.", paths: [manifestPath] },
    { code: "EVIDENCE-ROLLBACK-POINTER", status: "pass", message: "Rollback pointer fixture is present.", owner: "Release", action: "No action required.", paths: ["docs/release/production-readiness/v2-001/evidence/rollback-pointer.fixture.json"] },
    { code: "PROVIDER-ARTIFACT-STORAGE", status: "fail", message: "Immutable artifact storage endpoint is pending owner provisioning.", owner: "Release/SRE", action: "Provision GHCR digest and Object Lock storage before making dry-run blocking.", paths: ["docs/release/production-readiness/v2-001/evidence"], report_only: true },
  ];
  emit(checks, [{ path: manifestPath, privacy_classification: "internal_operational" }]);
}

async function runV2004ReleaseDryRun() {
  const root = process.cwd();
  const candidate = valueAfter("--candidate") ?? "fixture-v2-004";
  const env = valueAfter("--env") ?? "staging";
  const evidenceDir = "docs/release/production-readiness/v2-004/evidence";
  const manifestPath = `${evidenceDir}/release-manifest.${candidate}.json`;
  const rollbackPointerPath = `${evidenceDir}/rollback-pointer.${candidate}.json`;
  const rollbackFixturePath = `${evidenceDir}/rollback-drill.fixture.json`;
  const dashboardSmokePath = `${evidenceDir}/smoke.req_v2_004_dashboard_001.dashboard.json`;
  const rollbackSmokePath = `${evidenceDir}/smoke.req_v2_004_rollback_001.rollback.json`;
  const rollbackDrillPath = `${evidenceDir}/rollback-drill.${candidate}.json`;
  const rollback = await readJsonIfExists(root, rollbackFixturePath);
  const reviewedCheckout = await currentV2004ReviewedCheckout(root);
  const controls = new Set((rollback?.controls ?? []).map((item) => item.control));
  const preserved = new Set(rollback?.preserved_evidence_tables ?? []);
  const requiredControls = [
    "api.route_registration.enabled_operation_ids",
    "api.generated_client.publication_state",
    "api.openapi.exposure_policy",
    "api.rate_limit_policy_version",
    "api.webhook_dispatch_enabled.razorpay",
  ];

  const checks = [
    check(Boolean(rollback), "V2-004-RELEASE-ROLLBACK-FIXTURE", "Rollback drill fixture parsed.", `${rollbackFixturePath} is missing or invalid.`, [rollbackFixturePath]),
  ];
  for (const control of requiredControls) {
    checks.push(check(controls.has(control), "V2-004-RELEASE-ROLLBACK-CONTROL", `${control} rollback control is recorded.`, `${control} rollback control is missing.`, [rollbackFixturePath]));
  }
  for (const table of ["api_audit_log", "idempotency_record", "api_webhook_receipt", "api_rate_limit_policy"]) {
    checks.push(check(preserved.has(table), "V2-004-RELEASE-EVIDENCE-PRESERVATION", `${table} preservation is recorded.`, `${table} preservation evidence is missing.`, [rollbackFixturePath]));
  }

  const manifest = {
    schema_version: "release-manifest.v1",
    release_candidate_id: candidate,
    spec_id: "V2-004",
    environment: env,
    commit_sha: reviewedCheckout.commit_sha ?? process.env.GITHUB_SHA ?? "local-uncommitted",
    reviewed_checkout: reviewedCheckout,
    created_at: new Date().toISOString(),
    production_enablement: {
      status: "gated",
      trusted_staging_smoke_required: true,
      trusted_rollback_drill_required: true,
      fixture_evidence_allowed_as_production_ready: false,
    },
    rollout_gates: {
      route_registration_allowlist: "base-only-or-approved-operation-ids",
      generated_client_publication_state: "held-until-contract-gates-pass",
      openapi_exposure_policy: "public-negative-internal-token-positive",
      rate_limit_policy_version: "v2-004-last-passing",
      webhook_dispatch_gate: "provider-scoped-dispatch-can-be-disabled",
      evidence_preservation: [...preserved],
    },
    artifacts: [
      { name: "alerts", path: "infra/observability/alerts/storefront-api-base.yml", privacy_classification: "internal_operational" },
      { name: "runbook", path: "ops/runbooks/storefront-api-base.md", privacy_classification: "internal_operational" },
      { name: "staging-smoke-dashboard", path: dashboardSmokePath, privacy_classification: "internal_operational" },
      { name: "staging-smoke-rollback", path: rollbackSmokePath, privacy_classification: "internal_operational" },
      { name: "trusted-rollback-drill", path: rollbackDrillPath, privacy_classification: "internal_operational" },
    ],
    telemetry_links: [
      "infra/observability/storefront-api-health-dashboard.grafana.json",
      "infra/observability/storefront-api-tenant-isolation-dashboard.grafana.json",
      "infra/observability/storefront-api-idempotency-dashboard.grafana.json",
      "infra/observability/storefront-api-webhooks-dashboard.grafana.json",
      "infra/observability/storefront-api-audit-dashboard.grafana.json",
      "infra/observability/storefront-api-rate-limits-dashboard.grafana.json",
      "infra/observability/storefront-api-generated-client-dashboard.grafana.json",
    ],
    smoke_links: [dashboardSmokePath, rollbackSmokePath],
    rollback_pointer: { type: "staging_candidate_control_record", path: rollbackPointerPath },
    waivers: [],
  };

  const rollbackDrill = {
    schema_version: "v2-004.rollback-drill.v1",
    spec_id: "V2-004",
    window: candidate,
    environment: env,
    result: "failed",
    evidence_source: "staging_rollback_drill_pending",
    source_system_id: "zapna-staging-rollback-runner",
    operator_role: "role:sre_oncall",
    executed_at: new Date().toISOString(),
    commit_sha: reviewedCheckout.commit_sha,
    reviewed_checkout: reviewedCheckout,
    privacy_classification: "internal_operational",
    controls: requiredControls.map((control) => ({
      control,
      status: "fail",
      drill_execution_id: "pending_trusted_staging_drill",
      operator_role: "role:sre_oncall",
      executed_at: new Date().toISOString(),
      artifacts: [],
    })),
    preserved_evidence_tables: [...preserved],
  };

  const rollbackPointer = {
    schema_version: "rollback-pointer.v1",
    spec_id: "V2-004",
    release_candidate_id: candidate,
    commit_sha: reviewedCheckout.commit_sha,
    reviewed_checkout: reviewedCheckout,
    previous_release_candidate_id: "v2-004-previous-stable",
    method: "apply-recorded-v2-004-controls-without-evidence-deletion",
    controls: requiredControls,
    preserved_evidence_tables: [...preserved],
    artifacts: [rollbackDrillPath, "ops/runbooks/storefront-api-base.md"],
  };

  await mkdir(join(root, evidenceDir), { recursive: true });
  await writeFile(join(root, manifestPath), `${JSON.stringify(manifest, null, 2)}\n`);
  await writeFile(join(root, rollbackDrillPath), `${JSON.stringify(rollbackDrill, null, 2)}\n`);
  await writeFile(join(root, rollbackPointerPath), `${JSON.stringify(rollbackPointer, null, 2)}\n`);

  checks.push(check(true, "V2-004-RELEASE-MANIFEST", "V2-004 release dry-run manifest generated.", "Generate V2-004 release dry-run manifest.", [manifestPath]));
  checks.push(check(true, "V2-004-RELEASE-ROLLBACK-POINTER", "V2-004 rollback pointer generated.", "Generate V2-004 rollback pointer.", [rollbackPointerPath]));

  emit(checks, [
    { path: manifestPath, privacy_classification: "internal_operational" },
    { path: rollbackPointerPath, privacy_classification: "internal_operational" },
  ]);
}

async function runV2050ReleaseDryRun() {
  const root = process.cwd();
  const candidate = valueAfter("--candidate") ?? "v2-050-staging-candidate-001";
  const env = valueAfter("--env") ?? "staging";
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  const manifestPath = `${evidenceDir}/release-manifest.${candidate}.json`;
  const rollbackPointerPath = `${evidenceDir}/rollback-pointer.${candidate}.json`;
  const stagingSmokePath = `${evidenceDir}/staging-smoke.${candidate}.json`;
  const rollbackSmokePath = `${evidenceDir}/rollback-drill.${candidate}.json`;
  const rollbackFixturePath = `${evidenceDir}/rollback-drill.fixture.json`;
  const mobileReleasePath = `${evidenceDir}/mobile-release.fixture.json`;
  const easRolloutPath = `${evidenceDir}/eas-rollout.fixture.json`;
  const observabilityPath = `${evidenceDir}/observability-smoke.fixture.json`;
  const sunsetGatePath = `${evidenceDir}/sunset-gate.fixture.json`;
  const adminApiPath = `${evidenceDir}/admin-api.fixture.json`;
  const auditPayloadPath = `${evidenceDir}/audit-payload.fixture.json`;
  const apiPromotionPath = `${evidenceDir}/api-ci-promotion.json`;
  const requiredControls = [
    "api.route_deprecation_rollback",
    "api.route_sunset_rollback",
    "api.mobile_policy_rollback",
    "api.force_upgrade_rollback",
    "api.eas_update_revert",
    "api.eas_update_republish",
    "api.eas_rollout_decision_rollback_evidence",
    "api.generated_client_rollback",
  ];
  const requiredEvidenceTables = [
    "api_route_version",
    "api_audit_log",
    "api_compatibility_observation",
    "eas_rollout_decision",
    "api_generated_client_artifact",
  ];
  const requiredEASSurfaces = [
    "customer/android",
    "customer/ios",
    "picker/android",
    "picker/ios",
    "rider/android",
    "rider/ios",
  ];

  const stagingSmoke = await readJsonIfExists(root, stagingSmokePath);
  const rollbackSmoke = await readJsonIfExists(root, rollbackSmokePath);
  const rollback = await readJsonIfExists(root, rollbackFixturePath);
  const mobileRelease = await readJsonIfExists(root, mobileReleasePath);
  const easRollout = await readJsonIfExists(root, easRolloutPath);
  const observability = await readJsonIfExists(root, observabilityPath);
  const sunsetGate = await readJsonIfExists(root, sunsetGatePath);
  const adminApi = await readJsonIfExists(root, adminApiPath);
  const auditPayload = await readJsonIfExists(root, auditPayloadPath);
  const apiPromotion = await readJsonIfExists(root, apiPromotionPath);
  const rollbackControls = new Set((rollback?.controls ?? []).map((item) => typeof item === "string" ? item : item.control));
  const preserved = new Set(rollback?.preserved_evidence_tables ?? []);
  const productionMobileRows = (mobileRelease?.releases ?? []).filter((release) => release.update_channel === "production" && release.status === "production_active" && release.store_url);
  const easDecisions = easRollout?.decisions ?? [];
  const easCoverage = validateV2050EASSurfaceCoverage(easRollout, requiredEASSurfaces);
  const commitSha = await releaseCommitSHA(root);

  const checks = [
    check(stagingSmoke?.spec_id === "V2-050" && stagingSmoke?.result === "passed", "V2-050-RELEASE-STAGING-SMOKE", "V2-050 staging smoke passed.", `${stagingSmokePath} is missing or did not pass.`, [stagingSmokePath]),
    check(rollbackSmoke?.spec_id === "V2-050" && rollbackSmoke?.result === "passed", "V2-050-RELEASE-ROLLBACK-SMOKE", "V2-050 rollback smoke passed.", `${rollbackSmokePath} is missing or did not pass.`, [rollbackSmokePath]),
    check(Boolean(rollback), "V2-050-RELEASE-ROLLBACK-FIXTURE", "V2-050 rollback fixture parsed.", `${rollbackFixturePath} is missing or invalid.`, [rollbackFixturePath]),
    check(productionMobileRows.length > 0, "V2-050-RELEASE-MOBILE-FIXTURE", "V2-050 mobile production release evidence parsed.", `${mobileReleasePath} is missing production release evidence.`, [mobileReleasePath]),
    check(easDecisions.length > 0 && easDecisions.some((decision) => decision.approved_by_actor_id === "role:release_owner"), "V2-050-RELEASE-EAS-FIXTURE", "V2-050 EAS rollout owner-approved decisions parsed.", `${easRolloutPath} is missing release-owner approved EAS decisions.`, [easRolloutPath]),
    check(easRollout?.evidence_class === "dry_run_fixture" && easRollout?.production_enablement_status === "gated_until_live_eas_device_lab_evidence" && easCoverage.missing.length === 0 && easCoverage.invalid.length === 0, "V2-050-RELEASE-EAS-SURFACE-COVERAGE", "V2-050 EAS dry-run fixture covers every app/platform and keeps live production proof gated.", `${easRolloutPath} must cover every app/platform and require live EAS/device-lab proof before production enablement.`, [easRolloutPath]),
    check(Boolean(observability), "V2-050-RELEASE-OBSERVABILITY-FIXTURE", "V2-050 observability fixture parsed.", `${observabilityPath} is missing or invalid.`, [observabilityPath]),
    check(Boolean(sunsetGate), "V2-050-RELEASE-SUNSET-FIXTURE", "V2-050 sunset gate fixture parsed.", `${sunsetGatePath} is missing or invalid.`, [sunsetGatePath]),
    check(Boolean(adminApi), "V2-050-RELEASE-ADMIN-FIXTURE", "V2-050 admin API fixture parsed.", `${adminApiPath} is missing or invalid.`, [adminApiPath]),
    check(Boolean(auditPayload), "V2-050-RELEASE-AUDIT-FIXTURE", "V2-050 audit payload fixture parsed.", `${auditPayloadPath} is missing or invalid.`, [auditPayloadPath]),
    check(v2050APIPromotionComplete(apiPromotion), "V2-050-RELEASE-API-CI-PROMOTION", "V2-050 API CI promotion evidence parsed and complete.", `${apiPromotionPath} is missing or incomplete.`, [apiPromotionPath]),
  ];
  for (const control of requiredControls) {
    checks.push(check(rollbackControls.has(control), "V2-050-RELEASE-ROLLBACK-CONTROL", `${control} rollback control is recorded.`, `${control} rollback control is missing.`, [rollbackFixturePath]));
  }
  for (const table of requiredEvidenceTables) {
    checks.push(check(preserved.has(table), "V2-050-RELEASE-EVIDENCE-PRESERVATION", `${table} preservation is recorded.`, `${table} preservation evidence is missing.`, [rollbackFixturePath]));
  }

  const manifest = {
    schema_version: "release-manifest.v1",
    release_candidate_id: candidate,
    spec_id: "V2-050",
    environment: env,
    commit_sha: commitSha,
    created_at: new Date().toISOString(),
    production_enablement: {
      status: "gated",
      evidence_scope: "dry_run_fixture",
      live_eas_device_lab_evidence_required: true,
      gates: [
        "independent_readiness_reviews_approved",
        "live_eas_update_and_device_lab_evidence_attached_for_all_mobile_surfaces",
        "zero_blocking_class_warnings_for_five_business_days",
        "generated_client_diff_clean",
        "old_client_fixtures_passing",
        "flaky_warning_rate_below_one_percent",
        "first_production_deprecation_non_critical_admin_or_meta_route",
      ],
    },
    owner_signoffs: [
      {
        role: "api_platform_owner",
        status: "pending_independent_artifact",
        evidence_path: `${evidenceDir}/owner-approvals.v2-050.json`,
        scope: "V2-050 dry-run warning-mode CI promotion criteria and API sunset owner evidence fixture; not live production enablement.",
      },
      {
        role: "release_owner",
        status: "pending_independent_artifact",
        evidence_path: `${evidenceDir}/owner-approvals.v2-050.json`,
        scope: "V2-050 dry-run release rollout, mobile/EAS coverage, and rollback evidence fixture; live EAS and device-lab proof remains required before production enablement.",
      },
    ],
    owner_approval_evidence: { path: `${evidenceDir}/owner-approvals.v2-050.json` },
    rollout_gates: {
      route_lifecycle: "registry-backed lifecycle with deprecation/sunset evidence",
      compatibility_privacy: "HLL privacy threshold and 14 complete UTC day sunset gate",
      mobile_long_tail: "mobile_app_release and compatibility policy evidence",
      eas_rollout: "release-owner approved decisions with freeze and rollback drills",
      production_state: "gated until post-review criteria pass",
    },
    artifacts: [
      { name: "verification-ledger", path: `${evidenceDir}/verification-commands.json`, privacy_classification: "internal_operational" },
      { name: "api-ci-promotion", path: apiPromotionPath, privacy_classification: "internal_operational" },
      { name: "staging-smoke", path: stagingSmokePath, privacy_classification: "internal_operational" },
      { name: "rollback-smoke", path: rollbackSmokePath, privacy_classification: "internal_operational" },
      { name: "mobile-release", path: mobileReleasePath, privacy_classification: "internal_operational" },
      { name: "eas-rollout", path: easRolloutPath, privacy_classification: "internal_operational" },
      { name: "observability-smoke", path: observabilityPath, privacy_classification: "internal_operational" },
      { name: "sunset-gate", path: sunsetGatePath, privacy_classification: "restricted_operational" },
      { name: "admin-api", path: adminApiPath, privacy_classification: "internal_operational" },
      { name: "audit-payload", path: auditPayloadPath, privacy_classification: "operational_audit" },
      { name: "alerts", path: "infra/observability/alerts/api-versioning-alerts.yml", privacy_classification: "internal_operational" },
      { name: "dashboard", path: "infra/observability/api-versioning-dashboard.grafana.json", privacy_classification: "internal_operational" },
      { name: "runbook", path: "ops/runbooks/api-versioning.md", privacy_classification: "internal_operational" },
    ],
    telemetry_links: [
      "infra/observability/api-versioning-dashboard.grafana.json",
      "infra/observability/alerts/api-versioning-alerts.yml",
    ],
    smoke_links: [stagingSmokePath, rollbackSmokePath],
    rollback_pointer: { type: "fixture", path: rollbackPointerPath },
    waivers: [],
  };

  const rollbackPointer = {
    schema_version: "rollback-pointer.v1",
    spec_id: "V2-050",
    release_candidate_id: candidate,
    commit_sha: commitSha,
    previous_release_candidate_id: "v2-050-previous-stable",
    method: "apply-recorded-v2-050-controls-without-evidence-deletion",
    controls: requiredControls,
    preserved_evidence_tables: requiredEvidenceTables,
    artifacts: [rollbackFixturePath, easRolloutPath, "ops/runbooks/api-versioning.md"],
    generated_client_artifacts: [
      "packages/api-client-ts/openapi-client-manifest.json",
      "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
      "packages/api-client-ts/src/generated/core.ts",
    ],
    owner_signoffs: manifest.owner_signoffs,
  };

  await mkdir(join(root, evidenceDir), { recursive: true });
  await writeFile(join(root, manifestPath), `${JSON.stringify(manifest, null, 2)}\n`);
  await writeFile(join(root, rollbackPointerPath), `${JSON.stringify(rollbackPointer, null, 2)}\n`);

  checks.push(check(true, "V2-050-RELEASE-MANIFEST", "V2-050 release dry-run manifest generated.", "Generate V2-050 release dry-run manifest.", [manifestPath]));
  checks.push(check(true, "V2-050-RELEASE-ROLLBACK-POINTER", "V2-050 rollback pointer generated.", "Generate V2-050 rollback pointer.", [rollbackPointerPath]));

  emit(checks, [
    { path: manifestPath, privacy_classification: "internal_operational" },
    { path: rollbackPointerPath, privacy_classification: "internal_operational" },
  ]);
}

function emit(checks, artifacts) {
  const output = formatGateOutput("repo:release-dry-run", checks, { owner: "Release", artifacts });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

function check(condition, code, passMessage, failMessage, paths) {
  return {
    code,
    status: condition ? "pass" : "fail",
    message: condition ? passMessage : failMessage,
    owner: "Release",
    action: condition ? "No action required." : failMessage,
    paths,
  };
}

function validateV2050EASSurfaceCoverage(easRollout, requiredSurfaces) {
  const rows = Array.isArray(easRollout?.covered_surfaces) ? easRollout.covered_surfaces : [];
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
  }
  return {
    missing: requiredSurfaces.filter((surface) => !seen.has(surface)),
    invalid,
  };
}

function v2050APIPromotionComplete(evidence) {
  return evidence?.schema_version === "api-ci-promotion.v1"
    && evidence?.spec_id === "V2-050"
    && atLeastDaysBetween(evidence.warning_mode_started_at, evidence.blocking_promoted_at, 7)
    && evidence.signoffs?.api_platform_owner?.approved === true
    && evidence.signoffs?.release_owner?.approved === true
    && Number(evidence.zero_blocking_warnings_business_days) >= 5
    && evidence.generated_client_diff_clean === true
    && evidence.old_client_fixtures_passing === true
    && Number(evidence.non_blocking_flaky_warning_rate) < 0.01
    && evidence.no_request_or_response_bodies === true;
}

function atLeastDaysBetween(start, end, days) {
  const startTime = Date.parse(start);
  const endTime = Date.parse(end);
  return Number.isFinite(startTime) && Number.isFinite(endTime) && endTime - startTime >= days * 24 * 60 * 60 * 1000;
}

async function readJsonIfExists(root, path) {
  try {
    return JSON.parse(await readFile(join(root, path), "utf8"));
  } catch {
    return undefined;
  }
}

async function releaseCommitSHA(root) {
  if (process.env.GITHUB_SHA) {
    return process.env.GITHUB_SHA;
  }
  try {
    const { stdout } = await execFileAsync("git", ["rev-parse", "HEAD"], { cwd: root });
    return stdout.trim();
  } catch {
    return "local-uncommitted";
  }
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}
