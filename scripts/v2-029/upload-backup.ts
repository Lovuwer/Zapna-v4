import {
  chmodSync,
  closeSync,
  existsSync,
  fsyncSync,
  linkSync,
  lstatSync,
  openSync,
  readFileSync,
  readdirSync,
  realpathSync,
  unlinkSync,
  writeFileSync,
} from "node:fs";
import { randomUUID } from "node:crypto";
import { basename, dirname, join, resolve } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

import { canonicalExternalReportPath, canonicalExternalRoot } from "./upload-rc-external-paths.ts";
import {
  runFixedCommand,
  sanitizedDeploymentToolEnvironment,
  type FixedCommand,
  type FixedCommandResult,
} from "./upload-rc-process.ts";

const maximumInputBytes = 32 * 1024;
const maximumReportBytes = 16 * 1024;
const maximumSnapshotBytes = 64 * 1024 * 1024 * 1024;
const cleanRoomPath = "/recovery/clean-room";
const recoveryReportName = "upload-recovery-report.json";
const exactResticVersion = "0.18.1";
const exactAgeVersion = "1.3.1";
const requiredStagingFiles = [
  "backup-input-report.json",
  "postgres.dump",
  "openbao.snapshot",
  "recovery-manifest.json",
  "deployment-inventory.json",
  "storage-keyring-escrow.json",
] as const;
const expectedRestoreOrder = [
  "postgres",
  "openbao",
  "objects",
  "re-seal",
  "rotate-credentials",
  "variant-origin",
  "cleanup",
] as const;

type Check = { rule_id: string; ok: true };
type CommandExit = { command_id: string; exit_code: 0 };
type ToolVersions = { restic: "0.18.1"; age: "1.3.1" };

export type BackupDependencies = {
  run: (command: FixedCommand) => FixedCommandResult;
};

export type BackupTargetReport = {
  schema_version: "v2-029.backup-target.v1";
  ok: true;
  checks: Check[];
};

export type BackupCreateReport = {
  schema_version: "v2-029.backup-create.v1";
  ok: true;
  tool_versions: ToolVersions;
  checks: Check[];
  command_exits: CommandExit[];
};

export type BackupPruneReport = {
  schema_version: "v2-029.backup-prune.v1";
  ok: true;
  tool_versions: { restic: "0.18.1" };
  checks: Check[];
  command_exits: CommandExit[];
};

export type BackupRestoreReport = {
  schema_version: "v2-029.backup-restore.v1";
  ok: true;
  tool_versions: ToolVersions;
  checks: Check[];
  command_exits: CommandExit[];
};

type TargetEvidence = {
  schema_version: "v2-029.offsite-target-evidence.v1";
  tls_verified: true;
  private_target: true;
  versioning_enabled: true;
  endpoint_distinct: true;
  host_distinct: true;
  failure_domain_distinct: true;
  credential_sets_distinct: true;
  writer_prefix_scoped: true;
  writer_lock_delete_only: true;
  pruner_attended_off_primary: true;
  pruner_absent_from_production_host: true;
  pruner_protected_versions_preserved: true;
  restore_reader_read_only_no_lock: true;
  production_objects_unreadable: true;
  target_admin_denied: true;
  restic_image: string;
  age_image: string;
};

type BackupInputEvidence = {
  schema_version: "v2-029.backup-input.v1";
  source_epoch_consistent: true;
  transfer_window_elapsed: true;
  pre_epoch_policy_denied: true;
  active_writes_drained: true;
  postgres_dump_complete: true;
  openbao_snapshot_complete: true;
  deployment_inventory_sanitized: true;
  recovery_manifest_finalized: true;
  final_epoch_unchanged: true;
  source_resume_pending: true;
};

type PrunerAuthorization = {
  schema_version: "v2-029.backup-pruner-authorization.v1";
  attended: true;
  off_primary: true;
  prefix_scoped: true;
  production_host_present: false;
  protected_noncurrent_versions_preserved: true;
  production_object_access: false;
  target_admin_access: false;
};

type RecoveryDrillEvidence = {
  schema_version: "v2-029.upload-recovery-drill.v1";
  dry_run_ok: true;
  apply_ok: true;
  source_epoch_unchanged: true;
  target_lease_verified: true;
  empty_targets_verified: true;
  postgres_restored: true;
  openbao_restored: true;
  objects_resealed: true;
  credentials_rotated: true;
  variant_origin_no_cache_verified: true;
  ephemeral_authority_removed: true;
  restore_order: string[];
};

