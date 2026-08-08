import { createHash, createPrivateKey, createPublicKey, randomBytes } from "node:crypto";
import { spawnSync } from "node:child_process";
import { chmodSync, lstatSync, mkdirSync, readFileSync, rmSync, unlinkSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const repoRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
const defaultRunID = () => `v2-026-docker-${new Date().toISOString().replace(/[^0-9TZ]/g, "").toLowerCase()}`;

export const V2026_DISPOSABLE_FIXTURE_MARKER = Object.freeze({
  schema_version: "v2-026.disposable-fixture.v1",
  synthetic: true,
});
export const V2026_DISPOSABLE_AUTH_MARKER = V2026_DISPOSABLE_FIXTURE_MARKER;

const disposableAuthProjectPattern = /^v2-026-operator-host(?:-[a-z0-9-]{1,32})?$/;
const disposableAuthServicePattern = /^(?:core|kratos|postgres)$/;
const disposableAuthIdentifierPattern = /^[a-z0-9][a-z0-9_.-]{0,127}$/;

const stackServices = [
  "postgres",
  "redis",
  "kratos-migrate",
  "kratos",
  "toxiproxy",
  "otel-collector",
  "core-migrate",
  "core",
  "k6-rate-limit",
];

const drillModes = [
  "auth-e2e",
  "auth-rate-limit-capacity",
  "auth-provider-outage",
  "auth-rollback",
];

const dockerDrillCommands = {
  "auth-e2e": "node inline drill: real Kratos identity, native password login, TOTP enrollment, AAL2 login, and V2-026 session context denials through the Docker core service",
  "auth-rate-limit-capacity": "docker compose run --rm k6-rate-limit",
  "auth-provider-outage": "node inline drill: disable and re-enable the kratos_admin Toxiproxy while proving core stays reachable",
  "auth-rollback": "docker exec postgres psql: verify seeded V2-026 disabled/shadow rollback action metadata remains present",
};

const tools = [
  {
    name: "Docker Compose",
    purpose: "Reproducible multi-service stack for core, Postgres, Redis, Kratos, Toxiproxy, OTel Collector, and k6.",
    source: "https://docs.docker.com/compose/",
  },
  {
    name: "Ory Kratos",
    purpose: "Real local identity/session runtime behind the Zapna Kratos adapter boundary.",
    source: "https://www.ory.com/docs/oel/kratos/quickstart",
  },
  {
    name: "Testcontainers",
    purpose: "Focused Docker dependency probe for real throwaway containers before running the Compose drill.",
    source: "https://testcontainers.com/",
  },
  {
    name: "k6",
    purpose: "Rate-limit capacity load script with explicit pass/fail thresholds.",
    source: "https://grafana.com/docs/k6/latest/using-k6/thresholds/",
  },
  {
    name: "Toxiproxy",
    purpose: "Deterministic provider outage and network failure controls for Kratos, Redis, KMS, OTP, and provider stand-ins.",
    source: "https://github.com/shopify/toxiproxy",
  },
  {
    name: "OpenTelemetry Collector",
    purpose: "Dockerized OTLP capture and Prometheus/debug telemetry evidence.",
    source: "https://opentelemetry.io/docs/collector/install/docker/",
  },
];

export function buildV2026DockerEvidencePlan({ runId = defaultRunID() } = {}) {
  const artifactDir = `docs/release/production-readiness/v2-026/evidence/docker-emulation/${runId}`;
  return {
    schema_version: "v2-026.docker-evidence-plan.v1",
    spec_id: "V2-026",
    run_id: runId,
    environment: "ephemeral-docker",
    production_readiness_replacement: false,
    notice: "Docker emulation exercises real containers and failure modes, but does not replace trusted staging evidence or independent approval.",
    artifact_dir: artifactDir,
    stack: {
      compose_file: "infra/v2-026-docker-evidence/compose.yaml",
      services: stackServices,
    },
    tools,
    drills: drillModes.map((mode) => ({
      mode,
      command: dockerDrillCommands[mode],
      artifact_dir: `${artifactDir}/${mode}`,
    })),
    commands: [
      "corepack pnpm launch:v2-026:testcontainers-probe",
      `docker compose -f infra/v2-026-docker-evidence/compose.yaml --project-name ${runId} up --build -d postgres redis toxiproxy otel-collector kratos-migrate kratos core-migrate core`,
      `docker compose -f infra/v2-026-docker-evidence/compose.yaml --project-name ${runId} run --rm k6-rate-limit`,
      dockerDrillCommands["auth-e2e"],
      dockerDrillCommands["auth-provider-outage"],
      dockerDrillCommands["auth-rollback"],
      "Push-Location services/core; go test ./internal/apiversioning ./internal/authstepup ./internal/db -run \"Integration|RLS|StartupRouteRegistryReconcile\" -count=1 -v; Pop-Location",
      `docker compose -f infra/v2-026-docker-evidence/compose.yaml --project-name ${runId} down -v --remove-orphans`,
    ],
  };
}

export function createV2026DockerEvidenceEnv({
  artifactDir,
  envPath = join(repoRoot, artifactDir, "docker-evidence.env"),
  realOperatorOnly = false,
  hostOperator = false,
}) {
  const tlsDir = join(dirname(envPath), "tls");
  const postgresPassword = token(24);
  const kratosCookieSecret = token(24);
  const kratosCipherSecret = token(24);
  const adminBearer = token(24);
  const authHmac = token(32);
  const stepUpKeys = createDockerEvidenceStepUpKeys();
  const testPhoneE164 = dockerEvidencePhoneE164();
  const invalidBearer = `Bearer ${token(18)}`;
  const content = [
    `ZAPNA_V2026_POSTGRES_PASSWORD=${postgresPassword}`,
    "ZAPNA_V2026_CORE_DB=zapna_core",
    "ZAPNA_V2026_CORE_USER=zapna_core",
    `ZAPNA_V2026_CORE_PASSWORD=${token(24)}`,
    "ZAPNA_V2026_KRATOS_DB=kratos",
    "ZAPNA_V2026_KRATOS_USER=kratos",
    `ZAPNA_V2026_KRATOS_PASSWORD=${token(24)}`,
    `ZAPNA_V2026_KRATOS_COOKIE_SECRET=${kratosCookieSecret}`,
    `ZAPNA_V2026_KRATOS_CIPHER_SECRET=${kratosCipherSecret}`,
    `ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256=${sha256(adminBearer)}`,
    `ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN=${token(24)}`,
    `ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET=${authHmac}`,
    `ZAPNA_V2026_CORE_ENVIRONMENT=${realOperatorOnly && !hostOperator ? "local" : "ci"}`,
    `ZAPNA_V2026_CORE_MIGRATION_COMMAND=${realOperatorOnly && !hostOperator ? "up-to 202607300026" : "up"}`,
    `ZAPNA_V2026_TLS_DIR=${tlsDir}`,
    "ZAPNA_CORE_STEP_UP_TOKEN_ISSUER=https://api.ephemeral-docker.zapna.test",
    `ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON=${JSON.stringify([stepUpKeys.publicKey])}`,
    `ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON=${JSON.stringify(stepUpKeys.signingKey)}`,
    `ZAPNA_V2026_E2E_PHONE_E164=${testPhoneE164}`,
    `ZAPNA_V2026_K6_PHONE_E164=${testPhoneE164}`,
    `ZAPNA_V2026_E2E_INVALID_BEARER=${invalidBearer}`,
    `ZAPNA_V2026_K6_INVALID_BEARER=${invalidBearer}`,
    "",
  ].join("\n");
  mkdirSync(dirname(envPath), { recursive: true });
  writeFileSync(envPath, content, { encoding: "utf8", mode: 0o600 });
  return envPath;
}

export function createV2026DockerEvidenceTLS(tlsDir) {
  rmSync(tlsDir, { recursive: true, force: true });
  mkdirSync(tlsDir, { recursive: true, mode: 0o700 });
  const caKey = join(tlsDir, "ca.key");
  const caCertificate = join(tlsDir, "ca.pem");
  const serverKey = join(tlsDir, "server.key");
  const serverRequest = join(tlsDir, "server.csr");
  const serverCertificate = join(tlsDir, "server.pem");
  const serverExtensions = join(tlsDir, "server.ext");
  try {
    writeFileSync(serverExtensions, [
      "basicConstraints=critical,CA:FALSE",
      "keyUsage=critical,digitalSignature,keyEncipherment",
      "extendedKeyUsage=serverAuth",
      "subjectAltName=DNS:core.internal",
      "",
    ].join("\n"), { encoding: "utf8", mode: 0o600 });
    runOpenSSL([
      "req", "-x509", "-newkey", "rsa:2048", "-nodes",
      "-keyout", caKey,
      "-out", caCertificate,
      "-subj", "/CN=Zapna V2-026 Disposable Test CA",
      "-days", "1",
      "-addext", "basicConstraints=critical,CA:TRUE",
      "-addext", "keyUsage=critical,keyCertSign,cRLSign",
    ]);
    runOpenSSL([
      "req", "-newkey", "rsa:2048", "-nodes",
      "-keyout", serverKey,
      "-out", serverRequest,
      "-subj", "/CN=core.internal",
      "-addext", "subjectAltName=DNS:core.internal",
    ]);
    runOpenSSL([
      "x509", "-req",
      "-in", serverRequest,
      "-CA", caCertificate,
      "-CAkey", caKey,
      "-CAcreateserial",
      "-out", serverCertificate,
      "-days", "1",
      "-extfile", serverExtensions,
    ]);
    chmodSync(caKey, 0o600);
    chmodSync(serverKey, 0o600);
    chmodSync(caCertificate, 0o600);
    chmodSync(serverCertificate, 0o600);
    unlinkSync(serverRequest);
    unlinkSync(serverExtensions);
    const serialPath = join(tlsDir, "ca.srl");
    try {
      unlinkSync(serialPath);
    } catch {
      // OpenSSL may choose a different serial filename; the whole directory is run-local.
    }
    return tlsDir;
  } catch (error) {
    rmSync(tlsDir, { recursive: true, force: true });
    throw error;
  }
}

function runOpenSSL(args) {
  const result = spawnSync("openssl", args, { encoding: "utf8" });
  if ((result.status ?? 1) !== 0) {
    throw new Error(`create disposable V2-026 TLS material failed with exit code ${result.status}`);
  }
}

export function runDockerEvidence({ runId = defaultRunID(), skipDown = false, skipLoad = false, realOperatorOnly = false, hostOperator = false } = {}) {
  const plan = buildV2026DockerEvidencePlan({ runId });
  const envPath = createV2026DockerEvidenceEnv({ artifactDir: plan.artifact_dir, realOperatorOnly, hostOperator });
  const compose = ["compose", "-f", "infra/v2-026-docker-evidence/compose.yaml", "--project-name", runId];
  let envValues;
  let tlsDir = "";
  try {
    envValues = readEnvFile(envPath);
    tlsDir = createV2026DockerEvidenceTLS(envValues.ZAPNA_V2026_TLS_DIR);
  } catch (error) {
    try {
      unlinkSync(envPath);
    } catch {
      // Preserve the original setup failure; the evidence directory is run-local.
    }
    if (tlsDir) {
      rmSync(tlsDir, { recursive: true, force: true });
    }
    throw error;
  }
  const env = { ...process.env, ...envValues, ZAPNA_V2026_EVIDENCE_ENV_FILE: envPath };
  const startedAt = new Date().toISOString();
  const commands = [];
  let downExitCode = 0;
  let realOperatorAuth = null;

  try {
    run("docker", [...compose, "up", "--build", "-d", "--wait", "--wait-timeout", "180", "postgres", "redis", "toxiproxy", "otel-collector", "kratos-migrate", "kratos", "core-migrate", "core"], { env, commands });
    if (!skipLoad && !realOperatorOnly && !hostOperator) {
      run("docker", [...compose, "run", "--rm", "k6-rate-limit"], { env, commands });
    }
    realOperatorAuth = runDockerDrills({ compose, env, commands, runId, realOperatorOnly, hostOperator });
    if (realOperatorOnly || hostOperator) {
      run("go", [
        "test", "./internal/authstepup",
        "-run", "^(TestKratosHTTPResolver.*|TestAdapterRequiresHMACReferenceHasherForValidEvidence|TestAdapterEvidenceKeepsRawKratosSessionTransient|TestDeriveZapnaSessionIDNeverContainsRawKratosSessionID|TestAdapterContextDeniedAuditDoesNotLeakRawKratosMaterial)$",
        "-count=1", "-v",
      ], {
        cwd: join(repoRoot, "services/core"),
        commands,
      });
    } else {
      const port = composeHostPort(compose, env, "postgres", "5432", commands);
      if (!port) {
        throw new Error("postgres compose port was not available");
      }
      run("go", [
        "test", "./internal/apiversioning", "./internal/authstepup", "./internal/db",
        "-run", "Integration|RLS|StartupRouteRegistryReconcile", "-count=1", "-v",
      ], {
        cwd: join(repoRoot, "services/core"),
        env: {
          ...env,
          ZAPNA_TEST_DATABASE_URL: `postgres://zapna_core:${envValues.ZAPNA_V2026_CORE_PASSWORD}@127.0.0.1:${port}/zapna_core?sslmode=disable`,
          ZAPNA_REQUIRE_INTEGRATION_DB: "1",
        },
        commands,
      });
    }
  } finally {
    if (!skipDown) {
      const downStartedAt = new Date().toISOString();
      const down = spawnSync("docker", [...compose, "down", "-v", "--remove-orphans"], { cwd: repoRoot, env, encoding: "utf8" });
      downExitCode = down.status ?? 1;
      commands.push({
        command: `docker ${[...compose, "down", "-v", "--remove-orphans"].join(" ")}`,
        exit_code: downExitCode,
        started_at: downStartedAt,
        ended_at: new Date().toISOString(),
        stdout: sanitizeOutput(down.stdout),
        stderr: sanitizeOutput(down.stderr),
      });
      try {
        unlinkSync(envPath);
      } catch (error) {
        if (downExitCode === 0) {
          downExitCode = 1;
        }
        commands.push({
          command: `remove generated docker evidence env ${envPath}`,
          exit_code: 1,
          started_at: new Date().toISOString(),
          ended_at: new Date().toISOString(),
          stdout: "",
          stderr: sanitizeOutput(error instanceof Error ? error.message : String(error)),
        });
      }
      rmSync(tlsDir, { recursive: true, force: true });
    }
  }
  if (downExitCode !== 0) {
    throw new Error(`docker compose down failed with exit code ${downExitCode}`);
  }
  const result = {
    schema_version: "v2-026.docker-evidence-result.v1",
    spec_id: "V2-026",
    run_id: runId,
    environment: "ephemeral-docker",
    result: "passed",
    production_readiness_replacement: false,
    started_at: startedAt,
    completed_at: new Date().toISOString(),
    commands,
    artifact_dir: plan.artifact_dir,
    tools: tools.map(({ name }) => name),
    real_operator_auth: realOperatorAuth,
  };
  writeArtifact(plan.artifact_dir, "docker-evidence-result.json", result);
  return result;
}

function runDockerDrills({ compose, env, commands, runId, realOperatorOnly, hostOperator }) {
  const corePort = composeHostPort(compose, env, "core", "8080", commands);
  const toxiproxyPort = composeHostPort(compose, env, "toxiproxy", "8474", commands);
  const kratosPublicPort = composeHostPort(compose, env, "toxiproxy", "18443", commands);
  const kratosAdminPort = composeHostPort(compose, env, "toxiproxy", "18444", commands);
  const postgresContainer = run("docker", [...compose, "ps", "-q", "postgres"], { env, commands }).stdout.trim();
  if (!postgresContainer) {
    throw new Error("postgres compose container was not available for real operator fixture");
  }
  const drillEnv = {
    ...env,
    ZAPNA_CORE_BASE_URL: `http://127.0.0.1:${corePort}`,
    ZAPNA_TOXIPROXY_BASE_URL: `http://127.0.0.1:${toxiproxyPort}`,
    ZAPNA_KRATOS_PUBLIC_BASE_URL: `http://127.0.0.1:${kratosPublicPort}`,
    ZAPNA_KRATOS_ADMIN_BASE_URL: `http://127.0.0.1:${kratosAdminPort}`,
    ZAPNA_V2026_COMPOSE_PROJECT_NAME: runId,
    ZAPNA_V2026_POSTGRES_CONTAINER_ID: postgresContainer,
    ...(hostOperator ? {
      ZAPNA_V2026_RETAIN_OPERATOR: "1",
      ZAPNA_V2026_OPERATOR_HANDOFF_PATH: process.env.ZAPNA_V2026_OPERATOR_HANDOFF_PATH ?? "",
      ZAPNA_V2026_CREATOR_HANDOFF_PATH: process.env.ZAPNA_V2026_CREATOR_HANDOFF_PATH ?? process.env.ZAPNA_V2026_OPERATOR_HANDOFF_PATH ?? "",
      ZAPNA_V2026_APPROVER_HANDOFF_PATH: process.env.ZAPNA_V2026_APPROVER_HANDOFF_PATH ?? "",
      ZAPNA_V2026_CREATOR_PROOF_STATE_PATH: process.env.ZAPNA_V2026_CREATOR_PROOF_STATE_PATH ?? "",
      ZAPNA_V2026_APPROVER_PROOF_STATE_PATH: process.env.ZAPNA_V2026_APPROVER_PROOF_STATE_PATH ?? "",
      ZAPNA_V2026_OPERATOR_SEED_DATABASE: process.env.ZAPNA_V2026_OPERATOR_SEED_DATABASE ?? "zapna_core",
      ZAPNA_V2026_OPERATOR_SEED_DATABASE_URL: process.env.ZAPNA_V2026_OPERATOR_SEED_DATABASE_URL ?? "",
    } : {}),
  };
  if (!realOperatorOnly && !hostOperator) {
    run(process.execPath, ["-e", dockerAuthE2EDrillScript()], { env: drillEnv, commands, displayCommand: "node inline-v2-026-auth-e2e-drill" });
  }
  const realOperatorRecord = run(process.execPath, ["-e", dockerRealOperatorAuthFixtureScript()], {
    env: drillEnv,
    commands,
    displayCommand: "node inline-v2-026-real-operator-auth-fixture",
  });
  if (!realOperatorOnly && !hostOperator) {
    run(process.execPath, ["-e", dockerProviderOutageDrillScript()], { env: drillEnv, commands, displayCommand: "node inline-v2-026-provider-outage-drill" });

    const rollbackResult = run("docker", [
      "exec",
      postgresContainer,
      "sh",
      "-c",
      `PGPASSWORD="$ZAPNA_V2026_CORE_PASSWORD" psql -U zapna_core -d zapna_core -tAc "SELECT COUNT(*) FROM auth_step_up_action WHERE owner_spec_id LIKE 'V2-026%' AND enabled = false AND enforcement_mode = 'shadow'"`,
    ], { env, commands });
    const rollbackRows = Number(rollbackResult.stdout.trim());
    if (!Number.isFinite(rollbackRows) || rollbackRows < 3) {
      throw new Error(`auth rollback drill found ${rollbackResult.stdout.trim() || "0"} V2-026 shadow rollback action rows`);
    }
  }
  const summary = JSON.parse(realOperatorRecord.stdout);
  if (summary.real_operator_session !== "passed" || summary.kratos_assurance_level !== "aal2") {
    throw new Error("real operator auth fixture did not produce accepted AAL2 evidence");
  }
  return summary;
}

/**
 * Inspect only the label/state fields needed to classify a disposable V2-026
 * resource.  `docker inspect` is deliberately formatted so environment
 * values and command configuration never enter a command record or error.
 */
export function inspectV2026DisposableAuthResource({
  composeProject,
  resourceName,
  service = "kratos",
  inspect = defaultInspectV2026DisposableAuthResource,
} = {}) {
  validateDisposableAuthTarget({ composeProject, resourceName, service });
  const observed = inspect(resourceName);
  return normalizeDisposableAuthInspection(observed, { composeProject, resourceName, service });
}

/**
 * Produce the V2-026-owned marker consumed by the operator-host composition.
 * The marker is refuse-to-overwrite, mode 0600, and records only a digest of
 * the already-created evidence environment file.
 */
export function writeV2026DisposableAuthMarker({
  composeProject = process.env.ZAPNA_V2026_AUTH_COMPOSE_PROJECT,
  resourceName = process.env.ZAPNA_V2026_AUTH_RESOURCE_NAME,
  service = process.env.ZAPNA_V2026_AUTH_SERVICE ?? "kratos",
  evidenceEnvPath = process.env.ZAPNA_V2026_EVIDENCE_ENV_FILE,
  markerPath = process.env.ZAPNA_V2026_AUTH_MARKER_PATH,
  inspect = defaultInspectV2026DisposableAuthResource,
} = {}) {
  const normalizedTarget = validateDisposableAuthTarget({ composeProject, resourceName, service });
  const normalizedEvidencePath = requireEvidenceEnvPath(evidenceEnvPath);
  const normalizedMarkerPath = requireDisposableMarkerPath(
    markerPath ?? `/var/tmp/${normalizedTarget.composeProject}-${normalizedTarget.service}-disposable-fixture.json`,
  );
  const observed = normalizeDisposableAuthInspection(inspect(normalizedTarget.resourceName), normalizedTarget);
  const evidenceEnvSHA256 = createHash("sha256").update(readFileSync(normalizedEvidencePath)).digest("hex");
  const marker = {
    marker: V2026_DISPOSABLE_FIXTURE_MARKER,
    compose_project: normalizedTarget.composeProject,
    resource_name: normalizedTarget.resourceName,
    service: normalizedTarget.service,
    evidence_env_path: normalizedEvidencePath,
    evidence_env_sha256: evidenceEnvSHA256,
    running: observed.running,
    healthy: observed.healthy,
    health_status: observed.health_status,
  };
  const serialized = `${JSON.stringify(marker)}\n`;
  const markerDirectory = dirname(normalizedMarkerPath);
  mkdirSync(markerDirectory, { recursive: true, mode: 0o700 });
  if (process.platform !== "win32") chmodSync(markerDirectory, 0o700);
  writeFileSync(normalizedMarkerPath, serialized, { encoding: "utf8", flag: "wx", mode: 0o600 });
  if (process.platform !== "win32") chmodSync(normalizedMarkerPath, 0o600);
  return marker;
}

export const createV2026DisposableAuthMarker = writeV2026DisposableAuthMarker;
export const produceV2026DisposableAuthMarker = writeV2026DisposableAuthMarker;
export const writeDisposableAuthMarker = writeV2026DisposableAuthMarker;

/** Validate a marker and prove it still binds the supplied evidence env file. */
export function validateV2026DisposableAuthMarker(record, {
  composeProject,
  resourceName,
  service = "kratos",
  evidenceEnvPath,
} = {}) {
  const target = validateDisposableAuthTarget({ composeProject, resourceName, service });
  const expectedEvidencePath = requireEvidenceEnvPath(evidenceEnvPath ?? record?.evidence_env_path);
  if (
    !record || typeof record !== "object" || Array.isArray(record) ||
    !exactMarker(record.marker, V2026_DISPOSABLE_FIXTURE_MARKER) ||
    record.compose_project !== target.composeProject ||
    record.resource_name !== target.resourceName ||
    record.service !== target.service ||
    record.evidence_env_path !== expectedEvidencePath ||
    !/^[a-f0-9]{64}$/.test(record.evidence_env_sha256 ?? "") ||
    record.running !== true || record.healthy !== true || record.health_status !== "healthy"
  ) throw new Error("V2-026 disposable auth marker is invalid");
  const actualDigest = createHash("sha256").update(readFileSync(expectedEvidencePath)).digest("hex");
  if (actualDigest !== record.evidence_env_sha256) throw new Error("V2-026 evidence environment digest changed");
  return record;
}

export function readV2026DisposableAuthMarker(markerPath, options = {}) {
  const path = requireDisposableMarkerPath(markerPath);
  let record;
  try {
    const info = lstatSync(path);
    if (!info.isFile() || (process.platform !== "win32" && (info.mode & 0o777) !== 0o600)) throw new Error("mode");
    record = JSON.parse(readFileSync(path, "utf8"));
  } catch {
    throw new Error("V2-026 disposable auth marker is unreadable");
  }
  return validateV2026DisposableAuthMarker(record, options);
}

function validateDisposableAuthTarget({ composeProject, resourceName, service }) {
  if (!disposableAuthProjectPattern.test(composeProject ?? "")) throw new Error("V2-026 disposable auth project is invalid");
  if (!disposableAuthServicePattern.test(service ?? "")) throw new Error("V2-026 disposable auth service is invalid");
  if (resourceName !== `${composeProject}-${service}-1` || !disposableAuthIdentifierPattern.test(resourceName ?? "")) throw new Error("V2-026 disposable auth resource is invalid");
  return { composeProject, resourceName, service };
}

function normalizeDisposableAuthInspection(observed, target) {
  const labels = observed?.labels ?? observed?.Config?.Labels;
  const state = observed?.state ?? observed?.State;
  const health = state?.health ?? state?.Health;
  const running = state?.running ?? state?.Running;
  const healthStatus = health?.status ?? health?.Status;
  if (
    !labels || labels["com.docker.compose.project"] !== target.composeProject ||
    labels["com.docker.compose.service"] !== target.service ||
    (labels["com.docker.compose.container-number"] !== undefined && labels["com.docker.compose.container-number"] !== "1") ||
    running !== true || healthStatus !== "healthy"
  ) throw new Error("V2-026 disposable auth resource is not the validated healthy container");
  return { running: true, healthy: true, health_status: "healthy" };
}

function defaultInspectV2026DisposableAuthResource(resourceName) {
  const result = spawnSync("docker", [
    "inspect",
    "--format",
    "{\"labels\":{{json .Config.Labels}},\"state\":{{json .State}}}",
    resourceName,
  ], { encoding: "utf8", maxBuffer: 256 * 1024 });
  if ((result.status ?? 1) !== 0) throw new Error("V2-026 disposable auth resource inspection failed");
  try {
    return JSON.parse(result.stdout);
  } catch {
    throw new Error("V2-026 disposable auth resource inspection failed");
  }
}

function requireEvidenceEnvPath(value) {
  if (typeof value !== "string" || value.trim() === "" || /[\u0000\r\n]/.test(value)) throw new Error("V2-026 evidence environment path is invalid");
  let info;
  try { info = lstatSync(value); } catch { throw new Error("V2-026 evidence environment file is unavailable"); }
  if (!info.isFile()) throw new Error("V2-026 evidence environment file is invalid");
  return value;
}

function requireDisposableMarkerPath(value) {
  if (typeof value !== "string" || value.trim() === "" || /[\u0000\r\n]/.test(value)) throw new Error("V2-026 disposable auth marker path is invalid");
  const normalized = value.replaceAll("\\", "/");
  const parts = normalized.split("/");
  if (!normalized.startsWith("/var/tmp/") || parts.includes("..")) throw new Error("V2-026 disposable auth marker path must be under /var/tmp");
  return value;
}

export function verifyHostedOperatorFixture({
  productPostgresContainerID = process.env.ZAPNA_V2026_OPERATOR_PRODUCT_POSTGRES_CONTAINER_ID,
  providerComposeProject = process.env.ZAPNA_V2026_PROVIDER_COMPOSE_PROJECT,
  seedDatabaseURL = process.env.ZAPNA_V2026_OPERATOR_SEED_DATABASE_URL,
  tenantID = process.env.ZAPNA_V2026_OPERATOR_TENANT_ID,
  storeID = process.env.ZAPNA_V2026_OPERATOR_STORE_ID,
  outletID = process.env.ZAPNA_V2026_OPERATOR_OUTLET_ID,
  creatorActorID = process.env.ZAPNA_V2026_CREATOR_ACTOR_ID,
  approverActorID = process.env.ZAPNA_V2026_APPROVER_ACTOR_ID,
  creatorDeviceID = process.env.ZAPNA_V2026_CREATOR_DEVICE_ID,
  approverDeviceID = process.env.ZAPNA_V2026_APPROVER_DEVICE_ID
} = {}) {
  if (
    !/^[a-f0-9]{64}$/.test(productPostgresContainerID ?? "") ||
    !/^zapna-v2-029-synthetic-[a-z0-9-]{8,63}$/.test(providerComposeProject ?? "")
  ) throw new Error("hosted operator fixture proof target is invalid");
  const ids = [
    tenantID, storeID, outletID, creatorActorID, approverActorID,
    creatorDeviceID, approverDeviceID
  ];
  if (
    ids.some((value) => !/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value ?? "")) ||
    creatorActorID === approverActorID ||
    creatorDeviceID === approverDeviceID
  ) throw new Error("hosted operator fixture proof identity is invalid");
  let seedTarget;
  try {
    seedTarget = new URL(seedDatabaseURL);
  } catch {
    throw new Error("hosted operator fixture proof database URL is invalid");
  }
  if (
    decodeURIComponent(seedTarget.username) !== "zapna_v2029_test" ||
    decodeURIComponent(seedTarget.password).length < 16 ||
    seedTarget.pathname !== "/zapna_v2029_test"
  ) throw new Error("hosted operator fixture proof database role is invalid");
  const commands = [];
  const env = process.env;
  inspectExactContainer({
    containerID: productPostgresContainerID,
    resourceName: `${providerComposeProject}-postgres-1`,
    composeProject: providerComposeProject,
    service: "postgres",
    env,
    commands,
    label: "fixture proof database"
  });
  const sql = "SELECT json_build_object(" +
    "'actors',(SELECT count(*) FROM auth_actor_identity WHERE actor_id IN ('" + creatorActorID + "'::uuid,'" + approverActorID + "'::uuid) AND actor_type='tenant_member' AND status='active')," +
    "'devices',(SELECT count(*) FROM auth_device_binding WHERE (id='" + creatorDeviceID + "'::uuid AND actor_id='" + creatorActorID + "'::uuid OR id='" + approverDeviceID + "'::uuid AND actor_id='" + approverActorID + "'::uuid) AND client_surface='operator_web' AND attestation_status='verified' AND status='active')," +
    "'creator_capabilities',(SELECT count(*) FROM auth_actor_capability WHERE actor_id='" + creatorActorID + "'::uuid AND tenant_id='" + tenantID + "'::uuid AND status='active')," +
    "'approver_capabilities',(SELECT count(*) FROM auth_actor_capability WHERE actor_id='" + approverActorID + "'::uuid AND tenant_id='" + tenantID + "'::uuid AND status='active')," +
    "'capability_authority_violations',(SELECT count(*) FROM auth_actor_capability WHERE actor_id IN ('" + creatorActorID + "'::uuid,'" + approverActorID + "'::uuid) AND tenant_id='" + tenantID + "'::uuid AND status='active' AND (source <> 'tenant_membership' OR case_id IS NOT NULL OR (expires_at IS NOT NULL AND expires_at <= statement_timestamp())))," +
    "'scope',(SELECT count(*) FROM store s JOIN outlet o ON o.tenant_id=s.tenant_id AND o.store_id=s.store_id WHERE s.tenant_id='" + tenantID + "'::uuid AND s.store_id='" + storeID + "'::uuid AND o.outlet_id='" + outletID + "'::uuid AND s.status='active' AND o.status='active')" +
    ")::text FROM (SELECT set_config('app.tenant_id','" + tenantID + "',true)) AS tenant_context";
  const proof = run("docker", [
    "exec",
    "-e", "PGPASSWORD",
    productPostgresContainerID,
    "psql",
    "-h", "127.0.0.1",
    "-U", "zapna_v2029_test",
    "-d", "zapna_v2029_test",
    "-v", "ON_ERROR_STOP=1",
    "-Atq",
    "-c", sql
  ], {
    env: { ...process.env, PGPASSWORD: decodeURIComponent(seedTarget.password) },
    commands
  });
  let facts;
  try {
    facts = JSON.parse(proof.stdout.trim());
  } catch {
    throw new Error("hosted operator fixture proof is invalid");
  }
  if (
    facts.actors !== 2 ||
    facts.devices !== 2 ||
    facts.creator_capabilities !== 22 ||
    facts.approver_capabilities !== 20 ||
    facts.capability_authority_violations !== 0 ||
    facts.scope !== 1
  ) throw new Error("hosted operator fixture proof is invalid");
  return { verified: true };
}

