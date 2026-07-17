import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdir, mkdtemp, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const smokeScript = join(repoRoot, "scripts/launch/smoke.ts");

test("V2-029 smoke rejects unknown modes instead of generic success", async () => {
  const root = await fixtureRoot("zapna-v2029-unknown-mode-");
  const result = runSmoke(root, ["--spec", "V2-029", "--mode", "dashboard", "--env", "staging"]);
  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.spec_id, "V2-029");
  assert.equal(output.result, "failed");
  assert.equal(output.checks.find((check) => check.code === "V2-029-SMOKE-MODE")?.status, "fail");
});

test("V2-029 smoke validates every retained staging scenario for all six modes", async () => {
  for (const mode of [
    "upload-provider-contract",
    "upload-scanner-outage",
    "upload-rollback",
    "upload-kms-outage",
    "upload-backup-restore",
    "upload-host-recovery",
  ]) {
    const root = await fixtureRoot(`zapna-v2029-${mode}-`);
    await writeV2029SmokeFixture(root, mode);
    const result = runSmoke(root, [
      "--spec", "V2-029", "--window", "v2-029-staging-candidate-001", "--env", "staging",
      "--mode", mode, "--actor-role", "role:sre_oncall", "--request-id", `req_${mode}`,
    ]);
    assert.equal(result.status, 0, `${mode}: ${result.stderr}\n${result.stdout}`);
    const output = JSON.parse(result.stdout);
    assert.equal(output.result, "passed");
    assert.deepEqual(new Set(output.checks.map((check) => check.status)), new Set(["pass"]));
  }
});

test("V2-029 smoke rejects synthetic provenance and raw scanner or storage material", async () => {
  const root = await fixtureRoot("zapna-v2029-unsafe-");
  const fixture = await writeV2029SmokeFixture(root, "upload-scanner-outage");
  fixture.synthetic = true;
  fixture.scenarios[0].scanner_reply = "ClamAV 1.4.3/27650 Eicar-Test-Signature FOUND";
  const fixturePath = join(root, "docs/release/production-readiness/v2-029/evidence/upload-scanner-outage.fixture.json");
  await writeFile(fixturePath, `${JSON.stringify(fixture, null, 2)}\n`);
  const result = runSmoke(root, [
    "--spec", "V2-029", "--window", fixture.window, "--env", fixture.environment,
    "--mode", fixture.mode, "--actor-role", fixture.actor_role,
  ]);
  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.checks.find((check) => check.code === "V2-029-SMOKE-STAGING-PROVENANCE")?.status, "fail");
  assert.equal(output.checks.find((check) => check.code === "V2-029-SMOKE-PRIVACY")?.status, "fail");
});

test("V2-029 rollback docs fence readiness while preserving existing safe reads", async () => {
  const incident = await readFile(join(repoRoot, "ops/runbooks/v2-029-upload-incident.md"), "utf8");
  const rollback = await readFile(join(repoRoot, "docs/release/production-readiness/v2-029/rollback-drill.md"), "utf8");
  const docs = `${incident}\n${rollback}`;

  assert.doesNotMatch(docs, /already-finalized, clean uploads may continue through recovery and become ready/i);
  assert.match(incident, /processing-to-ready transitions/i);
  assert.match(rollback, /processing cannot newly transition an upload to ready/i);
  assert.match(docs, /existing ready stock-sheet metadata(?: and|\/)readiness remains readable unless/i);
  assert.match(docs, /unsafe or uncertain work remains non-ready/i);
  assert.match(docs, /published catalog, checkout, and orders remain unchanged/i);
});

test("V2-026 rate-limit capacity smoke reports missing staging fixture", async () => {
  const root = await fixtureRoot("zapna-v2026-rate-limit-missing-");

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-rate-limit-capacity",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_rate_limit_capacity_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.schema_version, "production-smoke-result.v1");
  assert.equal(output.spec_id, "V2-026");
  assert.equal(output.mode, "auth-rate-limit-capacity");
  assert.equal(output.result, "failed");
  assert.equal(output.artifact_path, "docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json");
  assert.equal(output.checks.find((check) => check.code === "V2-026-RATE-LIMIT-CAPACITY-FIXTURE")?.status, "fail");

  const artifact = JSON.parse(await readFile(join(root, output.artifact_path), "utf8"));
  assert.equal(artifact.result, "failed");
});