const defaultDependencies: BackupDependencies = { run: runFixedCommand };

export function verifyBackupTarget(options: {
  evidenceFile: string;
  reportFile: string;
  repoRoot: string;
}): BackupTargetReport {
  const target = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  const evidence = requireTargetEvidence(readBoundedJSON(options.evidenceFile));
  if (!isPinnedImage(evidence.restic_image, exactResticVersion, "restic") ||
      !isPinnedImage(evidence.age_image, exactAgeVersion, "age")) {
    throw new Error("backup tool image identity is invalid");
  }
  const report: BackupTargetReport = {
    schema_version: "v2-029.backup-target.v1",
    ok: true,
    checks: [
      pass("target.private_tls"),
      pass("target.versioning"),
      pass("target.failure_domain_independent"),
      pass("target.identity_separation"),
      pass("target.writer_least_privilege"),
      pass("target.pruner_isolated"),
      pass("target.protected_versions"),
      pass("target.restore_reader_least_privilege"),
      pass("target.cross_store_access_denied"),
      pass("target.tool_images_pinned"),
    ],
  };
  writeAtomicReport(target.path, report);
  return report;
}

export function createBackup(options: {
  workdir: string;
  reportFile: string;
  repoRoot: string;
}, dependencies: Partial<BackupDependencies> = {}): BackupCreateReport {
  const target = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  const workdir = canonicalExternalRoot(options.workdir, options.repoRoot, { mustExist: true });
  requireBackupInputEvidence(readBoundedJSON(join(workdir, "backup-input-report.json")));
  for (const name of requiredStagingFiles) {
    const maximum = name === "postgres.dump" || name === "openbao.snapshot"
      ? maximumSnapshotBytes
      : maximumInputBytes * 1024;
    requireRegularFile(join(workdir, name), maximum);
  }
  const plaintext = join(workdir, "storage-keyring-escrow.json");
  const ciphertext = join(workdir, "storage-keyring-escrow.age");
  requireAbsent(ciphertext);

  const execute = commandExecutor(dependencies);
  const age = execute({
    phase_id: "backup.age_version",
    executable: "age",
    argv: ["--version"],
    environment: backupEnvironment(),
  });
  requireAgeVersion(age.stdout);
  const restic = execute({
    phase_id: "backup.restic_version",
    executable: "restic",
    argv: ["version"],
    environment: backupEnvironment(),
  });
  requireResticVersion(restic.stdout);

  execute({
    phase_id: "backup.keyring_escrow_encrypted",
    executable: "age",
    argv: [
      "--encrypt",
      "--recipients-file", "/run/secrets/upload_backup_age_recipients",
      "--output", ciphertext,
      plaintext,
    ],
    environment: backupEnvironment(),
  });
  requireRegularFile(ciphertext, maximumInputBytes * 1024);
  unlinkSync(plaintext);

  const snapshot = execute({
    phase_id: "backup.snapshot_created",
    executable: "restic",
    argv: ["backup", "--json", "--no-scan", "--tag", "zapna-v2-029-upload-recovery", "--", workdir],
    environment: backupEnvironment(),
  });
  requireResticBackupSummary(snapshot.stdout);
  execute({
    phase_id: "backup.repository_checked",
    executable: "restic",
    argv: ["check", "--read-data"],
    environment: backupEnvironment(),
  });

  const report: BackupCreateReport = {
    schema_version: "v2-029.backup-create.v1",
    ok: true,
    tool_versions: { restic: exactResticVersion, age: exactAgeVersion },
    checks: [
      pass("backup.source_epoch_consistent"),
      pass("backup.staging_complete"),
      pass("backup.keyring_escrow_encrypted"),
      pass("backup.snapshot_complete"),
      pass("backup.repository_checked"),
    ],
    command_exits: execute.exits,
  };
  writeAtomicReport(target.path, report);
  return report;
}

