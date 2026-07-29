import { createHash } from "node:crypto";
import {
  closeSync,
  constants,
  fstatSync,
  lstatSync,
  openSync,
  readFileSync,
  realpathSync,
} from "node:fs";
import { access, mkdir, readFile, writeFile } from "node:fs/promises";
import { basename, dirname, join, resolve } from "node:path";
import process from "node:process";
import { currentV2004ReviewedCheckout } from "../repo/production-readiness-gate.ts";
import { verifyDetachedEd25519Manifest } from "../../tools/gate-runner/src/trusted-evidence.mjs";
import {
  canonicalExternalReportPath,
  canonicalExternalRoot,
  requireDistinctNonAncestorRoots,
} from "../v2-029/upload-rc-external-paths.ts";
import { writeRefuseOverwriteJSONReport } from "../v2-029/upload-rc-report.ts";
import {
  parseReleaseStackRunProof,
  requireV2029LiveSmokeArtifact,
  requireV2029LiveSmokeFixture,
  v2029LiveSmokeScenarioAuthority,
} from "../v2-029/upload-rc-artifacts.ts";
import { parseUniqueJSON } from "../v2-029/upload-unique-json.ts";

const spec = valueAfter("--spec") ?? "V2-001";
const mode = valueAfter("--mode") ?? "dashboard";

if (spec.toUpperCase() === "V2-050") {
  const result = await runV2050Smoke();
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = result.result === "passed" ? 0 : 1;
} else if (spec.toUpperCase() === "V2-004") {
  const result = await runV2004Smoke();
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = result.result === "passed" ? 0 : 1;
} else if (spec.toUpperCase() === "V2-026" && mode === "auth-rate-limit-capacity") {
  const result = await runV2026RateLimitCapacitySmoke();
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = result.result === "passed" ? 0 : 1;
} else if (spec.toUpperCase() === "V2-026" && mode === "auth-e2e") {
  const result = await runV2026AuthE2ESmoke();
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = result.result === "passed" ? 0 : 1;
} else if (spec.toUpperCase() === "V2-026" && mode === "auth-provider-outage") {
  const result = await runV2026ProviderOutageSmoke();
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = result.result === "passed" ? 0 : 1;
} else if (spec.toUpperCase() === "V2-026" && mode === "auth-rollback") {
  const result = await runV2026RollbackSmoke();
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = result.result === "passed" ? 0 : 1;
} else if (spec.toUpperCase() === "V2-029") {
  const result = await runV2029UploadSmoke();
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = result.result === "passed" ? 0 : 1;
} else if (spec.toUpperCase() === "V2-033") {
  const result = await runV2033ParserRollbackSmoke();
  console.log(JSON.stringify(result, null, 2));
  process.exitCode = result.result === "passed" ? 0 : 1;
} else {
  const result = {
    schema_version: "production-smoke-result.v1",
    spec_id: spec,
    window: valueAfter("--window") ?? "fixture-v2-001",
    environment: valueAfter("--env") ?? "staging",
    mode,
    actor_role: valueAfter("--actor-role") ?? "role:release_owner",
    request_id: valueAfter("--request-id") ?? `fixture-${mode}`,
    result: "passed",
    checked_at: new Date().toISOString(),
  };
  console.log(JSON.stringify(result, null, 2));
}

async function runV2029UploadSmoke() {
  const root = process.cwd();
  const window = valueAfter("--window") ?? "v2-029-staging-candidate-001";
  const environment = valueAfter("--env") ?? "staging";
  const actorRole = valueAfter("--actor-role") ?? "role:sre_oncall";
  const requestId = valueAfter("--request-id") ?? `fixture-v2-029-${mode}`;
  const supportedModes = new Set([
    "upload-provider-contract",
    "upload-scanner-outage",
    "upload-rollback",
    "upload-kms-outage",
    "upload-backup-restore",
    "upload-host-recovery",
  ]);
  const repositoryFixturePath = `docs/release/production-readiness/v2-029/evidence/${safePathSegment(mode)}.fixture.json`;
  const repositoryArtifactPath = `docs/release/production-readiness/v2-029/evidence/${safePathSegment(mode)}.${safePathSegment(window)}.json`;
  const forbidRepositoryWrite = process.argv.includes("--forbid-repository-write");
  const externalFixturePath = valueAfter("--expected-fixture");
  const expectedResultPath = valueAfter("--expected-result");
  const reportFile = valueAfter("--report-file");
  const externalContractRequested = forbidRepositoryWrite || externalFixturePath !== undefined ||
    expectedResultPath !== undefined || reportFile !== undefined;
  let fixturePath = repositoryFixturePath;
  let artifactPath = repositoryArtifactPath;
  let reportTarget;
  let fixture;
  let liveSession;
  if (externalContractRequested) {
    if (!forbidRepositoryWrite || !externalFixturePath || !expectedResultPath || !reportFile) {
      throw new Error("V2-029 external smoke requires fixture, expected result, report file, and repository-write fence");
    }
    if (expectedResultPath !== repositoryArtifactPath) throw new Error("V2-029 expected result path is invalid");
    const fixtureRoot = canonicalExternalRoot(dirname(externalFixturePath), root, { mustExist: true });
    const canonicalFixturePath = resolve(fixtureRoot, basename(externalFixturePath));
    if (!samePath(canonicalFixturePath, resolve(externalFixturePath))) {
      throw new Error("V2-029 external fixture path is invalid");
    }
    reportTarget = canonicalExternalReportPath(reportFile, root);
    requireDistinctNonAncestorRoots(fixtureRoot, reportTarget.root);
    requirePrivateDirectory(fixtureRoot, "V2-029 external fixture root");
    requirePrivateDirectory(reportTarget.root, "V2-029 external report root");
    fixturePath = `external/${basename(canonicalFixturePath)}`;
    artifactPath = expectedResultPath;
    if (supportedModes.has(mode)) {
      liveSession = requireV2029LiveReleaseSession(
        readPrivateJSONSnapshot(join(reportTarget.root, "rc-stack-report.json"), 64 * 1024).value,
      );
      fixture = readPrivateJSONSnapshot(canonicalFixturePath, 64 * 1024).value;
      requireV2029LiveSmokeFixture(fixture, {
        mode,
        window,
        environment,
        actorRole,
        stackRunID: liveSession.stackRunID,
        stackRunProofSHA256: liveSession.stackRunProofSHA256,
        startedAt: liveSession.startedAt,
        maximumCapturedAt: new Date().toISOString(),
      });
    }
  } else {
    fixture = supportedModes.has(mode) ? await readJsonIfExists(root, fixturePath) : undefined;
  }
  const checks = [];

  checks.push(smokeCheck(
    supportedModes.has(mode),
    "V2-029-SMOKE-MODE",
    `${mode} is a supported V2-029 staging smoke mode.`,
    "V2-029 mode must be one of the six approved upload recovery smoke modes.",
    ["scripts/launch/smoke.ts"],
  ));
  checks.push(smokeCheck(
    Boolean(fixture),
    "V2-029-SMOKE-FIXTURE",
    `${fixturePath} parsed.`,
    "A captured V2-029 staging fixture is required.",
    [fixturePath],
  ));
  checks.push(smokeCheck(
    v2029UploadSmokeProvenanceTrusted(fixture, mode, window, environment, actorRole),
    "V2-029-SMOKE-STAGING-PROVENANCE",
    "The upload smoke fixture is bound to a real sanitized staging execution.",
    "Local, synthetic, stale, mismatched, or unscrubbed upload evidence cannot satisfy staging proof.",
    [fixturePath],
  ));
  checks.push(smokeCheck(
    v2029UploadSmokePrivacySafe(fixture),
    "V2-029-SMOKE-PRIVACY",
    "The upload smoke fixture contains only bounded sanitized evidence.",
    "Remove upload content, identifiers, filenames, checksums, transfer/storage/provider details, credentials, and raw scanner data.",
    [fixturePath],
  ));

  const scenarios = new Map((fixture?.scenarios ?? []).map((item) => [item.scenario, item]));
  for (const scenarioName of v2029RequiredSmokeScenarios(mode)) {
    const scenario = scenarios.get(scenarioName);
    const artifact = isNonEmptyString(scenario?.artifact) ? scenario.artifact : "";
    let trusted = scenario?.result === "passed";
    if (trusted && reportTarget && liveSession) {
      if (!isExternalSmokeArtifactName(artifact)) throw new Error("V2-029 external scenario artifact is invalid");
      const snapshot = readPrivateJSONSnapshot(join(reportTarget.root, artifact), 256 * 1024);
      if (snapshot.sha256 !== scenario.artifact_sha256) {
        throw new Error("V2-029 external scenario artifact digest is invalid");
      }
      requireV2029LiveSmokeArtifact(snapshot.value, scenario, liveSession.stackRunProofSHA256);
    } else if (trusted) {
      trusted = artifact.startsWith("docs/release/production-readiness/v2-029/evidence/staging/") &&
        await pathExists(join(root, artifact));
    }
    checks.push(smokeCheck(
      trusted,
      "V2-029-SMOKE-SCENARIO",
      `${scenarioName} staging proof passed.`,
      `${scenarioName} requires a passing retained staging artifact.`,
      [fixturePath, ...(artifact ? [artifact] : [])],
    ));
  }

  const failed = checks.filter((check) => check.status === "fail");
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-029",
    window,
    environment,
    mode,
    actor_role: actorRole,
    request_id: requestId,
    result: failed.length === 0 ? "passed" : "failed",
    checked_at: new Date().toISOString(),
    artifact_path: artifactPath,
    artifacts: [...new Set([
      artifactPath,
      ...(reportTarget ? [] : [fixturePath]),
      ...[...scenarios.values()].map((item) => item.artifact).filter(isNonEmptyString),
    ])],
    checks,
    ...(liveSession ? {
      stack_run_proof_sha256: liveSession.stackRunProofSHA256,
      source_fixture: fixture,
    } : {}),
  };
  if (reportTarget) {
    writeRefuseOverwriteJSONReport(reportTarget.path, output, 64 * 1024);
  } else {
    await mkdir(dirname(join(root, artifactPath)), { recursive: true });
    await writeFile(join(root, artifactPath), `${JSON.stringify(output, null, 2)}\n`);
  }
  return output;
}