export function seedHostedOperator({
  runId,
  authComposeProject = process.env.ZAPNA_V2026_AUTH_COMPOSE_PROJECT ?? "v2-026-operator-host",
  corePort,
  productPostgresContainerID = process.env.ZAPNA_V2026_OPERATOR_PRODUCT_POSTGRES_CONTAINER_ID,
  providerComposeProject = process.env.ZAPNA_V2026_PROVIDER_COMPOSE_PROJECT,
  providerMarkerPath = process.env.ZAPNA_V2026_PROVIDER_MARKER_PATH,
  syntheticInstanceID = process.env.ZAPNA_V2026_SYNTHETIC_INSTANCE_ID,
  authResourceName = process.env.ZAPNA_V2026_AUTH_RESOURCE_NAME ?? `${authComposeProject}-kratos-1`,
  authResourceID = process.env.ZAPNA_V2026_AUTH_RESOURCE_ID,
  authCoreResourceName = process.env.ZAPNA_V2026_AUTH_CORE_RESOURCE_NAME,
  authCoreResourceID = process.env.ZAPNA_V2026_AUTH_CORE_RESOURCE_ID,
  authService = process.env.ZAPNA_V2026_AUTH_SERVICE ?? "kratos",
  authMarkerPath = process.env.ZAPNA_V2026_AUTH_MARKER_PATH ?? `/var/tmp/${authComposeProject}-kratos-disposable-fixture.json`,
  seedDatabaseURL = process.env.ZAPNA_V2026_OPERATOR_SEED_DATABASE_URL,
  tenantID = process.env.ZAPNA_V2026_OPERATOR_TENANT_ID,
  storeID = process.env.ZAPNA_V2026_OPERATOR_STORE_ID,
  outletID = process.env.ZAPNA_V2026_OPERATOR_OUTLET_ID,
  creatorActorID = process.env.ZAPNA_V2026_CREATOR_ACTOR_ID,
  approverActorID = process.env.ZAPNA_V2026_APPROVER_ACTOR_ID,
  creatorDeviceID = process.env.ZAPNA_V2026_CREATOR_DEVICE_ID,
  approverDeviceID = process.env.ZAPNA_V2026_APPROVER_DEVICE_ID,
  creatorHandoffPath = process.env.ZAPNA_V2026_CREATOR_HANDOFF_PATH,
  approverHandoffPath = process.env.ZAPNA_V2026_APPROVER_HANDOFF_PATH,
  creatorProofStatePath = process.env.ZAPNA_V2026_CREATOR_PROOF_STATE_PATH,
  approverProofStatePath = process.env.ZAPNA_V2026_APPROVER_PROOF_STATE_PATH,
  geminiConfigured = process.env.ZAPNA_V2026_GEMINI_CONFIGURED === "1",
  retryOperator = process.env.ZAPNA_V2026_OPERATOR_RETRY === "1"
} = {}) {
  if (!runId || !/^[a-z0-9][a-z0-9-]{2,62}$/.test(runId) || !/^[0-9]{2,5}$/.test(String(corePort ?? ""))) {
    throw new Error("hosted operator seed configuration is invalid");
  }
  if (!authComposeProject || !/^v2-026-operator-host(?:-[a-z0-9-]{1,32})?$/.test(authComposeProject)) throw new Error("hosted operator auth project marker is invalid");
  if (!productPostgresContainerID || !/^[a-f0-9]{64}$/.test(productPostgresContainerID)) throw new Error("hosted operator product database marker is invalid");
  if (!providerComposeProject || !/^zapna-v2-029-synthetic-[a-z0-9-]{8,63}$/.test(providerComposeProject)) throw new Error("hosted operator provider project marker is invalid");
  if (!authResourceID || !/^[a-f0-9]{64}$/.test(authResourceID) || !authCoreResourceID || !/^[a-f0-9]{64}$/.test(authCoreResourceID)) throw new Error("hosted operator auth resource identity is invalid");
  if (!authCoreResourceName || !authCoreResourceName.startsWith(`${authComposeProject}-core`)) throw new Error("hosted operator auth Core marker is invalid");
  if (!providerMarkerPath || !providerMarkerPath.replaceAll("\\", "/").startsWith("/var/tmp/") || !/^syn-[a-f0-9]{32}$/.test(syntheticInstanceID ?? "")) throw new Error("hosted operator provider authority marker is invalid");
  if (!seedDatabaseURL || !/^postgres(?:ql)?:\/\/[^\s]+\/zapna_v2029_test(?:\?|$)/.test(seedDatabaseURL)) throw new Error("hosted operator seed database URL is invalid");
  const seedTarget = new URL(seedDatabaseURL);
  if (decodeURIComponent(seedTarget.username) !== "zapna_v2029_test" || decodeURIComponent(seedTarget.password).length < 16) throw new Error("hosted operator seed role is invalid");
  const ids = [tenantID, storeID, outletID, creatorActorID, approverActorID, creatorDeviceID, approverDeviceID];
  if (ids.some((value) => !/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value ?? "")) || creatorActorID === approverActorID || creatorDeviceID === approverDeviceID) throw new Error("hosted operator actor fixture identity is invalid");
  for (const path of [creatorHandoffPath, approverHandoffPath, creatorProofStatePath, approverProofStatePath]) {
    if (!path || /[\r\n]/.test(path)) throw new Error("hosted operator private handoff path is invalid");
  }
  const plan = buildV2026DockerEvidencePlan({ runId });
  const envPath = process.env.ZAPNA_V2026_EVIDENCE_ENV_FILE ?? join(repoRoot, plan.artifact_dir, "docker-evidence.env");
  const envValues = readEnvFile(envPath);
  const env = { ...process.env, ...envValues, ZAPNA_V2026_EVIDENCE_ENV_FILE: envPath };
  const commands = [];
  const providerReport = JSON.parse(readFileSync(providerMarkerPath, "utf8"));
  if (providerReport.schema_version !== "v2-029.operator.v1" || providerReport.command !== "test-up" || providerReport.ok !== true || providerReport.synthetic_instance_id !== syntheticInstanceID || !Array.isArray(providerReport.failed_phase_ids) || providerReport.failed_phase_ids.length !== 0) throw new Error("hosted operator provider authority marker is invalid");
  inspectExactContainer({
    containerID: productPostgresContainerID,
    resourceName: `${providerComposeProject}-postgres-1`,
    composeProject: providerComposeProject,
    service: "postgres",
    env,
    commands,
    label: "product database"
  });
  const compose = ["compose", "-f", "infra/v2-026-docker-evidence/compose.yaml", "--project-name", authComposeProject];
  const toxiproxyPort = composeHostPort(compose, env, "toxiproxy", "8474", commands);
  const kratosPublicPort = composeHostPort(compose, env, "toxiproxy", "18443", commands);
  const kratosAdminPort = composeHostPort(compose, env, "toxiproxy", "18444", commands);
  const authPostgresContainer = run("docker", [...compose, "ps", "-q", "postgres"], { env, commands }).stdout.trim();
  if (!authPostgresContainer) throw new Error("hosted operator auth postgres container is unavailable");
  let authMarker;
  try {
    authMarker = readV2026DisposableAuthMarker(authMarkerPath, {
      composeProject: authComposeProject,
      resourceName: authResourceName,
      service: authService,
      evidenceEnvPath: envPath,
    });
  } catch (error) {
    if (error && typeof error === "object" && error.code === "ENOENT") throw error;
    try {
      authMarker = writeV2026DisposableAuthMarker({
        composeProject: authComposeProject,
        resourceName: authResourceName,
        service: authService,
        evidenceEnvPath: envPath,
        markerPath: authMarkerPath,
      });
    } catch (markerError) {
      throw markerError instanceof Error ? markerError : new Error("V2-026 disposable auth marker is invalid");
    }
  }
  inspectExactContainer({
    containerID: authCoreResourceID,
    resourceName: authCoreResourceName,
    composeProject: authComposeProject,
    service: "core",
    env,
    commands,
    label: "auth Core"
  });
  inspectExactContainer({
    containerID: authResourceID,
    resourceName: authResourceName,
    composeProject: authComposeProject,
    service: authService,
    env,
    commands,
    label: "auth resource"
  });
  const record = run(process.execPath, ["-e", dockerRealOperatorAuthFixtureScript()], {
    env: {
      ...env,
      ZAPNA_CORE_BASE_URL: `http://127.0.0.1:${corePort}`,
      ZAPNA_TOXIPROXY_BASE_URL: `http://127.0.0.1:${toxiproxyPort}`,
      ZAPNA_KRATOS_PUBLIC_BASE_URL: `http://127.0.0.1:${kratosPublicPort}`,
      ZAPNA_KRATOS_ADMIN_BASE_URL: `http://127.0.0.1:${kratosAdminPort}`,
      ZAPNA_V2026_COMPOSE_PROJECT_NAME: authComposeProject,
      ZAPNA_V2026_POSTGRES_CONTAINER_ID: productPostgresContainerID,
      ZAPNA_V2026_RETAIN_OPERATOR: "1",
      ZAPNA_V2026_OPERATOR_HANDOFF_PATH: creatorHandoffPath,
      ZAPNA_V2026_CREATOR_HANDOFF_PATH: creatorHandoffPath,
      ZAPNA_V2026_APPROVER_HANDOFF_PATH: approverHandoffPath,
      ZAPNA_V2026_CREATOR_PROOF_STATE_PATH: creatorProofStatePath,
      ZAPNA_V2026_APPROVER_PROOF_STATE_PATH: approverProofStatePath,
      ZAPNA_V2026_OPERATOR_SEED_DATABASE: "zapna_v2029_test",
      ZAPNA_V2026_OPERATOR_SEED_DATABASE_URL: seedDatabaseURL,
      ZAPNA_V2026_OPERATOR_TENANT_ID: tenantID,
      ZAPNA_V2026_OPERATOR_STORE_ID: storeID,
      ZAPNA_V2026_OPERATOR_OUTLET_ID: outletID,
      ZAPNA_V2026_CREATOR_ACTOR_ID: creatorActorID,
      ZAPNA_V2026_APPROVER_ACTOR_ID: approverActorID,
      ZAPNA_V2026_CREATOR_DEVICE_ID: creatorDeviceID,
      ZAPNA_V2026_APPROVER_DEVICE_ID: approverDeviceID,
      ZAPNA_V2026_GEMINI_CONFIGURED: geminiConfigured ? "1" : "0",
      ZAPNA_V2026_OPERATOR_RETRY: retryOperator ? "1" : "0"
    },
    commands,
    displayCommand: "node inline-v2-026-hosted-operator-seed",
  });
  const summary = JSON.parse(record.stdout);
  if (!summary || summary.real_operator_session !== "passed" || summary.kratos_assurance_level !== "aal2" || summary.actors?.creator?.actor_id !== creatorActorID || summary.actors?.approver?.actor_id !== approverActorID || summary.actors?.creator?.device_binding_id !== creatorDeviceID || summary.actors?.approver?.device_binding_id !== approverDeviceID || summary.tenant_id !== tenantID || summary.store_id !== storeID || summary.outlet_id !== outletID || summary.authority_assertions?.actors !== 2 || summary.authority_assertions?.devices !== 2 || summary.authority_assertions?.capability_authority_violations !== 0 || summary.authority_assertions?.wildcards !== 0 || summary.authority_assertions?.upload_guards !== 4 || summary.authority_assertions?.mapping_guards !== 4 || summary.authority_assertions?.parser_guards !== 4 || !exactMarker(summary.authority_assertions?.parser_guard_values, {
    "import.parser.enabled": true,
    "import.parser.xlsx.enabled": true,
    "import.parser.safe_raw_values.enabled": true,
    "import.parser.emergency_stop": false,
  }) || summary.authority_assertions?.creator_capability_count !== 22 || summary.authority_assertions?.approver_capability_count !== 20 || !Array.isArray(summary.authority_assertions?.creator_capability_set) || !Array.isArray(summary.authority_assertions?.approver_capability_set)) {
    throw new Error("hosted operator auth fixture did not prove exact authority facts");
  }
  return {
    ...summary,
    evidence_env_sha256: authMarker.evidence_env_sha256,
    auth_marker: {
      path: authMarkerPath,
      compose_project: authMarker.compose_project,
      resource_name: authMarker.resource_name,
      service: authMarker.service,
      evidence_env_sha256: authMarker.evidence_env_sha256,
    },
  };
}