export function pruneBackup(options: {
  authorizationFile: string;
  reportFile: string;
  repoRoot: string;
}, dependencies: Partial<BackupDependencies> = {}): BackupPruneReport {
  const target = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  requirePrunerAuthorization(readBoundedJSON(options.authorizationFile));
  const execute = commandExecutor(dependencies);
  const version = execute({
    phase_id: "backup.restic_version",
    executable: "restic",
    argv: ["version"],
    environment: backupEnvironment(),
  });
  requireResticVersion(version.stdout);
  execute({
    phase_id: "backup.retention_pruned",
    executable: "restic",
    argv: [
      "forget", "--keep-within", "30d", "--keep-daily", "7", "--keep-weekly", "5",
      "--keep-monthly", "12", "--prune",
    ],
    environment: backupEnvironment(),
  });
  execute({
    phase_id: "backup.repository_checked",
    executable: "restic",
    argv: ["check", "--read-data"],
    environment: backupEnvironment(),
  });
  const report: BackupPruneReport = {
    schema_version: "v2-029.backup-prune.v1",
    ok: true,
    tool_versions: { restic: exactResticVersion },
    checks: [
      pass("backup.pruner_attended"),
      pass("backup.pruner_off_primary"),
      pass("backup.retention_applied"),
      pass("backup.protected_versions_preserved"),
      pass("backup.repository_checked"),
    ],
    command_exits: execute.exits,
  };
  writeAtomicReport(target.path, report);
  return report;
}

export function drillBackup(options: {
  cleanRoomRoot: string;
  snapshotReport: string;
  recoveryReport: string;
  reportFile: string;
  repoRoot: string;
}, dependencies: Partial<BackupDependencies> = {}): BackupRestoreReport {
  const target = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  const cleanRoom = canonicalExternalRoot(options.cleanRoomRoot, options.repoRoot, {
    mustExist: true,
    requireEmpty: true,
  });
  requireBackupCreateReport(readBoundedJSON(options.snapshotReport));
  const recovery = requireRecoveryDrillEvidence(readBoundedJSON(options.recoveryReport));
  if (JSON.stringify(recovery.restore_order) !== JSON.stringify(expectedRestoreOrder)) {
    throw new Error("recovery restore order is invalid");
  }

  const execute = commandExecutor(dependencies);
  const age = execute({
    phase_id: "backup.age_version",
    executable: "age",
    argv: ["--version"],
    environment: backupEnvironment(),
  });
  requireAgeVersion(age.stdout);
  const restic = execute({
    phase_id: "backup.restic_version",
    executable: "restic",
    argv: ["version"],
    environment: backupEnvironment(),
  });
  requireResticVersion(restic.stdout);
  execute({
    phase_id: "backup.repository_checked",
    executable: "restic",
    argv: ["check", "--read-data"],
    environment: backupEnvironment(),
  });
  execute({
    phase_id: "backup.snapshot_restored",
    executable: "restic",
    argv: ["restore", "latest", "--target", cleanRoom, "--verify"],
    environment: backupEnvironment(),
  });
  if (readdirSync(cleanRoom).length === 0) throw new Error("clean-room restore is empty");

  const report: BackupRestoreReport = {
    schema_version: "v2-029.backup-restore.v1",
    ok: true,
    tool_versions: { restic: exactResticVersion, age: exactAgeVersion },
    checks: [
      pass("restore.clean_room_empty"),
      pass("restore.repository_checked"),
      pass("restore.snapshot_restored"),
      pass("restore.go_dry_run_applied"),
      pass("restore.source_epoch_unchanged"),
      pass("restore.target_lease_verified"),
      pass("restore.targets_restored"),
      pass("restore.objects_resealed"),
      pass("restore.credentials_rotated"),
      pass("restore.variant_origin_no_cache"),
      pass("restore.ephemeral_authority_removed"),
    ],
    command_exits: execute.exits,
  };
  writeAtomicReport(target.path, report);
  return report;
}