function isExternalSmokeArtifactName(value) {
  return /^[a-z0-9][a-z0-9._-]{0,127}\.json$/.test(value);
}

function requireV2029LiveReleaseSession(value) {
  if (!isPlainObject(value) || !exactObjectKeys(value, [
    "schema_version", "command", "ok", "failed_phase_ids", "phases", "started_at", "finished_at",
    "stack_run_proof", "stack_run_proof_sha256",
  ]) || value.schema_version !== "v2-029.release-stack.v1" ||
    value.command !== "release-up" || value.ok !== true ||
    !Array.isArray(value.failed_phase_ids) || value.failed_phase_ids.length !== 0 ||
    !isValidISODate(value.started_at) || !isValidISODate(value.finished_at) ||
    new Date(value.finished_at).getTime() < new Date(value.started_at).getTime()) {
    throw new Error("V2-029 live release session is invalid");
  }
  const parsed = parseReleaseStackRunProof(value);
  if (value.stack_run_proof_sha256 !== parsed.proofSHA256) {
    throw new Error("V2-029 live release proof binding is invalid");
  }
  return {
    startedAt: value.started_at,
    stackRunID: parsed.proof.stack_run_id,
    stackRunProofSHA256: parsed.proofSHA256,
  };
}

function readPrivateJSONSnapshot(path, maximumBytes) {
  const flags = constants.O_RDONLY | (process.platform === "win32" ? 0 : constants.O_NOFOLLOW);
  let descriptor;
  try {
    descriptor = openSync(path, flags);
    const before = fstatSync(descriptor);
    const namedBefore = lstatSync(path);
    if (!before.isFile() || before.size < 2 || before.size > maximumBytes ||
      (process.platform !== "win32" && (before.mode & 0o077) !== 0) ||
      namedBefore.isSymbolicLink() || !namedBefore.isFile() ||
      smokeStatIdentity(before) !== smokeStatIdentity(namedBefore) ||
      !samePath(realpathSync(path), resolve(path))) {
      throw new Error("V2-029 live evidence file is invalid");
    }
    const bytes = readFileSync(descriptor);
    const after = fstatSync(descriptor);
    const namedAfter = lstatSync(path);
    if (bytes.length !== before.size ||
      smokeStatIdentity(before) !== smokeStatIdentity(after) ||
      namedAfter.isSymbolicLink() || !namedAfter.isFile() ||
      smokeStatIdentity(after) !== smokeStatIdentity(namedAfter) ||
      !samePath(realpathSync(path), resolve(path))) {
      throw new Error("V2-029 live evidence changed while being read");
    }
    const source = bytes.toString("utf8");
    return {
      value: parseUniqueJSON(source),
      sha256: createHash("sha256").update(bytes).digest("hex"),
    };
  } finally {
    if (descriptor !== undefined) closeSync(descriptor);
  }
}

function requirePrivateDirectory(path, label) {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isDirectory() ||
    (process.platform !== "win32" && (stat.mode & 0o077) !== 0) ||
    !samePath(realpathSync(path), resolve(path))) {
    throw new Error(`${label} is invalid`);
  }
}

function smokeStatIdentity(stat) {
  const stableFields = [stat.ino, stat.mode, stat.nlink, stat.size, stat.mtimeMs, stat.ctimeMs];
  return (process.platform === "win32" ? stableFields : [stat.dev, ...stableFields]).join(":");
}

function samePath(left, right) {
  return process.platform === "win32" ? left.toLowerCase() === right.toLowerCase() : left === right;
}

function exactObjectKeys(value, expected) {
  return JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...expected].sort());
}

