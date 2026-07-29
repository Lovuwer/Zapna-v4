import { spawn } from "node:child_process";
import { createHash, createHmac, pbkdf2Sync, randomBytes } from "node:crypto";
import { chmod, link, lstat, mkdir, open, readFile, rm, stat, unlink } from "node:fs/promises";
import { basename, dirname, isAbsolute, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { GenericContainer, Wait } from "testcontainers";

const postgresImage = "postgres:16.8-alpine@sha256:b0193ab17e40d8292932955de12d15f065ac9520ac382f6e661a52068e4c27b1";
const scriptDirectory = dirname(fileURLToPath(import.meta.url));
const repoRoot = resolve(scriptDirectory, "..", "..");
const coreRoot = resolve(repoRoot, "services", "core");
const acceptedSuites = new Set(["foundation", "orderroot", "all"]);
const gooseSelectors = [
  "RunWithOptionsContext", "UpByOneContext", "DownToContext", "UpToContext", "ResetContext", "RedoContext",
  "DownContext", "RunContext", "UpContext", "RunWithOptions", "UpByOne", "NewProvider", "DownTo", "UpTo",
  "Provider", "Reset", "Redo", "Down", "Run", "Up",
];
const gooseSelectorPattern = gooseSelectors.join("|");
const boundedRollbackSelector = "DownOneAtExactHeadForFixture";
const statementLogProbePassword = "v2-004-statement-log-probe-password-7a6f9d3c";
const statementLogProbeSalt = Buffer.alloc(16, 0x2a);
const statementLogProbeSaltedPassword = pbkdf2Sync(statementLogProbePassword, statementLogProbeSalt, 4096, 32, "sha256");
const statementLogProbeClientKey = createHmac("sha256", statementLogProbeSaltedPassword).update("Client Key").digest();
const statementLogProbeVerifier = `SCRAM-SHA-256$4096:${statementLogProbeSalt.toString("base64")}`
  + `$${createHash("sha256").update(statementLogProbeClientKey).digest("base64")}`
  + `:${createHmac("sha256", statementLogProbeSaltedPassword).update("Server Key").digest("base64")}`;
const statementLogProbeValues = [statementLogProbePassword, statementLogProbeVerifier];
const foundationReleaseID = "v2-004-foundation-evidence";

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
  if (options.suite !== "foundation") {
    throw new Error("consumer suite is unavailable until V2-068 owns its selectors");
  }
  const checkoutSHA = (await dependencies.gitSHA()).trim();
  if (!/^[a-f0-9]{40}$/.test(checkoutSHA)) throw new Error("checked-out HEAD SHA is invalid");
  const declaredSHA = dependencies.candidateSHA?.trim();
  if (declaredSHA !== undefined && !/^[a-f0-9]{40}$/.test(declaredSHA)) throw new Error("candidate SHA is invalid");
  if (declaredSHA !== undefined && declaredSHA !== checkoutSHA) {
    throw new Error("candidate SHA does not match checked-out HEAD");
  }
  const candidateStatus = await dependencies.gitCandidateStatus();
  if (candidateStatus.trim() !== "") throw new Error("candidate checkout has source changes");
  await requireMissingReport(options.reportPath);
  const candidateSHA = checkoutSHA;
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
    const baseEnvironment = buildChildEnvironment(process.env, {
      ZAPNA_AUTHORITY_TEST_CLUSTER_URL: postgres.clusterURL,
      ZAPNA_AUTHORITY_IMPLEMENTATION_EVIDENCE_DIR: artifactDirectory,
      ZAPNA_CANDIDATE_SHA: candidateSHA,
    });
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
    const attemptDirectory = resolve(artifactDirectory, foundationReleaseID);
    for (const name of ["authority.json", "migration.json"]) {
      const attemptPath = resolve(attemptDirectory, name);
      await assertImplementationArtifact(attemptPath, candidateSHA, name === "migration.json", basename(attemptDirectory));
      await promoteImplementationArtifact(attemptPath, resolve(artifactDirectory, name));
      await assertImplementationArtifact(resolve(artifactDirectory, name), candidateSHA, name === "migration.json", foundationReleaseID);
    }
    if (postgres.assertCredentialNotLogged) await postgres.assertCredentialNotLogged();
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
    try {
      await writeJSONOnce(options.reportPath, report);
    } finally {
      if (postgres) await postgres.stop();
    }
  }
}