export function runCLI(args: string[], dependencies: Partial<BackupDependencies> = {}): number {
  const command = args[0];
  const report = valueAfter(args, "--report");
  if (!report) return writeCLIError(command);
  try {
    switch (command) {
      case "verify-target": {
        const evidence = valueAfter(args, "--require-offsite-evidence");
        if (!evidence || !exactArgs(args, [command, "--require-offsite-evidence", evidence, "--report", report])) {
          return writeCLIError(command);
        }
        const result = verifyBackupTarget({ evidenceFile: evidence, reportFile: report, repoRoot: repositoryRoot() });
        process.stdout.write(`${JSON.stringify(result)}\n`);
        return 0;
      }
      case "create": {
        const workdir = valueAfter(args, "--workdir");
        if (!workdir || !exactArgs(args, [command, "--workdir", workdir, "--report", report])) return writeCLIError(command);
        const result = createBackup({ workdir, reportFile: report, repoRoot: repositoryRoot() }, dependencies);
        process.stdout.write(`${JSON.stringify(result)}\n`);
        return 0;
      }
      case "prune": {
        const authorization = valueAfter(args, "--authorization-file");
        if (!authorization || !exactArgs(args, [command, "--authorization-file", authorization, "--report", report])) {
          return writeCLIError(command);
        }
        const result = pruneBackup({ authorizationFile: authorization, reportFile: report, repoRoot: repositoryRoot() }, dependencies);
        process.stdout.write(`${JSON.stringify(result)}\n`);
        return 0;
      }
      case "drill": {
        const snapshot = valueAfter(args, "--snapshot-report");
        if (!snapshot || !exactArgs(args, [command, "--clean-room", "--snapshot-report", snapshot, "--report", report])) {
          return writeCLIError(command);
        }
        const result = drillBackup({
          cleanRoomRoot: cleanRoomPath,
          snapshotReport: snapshot,
          recoveryReport: join(dirname(snapshot), recoveryReportName),
          reportFile: report,
          repoRoot: repositoryRoot(),
        }, dependencies);
        process.stdout.write(`${JSON.stringify(result)}\n`);
        return 0;
      }
      default:
        return writeCLIError(command);
    }
  } catch {
    return writeCLIError(command, "backup.failed");
  }
}

function requireTargetEvidence(value: unknown): TargetEvidence {
  const keys = [
    "schema_version", "tls_verified", "private_target", "versioning_enabled", "endpoint_distinct",
    "host_distinct", "failure_domain_distinct", "credential_sets_distinct", "writer_prefix_scoped",
    "writer_lock_delete_only", "pruner_attended_off_primary", "pruner_absent_from_production_host",
    "pruner_protected_versions_preserved", "restore_reader_read_only_no_lock",
    "production_objects_unreadable", "target_admin_denied", "restic_image", "age_image",
  ];
  requireExactObject(value, keys);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.offsite-target-evidence.v1" ||
      keys.slice(1, -2).some((key) => record[key] !== true) ||
      typeof record.restic_image !== "string" || typeof record.age_image !== "string") {
    throw new Error("offsite target evidence is invalid");
  }
  return record as unknown as TargetEvidence;
}

function requireBackupInputEvidence(value: unknown): BackupInputEvidence {
  const keys = [
    "schema_version", "source_epoch_consistent", "transfer_window_elapsed", "pre_epoch_policy_denied",
    "active_writes_drained",
    "postgres_dump_complete", "openbao_snapshot_complete", "deployment_inventory_sanitized",
    "recovery_manifest_finalized", "final_epoch_unchanged", "source_resume_pending",
  ];
  requireExactObject(value, keys);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.backup-input.v1" || keys.slice(1).some((key) => record[key] !== true)) {
    throw new Error("backup input evidence is invalid");
  }
  return record as unknown as BackupInputEvidence;
}

function requirePrunerAuthorization(value: unknown): PrunerAuthorization {
  const keys = [
    "schema_version", "attended", "off_primary", "prefix_scoped", "production_host_present",
    "protected_noncurrent_versions_preserved", "production_object_access", "target_admin_access",
  ];
  requireExactObject(value, keys);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.backup-pruner-authorization.v1" ||
      record.attended !== true || record.off_primary !== true || record.prefix_scoped !== true ||
      record.production_host_present !== false || record.protected_noncurrent_versions_preserved !== true ||
      record.production_object_access !== false || record.target_admin_access !== false) {
    throw new Error("backup pruner authorization is invalid");
  }
  return record as unknown as PrunerAuthorization;
}