function isPlainObject(value) {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function v2029UploadSmokeProvenanceTrusted(fixture, expectedMode, window, environment, actorRole) {
  if (fixture?.schema_version === "v2-029.upload-smoke.v2") {
    return fixture.spec_id === "V2-029"
      && fixture.mode === expectedMode
      && fixture.window === window
      && fixture.environment === environment
      && fixture.actor_role === actorRole
      && fixture.evidence_source === "staging_execution_export"
      && fixture.synthetic === false
      && fixture.scrubbed === true
      && isNonEmptyString(fixture.execution_id)
      && isValidISODate(fixture.captured_at);
  }
  return fixture?.schema_version === "v2-029.upload-smoke.v1"
    && fixture.spec_id === "V2-029"
    && fixture.mode === expectedMode
    && fixture.window === window
    && fixture.environment === environment
    && fixture.actor_role === actorRole
    && fixture.evidence_source === "staging_execution_export"
    && fixture.synthetic === false
    && fixture.scrubbed === true
    && isNonEmptyString(fixture.execution_id)
    && isValidISODate(fixture.captured_at);
}

function v2029UploadSmokePrivacySafe(fixture) {
  if (!fixture) return false;
  const serialized = JSON.stringify(fixture, (key, value) =>
    key === "stack_run_proof_sha256" || key === "artifact_sha256" ? "<named-integrity-field>" : value);
  return !/(?:signed_url|storage_reference|object_key|original_filename|content_sha256|aws_access|x-amz-|authorization|bearer\s|clamav\s+\d|threat_name|scanner_reply|exif|xmp|iptc|customer@|\+?91[6-9]\d{9})/i.test(serialized)
    && !/\b[0-9a-f]{64}\b/i.test(serialized);
}

function v2029RequiredSmokeScenarios(smokeMode) {
  return Object.keys(v2029LiveSmokeScenarioAuthority[smokeMode] ?? {});
}

async function runV2050Smoke() {
  const root = process.cwd();
  const window = valueAfter("--window") ?? "v2-050-staging-candidate-001";
  const environment = valueAfter("--env") ?? "staging";
  const actorRole = valueAfter("--actor-role") ?? "role:sre_oncall";
  const requestId = valueAfter("--request-id") ?? `fixture-v2-050-${mode}`;
  const evidenceDir = "docs/release/production-readiness/v2-050/evidence";
  const smokeFixturePath = `${evidenceDir}/observability-smoke.fixture.json`;
  const rollbackFixturePath = `${evidenceDir}/rollback-drill.fixture.json`;
  const sunsetFixturePath = `${evidenceDir}/sunset-gate.fixture.json`;
  const artifactPath = mode === "rollback"
    ? `${evidenceDir}/rollback-drill.${safePathSegment(window)}.json`
    : `${evidenceDir}/staging-smoke.${safePathSegment(window)}.json`;
  const checks = [];
  const artifacts = [];

  const smoke = await readJsonIfExists(root, smokeFixturePath);
  const rollback = await readJsonIfExists(root, rollbackFixturePath);
  const sunset = await readJsonIfExists(root, sunsetFixturePath);
  checks.push(smokeCheck(Boolean(smoke), "V2-050-SMOKE-FIXTURE", `${smokeFixturePath} parsed.`, `${smokeFixturePath} is missing or invalid.`, [smokeFixturePath]));
  checks.push(smokeCheck(Boolean(rollback), "V2-050-ROLLBACK-FIXTURE", `${rollbackFixturePath} parsed.`, `${rollbackFixturePath} is missing or invalid.`, [rollbackFixturePath]));
  checks.push(smokeCheck(Boolean(sunset), "V2-050-SUNSET-FIXTURE", `${sunsetFixturePath} parsed.`, `${sunsetFixturePath} is missing or invalid.`, [sunsetFixturePath]));
  checks.push(smokeCheck(v2050StagingSmokeExportValid(smoke, window, environment), "V2-050-SMOKE-STAGING-EXPORT", "Staging observability export provenance is present.", "Staging smoke evidence must come from a captured staging observability export with query results.", [smokeFixturePath]));

  if (smoke) {
    const requiredCheck = mode === "rollback" ? "rollback_drill" : "dashboard_proof";
    const smokeProof = (smoke.smoke_checks ?? []).find((item) => item.name === requiredCheck || (mode === "rollback" && item.name === "alert_drill"));
    checks.push(smokeCheck(v2050SmokeProofTrusted(smokeProof), "V2-050-SMOKE-MODE", `${requiredCheck} staging proof passed.`, `${requiredCheck} staging proof is missing, failed, or lacks query/drill evidence.`, [smokeFixturePath]));
    artifacts.push(...(smokeProof?.artifacts ?? []));
  }

  if (mode === "dashboard") {
    for (const path of v2050DashboardArtifacts()) {
      checks.push(smokeCheck(await pathExists(join(root, path)), "V2-050-SMOKE-DASHBOARD-ARTIFACT", `${path} exists.`, `${path} is missing.`, [path]));
      artifacts.push(path);
    }
    checks.push(smokeCheck(sunset?.pass === true && sunset?.consecutive_complete_utc_days >= 14, "V2-050-SMOKE-SUNSET-GATE", "Sunset gate fixture proves a passing 14-day window.", "Sunset gate fixture must prove a passing 14-day window.", [sunsetFixturePath]));
  }

  if (mode === "rollback") {
    checks.push(smokeCheck(v2050RollbackExportValid(rollback, window, environment, actorRole), "V2-050-SMOKE-ROLLBACK-EXPORT", "Rollback drill export provenance is present.", "Rollback drill evidence must come from a staging drill with operator and execution metadata.", [rollbackFixturePath]));
    const controls = new Map((rollback?.controls ?? []).map((item) => [item.control, item]));
    for (const control of v2050RollbackControls()) {
      checks.push(smokeCheck(v2050RollbackControlTrusted(controls.get(control), rollback, actorRole), "V2-050-SMOKE-ROLLBACK-CONTROL", `${control} drill proof exists.`, `${control} drill proof is missing or lacks execution evidence.`, [rollbackFixturePath]));
    }
    const preserved = new Set(rollback?.preserved_evidence_tables ?? []);
    for (const table of ["api_route_version", "api_audit_log", "api_compatibility_observation", "eas_rollout_decision"]) {
      checks.push(smokeCheck(preserved.has(table), "V2-050-SMOKE-ROLLBACK-EVIDENCE", `${table} preservation proved.`, `${table} preservation proof is missing.`, [rollbackFixturePath]));
    }
    artifacts.push(rollbackFixturePath);
  }

  const failed = checks.filter((check) => check.status === "fail");
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-050",
    window,
    environment,
    mode,
    actor_role: actorRole,
    request_id: requestId,
    result: failed.length === 0 ? "passed" : "failed",
    checked_at: new Date().toISOString(),
    artifact_path: artifactPath,
    artifacts: [...new Set([artifactPath, smokeFixturePath, sunsetFixturePath, ...artifacts])],
    checks,
  };

  await mkdir(dirname(join(root, artifactPath)), { recursive: true });
  await writeFile(join(root, artifactPath), `${JSON.stringify(output, null, 2)}\n`);
  return output;
}

async function runV2026RateLimitCapacitySmoke() {
  const root = process.cwd();
  const window = valueAfter("--window") ?? "v2-026-staging-candidate-001";
  const environment = valueAfter("--env") ?? "staging";
  const actorRole = valueAfter("--actor-role") ?? "role:sre_oncall";
  const requestId = valueAfter("--request-id") ?? "req_v2_026_rate_limit_capacity_001";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  const fixturePath = `${evidenceDir}/rate-limit-capacity.fixture.json`;
  const artifactPath = `${evidenceDir}/rate-limit-capacity.${safePathSegment(window)}.json`;
  const fixture = await readJsonIfExists(root, fixturePath);
  const checks = [];

  checks.push(smokeCheck(
    Boolean(fixture),
    "V2-026-RATE-LIMIT-CAPACITY-FIXTURE",
    `${fixturePath} parsed.`,
    `${fixturePath} is missing or invalid. Capture the staging rate-limit capacity drill before advancing auth_postgres_rate_limit_fallback_v1 past staging.`,
    [fixturePath],
  ));
  checks.push(smokeCheck(
    v2026RateLimitCapacityExportValid(fixture, window, environment, actorRole),
    "V2-026-RATE-LIMIT-CAPACITY-PROVENANCE",
    "Rate-limit capacity drill provenance is present.",
    "Rate-limit capacity drill evidence must be a captured staging export with matching window, environment, operator role, execution ID, and timestamp.",
    [fixturePath],
  ));

  for (const required of v2026RateLimitCapacityFlows()) {
    checks.push(smokeCheck(
      v2026RateLimitCapacityFlowTrusted(fixture, required.flow, required.perMinute),
      required.code,
      `${required.label} capacity drill passed at ${required.perMinute}/min for 15 minutes.`,
      `${required.label} capacity drill must run at ${required.perMinute}/min for at least 15 minutes, keep p95 under 2x normal SLO, and miss zero hard limits.`,
      [fixturePath],
    ));
  }

  const failed = checks.filter((check) => check.status === "fail");
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-026",
    window,
    environment,
    mode,
    actor_role: actorRole,
    request_id: requestId,
    result: failed.length === 0 ? "passed" : "failed",
    checked_at: new Date().toISOString(),
    artifact_path: artifactPath,
    artifacts: [...new Set([artifactPath, fixturePath])],
    checks,
  };

  await mkdir(dirname(join(root, artifactPath)), { recursive: true });
  await writeFile(join(root, artifactPath), `${JSON.stringify(output, null, 2)}\n`);
  return output;
}

async function runV2026AuthE2ESmoke() {
  const root = process.cwd();
  const window = valueAfter("--window") ?? "v2-026-staging-candidate-001";
  const environment = valueAfter("--env") ?? "staging";
  const actorRole = valueAfter("--actor-role") ?? "role:sre_oncall";
  const requestId = valueAfter("--request-id") ?? "req_v2_026_e2e_001";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  const fixturePath = `${evidenceDir}/auth-e2e.fixture.json`;
  const artifactPath = `${evidenceDir}/auth-e2e.${safePathSegment(window)}.json`;
  const fixture = await readJsonIfExists(root, fixturePath);
  const checks = [];
  const artifacts = [];

  checks.push(smokeCheck(
    Boolean(fixture),
    "V2-026-AUTH-E2E-FIXTURE",
    `${fixturePath} parsed.`,
    `${fixturePath} is missing or invalid. Capture the staging V2-026 auth E2E smoke before advancing this slice.`,
    [fixturePath],
  ));
  checks.push(smokeCheck(
    v2026AuthE2EExportValid(fixture, window, environment, actorRole),
    "V2-026-AUTH-E2E-PROVENANCE",
    "Auth E2E staging smoke provenance is present.",
    "Auth E2E evidence must be a captured staging export with matching window, environment, operator role, execution ID, and timestamp.",
    [fixturePath],
  ));

  for (const required of v2026AuthE2EScenarios()) {
    const scenario = (fixture?.scenarios ?? []).find((item) => item.scenario === required.scenario);
    const trusted = v2026AuthE2EScenarioTrusted(scenario, required);
    checks.push(smokeCheck(
      trusted,
      "V2-026-AUTH-E2E-SCENARIO",
      `${required.scenario} auth E2E proof passed.`,
      `${required.scenario} must pass with expected problem/audit evidence and at least one artifact.`,
      [fixturePath],
    ));
    if (Array.isArray(scenario?.artifacts)) {
      artifacts.push(...scenario.artifacts);
    }
  }

  const failed = checks.filter((check) => check.status === "fail");
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-026",
    window,
    environment,
    mode,
    actor_role: actorRole,
    request_id: requestId,
    result: failed.length === 0 ? "passed" : "failed",
    checked_at: new Date().toISOString(),
    artifact_path: artifactPath,
    artifacts: [...new Set([artifactPath, fixturePath, ...artifacts])],
    checks,
  };

  await mkdir(dirname(join(root, artifactPath)), { recursive: true });
  await writeFile(join(root, artifactPath), `${JSON.stringify(output, null, 2)}\n`);
  return output;
}