function inspectExactContainer({
  containerID,
  resourceName,
  composeProject,
  service,
  env,
  commands,
  label
}) {
  if (!/^[a-f0-9]{64}$/.test(containerID ?? "")) {
    throw new Error(`hosted operator ${label} identity is invalid`);
  }
  const result = run("docker", [
    "inspect",
    "--format",
    "{\"id\":{{json .Id}},\"name\":{{json .Name}},\"labels\":{{json .Config.Labels}},\"state\":{{json .State}}}",
    containerID
  ], { env, commands });
  let observed;
  try {
    observed = JSON.parse(result.stdout);
  } catch {
    throw new Error(`hosted operator ${label} inspection is invalid`);
  }
  const health = observed?.state?.Health?.Status;
  if (
    observed?.id !== containerID ||
    observed?.name !== `/${resourceName}` ||
    observed?.labels?.["com.docker.compose.project"] !== composeProject ||
    observed?.labels?.["com.docker.compose.service"] !== service ||
    observed?.state?.Running !== true ||
    (health !== undefined && health !== "healthy")
  ) throw new Error(`hosted operator ${label} marker is invalid`);
  return observed;
}

function composeHostPort(compose, env, service, port, commands) {
  const result = run("docker", [...compose, "port", service, port], { env, commands });
  const match = result.stdout.trim().match(/:(\d+)$/);
  if (!match) {
    throw new Error(`${service}:${port} compose port was not available`);
  }
  return match[1];
}

