import assert from "node:assert/strict";
import { createPrivateKey, createPublicKey, X509Certificate } from "node:crypto";
import { spawnSync } from "node:child_process";
import { mkdtemp, readFile, rm, stat, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const harnessScript = join(repoRoot, "scripts/launch/v2-026-docker-evidence.ts");
const composePath = join(repoRoot, "infra/v2-026-docker-evidence/compose.yaml");
const coreDockerfilePath = join(repoRoot, "infra/v2-026-docker-evidence/core.Dockerfile");
const k6RateLimitPath = join(repoRoot, "infra/v2-026-docker-evidence/k6/v2-026-rate-limit-capacity.js");
const otelConfigPath = join(repoRoot, "infra/v2-026-docker-evidence/otel-collector-config.yaml");
const routeRegistrySeedPath = join(repoRoot, "services/core/migrations/202607020001_v2_026_route_registry_seed.sql");
const testcontainersProbePath = join(repoRoot, "scripts/launch/v2-026-testcontainers-probe.mjs");
const postgresInitPath = join(repoRoot, "infra/v2-026-docker-evidence/postgres/init/01-create-databases.sh");

test("V2-026 Docker evidence plan covers every required runtime dependency and drill", async () => {
  const module = await import("./v2-026-docker-evidence.ts");
  const plan = module.buildV2026DockerEvidencePlan({ runId: "test-run-026" });

  assert.equal(plan.schema_version, "v2-026.docker-evidence-plan.v1");
  assert.equal(plan.spec_id, "V2-026");
  assert.equal(plan.environment, "ephemeral-docker");
  assert.equal(plan.production_readiness_replacement, false);
  assert.deepEqual(plan.drills.map((drill) => drill.mode), [
    "auth-e2e",
    "auth-rate-limit-capacity",
    "auth-provider-outage",
    "auth-rollback",
  ]);
  assert.deepEqual(new Set(plan.stack.services), new Set([
    "postgres",
    "redis",
    "kratos-migrate",
    "kratos",
    "toxiproxy",
    "otel-collector",
    "core-migrate",
    "core",
    "k6-rate-limit",
  ]));
  assert.deepEqual(new Set(plan.tools.map((tool) => tool.name)), new Set([
    "Docker Compose",
    "Ory Kratos",
    "Testcontainers",
    "k6",
    "Toxiproxy",
    "OpenTelemetry Collector",
  ]));
  assert.doesNotMatch(JSON.stringify(plan.drills), /launch:smoke/);
  assert.match(plan.drills.find((drill) => drill.mode === "auth-e2e").command, /real Kratos identity, native password login, TOTP enrollment, AAL2 login, and V2-026 session context/);
  assert.match(plan.drills.find((drill) => drill.mode === "auth-provider-outage").command, /Toxiproxy/);
});

test("V2-026 real-operator fixture config enables native TOTP and tenant session context evidence", async () => {
  const template = await readFile(join(repoRoot, "infra/v2-026-docker-evidence/kratos/kratos.template.yaml"), "utf8");
  const schema = await readFile(join(repoRoot, "infra/v2-026-docker-evidence/kratos/identity.schema.json"), "utf8");
  const source = await readFile(harnessScript, "utf8");

  assert.match(template, /methods:\s*\n\s+totp:\s*\n\s+config:\s*\n\s+issuer:\s+Zapna Docker Evidence\s*\n\s+enabled:\s+true/);
  assert.match(schema, /"totp":\s*\{\s*"account_name":\s*true\s*\}/s);
  for (const nativePath of [
    "/admin/identities",
    "/self-service/login/api",
    "/self-service/settings/api",
    "/self-service/settings?flow=",
    "/sessions/whoami",
  ]) {
    assert.match(source, new RegExp(nativePath.replace(/[/?]/g, "\\$&")));
  }
  for (const contract of [
    "totp_secret_key",
    "auth.session.context",
    "operator_web",
    "attestation_status",
    "verified",
    "wrong_device",
    "wrong_identity",
    "cross_tenant",
    "aal1_not_aal2",
    "DELETE /admin/identities/",
  ]) {
    assert.match(source, new RegExp(contract.replace(/[/.]/g, "\\$&")));
  }
  assert.match(source, /async function deleteIdentity[\s\S]*admin\/identities/);
  assert.match(source, /finally\s*\{[\s\S]*deleteIdentity/);
  assert.match(source, /createHmac\("sha256"/);
  assert.match(source, /kratos_identity_id/);
  assert.match(source, /device_binding_secret/);
  assert.match(source, /--real-operator-only/);
  assert.match(source, /TestKratosHTTPResolver\.\*/);
  assert.match(source, /TestAdapterRequiresHMACReferenceHasherForValidEvidence/);
  assert.doesNotMatch(source, /ZAPNA_AUTHORITY_TEST_CLUSTER_URL/);
  assert.match(source, /unlinkSync\(envPath\)[\s\S]*Preserve the original setup failure/);
  assert.match(source, /"--wait", "--wait-timeout", "180"/);
  assert.match(source, /aal1Whoami\.status !== 403/);
  assert.match(source, /!\[401, 403\]\.includes\(result\.status\)/);
  assert.match(source, /"X-Kratos-Session": sessionToken/);
  assert.match(source, /record\.stderr\.trim\(\) \|\| record\.stdout\.trim\(\)/);
  assert.match(source, /record\.command.*failed with exit code/);
  assert.doesNotMatch(source, /`\$\{command\} \$\{args\.join\(" "\)\} failed with exit code/);
});

test("V2-026 retained operator fixture provisions and hands off one tenant-scoped store and outlet", async () => {
  const source = await readFile(harnessScript, "utf8");

  assert.match(source, /const storeID = retainOperator \? process\.env\.ZAPNA_V2026_OPERATOR_STORE_ID : randomUUID\(\)/);
  assert.match(source, /const outletID = retainOperator \? process\.env\.ZAPNA_V2026_OPERATOR_OUTLET_ID : randomUUID\(\)/);
  assert.match(source, /INSERT INTO store \(tenant_id, store_id, name, status\)/);
  assert.match(source, /INSERT INTO outlet \(tenant_id, store_id, outlet_id, name, status\)/);
  assert.match(source, /store_id: storeID/);
  assert.match(source, /outlet_id: outletID/);
});

test("V2-026 hosted retained fixture is parameterized for two distinct actors in one validated product database", async () => {
  const source = await readFile(harnessScript, "utf8");

  assert.match(source, /ZAPNA_V2026_OPERATOR_SEED_DATABASE_URL/);
  assert.match(source, /ZAPNA_V2026_EVIDENCE_ENV_FILE/);
  assert.match(source, /creator/);
  assert.match(source, /approver/);
  assert.match(source, /creatorActorID/);
  assert.match(source, /approverActorID/);
  assert.match(source, /creatorActorID === approverActorID/);
  assert.match(source, /tenant_member/);
  assert.match(source, /operator_web/);
  assert.match(source, /uploads\.stock_sheet\.enabled/);
  assert.match(source, /mapping\.suggestions\.enabled/);
  assert.match(source, /decodeURIComponent\(seedTarget\.username\) !== "zapna_v2029_test"/);
  assert.equal(
    [...source.matchAll(/retainOperator \? "zapna_v2029_test" : "zapna_core"/g)].length,
    2,
    "both hosted psql paths must use the existing application login role",
  );
  assert.doesNotMatch(source, /retainOperator \? "zapna_core_migrator"/);
  assert.equal(
    [...source.matchAll(/\.\.\.\(retainOperator \? \["-h", "127\.0\.0\.1"\] : \[\]\)/g)].length,
    2,
    "both hosted psql paths must force password-authenticated loopback TCP",
  );
  assert.doesNotMatch(source, /GRANT\s+(?:ALL|SELECT\s+ALL|USAGE\s+ON\s+(?:SCHEMA|SEQUENCE)|.*\bTO\s+zapna_core_runtime)/i);
  assert.doesNotMatch(source, /host_migrate_fixture/);
});

test("retained hosted fixture uses exact retry clauses and immutable database identity", async () => {
  const source = await readFile(harnessScript, "utf8");

  assert.match(source, /const \{ chmodSync, mkdirSync, writeFileSync \} = require\("node:fs"\)/);
  assert.match(source, /const \{ dirname \} = require\("node:path"\)/);
  assert.match(source, /ZAPNA_V2026_OPERATOR_RETRY/);
  assert.match(source, /ON CONFLICT \(actor_id\) DO UPDATE/);
  assert.match(source, /WHERE auth_actor_identity\.actor_type = 'tenant_member'/);
  assert.match(source, /ON CONFLICT DO NOTHING/);
  assert.match(source, /ON CONFLICT \(id\) DO UPDATE/);
  assert.match(source, /WHERE auth_device_binding\.actor_id = EXCLUDED\.actor_id/);
  assert.match(source, /ON CONFLICT \(tenant_id, store_id\) DO UPDATE/);
  assert.match(source, /ON CONFLICT \(tenant_id, store_id, outlet_id\) DO UPDATE/);
  assert.match(source, /capability_authority_violations/);
  assert.match(source, /source\s*<>\s*'tenant_membership'/);
  assert.match(source, /case_id IS NOT NULL/);
  assert.match(source, /expires_at <= statement_timestamp\(\)/);
  assert.match(source, /productPostgresContainerID/);
  assert.match(source, /\^\[a-f0-9\]\{64\}\$/);
  assert.doesNotMatch(source, /docker", \["exec"[\s\S]{0,300}productPostgresContainer\b/);
});

test("hosted handoffs are mode 0600 and command records redact private material", async () => {
  const source = await readFile(harnessScript, "utf8");

  assert.match(source, /mode:\s*0o600/);
  assert.match(source, /chmodSync\([^\n]+0o600\)/);
  assert.match(source, /sanitizeOutput/);
  assert.match(source, /session_token.*<redacted>/);
  assert.match(source, /device_binding_proof.*<redacted>/);
});

test("V2-026 disposable auth marker binds exact Docker labels, healthy state, and evidence-env digest", async () => {
  const module = await import("./v2-026-docker-evidence.ts");
  const root = await mkdtemp(join("/var/tmp", "v2-026-marker-test-"));
  const evidenceEnvPath = join(root, "docker-evidence.env");
  const markerPath = join(root, "disposable-auth-marker.json");
  const composeProject = "v2-026-operator-host";
  const resourceName = `${composeProject}-kratos-1`;
  try {
    await writeFile(evidenceEnvPath, "ZAPNA_V2026_EVIDENCE_ENV_FILE=/var/tmp/evidence\n", { mode: 0o600 });
    const marker = module.writeV2026DisposableAuthMarker({
      composeProject,
      resourceName,
      service: "kratos",
      evidenceEnvPath,
      markerPath,
      inspect: () => ({
        labels: {
          "com.docker.compose.project": composeProject,
          "com.docker.compose.service": "kratos",
          "com.docker.compose.container-number": "1"
        },
        state: { running: true, health: { status: "healthy" } }
      })
    });
    assert.deepEqual(marker.marker, module.V2026_DISPOSABLE_FIXTURE_MARKER);
    assert.equal(marker.compose_project, composeProject);
    assert.equal(marker.resource_name, resourceName);
    assert.equal(marker.service, "kratos");
    assert.match(marker.evidence_env_sha256, /^[a-f0-9]{64}$/);
    assert.equal(marker.evidence_env_path, evidenceEnvPath);
    assert.equal((await stat(markerPath)).mode & 0o777, 0o600);
    assert.deepEqual(JSON.parse(await readFile(markerPath, "utf8")), marker);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
});

test("V2-026 disposable auth marker refuses unknown resources, projects, and unhealthy containers", async () => {
  const module = await import("./v2-026-docker-evidence.ts");
  const root = await mkdtemp(join("/var/tmp", "v2-026-marker-invalid-"));
  const evidenceEnvPath = join(root, "docker-evidence.env");
  try {
    await writeFile(evidenceEnvPath, "fixture=disposable\n", { mode: 0o600 });
    const base = {
      composeProject: "v2-026-operator-host",
      resourceName: "v2-026-operator-host-kratos-1",
      service: "kratos",
      evidenceEnvPath,
      markerPath: join(root, "marker.json")
    };
    assert.throws(() => module.writeV2026DisposableAuthMarker({
      ...base,
      composeProject: "production-core",
      inspect: () => ({ labels: { "com.docker.compose.project": "production-core", "com.docker.compose.service": "kratos" }, state: { running: true, health: { status: "healthy" } } })
    }), /project|disposable|marker/i);
    assert.throws(() => module.writeV2026DisposableAuthMarker({
      ...base,
      inspect: () => ({ labels: { "com.docker.compose.project": base.composeProject, "com.docker.compose.service": "kratos" }, state: { running: false, health: { status: "healthy" } } })
    }), /running|healthy|marker/i);
    assert.throws(() => module.writeV2026DisposableAuthMarker({
      ...base,
      inspect: () => ({ labels: { "com.docker.compose.project": base.composeProject, "com.docker.compose.service": "kratos" }, state: { running: true, health: { status: "starting" } } })
    }), /running|healthy|marker/i);
    assert.throws(() => module.writeV2026DisposableAuthMarker({
      ...base,
      markerPath: join(tmpdir(), "v2-026-outside-marker.json")
    }), /var\/tmp|marker/i);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
});

test("V2-026 hosted seed output exposes only exact actor/device/capability/scope/guard facts", async () => {
  const source = await readFile(harnessScript, "utf8");

  assert.match(source, /verifyHostedAuthority/);
  assert.match(source, /authority_assertions/);
  assert.match(source, /creator_capabilities/);
  assert.match(source, /approver_capabilities/);
  assert.match(source, /wildcards/);
  assert.match(source, /upload_guards/);
  assert.match(source, /mapping_guards/);
  assert.match(source, /parser_guards/);
  assert.match(source, /parser_guard_values/);
  assert.match(source, /import_parser_guard_policy/);
  assert.match(source, /import\.parser\.enabled/);
  assert.match(source, /import\.parser\.xlsx\.enabled/);
  assert.match(source, /import\.parser\.safe_raw_values\.enabled/);
  assert.match(source, /import\.parser\.emergency_stop/);
  assert.match(source, /evidence_env_sha256/);
  assert.match(source, /V2026_DISPOSABLE_FIXTURE_MARKER/);
  assert.doesNotMatch(source, /console\.log\([^\n]*(session_token|device_binding_proof|totp_seed|reference_hmac_key)/i);
  assert.doesNotMatch(source, /authority_assertions[\s\S]{0,500}(session_token|device_binding_proof|totp_seed|reference_hmac_key)/i);
});

test("V2-026 Docker evidence CLI emits a non-production plan without starting Docker", () => {
  const result = spawnSync(process.execPath, ["--experimental-strip-types", harnessScript, "--plan-json", "--run-id", "cli-plan-026"], {
    cwd: repoRoot,
    encoding: "utf8",
  });

  assert.equal(result.status, 0, result.stderr);
  const output = JSON.parse(result.stdout);
  assert.equal(output.run_id, "cli-plan-026");
  assert.equal(output.production_readiness_replacement, false);
  assert.equal(output.stack.compose_file, "infra/v2-026-docker-evidence/compose.yaml");
  assert.equal(output.artifact_dir, "docs/release/production-readiness/v2-026/evidence/docker-emulation/cli-plan-026");
  assert.match(output.notice, /does not replace trusted staging evidence/i);
});

test("V2-026 Docker evidence env emits Kratos-compatible cipher secrets and per-run step-up keys", async () => {
  const module = await import("./v2-026-docker-evidence.ts");
  const tempDir = await mkdtemp(join(tmpdir(), "v2-026-docker-env-"));
  const envPath = join(tempDir, "docker-evidence.env");
  const secondEnvPath = join(tempDir, "docker-evidence-second.env");
  const realOperatorEnvPath = join(tempDir, "docker-evidence-real-operator.env");
  const hostOperatorEnvPath = join(tempDir, "docker-evidence-host-operator.env");

  try {
    module.createV2026DockerEvidenceEnv({ artifactDir: "unused", envPath });
    module.createV2026DockerEvidenceEnv({ artifactDir: "unused", envPath: secondEnvPath });
    module.createV2026DockerEvidenceEnv({
      artifactDir: "unused",
      envPath: realOperatorEnvPath,
      realOperatorOnly: true,
    });
    module.createV2026DockerEvidenceEnv({
      artifactDir: "unused",
      envPath: hostOperatorEnvPath,
      hostOperator: true,
    });
    const values = parseEnv(await readFile(envPath, "utf8"));
    const secondValues = parseEnv(await readFile(secondEnvPath, "utf8"));
    const realOperatorValues = parseEnv(await readFile(realOperatorEnvPath, "utf8"));
    const hostOperatorValues = parseEnv(await readFile(hostOperatorEnvPath, "utf8"));
    module.createV2026DockerEvidenceTLS(realOperatorValues.ZAPNA_V2026_TLS_DIR);

    assert.equal(values.ZAPNA_V2026_KRATOS_CIPHER_SECRET.length, 32);
    assert.equal(values.ZAPNA_V2026_KRATOS_COOKIE_SECRET.length, 32);
    const publicKeys = JSON.parse(values.ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON);
    const signingKey = JSON.parse(values.ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON);
    const secondSigningKey = JSON.parse(secondValues.ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON);

    assert.equal(signingKey.x, publicKeys[0].x);
    assert.equal(signingKey.x, deriveEd25519PublicX(signingKey.d));
    assert.notEqual(signingKey.d, secondSigningKey.d);
    assert.equal(values.ZAPNA_V2026_CORE_ENVIRONMENT, "ci");
    assert.equal(values.ZAPNA_V2026_CORE_MIGRATION_COMMAND, "up");
    assert.equal(realOperatorValues.ZAPNA_V2026_CORE_ENVIRONMENT, "local");
    assert.equal(realOperatorValues.ZAPNA_V2026_CORE_MIGRATION_COMMAND, "up-to 202607300026");
    assert.equal(hostOperatorValues.ZAPNA_V2026_CORE_ENVIRONMENT, "ci");
    assert.equal(hostOperatorValues.ZAPNA_V2026_CORE_MIGRATION_COMMAND, "up");
    const ca = new X509Certificate(await readFile(join(realOperatorValues.ZAPNA_V2026_TLS_DIR, "ca.pem")));
    const server = new X509Certificate(await readFile(join(realOperatorValues.ZAPNA_V2026_TLS_DIR, "server.pem")));
    assert.equal(ca.ca, true);
    assert.equal(server.checkHost("core.internal"), "core.internal");
    assert.equal(server.verify(ca.publicKey), true);
  } finally {
    await rm(tempDir, { recursive: true, force: true });
  }
});

test("V2-026 Docker Compose stack wires Kratos, Toxiproxy, OTel, k6, and core services", async () => {
  const compose = await readFile(composePath, "utf8");
  const coreDockerfile = await readFile(coreDockerfilePath, "utf8");

  for (const service of [
    "postgres:",
    "redis:",
    "kratos-migrate:",
    "kratos:",
    "toxiproxy:",
    "otel-collector:",
    "core-migrate:",
    "core:",
    "k6-rate-limit:",
  ]) {
    assert.match(compose, new RegExp(`\\n\\s{2}${service.replace("-", "\\-")}`));
  }
  assert.match(compose, /oryd\/kratos:/);
  assert.match(compose, /ghcr\.io\/shopify\/toxiproxy:/);
  assert.match(compose, /grafana\/k6:/);
  assert.match(compose, /otel\/opentelemetry-collector:/);
  assert.match(compose, /ZAPNA_CORE_KRATOS_PUBLIC_URL:\s*http:\/\/toxiproxy:18443/);
  assert.match(compose, /\$\$ZAPNA_V2026_CORE_MIGRATION_COMMAND/);
  assert.match(compose, /ZAPNA_CORE_ENVIRONMENT:\s*\$\{ZAPNA_V2026_CORE_ENVIRONMENT:-ci\}/);
  assert.match(compose, /ZAPNA_CORE_INTERNAL_TLS_CERT_FILE:\s*\/run\/v2-026-tls\/server\.pem/);
  assert.match(compose, /ZAPNA_CORE_INTERNAL_TLS_KEY_FILE:\s*\/run\/v2-026-tls\/server\.key/);
  assert.match(compose, /ZAPNA_CORE_INTERNAL_TLS_CLIENT_CA_FILE:\s*\/run\/v2-026-tls\/ca\.pem/);
  assert.match(compose, /\$\{ZAPNA_V2026_TLS_DIR:\?generated disposable TLS directory required\}:\/run\/v2-026-tls:ro/);
  assert.match(compose, /127\.0\.0\.1::18443/);
  assert.match(compose, /127\.0\.0\.1::18444/);
  assert.match(compose, /http:\/\/127\.0\.0\.1:4434\/health\/ready/);
  assert.match(compose, /http:\/\/127\.0\.0\.1:8080\/health/);
  assert.doesNotMatch(compose, /http:\/\/127\.0\.0\.1:8080\/v1\/health/);
  assert.doesNotMatch(compose, /kratos",\s*"health/);
  assert.match(coreDockerfile, /COPY --from=build \/src\/services\/core\/config\/api_rate_limit_policy\.v1\.json \/config\/api_rate_limit_policy\.v1\.json/);
});

test("V2-026 Docker evidence provisions the accepted V2-004 runtime and parser roles before migrations", async () => {
  const init = await readFile(postgresInitPath, "utf8");

  for (const role of [
    "zapna_core_owner",
    "zapna_core_migrator",
    "zapna_core_runtime",
    "zapna_import_parser_raw_executor",
    "zapna_import_parser_maintenance",
  ]) {
    assert.match(init, new RegExp(`CREATE ROLE ${role}`));
  }
  assert.match(init, /zapna_core_runtime NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT/);
  assert.match(init, /zapna_import_parser_raw_executor NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT/);
  assert.match(init, /zapna_import_parser_maintenance NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT/);
  assert.match(init, /GRANT zapna_core_runtime TO \$\{ZAPNA_V2026_CORE_USER\}/);
  assert.match(init, /CREATE ROLE \$\{ZAPNA_V2026_CORE_USER\} LOGIN PASSWORD .* NOCREATEROLE INHERIT/);
});

test("V2-026 k6 capacity script encodes pass/fail thresholds for every required flow", async () => {
  const k6Script = await readFile(k6RateLimitPath, "utf8");

  assert.match(k6Script, /thresholds:/);
  assert.match(k6Script, /expectedStatuses\(\{ min: 200, max: 499 \}, 503\)/);
  assert.match(k6Script, /http_req_failed.*rate<0\.01/s);
  assert.match(k6Script, /PRODUCTION_DURATION\s*=\s*"15m"/);
  assert.match(k6Script, /PRODUCTION_OTP_SENDS_PER_MINUTE\s*=\s*500/);
  assert.match(k6Script, /PRODUCTION_CHALLENGE_CREATES_PER_MINUTE\s*=\s*100/);
  assert.match(k6Script, /PRODUCTION_ADAPTER_CONTEXT_CHECKS_PER_MINUTE\s*=\s*200/);
  assert.match(k6Script, /otpThreshold:\s*PRODUCTION_OTP_SENDS_PER_MINUTE\s*\*\s*PRODUCTION_MINUTES/);
  assert.match(k6Script, /challengeThreshold:\s*PRODUCTION_CHALLENGE_CREATES_PER_MINUTE\s*\*\s*PRODUCTION_MINUTES/);
  assert.match(k6Script, /adapterThreshold:\s*PRODUCTION_ADAPTER_CONTEXT_CHECKS_PER_MINUTE\s*\*\s*PRODUCTION_MINUTES/);
  assert.match(k6Script, /ZAPNA_V2026_K6_EVIDENCE_LIMITED_SMOKE/);
  assert.match(k6Script, /evidence-limited/i);
  assert.match(k6Script, /if \(!isEvidenceLimitedSmoke\)/);
  assert.match(k6Script, /requires \$\{SMOKE_OVERRIDE_ENV\}=1/);
  assert.doesNotMatch(k6Script, /count>=500[^\d]/);
  assert.match(k6Script, /p\(95\)<500/);
  assert.match(k6Script, /\/v1\/auth\/otp\/send/);
  assert.match(k6Script, /\/v1\/auth\/step-up\/challenges/);
  assert.match(k6Script, /\/v1\/auth\/session\/context/);
  assert.match(k6Script, /identity_adapter_context:[\s\S]*"Idempotency-Key": idempotencyKey\("session-context"\)/);
  assert.doesNotMatch(k6Script, /baseURL\}\/health/);
  assert.doesNotMatch(k6Script, /\/v1\/health/);
});

test("V2-026 route registry migration seeds runtime auth routes for fail-closed startup", async () => {
  const migration = await readFile(routeRegistrySeedPath, "utf8");

  for (const route of [
    "/v1/auth/logout",
    "/v1/auth/logout-all",
    "/v1/auth/session/context",
    "/v1/auth/sessions",
    "/v1/auth/sessions/{session_id}",
    "/v1/auth/step-up/challenges",
    "/v1/auth/step-up/challenges/{challenge_id}/verify",
    "/v1/admin/auth-support-recovery/{case_id}/risk-unlock",
  ]) {
    assert.match(migration, new RegExp(route.replace(/[{}]/g, "\\$&")));
  }
  assert.match(migration, /api_route_version_force_upgrade_allowed_check/);
  assert.match(migration, /api_route_version_kill_switch_allowed_check/);
  assert.match(migration, /'\/v1\/auth\/logout', 'POST', 1, '1\.0\.0', 'active'/);
});

test("V2-026 OTel collector config accepts OTLP and exposes Prometheus/debug evidence", async () => {
  const config = await readFile(otelConfigPath, "utf8");

  assert.match(config, /receivers:\s*\n\s*otlp:/);
  assert.match(config, /endpoint: 0\.0\.0\.0:4317/);
  assert.match(config, /endpoint: 0\.0\.0\.0:4318/);
  assert.match(config, /prometheus:/);
  assert.match(config, /debug:/);
});

test("V2-026 Testcontainers probe does not expose unauthenticated Postgres", async () => {
  const probe = await readFile(testcontainersProbePath, "utf8");

  assert.doesNotMatch(probe, /POSTGRES_HOST_AUTH_METHOD/);
  assert.match(probe, /POSTGRES_PASSWORD/);
  assert.doesNotMatch(probe, /\.withExposedPorts\(5432\)/);
  assert.doesNotMatch(probe, /postgres\.getMappedPort\(5432\)/);
});

test("V2-026 Docker evidence source does not hard-code raw Indian phone fixtures", async () => {
  const sources = [
    await readFile(harnessScript, "utf8"),
    await readFile(k6RateLimitPath, "utf8"),
  ].join("\n");

  assert.doesNotMatch(sources, /\+91[0-9]{10}/);
  assert.doesNotMatch(sources, /Bearer docker-invalid-session/);
  assert.match(sources, /ZAPNA_V2026_E2E_PHONE_E164/);
  assert.match(sources, /ZAPNA_V2026_K6_PHONE_E164/);
  assert.match(sources, /ZAPNA_V2026_E2E_INVALID_BEARER/);
  assert.match(sources, /ZAPNA_V2026_K6_INVALID_BEARER/);
});

test("V2-026 Docker auth E2E sends idempotency keys for every mutating auth route", async () => {
  const source = await readFile(harnessScript, "utf8");

  assert.match(source, /"otp_send"[\s\S]*"Idempotency-Key": "docker-e2e-otp-" \+ unique/);
  assert.match(source, /"session_context"[\s\S]*"Idempotency-Key": "docker-e2e-session-context-" \+ unique/);
  assert.match(source, /"step_up_challenge"[\s\S]*"Idempotency-Key": "docker-e2e-step-up-" \+ unique/);
});

function parseEnv(content) {
  return Object.fromEntries(content
    .trim()
    .split(/\r?\n/)
    .map((line) => line.split("=", 2)));
}

function deriveEd25519PublicX(seedBase64URL) {
  const seed = Buffer.from(seedBase64URL, "base64url");
  const pkcs8Prefix = Buffer.from("302e020100300506032b657004220420", "hex");
  const privateKey = createPrivateKey({ key: Buffer.concat([pkcs8Prefix, seed]), format: "der", type: "pkcs8" });
  const publicDER = createPublicKey(privateKey).export({ format: "der", type: "spki" });
  return Buffer.from(publicDER).subarray(-32).toString("base64url");
}