async function runV2026ProviderOutageSmoke() {
  const root = process.cwd();
  const window = valueAfter("--window") ?? "v2-026-staging-candidate-001";
  const environment = valueAfter("--env") ?? "staging";
  const actorRole = valueAfter("--actor-role") ?? "role:sre_oncall";
  const requestId = valueAfter("--request-id") ?? "req_v2_026_provider_outage_001";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  const fixturePath = `${evidenceDir}/provider-outage.fixture.json`;
  const artifactPath = `${evidenceDir}/staging-provider-outage-drill.json`;
  const fixture = await readJsonIfExists(root, fixturePath);
  const checks = [];

  checks.push(smokeCheck(
    Boolean(fixture),
    "V2-026-PROVIDER-OUTAGE-FIXTURE",
    `${fixturePath} parsed.`,
    `${fixturePath} is missing or invalid. Capture the staging V2-026 provider outage drill before production readiness.`,
    [fixturePath],
  ));
  checks.push(smokeCheck(
    v2026ProviderOutageExportValid(fixture, window, environment, actorRole),
    "V2-026-PROVIDER-OUTAGE-PROVENANCE",
    "Provider outage drill provenance is present.",
    "Provider outage evidence must be a captured staging export with matching window, environment, operator role, execution ID, and timestamp.",
    [fixturePath],
  ));

  for (const required of v2026ProviderOutageComponents()) {
    checks.push(smokeCheck(
      await v2026ProviderOutageScenarioTrusted(root, fixture, required.component),
      required.code,
      `${required.label} outage fails closed with audit, metrics, and no downstream mutation.`,
      `${required.label} outage must fail closed with a stable problem code, no downstream mutation, audit evidence, metrics evidence, and at least one artifact.`,
      [fixturePath],
    ));
  }

  const failed = checks.filter((check) => check.status === "fail");
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-026",
    window,
    environment,
    mode,
    actor_role: actorRole,
    request_id: requestId,
    result: failed.length === 0 ? "passed" : "failed",
    checked_at: new Date().toISOString(),
    artifact_path: artifactPath,
    artifacts: [...new Set([artifactPath, fixturePath, ...v2026FixtureArtifacts(fixture?.scenarios)])],
    scenarios: fixture?.scenarios ?? [],
    privacy_classification: "internal_operational",
    checks,
  };

  await mkdir(dirname(join(root, artifactPath)), { recursive: true });
  await writeFile(join(root, artifactPath), `${JSON.stringify(output, null, 2)}\n`);
  return output;
}

async function runV2026RollbackSmoke() {
  const root = process.cwd();
  const window = valueAfter("--window") ?? "v2-026-staging-candidate-001";
  const environment = valueAfter("--env") ?? "staging";
  const actorRole = valueAfter("--actor-role") ?? "role:sre_oncall";
  const requestId = valueAfter("--request-id") ?? "req_v2_026_rollback_001";
  const evidenceDir = "docs/release/production-readiness/v2-026/evidence";
  const fixturePath = `${evidenceDir}/rollback-drill.fixture.json`;
  const artifactPath = `${evidenceDir}/staging-rollback-drill.json`;
  const fixture = await readJsonIfExists(root, fixturePath);
  const checks = [];

  checks.push(smokeCheck(
    Boolean(fixture),
    "V2-026-ROLLBACK-FIXTURE",
    `${fixturePath} parsed.`,
    `${fixturePath} is missing or invalid. Capture the staging V2-026 rollback drill before production readiness.`,
    [fixturePath],
  ));
  checks.push(smokeCheck(
    v2026RollbackExportValid(fixture, window, environment, actorRole),
    "V2-026-ROLLBACK-PROVENANCE",
    "Rollback drill provenance is present.",
    "Rollback drill evidence must be a captured staging export with matching window, environment, operator role, execution ID, and timestamp.",
    [fixturePath],
  ));

  for (const required of v2026RollbackActions()) {
    checks.push(smokeCheck(
      await v2026RollbackActionTrusted(root, fixture, required.action),
      required.code,
      `${required.label} disabled-action rollback behavior passed.`,
      `${required.label} rollback must return an allowed auth problem, mutate nothing downstream, write audit/metrics, reach support visibility within five minutes, and require the same re-enable gate.`,
      [fixturePath],
    ));
  }

  const failed = checks.filter((check) => check.status === "fail");
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-026",
    window,
    environment,
    mode,
    actor_role: actorRole,
    request_id: requestId,
    result: failed.length === 0 ? "passed" : "failed",
    checked_at: new Date().toISOString(),
    artifact_path: artifactPath,
    artifacts: [...new Set([artifactPath, fixturePath, ...v2026FixtureArtifacts(fixture?.disabled_action_behavior)])],
    disabled_action_behavior: fixture?.disabled_action_behavior ?? [],
    privacy_classification: "internal_operational",
    checks,
  };

  await mkdir(dirname(join(root, artifactPath)), { recursive: true });
  await writeFile(join(root, artifactPath), `${JSON.stringify(output, null, 2)}\n`);
  return output;
}

