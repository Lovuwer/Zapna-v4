import { spawn } from "node:child_process";
import { randomBytes } from "node:crypto";
import { chmod, mkdir, open, readFile, rename, rm, stat } from "node:fs/promises";
import { dirname, isAbsolute, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { GenericContainer, Wait } from "testcontainers";

const postgresImage = "postgres:16.8-alpine@sha256:b0193ab17e40d8292932955de12d15f065ac9520ac382f6e661a52068e4c27b1";
const scriptDirectory = dirname(fileURLToPath(import.meta.url));
const repoRoot = resolve(scriptDirectory, "..", "..");
const coreRoot = resolve(repoRoot, "services", "core");
const acceptedSuites = new Set(["foundation", "orderroot", "all"]);

export function parseArgs(argv, root = repoRoot) {
  let suite;
  let report;
  for (let index = 0; index < argv.length; index += 2) {
    const flag = argv[index];
    const value = argv[index + 1];
    if (!value || (flag !== "--suite" && flag !== "--report")) throw new Error("invalid arguments");
    if (flag === "--suite" && suite === undefined) suite = value;
    else if (flag === "--report" && report === undefined) report = value;
    else throw new Error("duplicate arguments");
  }
  if (!acceptedSuites.has(suite) || typeof report !== "string" || report.trim() === "") throw new Error("invalid arguments");
  const reportPath = isAbsolute(report) ? resolve(report) : resolve(root, report);
  if (!isAbsolute(report) && (relative(root, reportPath).startsWith("..") || relative(root, reportPath) === "")) {
    throw new Error("report path escapes repository");
  }
  if (!reportPath.endsWith(".json")) throw new Error("report path must be JSON");
  return { suite, reportPath };
}

export async function runIntegration(options, dependencies = defaultDependencies()) {
  const candidateSHA = (dependencies.candidateSHA ?? await dependencies.gitSHA()).trim();
  if (!/^[a-f0-9]{40}$/.test(candidateSHA)) throw new Error("candidate SHA is invalid");
  if (options.suite !== "foundation") {
    throw new Error("consumer suite is unavailable until V2-068 owns its selectors");
  }
  const started = new Date();
  const report = {
    schema_version: "v2-004.migration-authority-integration.v1",
    candidate_sha: candidateSHA,
    suite: options.suite,
    started_at: started.toISOString(),
    ended_at: started.toISOString(),
    duration_ms: 0,
    result: "failed",
    failure_class: "infrastructure_failed",
    postgres: { image: postgresImage, port_exposure: "loopback_only" },
    goose_entrypoint_rg: [],
    commands: [],
  };
  let postgres;
  try {
    postgres = await dependencies.startPostgres();
    const artifactDirectory = dirname(options.reportPath);
    await mkdir(artifactDirectory, { recursive: true, mode: 0o700 });
    const baseEnvironment = {
      ...process.env,
      ZAPNA_AUTHORITY_TEST_CLUSTER_URL: postgres.clusterURL,
      ZAPNA_AUTHORITY_IMPLEMENTATION_EVIDENCE_DIR: artifactDirectory,
      ZAPNA_CANDIDATE_SHA: candidateSHA,
    };
    const commands = foundationCommands();
    for (const command of commands) {
      const commandStarted = performance.now();
      const result = await dependencies.runCommand(command.argv, {
        cwd: command.cwd === "core" ? coreRoot : repoRoot,
        env: baseEnvironment,
      });
      const durationMS = Math.max(0, Math.round(performance.now() - commandStarted));
      report.commands.push({
        id: command.id,
        argv: command.argv,
        selectors: command.selectors,
        exit_code: result.exitCode,
        duration_ms: durationMS,
      });
      if (command.id === "goose-entrypoint-discovery" && result.exitCode === 0) {
        report.goose_entrypoint_rg = normalizeRG(result.stdout);
      }
      if (result.exitCode !== 0) {
        report.failure_class = command.id === "goose-entrypoint-discovery" ? "gate_failed" : "verification_failed";
        throw new CommandFailure(command.id, result);
      }
    }
    for (const name of ["authority.json", "migration.json"]) {
      await assertImplementationArtifact(resolve(artifactDirectory, name), candidateSHA, name === "migration.json");
    }
    report.result = "passed";
    report.failure_class = null;
    return report;
  } catch (error) {
    if (error instanceof CommandFailure) {
      const safe = redact(error.result.stderr || error.result.stdout || "", postgres?.secrets ?? []);
      if (safe) dependencies.writeDiagnostic(safe);
    }
    throw error;
  } finally {
    const ended = new Date();
    report.ended_at = ended.toISOString();
    report.duration_ms = Math.max(0, ended.getTime() - started.getTime());
    await writeJSONOnce(options.reportPath, report);
    if (postgres) await postgres.stop();
  }
}

function foundationCommands() {
  const authoritySelectors = [
    "TestAuthorityCutoverUpgradesHostileBaselineAndIsIdempotent",
    "TestAuthorityCutoverRollsBackEveryMutationClassAndRetries",
    "TestAuthorityCutoverRejectsHostilePreflightWithoutMutation",
    "TestAuthorityCutoverPreservesLiveV2033FunctionInvocation",
    "TestMigrationAuthoritySerializesConcurrentJobs",
    "TestMigrationAuthorityEvidenceArtifacts",
    "TestBoundedGlobalMigrationAuthorityCompatibility",
  ];
  const callerSelectors = [
    "TestRegistryStoreMigrationSeedsAndConstraints",
    "TestStoreIntegrationTenantRLSAndPlatformCasePath",
    "TestCatalogPublishPostgresAdapterAppliesThroughModuleInterface",
    "TestRLSTenantIsolation",
    "TestPostgresIdempotencyStoreAndAuditIntegration",
    "TestParseRunPostgresAtomicRiverAndTenantIsolation",
    "TestWorkerUnitPostgresFinalizationUsesTenantTransaction",
    "TestPostgresGuardrailEventStore",
    "TestPostgresReceiptStorePersistsReceiptsAndDuplicateSemantics",
    "TestV2004IdempotencyCleanupRuntimeStorePurgesExpiredTenantRowsAndRespectsHolds",
    "TestProductionImportParseWorkerRuntimeBuildsSharedClientAndStopsBeforeClose",
    "TestV2029UploadCreateConcurrentResourceRefreshPostgres",
    "TestUploadProcessConcurrentPostgresUsesDurableClaimAndWorkerFoundation",
    "TestV2071MigrationFixtureIsBounded",
  ];
  return [
    {
      id: "goose-entrypoint-discovery", cwd: "repo", selectors: [],
      argv: ["rg", "-n", "goose\\.(Up|UpTo|Run)", "services/core", "--glob", "*.go"],
    },
    {
      id: "goose-entrypoint-gate", cwd: "core", selectors: ["TestGooseEntrypointsUseMigrationAuthority"],
      argv: ["go", "test", "-p=1", "./internal/databasemigrate", "-run", "^TestGooseEntrypointsUseMigrationAuthority$", "-count=1"],
    },
    {
      id: "authority-unit", cwd: "core", selectors: [],
      argv: ["go", "test", "-p=1", "./internal/databasemigrate", "./cmd/core-migrate", "./cmd/core-db-authority", "-count=1"],
    },
    {
      id: "authority-integration", cwd: "core", selectors: authoritySelectors,
      argv: ["go", "test", "-tags=integration", "-p=1", "./internal/databasemigrate", "-run", `^(${authoritySelectors.join("|")})$`, "-count=1"],
    },
    {
      id: "allocator-integration", cwd: "core", selectors: ["TestOpenMigratedAllocatesDedicatedPublicDatabase"],
      argv: ["go", "test", "-tags=integration", "-p=1", "./internal/testsupport/integrationdb", "-run", "^TestOpenMigratedAllocatesDedicatedPublicDatabase$", "-count=1"],
    },
    {
      id: "modified-callers-integration", cwd: "core", selectors: callerSelectors,
      argv: ["go", "test", "-tags=integration", "-p=1", "./internal/apiversioning", "./internal/authstepup", "./internal/catalog", "./internal/db", "./internal/fulfilmentwindows", "./internal/idempotency", "./internal/importparser", "./internal/jobs", "./internal/sourcetruth", "./internal/uploads", "./internal/webhooks", "./cmd/core", "-run", `^(${callerSelectors.join("|")})$`, "-count=1"],
    },
    {
      id: "modified-callers-compile", cwd: "core", selectors: [],
      argv: ["go", "test", "-tags=integration", "-p=1", "./internal/apiversioning", "./internal/authstepup", "./internal/catalog", "./internal/db", "./internal/fulfilmentwindows", "./internal/idempotency", "./internal/importparser", "./internal/jobs", "./internal/sourcetruth", "./internal/storepayments", "./internal/uploads", "./internal/webhooks", "./cmd/core", "-run", "^$", "-count=1"],
    },
  ];
}

function normalizeRG(stdout) {
  const records = [];
  for (const line of stdout.split(/\r?\n/)) {
    const match = line.match(/^(.+?):(\d+):.*goose\.(Up|UpContext|UpTo|UpToContext|Run|RunContext)/);
    if (!match) continue;
    records.push({ path: match[1].replaceAll("\\", "/"), line: Number(match[2]), selector: match[3] });
  }
  return records.sort((left, right) => left.path.localeCompare(right.path) || left.line - right.line);
}

async function assertImplementationArtifact(path, candidateSHA, boundaryMustPass) {
  const payload = JSON.parse(await readFile(path, "utf8"));
  if (payload.candidate_sha !== candidateSHA || payload.exit_code !== 0 || payload.error_class !== null) {
    throw new Error("implementation artifact status is invalid");
  }
  if (payload.role_contract !== "passed" || payload.owner_acl_contract !== "passed" || payload.security_definer_contract !== "passed" ||
      payload.connection_boundary_contract !== (boundaryMustPass ? "passed" : "failed")) {
    throw new Error("implementation artifact contract attribution is invalid");
  }
  const raw = JSON.stringify(payload);
  if (/postgres(?:ql)?:\/\//i.test(raw)) throw new Error("implementation artifact contains a URL");
}

async function writeJSONOnce(path, value) {
  try {
    await stat(path);
    throw new Error("report already exists");
  } catch (error) {
    if (error?.code !== "ENOENT") throw error;
  }
  await mkdir(dirname(path), { recursive: true, mode: 0o700 });
  const temporary = `${path}.tmp-${process.pid}-${randomBytes(8).toString("hex")}`;
  const handle = await open(temporary, "wx", 0o600);
  try {
    await handle.writeFile(`${JSON.stringify(value, null, 2)}\n`, "utf8");
    await handle.sync();
  } finally {
    await handle.close();
  }
  await chmod(temporary, 0o600);
  try {
    await rename(temporary, path);
  } catch (error) {
    await rm(temporary, { force: true });
    throw error;
  }
}

class CommandFailure extends Error {
  constructor(id, result) {
    super(`${id} failed with exit code ${result.exitCode}`);
    this.result = result;
  }
}

function defaultDependencies() {
  return {
    candidateSHA: process.env.ZAPNA_CANDIDATE_SHA,
    gitSHA: async () => (await runProcess(["git", "rev-parse", "HEAD"], { cwd: repoRoot, env: process.env })).stdout,
    runCommand: runProcess,
    startPostgres,
    writeDiagnostic: (message) => process.stderr.write(`${message.trim()}\n`),
  };
}

async function startPostgres() {
  const password = randomBytes(24).toString("hex");
  const hba = [
    "local all all trust",
    "host /^zapna_it_[0-9a-f]{32}$ zapna_core_migrator 0.0.0.0/0 scram-sha-256",
    "host /^zapna_it_[0-9a-f]{32}$ zapna_core_migrator ::/0 scram-sha-256",
    "host all zapna_core_migrator 0.0.0.0/0 reject",
    "host all zapna_core_migrator ::/0 reject",
    "host all all 0.0.0.0/0 scram-sha-256",
    "host all all ::/0 scram-sha-256",
    "",
  ].join("\n");
  const builder = new GenericContainer(postgresImage)
    .withEnvironment({ POSTGRES_USER: "postgres", POSTGRES_DB: "postgres", POSTGRES_PASSWORD: password })
    .withCopyContentToContainer([{ content: hba, target: "/tmp/zapna-pg-hba.conf" }])
    .withCommand(["postgres", "-c", "hba_file=/tmp/zapna-pg-hba.conf"])
    .withExposedPorts(5432)
    .withWaitStrategy(Wait.forLogMessage("database system is ready to accept connections"));
  const binding = builder.hostConfig?.PortBindings?.["5432/tcp"]?.[0];
  if (!binding) throw new Error("Testcontainers port binding is unavailable");
  binding.HostIp = "127.0.0.1";
  const container = await builder.start();
  const host = container.getHost();
  const port = container.getMappedPort(5432);
  if (host !== "127.0.0.1" && host !== "localhost") {
    await container.stop();
    throw new Error("PostgreSQL was not exposed on loopback");
  }
  return {
    clusterURL: `postgres://postgres:${password}@${host}:${port}/postgres?sslmode=disable`,
    secrets: [password],
    stop: async () => { await container.stop(); },
  };
}

function runProcess(argv, options) {
  return new Promise((resolvePromise, rejectPromise) => {
    const child = spawn(argv[0], argv.slice(1), { cwd: options.cwd, env: options.env, shell: false, windowsHide: true });
    let stdout = "";
    let stderr = "";
    child.stdout.setEncoding("utf8");
    child.stderr.setEncoding("utf8");
    child.stdout.on("data", (chunk) => { stdout += chunk; });
    child.stderr.on("data", (chunk) => { stderr += chunk; });
    child.on("error", rejectPromise);
    child.on("close", (code) => resolvePromise({ exitCode: code ?? 1, stdout, stderr }));
  });
}

function redact(value, secrets) {
  let safe = value.replace(/postgres(?:ql)?:\/\/[^\s]+/gi, "<redacted-url>");
  for (const secret of secrets) safe = safe.replaceAll(secret, "<redacted>");
  return safe;
}

async function main() {
  const options = parseArgs(process.argv.slice(2));
  const report = await runIntegration(options);
  process.stdout.write(`${report.result}\n`);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main().catch((error) => {
    process.stderr.write(`migration authority integration failed: ${error.message}\n`);
    process.exitCode = 1;
  });
}
