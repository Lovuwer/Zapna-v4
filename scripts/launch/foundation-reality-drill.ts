import { access, mkdir, readFile, readdir, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import process from "node:process";

const SCHEMA_VERSION = "foundation-reality-drill.v1";
const BLOCKED_EXIT_CODE = 30;
const FOUNDATION_SPECS = ["V2-001", "V2-004", "V2-026", "V2-050"];

const options = parseArgs(process.argv.slice(2));
const result = await runFoundationRealityDrill(process.cwd(), options);

await mkdir(dirname(join(process.cwd(), result.artifact_path)), { recursive: true });
await writeFile(join(process.cwd(), result.artifact_path), `${JSON.stringify(result, null, 2)}\n`);

if (options.report === "json") {
  console.log(JSON.stringify(result, null, 2));
} else {
  console.log(`${result.verdict} ${result.blockers.length} blocker(s), ${result.warnings.length} warning(s). Evidence: ${result.artifact_path}`);
}

process.exitCode = result.exit_code;

async function runFoundationRealityDrill(root, options) {
  const checks = [
    ...(await checkRepoReality(root)),
    ...(await checkApiDbReality(root)),
    ...(await checkAuthReality(root)),
    ...(await checkGeneratedClientReality(root)),
  ];
  const blockers = checks.filter((item) => item.status === "fail");
  const warnings = checks.filter((item) => item.status === "warn");
  const verdict = blockers.length > 0
    ? "BLOCKED_FOUNDATION"
    : warnings.length > 0
      ? "PARTIAL_FLAG_FOUNDATION"
      : "STABLE_FOR_PHASE1_BUILD";
  const exitCode = verdict === "BLOCKED_FOUNDATION" ? BLOCKED_EXIT_CODE : 0;
  const requestIds = [...new Set(checks.flatMap((item) => item.request_ids ?? []))].sort();
  const artifacts = [...new Set([
    options.out,
    ...checks.flatMap((item) => item.paths ?? []),
  ])].sort();

  return {
    schema_version: SCHEMA_VERSION,
    command: process.argv.join(" "),
    exit_code: exitCode,
    profile: options.profile,
    candidate: options.candidate,
    environment: options.env,
    verdict,
    generated_at: new Date().toISOString(),
    artifact_path: options.out,
    artifacts,
    request_ids: requestIds,
    per_spec: summarizePerSpec(checks),
    blockers,
    warnings,
    checks,
  };
}

async function checkRepoReality(root) {
  const spec = "V2-001";
  const packagePath = "package.json";
  const packageJson = await readJsonIfExists(root, packagePath);
  const scripts = packageJson?.scripts ?? {};
  const packageManager = String(packageJson?.packageManager ?? "");
  const nodeVersion = (await readTextIfExists(root, ".node-version"))?.trim();
  const goVersion = (await readTextIfExists(root, ".go-version"))?.trim();
  const releaseEvidence = await filesMatching(root, "docs/release/production-readiness/v2-001/evidence", /^release-manifest\..*\.json$/);
  const rollbackEvidence = await filesMatching(root, "docs/release/production-readiness/v2-001/evidence", /^rollback-pointer\..*\.json$/);
  const checks = [
    check(Boolean(packageJson), spec, "V2-001-PACKAGE", "Root package.json parsed.", "Root package.json is missing or invalid.", [packagePath]),
    check(packageManager.startsWith("pnpm@"), spec, "V2-001-PNPM-PIN", "Root packageManager pins pnpm.", "Root packageManager must pin pnpm.", [packagePath]),
    check(Boolean(packageJson?.engines?.node && nodeVersion && packageJson.engines.node === nodeVersion), spec, "V2-001-NODE-PIN", "Node engine and .node-version match.", "Node engine and .node-version must both exist and match.", [packagePath, ".node-version"]),
    check(Boolean(goVersion), spec, "V2-001-GO-PIN", ".go-version exists.", ".go-version is required for Go foundation checks.", [".go-version"]),
    check(await pathExists(root, "pnpm-workspace.yaml"), spec, "V2-001-WORKSPACE", "pnpm workspace manifest exists.", "pnpm-workspace.yaml is missing.", ["pnpm-workspace.yaml"]),
    check(await allPathsExist(root, ["apps/customer-app", "apps/picker-app", "apps/rider-app"]), spec, "V2-001-CANONICAL-APP-PATHS", "Canonical mobile app paths exist.", "Canonical app paths must exist: apps/customer-app, apps/picker-app, apps/rider-app.", ["apps/customer-app", "apps/picker-app", "apps/rider-app"]),
  ];

  for (const script of ["repo:layout", "repo:workspace:list", "repo:toolchain", "repo:release-dry-run"]) {
    checks.push(check(Boolean(scripts[script]), spec, "V2-001-ROOT-SCRIPT", `${script} root script exists.`, `${script} root script is missing.`, [packagePath]));
  }
  checks.push(check(releaseEvidence.length > 0, spec, "V2-001-RELEASE-EVIDENCE", "Release dry-run evidence exists.", "V2-001 release dry-run evidence is missing.", releaseEvidence.length > 0 ? releaseEvidence : ["docs/release/production-readiness/v2-001/evidence"]));
  checks.push(check(rollbackEvidence.length > 0, spec, "V2-001-ROLLBACK-POINTER", "Rollback pointer evidence exists.", "V2-001 rollback pointer evidence is missing.", rollbackEvidence.length > 0 ? rollbackEvidence : ["docs/release/production-readiness/v2-001/evidence"]));
  return checks;
}

async function checkApiDbReality(root) {
  const spec = "V2-004";
  const fixturePath = "docs/release/production-readiness/v2-004/evidence/foundation-api-db.fixture.json";
  const fixture = await readJsonIfExists(root, fixturePath);
  const migrationFiles = await filesMatching(root, "services/core/migrations", /v2_004/i);
  const checks = [
    check(await pathExists(root, "services/core/go.mod"), spec, "V2-004-GO-MODULE", "Core Go module exists.", "services/core/go.mod is missing.", ["services/core/go.mod"]),
    check(migrationFiles.length > 0, spec, "V2-004-MIGRATION-PRESENCE", "V2-004 migration evidence exists.", "No V2-004 migration file was found.", migrationFiles.length > 0 ? migrationFiles : ["services/core/migrations"]),
  ];

  if (fixture) {
    checks.push(check(fixture.schema_version === "v2-004.foundation-reality.v1", spec, "V2-004-FOUNDATION-SCHEMA", `${fixturePath} parsed.`, `${fixturePath} has the wrong schema_version.`, [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.migrations_checked === true, spec, "V2-004-MIGRATIONS-CHECKED", "Migration check evidence is present.", "V2-004 foundation fixture must prove migrations_checked.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.tenant_context_verified === true, spec, "V2-004-TENANT-CONTEXT", "Tenant/outlet context evidence is present.", "V2-004 foundation fixture must prove tenant_context_verified.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.rls_denial_verified === true, spec, "V2-004-RLS-DENIAL", "Cross-tenant RLS denial evidence is present.", "V2-004 foundation fixture must prove rls_denial_verified.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.request_id_verified === true, spec, "V2-004-REQUEST-ID", "Request ID propagation evidence is present.", "V2-004 foundation fixture must prove request_id_verified.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.problem_envelope_verified === true, spec, "V2-004-PROBLEM-ENVELOPE", "Problem envelope evidence is present.", "V2-004 foundation fixture must prove problem_envelope_verified.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.idempotency_replay_verified === true, spec, "V2-004-IDEMPOTENCY-REPLAY", "Idempotency replay evidence is present.", "V2-004 foundation fixture must prove idempotency_replay_verified.", [fixturePath], requestIdsFrom(fixture)));
    return checks;
  }

  const dockerEvidence = await firstPassingJson(root, "docs/release/production-readiness/v2-004/evidence", /^docker-postgres-verification-.*\.json$/, (value) => {
    const steps = value?.steps ?? [];
    return value?.schema_version === "v2-004.docker-postgres-verification.v1"
      && value?.result === "passed"
      && steps.some((step) => step.name === "db-migration-check-live-role" && step.exit_code === 0)
      && steps.some((step) => step.name === "go-docker-integration" && step.exit_code === 0);
  });
  checks.push(check(Boolean(dockerEvidence), spec, "V2-004-POSTGRES-DRILL", "Postgres-backed migration and integration drill passed.", "Missing V2-004 Postgres-backed migration and integration evidence.", dockerEvidence ? [dockerEvidence.path] : ["docs/release/production-readiness/v2-004/evidence"]));
  checks.push(check(Boolean(dockerEvidence), spec, "V2-004-RLS-IDEMPOTENCY-DRILL", "Docker integration evidence covers RLS, tenant context, request handling, and idempotency packages.", "Run a real V2-004 Postgres/API drill proving RLS denial, tenant context, request IDs, problem envelope, and idempotency replay.", dockerEvidence ? [dockerEvidence.path] : ["docs/release/production-readiness/v2-004/evidence"]));
  return checks;
}

async function checkAuthReality(root) {
  const spec = "V2-026";
  const fixturePath = "docs/release/production-readiness/v2-026/evidence/foundation-auth.fixture.json";
  const fixture = await readJsonIfExists(root, fixturePath);
  const migrationFiles = await filesMatching(root, "services/core/migrations", /v2_026/i);
  const checks = [
    check(migrationFiles.length > 0, spec, "V2-026-MIGRATION-PRESENCE", "V2-026 migration evidence exists.", "No V2-026 migration file was found.", migrationFiles.length > 0 ? migrationFiles : ["services/core/migrations"]),
  ];

  if (fixture) {
    const identities = new Set(fixture.fixture_identities ?? []);
    const expectedIdentities = ["customer", "owner", "operator", "picker", "rider", "support"];
    checks.push(check(fixture.schema_version === "v2-026.foundation-auth-reality.v1", spec, "V2-026-FOUNDATION-SCHEMA", `${fixturePath} parsed.`, `${fixturePath} has the wrong schema_version.`, [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(expectedIdentities.every((identity) => identities.has(identity)), spec, "V2-026-FIXTURE-IDENTITIES", "Customer, owner, operator, picker, rider, and support identities are covered.", "V2-026 fixture identities must include customer, owner, operator, picker, rider, and support.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.allowed_actions_verified === true, spec, "V2-026-ALLOWED-ACTIONS", "Allowed action evidence is present.", "V2-026 foundation fixture must prove allowed_actions_verified.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.cross_role_denial_verified === true, spec, "V2-026-CROSS-ROLE-DENIAL", "Cross-role denial evidence is present.", "V2-026 foundation fixture must prove cross_role_denial_verified.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.protected_action_step_up_verified === true, spec, "V2-026-STEP-UP", "Protected action step-up evidence is present.", "V2-026 foundation fixture must prove protected_action_step_up_verified.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.revoked_session_denied === true, spec, "V2-026-REVOKED-SESSION", "Revoked session denial evidence is present.", "V2-026 foundation fixture must prove revoked_session_denied.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.expired_session_denied === true, spec, "V2-026-EXPIRED-SESSION", "Expired session denial evidence is present.", "V2-026 foundation fixture must prove expired_session_denied.", [fixturePath], requestIdsFrom(fixture)));
    checks.push(check(fixture.audit_emission_verified === true, spec, "V2-026-AUDIT-EMISSION", "Audit emission evidence is present.", "V2-026 foundation fixture must prove audit_emission_verified.", [fixturePath], requestIdsFrom(fixture)));
    return checks;
  }

  const authE2EPath = "docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json";
  const rollbackPath = "docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json";
  const capacityPath = "docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json";
  const authE2E = await readJsonIfExists(root, authE2EPath);
  const rollback = await readJsonIfExists(root, rollbackPath);
  const capacity = await readJsonIfExists(root, capacityPath);
  checks.push(check(authE2E?.result === "passed", spec, "V2-026-AUTH-E2E-SMOKE", "Auth E2E smoke passed.", "V2-026 auth E2E smoke must pass.", [authE2EPath], requestIdsFrom(authE2E)));
  checks.push(check(rollback?.result === "passed", spec, "V2-026-SESSION-ROLLBACK-SMOKE", "Rollback/session revoke smoke passed.", "V2-026 rollback smoke must pass for revoke/disable behavior.", [rollbackPath], requestIdsFrom(rollback)));
  checks.push(check(capacity?.result === "passed", spec, "V2-026-RATE-LIMIT-CAPACITY-SMOKE", "Rate-limit capacity smoke passed.", "V2-026 rate-limit capacity smoke must pass.", [capacityPath], requestIdsFrom(capacity)));
  return checks;
}

async function checkGeneratedClientReality(root) {
  const spec = "V2-050";
  const fixturePath = "docs/release/production-readiness/v2-050/evidence/generated-client-reality.fixture.json";
  const fixture = await readJsonIfExists(root, fixturePath);
  const manifestPath = "packages/api-client-ts/openapi-client-manifest.json";
  const generatedPath = "packages/api-client-ts/src/generated/core.ts";
  const checks = [
    check(await pathExists(root, manifestPath), spec, "V2-050-CLIENT-MANIFEST", "Generated client manifest exists.", "packages/api-client-ts/openapi-client-manifest.json is missing.", [manifestPath]),
    check(await pathExists(root, generatedPath), spec, "V2-050-GENERATED-CORE", "Generated TypeScript client exists.", "packages/api-client-ts/src/generated/core.ts is missing.", [generatedPath]),
  ];

  if (fixture) {
    const requestIds = requestIdsFrom(fixture);
    const routeCalls = Array.isArray(fixture.foundation_route_calls) ? fixture.foundation_route_calls : [];
    checks.push(check(fixture.schema_version === "v2-050.generated-client-reality.v1", spec, "V2-050-FOUNDATION-SCHEMA", `${fixturePath} parsed.`, `${fixturePath} has the wrong schema_version.`, [fixturePath], requestIds));
    checks.push(check(fixture.openapi_version_policy_fetched === true, spec, "V2-050-OPENAPI-VERSION-POLICY", "OpenAPI/version policy fetch is proved.", "V2-050 fixture must prove openapi_version_policy_fetched.", [fixturePath], requestIds));
    checks.push(check(routeCalls.length > 0 && routeCalls.every((call) => call.via_generated_client === true), spec, "V2-050-GENERATED-CLIENT-ROUTE-CALLS", "Foundation route calls use generated clients.", "Every foundation route call must use generated clients; raw HTTP fallback is blocked.", [fixturePath], requestIds));
    checks.push(check(fixture.stale_client_blocked_or_force_upgrade === true, spec, "V2-050-STALE-CLIENT-BLOCK", "Stale/unsupported client metadata blocks or force-upgrades.", "V2-050 fixture must prove stale_client_blocked_or_force_upgrade.", [fixturePath], requestIds));
    return checks;
  }

  const manifest = await readJsonIfExists(root, manifestPath);
  const apiPromotionPath = "docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json";
  const sunsetPath = "docs/release/production-readiness/v2-050/evidence/sunset-gate.fixture.json";
  const stagingSmokePath = "docs/release/production-readiness/v2-050/evidence/staging-smoke.v2-050-staging-candidate-001.json";
  const apiPromotion = await readJsonIfExists(root, apiPromotionPath);
  const sunset = await readJsonIfExists(root, sunsetPath);
  const stagingSmoke = await readJsonIfExists(root, stagingSmokePath);
  checks.push(check(manifest?.schema_version === "openapi-client-manifest.v1" && manifest?.publication_state === "generated", spec, "V2-050-CLIENT-PUBLICATION", "Generated client publication state is recorded.", "Generated client manifest must record publication_state=generated.", [manifestPath]));
  checks.push(check(apiPromotion?.generated_client_diff_clean === true && apiPromotion?.old_client_fixtures_passing === true, spec, "V2-050-API-CI-PROMOTION", "Generated-client diff and old-client fixtures are passing.", "V2-050 API CI promotion evidence must prove generated client drift clean and old-client fixtures passing.", [apiPromotionPath]));
  checks.push(check(sunset?.pass === true, spec, "V2-050-STALE-CLIENT-BLOCK", "Sunset gate proves stale/unsupported client policy.", "V2-050 sunset gate must pass for stale/unsupported client behavior.", [sunsetPath]));
  checks.push(check(stagingSmoke?.result === "passed", spec, "V2-050-GENERATED-CLIENT-ROUTE-CALLS", "V2-050 staging smoke passed through generated-client surface evidence.", "V2-050 staging smoke must pass; raw hand-written HTTP is not acceptable for generated-client foundation routes.", [stagingSmokePath], requestIdsFrom(stagingSmoke)));
  return checks;
}

function summarizePerSpec(checks) {
  return Object.fromEntries(FOUNDATION_SPECS.map((spec) => {
    const specChecks = checks.filter((item) => item.spec === spec);
    const status = specChecks.some((item) => item.status === "fail")
      ? "fail"
      : specChecks.some((item) => item.status === "warn")
        ? "warn"
        : "pass";
    return [spec, {
      status,
      passed: specChecks.filter((item) => item.status === "pass").length,
      failed: specChecks.filter((item) => item.status === "fail").length,
      warnings: specChecks.filter((item) => item.status === "warn").length,
      codes: specChecks.map((item) => item.code),
    }];
  }));
}

function check(condition, spec, code, passMessage, failMessage, paths = [], extra = {}) {
  const status = condition ? "pass" : "fail";
  return {
    spec,
    code,
    status,
    message: condition ? passMessage : failMessage,
    owner: "Platform/SRE",
    action: condition ? "No action required." : failMessage,
    paths,
    ...extra,
  };
}

function parseArgs(argv) {
  const candidate = valueAfter(argv, "--candidate") ?? "foundation-phase1-local";
  return {
    profile: valueAfter(argv, "--profile") ?? "phase1-build",
    candidate,
    env: valueAfter(argv, "--env") ?? "local",
    report: valueAfter(argv, "--report") ?? "json",
    out: valueAfter(argv, "--out") ?? `docs/release/foundation-reality/${candidate}.json`,
  };
}

function valueAfter(argv, name) {
  const index = argv.indexOf(name);
  return index === -1 ? undefined : argv[index + 1];
}

async function directoryNames(root, relativePath) {
  try {
    return (await readdir(join(root, relativePath), { withFileTypes: true })).map((entry) => entry.name);
  } catch {
    return [];
  }
}

async function filesMatching(root, relativePath, pattern) {
  const names = await directoryNames(root, relativePath);
  return names.filter((name) => pattern.test(name)).map((name) => `${relativePath}/${name}`);
}

async function firstPassingJson(root, relativePath, pattern, predicate) {
  const files = await filesMatching(root, relativePath, pattern);
  for (const path of files.sort().reverse()) {
    const value = await readJsonIfExists(root, path);
    if (value && predicate(value)) {
      return { path, value };
    }
  }
  return undefined;
}

async function allPathsExist(root, paths) {
  for (const path of paths) {
    if (!(await pathExists(root, path))) {
      return false;
    }
  }
  return true;
}

async function pathExists(root, relativePath) {
  try {
    await access(join(root, relativePath));
    return true;
  } catch {
    return false;
  }
}

async function readJsonIfExists(root, relativePath) {
  try {
    const text = await readFile(join(root, relativePath), "utf8");
    return JSON.parse(text.replace(/^\uFEFF/, ""));
  } catch {
    return undefined;
  }
}

async function readTextIfExists(root, relativePath) {
  try {
    return await readFile(join(root, relativePath), "utf8");
  } catch {
    return undefined;
  }
}

function requestIdsFrom(value) {
  if (!value) return {};
  const ids = [];
  if (typeof value.request_id === "string" && value.request_id.trim()) ids.push(value.request_id);
  if (Array.isArray(value.request_ids)) {
    ids.push(...value.request_ids.filter((item) => typeof item === "string" && item.trim()));
  }
  return ids.length > 0 ? { request_ids: [...new Set(ids)] } : {};
}