function requireBackupCreateReport(value: unknown): BackupCreateReport {
  requireExactObject(value, ["schema_version", "ok", "tool_versions", "checks", "command_exits"]);
  const record = value as Record<string, unknown>;
  requireExactObject(record.tool_versions, ["restic", "age"]);
  const tools = record.tool_versions as Record<string, unknown>;
  if (record.schema_version !== "v2-029.backup-create.v1" || record.ok !== true ||
      tools.restic !== exactResticVersion || tools.age !== exactAgeVersion) {
    throw new Error("backup snapshot report is invalid");
  }
  requireChecks(record.checks, [
    "backup.source_epoch_consistent",
    "backup.staging_complete",
    "backup.keyring_escrow_encrypted",
    "backup.snapshot_complete",
    "backup.repository_checked",
  ]);
  requireCommandExits(record.command_exits, [
    "backup.age_version",
    "backup.restic_version",
    "backup.keyring_escrow_encrypted",
    "backup.snapshot_created",
    "backup.repository_checked",
  ]);
  return record as unknown as BackupCreateReport;
}

function requireRecoveryDrillEvidence(value: unknown): RecoveryDrillEvidence {
  const keys = [
    "schema_version", "dry_run_ok", "apply_ok", "source_epoch_unchanged", "target_lease_verified",
    "empty_targets_verified", "postgres_restored", "openbao_restored", "objects_resealed",
    "credentials_rotated", "variant_origin_no_cache_verified", "ephemeral_authority_removed", "restore_order",
  ];
  requireExactObject(value, keys);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.upload-recovery-drill.v1" ||
      keys.slice(1, -1).some((key) => record[key] !== true) ||
      !Array.isArray(record.restore_order) ||
      record.restore_order.some((entry) => typeof entry !== "string")) {
    throw new Error("upload recovery drill evidence is invalid");
  }
  return record as unknown as RecoveryDrillEvidence;
}

function commandExecutor(dependencies: Partial<BackupDependencies>) {
  const run = dependencies.run ?? defaultDependencies.run;
  const exits: CommandExit[] = [];
  type Executor = ((command: FixedCommand) => FixedCommandResult) & { exits: CommandExit[] };
  const execute = ((command: FixedCommand): FixedCommandResult => {
    let result: FixedCommandResult;
    try {
      result = run(command);
    } catch {
      throw new Error("backup command failed");
    }
    if (result.exitCode !== 0 || typeof result.stdout !== "string" ||
        Buffer.byteLength(result.stdout, "utf8") > 64 * 1024) {
      throw new Error("backup command failed");
    }
    exits.push({ command_id: command.phase_id, exit_code: 0 });
    return { exitCode: 0, stdout: result.stdout };
  }) as Executor;
  execute.exits = exits;
  return execute;
}

function backupEnvironment(): NodeJS.ProcessEnv {
  const names = [
    "RESTIC_REPOSITORY", "RESTIC_REPOSITORY_FILE", "RESTIC_PASSWORD_FILE",
    "AWS_SHARED_CREDENTIALS_FILE", "AWS_PROFILE", "AWS_REGION", "AWS_DEFAULT_REGION",
    "AWS_CA_BUNDLE", "AWS_EC2_METADATA_DISABLED", "SSL_CERT_FILE",
  ];
  const exact: NodeJS.ProcessEnv = {};
  for (const name of names) {
    const value = process.env[name];
    if (value !== undefined) exact[name] = value;
  }
  return sanitizedDeploymentToolEnvironment(process.env, exact);
}

function requireResticVersion(output: string): "0.18.1" {
  if (!/^restic 0\.18\.1 compiled with go[0-9.]+ on [a-z0-9_-]+\/[a-z0-9_-]+\r?\n?$/.test(output)) {
    throw new Error("restic version identity is invalid");
  }
  return exactResticVersion;
}

function requireAgeVersion(output: string): "1.3.1" {
  if (!/^v1\.3\.1\r?\n?$/.test(output)) throw new Error("age version identity is invalid");
  return exactAgeVersion;
}

function requireResticBackupSummary(output: string): void {
  let summaries = 0;
  for (const line of output.split(/\r?\n/)) {
    if (line.length === 0) continue;
    let value: unknown;
    try {
      value = JSON.parse(line);
    } catch {
      throw new Error("restic backup evidence is invalid");
    }
    if (!isObject(value) || value.message_type !== "summary") continue;
    if (typeof value.snapshot_id !== "string" || !/^[a-f0-9]{64}$/.test(value.snapshot_id) ||
        !isNonNegativeInteger(value.total_files_processed) ||
        !isNonNegativeInteger(value.total_bytes_processed)) {
      throw new Error("restic backup summary is invalid");
    }
    summaries += 1;
  }
  if (summaries !== 1) throw new Error("restic backup summary is incomplete");
}

