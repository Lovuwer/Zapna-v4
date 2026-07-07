import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdir, mkdtemp, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const drillScript = join(repoRoot, "scripts/launch/foundation-reality-drill.ts");

test("foundation reality drill returns stable when active foundation evidence checks pass", async () => {
  const root = await fixtureRoot("zapna-foundation-stable-");
  await writeFoundationRepo(root);

  const result = runDrill(root, [
    "--profile", "phase1-build",
    "--candidate", "foundation-phase1-local",
    "--env", "local",
    "--report", "json",
    "--out", "docs/release/foundation-reality/foundation-phase1-local.json",
  ]);

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.schema_version, "foundation-reality-drill.v1");
  assert.equal(output.verdict, "STABLE_FOR_PHASE1_BUILD");
  assert.equal(output.exit_code, 0);
  assert.equal(output.per_spec["V2-048"], undefined);
  assert.deepEqual(output.blockers, []);

  const artifact = JSON.parse(await readFile(join(root, output.artifact_path), "utf8"));
  assert.equal(artifact.verdict, "STABLE_FOR_PHASE1_BUILD");
});

test("foundation reality drill ignores missing V2-048 evidence because it is not foundational", async () => {
  const root = await fixtureRoot("zapna-foundation-no-v2048-");
  await writeFoundationRepo(root, { includeV2048Evidence: false });

  const result = runDrill(root, [
    "--profile", "phase1-build",
    "--candidate", "foundation-phase1-local",
    "--env", "local",
    "--report", "json",
  ]);

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.verdict, "STABLE_FOR_PHASE1_BUILD");
  assert.equal(output.exit_code, 0);
  assert.equal(output.per_spec["V2-048"], undefined);
  assert.deepEqual(output.warnings, []);
  assert.deepEqual(output.blockers, []);
});

test("foundation reality drill blocks when a generated-client route falls back to raw HTTP", async () => {
  const root = await fixtureRoot("zapna-foundation-raw-client-blocked-");
  await writeFoundationRepo(root, {
    includeFuturePlans: true,
    generatedClientEvidence: {
      foundation_route_calls: [
        { route: "GET /v1/_meta/version-policy", via_generated_client: true },
        { route: "POST /v1/flags/evaluate", via_generated_client: false },
      ],
    },
  });

  const result = runDrill(root, [
    "--profile", "phase1-build",
    "--candidate", "foundation-phase1-local",
    "--env", "local",
    "--report", "json",
  ]);

  assert.equal(result.status, 30, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.verdict, "BLOCKED_FOUNDATION");
  assert.equal(output.blockers.find((blocker) => blocker.code === "V2-050-GENERATED-CLIENT-ROUTE-CALLS")?.status, "fail");
});

function runDrill(root, args) {
  return spawnSync(process.execPath, ["--experimental-strip-types", drillScript, ...args], {
    cwd: root,
    encoding: "utf8",
  });
}

async function fixtureRoot(prefix) {
  return await mkdtemp(join(tmpdir(), prefix));
}