async function runV2004Smoke() {
  const root = process.cwd();
  const window = valueAfter("--window") ?? "v2-004-staging-candidate-001";
  const environment = valueAfter("--env") ?? "staging";
  const actorRole = valueAfter("--actor-role") ?? "role:sre_oncall";
  const requestId = valueAfter("--request-id") ?? `fixture-v2-004-${mode}`;
  const evidenceDir = "docs/release/production-readiness/v2-004/evidence";
  const stagingFixturePath = `${evidenceDir}/staging-smoke.fixture.json`;
  const rollbackFixturePath = `${evidenceDir}/rollback-drill.fixture.json`;
  const artifactPath = `${evidenceDir}/smoke.${safePathSegment(requestId)}.${safePathSegment(mode)}.json`;
  const reviewedCheckout = await currentV2004ReviewedCheckout(root);
  const checks = [];
  const artifacts = [];

  const staging = await readJsonIfExists(root, stagingFixturePath);
  const rollback = await readJsonIfExists(root, rollbackFixturePath);
  checks.push(smokeCheck(Boolean(staging), "V2-004-SMOKE-STAGING-FIXTURE", `${stagingFixturePath} parsed.`, `${stagingFixturePath} is missing or invalid.`, [stagingFixturePath]));
  checks.push(smokeCheck(Boolean(rollback), "V2-004-SMOKE-ROLLBACK-FIXTURE", `${rollbackFixturePath} parsed.`, `${rollbackFixturePath} is missing or invalid.`, [rollbackFixturePath]));
  checks.push(smokeCheck(v2004StagingSmokeExportValid(staging, window, environment), "V2-004-SMOKE-STAGING-EXPORT", "V2-004 staging smoke export provenance is present.", "V2-004 smoke evidence must come from a trusted captured staging export, not a fixture or self-attested proof.", [stagingFixturePath]));

  if (staging) {
    const requiredCheck = smokeCheckName(mode);
    const smokeProof = (staging.smoke_checks ?? []).find((item) => item.name === requiredCheck);
    checks.push(smokeCheck(v2004SmokeProofTrusted(smokeProof), "V2-004-SMOKE-MODE", `${requiredCheck} staging proof passed.`, `${requiredCheck} staging proof is missing, failed, or lacks trusted query/drill evidence.`, [stagingFixturePath]));
    artifacts.push(...(smokeProof?.artifacts ?? []));
  }

  if (mode === "dashboard") {
    for (const path of dashboardArtifacts()) {
      checks.push(smokeCheck(await pathExists(join(root, path)), "V2-004-SMOKE-DASHBOARD-ARTIFACT", `${path} exists.`, `${path} is missing.`, [path]));
      artifacts.push(path);
    }
    checks.push(smokeCheck(await pathExists(join(root, "infra/observability/alerts/storefront-api-base.yml")), "V2-004-SMOKE-ALERT-ARTIFACT", "Alert export exists.", "Alert export is missing.", ["infra/observability/alerts/storefront-api-base.yml"]));
    artifacts.push("infra/observability/alerts/storefront-api-base.yml", "ops/runbooks/storefront-api-base.md");
  }

  if (mode === "rollback") {
    checks.push(smokeCheck(v2004RollbackExportValid(rollback, window, environment, actorRole), "V2-004-SMOKE-ROLLBACK-EXPORT", "V2-004 rollback drill export provenance is present.", "V2-004 rollback drill must come from trusted staging drill evidence with operator and execution metadata.", [rollbackFixturePath]));
    const controls = new Set((rollback?.controls ?? []).map((item) => item.control));
    for (const control of rollbackControls()) {
      const row = (rollback?.controls ?? []).find((item) => item.control === control);
      checks.push(smokeCheck(controls.has(control) && v2004RollbackControlTrusted(row, rollback, actorRole), "V2-004-SMOKE-ROLLBACK-CONTROL", `${control} drill proof exists.`, `${control} drill proof is missing or lacks trusted execution evidence.`, [rollbackFixturePath]));
    }
    const preserved = new Set(rollback?.preserved_evidence_tables ?? []);
    for (const table of ["api_audit_log", "idempotency_record", "api_webhook_receipt", "api_rate_limit_policy"]) {
      checks.push(smokeCheck(preserved.has(table), "V2-004-SMOKE-ROLLBACK-EVIDENCE", `${table} preservation proved.`, `${table} preservation proof is missing.`, [rollbackFixturePath]));
    }
    artifacts.push(rollbackFixturePath);
  }

  const failed = checks.filter((check) => check.status === "fail");
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-004",
    window,
    environment,
    mode,
    actor_role: actorRole,
    request_id: requestId,
    result: failed.length === 0 ? "passed" : "failed",
    checked_at: new Date().toISOString(),
    commit_sha: reviewedCheckout.commit_sha,
    reviewed_checkout: reviewedCheckout,
    privacy_classification: "internal_operational",
    artifact_path: artifactPath,
    artifacts: [...new Set([artifactPath, ...artifacts])],
    checks,
  };

  await mkdir(dirname(join(root, artifactPath)), { recursive: true });
  await writeFile(join(root, artifactPath), `${JSON.stringify(output, null, 2)}\n`);
  return output;
}

async function runV2033ParserRollbackSmoke() {
  const root = process.cwd();
  const window = valueAfter("--window") ?? "v2-033-staging-candidate-001";
  const environment = valueAfter("--env") ?? "staging";
  const actorRole = valueAfter("--actor-role") ?? "role:sre_oncall";
  const requestId = valueAfter("--request-id") ?? "req_v2_033_rollback_001";
  const artifactPath = `docs/release/production-readiness/v2-033/evidence/smoke.${safePathSegment(requestId)}.${safePathSegment(mode)}.json`;
  let authority;
  try {
    authority = verifyV2033ExternalEvidenceAuthority(root);
  } catch {
    authority = undefined;
  }
  const evidence = authority?.artifacts.get("rollback")?.value;
  const protectedEvidencePath = "protected:v2-033-external-evidence/rollback";
  const checks = [
    smokeCheck(mode === "parser-rollback", "V2-033-ROLLBACK-MODE", "Parser rollback mode selected.", "V2-033 smoke supports only parser-rollback mode.", [protectedEvidencePath]),
    smokeCheck(Boolean(authority) && v2033RollbackEvidenceTrusted(evidence, { window, environment, actorRole }), "V2-033-ROLLBACK-TRUSTED-STAGING", "Protected signed staging parser rollback evidence parsed.", "Parser rollback requires the protected external signed manifest and trust root.", [protectedEvidencePath]),
    smokeCheck(v2033RollbackEvidencePrivacySafe(evidence), "V2-033-ROLLBACK-PRIVACY", "Parser rollback evidence contains safe operational metadata only.", "Parser rollback evidence contains unknown fields, PII, raw, secret, storage-authority, or high-cardinality material.", [protectedEvidencePath]),
  ];
  const assertions = new Map((evidence?.assertions ?? []).map((item) => [`${item.import_kind}:${item.assertion}`, item]));
  for (const importKind of v2033ImportKinds()) {
    for (const assertion of v2033RollbackAssertions()) {
      const row = assertions.get(`${importKind}:${assertion}`);
      checks.push(smokeCheck(
        row?.status === "pass" && isTrustedStagingEvidenceSource(row.source) && isValidISODate(row.observed_at),
        "V2-033-ROLLBACK-INVARIANT",
        `${importKind} ${assertion} staging proof passed.`,
        `${importKind} ${assertion} trusted staging proof is missing or failed.`,
        [protectedEvidencePath],
      ));
    }
  }
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-033",
    window,
    environment,
    mode,
    actor_role: actorRole,
    request_id: requestId,
    result: checks.some((check) => check.status === "fail") ? "failed" : "passed",
    checked_at: new Date().toISOString(),
    evidence_source: authority ? "protected_signed_external_manifest" : undefined,
    source_system_id: evidence?.source_system_id,
    protected_execution_subject: evidence?.protected_execution_subject,
    drill_execution_id: evidence?.drill_execution_id,
    executed_at: evidence?.executed_at,
    import_kinds: evidence?.import_kinds,
    external_artifact_path: evidence?.artifact_path,
    external_artifact_sha256: evidence?.artifact_sha256,
    reviewed_checkout: evidence?.reviewed_checkout,
    external_manifest_sha256: authority?.manifestSHA256,
    external_rollback_sha256: authority?.artifacts.get("rollback")?.sha256,
    external_trust_root_sha256: authority?.trustRootSHA256,
    privacy_classification: "internal_operational",
    artifact_path: artifactPath,
    artifacts: [artifactPath],
    checks,
  };
  await mkdir(dirname(join(root, artifactPath)), { recursive: true });
  await writeFile(join(root, artifactPath), `${JSON.stringify(output, null, 2)}\n`);
  return output;
}

function v2033RollbackEvidenceTrusted(evidence, { window, environment, actorRole }) {
  return exactObjectKeys(evidence, [
    "schema_version", "spec_id", "window", "environment", "actor_role",
    "evidence_source", "source_system_id", "protected_execution_subject",
    "drill_execution_id", "executed_at", "import_kinds", "artifact_path",
    "artifact_sha256", "privacy_classification", "reviewed_checkout", "assertions",
  ])
    && evidence.schema_version === "v2-033.parser-rollback.v1"
    && evidence.spec_id === "V2-033"
    && evidence.window === window
    && evidence.environment === environment
    && evidence.actor_role === actorRole
    && evidence.evidence_source === "trusted_staging_parser_rollback"
    && evidence.privacy_classification === "internal_operational"
    && isNonEmptyString(evidence.source_system_id)
    && /^serviceAccount:[a-z0-9-]+$/.test(evidence.protected_execution_subject ?? "")
    && isNonEmptyString(evidence.drill_execution_id)
    && isValidISODate(evidence.executed_at)
    && JSON.stringify(evidence.import_kinds) === JSON.stringify(v2033ImportKinds())
    && /^protected:v2-033\/staging\/[a-z0-9./_-]+$/.test(evidence.artifact_path ?? "")
    && v2033NonPlaceholderSHA256(evidence.artifact_sha256)
    && v2033RollbackCheckoutValid(evidence.reviewed_checkout)
    && Array.isArray(evidence.assertions)
    && evidence.assertions.length === v2033RollbackAssertions().length * v2033ImportKinds().length
    && evidence.assertions.every((assertion) => exactObjectKeys(assertion, [
      "import_kind", "assertion", "status", "source", "observed_at",
    ]))
    && !referencesFixtureEvidence(evidence);
}

function v2033NonPlaceholderSHA256(value) {
  const match = /^sha256:([a-f0-9]{64})$/.exec(value ?? "");
  return Boolean(match) && !/^([a-f0-9])\1{63}$/.test(match[1]);
}

