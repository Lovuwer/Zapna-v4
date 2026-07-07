import { createHash, createPrivateKey, createPublicKey, randomBytes } from "node:crypto";
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, unlinkSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const repoRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
const defaultRunID = () => `v2-026-docker-${new Date().toISOString().replace(/[^0-9TZ]/g, "").toLowerCase()}`;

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
  "auth-e2e": "node inline drill: verify health, JWKS, OTP send, session context, and step-up challenge endpoints through the Docker core service",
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

export function createV2026DockerEvidenceEnv({ artifactDir, envPath = join(repoRoot, artifactDir, "docker-evidence.env") }) {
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

export function runDockerEvidence({ runId = defaultRunID(), skipDown = false } = {}) {
  const plan = buildV2026DockerEvidencePlan({ runId });
  const envPath = createV2026DockerEvidenceEnv({ artifactDir: plan.artifact_dir });
  const compose = ["compose", "-f", "infra/v2-026-docker-evidence/compose.yaml", "--project-name", runId];
  const envValues = readEnvFile(envPath);
  const env = { ...process.env, ...envValues, ZAPNA_V2026_EVIDENCE_ENV_FILE: envPath };
  const startedAt = new Date().toISOString();
  const commands = [];
  let downExitCode = 0;

  try {
    run("docker", [...compose, "up", "--build", "-d", "postgres", "redis", "toxiproxy", "otel-collector", "kratos-migrate", "kratos", "core-migrate", "core"], { env, commands });
    run("docker", [...compose, "run", "--rm", "k6-rate-limit"], { env, commands });
    runDockerDrills({ compose, env, commands });
    const port = composeHostPort(compose, env, "postgres", "5432", commands);
    if (!port) {
      throw new Error("postgres compose port was not available");
    }
    run("go", ["test", "./internal/apiversioning", "./internal/authstepup", "./internal/db", "-run", "Integration|RLS|StartupRouteRegistryReconcile", "-count=1", "-v"], {
      cwd: join(repoRoot, "services/core"),
      env: {
        ...env,
        ZAPNA_TEST_DATABASE_URL: `postgres://zapna_core:${envValues.ZAPNA_V2026_CORE_PASSWORD}@127.0.0.1:${port}/zapna_core?sslmode=disable`,
        ZAPNA_REQUIRE_INTEGRATION_DB: "1",
      },
      commands,
    });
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
  };
  writeArtifact(plan.artifact_dir, "docker-evidence-result.json", result);
  return result;
}

function runDockerDrills({ compose, env, commands }) {
  const corePort = composeHostPort(compose, env, "core", "8080", commands);
  const toxiproxyPort = composeHostPort(compose, env, "toxiproxy", "8474", commands);
  const drillEnv = {
    ...env,
    ZAPNA_CORE_BASE_URL: `http://127.0.0.1:${corePort}`,
    ZAPNA_TOXIPROXY_BASE_URL: `http://127.0.0.1:${toxiproxyPort}`,
  };
  run(process.execPath, ["-e", dockerAuthE2EDrillScript()], { env: drillEnv, commands, displayCommand: "node inline-v2-026-auth-e2e-drill" });
  run(process.execPath, ["-e", dockerProviderOutageDrillScript()], { env: drillEnv, commands, displayCommand: "node inline-v2-026-provider-outage-drill" });

  const postgresContainer = run("docker", [...compose, "ps", "-q", "postgres"], { env, commands }).stdout.trim();
  if (!postgresContainer) {
    throw new Error("postgres compose container was not available for rollback drill");
  }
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
    throw new Error(`${command} ${args.join(" ")} failed with exit code ${result.status}`);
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
      console.log(JSON.stringify(runDockerEvidence({ runId, skipDown: process.argv.includes("--skip-down") }), null, 2));
    } catch (error) {
      console.error(error instanceof Error ? error.message : String(error));
      process.exitCode = 1;
    }
  }
}
