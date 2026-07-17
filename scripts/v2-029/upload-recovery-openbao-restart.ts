import {
  chmodSync,
  closeSync,
  existsSync,
  fsyncSync,
  linkSync,
  lstatSync,
  openSync,
  readFileSync,
  unlinkSync,
  writeFileSync,
} from "node:fs";
import { dirname, isAbsolute, join, resolve } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

import {
  canonicalExternalRoot,
  requireDistinctNonAncestorRoots,
} from "./upload-rc-external-paths.ts";
import {
  runFixedCommand,
  sanitizedDeploymentToolEnvironment,
  type FixedCommand,
} from "./upload-rc-process.ts";

const compose = [
  "compose",
  "-f", "infra/v2-029-upload-evidence/compose.recovery-restore.yaml",
  "--profile", "recovery-restore",
] as const;
const service = "recovery-openbao";
const reportName = "backup-restore-report.json";
const maximumJSONBytes = 16 * 1024;
const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const sessionPattern = /^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/;
const sha256Pattern = /^[a-f0-9]{64}$/;
const startedAtPattern = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z$/;
const recoveryComposeEnvironment = [
  "ZAPNA_V2_029_RECOVERY_PROJECT",
  "ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE",
  "ZAPNA_V2_029_RECOVERY_STORAGE_CLIENT_NETWORK",
  "ZAPNA_V2_029_RECOVERY_VARIANT_ORIGIN_NETWORK",
  "ZAPNA_V2_029_RECOVERY_CLEAN_ROOM_DIRECTORY",
  "ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY",
  "ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY",
  "ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY",
  "ZAPNA_V2_029_OFFSITE_RESTORE_READER_CREDENTIALS_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_REPOSITORY_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_REPOSITORY_PASSWORD_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_CA_CERT_FILE",
  "ZAPNA_V2_029_UPLOAD_RESTORE_OPERATOR_AUTHORIZATION_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_POSTGRES_SERVICE_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_POSTGRES_SUPERUSER_PASSWORD_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_VARIANT_ORIGIN_CURL_CONFIG_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_AGE_IDENTITY_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_DATABASE_URL_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_AUTH_REFERENCE_HMAC_SECRET_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_STORAGE_DRAIN_URL_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_S3_CREDENTIALS_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_OPENBAO_TOKEN_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_INTERNAL_CA_CERT_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_OPENBAO_TLS_CERT_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_OPENBAO_TLS_KEY_FILE",
  "ZAPNA_V2_029_RECOVERY_S3_REGION",
  "ZAPNA_V2_029_RECOVERY_S3_BUCKET",
  "ZAPNA_V2_029_RECOVERY_S3_KMS_KEY_ID",
  "ZAPNA_V2_029_RECOVERY_S3_ENDPOINT",
  "ZAPNA_V2_029_RECOVERY_S3_ADDRESSING_STYLE",
] as const;

type RecoverySession = {
  schema_version: "v2-029.recovery-session.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  snapshot_id: string;
  snapshot_tag: string;
  source_root: string;
};

type RestartProof = {
  schema_version: "v2-029.openbao-restart-proof.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  compose_service: "recovery-openbao";
  container_id: string;
  started_at_before: string;
  started_at_after: string;
  sealed: true;
};

export function main(argv = process.argv.slice(2)): void {
  const { evidenceRoot: requestedEvidence, postAuthorityRoot: requestedPost } = parseArguments(argv);
  const evidenceRoot = canonicalExternalRoot(requestedEvidence, repoRoot, { mustExist: true });
  const postAuthorityRoot = canonicalExternalRoot(requestedPost, repoRoot, { mustExist: true });
  requireDistinctNonAncestorRoots(evidenceRoot, postAuthorityRoot);
  const sessionPath = join(evidenceRoot, `.${reportName}.session.json`);
  const session = requireSession(readBoundedJSON(sessionPath));
  requireRestorePhase(
    readBoundedJSON(join(evidenceRoot, `.${reportName}.${session.session_id}.openbao-restore.json`)),
    session,
  );

  const proofPath = join(postAuthorityRoot, "openbao-restart-proof.json");
  if (existsSync(proofPath)) {
    requireProof(readBoundedJSON(proofPath), session);
    return;
  }

  const environment = commandEnvironment();
  process.chdir(repoRoot);
  const beforeContainer = requireContainerID(run(["ps", "-q", service], environment).stdout.trim());
  const startedBefore = requireStartedAt(
    runDocker(["inspect", "--format={{.State.StartedAt}}", beforeContainer], environment).stdout.trim(),
  );
  run(["restart", service], environment);
  const afterContainer = requireContainerID(run(["ps", "-q", service], environment).stdout.trim());
  if (afterContainer !== beforeContainer) throw new Error("OpenBao restart replaced the recovery container");
  const startedAfter = requireStartedAt(
    runDocker(["inspect", "--format={{.State.StartedAt}}", afterContainer], environment).stdout.trim(),
  );
  if (startedAfter === startedBefore) throw new Error("OpenBao restart did not change its start time");
  run(["exec", "-T", service, "/openbao/config/operator-command.sh", "verify-sealed"], environment);

  writeAtomicProof(proofPath, {
    schema_version: "v2-029.openbao-restart-proof.v1",
    session_id: session.session_id,
    snapshot_binding_sha256: session.snapshot_binding_sha256,
    compose_service: service,
    container_id: afterContainer,
    started_at_before: startedBefore,
    started_at_after: startedAfter,
    sealed: true,
  });
}