test("V2-026 rate-limit capacity smoke validates exact drill thresholds", async () => {
  const root = await fixtureRoot("zapna-v2026-rate-limit-valid-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeFile(join(evidenceDir, "rate-limit-capacity.fixture.json"), `${JSON.stringify(validRateLimitCapacityFixture(), null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-rate-limit-capacity",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_rate_limit_capacity_001",
  ]);

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "passed");
  assert.deepEqual(new Set(output.checks.map((check) => check.status)), new Set(["pass"]));
  assert.equal(output.checks.find((check) => check.code === "V2-026-RATE-LIMIT-CAPACITY-OTP")?.message, "OTP send capacity drill passed at 500/min for 15 minutes.");
  assert.equal(output.checks.find((check) => check.code === "V2-026-RATE-LIMIT-CAPACITY-CHALLENGE")?.message, "Step-up challenge capacity drill passed at 100/min for 15 minutes.");
  assert.equal(output.checks.find((check) => check.code === "V2-026-RATE-LIMIT-CAPACITY-ADAPTER")?.message, "Identity adapter context capacity drill passed at 200/min for 15 minutes.");

  const artifact = JSON.parse(await readFile(join(root, output.artifact_path), "utf8"));
  assert.equal(artifact.result, "passed");
});

test("V2-026 auth-e2e smoke reports missing staging fixture", async () => {
  const root = await fixtureRoot("zapna-v2026-auth-e2e-missing-");

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-e2e",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_e2e_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.schema_version, "production-smoke-result.v1");
  assert.equal(output.spec_id, "V2-026");
  assert.equal(output.mode, "auth-e2e");
  assert.equal(output.result, "failed");
  assert.equal(output.artifact_path, "docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json");
  assert.equal(output.checks.find((check) => check.code === "V2-026-AUTH-E2E-FIXTURE")?.status, "fail");

  const artifact = JSON.parse(await readFile(join(root, output.artifact_path), "utf8"));
  assert.equal(artifact.result, "failed");
});

test("V2-026 auth-e2e smoke validates every required scenario", async () => {
  const root = await fixtureRoot("zapna-v2026-auth-e2e-valid-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeFile(join(evidenceDir, "auth-e2e.fixture.json"), `${JSON.stringify(validAuthE2EFixture(), null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-e2e",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_e2e_001",
  ]);

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "passed");
  assert.deepEqual(new Set(output.checks.map((check) => check.status)), new Set(["pass"]));
  assert.equal(output.checks.find((check) => check.code === "V2-026-AUTH-E2E-SCENARIO" && check.message.includes("payment_method_target_mismatch"))?.status, "pass");

  const artifact = JSON.parse(await readFile(join(root, output.artifact_path), "utf8"));
  assert.equal(artifact.result, "passed");
});

