import assert from "node:assert/strict";
import { createPrivateKey, createPublicKey } from "node:crypto";
import { spawnSync } from "node:child_process";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const harnessScript = join(repoRoot, "scripts/launch/v2-026-docker-evidence.ts");
const composePath = join(repoRoot, "infra/v2-026-docker-evidence/compose.yaml");
const k6RateLimitPath = join(repoRoot, "infra/v2-026-docker-evidence/k6/v2-026-rate-limit-capacity.js");
const otelConfigPath = join(repoRoot, "infra/v2-026-docker-evidence/otel-collector-config.yaml");
const routeRegistrySeedPath = join(repoRoot, "services/core/migrations/202607020001_v2_026_route_registry_seed.sql");
const testcontainersProbePath = join(repoRoot, "scripts/launch/v2-026-testcontainers-probe.mjs");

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
  assert.match(plan.drills.find((drill) => drill.mode === "auth-e2e").command, /verify health, JWKS, OTP send, session context, and step-up challenge endpoints/);
  assert.match(plan.drills.find((drill) => drill.mode === "auth-provider-outage").command, /Toxiproxy/);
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

  try {
    module.createV2026DockerEvidenceEnv({ artifactDir: "unused", envPath });
    module.createV2026DockerEvidenceEnv({ artifactDir: "unused", envPath: secondEnvPath });
    const values = parseEnv(await readFile(envPath, "utf8"));
    const secondValues = parseEnv(await readFile(secondEnvPath, "utf8"));

    assert.equal(values.ZAPNA_V2026_KRATOS_CIPHER_SECRET.length, 32);
    assert.equal(values.ZAPNA_V2026_KRATOS_COOKIE_SECRET.length, 32);
    const publicKeys = JSON.parse(values.ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON);
    const signingKey = JSON.parse(values.ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON);
    const secondSigningKey = JSON.parse(secondValues.ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON);

    assert.equal(signingKey.x, publicKeys[0].x);
    assert.equal(signingKey.x, deriveEd25519PublicX(signingKey.d));
    assert.notEqual(signingKey.d, secondSigningKey.d);
  } finally {
    await rm(tempDir, { recursive: true, force: true });
  }
});

test("V2-026 Docker Compose stack wires Kratos, Toxiproxy, OTel, k6, and core services", async () => {
  const compose = await readFile(composePath, "utf8");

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
  assert.match(compose, /http:\/\/127\.0\.0\.1:4434\/health\/ready/);
  assert.match(compose, /http:\/\/127\.0\.0\.1:8080\/health/);
  assert.doesNotMatch(compose, /http:\/\/127\.0\.0\.1:8080\/v1\/health/);
  assert.doesNotMatch(compose, /kratos",\s*"health/);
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