function isPinnedImage(value: string, version: string, binary: "restic" | "age"): boolean {
  const escaped = version.replaceAll(".", "\\.");
  const tag = binary === "age" ? `v?${escaped}` : escaped;
  return new RegExp(`^[a-z0-9._/-]*${binary}:${tag}@sha256:[a-f0-9]{64}$`).test(value);
}

function readBoundedJSON(path: string): unknown {
  requireRegularFile(path, maximumInputBytes);
  const source = readFileSync(path, "utf8");
  try {
    return JSON.parse(source);
  } catch {
    throw new Error("backup JSON evidence is invalid");
  }
}

function requireRegularFile(path: string, maximumBytes: number): void {
  const lexical = resolve(path);
  const stat = lstatSync(lexical);
  if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 2 || stat.size > maximumBytes ||
      !samePath(realpathSync(lexical), lexical)) {
    throw new Error("backup input file is invalid");
  }
}

function requireAbsent(path: string): void {
  if (existsSync(path)) throw new Error("backup output already exists");
}

function requireExactObject(value: unknown, keys: string[]): asserts value is Record<string, unknown> {
  if (!isObject(value) || JSON.stringify(Object.keys(value).sort()) !== JSON.stringify([...keys].sort())) {
    throw new Error("backup evidence schema is invalid");
  }
}

function requireChecks(value: unknown, expected: string[]): void {
  if (!Array.isArray(value) || value.length !== expected.length) throw new Error("backup checks are invalid");
  for (const [index, check] of value.entries()) {
    requireExactObject(check, ["rule_id", "ok"]);
    if (check.rule_id !== expected[index] || check.ok !== true) throw new Error("backup checks are invalid");
  }
}

function requireCommandExits(value: unknown, expected: string[]): void {
  if (!Array.isArray(value) || value.length !== expected.length) throw new Error("backup command evidence is invalid");
  for (const [index, exit] of value.entries()) {
    requireExactObject(exit, ["command_id", "exit_code"]);
    if (exit.command_id !== expected[index] || exit.exit_code !== 0) throw new Error("backup command evidence is invalid");
  }
}

function writeAtomicReport(path: string, report: unknown): void {
  const source = `${JSON.stringify(report)}\n`;
  if (Buffer.byteLength(source, "utf8") > maximumReportBytes) throw new Error("backup report is too large");
  const temp = join(dirname(path), `.${basename(path)}.${randomUUID()}.tmp`);
  let fd: number | undefined;
  try {
    fd = openSync(temp, "wx", 0o600);
    writeFileSync(fd, source, "utf8");
    fsyncSync(fd);
    closeSync(fd);
    fd = undefined;
    if (process.platform !== "win32") chmodSync(temp, 0o600);
    linkSync(temp, path);
  } finally {
    if (fd !== undefined) closeSync(fd);
    if (existsSync(temp)) unlinkSync(temp);
  }
}

function pass(rule_id: string): Check {
  return { rule_id, ok: true };
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function samePath(left: string, right: string): boolean {
  return process.platform === "win32" ? left.toLowerCase() === right.toLowerCase() : left === right;
}

function isNonNegativeInteger(value: unknown): value is number {
  return Number.isSafeInteger(value) && (value as number) >= 0;
}

function valueAfter(args: string[], name: string): string | undefined {
  const index = args.indexOf(name);
  return index >= 0 ? args[index + 1] : undefined;
}

function exactArgs(actual: string[], expected: string[]): boolean {
  return actual.length === expected.length && actual.every((value, index) => value === expected[index]);
}

function writeCLIError(command = "invalid", rule = "cli.arguments"): number {
  process.stdout.write(`${JSON.stringify({
    schema_version: "v2-029.backup-cli.v1",
    command: /^[a-z-]{1,32}$/.test(command) ? command : "invalid",
    ok: false,
    failed_rule_ids: [rule],
  })}\n`);
  return 1;
}

function repositoryRoot(): string {
  return resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
}

const invokedPath = process.argv[1] ? resolve(process.argv[1]) : "";
if (invokedPath && invokedPath === resolve(fileURLToPath(import.meta.url))) {
  process.exitCode = runCLI(process.argv.slice(2));
}