function run(command, args, { cwd = repoRoot, env = process.env, commands, displayCommand = "" }) {
  const startedAt = new Date().toISOString();
  const result = spawnSync(command, args, { cwd, env, encoding: "utf8" });
  const record = {
    command: displayCommand || `${command} ${args.join(" ")}`,
    exit_code: result.status ?? 1,
    started_at: startedAt,
    ended_at: new Date().toISOString(),
    stdout: sanitizeOutput(result.stdout),
    stderr: sanitizeOutput(result.stderr),
  };
  commands.push(record);
  if ((result.status ?? 1) !== 0) {
    const failureOutput = record.stderr.trim() || record.stdout.trim();
    const failureDetail = failureOutput ? `: ${failureOutput.slice(-1000)}` : "";
    throw new Error(`${record.command} failed with exit code ${result.status}${failureDetail}`);
  }
  return record;
}

function dockerAuthE2EDrillScript() {
  return String.raw`
const baseURL = process.env.ZAPNA_CORE_BASE_URL;
const phoneE164 = process.env.ZAPNA_V2026_E2E_PHONE_E164;
const invalidBearer = process.env.ZAPNA_V2026_E2E_INVALID_BEARER;
if (!baseURL || !phoneE164 || !invalidBearer) {
  throw new Error("ZAPNA_CORE_BASE_URL, ZAPNA_V2026_E2E_PHONE_E164, and ZAPNA_V2026_E2E_INVALID_BEARER are required");
}
const checks = [];
const routeEvidence = (status) => status !== 404 && (status < 500 || status === 503);
async function expectRoute(name, path, init, inspect) {
  const response = await fetch(baseURL + path, init);
  const text = await response.text();
  if (!routeEvidence(response.status)) {
    throw new Error(name + " returned " + response.status + ": " + text.slice(0, 200));
  }
  if (inspect) {
    await inspect(response, text);
  }
  checks.push({ name, status: response.status });
}
const unique = Date.now() + "-" + Math.random().toString(16).slice(2);
await expectRoute("health", "/health", { method: "GET" });
await expectRoute("jwks", "/v1/auth/.well-known/jwks.json", { method: "GET" }, async (_response, text) => {
  const body = JSON.parse(text);
  if (!Array.isArray(body.keys) || body.keys.length < 1) {
    throw new Error("JWKS did not publish a verification key");
  }
});
await expectRoute("otp_send", "/v1/auth/otp/send", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    "Idempotency-Key": "docker-e2e-otp-" + unique,
  },
  body: JSON.stringify({
    phone_e164: phoneE164,
    purpose: "login",
    tenant_hint: "tenant-public-hint",
    register_if_missing: false,
    client_surface: "customer_app",
  }),
});
await expectRoute("session_context", "/v1/auth/session/context", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    Authorization: invalidBearer,
    "Idempotency-Key": "docker-e2e-session-context-" + unique,
  },
  body: JSON.stringify({
    client_surface: "customer_app",
    device_binding_proof: "opaque-client-proof",
  }),
});
await expectRoute("step_up_challenge", "/v1/auth/step-up/challenges", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    Authorization: invalidBearer,
    "Idempotency-Key": "docker-e2e-step-up-" + unique,
  },
  body: JSON.stringify({
    action_key: "session_logout_all",
    target_type: "actor",
    target_id: "customer:v2-026-docker",
    case_id: null,
    device_binding_proof: "opaque-client-proof",
  }),
});
console.log(JSON.stringify({ drill: "auth-e2e", checks }));
`;
}