test("V2-026 auth-e2e smoke rejects missing timing parity evidence", async () => {
  const root = await fixtureRoot("zapna-v2026-auth-e2e-missing-timing-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  const fixture = validAuthE2EFixture();
  delete fixture.scenarios.find((scenario) => scenario.scenario === "phone_timing_parity").timing_delta_ms;
  await writeFile(join(evidenceDir, "auth-e2e.fixture.json"), `${JSON.stringify(fixture, null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-e2e",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_e2e_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "failed");
  assert.equal(output.checks.find((check) => check.message.includes("phone_timing_parity"))?.status, "fail");
});

test("V2-026 provider outage smoke reports missing staging fixture", async () => {
  const root = await fixtureRoot("zapna-v2026-provider-outage-missing-");

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-provider-outage",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_provider_outage_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.schema_version, "production-smoke-result.v1");
  assert.equal(output.spec_id, "V2-026");
  assert.equal(output.mode, "auth-provider-outage");
  assert.equal(output.result, "failed");
  assert.equal(output.artifact_path, "docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json");
  assert.equal(output.checks.find((check) => check.code === "V2-026-PROVIDER-OUTAGE-FIXTURE")?.status, "fail");
});

test("V2-026 provider outage smoke validates fail-closed provider drills", async () => {
  const root = await fixtureRoot("zapna-v2026-provider-outage-valid-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeV2026SmokeEvidenceArtifacts(root);
  await writeFile(join(evidenceDir, "provider-outage.fixture.json"), `${JSON.stringify(validProviderOutageFixture(), null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-provider-outage",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_provider_outage_001",
  ]);

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "passed");
  assert.deepEqual(new Set(output.checks.map((check) => check.status)), new Set(["pass"]));

  const artifact = JSON.parse(await readFile(join(root, output.artifact_path), "utf8"));
  assert.equal(artifact.result, "passed");
});

test("V2-026 provider outage smoke rejects placeholder trace artifacts", async () => {
  const root = await fixtureRoot("zapna-v2026-provider-outage-placeholder-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeFile(join(evidenceDir, "provider-outage.fixture.json"), `${JSON.stringify(validProviderOutageFixture({ placeholderArtifacts: true }), null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-provider-outage",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_provider_outage_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "failed");
  assert.equal(output.checks.find((check) => check.code === "V2-026-PROVIDER-OUTAGE-OTP")?.status, "fail");
});

test("V2-026 provider outage smoke rejects invented provider drill metrics", async () => {
  const root = await fixtureRoot("zapna-v2026-provider-outage-query-fail-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeV2026SmokeEvidenceArtifacts(root, { invalidProviderMetricQuery: true });
  await writeFile(join(evidenceDir, "provider-outage.fixture.json"), `${JSON.stringify(validProviderOutageFixture({ invalidProviderMetricQuery: true }), null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-provider-outage",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_provider_outage_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "failed");
  assert.equal(output.checks.find((check) => check.code === "V2-026-PROVIDER-OUTAGE-OTP")?.status, "fail");
});

test("V2-026 rollback smoke reports missing staging fixture", async () => {
  const root = await fixtureRoot("zapna-v2026-rollback-missing-");

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-rollback",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_rollback_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.schema_version, "production-smoke-result.v1");
  assert.equal(output.spec_id, "V2-026");
  assert.equal(output.mode, "auth-rollback");
  assert.equal(output.result, "failed");
  assert.equal(output.artifact_path, "docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json");
  assert.equal(output.checks.find((check) => check.code === "V2-026-ROLLBACK-FIXTURE")?.status, "fail");
});

test("V2-026 rollback smoke validates disabled-action rollback drills", async () => {
  const root = await fixtureRoot("zapna-v2026-rollback-valid-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeV2026SmokeEvidenceArtifacts(root);
  await writeFile(join(evidenceDir, "rollback-drill.fixture.json"), `${JSON.stringify(validRollbackFixture(), null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-rollback",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_rollback_001",
  ]);

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "passed");
  assert.deepEqual(new Set(output.checks.map((check) => check.status)), new Set(["pass"]));

  const artifact = JSON.parse(await readFile(join(root, output.artifact_path), "utf8"));
  assert.equal(artifact.result, "passed");
});

test("V2-026 rollback smoke rejects placeholder trace artifacts", async () => {
  const root = await fixtureRoot("zapna-v2026-rollback-placeholder-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeFile(join(evidenceDir, "rollback-drill.fixture.json"), `${JSON.stringify(validRollbackFixture({ placeholderArtifacts: true }), null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-rollback",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_rollback_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "failed");
  assert.equal(output.checks.find((check) => check.code === "V2-026-ROLLBACK-ACCOUNT-DELETE")?.status, "fail");
});

test("V2-026 rollback smoke rejects drill queries not tied to action_key metrics", async () => {
  const root = await fixtureRoot("zapna-v2026-rollback-query-fail-");
  const evidenceDir = join(root, "docs/release/production-readiness/v2-026/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeV2026SmokeEvidenceArtifacts(root, { invalidRollbackMetricQuery: true });
  await writeFile(join(evidenceDir, "rollback-drill.fixture.json"), `${JSON.stringify(validRollbackFixture({ invalidRollbackMetricQuery: true }), null, 2)}\n`);

  const result = runSmoke(root, [
    "--spec", "V2-026",
    "--window", "v2-026-staging-candidate-001",
    "--env", "staging",
    "--mode", "auth-rollback",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_026_rollback_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "failed");
  assert.equal(output.checks.find((check) => check.code === "V2-026-ROLLBACK-ACCOUNT-DELETE")?.status, "fail");
});

test("V2-004 smoke rejects local-only pass fixtures without staging export proof", async () => {
  const root = await fixtureRoot("zapna-v2004-smoke-local-fixture-");
  await writeV2004SmokeFixtures(root, { localOnly: true });

  const result = runSmoke(root, [
    "--spec", "V2-004",
    "--window", "v2-004-staging-candidate-001",
    "--env", "staging",
    "--mode", "dashboard",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_004_dashboard_001",
  ]);

  assert.equal(result.status, 1, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.spec_id, "V2-004");
  assert.equal(output.result, "failed");
  assert.equal(output.checks.find((check) => check.code === "V2-004-SMOKE-STAGING-EXPORT")?.status, "fail");
});

function runSmoke(root, args) {
  return spawnSync(process.execPath, ["--experimental-strip-types", smokeScript, ...args], {
    cwd: root,
    encoding: "utf8",
  });
}

async function fixtureRoot(prefix) {
  return await mkdtemp(join(tmpdir(), prefix));
}

async function writeV2029SmokeFixture(root, mode) {
  const scenarioNames = {
    "upload-provider-contract": [
      "presigned_post_finalize", "wrong_type_rejected", "wrong_size_rejected", "wrong_checksum_rejected",
      "policy_field_injection_rejected", "adversarial_container_rejected", "aead_context_binding",
      "key_rotation_inventory", "clamd_clean_eicar", "clamd_limit_fail_closed", "metadata_stripping", "no_storage_leak",
    ],
    "upload-scanner-outage": [
      "scanner_down_fail_closed", "stale_signature", "malformed_version", "future_signature",
      "cache_boundary", "deployment_clock_jump", "worker_recovery",
    ],
    "upload-rollback": [
      "create_blocked", "finalize_blocked", "readiness_preserved", "quarantine_preserved",
      "audit_idempotency_preserved", "worker_recovery", "published_domains_untouched",
    ],
    "upload-kms-outage": [
      "kms_unavailable_fail_closed", "create_finalize_blocked", "worker_ready_transition_blocked",
      "variant_origin_denied", "kms_recovery_guarded_resume",
    ],
    "upload-backup-restore": [
      "pre_epoch_policy_denied", "active_writes_drained", "source_epoch_consistent",
      "offsite_snapshot_bound", "clean_room_empty", "postgres_openbao_restored",
      "objects_resealed", "credentials_rotated", "variant_origin_no_cache",
      "ephemeral_authority_removed",
    ],
    "upload-host-recovery": [
      "host_loss_detected", "new_host_empty", "backup_restored", "provider_authority_resealed",
      "runtime_blocked_before_validation", "guarded_resume", "old_host_authority_revoked",
    ],
  }[mode];
  const scenarios = [];
  for (const [index, scenario] of scenarioNames.entries()) {
    const artifact = `docs/release/production-readiness/v2-029/evidence/staging/${mode}-${index + 1}.json`;
    await mkdir(dirname(join(root, artifact)), { recursive: true });
    await writeFile(join(root, artifact), '{"result":"passed","scrubbed":true}\n');
    scenarios.push({ scenario, result: "passed", artifact });
  }
  const fixture = {
    schema_version: "v2-029.upload-smoke.v1",
    spec_id: "V2-029",
    mode,
    window: "v2-029-staging-candidate-001",
    environment: "staging",
    actor_role: "role:sre_oncall",
    evidence_source: "staging_execution_export",
    execution_id: `staging-${mode}-001`,
    captured_at: "2026-07-12T12:00:00.000Z",
    synthetic: false,
    scrubbed: true,
    scenarios,
  };
  const fixturePath = join(root, `docs/release/production-readiness/v2-029/evidence/${mode}.fixture.json`);
  await mkdir(dirname(fixturePath), { recursive: true });
  await writeFile(fixturePath, `${JSON.stringify(fixture, null, 2)}\n`);
  return fixture;
}

async function writeV2004SmokeFixtures(root, options = {}) {
  const evidenceDir = join(root, "docs/release/production-readiness/v2-004/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeFile(join(evidenceDir, "staging-smoke.fixture.json"), `${JSON.stringify(validV2004StagingSmoke(options), null, 2)}\n`);
  await writeFile(join(evidenceDir, "rollback-drill.fixture.json"), `${JSON.stringify(validV2004RollbackDrill(options), null, 2)}\n`);
  for (const path of [
    "infra/observability/storefront-api-health-dashboard.grafana.json",
    "infra/observability/storefront-api-tenant-isolation-dashboard.grafana.json",
    "infra/observability/storefront-api-idempotency-dashboard.grafana.json",
    "infra/observability/storefront-api-webhooks-dashboard.grafana.json",
    "infra/observability/storefront-api-audit-dashboard.grafana.json",
    "infra/observability/storefront-api-rate-limits-dashboard.grafana.json",
    "infra/observability/storefront-api-generated-client-dashboard.grafana.json",
    "infra/observability/alerts/storefront-api-base.yml",
    "ops/runbooks/storefront-api-base.md",
  ]) {
    await mkdir(dirname(join(root, path)), { recursive: true });
    await writeFile(join(root, path), path.endsWith(".json") ? "{\"panels\":[]}\n" : "fixture\n");
  }
}

function validV2004StagingSmoke(options = {}) {
  const localOnly = options.localOnly === true;
  return {
    schema_version: "v2-004.observability-smoke.v1",
    spec_id: "V2-004",
    window: "v2-004-staging-candidate-001",
    environment: "staging",
    privacy_classification: "internal_operational",
    evidence_source: localOnly ? "local_fixture_smoke" : "staging_observability_export",
    export_id: localOnly ? "fixture_v2_004_observability" : "export_v2_004_observability_001",
    source_system_id: localOnly ? "repo-fixture" : "grafana-prometheus-staging",
    captured_at: "2026-07-01T00:00:00.000Z",
    smoke_checks: ["dashboard_proof", "alert_drill", "rollback_drill"].map((name) => ({
      name,
      status: "pass",
      source: localOnly ? "repo_fixture" : "prometheus_staging",
      query_results: [stagingQueryResult(name, "sum(rate(storefront_api_http_requests_total[5m]))")],
      artifacts: ["infra/observability/storefront-api-health-dashboard.grafana.json"],
    })),
  };
}

function validV2004RollbackDrill(options = {}) {
  const localOnly = options.localOnly === true;
  return {
    schema_version: "v2-004.rollback-drill.v1",
    spec_id: "V2-004",
    window: "v2-004-staging-candidate-001",
    environment: "staging",
    privacy_classification: "internal_operational",
    evidence_source: localOnly ? "local_fixture_rollback" : "staging_rollback_drill_export",
    drill_execution_id: localOnly ? "fixture_v2_004_rollback" : "drill_v2_004_rollback_001",
    source_system_id: localOnly ? "repo-fixture" : "zapna-staging-smoke-runner",
    executed_at: "2026-07-01T00:00:00.000Z",
    operator_role: "role:sre_oncall",
    controls: [
      "api.route_registration.enabled_operation_ids",
      "api.generated_client.publication_state",
      "api.openapi.exposure_policy",
      "api.rate_limit_policy_version",
      "api.webhook_dispatch_enabled.razorpay",
    ].map((control) => ({
      control,
      status: "pass",
      drill_execution_id: localOnly ? "fixture_v2_004_rollback" : "drill_v2_004_rollback_001",
      operator_role: "role:sre_oncall",
      executed_at: "2026-07-01T00:00:00.000Z",
      artifacts: ["docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json"],
    })),
    preserved_evidence_tables: ["api_audit_log", "idempotency_record", "api_webhook_receipt", "api_rate_limit_policy"],
  };
}

async function writeV2026SmokeEvidenceArtifacts(root, options = {}) {
  const artifactDir = join(root, "docs/release/production-readiness/v2-026/evidence/artifacts");
  await mkdir(artifactDir, { recursive: true });
  for (const component of [
    "otp_provider",
    "number_intelligence",
    "twilio_whatsapp",
    "kratos",
    "audit_writer",
    "redis",
    "kms",
  ]) {
    const name = `provider-outage-${safeFixtureSegment(component)}.json`;
    const query = options.invalidProviderMetricQuery
      ? `sum(rate(auth_provider_outage_drill_total{component="${component}"}[5m]))`
      : v2026ProviderOutageMetricQuery(component);
    await writeFile(join(artifactDir, name), `${JSON.stringify({
      schema_version: "v2-026.staging-export-artifact.v1",
      export_id: `export_provider_outage_${component}`,
      source: "staging_provider_outage_drill",
      source_system_id: "grafana-prometheus-staging",
      captured_at: "2026-07-01T00:00:00.000Z",
      query_window: { start: "2026-07-01T00:00:00.000Z", end: "2026-07-01T00:05:00.000Z" },
      component,
      query_results: [stagingQueryResult(`provider_outage_${component}`, query)],
      observed_values: {
        fail_closed: true,
        no_downstream_mutation: true,
        audit_written: true,
        audit_events: 1,
        metric_written: true,
        metric_samples: 3,
        dashboard_checked: true,
        alert_rule_evaluated: true,
      },
      evidence_records: providerOutageEvidenceRecords(component),
    }, null, 2)}\n`);
  }
  for (const { action, actionKey } of v2026RollbackActions()) {
    const name = `rollback-${safeFixtureSegment(action)}.json`;
    const query = options.invalidRollbackMetricQuery
      ? `sum(rate(auth_rollback_drill_total{action="${action}"}[5m]))`
      : v2026RollbackMetricQuery(actionKey);
    await writeFile(join(artifactDir, name), `${JSON.stringify({
      schema_version: "v2-026.staging-export-artifact.v1",
      export_id: `export_rollback_${action.replaceAll(".", "_")}`,
      source: "staging_auth_rollback_drill",
      source_system_id: "grafana-prometheus-staging",
      captured_at: "2026-07-01T00:00:00.000Z",
      query_window: { start: "2026-07-01T00:00:00.000Z", end: "2026-07-01T00:05:00.000Z" },
      action,
      query_results: [stagingQueryResult(`rollback_${action.replaceAll(".", "_")}`, query)],
      observed_values: {
        no_downstream_mutation: true,
        audit_written: true,
        audit_events: 1,
        metric_written: true,
        metric_samples: 3,
        dashboard_checked: true,
        alert_rule_evaluated: true,
        support_dashboard_visible_within_minutes: 5,
        reenable_requires_same_approval_gate: true,
      },
      evidence_records: rollbackEvidenceRecords(action),
    }, null, 2)}\n`);
  }
}

function stagingQueryResult(query_id, query) {
  return {
    query_id,
    source: "prometheus_staging",
    query,
    executed_at: "2026-07-01T00:04:30.000Z",
    data_points: 3,
  };
}

function v2026ProviderOutageMetricQuery(component) {
  const queries = {
    otp_provider: 'sum(rate(auth_proof_send_total{channel="sms",outcome="provider_unavailable"}[5m]))',
    number_intelligence: 'sum(rate(auth_number_intelligence_check_total{outcome="provider_unavailable"}[5m]))',
    twilio_whatsapp: 'sum(rate(auth_proof_send_total{channel="whatsapp",outcome="provider_unavailable"}[5m]))',
    kratos: 'sum(rate(auth_identity_adapter_context_total{reason_code="kratos_unavailable"}[5m]))',
    audit_writer: "sum(increase(auth_audit_write_failure_total[5m]))",
    redis: 'max_over_time(auth_rate_limit_postgres_fallback_active[10m]) or sum(rate(auth_rate_limit_denied_total{bucket="fail_closed"}[5m]))',
    kms: 'sum(rate(auth_step_up_denied_total{reason_code="kms_unavailable"}[5m]))',
  };
  return queries[component];
}

function v2026RollbackActions() {
  return [
    { action: "auth.account_delete", actionKey: "account_delete" },
    { action: "auth.payment_method_delete", actionKey: "payment_method_remove" },
    { action: "auth.payout_config_update", actionKey: "payout_config_change" },
  ];
}

function v2026RollbackMetricQuery(actionKey) {
  return `sum(rate(auth_step_up_denied_total{action_key="${actionKey}",reason_code="registry_disabled"}[5m]))`;
}

function providerOutageEvidenceRecords(component) {
  return [
    evidenceRecord("fail_closed", true, "staging_synthetic_probe"),
    evidenceRecord("no_downstream_mutation", true, "staging_database_audit"),
    evidenceRecord("audit_written", true, "staging_audit_log"),
    evidenceRecord("audit_events", 1, "staging_audit_log", "count"),
    evidenceRecord("metric_written", true, "prometheus_staging"),
    evidenceRecord("metric_samples", 3, "prometheus_staging", "count"),
    evidenceRecord("dashboard_checked", true, "grafana_staging"),
    evidenceRecord("alert_rule_evaluated", true, "alertmanager_staging"),
  ].map((record) => ({ ...record, component }));
}

function rollbackEvidenceRecords(action) {
  return [
    evidenceRecord("no_downstream_mutation", true, "staging_database_audit"),
    evidenceRecord("audit_written", true, "staging_audit_log"),
    evidenceRecord("audit_events", 1, "staging_audit_log", "count"),
    evidenceRecord("metric_written", true, "prometheus_staging"),
    evidenceRecord("metric_samples", 3, "prometheus_staging", "count"),
    evidenceRecord("dashboard_checked", true, "grafana_staging"),
    evidenceRecord("alert_rule_evaluated", true, "alertmanager_staging"),
    evidenceRecord("support_dashboard_visible_within_minutes", 5, "support_dashboard_staging"),
    evidenceRecord("reenable_requires_same_approval_gate", true, "change_management_staging"),
  ].map((record) => ({ ...record, action }));
}

function evidenceRecord(assertion, value, source, valueKey = "value") {
  return {
    assertion,
    source,
    status: "pass",
    observed_at: "2026-07-01T00:04:30.000Z",
    [valueKey]: value,
  };
}

function validRateLimitCapacityFixture() {
  return {
    schema_version: "v2-026.rate-limit-capacity-drill.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    privacy_classification: "internal_operational",
    evidence_source: "staging_rate_limit_capacity_drill",
    drill_execution_id: "drill_v2_026_rate_limit_capacity_001",
    executed_at: "2026-06-29T12:00:00.000Z",
    operator_role: "role:sre_oncall",
    duration_minutes: 15,
    flow_results: [
      {
        flow: "otp_send",
        attempted_per_minute: 500,
        p95_latency_ms: 180,
        normal_slo_p95_ms: 100,
        missed_hard_limits: 0,
      },
      {
        flow: "step_up_challenge_create",
        attempted_per_minute: 100,
        p95_latency_ms: 240,
        normal_slo_p95_ms: 125,
        missed_hard_limits: 0,
      },
      {
        flow: "identity_adapter_context",
        attempted_per_minute: 200,
        p95_latency_ms: 140,
        normal_slo_p95_ms: 80,
        missed_hard_limits: 0,
      },
    ],
  };
}

function validAuthE2EFixture() {
  return {
    schema_version: "v2-026.auth-e2e-smoke.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    privacy_classification: "internal_operational",
    evidence_source: "staging_auth_e2e_smoke",
    execution_id: "auth_e2e_v2_026_001",
    executed_at: "2026-06-30T12:00:00.000Z",
    operator_role: "role:sre_oncall",
    scenarios: [
      { scenario: "customer_login", status: "pass", audit_event: "auth.otp.verified", artifacts: ["trace://auth-e2e/customer-login"] },
      { scenario: "phone_timing_parity", status: "pass", timing_delta_ms: 18, artifacts: ["trace://auth-e2e/timing-parity"] },
      { scenario: "account_deletion_fresh_proof", status: "pass", audit_event: "auth.step_up.consumed", artifacts: ["trace://auth-e2e/account-delete"] },
      { scenario: "payment_method_target_mismatch", status: "pass", expected_problem_code: "auth.step_up_target_mismatch", artifacts: ["trace://auth-e2e/payment-method-mismatch"] },
      { scenario: "payout_config_second_approver", status: "pass", audit_event: "auth.two_person.approved", artifacts: ["trace://auth-e2e/payout-second-approver"] },
      { scenario: "staff_compliance_query", status: "pass", audit_event: "auth.step_up.consumed", artifacts: ["trace://auth-e2e/staff-compliance"] },
      { scenario: "recycled_number_support_review", status: "pass", expected_problem_code: "auth.recycled_number_risk", artifacts: ["trace://auth-e2e/recycled-review"] },
      { scenario: "support_recovery_rollback", status: "pass", audit_event: "auth.support_recovery.rolled_back", artifacts: ["trace://auth-e2e/support-recovery-rollback"] },
    ],
  };
}

function validProviderOutageFixture(options = {}) {
  return {
    schema_version: "v2-026.provider-outage-drill.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    privacy_classification: "internal_operational",
    evidence_source: "staging_provider_outage_drill",
    drill_execution_id: "drill_v2_026_provider_outage_001",
    executed_at: "2026-07-01T00:00:00.000Z",
    operator_role: "role:sre_oncall",
    scenarios: [
      "otp_provider",
      "number_intelligence",
      "twilio_whatsapp",
      "kratos",
      "audit_writer",
      "redis",
      "kms",
    ].map((component) => ({
      component,
      status: "pass",
      fail_closed: true,
      no_downstream_mutation: true,
      audit_written: true,
      metric_written: true,
      problem_code: "auth.step_up_unavailable",
      staging_export_id: `export_provider_outage_${component}`,
      dashboard_checked: true,
      alert_rule_evaluated: true,
      query_results: [stagingQueryResult(
        `provider_outage_${component}`,
        options.invalidProviderMetricQuery
          ? `sum(rate(auth_provider_outage_drill_total{component="${component}"}[5m]))`
          : v2026ProviderOutageMetricQuery(component),
      )],
      artifacts: [options.placeholderArtifacts ? `trace://provider-outage/${component}` : `docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-${safeFixtureSegment(component)}.json`],
    })),
  };
}

function validRollbackFixture(options = {}) {
  return {
    schema_version: "v2-026.rollback-drill.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    privacy_classification: "internal_operational",
    evidence_source: "staging_auth_rollback_drill",
    drill_execution_id: "drill_v2_026_rollback_001",
    executed_at: "2026-07-01T00:00:00.000Z",
    operator_role: "role:sre_oncall",
    disabled_action_behavior: v2026RollbackActions().map(({ action, actionKey }) => ({
      action,
      status: "pass",
      problem_code: "auth.step_up_action_disabled",
      no_downstream_mutation: true,
      audit_written: true,
      metric_written: true,
      support_dashboard_visible_within_minutes: 5,
      reenable_requires_same_approval_gate: true,
      staging_export_id: `export_rollback_${action.replaceAll(".", "_")}`,
      dashboard_checked: true,
      alert_rule_evaluated: true,
      query_results: [stagingQueryResult(
        `rollback_${action.replaceAll(".", "_")}`,
        options.invalidRollbackMetricQuery
          ? `sum(rate(auth_step_up_denied_total{action="${action}"}[5m]))`
          : v2026RollbackMetricQuery(actionKey),
      )],
      artifacts: [options.placeholderArtifacts ? `trace://rollback/${action}` : `docs/release/production-readiness/v2-026/evidence/artifacts/rollback-${safeFixtureSegment(action)}.json`],
    })),
  };
}

function safeFixtureSegment(value) {
  return value.replaceAll(".", "-").replaceAll("_", "-");
}