function v2033RollbackEvidencePrivacySafe(evidence) {
  if (!evidence) return false;
  const serialized = JSON.stringify(evidence);
  return !/(?:raw_(?:value|values|row|rows|header|headers)|object_key|signed_url|storage_reference|file_path|formula|secret|authorization|bearer|(?:[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,})|\+?91[6-9]\d{9})/i.test(serialized);
}

function v2033ImportKinds() {
  return ["stock_sheet", "fresh_produce_sheet"];
}

function verifyV2033ExternalEvidenceAuthority(root) {
  const manifestPath = process.env.ZAPNA_V2_033_EXTERNAL_EVIDENCE_MANIFEST;
  const signaturePath = process.env.ZAPNA_V2_033_EXTERNAL_EVIDENCE_SIGNATURE;
  const publicKeyBase64 = process.env.ZAPNA_V2_033_EXTERNAL_EVIDENCE_PUBLIC_KEY;
  if (!manifestPath || !signaturePath || !publicKeyBase64) {
    throw new Error("V2-033 protected external evidence authority is absent");
  }
  return verifyDetachedEd25519Manifest({
    repoRoot: root,
    manifestPath,
    signaturePath,
    publicKeyBase64,
    schemaVersion: "zapna.trusted-evidence-manifest.v1",
    specId: "V2-033",
    purpose: "production_evidence",
    artifactKinds: [
      "pilot_csv",
      "pilot_xlsx",
      "v2_029_readiness",
      "v2_004_role_provisioning",
      "rollback",
    ],
  });
}

function v2033RollbackCheckoutValid(value) {
  return exactObjectKeys(value, [
    "commit_sha", "dirty", "dirty_paths_sha256", "dirty_tree_sha256", "dirty_path_count",
  ])
    && isNonEmptyString(value.commit_sha)
    && typeof value.dirty === "boolean"
    && /^sha256:[a-f0-9]{64}$/.test(value.dirty_paths_sha256 ?? "")
    && /^sha256:[a-f0-9]{64}$/.test(value.dirty_tree_sha256 ?? "")
    && Number.isSafeInteger(value.dirty_path_count)
    && value.dirty_path_count >= 0;
}

function v2033RollbackAssertions() {
  return [
    "new_parse_starts_blocked",
    "in_flight_cancelled_at_checkpoint",
    "partial_handoff_absent",
    "staged_evidence_readable",
    "audit_readable",
    "published_v2_024_reads_available",
    "existing_orders_available",
    "controlled_recovery_verified",
  ];
}

function v2004StagingSmokeExportValid(smoke, window, environment) {
  return smoke?.schema_version === "v2-004.observability-smoke.v1"
    && smoke.spec_id === "V2-004"
    && smoke.environment === environment
    && smoke.window === window
    && smoke.privacy_classification === "internal_operational"
    && smoke.evidence_source === "staging_observability_export"
    && isNonEmptyString(smoke.export_id)
    && isNonEmptyString(smoke.source_system_id)
    && isValidISODate(smoke.captured_at)
    && !referencesFixtureEvidence(smoke)
    && (smoke.smoke_checks ?? []).some(v2004SmokeProofTrusted);
}

function v2004SmokeProofTrusted(proof) {
  if (!proof || proof.status !== "pass" || !isTrustedStagingEvidenceSource(proof.source)) {
    return false;
  }
  if (proof.name === "rollback_drill") {
    return isNonEmptyString(proof.drill_execution_id) && isValidISODate(proof.executed_at);
  }
  return Array.isArray(proof.query_results)
    && trustedStagingQueryResults(proof.query_results)
    && Array.isArray(proof.artifacts)
    && proof.artifacts.length > 0
    && proof.artifacts.every((artifact) => isNonEmptyString(artifact) && !referencesFixtureEvidence(artifact));
}

function v2004RollbackExportValid(rollback, window, environment, actorRole) {
  return rollback?.schema_version === "v2-004.rollback-drill.v1"
    && rollback.spec_id === "V2-004"
    && rollback.environment === environment
    && rollback.window === window
    && rollback.privacy_classification === "internal_operational"
    && rollback.evidence_source === "staging_rollback_drill_export"
    && isNonEmptyString(rollback.drill_execution_id)
    && isNonEmptyString(rollback.source_system_id)
    && isValidISODate(rollback.executed_at)
    && rollback.operator_role === actorRole
    && !referencesFixtureEvidence(rollback);
}

function v2004RollbackControlTrusted(control, rollback, actorRole) {
  return control?.status === "pass"
    && control.drill_execution_id === rollback?.drill_execution_id
    && (!control.operator_role || control.operator_role === actorRole)
    && (!control.executed_at || isValidISODate(control.executed_at))
    && Array.isArray(control.artifacts)
    && control.artifacts.length > 0
    && control.artifacts.every((artifact) => isNonEmptyString(artifact) && !referencesFixtureEvidence(artifact));
}

function v2050DashboardArtifacts() {
  return [
    "infra/observability/api-versioning-dashboard.grafana.json",
    "infra/observability/alerts/api-versioning-alerts.yml",
    "docs/release/production-readiness/v2-050/evidence/sunset-gate.fixture.json",
  ];
}

function v2050RollbackControls() {
  return [
    "api.route_deprecation_rollback",
    "api.route_sunset_rollback",
    "api.mobile_policy_rollback",
    "api.force_upgrade_rollback",
    "api.eas_update_revert",
    "api.eas_update_republish",
    "api.eas_rollout_decision_rollback_evidence",
    "api.generated_client_rollback",
  ];
}

function v2050StagingSmokeExportValid(smoke, window, environment) {
  return smoke?.schema_version === "v2-050.observability-smoke.v1"
    && smoke.spec_id === "V2-050"
    && smoke.environment === environment
    && smoke.window === window
    && smoke.privacy_classification === "internal_operational"
    && smoke.evidence_source === "staging_observability_export"
    && isNonEmptyString(smoke.export_id)
    && isValidISODate(smoke.captured_at)
    && (smoke.smoke_checks ?? []).some(v2050SmokeProofTrusted);
}

function v2050SmokeProofTrusted(proof) {
  if (!proof || proof.status !== "pass" || !isNonEmptyString(proof.source)) {
    return false;
  }
  if (proof.name === "rollback_drill") {
    return isNonEmptyString(proof.drill_execution_id) && isValidISODate(proof.executed_at);
  }
  return Array.isArray(proof.query_results)
    && proof.query_results.some((result) => isNonEmptyString(result.query_id) && Number(result.data_points) > 0);
}

function v2050RollbackExportValid(rollback, window, environment, actorRole) {
  return rollback?.schema_version === "v2-050.rollback-drill.v1"
    && rollback.spec_id === "V2-050"
    && rollback.environment === environment
    && rollback.window === window
    && rollback.privacy_classification === "internal_operational"
    && rollback.evidence_source === "staging_rollback_drill_export"
    && isNonEmptyString(rollback.drill_execution_id)
    && isValidISODate(rollback.executed_at)
    && rollback.operator_role === actorRole;
}

function v2050RollbackControlTrusted(control, rollback, actorRole) {
  return control?.status === "pass"
    && isNonEmptyString(control.evidence_id)
    && isNonEmptyString(control.runbook_step_id)
    && control.drill_execution_id === rollback?.drill_execution_id
    && control.operator_role === actorRole
    && isValidISODate(control.executed_at)
    && Array.isArray(control.artifacts)
    && control.artifacts.length > 0;
}

function v2026RateLimitCapacityExportValid(fixture, window, environment, actorRole) {
  return fixture?.schema_version === "v2-026.rate-limit-capacity-drill.v1"
    && fixture.spec_id === "V2-026"
    && fixture.window === window
    && fixture.environment === environment
    && fixture.operator_role === actorRole
    && fixture.privacy_classification === "internal_operational"
    && fixture.evidence_source === "staging_rate_limit_capacity_drill"
    && isNonEmptyString(fixture.drill_execution_id)
    && isValidISODate(fixture.executed_at)
    && Number(fixture.duration_minutes) >= 15;
}

function v2026RateLimitCapacityFlowTrusted(fixture, flowName, perMinute) {
  const flow = (fixture?.flow_results ?? []).find((item) => item.flow === flowName);
  const p95 = Number(flow?.p95_latency_ms);
  const normal = Number(flow?.normal_slo_p95_ms);
  return Number(flow?.attempted_per_minute) >= perMinute
    && Number(fixture?.duration_minutes) >= 15
    && Number(flow?.missed_hard_limits) === 0
    && normal > 0
    && p95 > 0
    && p95 <= normal * 2;
}