function parseArguments(argv: string[]): { evidenceRoot: string; postAuthorityRoot: string } {
  if (argv.length !== 5 || argv[0] !== "restart" ||
      argv[1] !== "--evidence-root" || argv[3] !== "--post-authority-root" ||
      !isAbsolute(argv[2]) || !isAbsolute(argv[4])) {
    throw new Error("usage: restart --evidence-root <absolute-path> --post-authority-root <absolute-path>");
  }
  return { evidenceRoot: argv[2], postAuthorityRoot: argv[4] };
}

function run(argv: string[], environment: NodeJS.ProcessEnv) {
  return runCommand({
    phase_id: "recovery.openbao_restart",
    executable: "docker",
    argv: [...compose, ...argv],
    environment,
  });
}

function runDocker(argv: string[], environment: NodeJS.ProcessEnv) {
  return runCommand({
    phase_id: "recovery.openbao_inspect",
    executable: "docker",
    argv,
    environment,
  });
}

function runCommand(command: FixedCommand) {
  const result = runFixedCommand(command);
  if (result.exitCode !== 0) throw new Error("OpenBao restart command failed");
  return result;
}

function commandEnvironment(): NodeJS.ProcessEnv {
  const exact: NodeJS.ProcessEnv = {};
  for (const name of recoveryComposeEnvironment) {
    const value = process.env[name];
    if (value !== undefined) exact[name] = value;
  }
  return sanitizedDeploymentToolEnvironment(process.env, exact);
}

function requireSession(value: unknown): RecoverySession {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256",
    "snapshot_id", "snapshot_tag", "source_root",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-session.v1" ||
      typeof record.session_id !== "string" || !sessionPattern.test(record.session_id) ||
      typeof record.snapshot_binding_sha256 !== "string" || !sha256Pattern.test(record.snapshot_binding_sha256) ||
      typeof record.snapshot_id !== "string" || !sha256Pattern.test(record.snapshot_id) ||
      typeof record.snapshot_tag !== "string" ||
      !new RegExp(`^zapna-v2-029-upload-recovery-${sessionPattern.source.slice(1, -1)}$`).test(record.snapshot_tag) ||
      typeof record.source_root !== "string" || !isAbsolute(record.source_root) ||
      resolve(record.source_root) !== record.source_root) {
    throw new Error("recovery session is invalid");
  }
  return record as unknown as RecoverySession;
}

function requireRestorePhase(value: unknown, session: RecoverySession): void {
  requireExactObject(value, ["schema_version", "session_id", "snapshot_binding_sha256", "phase_id", "ok"]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-phase.v1" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      record.phase_id !== "openbao-restore" || record.ok !== true) {
    throw new Error("OpenBao restore phase is not bound to the recovery session");
  }
}

function requireProof(value: unknown, session: RecoverySession): RestartProof {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "compose_service",
    "container_id", "started_at_before", "started_at_after", "sealed",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.openbao-restart-proof.v1" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      record.compose_service !== service ||
      typeof record.container_id !== "string" || !sha256Pattern.test(record.container_id) ||
      typeof record.started_at_before !== "string" || !startedAtPattern.test(record.started_at_before) ||
      typeof record.started_at_after !== "string" || !startedAtPattern.test(record.started_at_after) ||
      record.started_at_before === record.started_at_after || record.sealed !== true) {
    throw new Error("OpenBao restart proof is invalid");
  }
  return record as unknown as RestartProof;
}

function requireContainerID(value: string): string {
  if (!sha256Pattern.test(value)) throw new Error("recovery OpenBao container identity is invalid");
  return value;
}

function requireStartedAt(value: string): string {
  if (!startedAtPattern.test(value)) {
    throw new Error("recovery OpenBao start time is invalid");
  }
  return value;
}

function readBoundedJSON(path: string): unknown {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 2 || stat.size > maximumJSONBytes) {
    throw new Error("recovery journal file is invalid");
  }
  const source = readFileSync(path, "utf8");
  let value: unknown;
  try {
    value = JSON.parse(source);
  } catch {
    throw new Error("recovery journal JSON is invalid");
  }
  return value;
}

function requireExactObject(value: unknown, keys: string[]): void {
  if (value === null || typeof value !== "object" || Array.isArray(value) ||
      JSON.stringify(Object.keys(value).sort()) !== JSON.stringify([...keys].sort())) {
    throw new Error("recovery journal schema is invalid");
  }
}

function writeAtomicProof(path: string, proof: RestartProof): void {
  const temporary = join(dirname(path), `.openbao-restart-proof.${process.pid}.tmp`);
  let fd: number | undefined;
  try {
    fd = openSync(temporary, "wx", 0o600);
    writeFileSync(fd, `${JSON.stringify(proof)}\n`, "utf8");
    fsyncSync(fd);
    closeSync(fd);
    fd = undefined;
    if (process.platform !== "win32") chmodSync(temporary, 0o600);
    linkSync(temporary, path);
  } finally {
    if (fd !== undefined) closeSync(fd);
    if (existsSync(temporary)) unlinkSync(temporary);
  }
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    main();
  } catch (error) {
    process.stderr.write(`${error instanceof Error ? error.message : "OpenBao restart failed"}\n`);
    process.exitCode = 1;
  }
}
