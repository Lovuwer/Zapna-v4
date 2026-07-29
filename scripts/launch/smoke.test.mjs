import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash, generateKeyPairSync, sign } from "node:crypto";
import { chmod, mkdir, mkdtemp, readFile, symlink, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { rollbackDrillRuleIDs, v2029LiveSmokeScenarioAuthority } from "../v2-029/upload-rc-artifacts.ts";
import { generateReleaseProducerSigningKeyPair } from "../v2-029/upload-release-producer-session.ts";
import { canonicalJSONString } from "../../tools/gate-runner/src/trusted-evidence.mjs";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const smokeScript = join(repoRoot, "scripts/launch/smoke.ts");
const liveSmokeSigningKey = generateReleaseProducerSigningKeyPair();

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

test("V2-029 live smoke reads external evidence and writes only the external report", async () => {
  const root = await fixtureRoot("zapna-v2029-live-root-");
  const externalParent = await fixtureRoot("zapna-v2029-live-evidence-");
  const liveFixtureRoot = join(externalParent, "fixtures");
  const reportRoot = join(externalParent, "artifacts");
  await mkdir(liveFixtureRoot, { mode: 0o700 });
  await mkdir(reportRoot, { mode: 0o700 });

  const mode = "upload-provider-contract";
  const fixture = await writeV2029ExternalSmokeFixture(reportRoot, mode);
  const fixturePath = join(liveFixtureRoot, `${mode}.fixture.json`);
  await writeFile(fixturePath, `${JSON.stringify(fixture, null, 2)}\n`, { mode: 0o600 });
  const reportPath = join(reportRoot, `smoke-${mode}.json`);
  const logicalResultPath = `docs/release/production-readiness/v2-029/evidence/${mode}.v2-029-rc-001.json`;

  const result = runSmoke(root, [
    "--spec", "V2-029", "--window", fixture.window, "--env", fixture.environment,
    "--mode", mode, "--actor-role", fixture.actor_role, "--request-id", "req_v2_029_upload_provider_contract_001",
    "--expected-fixture", fixturePath, "--expected-result", logicalResultPath,
    "--report-file", reportPath, "--forbid-repository-write",
  ]);

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.deepEqual(JSON.parse(await readFile(reportPath, "utf8")), output);
  assert.equal(output.artifact_path, logicalResultPath);
  assert.ok(output.artifacts.includes("provider-capabilities.json"));
  assert.equal(output.stack_run_proof_sha256, fixture.stack_run_proof_sha256);
  assert.deepEqual(output.source_fixture, fixture);
  await assert.rejects(readFile(join(root, logicalResultPath), "utf8"), { code: "ENOENT" });
});

test("V2-029 live smoke accepts Windows canonical path case aliases", async (t) => {
  if (process.platform !== "win32") return t.skip("Windows canonical path semantics");
  const root = await fixtureRoot("zapna-v2029-live-case-root-");
  const externalParent = await fixtureRoot("zapna-v2029-live-case-evidence-");
  const liveFixtureRoot = join(externalParent, "fixtures");
  const reportRoot = join(externalParent, "artifacts");
  await mkdir(liveFixtureRoot, { mode: 0o700 });
  await mkdir(reportRoot, { mode: 0o700 });

  const mode = "upload-scanner-outage";
  const fixture = await writeV2029ExternalSmokeFixture(reportRoot, mode);
  const fixturePath = join(liveFixtureRoot, `${mode}.fixture.json`);
  const reportPath = join(reportRoot, `smoke-${mode}.json`);
  await writeFile(fixturePath, `${JSON.stringify(fixture)}\n`, { mode: 0o600 });

  const result = runSmoke(root, v2029ExternalSmokeArgs(mode, fixturePath.toUpperCase(), reportPath));
  assert.equal(result.status, 0, `${result.stdout}\n${result.stderr}`);
  assert.equal(JSON.parse(await readFile(reportPath, "utf8")).result, "passed");
});

test("V2-029 live smoke validates the exact current-session artifact authority for all six modes", async () => {
  for (const mode of Object.keys(v2029LiveSmokeScenarioAuthority)) {
    const root = await fixtureRoot(`zapna-v2029-live-all-${mode}-root-`);
    const externalParent = await fixtureRoot(`zapna-v2029-live-all-${mode}-evidence-`);
    const liveFixtureRoot = join(externalParent, "fixtures");
    const reportRoot = join(externalParent, "artifacts");
    await mkdir(liveFixtureRoot, { mode: 0o700 });
    await mkdir(reportRoot, { mode: 0o700 });
    const fixture = await writeV2029ExternalSmokeFixture(reportRoot, mode);
    const fixturePath = join(liveFixtureRoot, `${mode}.fixture.json`);
    const reportPath = join(reportRoot, `smoke-${mode}.json`);
    await writeFile(fixturePath, `${JSON.stringify(fixture)}\n`, { mode: 0o600 });
    const result = runSmoke(root, v2029ExternalSmokeArgs(mode, fixturePath, reportPath));
    assert.equal(result.status, 0, `${mode}: ${result.stdout}\n${result.stderr}`);
    const output = JSON.parse(await readFile(reportPath, "utf8"));
    assert.equal(output.result, "passed");
    assert.deepEqual(output.source_fixture.scenarios.map((scenario) => scenario.scenario),
      Object.keys(v2029LiveSmokeScenarioAuthority[mode]));
  }
});

test("V2-029 live smoke authority never substitutes the generic integration suite for scenario evidence", () => {
  const authorities = Object.values(v2029LiveSmokeScenarioAuthority)
    .flatMap((scenarios) => Object.values(scenarios));
  assert.equal(authorities.some(({ evidence_id }) => evidence_id === "provider.integration_suite"), false);
  assert.ok(Object.values(v2029LiveSmokeScenarioAuthority["upload-scanner-outage"])
    .every(({ evidence_kind, evidence_id }) =>
      evidence_kind === "command" && evidence_id.endsWith("_pass_verified")));
  assert.ok(Object.values(v2029LiveSmokeScenarioAuthority["upload-rollback"])
    .every(({ artifact, evidence_kind, evidence_id }) =>
      artifact === "rollback-drill-report.json" &&
      evidence_kind === "check" && evidence_id.startsWith("rollback.")));
  assert.deepEqual(
    Object.keys(v2029LiveSmokeScenarioAuthority["upload-provider-contract"]).slice(-4),
    [
      "fresh_csv_create_finalize_ready_source",
      "fresh_xlsx_create_finalize_ready_source",
      "fresh_guard_isolation",
      "fresh_idempotency_scope_isolation",
    ],
  );
  assert.ok(Object.values(v2029LiveSmokeScenarioAuthority["upload-provider-contract"]).slice(-4)
    .every(({ artifact, evidence_kind, evidence_id }) =>
      artifact === "provider-capabilities.json" &&
      evidence_kind === "command" &&
      evidence_id === "provider.fresh_produce_end_to_end_pass_verified"));
  assert.deepEqual(
    Object.keys(v2029LiveSmokeScenarioAuthority["upload-rollback"]).slice(3, 7),
    [
      "fresh_create_blocked",
      "fresh_finalize_blocked",
      "fresh_processing_blocked",
      "fresh_readiness_preserved",
    ],
  );
});

test("V2-029 live smoke rejects duplicate-key external evidence before writing a report", async () => {
  const root = await fixtureRoot("zapna-v2029-live-duplicate-root-");
  const externalParent = await fixtureRoot("zapna-v2029-live-duplicate-evidence-");
  const liveFixtureRoot = join(externalParent, "fixtures");
  const reportRoot = join(externalParent, "artifacts");
  await mkdir(liveFixtureRoot, { mode: 0o700 });
  await mkdir(reportRoot, { mode: 0o700 });

  const mode = "upload-provider-contract";
  const fixture = await writeV2029ExternalSmokeFixture(reportRoot, mode);
  const fixturePath = join(liveFixtureRoot, `${mode}.fixture.json`);
  const duplicateFixture = JSON.stringify(fixture).replace(
    '"spec_id":"V2-029",',
    '"spec_id":"V2-029","spec_id":"V2-029",',
  );
  await writeFile(fixturePath, duplicateFixture, { mode: 0o600 });
  const reportPath = join(reportRoot, `smoke-${mode}.json`);

  const result = runSmoke(root, [
    "--spec", "V2-029", "--window", fixture.window, "--env", fixture.environment,
    "--mode", mode, "--actor-role", fixture.actor_role, "--request-id", "req_v2_029_upload_provider_contract_001",
    "--expected-fixture", fixturePath,
    "--expected-result", `docs/release/production-readiness/v2-029/evidence/${mode}.v2-029-rc-001.json`,
    "--report-file", reportPath, "--forbid-repository-write",
  ]);

  assert.equal(result.status, 1);
  await assert.rejects(readFile(reportPath, "utf8"), { code: "ENOENT" });
});

test("V2-029 live smoke rejects stale, cross-session, inexact, unbound, and symlink evidence", async () => {
  const cases = [
    ["stale", (fixture) => { fixture.captured_at = "2020-01-01T00:00:00.000Z"; }],
    ["cross-session", (fixture) => { fixture.stack_run_proof_sha256 = "f".repeat(64); }],
    ["missing-scenario", (fixture) => { fixture.scenarios.pop(); }],
    ["duplicate-scenario", (fixture) => { fixture.scenarios[1] = { ...fixture.scenarios[0] }; }],
    ["unknown-scenario", (fixture) => { fixture.scenarios[0].scenario = "unknown"; }],
    ["wrong-artifact", (fixture) => { fixture.scenarios[0].artifact = "rc-stack-report.json"; }],
    ["wrong-artifact-digest", (fixture) => { fixture.scenarios[0].artifact_sha256 = "e".repeat(64); }],
  ];
  for (const [name, mutate] of cases) {
    const root = await fixtureRoot(`zapna-v2029-live-${name}-root-`);
    const externalParent = await fixtureRoot(`zapna-v2029-live-${name}-evidence-`);
    const liveFixtureRoot = join(externalParent, "fixtures");
    const reportRoot = join(externalParent, "artifacts");
    await mkdir(liveFixtureRoot, { mode: 0o700 });
    await mkdir(reportRoot, { mode: 0o700 });
    const mode = "upload-provider-contract";
    const fixture = await writeV2029ExternalSmokeFixture(reportRoot, mode);
    mutate(fixture);
    const fixturePath = join(liveFixtureRoot, `${mode}.fixture.json`);
    await writeFile(fixturePath, `${JSON.stringify(fixture)}\n`, { mode: 0o600 });
    const reportPath = join(reportRoot, `smoke-${mode}.json`);
    const result = runSmoke(root, v2029ExternalSmokeArgs(mode, fixturePath, reportPath));
    assert.equal(result.status, 1, `${name}: ${result.stdout}\n${result.stderr}`);
    await assert.rejects(readFile(reportPath, "utf8"), { code: "ENOENT" });
  }

  if (process.platform !== "win32") {
    const root = await fixtureRoot("zapna-v2029-live-symlink-root-");
    const externalParent = await fixtureRoot("zapna-v2029-live-symlink-evidence-");
    const liveFixtureRoot = join(externalParent, "fixtures");
    const reportRoot = join(externalParent, "artifacts");
    await mkdir(liveFixtureRoot, { mode: 0o700 });
    await mkdir(reportRoot, { mode: 0o700 });
    const mode = "upload-provider-contract";
    const fixture = await writeV2029ExternalSmokeFixture(reportRoot, mode);
    const target = join(liveFixtureRoot, "target.json");
    const fixturePath = join(liveFixtureRoot, `${mode}.fixture.json`);
    await writeFile(target, `${JSON.stringify(fixture)}\n`, { mode: 0o600 });
    await symlink(target, fixturePath);
    const reportPath = join(reportRoot, `smoke-${mode}.json`);
    const result = runSmoke(root, v2029ExternalSmokeArgs(mode, fixturePath, reportPath));
    assert.equal(result.status, 1, result.stderr);
    await assert.rejects(readFile(reportPath, "utf8"), { code: "ENOENT" });
  }
});

test("V2-029 forbid-repository-write rejects the historical checkout-local producer path", async () => {
  const root = await fixtureRoot("zapna-v2029-forbid-root-");
  const fixture = await writeV2029SmokeFixture(root, "upload-provider-contract");
  const logicalResultPath = "docs/release/production-readiness/v2-029/evidence/upload-provider-contract.v2-029-rc-001.json";

  const result = runSmoke(root, [
    "--spec", "V2-029", "--window", fixture.window, "--env", fixture.environment,
    "--mode", fixture.mode, "--actor-role", fixture.actor_role,
    "--expected-fixture", join(root, "docs/release/production-readiness/v2-029/evidence/upload-provider-contract.fixture.json"),
    "--expected-result", logicalResultPath,
    "--report-file", join(root, logicalResultPath),
    "--forbid-repository-write",
  ]);

  assert.equal(result.status, 1);
  await assert.rejects(readFile(join(root, logicalResultPath), "utf8"), { code: "ENOENT" });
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

test("V2-033 parser rollback smoke rejects absent authority and self-authored repository evidence", async () => {
  const root = await fixtureRoot("zapna-v2033-smoke-blocked-");
  const args = [
    "--spec", "V2-033",
    "--window", "v2-033-staging-candidate-001",
    "--env", "staging",
    "--mode", "parser-rollback",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_033_rollback_001",
  ];

  const missing = runSmoke(root, args);
  assert.equal(missing.status, 1, missing.stderr);
  assert.equal(JSON.parse(missing.stdout).checks.find((check) => check.code === "V2-033-ROLLBACK-TRUSTED-STAGING")?.status, "fail");

  await writeV2033RollbackEvidence(root);
  const selfAuthored = runSmoke(root, args);
  assert.equal(selfAuthored.status, 1, selfAuthored.stderr);
  assert.equal(JSON.parse(selfAuthored.stdout).checks.find((check) => check.code === "V2-033-ROLLBACK-TRUSTED-STAGING")?.status, "fail");
});

test("V2-033 import_kind parser rollback smoke accepts only complete trusted staging proof", async () => {
  const root = await fixtureRoot("zapna-v2033-smoke-trusted-");
  const authority = await writeV2033SignedEvidenceAuthority(root);

  const result = runSmoke(root, [
    "--spec", "V2-033",
    "--window", "v2-033-staging-candidate-001",
    "--env", "staging",
    "--mode", "parser-rollback",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_033_rollback_001",
  ], authority.env);

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.result, "passed");
  assert.equal(output.source_system_id, "zapna-staging-smoke-runner");
  assert.equal(output.drill_execution_id, "drill_v2_033_parser_rollback_001");
  assert.equal(output.checks.filter((check) => check.status === "fail").length, 0);
});

test("V2-033 parser rollback smoke rejects unknown fields, PII, wrong keys, and digests", async () => {
  const args = [
    "--spec", "V2-033", "--window", "v2-033-staging-candidate-001", "--env", "staging",
    "--mode", "parser-rollback", "--actor-role", "role:sre_oncall", "--request-id", "req_v2_033_rollback_001",
  ];
  for (const options of [
    { manifestExtra: { email: "operator@example.com" } },
    { rollbackExtra: { operator_email: "operator@example.com" } },
    { rollbackExtra: { import_kinds: ["stock_sheet"] } },
    { rollbackExtra: { artifact_sha256: `sha256:${"0".repeat(64)}` } },
    { rollbackExtra: { protected_execution_subject: "customer@example.com" } },
    { wrongTrustRoot: true },
    { wrongDigest: true },
  ]) {
    const root = await fixtureRoot("zapna-v2033-smoke-hostile-");
    const authority = await writeV2033SignedEvidenceAuthority(root, options);
    const result = runSmoke(root, args, authority.env);
    assert.equal(result.status, 1, result.stderr);
    assert.equal(JSON.parse(result.stdout).checks.find((check) => check.code === "V2-033-ROLLBACK-TRUSTED-STAGING")?.status, "fail");
  }
});

function runSmoke(root, args, environment = {}) {
  return spawnSync(process.execPath, ["--experimental-strip-types", smokeScript, ...args], {
    cwd: root,
    encoding: "utf8",
    env: { ...process.env, ...environment },
  });
}

async function fixtureRoot(prefix) {
  return await mkdtemp(join(tmpdir(), prefix));
}

async function writeV2033RollbackEvidence(root, overrides = {}) {
  const path = join(root, "docs/release/production-readiness/v2-033/evidence/parser-rollback.staging.json");
  const assertionNames = [
    "new_parse_starts_blocked",
    "in_flight_cancelled_at_checkpoint",
    "partial_handoff_absent",
    "staged_evidence_readable",
    "audit_readable",
    "published_v2_024_reads_available",
    "existing_orders_available",
    "controlled_recovery_verified",
  ];
  const assertions = ["stock_sheet", "fresh_produce_sheet"].flatMap((importKind) =>
    assertionNames.map((assertion) => ({
      import_kind: importKind,
      assertion,
      status: "pass",
      source: "staging_database_and_api_probe",
      observed_at: "2026-07-19T00:00:00.000Z",
    })));
  await mkdir(dirname(path), { recursive: true });
  await writeFile(path, `${JSON.stringify({
    schema_version: "v2-033.parser-rollback.v1",
    spec_id: "V2-033",
    window: "v2-033-staging-candidate-001",
    environment: "staging",
    actor_role: "role:sre_oncall",
    evidence_source: "trusted_staging_parser_rollback",
    source_system_id: "zapna-staging-smoke-runner",
    protected_execution_subject: "serviceAccount:zapna-parser-rollback-staging",
    drill_execution_id: "drill_v2_033_parser_rollback_001",
    executed_at: "2026-07-19T00:00:00.000Z",
    import_kinds: ["stock_sheet", "fresh_produce_sheet"],
    artifact_path: "protected:v2-033/staging/parser-rollback.json",
    artifact_sha256: `sha256:${createHash("sha256").update("protected-v2-033-staging-parser-rollback").digest("hex")}`,
    synthetic: false,
    self_attested: false,
    privacy_classification: "internal_operational",
    assertions,
    ...overrides,
  }, null, 2)}\n`);
}

async function writeV2033SignedEvidenceAuthority(root, options = {}) {
  const protectedRoot = await mkdtemp(join(tmpdir(), "zapna-v2033-protected-smoke-"));
  if (process.platform !== "win32") await chmod(protectedRoot, 0o700);
  const rollback = v2033RollbackEvidence(options.rollbackExtra);
  const artifacts = new Map([
    ["pilot_csv", { schema_version: "pilot.v1", status: "pass" }],
    ["pilot_xlsx", { schema_version: "pilot.v1", status: "pass" }],
    ["v2_029_readiness", { schema_version: "upstream.v1", status: "pass" }],
    ["v2_004_role_provisioning", { schema_version: "roles.v1", status: "pass" }],
    ["rollback", rollback],
  ]);
  const manifestArtifacts = [];
  for (const [kind, value] of artifacts) {
    const path = join(protectedRoot, `${kind}.json`);
    const bytes = Buffer.from(`${canonicalJSONString(value)}\n`);
    await writeFile(path, bytes);
    if (process.platform !== "win32") await chmod(path, 0o600);
    manifestArtifacts.push({
      kind,
      path,
      sha256: `sha256:${options.wrongDigest && kind === "rollback"
        ? "0".repeat(64)
        : createHash("sha256").update(bytes).digest("hex")}`,
    });
  }
  const manifest = {
    schema_version: "zapna.trusted-evidence-manifest.v1",
    spec_id: "V2-033",
    purpose: "production_evidence",
    checkout: v2033Checkout(),
    issued_at: "2026-07-19T00:00:00.000Z",
    artifacts: manifestArtifacts,
    ...options.manifestExtra,
  };
  const keyPair = generateKeyPairSync("ed25519");
  const wrongKeyPair = generateKeyPairSync("ed25519");
  const manifestPath = join(protectedRoot, "manifest.json");
  const signaturePath = join(protectedRoot, "manifest.sig");
  const payload = Buffer.from(`${canonicalJSONString(manifest)}\n`);
  await writeFile(manifestPath, payload);
  await writeFile(signaturePath, `${sign(null, payload, keyPair.privateKey).toString("base64")}\n`);
  if (process.platform !== "win32") {
    await chmod(manifestPath, 0o600);
    await chmod(signaturePath, 0o600);
  }
  return {
    env: {
      ZAPNA_V2_033_EXTERNAL_EVIDENCE_MANIFEST: manifestPath,
      ZAPNA_V2_033_EXTERNAL_EVIDENCE_SIGNATURE: signaturePath,
      ZAPNA_V2_033_EXTERNAL_EVIDENCE_PUBLIC_KEY: (options.wrongTrustRoot ? wrongKeyPair : keyPair)
        .publicKey.export({ format: "der", type: "spki" }).toString("base64"),
    },
  };
}

function v2033RollbackEvidence(extra = {}) {
  return {
    schema_version: "v2-033.parser-rollback.v1",
    spec_id: "V2-033",
    window: "v2-033-staging-candidate-001",
    environment: "staging",
    actor_role: "role:sre_oncall",
    evidence_source: "trusted_staging_parser_rollback",
    source_system_id: "zapna-staging-smoke-runner",
    protected_execution_subject: "serviceAccount:zapna-parser-rollback-staging",
    drill_execution_id: "drill_v2_033_parser_rollback_001",
    executed_at: "2026-07-19T00:00:00.000Z",
    import_kinds: ["stock_sheet", "fresh_produce_sheet"],
    artifact_path: "protected:v2-033/staging/parser-rollback.json",
    artifact_sha256: `sha256:${createHash("sha256").update("protected-v2-033-staging-parser-rollback").digest("hex")}`,
    privacy_classification: "internal_operational",
    reviewed_checkout: v2033Checkout(),
    assertions: ["stock_sheet", "fresh_produce_sheet"].flatMap((importKind) => [
      "new_parse_starts_blocked",
      "in_flight_cancelled_at_checkpoint",
      "partial_handoff_absent",
      "staged_evidence_readable",
      "audit_readable",
      "published_v2_024_reads_available",
      "existing_orders_available",
      "controlled_recovery_verified",
    ].map((assertion) => ({
      import_kind: importKind,
      assertion,
      status: "pass",
      source: "staging_database_and_api_probe",
      observed_at: "2026-07-19T00:00:00.000Z",
    }))),
    ...extra,
  };
}

function v2033Checkout() {
  return {
    commit_sha: "a".repeat(40),
    dirty: false,
    dirty_paths_sha256: `sha256:${"b".repeat(64)}`,
    dirty_tree_sha256: `sha256:${"c".repeat(64)}`,
    dirty_path_count: 0,
  };
}

async function writeV2029ExternalSmokeFixture(reportRoot, mode) {
  await chmod(reportRoot, 0o700);
  const stackRunProof = {
    schema_version: "v2-029.stack-run-proof.v2",
    stack_run_id: `run-${"1".repeat(32)}`,
    compose_sha256: "2".repeat(64),
    project_name: "v2_029_release",
    container_name: "v2_029_release-seaweed-1",
    producer_signing_public_key_base64: liveSmokeSigningKey.publicKeyBase64,
    seaweed_runtime_proof: {
      container_id: "3".repeat(64),
      built_image_id: `sha256:${"4".repeat(64)}`,
      running_image_id: `sha256:${"5".repeat(64)}`,
      weed_binary_sha256: "6".repeat(64),
    },
    core_runtime_proof: {
      container_id: "7".repeat(64),
      running_image_id: `sha256:${"8".repeat(64)}`,
      rollback_binary_sha256: "9".repeat(64),
      environment: "staging",
    },
  };
  const stackRunProofSHA256 = createHash("sha256").update(JSON.stringify(stackRunProof)).digest("hex");
  const startedAt = new Date(Date.now() - 120_000).toISOString();
  const finishedAt = new Date(Date.now() - 110_000).toISOString();
  await writePrivateJSON(join(reportRoot, "rc-stack-report.json"), {
    schema_version: "v2-029.release-stack.v1",
    command: "release-up",
    ok: true,
    failed_phase_ids: [],
    phases: [
      { phase_id: "release.stack_started", ok: true, exit_code: 0 },
      { phase_id: "release.runtime_proof_captured", ok: true, exit_code: 0 },
    ],
    started_at: startedAt,
    finished_at: finishedAt,
    stack_run_proof: stackRunProof,
    stack_run_proof_sha256: stackRunProofSHA256,
  });

  const authorities = Object.values(v2029LiveSmokeScenarioAuthority).flatMap((items) => Object.values(items));
  const providerChecks = [...new Set(authorities
    .filter((item) => item.artifact === "provider-capabilities.json" && item.evidence_kind === "check")
    .map((item) => item.evidence_id))];
  const providerCommands = [...new Set(authorities
    .filter((item) => item.artifact === "provider-capabilities.json" && item.evidence_kind === "command")
    .map((item) => item.evidence_id))];
  const artifactSHA256 = {};
  artifactSHA256["provider-capabilities.json"] = await writePrivateJSON(
    join(reportRoot, "provider-capabilities.json"),
    {
      schema_version: "v2-029.provider-capabilities.v1",
      ok: true,
      failed_rule_ids: [],
      checks: providerChecks.map((rule_id) => ({ rule_id, ok: true })),
      command_exits: providerCommands.map((command_id) => ({ command_id, exit_code: 0 })),
      stack_run_proof_sha256: stackRunProofSHA256,
    },
  );
  artifactSHA256["rollback-drill-report.json"] = await writePrivateJSON(
    join(reportRoot, "rollback-drill-report.json"),
    {
      schema_version: "v2-029.rollback-drill.v1",
      ok: true,
      failed_rule_ids: [],
      stack_run_proof_sha256: stackRunProofSHA256,
      started_at: finishedAt,
      finished_at: new Date(Date.now() - 100_000).toISOString(),
      checks: rollbackDrillRuleIDs.map((rule_id) => ({ rule_id, ok: true })),
    },
  );
  for (const [artifact, schemaVersion] of [
    ["backup-create.json", "v2-029.backup-create.v1"],
    ["backup-restore-report.json", "v2-029.backup-restore.v1"],
  ]) {
    const checks = [...new Set(authorities
      .filter((item) => item.artifact === artifact && item.evidence_kind === "check")
      .map((item) => item.evidence_id))];
    const commands = [...new Set(authorities
      .filter((item) => item.artifact === artifact && item.evidence_kind === "command")
      .map((item) => item.evidence_id))];
    artifactSHA256[artifact] = await writePrivateJSON(join(reportRoot, artifact), {
      schema_version: schemaVersion,
      ok: true,
      tool_versions: { restic: "0.18.1", age: "1.3.1" },
      checks: checks.map((rule_id) => ({ rule_id, ok: true })),
      command_exits: commands.map((command_id) => ({ command_id, exit_code: 0 })),
    });
  }

  const fixture = {
    schema_version: "v2-029.upload-smoke.v2",
    spec_id: "V2-029",
    mode,
    window: "v2-029-rc-001",
    environment: "staging",
    actor_role: "role:sre_oncall",
    evidence_source: "staging_execution_export",
    synthetic: false,
    scrubbed: true,
    execution_id: stackRunProof.stack_run_id,
    captured_at: new Date(Date.now() - 1_000).toISOString(),
    stack_run_proof_sha256: stackRunProofSHA256,
    scenarios: Object.entries(v2029LiveSmokeScenarioAuthority[mode]).map(([scenario, authority]) => ({
      scenario,
      result: "passed",
      ...authority,
      artifact_sha256: artifactSHA256[authority.artifact],
    })),
  };
  return fixture;
}

function v2029ExternalSmokeArgs(mode, fixturePath, reportPath) {
  return [
    "--spec", "V2-029", "--window", "v2-029-rc-001", "--env", "staging",
    "--mode", mode, "--actor-role", "role:sre_oncall",
    "--request-id", `req_v2_029_${mode.replaceAll("-", "_")}_001`,
    "--expected-fixture", fixturePath,
    "--expected-result", `docs/release/production-readiness/v2-029/evidence/${mode}.v2-029-rc-001.json`,
    "--report-file", reportPath, "--forbid-repository-write",
  ];
}

async function writePrivateJSON(path, value) {
  const bytes = `${JSON.stringify(value)}\n`;
  await writeFile(path, bytes, { mode: 0o600 });
  await chmod(path, 0o600);
  return createHash("sha256").update(bytes).digest("hex");
}

async function writeV2029SmokeFixture(root, mode) {
  const scenarioNames = Object.keys(v2029LiveSmokeScenarioAuthority[mode]);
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
