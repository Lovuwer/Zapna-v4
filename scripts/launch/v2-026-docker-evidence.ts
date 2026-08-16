import { createHash, createPrivateKey, createPublicKey, randomBytes } from "node:crypto";
import { spawnSync } from "node:child_process";
import { chmodSync, mkdirSync, readFileSync, rmSync, unlinkSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const repoRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
const defaultRunID = () => `v2-026-docker-${new Date().toISOString().replace(/[^0-9TZ]/g, "").toLowerCase()}`;
const dockerEvidenceTLSValidityDays = "14";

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
    "ZAPNA_V2026_KRATOS_MSG91_BASE_URL=https://control.msg91.com",
    `ZAPNA_V2026_KRATOS_MSG91_AUTH_KEY=${token(24)}`,
    `ZAPNA_V2026_KRATOS_MSG91_TEMPLATE_ID=${token(16)}`,
    `ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256=${sha256(adminBearer)}`,
    `ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN=${token(24)}`,
    `ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET=${authHmac}`,
    `ZAPNA_V2026_CORE_ENVIRONMENT=${realOperatorOnly ? "local" : "ci"}`,
    `ZAPNA_V2026_CORE_MIGRATION_COMMAND=${realOperatorOnly ? "up-to 202607300026" : "up"}`,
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
      "-days", dockerEvidenceTLSValidityDays,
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
      "-days", dockerEvidenceTLSValidityDays,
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

export function runDockerEvidence({ runId = defaultRunID(), skipDown = false, skipLoad = false, realOperatorOnly = false } = {}) {
  const plan = buildV2026DockerEvidencePlan({ runId });
  const envPath = createV2026DockerEvidenceEnv({ artifactDir: plan.artifact_dir, realOperatorOnly });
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
    if (!skipLoad && !realOperatorOnly) {
      run("docker", [...compose, "run", "--rm", "k6-rate-limit"], { env, commands });
    }
    realOperatorAuth = runDockerDrills({ compose, env, commands, runId, realOperatorOnly });
    if (realOperatorOnly) {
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

function runDockerDrills({ compose, env, commands, runId, realOperatorOnly }) {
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
  };
  if (!realOperatorOnly) {
    run(process.execPath, ["-e", dockerAuthE2EDrillScript()], { env: drillEnv, commands, displayCommand: "node inline-v2-026-auth-e2e-drill" });
  }
  const realOperatorRecord = run(process.execPath, ["-e", dockerRealOperatorAuthFixtureScript()], {
    env: drillEnv,
    commands,
    displayCommand: "node inline-v2-026-real-operator-auth-fixture",
  });
  if (!realOperatorOnly) {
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

const publicURL = process.env.ZAPNA_KRATOS_PUBLIC_BASE_URL;
const adminURL = process.env.ZAPNA_KRATOS_ADMIN_BASE_URL;
const coreURL = process.env.ZAPNA_CORE_BASE_URL;
const postgresContainer = process.env.ZAPNA_V2026_POSTGRES_CONTAINER_ID;
const referenceKey = process.env.ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET;
for (const [name, value] of Object.entries({ publicURL, adminURL, coreURL, postgresContainer, referenceKey })) {
  if (!value) throw new Error("real operator auth fixture missing " + name);
}

const identities = [];
const seededActors = [];
const tenantID = randomUUID();
const actorID = randomUUID();
const deviceID = randomUUID();
const deviceSecret = randomBytes(32).toString("base64url");
const password = "V2-026!" + randomBytes(24).toString("base64url");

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
    postgresContainer,
    "psql",
    "-U",
    "zapna_core",
    "-d",
    "zapna_core",
    "-v",
    "ON_ERROR_STOP=1",
    "-c",
    sql,
  ], { encoding: "utf8" });
  if ((result.status ?? 1) !== 0) safeFailure(stage);
}

function seedActor(identityID, seededActorID, seededTenantID, seededDeviceID, seededDeviceSecret) {
  for (const [value, stage] of [
    [seededActorID, "actor_id"],
    [seededTenantID, "tenant_id"],
    [seededDeviceID, "device_id"],
  ]) assertUUID(value, stage);
  const identityHash = referenceDigest("kratos_identity_id", identityID);
  const deviceHash = referenceDigest("device_binding_secret", seededDeviceID + "\x00" + seededDeviceSecret);
  const sql = [
    "BEGIN",
    "INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status) VALUES ('" + seededActorID + "'::uuid, decode('" + identityHash + "', 'hex'), 'tenant_member', 'active')",
    "SELECT set_config('app.tenant_id', '" + seededTenantID + "', true)",
    "INSERT INTO auth_actor_capability (actor_id, tenant_id, capability, source, status) VALUES ('" + seededActorID + "'::uuid, '" + seededTenantID + "'::uuid, 'auth.session.context', 'tenant_membership', 'active')",
    "INSERT INTO auth_device_binding (id, actor_id, client_surface, binding_secret_hash, attestation_status, app_version, runtime_version, status, last_seen_at) VALUES ('" + seededDeviceID + "'::uuid, '" + seededActorID + "'::uuid, 'operator_web', decode('" + deviceHash + "', 'hex'), 'verified', 'fixture', 'fixture', 'active', now())",
    "COMMIT",
  ].join(";\n") + ";";
  runPSQL("seed_operator", sql);
  seededActors.push({ actorID: seededActorID, tenantID: seededTenantID });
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

(async () => {
  let summary;
  try {
    const identity = await createIdentity({ actor_id: actorID, tenant_id: tenantID, device_binding_id: deviceID });
    seedActor(identity.id, actorID, tenantID, deviceID, deviceSecret);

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
    seedActor(crossIdentity.id, crossActorID, tenantID, crossDeviceID, crossDeviceSecret);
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
  } finally {
    cleanupDatabase();
    for (const identityID of identities.reverse()) {
      await deleteIdentity(identityID);
    }
  }
  console.log(JSON.stringify({ ...summary, cleanup: "passed" }));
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

function sanitizeOutput(value) {
  return String(value ?? "")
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
  } else {
    try {
      console.log(JSON.stringify(runDockerEvidence({
        runId,
        skipDown: process.argv.includes("--skip-down"),
        skipLoad: process.argv.includes("--skip-load"),
        realOperatorOnly: process.argv.includes("--real-operator-only"),
      }), null, 2));
    } catch (error) {
      console.error(error instanceof Error ? error.message : String(error));
      process.exitCode = 1;
    }
  }
}