function dockerRealOperatorAuthFixtureScript() {
  return String.raw`
const { createHmac, randomBytes, randomUUID } = require("node:crypto");
const { spawnSync } = require("node:child_process");
const { chmodSync, mkdirSync, writeFileSync } = require("node:fs");
const { dirname } = require("node:path");

const publicURL = process.env.ZAPNA_KRATOS_PUBLIC_BASE_URL;
const adminURL = process.env.ZAPNA_KRATOS_ADMIN_BASE_URL;
const coreURL = process.env.ZAPNA_CORE_BASE_URL;
const postgresContainer = process.env.ZAPNA_V2026_POSTGRES_CONTAINER_ID;
const referenceKey = process.env.ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET;
const retainOperator = process.env.ZAPNA_V2026_RETAIN_OPERATOR === "1";
const retryOperator = retainOperator && process.env.ZAPNA_V2026_OPERATOR_RETRY === "1";
const handoffPath = process.env.ZAPNA_V2026_OPERATOR_HANDOFF_PATH;
const creatorHandoffPath = process.env.ZAPNA_V2026_CREATOR_HANDOFF_PATH || handoffPath;
const approverHandoffPath = process.env.ZAPNA_V2026_APPROVER_HANDOFF_PATH;
const creatorProofStatePath = process.env.ZAPNA_V2026_CREATOR_PROOF_STATE_PATH;
const approverProofStatePath = process.env.ZAPNA_V2026_APPROVER_PROOF_STATE_PATH;
const seedDatabaseURL = process.env.ZAPNA_V2026_OPERATOR_SEED_DATABASE_URL || "";
const seedDatabase = process.env.ZAPNA_V2026_OPERATOR_SEED_DATABASE || (retainOperator ? "zapna_core" : "zapna_core");
const seedDatabasePassword = retainOperator && seedDatabaseURL ? decodeURIComponent(new URL(seedDatabaseURL).password) : "";
for (const [name, value] of Object.entries({ publicURL, adminURL, coreURL, postgresContainer, referenceKey })) {
  if (!value) throw new Error("real operator auth fixture missing " + name);
}
if (retainOperator && (!creatorHandoffPath || !approverHandoffPath || !creatorProofStatePath || !approverProofStatePath)) throw new Error("real operator auth fixture missing actor handoff paths");
if (retainOperator && seedDatabaseURL && !seedDatabaseURL.includes("/" + seedDatabase)) throw new Error("real operator auth fixture seed database target is invalid");
if (retainOperator && !/^[a-f0-9]{64}$/.test(postgresContainer)) throw new Error("real operator auth fixture Postgres identity is invalid");

const identities = [];
const seededActors = [];
const tenantID = retainOperator ? process.env.ZAPNA_V2026_OPERATOR_TENANT_ID : randomUUID();
const storeID = retainOperator ? process.env.ZAPNA_V2026_OPERATOR_STORE_ID : randomUUID();
const outletID = retainOperator ? process.env.ZAPNA_V2026_OPERATOR_OUTLET_ID : randomUUID();
const actorID = randomUUID();
const deviceID = randomUUID();
const deviceSecret = randomBytes(32).toString("base64url");
const creatorActorID = retainOperator ? process.env.ZAPNA_V2026_CREATOR_ACTOR_ID : randomUUID();
const approverActorID = retainOperator ? process.env.ZAPNA_V2026_APPROVER_ACTOR_ID : randomUUID();
if (creatorActorID === approverActorID) throw new Error("creator and approver actor IDs must be distinct");
if (retainOperator) {
  for (const [value, stage] of [[tenantID, "tenant_id"], [storeID, "store_id"], [outletID, "outlet_id"], [creatorActorID, "creator_actor_id"], [approverActorID, "approver_actor_id"]]) assertUUID(value, stage);
}
const password = "V2-026!" + randomBytes(24).toString("base64url");
const operatorCapabilities = [
  "auth.session.context",
  "upload.request",
  "upload.finalize.request",
  "upload.metadata_read",
  "import.parser.parse.start",
  "import.parser.parse.read",
  "mapping.run.create",
  "mapping.run.read",
  "mapping.suggestion.review",
  "mapping.profile.create",
  "mapping.profile.read",
  "catalog.import.run.create",
  "catalog.import.run.read",
  "catalog.import.validate",
  "catalog.import.decision.write",
  "catalog.import.approve",
  "catalog.import.apply",
  "catalog.import.repair",
  "commercial.configuration.read",
  "commercial.configuration.activate",
];
const ownerCapabilities = [...operatorCapabilities, "mapping.profile.activate", "mapping.profile.revoke"];

function safeFailure(stage, status) {
  throw new Error("real operator auth fixture " + stage + " failed" + (status ? " with status " + status : ""));
}

async function requestJSON(stage, url, init = {}, expectedOK = true) {
  let response;
  try {
    response = await fetch(url, init);
  } catch {
    safeFailure(stage);
  }
  let body = {};
  try {
    const text = await response.text();
    body = text ? JSON.parse(text) : {};
  } catch {
    if (response.ok) safeFailure(stage + "_json", response.status);
  }
  if (expectedOK && !response.ok) safeFailure(stage, response.status);
  return { status: response.status, ok: response.ok, body };
}

function jsonHeaders(sessionToken = "") {
  const headers = { "Accept": "application/json", "Content-Type": "application/json" };
  if (sessionToken) headers["X-Session-Token"] = sessionToken;
  return headers;
}

async function createIdentity(metadata) {
  const email = "operator-" + randomBytes(10).toString("hex") + "@zapna.test";
  const created = await requestJSON("create_identity", adminURL + "/admin/identities", {
    method: "POST",
    headers: jsonHeaders(),
    body: JSON.stringify({
      schema_id: "zapna-docker-evidence",
      state: "active",
      traits: { email },
      metadata_public: metadata,
      credentials: { password: { config: { password } } },
    }),
  });
  if (typeof created.body.id !== "string" || !created.body.id) safeFailure("create_identity_shape");
  identities.push(created.body.id);
  return { id: created.body.id, email };
}

async function passwordLogin(identity) {
  const flow = await requestJSON("password_login_initialize", publicURL + "/self-service/login/api");
  if (typeof flow.body.id !== "string" || !flow.body.id) safeFailure("password_login_flow_shape");
  const completed = await requestJSON("password_login_complete", publicURL + "/self-service/login?flow=" + encodeURIComponent(flow.body.id), {
    method: "POST",
    headers: jsonHeaders(),
    body: JSON.stringify({ method: "password", identifier: identity.email, password }),
  });
  if (typeof completed.body.session_token !== "string" || !completed.body.session_token) {
    safeFailure("password_login_session_shape");
  }
  return completed.body.session_token;
}

function totpSecretFromFlow(flow) {
  const nodes = flow && flow.ui && Array.isArray(flow.ui.nodes) ? flow.ui.nodes : [];
  const node = nodes.find((candidate) => candidate && candidate.attributes && candidate.attributes.id === "totp_secret_key");
  const secret = node && node.attributes && node.attributes.text && node.attributes.text.context
    ? node.attributes.text.context.secret
    : "";
  if (typeof secret !== "string" || !secret) safeFailure("totp_secret_key");
  return secret;
}

function decodeBase32(value) {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  const normalized = value.toUpperCase().replace(/[^A-Z2-7]/g, "");
  let bits = "";
  for (const char of normalized) {
    const index = alphabet.indexOf(char);
    if (index < 0) safeFailure("totp_secret_encoding");
    bits += index.toString(2).padStart(5, "0");
  }
  const bytes = [];
  for (let offset = 0; offset + 8 <= bits.length; offset += 8) {
    bytes.push(Number.parseInt(bits.slice(offset, offset + 8), 2));
  }
  return Buffer.from(bytes);
}

function currentTOTP(secret, unixSeconds = Math.floor(Date.now() / 1000)) {
  const counter = Math.floor(unixSeconds / 30);
  const message = Buffer.alloc(8);
  message.writeBigUInt64BE(BigInt(counter));
  const digest = createHmac("sha1", decodeBase32(secret)).update(message).digest();
  const offset = digest[digest.length - 1] & 0x0f;
  const binary = ((digest[offset] & 0x7f) << 24)
    | (digest[offset + 1] << 16)
    | (digest[offset + 2] << 8)
    | digest[offset + 3];
  return String(binary % 1000000).padStart(6, "0");
}

async function elevateToAAL2(sessionToken, secret) {
  const flow = await requestJSON("aal2_login_initialize", publicURL + "/self-service/login/api?aal=aal2", {
    headers: { "Accept": "application/json", "X-Session-Token": sessionToken },
  });
  const completed = await requestJSON("aal2_login_complete", publicURL + "/self-service/login?flow=" + encodeURIComponent(flow.body.id), {
    method: "POST",
    headers: jsonHeaders(sessionToken),
    body: JSON.stringify({ method: "totp", totp_code: currentTOTP(secret) }),
  });
  return typeof completed.body.session_token === "string" && completed.body.session_token
    ? completed.body.session_token
    : sessionToken;
}

async function whoami(stage, sessionToken, expectedOK = true) {
  return (await requestJSON(stage, publicURL + "/sessions/whoami", {
    headers: { "Accept": "application/json", "X-Session-Token": sessionToken },
  }, expectedOK)).body;
}

function referenceDigest(kind, value) {
  return createHmac("sha256", referenceKey).update(kind + "\x00" + value).digest("hex");
}

function assertUUID(value, stage) {
  if (!/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value)) {
    safeFailure(stage);
  }
  return value;
}

function runPSQL(stage, sql) {
  const result = spawnSync("docker", [
    "exec",
    ...(retainOperator ? ["-e", "PGPASSWORD"] : []),
    postgresContainer,
    "psql",
    ...(retainOperator ? ["-h", "127.0.0.1"] : []),
    "-U",
    retainOperator ? "zapna_v2029_test" : "zapna_core",
    "-d",
    seedDatabase,
    "-v",
    "ON_ERROR_STOP=1",
    "-c",
    sql,
  ], { encoding: "utf8", env: retainOperator ? { ...process.env, PGPASSWORD: seedDatabasePassword } : process.env });
  if ((result.status ?? 1) !== 0) safeFailure(stage);
  return result.stdout;
}

function runPSQLScalar(stage, sql) {
  const result = spawnSync("docker", [
    "exec",
    ...(retainOperator ? ["-e", "PGPASSWORD"] : []),
    postgresContainer,
    "psql",
    ...(retainOperator ? ["-h", "127.0.0.1"] : []),
    "-U",
    retainOperator ? "zapna_v2029_test" : "zapna_core",
    "-d",
    seedDatabase,
    "-v",
    "ON_ERROR_STOP=1",
    "-Atq",
    "-c",
    sql,
  ], { encoding: "utf8", env: retainOperator ? { ...process.env, PGPASSWORD: seedDatabasePassword } : process.env });
  if ((result.status ?? 1) !== 0) safeFailure(stage);
  return result.stdout.trim();
}

function seedActor(identityID, seededActorID, seededTenantID, seededDeviceID, seededDeviceSecret, capabilities) {
  for (const [value, stage] of [
    [seededActorID, "actor_id"],
    [seededTenantID, "tenant_id"],
    [seededDeviceID, "device_id"],
  ]) assertUUID(value, stage);
  const identityHash = referenceDigest("kratos_identity_id", identityID);
  const deviceHash = referenceDigest("device_binding_secret", seededDeviceID + "\x00" + seededDeviceSecret);
  const actorConflict = retryOperator
    ? " ON CONFLICT (actor_id) DO UPDATE SET kratos_identity_id_hash = EXCLUDED.kratos_identity_id_hash, actor_type = EXCLUDED.actor_type, status = EXCLUDED.status, updated_at = statement_timestamp() WHERE auth_actor_identity.actor_type = 'tenant_member'"
    : "";
  const capabilityConflict = retryOperator ? " ON CONFLICT DO NOTHING" : "";
  const deviceConflict = retryOperator
    ? " ON CONFLICT (id) DO UPDATE SET actor_id = EXCLUDED.actor_id, client_surface = EXCLUDED.client_surface, binding_secret_hash = EXCLUDED.binding_secret_hash, attestation_status = EXCLUDED.attestation_status, app_version = EXCLUDED.app_version, runtime_version = EXCLUDED.runtime_version, status = EXCLUDED.status, last_seen_at = EXCLUDED.last_seen_at WHERE auth_device_binding.actor_id = EXCLUDED.actor_id"
    : "";
  const sql = [
    "BEGIN",
    "INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status) VALUES ('" + seededActorID + "'::uuid, decode('" + identityHash + "', 'hex'), 'tenant_member', 'active')" + actorConflict,
    "SELECT set_config('app.tenant_id', '" + seededTenantID + "', true)",
    "INSERT INTO auth_actor_capability (actor_id, tenant_id, capability, source, status) VALUES " + capabilities.map((capability) => "('" + seededActorID + "'::uuid, '" + seededTenantID + "'::uuid, '" + capability + "', 'tenant_membership', 'active')").join(",") + capabilityConflict,
    "INSERT INTO auth_device_binding (id, actor_id, client_surface, binding_secret_hash, attestation_status, app_version, runtime_version, status, last_seen_at) VALUES ('" + seededDeviceID + "'::uuid, '" + seededActorID + "'::uuid, 'operator_web', decode('" + deviceHash + "', 'hex'), 'verified', 'fixture', 'fixture', 'active', now())" + deviceConflict,
    "COMMIT",
  ].join(";\n") + ";";
  runPSQL("seed_operator", sql);
  seededActors.push({ actorID: seededActorID, tenantID: seededTenantID });
}

function seedOperatorScope() {
  const storeConflict = retryOperator
    ? " ON CONFLICT (tenant_id, store_id) DO UPDATE SET name = EXCLUDED.name, status = EXCLUDED.status, updated_at = statement_timestamp()"
    : "";
  const outletConflict = retryOperator
    ? " ON CONFLICT (tenant_id, store_id, outlet_id) DO UPDATE SET name = EXCLUDED.name, status = EXCLUDED.status, updated_at = statement_timestamp()"
    : "";
  const sql = [
    "BEGIN",
    "SELECT set_config('app.tenant_id', '" + tenantID + "', true)",
    "INSERT INTO store (tenant_id, store_id, name, status) VALUES ('" + tenantID + "'::uuid, '" + storeID + "'::uuid, 'Operator fixture store', 'active')" + storeConflict,
    "INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status) VALUES ('" + tenantID + "'::uuid, '" + storeID + "'::uuid, '" + outletID + "'::uuid, 'Operator fixture outlet', 'active')" + outletConflict,
    "INSERT INTO upload_guard_policy (tenant_id, store_id, outlet_id, guard_key, enabled, updated_by_actor_id) VALUES " + [
      ["uploads.stock_sheet.enabled", "true"],
      ["uploads.fresh_produce_sheet.enabled", "true"],
      ["uploads.scan.enforce", "true"],
      ["uploads.emergency_pause", "false"]
    ].map(([key, enabled]) => "('" + tenantID + "'::uuid, '" + storeID + "'::uuid, '" + outletID + "'::uuid, '" + key + "', " + enabled + ", '" + (retainOperator ? creatorActorID : actorID) + "'::uuid)").join(",") + " ON CONFLICT (tenant_id, store_id, outlet_id, guard_key) DO UPDATE SET enabled = EXCLUDED.enabled, updated_by_actor_id = EXCLUDED.updated_by_actor_id, updated_at = statement_timestamp()",
    "INSERT INTO mapping_guard_policy (tenant_id, store_id, outlet_id, guard_key, enabled, updated_by_actor_id) VALUES " + [
      ["mapping.suggestions.enabled", "true"],
      ["mapping.profile.activation.enabled", "true"],
      ["mapping.emergency_stop", "false"],
      ["mapping.gemini.enabled", process.env.ZAPNA_V2026_GEMINI_CONFIGURED === "1" ? "true" : "false"]
    ].map(([key, enabled]) => "('" + tenantID + "'::uuid, '" + storeID + "'::uuid, '" + outletID + "'::uuid, '" + key + "', " + enabled + ", '" + (retainOperator ? creatorActorID : actorID) + "'::uuid)").join(",") + " ON CONFLICT (tenant_id, store_id, outlet_id, guard_key) DO UPDATE SET enabled = EXCLUDED.enabled, updated_by_actor_id = EXCLUDED.updated_by_actor_id, updated_at = statement_timestamp()",
    "INSERT INTO import_parser_guard_policy (tenant_id, store_id, outlet_id, guard_key, enabled, updated_by_actor_id) VALUES " + [
      ["import.parser.enabled", "true"],
      ["import.parser.xlsx.enabled", "true"],
      ["import.parser.safe_raw_values.enabled", "true"],
      ["import.parser.emergency_stop", "false"]
    ].map(([key, enabled]) => "('" + tenantID + "'::uuid, '" + storeID + "'::uuid, '" + outletID + "'::uuid, '" + key + "', " + enabled + ", '" + (retainOperator ? creatorActorID : actorID) + "')").join(",") + " ON CONFLICT (tenant_id, store_id, outlet_id, guard_key) DO UPDATE SET enabled = EXCLUDED.enabled, updated_by_actor_id = EXCLUDED.updated_by_actor_id, updated_at = statement_timestamp()",
    "COMMIT",
  ].join(";\n") + ";";
  runPSQL("seed_operator_scope", sql);
}

function canonicalObjectJSON(value) {
  if (!value || typeof value !== "object" || Array.isArray(value)) return "{}";
  return JSON.stringify(Object.fromEntries(Object.keys(value).sort().map((key) => [key, value[key]])));
}

function verifyHostedAuthority(creator, approver) {
  const geminiEnabled = process.env.ZAPNA_V2026_GEMINI_CONFIGURED === "1";
  const expectedUploadGuards = {
    "uploads.stock_sheet.enabled": true,
    "uploads.fresh_produce_sheet.enabled": true,
    "uploads.scan.enforce": true,
    "uploads.emergency_pause": false,
  };
  const expectedMappingGuards = {
    "mapping.suggestions.enabled": true,
    "mapping.profile.activation.enabled": true,
    "mapping.emergency_stop": false,
    "mapping.gemini.enabled": geminiEnabled,
  };
  const expectedParserGuards = {
    "import.parser.enabled": true,
    "import.parser.xlsx.enabled": true,
    "import.parser.safe_raw_values.enabled": true,
    "import.parser.emergency_stop": false,
  };
  const sql = "SELECT json_build_object(" +
    "'actors',(SELECT count(*) FROM auth_actor_identity WHERE actor_id IN ('" + creator.actor_id + "'::uuid,'" + approver.actor_id + "'::uuid) AND actor_type='tenant_member' AND status='active')," +
    "'devices',(SELECT count(*) FROM auth_device_binding WHERE id IN ('" + creator.device_binding_id + "'::uuid,'" + approver.device_binding_id + "'::uuid) AND actor_id IN ('" + creator.actor_id + "'::uuid,'" + approver.actor_id + "'::uuid) AND client_surface='operator_web' AND attestation_status='verified' AND status='active')," +
    "'actor_device_pairs',(SELECT count(*) FROM auth_device_binding d WHERE d.id IN ('" + creator.device_binding_id + "'::uuid,'" + approver.device_binding_id + "'::uuid) AND d.actor_id IN ('" + creator.actor_id + "'::uuid,'" + approver.actor_id + "'::uuid) AND d.client_surface='operator_web' AND d.attestation_status='verified' AND d.status='active' AND EXISTS (SELECT 1 FROM auth_actor_identity a WHERE a.actor_id=d.actor_id AND a.actor_type='tenant_member' AND a.status='active'))," +
    "'creator_capabilities',(SELECT COALESCE(json_agg(capability ORDER BY capability),'[]'::json) FROM auth_actor_capability WHERE actor_id='" + creator.actor_id + "'::uuid AND tenant_id='" + tenantID + "'::uuid AND status='active')," +
    "'approver_capabilities',(SELECT COALESCE(json_agg(capability ORDER BY capability),'[]'::json) FROM auth_actor_capability WHERE actor_id='" + approver.actor_id + "'::uuid AND tenant_id='" + tenantID + "'::uuid AND status='active')," +
    "'capability_authority_violations',(SELECT count(*) FROM auth_actor_capability WHERE actor_id IN ('" + creator.actor_id + "'::uuid,'" + approver.actor_id + "'::uuid) AND tenant_id='" + tenantID + "'::uuid AND status='active' AND (source <> 'tenant_membership' OR case_id IS NOT NULL OR (expires_at IS NOT NULL AND expires_at <= statement_timestamp())))," +
    "'wildcards',(SELECT count(*) FROM auth_actor_capability WHERE actor_id IN ('" + creator.actor_id + "'::uuid,'" + approver.actor_id + "'::uuid) AND capability LIKE '%*%' AND status='active')," +
    "'scope',(SELECT count(*) FROM store s JOIN outlet o ON o.tenant_id=s.tenant_id AND o.store_id=s.store_id WHERE s.tenant_id='" + tenantID + "'::uuid AND s.store_id='" + storeID + "'::uuid AND o.outlet_id='" + outletID + "'::uuid AND s.status='active' AND o.status='active')," +
    "'upload_guards',(SELECT count(*) FROM upload_guard_policy WHERE tenant_id='" + tenantID + "'::uuid AND store_id='" + storeID + "'::uuid AND outlet_id='" + outletID + "'::uuid AND ((guard_key='uploads.stock_sheet.enabled' AND enabled) OR (guard_key='uploads.fresh_produce_sheet.enabled' AND enabled) OR (guard_key='uploads.scan.enforce' AND enabled) OR (guard_key='uploads.emergency_pause' AND NOT enabled)))," +
    "'upload_guard_values',(SELECT COALESCE(jsonb_object_agg(guard_key, enabled),'{}'::jsonb) FROM upload_guard_policy WHERE tenant_id='" + tenantID + "'::uuid AND store_id='" + storeID + "'::uuid AND outlet_id='" + outletID + "'::uuid)," +
    "'mapping_guards',(SELECT count(*) FROM mapping_guard_policy WHERE tenant_id='" + tenantID + "'::uuid AND store_id='" + storeID + "'::uuid AND outlet_id='" + outletID + "'::uuid AND ((guard_key='mapping.suggestions.enabled' AND enabled) OR (guard_key='mapping.profile.activation.enabled' AND enabled) OR (guard_key='mapping.emergency_stop' AND NOT enabled) OR (guard_key='mapping.gemini.enabled' AND enabled=" + (geminiEnabled ? "true" : "false") + ")))," +
    "'mapping_guard_values',(SELECT COALESCE(jsonb_object_agg(guard_key, enabled),'{}'::jsonb) FROM mapping_guard_policy WHERE tenant_id='" + tenantID + "'::uuid AND store_id='" + storeID + "'::uuid AND outlet_id='" + outletID + "'::uuid)," +
    "'parser_guards',(SELECT count(*) FROM import_parser_guard_policy WHERE tenant_id='" + tenantID + "'::uuid AND store_id='" + storeID + "'::uuid AND outlet_id='" + outletID + "'::uuid AND ((guard_key='import.parser.enabled' AND enabled) OR (guard_key='import.parser.xlsx.enabled' AND enabled) OR (guard_key='import.parser.safe_raw_values.enabled' AND enabled) OR (guard_key='import.parser.emergency_stop' AND NOT enabled)))," +
    "'parser_guard_values',(SELECT COALESCE(jsonb_object_agg(guard_key, enabled),'{}'::jsonb) FROM import_parser_guard_policy WHERE tenant_id='" + tenantID + "'::uuid AND store_id='" + storeID + "'::uuid AND outlet_id='" + outletID + "'::uuid)" +
    ")::text FROM (SELECT set_config('app.tenant_id', '" + tenantID + "', true)) AS tenant_context";
  let facts;
  try {
    facts = JSON.parse(runPSQLScalar("verify_hosted_authority", sql));
  } catch {
    safeFailure("verify_hosted_authority_shape");
  }
  if (
    facts.actors !== 2 ||
    facts.devices !== 2 ||
    facts.actor_device_pairs !== 2 ||
    facts.capability_authority_violations !== 0 ||
    facts.wildcards !== 0 ||
    facts.scope !== 1 ||
    facts.upload_guards !== 4 ||
    facts.mapping_guards !== 4 ||
    facts.parser_guards !== 4 ||
    JSON.stringify(facts.creator_capabilities ?? []) !== JSON.stringify([...ownerCapabilities].sort()) ||
    JSON.stringify(facts.approver_capabilities ?? []) !== JSON.stringify([...operatorCapabilities].sort()) ||
    canonicalObjectJSON(facts.upload_guard_values) !== canonicalObjectJSON(expectedUploadGuards) ||
    canonicalObjectJSON(facts.mapping_guard_values) !== canonicalObjectJSON(expectedMappingGuards) ||
    canonicalObjectJSON(facts.parser_guard_values) !== canonicalObjectJSON(expectedParserGuards)
  ) safeFailure("verify_hosted_authority_values");
  facts.creator_capability_count = facts.creator_capabilities.length;
  facts.approver_capability_count = facts.approver_capabilities.length;
  facts.creator_capability_set = facts.creator_capabilities;
  facts.approver_capability_set = facts.approver_capabilities;
  facts.upload_guard_values = expectedUploadGuards;
  facts.mapping_guard_values = expectedMappingGuards;
  facts.parser_guard_values = expectedParserGuards;
  delete facts.creator_capabilities;
  delete facts.approver_capabilities;
  return facts;
}

async function sessionContext(stage, sessionToken, proof, expectOK) {
  const result = await requestJSON(stage, coreURL + "/v1/auth/session/context", {
    method: "POST",
    headers: {
      ...jsonHeaders(),
      "X-Kratos-Session": sessionToken,
      "Idempotency-Key": "docker-real-auth-" + stage + "-" + randomBytes(10).toString("hex"),
    },
    body: JSON.stringify({ client_surface: "operator_web", device_binding_proof: proof }),
  }, false);
  if (expectOK && !result.ok) safeFailure(stage, result.status);
  if (!expectOK && result.ok) safeFailure(stage + "_unexpected_acceptance", result.status);
  if (!expectOK && ![401, 403].includes(result.status)) safeFailure(stage + "_unexpected_denial", result.status);
  return result;
}

async function deleteIdentity(identityID) {
  const sessions = await requestJSON("DELETE /admin/identities/sessions", adminURL + "/admin/identities/" + encodeURIComponent(identityID) + "/sessions", {
    method: "DELETE",
    headers: { "Accept": "application/json" },
  }, false);
  if (![204, 404].includes(sessions.status)) safeFailure("cleanup_identity_sessions", sessions.status);
  const identity = await requestJSON("DELETE /admin/identities/", adminURL + "/admin/identities/" + encodeURIComponent(identityID), {
    method: "DELETE",
    headers: { "Accept": "application/json" },
  }, false);
  if (![204, 404].includes(identity.status)) safeFailure("cleanup_identity", identity.status);
}

function cleanupDatabase() {
  for (const seeded of seededActors.reverse()) {
    const sql = [
      "BEGIN",
      "SELECT set_config('app.tenant_id', '" + seeded.tenantID + "', true)",
      "DELETE FROM auth_device_binding WHERE actor_id = '" + seeded.actorID + "'::uuid",
      "DELETE FROM auth_actor_capability WHERE actor_id = '" + seeded.actorID + "'::uuid",
      "DELETE FROM auth_actor_identity WHERE actor_id = '" + seeded.actorID + "'::uuid",
      "COMMIT",
    ].join(";\n") + ";";
    runPSQL("cleanup_database", sql);
  }
}

async function provisionHostedActor(role, seededActorID) {
  const seededDeviceID = role === "creator" ? process.env.ZAPNA_V2026_CREATOR_DEVICE_ID : process.env.ZAPNA_V2026_APPROVER_DEVICE_ID;
  assertUUID(seededDeviceID, role + "_device_id");
  const seededDeviceSecret = randomBytes(32).toString("base64url");
  const identity = await createIdentity({ actor_id: seededActorID, tenant_id: tenantID, device_binding_id: seededDeviceID, role });
  seedActor(identity.id, seededActorID, tenantID, seededDeviceID, seededDeviceSecret, role === "creator" ? ownerCapabilities : operatorCapabilities);
  const enrollmentSession = await passwordLogin(identity);
  const settings = await requestJSON(role + "_totp_settings_initialize", publicURL + "/self-service/settings/api", {
    headers: { "Accept": "application/json", "X-Session-Token": enrollmentSession },
  });
  const totpSecret = totpSecretFromFlow(settings.body);
  await requestJSON(role + "_totp_settings_complete", publicURL + "/self-service/settings?flow=" + encodeURIComponent(settings.body.id), {
    method: "POST",
    headers: jsonHeaders(enrollmentSession),
    body: JSON.stringify({ method: "totp", totp_code: currentTOTP(totpSecret) }),
  });
  const aal1Session = await passwordLogin(identity);
  const aal2Session = await elevateToAAL2(aal1Session, totpSecret);
  const who = await whoami(role + "_aal2_whoami", aal2Session);
  const methods = Array.isArray(who.authentication_methods) ? who.authentication_methods : [];
  if (who.authenticator_assurance_level !== "aal2" || !methods.some((method) => method && method.method === "totp")) safeFailure(role + "_aal2_shape");
  const proof = "v1:" + seededDeviceID + ":" + seededDeviceSecret;
  const accepted = await sessionContext(role + "_accepted", aal2Session, proof, true);
  const data = accepted.body.data || {};
  if (data.actor_id !== seededActorID || data.tenant_id !== tenantID || data.device_binding_id !== seededDeviceID || data.assurance_level !== "aal2") safeFailure(role + "_accepted_context_shape");
  return {
    role,
    actor_id: seededActorID,
    tenant_id: tenantID,
    store_id: storeID,
    outlet_id: outletID,
    device_binding_id: seededDeviceID,
    session_token: aal2Session,
    device_binding_proof: proof,
    expires_at: who.expires_at,
    server_proof_state: {
      totp_seed: totpSecret,
      kratos_session_id: who.id || who.session_id || "opaque-session",
      authenticated_at: who.authenticated_at,
      reference_hmac_key: referenceKey,
      challenge_bound: true,
      factor_kind: "totp"
    }
  };
}

function writeHostedHandoff(path, value) {
  if (!path) throw new Error("hosted operator handoff path is missing");
  mkdirSync(dirname(path), { recursive: true, mode: 0o700 });
  if (process.platform !== "win32") chmodSync(dirname(path), 0o700);
  writeFileSync(path, JSON.stringify(value), { encoding: "utf8", mode: 0o600 });
  if (process.platform !== "win32") chmodSync(path, 0o600);
}

async function provisionHostedOperatorPair() {
  const creator = await provisionHostedActor("creator", creatorActorID);
  seedOperatorScope();
  const approver = await provisionHostedActor("approver", approverActorID);
  if (creator.actor_id === approver.actor_id || creator.device_binding_id === approver.device_binding_id) safeFailure("hosted_actor_separation");
  const authorityAssertions = verifyHostedAuthority(creator, approver);
  writeHostedHandoff(creatorHandoffPath, {
    session_token: creator.session_token,
    device_binding_proof: creator.device_binding_proof,
    actor_id: creator.actor_id,
    tenant_id: creator.tenant_id,
    store_id: creator.store_id,
    outlet_id: creator.outlet_id,
    device_binding_id: creator.device_binding_id,
    expires_at: creator.expires_at,
    role: "creator"
  });
  writeHostedHandoff(approverHandoffPath, {
    session_token: approver.session_token,
    device_binding_proof: approver.device_binding_proof,
    actor_id: approver.actor_id,
    tenant_id: approver.tenant_id,
    store_id: approver.store_id,
    outlet_id: approver.outlet_id,
    device_binding_id: approver.device_binding_id,
    expires_at: approver.expires_at,
    role: "approver"
  });
  writeHostedHandoff(creatorProofStatePath, creator.server_proof_state);
  writeHostedHandoff(approverProofStatePath, approver.server_proof_state);
  return {
    drill: "auth-e2e",
    real_operator_session: "passed",
    kratos_assurance_level: "aal2",
    enrolled_factor: "totp",
    device_binding_surface: "operator_web",
    device_attestation: "verified",
    product_database: seedDatabase,
    tenant_id: tenantID,
    store_id: storeID,
    outlet_id: outletID,
    actor_separation: true,
    actors: {
      creator: { actor_id: creator.actor_id, device_binding_id: creator.device_binding_id, role: "creator" },
      approver: { actor_id: approver.actor_id, device_binding_id: approver.device_binding_id, role: "approver" }
    },
    authority_assertions: {
      ...authorityAssertions,
      actor_type: "tenant_member",
      tenant_id: tenantID,
      store_id: storeID,
      outlet_id: outletID,
      creator_actor_id: creator.actor_id,
      approver_actor_id: approver.actor_id,
      creator_device_binding_id: creator.device_binding_id,
      approver_device_binding_id: approver.device_binding_id,
    },
    guards: {
      upload: ["uploads.stock_sheet.enabled", "uploads.fresh_produce_sheet.enabled", "uploads.scan.enforce", "uploads.emergency_pause"],
      mapping: ["mapping.suggestions.enabled", "mapping.profile.activation.enabled", "mapping.emergency_stop", "mapping.gemini.enabled"],
      parser: ["import.parser.enabled", "import.parser.xlsx.enabled", "import.parser.safe_raw_values.enabled", "import.parser.emergency_stop"]
    },
    v2_025_approval_evidence: "not_created"
  };
}

(async () => {
  let summary;
  try {
    if (retainOperator) {
      summary = await provisionHostedOperatorPair();
    } else {
    const identity = await createIdentity({ actor_id: actorID, tenant_id: tenantID, device_binding_id: deviceID });
    seedActor(identity.id, actorID, tenantID, deviceID, deviceSecret, ["auth.session.context"]);
    if (retainOperator) seedOperatorScope();

    const enrollmentSession = await passwordLogin(identity);
    const settings = await requestJSON("totp_settings_initialize", publicURL + "/self-service/settings/api", {
      headers: { "Accept": "application/json", "X-Session-Token": enrollmentSession },
    });
    const totpSecret = totpSecretFromFlow(settings.body);
    await requestJSON("totp_settings_complete", publicURL + "/self-service/settings?flow=" + encodeURIComponent(settings.body.id), {
      method: "POST",
      headers: jsonHeaders(enrollmentSession),
      body: JSON.stringify({ method: "totp", totp_code: currentTOTP(totpSecret) }),
    });

    const aal1Session = await passwordLogin(identity);
    const aal1Whoami = await requestJSON("aal1_whoami", publicURL + "/sessions/whoami", {
      headers: { "Accept": "application/json", "X-Session-Token": aal1Session },
    }, false);
    if (aal1Whoami.status !== 403) safeFailure("aal1_not_denied", aal1Whoami.status);
    const proof = "v1:" + deviceID + ":" + deviceSecret;
    await sessionContext("aal1_not_aal2", aal1Session, proof, false);

    const aal2Session = await elevateToAAL2(aal1Session, totpSecret);
    const aal2Whoami = await whoami("aal2_whoami", aal2Session);
    const methods = Array.isArray(aal2Whoami.authentication_methods) ? aal2Whoami.authentication_methods : [];
    if (aal2Whoami.authenticator_assurance_level !== "aal2" || !methods.some((method) => method && method.method === "totp")) {
      safeFailure("aal2_whoami_shape");
    }
    const accepted = await sessionContext("accepted", aal2Session, proof, true);
    const data = accepted.body.data || {};
    if (data.actor_id !== actorID || data.tenant_id !== tenantID || data.device_binding_id !== deviceID || data.assurance_level !== "aal2") {
      safeFailure("accepted_context_shape");
    }

    await sessionContext("wrong_device", aal2Session, "v1:" + deviceID + ":" + randomBytes(32).toString("base64url"), false);
    await sessionContext("wrong_device_id", aal2Session, "v1:" + randomUUID() + ":" + deviceSecret, false);

    const unmapped = await createIdentity({ actor_id: randomUUID(), tenant_id: tenantID, device_binding_id: randomUUID() });
    const unmappedSession = await passwordLogin(unmapped);
    await sessionContext("wrong_identity", unmappedSession, "v1:" + randomUUID() + ":" + randomBytes(32).toString("base64url"), false);

    const crossActorID = randomUUID();
    const crossDeviceID = randomUUID();
    const crossDeviceSecret = randomBytes(32).toString("base64url");
    const crossTenantID = randomUUID();
    const crossIdentity = await createIdentity({ actor_id: crossActorID, tenant_id: crossTenantID, device_binding_id: crossDeviceID });
    seedActor(crossIdentity.id, crossActorID, tenantID, crossDeviceID, crossDeviceSecret, ["auth.session.context"]);
    const crossSession = await passwordLogin(crossIdentity);
    await sessionContext("cross_tenant", crossSession, "v1:" + crossDeviceID + ":" + crossDeviceSecret, false);

    summary = {
      drill: "auth-e2e",
      real_operator_session: "passed",
      kratos_assurance_level: "aal2",
      enrolled_factor: "totp",
      device_binding_surface: "operator_web",
      device_attestation: "verified",
      negative_paths: {
        wrong_device: "denied",
        wrong_device_id: "denied",
        wrong_identity: "denied",
        cross_tenant: "denied",
        aal1_not_aal2: "passed",
      },
      v2_025_approval_evidence: "not_created",
    };
    }
  } finally {
    if (!retainOperator) {
      cleanupDatabase();
      for (const identityID of identities.reverse()) {
        await deleteIdentity(identityID);
      }
    }
  }
  console.log(JSON.stringify({ ...summary, cleanup: retainOperator ? "retained" : "passed" }));
})().catch((error) => {
  console.error(error instanceof Error ? error.message : "real operator auth fixture failed");
  process.exitCode = 1;
});
`;
}