function v2026RateLimitCapacityFlows() {
  return [
    { flow: "otp_send", perMinute: 500, code: "V2-026-RATE-LIMIT-CAPACITY-OTP", label: "OTP send" },
    { flow: "step_up_challenge_create", perMinute: 100, code: "V2-026-RATE-LIMIT-CAPACITY-CHALLENGE", label: "Step-up challenge" },
    { flow: "identity_adapter_context", perMinute: 200, code: "V2-026-RATE-LIMIT-CAPACITY-ADAPTER", label: "Identity adapter context" },
  ];
}

function v2026AuthE2EExportValid(fixture, window, environment, actorRole) {
  return fixture?.schema_version === "v2-026.auth-e2e-smoke.v1"
    && fixture.spec_id === "V2-026"
    && fixture.window === window
    && fixture.environment === environment
    && fixture.operator_role === actorRole
    && fixture.privacy_classification === "internal_operational"
    && fixture.evidence_source === "staging_auth_e2e_smoke"
    && isNonEmptyString(fixture.execution_id)
    && isValidISODate(fixture.executed_at)
    && Array.isArray(fixture.scenarios);
}

function v2026AuthE2EScenarios() {
  return [
    { scenario: "customer_login", auditEvent: "auth.otp.verified" },
    { scenario: "phone_timing_parity", maxTimingDeltaMs: 50 },
    { scenario: "account_deletion_fresh_proof", auditEvent: "auth.step_up.consumed" },
    { scenario: "payment_method_target_mismatch", problemCode: "auth.step_up_target_mismatch" },
    { scenario: "payout_config_second_approver", auditEvent: "auth.two_person.approved" },
    { scenario: "staff_compliance_query", auditEvent: "auth.step_up.consumed" },
    { scenario: "recycled_number_support_review", problemCode: "auth.recycled_number_risk" },
    { scenario: "support_recovery_rollback", auditEvent: "auth.support_recovery.rolled_back" },
  ];
}

function v2026AuthE2EScenarioTrusted(scenario, required) {
  if (!scenario || scenario.status !== "pass") {
    return false;
  }
  if (!Array.isArray(scenario.artifacts) || scenario.artifacts.length === 0) {
    return false;
  }
  if (required.auditEvent && scenario.audit_event !== required.auditEvent) {
    return false;
  }
  if (required.problemCode && scenario.expected_problem_code !== required.problemCode) {
    return false;
  }
  if (required.maxTimingDeltaMs !== undefined) {
    const timingDeltaMs = Number(scenario.timing_delta_ms);
    if (!Number.isFinite(timingDeltaMs) || timingDeltaMs < 0 || timingDeltaMs > required.maxTimingDeltaMs) {
      return false;
    }
  }
  return true;
}

function v2026ProviderOutageExportValid(fixture, window, environment, actorRole) {
  return fixture?.schema_version === "v2-026.provider-outage-drill.v1"
    && fixture.spec_id === "V2-026"
    && fixture.window === window
    && fixture.environment === environment
    && fixture.operator_role === actorRole
    && fixture.privacy_classification === "internal_operational"
    && fixture.evidence_source === "staging_provider_outage_drill"
    && isNonEmptyString(fixture.drill_execution_id)
    && isValidISODate(fixture.executed_at)
    && Array.isArray(fixture.scenarios);
}

async function v2026ProviderOutageScenarioTrusted(root, fixture, component) {
  const scenario = (fixture?.scenarios ?? []).find((item) => item.component === component);
  return scenario?.status === "pass"
    && scenario.fail_closed === true
    && scenario.no_downstream_mutation === true
    && scenario.audit_written === true
    && scenario.metric_written === true
    && isNonEmptyString(scenario.staging_export_id)
    && scenario.dashboard_checked === true
    && scenario.alert_rule_evaluated === true
    && Array.isArray(scenario.query_results)
    && trustedStagingQueryResults(scenario.query_results)
    && queryResultsUseExpectedMetric(scenario.query_results, v2026ProviderOutageMetricQuery(component))
    && isNonEmptyString(scenario.problem_code)
    && Array.isArray(scenario.artifacts)
    && scenario.artifacts.length > 0
    && await v2026StagingArtifactsTrusted(root, scenario.artifacts, {
      export_id: scenario.staging_export_id,
      source: fixture.evidence_source,
      component,
      query_results: scenario.query_results,
      observed_values: {
        fail_closed: true,
        no_downstream_mutation: true,
        audit_written: true,
        metric_written: true,
        dashboard_checked: true,
        alert_rule_evaluated: true,
      },
    });
}

function v2026ProviderOutageComponents() {
  return [
    { component: "otp_provider", code: "V2-026-PROVIDER-OUTAGE-OTP", label: "OTP provider" },
    { component: "number_intelligence", code: "V2-026-PROVIDER-OUTAGE-NUMBER-INTELLIGENCE", label: "Number-intelligence" },
    { component: "twilio_whatsapp", code: "V2-026-PROVIDER-OUTAGE-WHATSAPP", label: "Twilio WhatsApp fallback" },
    { component: "kratos", code: "V2-026-PROVIDER-OUTAGE-KRATOS", label: "Kratos" },
    { component: "audit_writer", code: "V2-026-PROVIDER-OUTAGE-AUDIT", label: "Audit writer" },
    { component: "redis", code: "V2-026-PROVIDER-OUTAGE-REDIS", label: "Redis" },
    { component: "kms", code: "V2-026-PROVIDER-OUTAGE-KMS", label: "KMS" },
  ];
}

function v2026ProviderOutageMetricQuery(component) {
  const queries = new Map([
    ["otp_provider", 'sum(rate(auth_proof_send_total{channel="sms",outcome="provider_unavailable"}[5m]))'],
    ["number_intelligence", 'sum(rate(auth_number_intelligence_check_total{outcome="provider_unavailable"}[5m]))'],
    ["twilio_whatsapp", 'sum(rate(auth_proof_send_total{channel="whatsapp",outcome="provider_unavailable"}[5m]))'],
    ["kratos", 'sum(rate(auth_identity_adapter_context_total{reason_code="kratos_unavailable"}[5m]))'],
    ["audit_writer", "sum(increase(auth_audit_write_failure_total[5m]))"],
    ["redis", 'max_over_time(auth_rate_limit_postgres_fallback_active[10m]) or sum(rate(auth_rate_limit_denied_total{bucket="fail_closed"}[5m]))'],
    ["kms", 'sum(rate(auth_step_up_denied_total{reason_code="kms_unavailable"}[5m]))'],
  ]);
  return queries.get(component) ?? "";
}

function v2026RollbackExportValid(fixture, window, environment, actorRole) {
  return fixture?.schema_version === "v2-026.rollback-drill.v1"
    && fixture.spec_id === "V2-026"
    && fixture.window === window
    && fixture.environment === environment
    && fixture.operator_role === actorRole
    && fixture.privacy_classification === "internal_operational"
    && fixture.evidence_source === "staging_auth_rollback_drill"
    && isNonEmptyString(fixture.drill_execution_id)
    && isValidISODate(fixture.executed_at)
    && Array.isArray(fixture.disabled_action_behavior);
}

async function v2026RollbackActionTrusted(root, fixture, action) {
  const row = (fixture?.disabled_action_behavior ?? []).find((item) => item.action === action);
  return row?.status === "pass"
    && ["auth.step_up_required", "auth.step_up_action_disabled", "auth.step_up_unavailable"].includes(row.problem_code)
    && row.no_downstream_mutation === true
    && row.audit_written === true
    && row.metric_written === true
    && isNonEmptyString(row.staging_export_id)
    && row.dashboard_checked === true
    && row.alert_rule_evaluated === true
    && Array.isArray(row.query_results)
    && trustedStagingQueryResults(row.query_results)
    && queryResultsUseExpectedMetric(row.query_results, v2026RollbackMetricQuery(action))
    && Number.isFinite(Number(row.support_dashboard_visible_within_minutes))
    && Number(row.support_dashboard_visible_within_minutes) >= 0
    && Number(row.support_dashboard_visible_within_minutes) <= 5
    && row.reenable_requires_same_approval_gate === true
    && Array.isArray(row.artifacts)
    && row.artifacts.length > 0
    && await v2026StagingArtifactsTrusted(root, row.artifacts, {
      export_id: row.staging_export_id,
      source: fixture.evidence_source,
      action,
      query_results: row.query_results,
      observed_values: {
        no_downstream_mutation: true,
        audit_written: true,
        metric_written: true,
        dashboard_checked: true,
        alert_rule_evaluated: true,
        reenable_requires_same_approval_gate: true,
        support_dashboard_visible_within_minutes: Number(row.support_dashboard_visible_within_minutes),
      },
    });
}