export async function promoteImplementationArtifact(sourcePath, targetPath) {
  await requireRealDirectory(dirname(sourcePath), "source parent");
  await requireRealDirectory(dirname(targetPath), "target parent");
  await requireRegularFile(sourcePath, "source artifact");
  const payload = await readFile(sourcePath);
  try {
    await requireRegularFile(targetPath, "target artifact");
    const existing = await readFile(targetPath);
    if (existing.equals(payload)) return;
    throw new Error(`implementation artifact differs: ${targetPath}`);
  } catch (error) {
    if (error?.code !== "ENOENT") throw error;
  }
  const temporaryPath = `${targetPath}.tmp-${process.pid}-${randomBytes(8).toString("hex")}`;
  const handle = await open(temporaryPath, "wx", 0o600);
  try {
    await handle.writeFile(payload);
    await handle.sync();
  } finally {
    await handle.close();
  }
  await chmod(temporaryPath, 0o600);
  try {
    await link(temporaryPath, targetPath);
  } catch (error) {
    await rm(temporaryPath, { force: true });
    throw error;
  }
  await unlink(temporaryPath);
}

async function requireRealDirectory(path, label) {
  const info = await lstat(path);
  if (!info.isDirectory() || info.isSymbolicLink()) throw new Error(`${label} must be a real directory`);
}

async function requireRegularFile(path, label) {
  const info = await lstat(path);
  if (!info.isFile() || info.isSymbolicLink()) throw new Error(`${label} must be a regular file`);
}

async function requireMissingReport(path) {
  try {
    await stat(path);
    throw new Error("report already exists");
  } catch (error) {
    if (error?.code !== "ENOENT") throw error;
  }
}