function dockerProviderOutageDrillScript() {
  return String.raw`
const coreURL = process.env.ZAPNA_CORE_BASE_URL;
const toxiproxyURL = process.env.ZAPNA_TOXIPROXY_BASE_URL;
if (!coreURL || !toxiproxyURL) {
  throw new Error("ZAPNA_CORE_BASE_URL and ZAPNA_TOXIPROXY_BASE_URL are required");
}
async function proxy(name) {
  const response = await fetch(toxiproxyURL + "/proxies/" + name);
  if (!response.ok) {
    throw new Error("toxiproxy lookup failed for " + name + ": " + response.status);
  }
  return response.json();
}
async function setProxyEnabled(name, enabled) {
  const current = await proxy(name);
  const body = JSON.stringify({ ...current, enabled });
  let last = "";
  for (const method of ["POST", "PATCH"]) {
    const response = await fetch(toxiproxyURL + "/proxies/" + name, {
      method,
      headers: { "Content-Type": "application/json" },
      body,
    });
    if (response.ok) {
      return;
    }
    last = method + " " + response.status + " " + (await response.text()).slice(0, 200);
  }
  throw new Error("toxiproxy update failed for " + name + ": " + last);
}
try {
  await setProxyEnabled("kratos_admin", false);
  const disabled = await proxy("kratos_admin");
  if (disabled.enabled !== false) {
    throw new Error("kratos_admin proxy did not disable");
  }
  const health = await fetch(coreURL + "/health");
  if (health.status !== 200) {
    throw new Error("core health failed during provider outage: " + health.status);
  }
  console.log(JSON.stringify({ drill: "auth-provider-outage", proxy: "kratos_admin", disabled: true, core_health: health.status }));
} finally {
  await setProxyEnabled("kratos_admin", true);
}
`;
}