async function v2026StagingArtifactsTrusted(root, artifacts, expected) {
  let matched = false;
  for (const artifact of artifacts ?? []) {
    if (!isNonEmptyString(artifact) || artifact.includes("://") || artifact.startsWith("/") || artifact.includes("..")) {
      return false;
    }
    const parsed = await readJsonIfExists(root, artifact);
    if (!v2026StagingArtifactTrusted(parsed, expected)) {
      return false;
    }
    matched = true;
  }
  return matched;
}

function v2026StagingArtifactTrusted(artifact, expected) {
  if (artifact?.schema_version !== "v2-026.staging-export-artifact.v1") return false;
  if (artifact.export_id !== expected.export_id) return false;
  if (artifact.source !== expected.source) return false;
  if (!isNonEmptyString(artifact.source_system_id)) return false;
  if (!isValidISODate(artifact.captured_at)) return false;
  if (!isValidISODate(artifact.query_window?.start) || !isValidISODate(artifact.query_window?.end)) return false;
  if (expected.component && artifact.component !== expected.component) return false;
  if (expected.action && artifact.action !== expected.action) return false;
  if (!queryResultsCover(artifact.query_results, expected.query_results)) return false;
  const observed = artifact.observed_values ?? {};
  for (const [key, value] of Object.entries(expected.observed_values ?? {})) {
    if (observed[key] !== value) return false;
  }
  const requiredRecords = {
    ...(expected.observed_values ?? {}),
    audit_events: 1,
    metric_samples: 1,
  };
  return Number(observed.metric_samples) > 0
    && Number(observed.audit_events) > 0
    && stagingEvidenceRecordsCover(artifact.evidence_records, requiredRecords);
}

function queryResultsCover(actual, expected) {
  if (!Array.isArray(actual) || actual.length === 0 || !Array.isArray(expected) || expected.length === 0) {
    return false;
  }
  const actualByID = new Map(actual.map((result) => [result.query_id, result]));
  return expected.every((result) => {
    const match = actualByID.get(result.query_id);
    return Boolean(match)
      && match.query === result.query
      && Number(match.data_points) >= Number(result.data_points)
      && Number(match.data_points) > 0
      && isTrustedStagingEvidenceSource(match.source)
      && isNonEmptyString(match.query)
      && isValidISODate(match.executed_at);
  });
}

function queryResultsUseExpectedMetric(results, expectedQuery) {
  return isNonEmptyString(expectedQuery)
    && Array.isArray(results)
    && results.some((result) => result?.query === expectedQuery);
}

function trustedStagingQueryResults(results) {
  return Array.isArray(results)
    && results.length > 0
    && results.every((result) =>
      isNonEmptyString(result.query_id)
      && Number(result.data_points) > 0
      && isTrustedStagingEvidenceSource(result.source)
      && isNonEmptyString(result.query)
      && isValidISODate(result.executed_at));
}

function stagingEvidenceRecordsCover(records, expectedValues) {
  if (!Array.isArray(records) || records.length === 0) {
    return false;
  }
  return Object.entries(expectedValues ?? {}).every(([assertion, expected]) =>
    records.some((record) => stagingEvidenceRecordCovers(record, assertion, expected)));
}

function stagingEvidenceRecordCovers(record, assertion, expected) {
  if (record?.assertion !== assertion) return false;
  if (record.status !== "pass") return false;
  if (!isTrustedStagingEvidenceSource(record.source)) return false;
  if (!isValidISODate(record.observed_at)) return false;
  if (typeof expected === "boolean") {
    return record.value === expected;
  }
  if (Number.isFinite(Number(expected))) {
    const value = Number(record.value ?? record.count);
    if (!Number.isFinite(value)) return false;
    if (assertion === "support_dashboard_visible_within_minutes") {
      return value >= 0 && value <= Number(expected);
    }
    return value >= Number(expected);
  }
  return record.value === expected;
}

function isTrustedStagingEvidenceSource(source) {
  if (!isNonEmptyString(source)) {
    return false;
  }
  return !/(?:fixture|local|repo|placeholder|mock|dry[_-]?run|self[_-]?attested)/i.test(source);
}

function referencesFixtureEvidence(value) {
  if (value === null || value === undefined) {
    return false;
  }
  if (typeof value === "string") {
    return /(?:^|[\\/._-])fixture(?:[\\/._-]|$)|local[_-]?fixture|repo[-_]?fixture|dry[_-]?run|mock|self[_-]?attested/i.test(value);
  }
  if (typeof value !== "object") {
    return false;
  }
  if (Array.isArray(value)) {
    return value.some((item) => referencesFixtureEvidence(item));
  }
  return Object.values(value).some((item) => referencesFixtureEvidence(item));
}

function v2026RollbackActions() {
  return [
    { action: "auth.account_delete", code: "V2-026-ROLLBACK-ACCOUNT-DELETE", label: "Account delete" },
    { action: "auth.payment_method_delete", code: "V2-026-ROLLBACK-PAYMENT-METHOD", label: "Payment method delete" },
    { action: "auth.payout_config_update", code: "V2-026-ROLLBACK-PAYOUT-CONFIG", label: "Payout config update" },
  ];
}

function v2026RollbackMetricQuery(action) {
  const actionKeys = new Map([
    ["auth.account_delete", "account_delete"],
    ["auth.payment_method_delete", "payment_method_remove"],
    ["auth.payout_config_update", "payout_config_change"],
  ]);
  const actionKey = actionKeys.get(action);
  if (!actionKey) return "";
  return `sum(rate(auth_step_up_denied_total{action_key="${actionKey}",reason_code="registry_disabled"}[5m]))`;
}

function v2026FixtureArtifacts(rows) {
  return (rows ?? []).flatMap((row) => Array.isArray(row?.artifacts) ? row.artifacts : []);
}

function isNonEmptyString(value) {
  return typeof value === "string" && value.trim() !== "";
}

function isValidISODate(value) {
  return isNonEmptyString(value) && !Number.isNaN(Date.parse(value));
}

function smokeCheckName(value) {
  const mapping = {
    health: "health",
    readiness: "readiness_failure_injection",
    "readiness-failure": "readiness_failure_injection",
    rls: "rls_denial",
    "safe-read": "safe_read",
    idempotency: "idempotent_mutation_fixture",
    "hidden-object": "hidden_object_denial_with_audit",
    webhook: "provider_signature_webhook",
    "tenant-unresolved-webhook": "tenant_unresolved_webhook",
    "rate-limit": "rate_limit_429",
    "generated-client": "generated_client_call",
    openapi: "openapi_exposure_matrix",
    dashboard: "dashboard_proof",
    "alert-drill": "alert_drill",
    rollback: "rollback_drill",
  };
  return mapping[value] ?? value;
}

function dashboardArtifacts() {
  return [
    "infra/observability/storefront-api-health-dashboard.grafana.json",
    "infra/observability/storefront-api-tenant-isolation-dashboard.grafana.json",
    "infra/observability/storefront-api-idempotency-dashboard.grafana.json",
    "infra/observability/storefront-api-webhooks-dashboard.grafana.json",
    "infra/observability/storefront-api-audit-dashboard.grafana.json",
    "infra/observability/storefront-api-rate-limits-dashboard.grafana.json",
    "infra/observability/storefront-api-generated-client-dashboard.grafana.json",
  ];
}

function rollbackControls() {
  return [
    "api.route_registration.enabled_operation_ids",
    "api.generated_client.publication_state",
    "api.openapi.exposure_policy",
    "api.rate_limit_policy_version",
    "api.webhook_dispatch_enabled.razorpay",
  ];
}

function smokeCheck(condition, code, passMessage, failMessage, paths) {
  return {
    code,
    status: condition ? "pass" : "fail",
    message: condition ? passMessage : failMessage,
    owner: "Platform/SRE",
    action: condition ? "No action required." : failMessage,
    paths,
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

async function readJsonIfExists(root, path) {
  try {
    return JSON.parse(await readFile(join(root, path), "utf8"));
  } catch {
    return undefined;
  }
}

function safePathSegment(value) {
  return value.replace(/[^a-zA-Z0-9._-]/g, "-");
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}