async function writeFoundationRepo(root, options = {}) {
  await writeText(root, ".node-version", "22.16.0\n");
  await writeText(root, ".go-version", "1.24.4\n");
  await writeText(root, "pnpm-workspace.yaml", "packages:\n  - apps/*\n  - packages/*\n  - services/*\n");
  await writeJson(root, "package.json", {
    name: "@zapna/repo",
    private: true,
    type: "module",
    packageManager: "pnpm@10.12.1",
    engines: { node: "22.16.0" },
    scripts: {
      "repo:layout": "node tools/repo-layout/src/cli.mjs",
      "repo:workspace:list": "node tools/repo-layout/src/workspace-list-cli.mjs",
      "repo:toolchain": "node tools/repo-toolchain/src/cli.mjs",
      "repo:release-dry-run": "node --experimental-strip-types scripts/repo/release-dry-run.ts",
      "db:migration:check": "node --experimental-strip-types scripts/repo/db-gate.ts",
      "api:generate": "node --experimental-strip-types scripts/repo/api-gate.ts generate",
      "api:compat": "node --experimental-strip-types scripts/repo/api-gate.ts compat",
      "launch:smoke": "node --experimental-strip-types scripts/launch/smoke.ts",
      "flags:contract": "node tools/gate-runner/src/static-gate-cli.mjs flags:contract Platform",
    },
  });

  for (const path of [
    "apps/customer-app/package.json",
    "apps/picker-app/package.json",
    "apps/rider-app/package.json",
    "services/core/go.mod",
    "packages/api-client-ts/src/generated/core.ts",
    "packages/api-client-ts/openapi-client-manifest.json",
    "packages/feature-flags-ts/package.json",
    "services/core/migrations/202607020004_v2_004_storefront_foundation.sql",
    "services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql",
    "services/core/migrations/202606280050_v2_050_api_versioning.sql",
  ]) {
    await writeText(root, path, path.endsWith(".json") ? "{}\n" : "fixture\n");
  }

  await writeJson(root, "docs/release/production-readiness/v2-001/evidence/release-manifest.fixture-v2-001.json", {
    schema_version: "release-manifest.v1",
    spec_id: "V2-001",
    release_candidate_id: "fixture-v2-001",
  });
  await writeJson(root, "docs/release/production-readiness/v2-001/evidence/rollback-pointer.fixture.json", {
    schema_version: "rollback-pointer.v1",
    previous_release_candidate_id: "fixture-previous",
  });
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/foundation-api-db.fixture.json", {
    schema_version: "v2-004.foundation-reality.v1",
    migrations_checked: true,
    tenant_context_verified: true,
    rls_denial_verified: true,
    request_id_verified: true,
    problem_envelope_verified: true,
    idempotency_replay_verified: true,
    request_ids: ["req_v2_004_foundation_001"],
  });
  await writeJson(root, "docs/release/production-readiness/v2-026/evidence/foundation-auth.fixture.json", {
    schema_version: "v2-026.foundation-auth-reality.v1",
    fixture_identities: ["customer", "owner", "operator", "picker", "rider", "support"],
    allowed_actions_verified: true,
    cross_role_denial_verified: true,
    protected_action_step_up_verified: true,
    revoked_session_denied: true,
    expired_session_denied: true,
    audit_emission_verified: true,
    request_ids: ["req_v2_026_foundation_001"],
  });
  if (options.includeV2048Evidence !== false) {
    await writeJson(root, "docs/release/production-readiness/v2-048/evidence/phase1-flag-foundation.fixture.json", {
      schema_version: "v2-048.phase1-flag-foundation.v1",
      flag_key: "foundation_reality_drill.enabled",
      default_off_verified: true,
      tenant_outlet_targeting_verified: true,
      bootstrap_evaluate_verified: true,
      emergency_disable_verified: true,
      generated_client_consumability_verified: true,
      sdk_bootstrap_verified: true,
      experiment_logging_disabled: true,
      request_ids: ["req_v2_048_foundation_001"],
    });
  }
  await writeJson(root, "docs/release/production-readiness/v2-050/evidence/generated-client-reality.fixture.json", {
    schema_version: "v2-050.generated-client-reality.v1",
    openapi_version_policy_fetched: true,
    stale_client_blocked_or_force_upgrade: true,
    foundation_route_calls: [
      { route: "GET /v1/_meta/version-policy", via_generated_client: true },
      { route: "POST /v1/flags/evaluate", via_generated_client: true },
    ],
    request_ids: ["req_v2_050_foundation_001"],
    ...options.generatedClientEvidence,
  });

  for (let index = 1; index <= 18; index += 1) {
    await writeText(root, `docs/plans/V2-048-feature-flags-kill-switches/V2-048-${String(index).padStart(2, "0")}-phase1.md`, "# fixture\n");
  }
}

async function writeJson(root, path, value) {
  await writeText(root, path, `${JSON.stringify(value, null, 2)}\n`);
}

async function writeText(root, path, value) {
  await mkdir(dirname(join(root, path)), { recursive: true });
  await writeFile(join(root, path), value);
}