function foundationCommands() {
  const authoritySelectors = [
    "TestAuthorityCutoverUpgradesHostileBaselineAndIsIdempotent",
    "TestAuthorityCutoverRollsBackEveryMutationClassAndRetries",
    "TestAuthorityCutoverRejectsHostilePreflightWithoutMutation",
    "TestAuthorityCutoverRejectsMissingCutoverAuthorityWithoutMutation",
    "TestAuthorityCutoverRejectsV2033DependencyACLDriftWithoutMutation",
    "TestAuthorityCutoverRejectsV2033DependencySecurityDriftAndRetries",
    "TestAuthorityCutoverPreservesLiveV2033FunctionInvocation",
    "TestMigrationAuthoritySerializesConcurrentJobs",
    "TestMigrationAuthorityEvidenceArtifacts",
    "TestMigrationAuthorityAllowsOwnerOwnedAdditiveFunctionAndRetries",
    "TestMigrationAuthorityRejectsMigratorOwnedAdditiveRelation",
    "TestMigrationAuthorityRejectsMigratorOwnedNonRelationObject",
    "TestMigrationAuthorityRejectsPermanentMigratorRelationAuthority",
    "TestMigrationAuthorityRejectsOwnerOwnedV2033NameOverloadBeforeMutation",
    "TestMigrationAuthorityRejectsNonPublicAdditiveRelation",
    "TestCutoverRejectsMigratorPrivilegeOnNonPublicSchema",
    "TestCutoverRejectsOwnerAuthorityOnNonPublicSchema",
    "TestMigrationAuthorityRejectsRuntimeDefaultACL",
    "TestMigrationAuthorityRejectsTemporarySchemaShadowing",
    "TestMigrationAuthorityRejectsOwnerAuthorityOnNonPublicSchema",
    "TestMigrationAuthorityRejectsUnsafeEffectiveOwnerDefaults",
    "TestCutoverAcceptsLegacyMissingOwnerDefaults",
    "TestCutoverAcceptsSafeOwnerDefaultsIdempotently",
    "TestCutoverRejectsHostileDefaultACLBeforeMutation",
    "TestExistingBaselineVerificationDoesNotRepairMissingRiverState",
    "TestExistingBaselineVerificationIsInventoryIdentical",
    "TestBoundedGlobalMigrationAuthorityCompatibility",
  ];
  const callerSelectors = [
    "TestRegistryStoreMigrationSeedsAndConstraints",
    "TestStoreIntegrationTenantRLSAndPlatformCasePath",
    "TestSecurityEventIntegrationMigration057RepairsStalePayloadBeforeSafeConstraint",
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
    "TestV2033ImportParserPrivileges",
    "TestV2033ImportParserPrivilegesFunctionACLInventory",
    "TestV2033ImportParserRawExecutor",
    "TestV2033ImportParserMaintenance",
  ];
  return [
    {
      id: "goose-entrypoint-discovery", cwd: "repo", selectors: [],
      argv: ["rg", "-n", `(?:goose\\.(${gooseSelectorPattern})|integrationdb\\.${boundedRollbackSelector})`, "services/core", "--glob", "*.go"],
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

export function normalizeRG(stdout) {
  const records = [];
  for (const line of stdout.split(/\r?\n/)) {
    const location = line.match(/^(.+?):(\d+):(.*)$/);
    if (!location) continue;
    const path = location[1].replaceAll("\\", "/");
    const lineNumber = Number(location[2]);
    for (const goose of location[3].matchAll(new RegExp(`goose\\.(${gooseSelectorPattern})`, "g"))) {
      records.push({ path, line: lineNumber, selector: goose[1] });
    }
    for (const rollback of location[3].matchAll(new RegExp(`integrationdb\\.${boundedRollbackSelector}\\(.*?,\\s*(\\d+)\\s*\\)`, "g"))) {
      records.push({ path, line: lineNumber, selector: boundedRollbackSelector, maximum_version: Number(rollback[1]) });
    }
  }
  return records.sort((left, right) => left.path.localeCompare(right.path) || left.line - right.line || left.selector.localeCompare(right.selector));
}

export function buildChildEnvironment(source, overrides) {
  const allowed = new Set([
    "PATH", "HOME", "USER", "LOGNAME", "TMPDIR", "TMP", "TEMP", "SHELL", "LANG", "LC_ALL", "TZ", "CI",
    "SystemRoot", "ComSpec", "PATHEXT", "GOCACHE", "GOMODCACHE", "GOPATH", "GOENV", "GOROOT", "GOTOOLCHAIN",
    "GOPROXY", "GOSUMDB", "GOPRIVATE", "GONOSUMDB", "GONOPROXY", "CGO_ENABLED", "CC", "CXX", "SSL_CERT_FILE",
    "SSL_CERT_DIR",
  ]);
  const environment = {};
  for (const key of allowed) {
    if (typeof source[key] === "string") environment[key] = source[key];
  }
  return { ...environment, GOENV: "off", ...overrides };
}

export async function assertImplementationArtifact(path, candidateSHA, boundaryMustPass, expectedReleaseID) {
  const payload = JSON.parse(await readFile(path, "utf8"));
  const expectedKeys = [
    "schema_version", "candidate_sha", "release_id", "command_kind", "started_at", "ended_at", "duration_ms",
    "prior_goose_version", "final_goose_version", "endpoint_sha256", "role_contract", "connection_boundary_contract",
    "owner_acl_contract", "security_definer_contract", "exit_code", "error_class",
  ];
  assertExactKeys(payload, expectedKeys, "implementation artifact");
  const expectedSchema = boundaryMustPass ? "v2-004.migration-run.v1" : "v2-004.migration-authority.v1";
  const expectedCommand = boundaryMustPass ? "migration_up" : "authority_cutover";
  if (payload.schema_version !== expectedSchema || payload.command_kind !== expectedCommand) {
    throw new Error("implementation artifact identity is invalid");
  }
  const startedNS = parseRFC3339Nano(payload.started_at);
  const endedNS = parseRFC3339Nano(payload.ended_at);
  if (!/^[a-f0-9]{40}$/.test(payload.candidate_sha) || !/^[a-f0-9]{64}$/.test(payload.endpoint_sha256) ||
      typeof payload.release_id !== "string" || payload.release_id.trim() === "" ||
      startedNS === null || endedNS === null || endedNS < startedNS ||
      !Number.isSafeInteger(payload.duration_ms) || payload.duration_ms < 0 ||
      !Number.isSafeInteger(payload.prior_goose_version) || payload.prior_goose_version < 0 ||
      !Number.isSafeInteger(payload.final_goose_version) || payload.final_goose_version < payload.prior_goose_version) {
    throw new Error("implementation artifact fields are invalid");
  }
  if (expectedReleaseID !== undefined && payload.release_id !== expectedReleaseID) {
    throw new Error("implementation artifact release identity is invalid");
  }
  if (BigInt(payload.duration_ms) !== (endedNS - startedNS) / 1_000_000n) {
    throw new Error("implementation artifact duration is invalid");
  }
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

function assertExactKeys(value, expected, label) {
  if (value === null || typeof value !== "object" || Array.isArray(value)) throw new Error(`${label} must be an object`);
  const actual = Object.keys(value).sort();
  const wanted = [...expected].sort();
  if (actual.length !== wanted.length || actual.some((key, index) => key !== wanted[index])) {
    throw new Error(`${label} schema is invalid`);
  }
}

function parseRFC3339Nano(value) {
  if (typeof value !== "string") return null;
  const match = value.match(/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.(\d{1,9}))?Z$/);
  if (!match) return null;
  const [, yearText, monthText, dayText, hourText, minuteText, secondText, fraction = ""] = match;
  const [year, month, day, hour, minute, second] = [yearText, monthText, dayText, hourText, minuteText, secondText].map(Number);
  if (month < 1 || month > 12 || day < 1 || day > 31 || hour > 23 || minute > 59 || second > 59) return null;
  const instant = new Date(0);
  instant.setUTCFullYear(year, month - 1, day);
  instant.setUTCHours(hour, minute, second, 0);
  if (instant.getUTCFullYear() !== year || instant.getUTCMonth() !== month - 1 || instant.getUTCDate() !== day ||
      instant.getUTCHours() !== hour || instant.getUTCMinutes() !== minute || instant.getUTCSeconds() !== second) return null;
  return BigInt(instant.getTime()) * 1_000_000n + BigInt(fraction.padEnd(9, "0"));
}

export async function writeJSONOnce(path, value) {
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
    await link(temporary, path);
  } catch (error) {
    await rm(temporary, { force: true });
    throw error;
  }
  await unlink(temporary);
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
    gitCandidateStatus: async () => (await runProcess(
      ["git", "status", "--porcelain=v1", "--untracked-files=all"], { cwd: repoRoot, env: process.env },
    )).stdout,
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
    .withCommand([
      "postgres", "-c", "hba_file=/tmp/zapna-pg-hba.conf", "-c", "log_statement=all", "-c", "logging_collector=on",
      "-c", "log_directory=/tmp/zapna-pg-log", "-c", "log_filename=postgresql.log",
    ])
    .withExposedPorts(5432)
    .withWaitStrategy(Wait.forListeningPorts());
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
    assertCredentialNotLogged: async () => {
      for (const probe of statementLogProbeValues) {
        const result = await container.exec(["grep", "-Fq", probe, "/tmp/zapna-pg-log/postgresql.log"]);
        if (result.exitCode === 0) throw new Error("migrator credential material reached PostgreSQL statement logs");
        if (result.exitCode !== 1) throw new Error("PostgreSQL statement-log custody check failed");
      }
    },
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