function writeArtifact(dir, name, value) {
  const path = join(repoRoot, dir, name);
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, `${JSON.stringify(value, null, 2)}\n`);
}

function token(bytes) {
  return randomBytes(bytes).toString("base64url");
}

function dockerEvidencePhoneE164() {
  let digits = "";
  for (const byte of randomBytes(10)) {
    digits += String(byte % 10);
  }
  return `+91${digits}`;
}

function sha256(value) {
  return createHash("sha256").update(value).digest("hex");
}

function readEnvFile(path) {
  const values = {};
  for (const line of readFileSync(path, "utf8").split(/\r?\n/)) {
    if (!line.trim() || line.trimStart().startsWith("#")) {
      continue;
    }
    const index = line.indexOf("=");
    if (index <= 0) {
      continue;
    }
    values[line.slice(0, index)] = line.slice(index + 1);
  }
  return values;
}

function exactMarker(value, expected) {
  return value !== null && typeof value === "object" && !Array.isArray(value) &&
    Object.keys(value).length === Object.keys(expected).length &&
    Object.keys(expected).every((key) => value[key] === expected[key]);
}

function sanitizeOutput(value) {
  return String(value ?? "")
    .replace(/("session_token"\s*:\s*")[^"]+(")/gi, "$1<redacted>$2")
    .replace(/("device_binding_proof"\s*:\s*")[^"]+(")/gi, "$1<redacted>$2")
    .replace(/("totp_seed"\s*:\s*")[^"]+(")/gi, "$1<redacted>$2")
    .replace(/(password|secret|token|bearer|hmac)[^=\s]*=\S+/gi, "$1=<redacted>")
    .slice(0, 20000);
}

function createDockerEvidenceStepUpKeys() {
  const seed = randomBytes(32);
  const x = ed25519PublicXFromSeed(seed);
  const kid = `step-up-docker-evidence-${token(6)}`;
  const common = {
    kid,
    x,
    publish_at: "2026-07-01T00:00:00Z",
    not_before: "2026-07-01T00:00:00Z",
    retain_until: "2026-12-31T00:00:00Z",
  };
  return {
    publicKey: common,
    signingKey: {
      ...common,
      d: seed.toString("base64url"),
    },
  };
}

function ed25519PublicXFromSeed(seed) {
  const pkcs8Prefix = Buffer.from("302e020100300506032b657004220420", "hex");
  const privateKey = createPrivateKey({ key: Buffer.concat([pkcs8Prefix, seed]), format: "der", type: "pkcs8" });
  const publicDER = createPublicKey(privateKey).export({ format: "der", type: "spki" });
  return Buffer.from(publicDER).subarray(-32).toString("base64url");
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  const runId = valueAfter("--run-id") ?? defaultRunID();
  if (process.argv.includes("--plan-json")) {
    console.log(JSON.stringify(buildV2026DockerEvidencePlan({ runId }), null, 2));
  } else if (process.argv.includes("--write-disposable-auth-marker") || process.argv.includes("--write-disposable-marker")) {
    try {
      const markerComposeProject = valueAfter("--compose-project") ?? process.env.ZAPNA_V2026_AUTH_COMPOSE_PROJECT;
      const markerService = valueAfter("--service") ?? process.env.ZAPNA_V2026_AUTH_SERVICE ?? "kratos";
      console.log(JSON.stringify(writeV2026DisposableAuthMarker({
        composeProject: markerComposeProject,
        resourceName: valueAfter("--resource-name") ?? process.env.ZAPNA_V2026_AUTH_RESOURCE_NAME ?? (markerComposeProject ? `${markerComposeProject}-${markerService}-1` : undefined),
        service: markerService,
        evidenceEnvPath: valueAfter("--evidence-env") ?? process.env.ZAPNA_V2026_EVIDENCE_ENV_FILE,
        markerPath: valueAfter("--marker-path") ?? process.env.ZAPNA_V2026_AUTH_MARKER_PATH,
      }), null, 2));
    } catch (error) {
      console.error(error instanceof Error ? error.message : String(error));
      process.exitCode = 1;
    }
  } else if (process.argv.includes("--seed-hosted-operator-only")) {
    try {
      console.log(JSON.stringify(seedHostedOperator({
        runId,
        corePort: valueAfter("--core-port"),
      }), null, 2));
    } catch (error) {
      console.error(error instanceof Error ? error.message : String(error));
      process.exitCode = 1;
    }
  } else if (process.argv.includes("--verify-hosted-operator-fixture-only")) {
    try {
      console.log(JSON.stringify(verifyHostedOperatorFixture(), null, 2));
    } catch (error) {
      console.error(error instanceof Error ? error.message : String(error));
      process.exitCode = 1;
    }
  } else {
    try {
      console.log(JSON.stringify(runDockerEvidence({
        runId,
        skipDown: process.argv.includes("--skip-down"),
        skipLoad: process.argv.includes("--skip-load"),
        realOperatorOnly: process.argv.includes("--real-operator-only"),
        hostOperator: process.argv.includes("--host-operator"),
      }), null, 2));
    } catch (error) {
      console.error(error instanceof Error ? error.message : String(error));
      process.exitCode = 1;
    }
  }
}
