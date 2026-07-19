import {
  chmodSync,
  closeSync,
  constants,
  existsSync,
  fstatSync,
  fsyncSync,
  linkSync,
  lstatSync,
  openSync,
  readFileSync,
  readSync,
  realpathSync,
  rmSync,
  unlinkSync,
  writeFileSync,
} from "node:fs";
import { createHash, randomUUID } from "node:crypto";
import {
  basename,
  dirname,
  isAbsolute,
  join,
  posix as posixPath,
  resolve,
  win32 as win32Path,
} from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

import { canonicalExternalReportPath, canonicalExternalRoot } from "./upload-rc-external-paths.ts";
import {
  runFixedCommand,
  sanitizedDeploymentToolEnvironment,
  type FixedCommand,
  type FixedCommandResult,
} from "./upload-rc-process.ts";
import { recordReleaseProducerArtifact } from "./upload-release-producer-session.ts";
import { parseUniqueJSON } from "./upload-unique-json.ts";

const maximumInputBytes = 32 * 1024;
const maximumReportBytes = 16 * 1024;
const maximumSnapshotBytes = 64 * 1024 * 1024 * 1024;
const cleanRoomPath = "/recovery/clean-room";
const exactResticVersion = "0.18.1";
const exactAgeVersion = "1.3.1";
const snapshotTagPrefix = "zapna-v2-029-upload-recovery-";
const recoveryPhaseSchema = "v2-029.recovery-phase.v1";
const recoveryAuthorityRoot = "/run/recovery-authority";
const recoveryPreAuthorityRoot = `${recoveryAuthorityRoot}/pre`;
const recoveryPostAuthorityRoot = `${recoveryAuthorityRoot}/post`;
const recoveryOperatorAuthorization = "/run/secrets/upload_restore_operator_authorization";
const recoveryVariantCurlConfig = "/run/secrets/upload_recovery_variant_origin_curl_config";
const recoveryAgeIdentity = "/run/secrets/upload_recovery_age_identity";
const requiredStagingFiles = [
  "backup-input-report.json",
  "postgres.dump",
  "openbao.snapshot",
  "recovery-manifest.json",
  "deployment-inventory.json",
  "storage-keyring-escrow.json",
] as const;
const expectedRestoreOrder = [
  "cleanroom-verified",
  "decrypt-keyring",
  "postgres",
  "openbao-restore",
  "openbao-restart-verified",
  "openbao-unseal",
  "go-dry-run",
  "go-apply",
  "reconcile-runtime-credentials",
  "variant-origin",
  "cleanup",
] as const;
const recoveryVariantCandidateSQL = `
SELECT btrim(variant.opaque_reference) || '|' || encode(variant.content_sha256, 'hex')
FROM product_image_variant variant
JOIN upload_object parent
  ON parent.tenant_id = variant.tenant_id
 AND parent.store_id = variant.store_id
 AND parent.outlet_id = variant.outlet_id
 AND parent.upload_id = variant.parent_upload_id
JOIN upload_guard_policy guard
  ON guard.tenant_id = variant.tenant_id
 AND guard.store_id = variant.store_id
 AND guard.outlet_id = variant.outlet_id
 AND guard.guard_key = 'uploads.product_image.public_variants.enabled'
WHERE variant.tenant_id = '11111111-1111-4111-8111-111111111111'::uuid
  AND variant.store_id = '22222222-2222-4222-8222-222222222222'::uuid
  AND variant.outlet_id = '33333333-3333-4333-8333-333333333333'::uuid
  AND parent.state = 'ready'
  AND parent.scan_state = 'clean'
  AND parent.processing_state = 'complete'
  AND guard.enabled = true
ORDER BY variant.created_at DESC
LIMIT 1;
`.trim();

type Check = { rule_id: string; ok: true };
type CommandExit = { command_id: string; exit_code: 0 };
type ToolVersions = { restic: "0.18.1"; age: "1.3.1" };
type EvidenceSnapshotDependencies = {
  afterEvidenceOpen?: () => void;
};

export type BackupDependencies = {
  run: (command: FixedCommand) => FixedCommandResult;
  generateSessionID: () => string;
  removeFile: (path: string) => void;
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

type SourceCleanupReport = {
  schema_version: "v2-029.source-cleanup.v1";
  maintenance_epoch: string;
  source_lease_id: string;
  manifest_sha256: string;
  backup_create_sha256: string;
  cleanup: [
    "database_snapshot_work_file_removed",
    "openbao_snapshot_work_file_removed",
    "plaintext_storage_keyring_removed",
  ];
};

type SourceCleanupBinding = {
  databasePath: string;
  openBaoPath: string;
  keyringPath: string;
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
  recovery_tools_image: string;
};
type TargetEvidenceBooleanKey = {
  [Key in keyof TargetEvidence]: TargetEvidence[Key] extends true ? Key : never;
}[keyof TargetEvidence];
const targetEvidenceBooleanRequirements = {
  tls_verified: true,
  private_target: true,
  versioning_enabled: true,
  endpoint_distinct: true,
  host_distinct: true,
  failure_domain_distinct: true,
  credential_sets_distinct: true,
  writer_prefix_scoped: true,
  writer_lock_delete_only: true,
  pruner_attended_off_primary: true,
  pruner_absent_from_production_host: true,
  pruner_protected_versions_preserved: true,
  restore_reader_read_only_no_lock: true,
  production_objects_unreadable: true,
  target_admin_denied: true,
} satisfies Record<TargetEvidenceBooleanKey, true>;
const targetEvidenceBooleanKeys = Object.keys(targetEvidenceBooleanRequirements) as TargetEvidenceBooleanKey[];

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

type SnapshotAuthority = {
  schema_version: "v2-029.backup-snapshot-authority.v1";
  snapshot_id: string;
  tag: string;
  source_root: string;
};

type RecoveryPhaseReport = {
  schema_version: "v2-029.recovery-phase.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  phase_id: string;
  ok: true;
  authority_revoked?: true;
};

type RecoverySession = {
  schema_version: "v2-029.recovery-session.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  snapshot_id: string;
  snapshot_tag: string;
  source_root: string;
};

type RecoveryMaterializationReport = {
  schema_version: "v2-029.recovery-materialization.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  tool_versions: ToolVersions;
  command_exits: [
    { command_id: "backup.age_version"; exit_code: 0 },
    { command_id: "backup.restic_version"; exit_code: 0 },
    { command_id: "backup.repository_checked"; exit_code: 0 },
    { command_id: "backup.snapshot_selected"; exit_code: 0 },
    { command_id: "backup.snapshot_restored"; exit_code: 0 },
  ];
};

type RecoverySensitiveCleanupReport = {
  schema_version: "v2-029.recovery-sensitive-cleanup.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  restored_root_removed: true;
  ephemeral_authority_removed: true;
};

type RecoverySensitiveCleanupIntent = {
  schema_version: "v2-029.recovery-sensitive-cleanup-intent.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  cleanup_started: true;
};

type CleanroomProof = {
  schema_version: "v2-029.cleanroom-proof.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  compose_project: string;
  openbao_container_id: string;
  postgres_container_id: string;
  openbao_volume_name: string;
  postgres_volume_name: string;
  volumes_absent_before: true;
  openbao_uninitialized_before: true;
  postgres_upload_schema_absent_before: true;
};

type OpenBaoCeremony = {
  schema_version: "v2-029.openbao-restore-ceremony.v2";
  session_id: string;
  snapshot_binding_sha256: string;
  container_id: string;
  volume_name: string;
  root_token: string;
  unseal_shares: string[];
};

export type RecoveryRestartRequiredReport = {
  schema_version: "v2-029.recovery-restart-required.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  completed_phase: "openbao-restore";
  next_phase: "openbao-restart-verified";
  ok: true;
};

type OpenBaoRotationState = {
  schema_version: "v2-029.openbao-runtime-rotation.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  runtime_token: string;
  runtime_accessor: string;
  provisioner_accessor: string;
  replaced_runtime_accessors: string[];
};

const defaultDependencies: BackupDependencies = {
  run: runFixedCommand,
  generateSessionID: randomUUID,
  removeFile: unlinkSync,
};

export function verifyBackupTarget(options: {
  evidenceFile: string;
  reportFile: string;
  repoRoot: string;
}, snapshotDependencies: EvidenceSnapshotDependencies = {}): BackupTargetReport {
  const reportPath = externalReportPath(options.reportFile, options.repoRoot);
  const evidence = requireTargetEvidence(readPrivateExternalEvidenceJSON(
    options.evidenceFile,
    options.repoRoot,
    snapshotDependencies,
  ));
  const expectedRecoveryToolsImage = process.env.ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE;
  if (expectedRecoveryToolsImage === undefined ||
      !isImmutableImageReference(expectedRecoveryToolsImage) ||
      evidence.recovery_tools_image !== expectedRecoveryToolsImage) {
    throw new Error("backup tool image identity is invalid");
  }
  if (existsSync(reportPath)) {
    const existing = requireBackupTargetReport(readBoundedJSON(reportPath));
    recordReleaseProducerArtifact(reportPath, "backup-target");
    return existing;
  }
  const target = canonicalExternalReportPath(reportPath, options.repoRoot);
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
  recordReleaseProducerArtifact(target.path, "backup-target");
  return report;
}

export function createBackup(options: {
  workdir: string;
  reportFile: string;
  repoRoot: string;
  maintenanceEpoch?: string;
  sourceLeaseID?: string;
  sourceCleanupReport?: string;
}, dependencies: Partial<BackupDependencies> = {}): BackupCreateReport {
  const target = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  const privateAuthority = snapshotAuthorityPath(target.path);
  if (existsSync(privateAuthority)) {
    requireRegularFile(privateAuthority, maximumReportBytes);
    (dependencies.removeFile ?? defaultDependencies.removeFile)(privateAuthority);
    requireAbsent(privateAuthority);
  }
  const cleanupOptionCount = [
    options.maintenanceEpoch,
    options.sourceLeaseID,
    options.sourceCleanupReport,
  ].filter((value) => value !== undefined).length;
  if (cleanupOptionCount !== 0 && cleanupOptionCount !== 3) {
    throw new Error("source cleanup evidence options are incomplete");
  }
  const cleanupTarget = options.sourceCleanupReport === undefined
    ? undefined
    : canonicalExternalReportPath(options.sourceCleanupReport, options.repoRoot).path;
  const workdir = canonicalExternalRoot(options.workdir, options.repoRoot, { mustExist: true });
  requireBackupInputEvidence(readBoundedJSON(join(workdir, "backup-input-report.json")));
  for (const name of requiredStagingFiles) {
    const maximum = name === "postgres.dump" || name === "openbao.snapshot"
      ? maximumSnapshotBytes
      : maximumInputBytes * 1024;
    requireRegularFile(join(workdir, name), maximum);
  }
  const cleanupBinding = cleanupOptionCount === 3
    ? requireSourceCleanupBinding(workdir, options.maintenanceEpoch as string)
    : undefined;
  const plaintext = join(workdir, "storage-keyring-escrow.json");
  const ciphertext = join(workdir, "storage-keyring-escrow.age");
  if (existsSync(ciphertext)) {
    requireRegularFile(ciphertext, maximumInputBytes * 1024);
    (dependencies.removeFile ?? defaultDependencies.removeFile)(ciphertext);
    requireAbsent(ciphertext);
  }

  const execute = commandExecutor(dependencies);
  const sessionID = (dependencies.generateSessionID ?? defaultDependencies.generateSessionID)();
  requireCanonicalSessionID(sessionID);
  const snapshotTag = `${snapshotTagPrefix}${sessionID}`;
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

  const snapshot = execute({
    phase_id: "backup.snapshot_created",
    executable: "restic",
    argv: [
      "backup", "--json", "--no-scan", "--tag", snapshotTag,
      "--exclude", plaintext, "--", workdir,
    ],
    environment: backupEnvironment(),
  });
  const snapshotID = requireResticBackupSummary(snapshot.stdout);
  const selected = execute({
    phase_id: "backup.snapshot_selected",
    executable: "restic",
    argv: ["snapshots", "--json", "--tag", snapshotTag],
    environment: backupEnvironment(),
  });
  requireExactResticSnapshot(selected.stdout, snapshotTag, snapshotID);
  execute({
    phase_id: "backup.repository_checked",
    executable: "restic",
    argv: ["check", "--read-data"],
    environment: backupEnvironment(),
  });
  writeAtomicReport(privateAuthority, {
    schema_version: "v2-029.backup-snapshot-authority.v1",
    snapshot_id: snapshotID,
    tag: snapshotTag,
    source_root: workdir,
  } satisfies SnapshotAuthority);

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
  if (cleanupBinding !== undefined) {
    removeSourceCleanupFiles(cleanupBinding, dependencies.removeFile ?? defaultDependencies.removeFile);
  } else {
    (dependencies.removeFile ?? defaultDependencies.removeFile)(plaintext);
    requireAbsent(plaintext);
  }
  if (options.maintenanceEpoch !== undefined ||
      options.sourceLeaseID !== undefined ||
      options.sourceCleanupReport !== undefined) {
    if (!options.maintenanceEpoch || !options.sourceLeaseID || cleanupTarget === undefined) {
      throw new Error("source cleanup evidence options are incomplete");
    }
    writeSourceCleanupReport({
      workdir,
      backupReport: target.path,
      cleanupReport: cleanupTarget,
      maintenanceEpoch: options.maintenanceEpoch,
      sourceLeaseID: options.sourceLeaseID,
    });
  }
  recordReleaseProducerArtifact(target.path, "backup-create");
  return report;
}

export function resumeSourceCleanup(options: {
  workdir: string;
  snapshotReport: string;
  cleanupReport: string;
  maintenanceEpoch: string;
  sourceLeaseID: string;
  repoRoot: string;
}, dependencies: Partial<BackupDependencies> = {}): SourceCleanupReport {
  requireCanonicalSessionID(options.maintenanceEpoch);
  requireCanonicalSessionID(options.sourceLeaseID);
  const workdir = canonicalExternalRoot(options.workdir, options.repoRoot, { mustExist: true });
  const snapshotReport = requireExistingExternalReport(options.snapshotReport, options.repoRoot);
  const cleanupReport = externalReportPath(options.cleanupReport, options.repoRoot);
  requireBackupCreateReport(readBoundedJSON(snapshotReport));
  const authority = requireSnapshotAuthority(readBoundedJSON(snapshotAuthorityPath(snapshotReport)));
  if (authority.source_root !== workdir) throw new Error("backup snapshot source binding is invalid");
  const selected = runCheckedCommand(dependencies, {
    phase_id: "backup.snapshot_selected",
    executable: "restic",
    argv: ["snapshots", "--json", "--tag", authority.tag],
    environment: backupEnvironment(),
  });
  requireExactResticSnapshot(selected.stdout, authority.tag, authority.snapshot_id);
  const binding = requireResumableSourceCleanupBinding(workdir, options.maintenanceEpoch);
  requireRegularFile(join(workdir, "storage-keyring-escrow.age"), maximumInputBytes * 1024);
  const expected = buildSourceCleanupReport({
    workdir,
    backupReport: snapshotReport,
    maintenanceEpoch: options.maintenanceEpoch,
    sourceLeaseID: options.sourceLeaseID,
  });
  if (existsSync(cleanupReport)) {
    const existing = requireExactSourceCleanupReport(readBoundedJSON(cleanupReport), expected);
    requireSourceCleanupFilesAbsent(binding);
    recordReleaseProducerArtifact(snapshotReport, "backup-create");
    return existing;
  }
  removeSourceCleanupFiles(binding, dependencies.removeFile ?? defaultDependencies.removeFile);
  writeAtomicReport(cleanupReport, expected);
  recordReleaseProducerArtifact(snapshotReport, "backup-create");
  return expected;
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
  reportFile: string;
  repoRoot: string;
}, dependencies: Partial<BackupDependencies> = {}): BackupRestoreReport | RecoveryRestartRequiredReport {
  const reportPath = externalReportPath(options.reportFile, options.repoRoot);
  if (!existsSync(reportPath)) materializeBackup(options, dependencies);
  return recoverBackup(options, dependencies);
}

export function materializeBackup(options: {
  cleanRoomRoot: string;
  snapshotReport: string;
  reportFile: string;
  repoRoot: string;
}, dependencies: Partial<BackupDependencies> = {}): RecoveryMaterializationReport {
  const reportPath = externalReportPath(options.reportFile, options.repoRoot);
  if (existsSync(reportPath)) throw new Error("recovery is already complete");
  const snapshotReport = requireExistingExternalReport(options.snapshotReport, options.repoRoot);
  requireBackupCreateReport(readBoundedJSON(snapshotReport));
  const authorityPath = snapshotAuthorityPath(snapshotReport);
  const sessionPath = recoverySessionPath(reportPath);
  const authority = requireSnapshotAuthority(readBoundedJSON(authorityPath));
  const snapshotBindingSHA256 = createHash("sha256")
    .update(readFileSync(snapshotReport))
    .update(readFileSync(authorityPath))
    .digest("hex");
  const target = canonicalExternalReportPath(reportPath, options.repoRoot);
  const recovering = existsSync(sessionPath);
  const cleanRoom = canonicalExternalRoot(options.cleanRoomRoot, options.repoRoot, {
    mustExist: true,
    requireEmpty: !recovering,
  });
  let session: RecoverySession;
  if (recovering) {
    session = requireRecoverySession(readBoundedJSON(sessionPath));
    requireRecoverySessionBinding(session, authority, snapshotBindingSHA256);
  } else {
    const sessionID = (dependencies.generateSessionID ?? defaultDependencies.generateSessionID)();
    requireCanonicalSessionID(sessionID);
    session = {
      schema_version: "v2-029.recovery-session.v1",
      session_id: sessionID,
      snapshot_binding_sha256: snapshotBindingSHA256,
      snapshot_id: authority.snapshot_id,
      snapshot_tag: authority.tag,
      source_root: authority.source_root,
    };
    writeAtomicReport(sessionPath, session);
  }

  const materializedPath = recoveryPhaseJournalPath(reportPath, session.session_id, "materialized");
  if (existsSync(materializedPath)) {
    const existing = requireRecoveryMaterializationReport(
      readBoundedJSON(materializedPath),
      session.session_id,
      snapshotBindingSHA256,
    );
    const restoredRoot = restoredSnapshotRoot(cleanRoom, authority.source_root);
    requireRegularFile(join(restoredRoot, "recovery-manifest.json"), maximumInputBytes * 1024);
    return existing;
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
  const selected = execute({
    phase_id: "backup.snapshot_selected",
    executable: "restic",
    argv: ["snapshots", "--json", "--tag", authority.tag],
    environment: backupEnvironment(),
  });
  requireExactResticSnapshot(selected.stdout, authority.tag, authority.snapshot_id);
  const restoredRoot = restoredSnapshotRoot(cleanRoom, authority.source_root);
  execute({
    phase_id: "backup.snapshot_restored",
    executable: "restic",
    argv: ["restore", authority.snapshot_id, "--target", cleanRoom, "--verify"],
    environment: backupEnvironment(),
  });
  requireRegularFile(join(restoredRoot, "recovery-manifest.json"), maximumInputBytes * 1024);
  const report: RecoveryMaterializationReport = {
    schema_version: "v2-029.recovery-materialization.v1",
    session_id: session.session_id,
    snapshot_binding_sha256: snapshotBindingSHA256,
    tool_versions: { restic: exactResticVersion, age: exactAgeVersion },
    command_exits: execute.exits as RecoveryMaterializationReport["command_exits"],
  };
  requireRecoveryMaterializationReport(report, session.session_id, snapshotBindingSHA256);
  writeAtomicReport(materializedPath, report);
  return report;
}

export function recoverBackup(options: {
  cleanRoomRoot: string;
  snapshotReport: string;
  reportFile: string;
  repoRoot: string;
}, dependencies: Partial<BackupDependencies> = {}): BackupRestoreReport | RecoveryRestartRequiredReport {
  const reportPath = externalReportPath(options.reportFile, options.repoRoot);
  const snapshotReport = requireExistingExternalReport(options.snapshotReport, options.repoRoot);
  requireBackupCreateReport(readBoundedJSON(snapshotReport));
  const authorityPath = snapshotAuthorityPath(snapshotReport);
  const sessionPath = recoverySessionPath(reportPath);
  if (existsSync(reportPath)) {
    const existing = requireBackupRestoreReport(readBoundedJSON(reportPath));
    if (!existsSync(sessionPath)) {
      if (existsSync(authorityPath)) throw new Error("recovery journal cleanup is incomplete");
      recordReleaseProducerArtifact(reportPath, "backup-restore");
      return existing;
    }
    const session = requireRecoverySession(readBoundedJSON(sessionPath));
    if (existsSync(authorityPath)) {
      const authority = requireSnapshotAuthority(readBoundedJSON(authorityPath));
      const binding = createHash("sha256")
        .update(readFileSync(snapshotReport))
        .update(readFileSync(authorityPath))
        .digest("hex");
      requireRecoverySessionBinding(session, authority, binding);
    }
    recordReleaseProducerArtifact(reportPath, "backup-restore");
    cleanupRecoveryPrivateState(reportPath, session, authorityPath);
    return existing;
  }
  const authority = requireSnapshotAuthority(readBoundedJSON(authorityPath));
  const snapshotBindingSHA256 = createHash("sha256")
    .update(readFileSync(snapshotReport))
    .update(readFileSync(authorityPath))
    .digest("hex");
  const session = requireRecoverySession(readBoundedJSON(sessionPath));
  requireRecoverySessionBinding(session, authority, snapshotBindingSHA256);
  const cleanRoom = canonicalExternalRoot(options.cleanRoomRoot, options.repoRoot, { mustExist: true });
  const restoredRoot = restoredSnapshotRoot(cleanRoom, authority.source_root);
  const materialized = requireRecoveryMaterializationReport(
    readBoundedJSON(recoveryPhaseJournalPath(reportPath, session.session_id, "materialized")),
    session.session_id,
    snapshotBindingSHA256,
  );
  const cleanupPhasePath = recoveryPhaseJournalPath(reportPath, session.session_id, "cleanup");
  const sensitiveCleanupIntentPath = `${recoveryPhaseJournalPath(
    reportPath,
    session.session_id,
    "sensitive-cleanup",
  )}.intent`;
  if (existsSync(sensitiveCleanupIntentPath)) {
    requireRecoverySensitiveCleanupIntent(
      readBoundedJSON(sensitiveCleanupIntentPath),
      session.session_id,
      snapshotBindingSHA256,
    );
    requireRecoveryPhaseReport(
      readBoundedJSON(cleanupPhasePath),
      session.session_id,
      snapshotBindingSHA256,
      "cleanup",
    );
  } else if (existsSync(restoredRoot)) {
    requireRegularFile(join(restoredRoot, "recovery-manifest.json"), maximumInputBytes * 1024);
  } else {
    throw new Error("recovery sensitive cleanup intent is missing");
  }
  const target = canonicalExternalReportPath(reportPath, options.repoRoot);
  const execute = commandExecutor(dependencies);
  execute.exits.push(...materialized.command_exits);
  const restartRequiredPath = recoveryPhaseJournalPath(
    reportPath,
    session.session_id,
    "restart-required",
  );
  for (const phase of expectedRestoreOrder) {
    const phaseReport = recoveryPhaseJournalPath(reportPath, session.session_id, phase);
    const phaseWasComplete = existsSync(phaseReport);
    if (phaseWasComplete) {
      requireRecoveryPhaseReport(
        readBoundedJSON(phaseReport),
        session.session_id,
        snapshotBindingSHA256,
        phase,
      );
      execute.exits.push({ command_id: `restore.${phase}`, exit_code: 0 });
    } else {
      execute({
        phase_id: `restore.${phase}`,
        executable: "node",
        argv: [
          "--experimental-strip-types",
          fileURLToPath(import.meta.url),
          "run-phase", phase,
          "--input", restoredRoot,
          "--session-id", session.session_id,
          "--snapshot-binding-sha256", snapshotBindingSHA256,
          "--report", phaseReport,
        ],
        environment: recoveryEnvironment(),
      });
      const produced = requireRecoveryPhaseReport(
        readBoundedJSON(phaseReport),
        session.session_id,
        snapshotBindingSHA256,
        phase,
      );
      if (phase === "cleanup" && produced.authority_revoked !== true) {
        throw new Error("recovery authority revocation is incomplete");
      }
    }
    if (phase === "openbao-restore") {
      const restartVerifiedPath = recoveryPhaseJournalPath(
        reportPath,
        session.session_id,
        "openbao-restart-verified",
      );
      if (existsSync(restartVerifiedPath)) {
        requireRecoveryPhaseReport(
          readBoundedJSON(restartVerifiedPath),
          session.session_id,
          snapshotBindingSHA256,
          "openbao-restart-verified",
        );
        continue;
      }
      const restartRequired: RecoveryRestartRequiredReport = {
        schema_version: "v2-029.recovery-restart-required.v1",
        session_id: session.session_id,
        snapshot_binding_sha256: snapshotBindingSHA256,
        completed_phase: "openbao-restore",
        next_phase: "openbao-restart-verified",
        ok: true,
      };
      if (existsSync(restartRequiredPath)) {
        requireRecoveryRestartRequiredReport(
          readBoundedJSON(restartRequiredPath),
          session.session_id,
          snapshotBindingSHA256,
        );
      } else {
        writeAtomicReport(restartRequiredPath, restartRequired);
      }
      const restartProofPath = join(recoveryPostAuthorityRoot, "openbao-restart-proof.json");
      if (!existsSync(restartProofPath)) return restartRequired;
      requireOpenBaoRestartProof(
        readBoundedJSON(restartProofPath),
        session.session_id,
        snapshotBindingSHA256,
      );
    }
    if (phase === "openbao-restart-verified") {
      if (existsSync(restartRequiredPath)) {
        requireRecoveryRestartRequiredReport(
          readBoundedJSON(restartRequiredPath),
          session.session_id,
          snapshotBindingSHA256,
        );
        unlinkSync(restartRequiredPath);
      } else if (!phaseWasComplete) {
        throw new Error("recovery restart checkpoint is missing");
      }
    }
  }

  if (!finalizeRecoveryAuthority(
    restoredRoot,
    reportPath,
    session.session_id,
    snapshotBindingSHA256,
  )) {
    throw new Error("recovery authority cleanup is incomplete");
  }
  const report: BackupRestoreReport = {
    schema_version: "v2-029.backup-restore.v1",
    ok: true,
    tool_versions: { restic: exactResticVersion, age: exactAgeVersion },
    checks: [
      pass("restore.clean_room_empty"),
      pass("restore.repository_checked"),
      pass("restore.snapshot_restored"),
      pass("restore.keyring_decrypted"),
      pass("restore.go_dry_run_applied"),
      pass("restore.source_epoch_unchanged"),
      pass("restore.target_lease_verified"),
      pass("restore.targets_restored"),
      pass("restore.objects_resealed"),
      pass("restore.openbao_restarted"),
      pass("restore.openbao_runtime_credentials_reconciled"),
      pass("restore.variant_origin_no_cache"),
      pass("restore.ephemeral_authority_removed"),
    ],
    command_exits: execute.exits,
  };
  writeAtomicReport(target.path, report);
  recordReleaseProducerArtifact(target.path, "backup-restore");
  cleanupRecoveryPrivateState(reportPath, session, authorityPath);
  return report;
}

export function runCLI(args: string[], dependencies: Partial<BackupDependencies> = {}): number {
  const command = args[0];
  const report = valueAfter(args, "--report");
  if (!report) return writeCLIError(command);
  try {
    if (command === "run-phase") {
      const result = runRecoveryPhase(args, dependencies);
      process.stdout.write(`${JSON.stringify(result)}\n`);
      return 0;
    }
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
        const maintenanceEpoch = valueAfter(args, "--maintenance-epoch");
        const sourceLeaseID = valueAfter(args, "--source-lease-id");
        const sourceCleanupReport = valueAfter(args, "--source-cleanup-report");
        const canonical = Boolean(workdir) &&
          exactArgs(args, [command, "--workdir", workdir as string, "--report", report]);
        const lifecycle = Boolean(workdir && maintenanceEpoch && sourceLeaseID && sourceCleanupReport) &&
          exactArgs(args, [
              command, "--workdir", workdir,
              "--maintenance-epoch", maintenanceEpoch,
              "--source-lease-id", sourceLeaseID,
              "--source-cleanup-report", sourceCleanupReport,
              "--report", report,
            ]);
        if (!canonical && !lifecycle) return writeCLIError(command);
        const result = createBackup({
          workdir: workdir as string,
          reportFile: report,
          repoRoot: repositoryRoot(),
          ...(lifecycle ? { maintenanceEpoch, sourceLeaseID, sourceCleanupReport } : {}),
        }, dependencies);
        process.stdout.write(`${JSON.stringify(result)}\n`);
        return 0;
      }
      case "resume-cleanup": {
        const workdir = valueAfter(args, "--workdir");
        const snapshotReport = valueAfter(args, "--snapshot-report");
        const maintenanceEpoch = valueAfter(args, "--maintenance-epoch");
        const sourceLeaseID = valueAfter(args, "--source-lease-id");
        if (!workdir || !snapshotReport || !maintenanceEpoch || !sourceLeaseID ||
            !exactArgs(args, [
              command, "--workdir", workdir,
              "--snapshot-report", snapshotReport,
              "--maintenance-epoch", maintenanceEpoch,
              "--source-lease-id", sourceLeaseID,
              "--report", report,
            ])) return writeCLIError(command);
        const result = resumeSourceCleanup({
          workdir,
          snapshotReport,
          cleanupReport: report,
          maintenanceEpoch,
          sourceLeaseID,
          repoRoot: repositoryRoot(),
        }, dependencies);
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
          reportFile: report,
          repoRoot: repositoryRoot(),
        }, dependencies);
        process.stdout.write(`${JSON.stringify(result)}\n`);
        return isRecoveryRestartRequired(result) ? 75 : 0;
      }
      case "materialize":
      case "recover": {
        const snapshot = valueAfter(args, "--snapshot-report");
        if (!snapshot || !exactArgs(args, [
          command, "--clean-room", "--snapshot-report", snapshot, "--report", report,
        ])) {
          return writeCLIError(command);
        }
        const options = {
          cleanRoomRoot: cleanRoomPath,
          snapshotReport: snapshot,
          reportFile: report,
          repoRoot: repositoryRoot(),
        };
        const result = command === "materialize"
          ? materializeBackup(options, dependencies)
          : recoverBackup(options, dependencies);
        process.stdout.write(`${JSON.stringify(result)}\n`);
        return isRecoveryRestartRequired(result) ? 75 : 0;
      }
      default:
        return writeCLIError(command);
    }
  } catch {
    return writeCLIError(command, "backup.failed");
  }
}

function runRecoveryPhase(
  args: string[],
  dependencies: Partial<BackupDependencies>,
): RecoveryPhaseReport {
  const phase = args[1];
  const input = valueAfter(args, "--input");
  const sessionID = valueAfter(args, "--session-id");
  const snapshotBindingSHA256 = valueAfter(args, "--snapshot-binding-sha256");
  const reportFile = valueAfter(args, "--report");
  if (!input || !sessionID || !snapshotBindingSHA256 || !reportFile ||
      !/^[a-f0-9]{64}$/.test(snapshotBindingSHA256) ||
      !(expectedRestoreOrder as readonly string[]).includes(phase) ||
      !exactArgs(args, [
        "run-phase", phase, "--input", input,
        "--session-id", sessionID,
        "--snapshot-binding-sha256", snapshotBindingSHA256,
        "--report", reportFile,
      ])) {
    throw new Error("recovery phase arguments are invalid");
  }
  requireCanonicalSessionID(sessionID);
  const inputRoot = requireDirectory(input);
  const target = resolve(reportFile);
  canonicalExternalRoot(dirname(target), repositoryRoot(), { mustExist: true });
  if (!basename(target).endsWith(`.${sessionID}.${phase}.json`)) {
    throw new Error("recovery phase report path is invalid");
  }
  requireAbsent(target);
  const execute = commandExecutor(dependencies);
  let authorityRevoked = false;
  const intentPath = `${target}.intent`;
  let intentExisted = false;
  if (phase === "openbao-restore" || phase === "cleanup") {
    const intent = {
      schema_version: "v2-029.recovery-phase-intent.v1",
      session_id: sessionID,
      snapshot_binding_sha256: snapshotBindingSHA256,
      phase_id: phase,
      ok: true,
    } as const;
    if (existsSync(intentPath)) {
      requireRecoveryPhaseIntent(
        readBoundedJSON(intentPath),
        sessionID,
        snapshotBindingSHA256,
        phase,
      );
      intentExisted = true;
    } else {
      writeAtomicReport(intentPath, intent);
    }
  }
  switch (phase) {
    case "cleanroom-verified":
      runCleanroomVerificationPhase(sessionID, snapshotBindingSHA256);
      break;
    case "decrypt-keyring":
      runKeyringDecryptPhase(inputRoot, execute);
      break;
    case "postgres":
      runPostgresRecoveryPhase(inputRoot, execute);
      break;
    case "openbao-restore":
      runOpenBaoSnapshotRestorePhase(
        inputRoot,
        sessionID,
        snapshotBindingSHA256,
        intentExisted,
        execute,
      );
      break;
    case "openbao-restart-verified":
      runOpenBaoRestartVerifiedPhase(sessionID, snapshotBindingSHA256, execute);
      break;
    case "openbao-unseal":
      runOpenBaoUnsealPhase(sessionID, snapshotBindingSHA256, execute);
      break;
    case "go-dry-run":
      runGoRecoveryPhase(inputRoot, sessionID, "dry-run", execute);
      break;
    case "go-apply":
      runGoRecoveryPhase(inputRoot, sessionID, "apply", execute);
      break;
    case "reconcile-runtime-credentials":
      runCredentialReconciliationPhase(sessionID, snapshotBindingSHA256, execute);
      break;
    case "variant-origin":
      runVariantOriginPhase(inputRoot, execute);
      break;
    case "cleanup":
      authorityRevoked = runAuthorityCleanupPhase(sessionID, snapshotBindingSHA256, execute);
      break;
  }
  const report: RecoveryPhaseReport = {
    schema_version: recoveryPhaseSchema,
    session_id: sessionID,
    snapshot_binding_sha256: snapshotBindingSHA256,
    phase_id: phase,
    ok: true,
    ...(phase === "cleanup" ? { authority_revoked: authorityRevoked as true } : {}),
  };
  if (phase === "cleanup" && !authorityRevoked) throw new Error("recovery authority revocation failed");
  writeAtomicReport(target, report);
  if ((phase === "openbao-restore" || phase === "cleanup") && existsSync(intentPath)) {
    unlinkSync(intentPath);
  }
  return report;
}

type RecoveryExecutor = ReturnType<typeof commandExecutor>;

function runCleanroomVerificationPhase(
  sessionID: string,
  snapshotBindingSHA256: string,
): void {
  requireCleanroomProof(
    readBoundedJSON(join(recoveryPreAuthorityRoot, "cleanroom-proof.json")),
    sessionID,
    snapshotBindingSHA256,
  );
}

function runKeyringDecryptPhase(inputRoot: string, execute: RecoveryExecutor): void {
  const ciphertext = join(inputRoot, "storage-keyring-escrow.age");
  const plaintext = join(inputRoot, "storage-keyring-escrow.json");
  requireRegularFile(ciphertext, maximumInputBytes * 1024);
  const expected = requireManifestSHA256(inputRoot, "storage_keyring_escrow_sha256");
  if (existsSync(plaintext)) {
    requireRegularFile(plaintext, maximumInputBytes * 1024);
    if (sha256File(plaintext) !== expected) throw new Error("restored keyring escrow is invalid");
    return;
  }
  execute({
    phase_id: "recovery.keyring_decrypted",
    executable: "age",
    argv: [
      "--decrypt",
      "--identity", recoveryAgeIdentity,
      "--output", plaintext,
      ciphertext,
    ],
    environment: recoveryEnvironment(),
  });
  requireRegularFile(plaintext, maximumInputBytes * 1024);
  if (sha256File(plaintext) !== expected) throw new Error("restored keyring escrow is invalid");
}

function runPostgresRecoveryPhase(inputRoot: string, execute: RecoveryExecutor): void {
  const dump = join(inputRoot, "postgres.dump");
  requireRegularFile(dump, maximumSnapshotBytes);
  execute({
    phase_id: "recovery.postgres_restore",
    executable: "pg_restore",
    argv: [
      "--clean", "--if-exists", "--single-transaction",
      "--exit-on-error", "--no-owner", "--no-privileges",
      "--dbname", "recovery-target", dump,
    ],
    environment: recoveryEnvironment(),
  });
  const verified = execute({
    phase_id: "recovery.postgres_verify",
    executable: "psql",
    argv: [
      "--no-psqlrc", "--tuples-only", "--no-align",
      "--set", "ON_ERROR_STOP=1", "--dbname", "recovery-target",
      "--command", "SELECT 'POSTGRES_RESTORED';",
    ],
    environment: recoveryEnvironment(),
  });
  if (verified.stdout.trim() !== "POSTGRES_RESTORED") {
    throw new Error("restored Postgres verification failed");
  }
}

function runOpenBaoSnapshotRestorePhase(
  inputRoot: string,
  sessionID: string,
  snapshotBindingSHA256: string,
  intentExisted: boolean,
  execute: RecoveryExecutor,
): void {
  const snapshot = join(inputRoot, "openbao.snapshot");
  requireRegularFile(snapshot, maximumSnapshotBytes);
  const cleanroom = requireCleanroomProof(
    readBoundedJSON(join(recoveryPreAuthorityRoot, "cleanroom-proof.json")),
    sessionID,
    snapshotBindingSHA256,
  );
  const ceremony = requireOpenBaoCeremony(
    readBoundedJSON(join(recoveryPreAuthorityRoot, "openbao-ceremony.json")),
    sessionID,
    snapshotBindingSHA256,
  );
  const postCeremony = requireOpenBaoCeremony(
    readBoundedJSON(join(recoveryPostAuthorityRoot, "openbao-ceremony.json")),
    sessionID,
    snapshotBindingSHA256,
  );
  if (ceremony.container_id !== cleanroom.openbao_container_id ||
      ceremony.volume_name !== cleanroom.openbao_volume_name ||
      postCeremony.container_id !== cleanroom.openbao_container_id ||
      postCeremony.volume_name !== cleanroom.openbao_volume_name ||
      ceremony.root_token === postCeremony.root_token) {
    throw new Error("OpenBao pre-restore authority identity is invalid");
  }
  const helper = "/openbao/config/operator-command.sh";
  if (intentExisted) {
    const state = execute({
      phase_id: "recovery.openbao_restore_reconciled",
      executable: helper,
      argv: ["classify-restore-state"],
      input: `${ceremony.root_token}\n${postCeremony.root_token}\n`,
      environment: recoveryEnvironment(),
    }).stdout.trim();
    if (state === "RESTORED") return;
    if (state !== "PRE_RESTORE") throw new Error("OpenBao restore reconciliation is invalid");
  }
  const environment = {
    ...recoveryEnvironment(),
    BAO_TOKEN: ceremony.root_token,
  };
  execute({
    phase_id: "recovery.openbao_pre_restore_authority_verified",
    executable: helper,
    argv: ["list-accessors"],
    input: `${ceremony.root_token}\n`,
    environment: recoveryEnvironment(),
  });
  execute({
    phase_id: "recovery.openbao_snapshot_restore",
    executable: "bao",
    argv: ["operator", "raft", "snapshot", "restore", "-force", snapshot],
    environment,
  });
  execute({
    phase_id: "recovery.openbao_restored_authority_verified",
    executable: helper,
    argv: ["verify-restored-authority"],
    input: `${postCeremony.root_token}\n`,
    environment: recoveryEnvironment(),
  });
}

function runOpenBaoRestartVerifiedPhase(
  sessionID: string,
  snapshotBindingSHA256: string,
  execute: RecoveryExecutor,
): void {
  const cleanroom = requireCleanroomProof(
    readBoundedJSON(join(recoveryPreAuthorityRoot, "cleanroom-proof.json")),
    sessionID,
    snapshotBindingSHA256,
  );
  const restart = requireOpenBaoRestartProof(
    readBoundedJSON(join(recoveryPostAuthorityRoot, "openbao-restart-proof.json")),
    sessionID,
    snapshotBindingSHA256,
  );
  if (restart.container_id !== cleanroom.openbao_container_id) {
    throw new Error("OpenBao restart target identity is invalid");
  }
  execute({
    phase_id: "recovery.openbao_restart_sealed",
    executable: "/openbao/config/operator-command.sh",
    argv: ["verify-sealed"],
    environment: recoveryEnvironment(),
  });
}

function runOpenBaoUnsealPhase(
  sessionID: string,
  snapshotBindingSHA256: string,
  execute: RecoveryExecutor,
): void {
  const cleanroom = requireCleanroomProof(
    readBoundedJSON(join(recoveryPreAuthorityRoot, "cleanroom-proof.json")),
    sessionID,
    snapshotBindingSHA256,
  );
  const ceremony = requireOpenBaoCeremony(
    readBoundedJSON(join(recoveryPostAuthorityRoot, "openbao-ceremony.json")),
    sessionID,
    snapshotBindingSHA256,
  );
  if (ceremony.container_id !== cleanroom.openbao_container_id ||
      ceremony.volume_name !== cleanroom.openbao_volume_name) {
    throw new Error("OpenBao post-restore authority identity is invalid");
  }
  execute({
    phase_id: "recovery.openbao_unseal_reconciled",
    executable: "/openbao/config/operator-command.sh",
    argv: ["unseal-reconcile"],
    input: `${ceremony.root_token}\n${ceremony.unseal_shares.join("\n")}\n`,
    environment: recoveryEnvironment(),
  });
}

function runGoRecoveryPhase(
  inputRoot: string,
  sessionID: string,
  mode: "dry-run" | "apply",
  execute: RecoveryExecutor,
): void {
  const dryRunReport = join(inputRoot, ".upload-restore-dry-run.json");
  const applyReport = join(inputRoot, ".upload-restore-apply.json");
  const report = mode === "dry-run" ? dryRunReport : applyReport;
  if (existsSync(report)) {
    requireGoRecoveryReport(readBoundedJSON(report), mode);
    return;
  }
  const argv = [
    "restore",
    "--mode", mode,
    "--input", inputRoot,
    "--operator-authorization-file", recoveryOperatorAuthorization,
    "--source-maintenance-epoch-from-manifest",
    "--target-lease-id", sessionID,
    "--report", report,
  ];
  if (mode === "apply") {
    requireRegularFile(dryRunReport, maximumReportBytes);
    const dryRunSHA256 = createHash("sha256").update(readFileSync(dryRunReport)).digest("hex");
    argv.push("--approved-dry-run-sha256", dryRunSHA256);
  }
  execute({
    phase_id: `recovery.go_${mode}`,
    executable: "/usr/local/bin/upload-recovery",
    argv,
    environment: recoveryEnvironment({
      ZAPNA_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE: join(inputRoot, "storage-keyring-escrow.json"),
    }),
  });
  requireGoRecoveryReport(readBoundedJSON(report), mode);
}

function runCredentialReconciliationPhase(
  sessionID: string,
  snapshotBindingSHA256: string,
  execute: RecoveryExecutor,
): void {
  const ceremony = requireOpenBaoCeremony(
    readBoundedJSON(join(recoveryPostAuthorityRoot, "openbao-ceremony.json")),
    sessionID,
    snapshotBindingSHA256,
  );
  const helper = "/openbao/config/operator-command.sh";
  const statePath = join(recoveryPostAuthorityRoot, "openbao-runtime-rotation.json");
  let state: OpenBaoRotationState;
  if (existsSync(statePath)) {
    state = requireOpenBaoRotationState(
      readBoundedJSON(statePath),
      sessionID,
      snapshotBindingSHA256,
    );
  } else {
    const inventory = listOpenBaoAccessors(ceremony.root_token, execute);
    const replacedRuntimeAccessors: string[] = [];
    for (const accessor of inventory) {
      const metadata = lookupOpenBaoAccessor(ceremony.root_token, accessor, execute);
      if (metadata.scope === "v2-029-runtime") {
        if (metadata.operation === sessionID) {
          revokeOpenBaoAccessor(ceremony.root_token, accessor, execute);
        } else {
          replacedRuntimeAccessors.push(accessor);
        }
      } else if (metadata.scope === "v2-029-provisioner" && metadata.operation === sessionID) {
        revokeOpenBaoAccessor(ceremony.root_token, accessor, execute);
      }
    }
    const provisioner = requireOpenBaoToken(execute({
      phase_id: "recovery.credentials_provisioner_created",
      executable: helper,
      argv: ["create-provisioner"],
      input: `${ceremony.root_token}\n${sessionID}\n`,
      environment: recoveryEnvironment(),
    }).stdout);
    const runtime = requireOpenBaoToken(execute({
      phase_id: "recovery.credentials_runtime_created",
      executable: helper,
      argv: ["provision-runtime"],
      input: `${provisioner.token}\n${sessionID}\n`,
      environment: recoveryEnvironment(),
    }).stdout);
    state = {
      schema_version: "v2-029.openbao-runtime-rotation.v1",
      session_id: sessionID,
      snapshot_binding_sha256: snapshotBindingSHA256,
      runtime_token: runtime.token,
      runtime_accessor: runtime.accessor,
      provisioner_accessor: provisioner.accessor,
      replaced_runtime_accessors: [...new Set(replacedRuntimeAccessors)].sort(),
    };
    writeAtomicReport(statePath, state);
  }
  const verified = parseJSONOutput(execute({
    phase_id: "recovery.credentials_runtime_verified",
    executable: helper,
    argv: ["verify-runtime"],
    input: `${state.runtime_token}\n`,
    environment: recoveryEnvironment(),
  }).stdout);
  if (!isObject(verified) || !isObject(verified.data) ||
      typeof verified.data.ciphertext !== "string" ||
      !verified.data.ciphertext.startsWith("vault:v1:")) {
    throw new Error("replacement OpenBao credential is invalid");
  }
  revokeOpenBaoAccessor(ceremony.root_token, state.provisioner_accessor, execute);
  for (const accessor of state.replaced_runtime_accessors) {
    revokeOpenBaoAccessor(ceremony.root_token, accessor, execute);
  }
  const finalInventory = listOpenBaoAccessors(ceremony.root_token, execute);
  if (!finalInventory.includes(state.runtime_accessor) ||
      state.replaced_runtime_accessors.some((accessor) => finalInventory.includes(accessor)) ||
      finalInventory.includes(state.provisioner_accessor)) {
    throw new Error("OpenBao runtime credential reconciliation is incomplete");
  }
  const replacement = lookupOpenBaoAccessor(ceremony.root_token, state.runtime_accessor, execute);
  if (replacement.scope !== "v2-029-runtime" || replacement.operation !== sessionID) {
    throw new Error("OpenBao replacement runtime credential binding is invalid");
  }
  writeAtomicSecret(join(recoveryPostAuthorityRoot, "openbao-runtime-token.next"), state.runtime_token);
}

function runVariantOriginPhase(inputRoot: string, execute: RecoveryExecutor): void {
  const candidate = execute({
    phase_id: "recovery.variant_candidate",
    executable: "psql",
    argv: [
      "--no-psqlrc", "--tuples-only", "--no-align",
      "--set", "ON_ERROR_STOP=1", "--dbname", "recovery-target",
      "--command", recoveryVariantCandidateSQL,
    ],
    environment: recoveryEnvironment(),
  }).stdout.trim();
  const parsed = /^([a-f0-9]{64})\|([a-f0-9]{64})$/.exec(candidate);
  if (parsed === null) throw new Error("restored variant candidate is invalid");
  const headers = join(inputRoot, ".variant-origin.headers");
  const body = join(inputRoot, ".variant-origin.body");
  requireAbsent(headers);
  requireAbsent(body);
  try {
    execute({
      phase_id: "recovery.variant_origin_request",
      executable: "curl",
      argv: [
        "--fail", "--silent", "--show-error",
        "--config", recoveryVariantCurlConfig,
        "--dump-header", headers,
        "--output", body,
        `https://variant-cache:8443/variants/staging/${parsed[1]}`,
      ],
      environment: recoveryEnvironment(),
    });
    requireRegularFile(headers, maximumInputBytes);
    requireRegularFile(body, maximumSnapshotBytes);
    const headerSource = readFileSync(headers, "utf8");
    if (!/^cache-control:\s*no-store\s*$/im.test(headerSource) ||
        /^(age|via|x-zapna-cache-status):/im.test(headerSource) ||
        createHash("sha256").update(readFileSync(body)).digest("hex") !== parsed[2]) {
      throw new Error("variant origin no-cache verification failed");
    }
  } finally {
    if (existsSync(headers)) unlinkSync(headers);
    if (existsSync(body)) unlinkSync(body);
  }
}

function runAuthorityCleanupPhase(
  sessionID: string,
  snapshotBindingSHA256: string,
  execute: RecoveryExecutor,
): boolean {
  const postCeremonyPath = join(recoveryPostAuthorityRoot, "openbao-ceremony.json");
  const ceremony = requireOpenBaoCeremony(
    readBoundedJSON(postCeremonyPath),
    sessionID,
    snapshotBindingSHA256,
  );
  execute({
    phase_id: "recovery.authority_root_revoked",
    executable: "/openbao/config/operator-command.sh",
    argv: ["revoke-self-reconcile"],
    input: `${ceremony.root_token}\n`,
    environment: recoveryEnvironment(),
  });
  return true;
}

function finalizeRecoveryAuthority(
  inputRoot: string,
  reportFile: string,
  sessionID: string,
  snapshotBindingSHA256: string,
): boolean {
  const tombstonePath = recoveryPhaseJournalPath(reportFile, sessionID, "sensitive-cleanup");
  const intentPath = `${tombstonePath}.intent`;
  if (existsSync(intentPath)) {
    requireRecoverySensitiveCleanupIntent(
      readBoundedJSON(intentPath),
      sessionID,
      snapshotBindingSHA256,
    );
  } else {
    writeAtomicReport(intentPath, {
      schema_version: "v2-029.recovery-sensitive-cleanup-intent.v1",
      session_id: sessionID,
      snapshot_binding_sha256: snapshotBindingSHA256,
      cleanup_started: true,
    } satisfies RecoverySensitiveCleanupIntent);
  }
  const ephemeralPaths = [
    join(recoveryPreAuthorityRoot, "openbao-ceremony.json"),
    join(recoveryPreAuthorityRoot, "cleanroom-proof.json"),
    join(recoveryPostAuthorityRoot, "openbao-source-ceremony.json"),
    join(recoveryPostAuthorityRoot, "openbao-ceremony.json"),
    join(recoveryPostAuthorityRoot, "openbao-restart-proof.json"),
    join(recoveryPostAuthorityRoot, "openbao-runtime-rotation.json"),
    join(recoveryPostAuthorityRoot, "openbao-runtime-token.next"),
  ];
  for (const path of ephemeralPaths) {
    if (existsSync(path)) unlinkSync(path);
  }
  if (existsSync(inputRoot)) rmSync(inputRoot, { recursive: true });
  const removed = !existsSync(inputRoot) && ephemeralPaths.every((path) => !existsSync(path));
  if (!removed) return false;
  if (existsSync(tombstonePath)) {
    requireRecoverySensitiveCleanupReport(
      readBoundedJSON(tombstonePath),
      sessionID,
      snapshotBindingSHA256,
    );
  } else {
    writeAtomicReport(tombstonePath, {
      schema_version: "v2-029.recovery-sensitive-cleanup.v1",
      session_id: sessionID,
      snapshot_binding_sha256: snapshotBindingSHA256,
      restored_root_removed: true,
      ephemeral_authority_removed: true,
    } satisfies RecoverySensitiveCleanupReport);
  }
  return true;
}

function requireTargetEvidence(value: unknown): TargetEvidence {
  const keys = [
    "schema_version",
    ...targetEvidenceBooleanKeys,
    "recovery_tools_image",
  ];
  requireExactObject(value, keys);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.offsite-target-evidence.v1" ||
      targetEvidenceBooleanKeys.some((key) => record[key] !== targetEvidenceBooleanRequirements[key]) ||
      typeof record.recovery_tools_image !== "string") {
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
    "backup.snapshot_selected",
    "backup.repository_checked",
  ]);
  return record as unknown as BackupCreateReport;
}

function requireBackupTargetReport(value: unknown): BackupTargetReport {
  requireExactObject(value, ["schema_version", "ok", "checks"]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.backup-target.v1" || record.ok !== true) {
    throw new Error("backup target report is invalid");
  }
  requireChecks(record.checks, [
    "target.private_tls",
    "target.versioning",
    "target.failure_domain_independent",
    "target.identity_separation",
    "target.writer_least_privilege",
    "target.pruner_isolated",
    "target.protected_versions",
    "target.restore_reader_least_privilege",
    "target.cross_store_access_denied",
    "target.tool_images_pinned",
  ]);
  return record as unknown as BackupTargetReport;
}

function requireSnapshotAuthority(value: unknown): SnapshotAuthority {
  requireExactObject(value, ["schema_version", "snapshot_id", "tag", "source_root"]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.backup-snapshot-authority.v1" ||
      typeof record.snapshot_id !== "string" || !/^[a-f0-9]{64}$/.test(record.snapshot_id) ||
      typeof record.tag !== "string" ||
      !new RegExp(`^${snapshotTagPrefix}[a-f0-9-]{36}$`).test(record.tag) ||
      typeof record.source_root !== "string" || !isCanonicalPortableAbsolutePath(record.source_root)) {
    throw new Error("backup snapshot authority is invalid");
  }
  return record as unknown as SnapshotAuthority;
}

function requireRecoverySession(value: unknown): RecoverySession {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256",
    "snapshot_id", "snapshot_tag", "source_root",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-session.v1" ||
      typeof record.session_id !== "string" ||
      typeof record.snapshot_binding_sha256 !== "string" ||
      typeof record.snapshot_id !== "string" ||
      typeof record.snapshot_tag !== "string" ||
      typeof record.source_root !== "string") {
    throw new Error("recovery session is invalid");
  }
  requireCanonicalSessionID(record.session_id);
  if (!/^[a-f0-9]{64}$/.test(record.snapshot_binding_sha256) ||
      !/^[a-f0-9]{64}$/.test(record.snapshot_id) ||
      !record.snapshot_tag.startsWith(snapshotTagPrefix) ||
      !isCanonicalPortableAbsolutePath(record.source_root)) {
    throw new Error("recovery session is invalid");
  }
  return record as unknown as RecoverySession;
}

function requireRecoverySessionBinding(
  session: RecoverySession,
  authority: SnapshotAuthority,
  binding: string,
): void {
  if (session.snapshot_binding_sha256 !== binding ||
      session.snapshot_id !== authority.snapshot_id ||
      session.snapshot_tag !== authority.tag ||
      session.source_root !== authority.source_root) {
    throw new Error("recovery session snapshot binding is invalid");
  }
}

function requireBackupRestoreReport(value: unknown): BackupRestoreReport {
  requireExactObject(value, ["schema_version", "ok", "tool_versions", "checks", "command_exits"]);
  const record = value as Record<string, unknown>;
  requireExactObject(record.tool_versions, ["restic", "age"]);
  const tools = record.tool_versions as Record<string, unknown>;
  if (record.schema_version !== "v2-029.backup-restore.v1" || record.ok !== true ||
      tools.restic !== exactResticVersion || tools.age !== exactAgeVersion) {
    throw new Error("backup restore report is invalid");
  }
  requireChecks(record.checks, [
    "restore.clean_room_empty",
    "restore.repository_checked",
    "restore.snapshot_restored",
    "restore.keyring_decrypted",
    "restore.go_dry_run_applied",
    "restore.source_epoch_unchanged",
    "restore.target_lease_verified",
    "restore.targets_restored",
    "restore.objects_resealed",
    "restore.openbao_restarted",
    "restore.openbao_runtime_credentials_reconciled",
    "restore.variant_origin_no_cache",
    "restore.ephemeral_authority_removed",
  ]);
  requireCommandExits(record.command_exits, [
    "backup.age_version",
    "backup.restic_version",
    "backup.repository_checked",
    "backup.snapshot_selected",
    "backup.snapshot_restored",
    ...expectedRestoreOrder.map((phase) => `restore.${phase}`),
  ]);
  return record as unknown as BackupRestoreReport;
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

function runCheckedCommand(
  dependencies: Partial<BackupDependencies>,
  command: FixedCommand,
): FixedCommandResult {
  return commandExecutor(dependencies)(command);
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

function recoveryEnvironment(overrides: NodeJS.ProcessEnv = {}): NodeJS.ProcessEnv {
  const names = [
    "PGSERVICE", "PGSERVICEFILE", "BAO_ADDR", "BAO_CACERT",
    "SSL_CERT_FILE", "AWS_REGION", "AWS_DEFAULT_REGION", "AWS_CA_BUNDLE",
    "ZAPNA_UPLOAD_RECOVERY_DATABASE_URL_FILE",
    "ZAPNA_UPLOAD_RECOVERY_AUTH_REFERENCE_HMAC_SECRET_FILE",
    "ZAPNA_UPLOAD_RECOVERY_STORAGE_DRAIN_URL_FILE",
    "ZAPNA_UPLOAD_RECOVERY_OPENBAO_TOKEN_FILE",
    "ZAPNA_UPLOAD_RECOVERY_OPENBAO_ADDRESS",
    "ZAPNA_UPLOAD_RECOVERY_OPENBAO_CA_FILE",
    "ZAPNA_CORE_UPLOAD_S3_REGION", "ZAPNA_CORE_UPLOAD_S3_BUCKET",
    "ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID", "ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX",
    "ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX", "ZAPNA_CORE_UPLOAD_S3_ENDPOINT",
    "ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE", "ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE",
  ];
  const exact: NodeJS.ProcessEnv = {
    AWS_SHARED_CREDENTIALS_FILE: "/run/secrets/upload_recovery_s3_credentials",
    AWS_PROFILE: "recovery-runtime",
    AWS_EC2_METADATA_DISABLED: "true",
  };
  for (const name of names) {
    const value = process.env[name];
    if (value !== undefined) exact[name] = value;
  }
  for (const [name, value] of Object.entries(overrides)) {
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

function requireResticBackupSummary(output: string): string {
  let summaries = 0;
  let snapshotID = "";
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
    snapshotID = value.snapshot_id;
    summaries += 1;
  }
  if (summaries !== 1) throw new Error("restic backup summary is incomplete");
  return snapshotID;
}

function requireExactResticSnapshot(output: string, tag: string, snapshotID: string): void {
  let value: unknown;
  try {
    value = JSON.parse(output);
  } catch {
    throw new Error("restic snapshot selection is invalid");
  }
  if (!Array.isArray(value) || value.length !== 1 || !isObject(value[0]) ||
      value[0].id !== snapshotID || !Array.isArray(value[0].tags) ||
      value[0].tags.length !== 1 || value[0].tags[0] !== tag) {
    throw new Error("restic snapshot selection is ambiguous");
  }
}

function requireRecoveryPhaseReport(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
  phase: string,
): RecoveryPhaseReport {
  const expectedKeys = phase === "cleanup"
    ? ["schema_version", "session_id", "snapshot_binding_sha256", "phase_id", "ok", "authority_revoked"]
    : ["schema_version", "session_id", "snapshot_binding_sha256", "phase_id", "ok"];
  requireExactObject(value, expectedKeys);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== recoveryPhaseSchema || record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      record.phase_id !== phase || record.ok !== true ||
      (phase === "cleanup" && record.authority_revoked !== true)) {
    throw new Error("recovery phase output is invalid");
  }
  return record as unknown as RecoveryPhaseReport;
}

function requireRecoveryMaterializationReport(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
): RecoveryMaterializationReport {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "tool_versions", "command_exits",
  ]);
  const record = value as Record<string, unknown>;
  requireExactObject(record.tool_versions, ["restic", "age"]);
  const tools = record.tool_versions as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-materialization.v1" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      tools.restic !== exactResticVersion || tools.age !== exactAgeVersion) {
    throw new Error("recovery materialization journal is invalid");
  }
  requireCommandExits(record.command_exits, [
    "backup.age_version",
    "backup.restic_version",
    "backup.repository_checked",
    "backup.snapshot_selected",
    "backup.snapshot_restored",
  ]);
  return record as unknown as RecoveryMaterializationReport;
}

function requireRecoverySensitiveCleanupReport(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
): RecoverySensitiveCleanupReport {
  requireExactObject(value, [
    "schema_version",
    "session_id",
    "snapshot_binding_sha256",
    "restored_root_removed",
    "ephemeral_authority_removed",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-sensitive-cleanup.v1" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      record.restored_root_removed !== true ||
      record.ephemeral_authority_removed !== true) {
    throw new Error("recovery sensitive cleanup evidence is invalid");
  }
  return record as unknown as RecoverySensitiveCleanupReport;
}

function requireRecoverySensitiveCleanupIntent(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
): RecoverySensitiveCleanupIntent {
  requireExactObject(value, [
    "schema_version",
    "session_id",
    "snapshot_binding_sha256",
    "cleanup_started",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-sensitive-cleanup-intent.v1" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      record.cleanup_started !== true) {
    throw new Error("recovery sensitive cleanup intent is invalid");
  }
  return record as unknown as RecoverySensitiveCleanupIntent;
}

function requireRecoveryRestartRequiredReport(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
): RecoveryRestartRequiredReport {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256",
    "completed_phase", "next_phase", "ok",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-restart-required.v1" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      record.completed_phase !== "openbao-restore" ||
      record.next_phase !== "openbao-restart-verified" ||
      record.ok !== true) {
    throw new Error("recovery restart checkpoint is invalid");
  }
  return record as unknown as RecoveryRestartRequiredReport;
}

function isRecoveryRestartRequired(value: unknown): value is RecoveryRestartRequiredReport {
  return isObject(value) && value.schema_version === "v2-029.recovery-restart-required.v1";
}

function requireRecoveryPhaseIntent(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
  phase: "openbao-restore" | "cleanup",
): void {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "phase_id", "ok",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-phase-intent.v1" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      record.phase_id !== phase ||
      record.ok !== true) {
    throw new Error("recovery phase intent is invalid");
  }
}

function requireCleanroomProof(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
): CleanroomProof {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "compose_project",
    "openbao_container_id", "postgres_container_id", "openbao_volume_name",
    "postgres_volume_name", "volumes_absent_before", "openbao_uninitialized_before",
    "postgres_upload_schema_absent_before",
  ]);
  const record = value as Record<string, unknown>;
  const composeProject = `v2-029-recovery-${sessionID}`;
  if (record.schema_version !== "v2-029.cleanroom-proof.v1" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      record.compose_project !== composeProject ||
      typeof record.openbao_container_id !== "string" ||
      !/^[a-f0-9]{64}$/.test(record.openbao_container_id) ||
      typeof record.postgres_container_id !== "string" ||
      !/^[a-f0-9]{64}$/.test(record.postgres_container_id) ||
      record.openbao_volume_name !== `${composeProject}_recovery-openbao-data` ||
      record.postgres_volume_name !== `${composeProject}_recovery-postgres-data` ||
      record.volumes_absent_before !== true ||
      record.openbao_uninitialized_before !== true ||
      record.postgres_upload_schema_absent_before !== true) {
    throw new Error("recovery clean-room proof is invalid");
  }
  return record as unknown as CleanroomProof;
}

function requireOpenBaoCeremony(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
): OpenBaoCeremony {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "container_id",
    "volume_name", "root_token", "unseal_shares",
  ]);
  const record = value as Record<string, unknown>;
  const composeProject = `v2-029-recovery-${sessionID}`;
  if (record.schema_version !== "v2-029.openbao-restore-ceremony.v2" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      typeof record.container_id !== "string" || !/^[a-f0-9]{64}$/.test(record.container_id) ||
      record.volume_name !== `${composeProject}_recovery-openbao-data` ||
      typeof record.root_token !== "string" || !validSecret(record.root_token) ||
      !Array.isArray(record.unseal_shares) ||
      record.unseal_shares.length < 2 || record.unseal_shares.length > 16 ||
      record.unseal_shares.some((share) => typeof share !== "string" || !validSecret(share))) {
    throw new Error("OpenBao recovery ceremony input is invalid");
  }
  return {
    schema_version: "v2-029.openbao-restore-ceremony.v2",
    session_id: record.session_id as string,
    snapshot_binding_sha256: record.snapshot_binding_sha256 as string,
    container_id: record.container_id as string,
    volume_name: record.volume_name as string,
    root_token: record.root_token,
    unseal_shares: [...record.unseal_shares] as string[],
  };
}

function requireManifestSHA256(inputRoot: string, field: string): string {
  const manifest = readBoundedJSON(join(inputRoot, "recovery-manifest.json"), 64 * 1024 * 1024);
  if (!isObject(manifest) || typeof manifest[field] !== "string" ||
      !/^[a-f0-9]{64}$/.test(manifest[field] as string)) {
    throw new Error("recovery manifest hash binding is invalid");
  }
  return manifest[field] as string;
}

function requireOpenBaoRestartProof(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
): { container_id: string } {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "compose_service",
    "container_id", "started_at_before", "started_at_after", "sealed",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.openbao-restart-proof.v1" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      record.compose_service !== "recovery-openbao" ||
      typeof record.container_id !== "string" || !/^[a-f0-9]{64}$/.test(record.container_id) ||
      typeof record.started_at_before !== "string" ||
      typeof record.started_at_after !== "string" ||
      record.started_at_before === record.started_at_after ||
      record.sealed !== true) {
    throw new Error("OpenBao restart proof is invalid");
  }
  return { container_id: record.container_id };
}

function requireOpenBaoToken(output: string): { token: string; accessor: string } {
  const value = parseJSONOutput(output);
  if (!isObject(value) || !isObject(value.auth) ||
      typeof value.auth.client_token !== "string" || !validSecret(value.auth.client_token) ||
      typeof value.auth.accessor !== "string" || !validSecret(value.auth.accessor)) {
    throw new Error("OpenBao credential response is invalid");
  }
  return { token: value.auth.client_token, accessor: value.auth.accessor };
}

function listOpenBaoAccessors(rootToken: string, execute: RecoveryExecutor): string[] {
  const value = parseJSONOutput(execute({
    phase_id: "recovery.credentials_accessors_listed",
    executable: "/openbao/config/operator-command.sh",
    argv: ["list-accessors"],
    input: `${rootToken}\n`,
    environment: recoveryEnvironment(),
  }).stdout);
  if (!isObject(value) || !isObject(value.data) || !Array.isArray(value.data.keys) ||
      value.data.keys.some((key) => typeof key !== "string" || !validSecret(key))) {
    throw new Error("OpenBao accessor inventory is invalid");
  }
  return [...new Set(value.data.keys as string[])].sort();
}

function lookupOpenBaoAccessor(
  rootToken: string,
  accessor: string,
  execute: RecoveryExecutor,
): { scope: string; operation: string } {
  const value = parseJSONOutput(execute({
    phase_id: "recovery.credentials_accessor_inspected",
    executable: "/openbao/config/operator-command.sh",
    argv: ["lookup-accessor"],
    input: `${rootToken}\n${accessor}\n`,
    environment: recoveryEnvironment(),
  }).stdout);
  if (!isObject(value) || !isObject(value.data) || value.data.accessor !== accessor ||
      !isObject(value.data.meta)) {
    throw new Error("OpenBao accessor metadata is invalid");
  }
  const scope = value.data.meta.zapna_scope;
  const operation = value.data.meta.zapna_operation;
  if (scope === undefined && operation === undefined) return { scope: "", operation: "" };
  if (typeof scope !== "string" || typeof operation !== "string" ||
      !/^[a-z0-9-]{1,64}$/.test(scope) || !/^[a-z0-9-]{16,64}$/.test(operation)) {
    throw new Error("OpenBao accessor metadata is invalid");
  }
  return { scope, operation };
}

function revokeOpenBaoAccessor(
  rootToken: string,
  accessor: string,
  execute: RecoveryExecutor,
): void {
  execute({
    phase_id: "recovery.credentials_accessor_revoked",
    executable: "/openbao/config/operator-command.sh",
    argv: ["revoke-accessor-reconcile"],
    input: `${rootToken}\n${accessor}\n`,
    environment: recoveryEnvironment(),
  });
}

function requireOpenBaoRotationState(
  value: unknown,
  sessionID: string,
  snapshotBindingSHA256: string,
): OpenBaoRotationState {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "runtime_token",
    "runtime_accessor", "provisioner_accessor", "replaced_runtime_accessors",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.openbao-runtime-rotation.v1" ||
      record.session_id !== sessionID ||
      record.snapshot_binding_sha256 !== snapshotBindingSHA256 ||
      typeof record.runtime_token !== "string" || !validSecret(record.runtime_token) ||
      typeof record.runtime_accessor !== "string" || !validSecret(record.runtime_accessor) ||
      typeof record.provisioner_accessor !== "string" || !validSecret(record.provisioner_accessor) ||
      !Array.isArray(record.replaced_runtime_accessors) ||
      record.replaced_runtime_accessors.some((accessor) => typeof accessor !== "string" || !validSecret(accessor)) ||
      JSON.stringify(record.replaced_runtime_accessors) !==
        JSON.stringify([...new Set(record.replaced_runtime_accessors as string[])].sort()) ||
      (record.replaced_runtime_accessors as string[]).includes(record.runtime_accessor as string) ||
      (record.replaced_runtime_accessors as string[]).includes(record.provisioner_accessor as string) ||
      record.runtime_accessor === record.provisioner_accessor) {
    throw new Error("OpenBao runtime rotation state is invalid");
  }
  return record as unknown as OpenBaoRotationState;
}

function requireGoRecoveryReport(value: unknown, mode: "dry-run" | "apply"): void {
  const keys = [
    "schema", "mode", "input_binding_sha256", "database_restored", "keyring_authenticated",
    "manifest_verified", "inventory_verified", "target_lease_verified", "target_prepared",
    "provider_inputs_verified", "objects_resealed", "approval_consumed", "complete",
  ];
  requireExactObject(value, keys);
  const record = value as Record<string, unknown>;
  if (record.schema !== "v2-029.upload-recovery.v1" || record.mode !== mode ||
      typeof record.input_binding_sha256 !== "string" ||
      !/^[a-f0-9]{64}$/.test(record.input_binding_sha256) ||
      keys.slice(3).some((key) => typeof record[key] !== "boolean") ||
      record.complete !== true ||
      (mode === "dry-run" && (record.objects_resealed !== false || record.approval_consumed !== false)) ||
      (mode === "apply" && (record.objects_resealed !== true || record.approval_consumed !== true))) {
    throw new Error("Go recovery report is invalid");
  }
}

function parseJSONOutput(output: string): unknown {
  if (Buffer.byteLength(output, "utf8") > 64 * 1024) throw new Error("command output is too large");
  try {
    return JSON.parse(output);
  } catch {
    throw new Error("command output is invalid");
  }
}

function validSecret(value: string): boolean {
  return value.length >= 16 && value.length <= 4096 && /^[A-Za-z0-9._+/=:-]+$/.test(value);
}

function isImmutableImageReference(value: string): boolean {
  const matched = /^([a-z0-9][a-z0-9._:/-]{1,255})@sha256:[a-f0-9]{64}$/.exec(value);
  return matched !== null && matched[1].includes("/") &&
    !matched[1].includes("//") && !matched[1].includes("..") &&
    !matched[1].endsWith("/") && !matched[1].endsWith(":");
}

function readPrivateExternalEvidenceJSON(
  path: string,
  repoRoot: string,
  dependencies: EvidenceSnapshotDependencies,
): unknown {
  const evidencePath = externalReportPath(path, repoRoot);
  const parent = lstatSync(dirname(evidencePath));
  if (parent.isSymbolicLink() || !parent.isDirectory() ||
      (process.platform !== "win32" && (parent.mode & 0o077) !== 0)) {
    throw new Error("offsite target evidence parent is not private");
  }
  const flags = constants.O_RDONLY | (process.platform === "win32" ? 0 : constants.O_NOFOLLOW);
  let descriptor: number | undefined;
  let source: string | undefined;
  try {
    descriptor = openSync(evidencePath, flags);
    const before = fstatSync(descriptor);
    const namedBefore = lstatSync(evidencePath);
    if (!before.isFile() || before.size < 2 || before.size > maximumInputBytes ||
        (process.platform !== "win32" && (before.mode & 0o077) !== 0) ||
        namedBefore.isSymbolicLink() || !namedBefore.isFile() ||
        evidenceStatIdentity(before) !== evidenceStatIdentity(namedBefore) ||
        !samePath(realpathSync(evidencePath), evidencePath)) {
      throw new Error("offsite target evidence file is invalid");
    }
    dependencies.afterEvidenceOpen?.();
    const bytes = readFileSync(descriptor);
    const after = fstatSync(descriptor);
    const namedAfter = lstatSync(evidencePath);
    if (bytes.length !== before.size ||
        evidenceStatIdentity(before) !== evidenceStatIdentity(after) ||
        namedAfter.isSymbolicLink() || !namedAfter.isFile() ||
        evidenceStatIdentity(after) !== evidenceStatIdentity(namedAfter) ||
        !samePath(realpathSync(evidencePath), evidencePath)) {
      throw new Error("offsite target evidence changed while being read");
    }
    source = bytes.toString("utf8");
  } finally {
    if (descriptor !== undefined) closeSync(descriptor);
  }
  if (source === undefined) throw new Error("offsite target evidence snapshot is incomplete");
  try {
    return parseUniqueJSON(source);
  } catch {
    throw new Error("backup JSON evidence is invalid or contains duplicate keys");
  }
}

function evidenceStatIdentity(stat: {
  dev: number | bigint;
  ino: number | bigint;
  mode: number;
  nlink: number;
  size: number;
  mtimeMs: number;
  ctimeMs: number;
}): string {
  const stableFields = [stat.ino, stat.mode, stat.nlink, stat.size, stat.mtimeMs, stat.ctimeMs];
  return (process.platform === "win32" ? stableFields : [stat.dev, ...stableFields]).join(":");
}

function readBoundedJSON(path: string, maximumBytes = maximumInputBytes): unknown {
  requireRegularFile(path, maximumBytes);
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

function requireDirectory(path: string): string {
  const lexical = resolve(path);
  const stat = lstatSync(lexical);
  if (stat.isSymbolicLink() || !stat.isDirectory() || !samePath(realpathSync(lexical), lexical)) {
    throw new Error("recovery input directory is invalid");
  }
  return lexical;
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

function writeAtomicSecret(path: string, value: string): void {
  if (!validSecret(value)) throw new Error("replacement secret is invalid");
  const authorityRoot = requireDirectory(recoveryPostAuthorityRoot);
  if (resolve(path) !== join(authorityRoot, "openbao-runtime-token.next")) {
    throw new Error("replacement secret path is invalid");
  }
  if (existsSync(path)) {
    requireRegularFile(path, maximumInputBytes);
    if (readFileSync(path, "utf8") !== `${value}\n`) {
      throw new Error("replacement secret changed during reconciliation");
    }
    return;
  }
  requireAbsent(path);
  const temporary = join(dirname(path), `.${basename(path)}.${randomUUID()}.tmp`);
  let fd: number | undefined;
  try {
    fd = openSync(temporary, "wx", 0o600);
    writeFileSync(fd, `${value}\n`, "utf8");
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

function requireSourceCleanupBinding(workdir: string, maintenanceEpoch: string): SourceCleanupBinding {
  return sourceCleanupBinding(workdir, maintenanceEpoch, false);
}

function requireResumableSourceCleanupBinding(
  workdir: string,
  maintenanceEpoch: string,
): SourceCleanupBinding {
  return sourceCleanupBinding(workdir, maintenanceEpoch, true);
}

function sourceCleanupBinding(
  workdir: string,
  maintenanceEpoch: string,
  allowAbsent: boolean,
): SourceCleanupBinding {
  requireCanonicalSessionID(maintenanceEpoch);
  const manifestPath = join(workdir, "recovery-manifest.json");
  const manifest = readBoundedJSON(manifestPath, 64 * 1024 * 1024);
  if (!isObject(manifest) || manifest.maintenance_epoch !== maintenanceEpoch ||
      typeof manifest.database_sha256 !== "string" ||
      !/^[a-f0-9]{64}$/.test(manifest.database_sha256) ||
      typeof manifest.openbao_sha256 !== "string" ||
      !/^[a-f0-9]{64}$/.test(manifest.openbao_sha256) ||
      typeof manifest.storage_keyring_escrow_sha256 !== "string" ||
      !/^[a-f0-9]{64}$/.test(manifest.storage_keyring_escrow_sha256)) {
    throw new Error("source cleanup manifest binding is invalid");
  }
  const databasePath = join(workdir, "postgres.dump");
  const openBaoPath = join(workdir, "openbao.snapshot");
  const keyringPath = join(workdir, "storage-keyring-escrow.json");
  for (const [path, maximum, expected] of [
    [databasePath, maximumSnapshotBytes, manifest.database_sha256],
    [openBaoPath, maximumSnapshotBytes, manifest.openbao_sha256],
    [keyringPath, maximumInputBytes * 1024, manifest.storage_keyring_escrow_sha256],
  ] as const) {
    if (!existsSync(path)) {
      if (!allowAbsent) throw new Error("source cleanup artifact is missing");
      continue;
    }
    requireRegularFile(path, maximum);
    if (sha256File(path) !== expected) throw new Error("source cleanup artifact binding is invalid");
  }
  return { databasePath, openBaoPath, keyringPath };
}

function sha256File(path: string): string {
  const digest = createHash("sha256");
  const buffer = Buffer.allocUnsafe(1024 * 1024);
  const fd = openSync(path, "r");
  try {
    for (;;) {
      const bytesRead = readSync(fd, buffer, 0, buffer.length, null);
      if (bytesRead === 0) break;
      digest.update(buffer.subarray(0, bytesRead));
    }
  } finally {
    closeSync(fd);
  }
  return digest.digest("hex");
}

function writeSourceCleanupReport(options: {
  workdir: string;
  backupReport: string;
  cleanupReport: string;
  maintenanceEpoch: string;
  sourceLeaseID: string;
}): void {
  requireSourceCleanupFilesAbsent({
    databasePath: join(options.workdir, "postgres.dump"),
    openBaoPath: join(options.workdir, "openbao.snapshot"),
    keyringPath: join(options.workdir, "storage-keyring-escrow.json"),
  });
  requireRegularFile(join(options.workdir, "storage-keyring-escrow.age"), maximumInputBytes * 1024);
  writeAtomicReport(options.cleanupReport, buildSourceCleanupReport(options));
}

function buildSourceCleanupReport(options: {
  workdir: string;
  backupReport: string;
  maintenanceEpoch: string;
  sourceLeaseID: string;
}): SourceCleanupReport {
  requireCanonicalSessionID(options.maintenanceEpoch);
  requireCanonicalSessionID(options.sourceLeaseID);
  const manifestPath = join(options.workdir, "recovery-manifest.json");
  const manifestBytes = readFileSync(manifestPath);
  const manifest = readBoundedJSON(manifestPath, 64 * 1024 * 1024);
  if (!isObject(manifest) || manifest.maintenance_epoch !== options.maintenanceEpoch) {
    throw new Error("source cleanup manifest binding is invalid");
  }
  requireRegularFile(options.backupReport, maximumReportBytes);
  const backupBytes = readFileSync(options.backupReport);
  return {
    schema_version: "v2-029.source-cleanup.v1",
    maintenance_epoch: options.maintenanceEpoch,
    source_lease_id: options.sourceLeaseID,
    manifest_sha256: createHash("sha256").update(manifestBytes).digest("hex"),
    backup_create_sha256: createHash("sha256").update(backupBytes).digest("hex"),
    cleanup: [
      "database_snapshot_work_file_removed",
      "openbao_snapshot_work_file_removed",
      "plaintext_storage_keyring_removed",
    ],
  };
}

function removeSourceCleanupFiles(binding: SourceCleanupBinding, removeFile: (path: string) => void): void {
  for (const path of [binding.databasePath, binding.openBaoPath, binding.keyringPath]) {
    if (existsSync(path)) removeFile(path);
  }
  requireSourceCleanupFilesAbsent(binding);
}

function requireSourceCleanupFilesAbsent(binding: SourceCleanupBinding): void {
  requireAbsent(binding.databasePath);
  requireAbsent(binding.openBaoPath);
  requireAbsent(binding.keyringPath);
}

function requireExactSourceCleanupReport(
  value: unknown,
  expected: SourceCleanupReport,
): SourceCleanupReport {
  if (JSON.stringify(value) !== JSON.stringify(expected)) {
    throw new Error("source cleanup evidence is invalid");
  }
  return value as SourceCleanupReport;
}

function externalReportPath(path: string, repoRoot: string): string {
  if (!isAbsolute(path) || !/^[a-z0-9][a-z0-9._-]{0,127}\.json$/.test(basename(path))) {
    throw new Error("external report path is invalid");
  }
  const root = canonicalExternalRoot(dirname(path), repoRoot, { mustExist: true });
  return join(root, basename(path));
}

function requireExistingExternalReport(path: string, repoRoot: string): string {
  const target = externalReportPath(path, repoRoot);
  requireRegularFile(target, maximumReportBytes);
  return target;
}

function snapshotAuthorityPath(reportFile: string): string {
  return join(dirname(reportFile), `.${basename(reportFile)}.snapshot-authority`);
}

function recoverySessionPath(reportFile: string): string {
  return join(dirname(reportFile), `.${basename(reportFile)}.session.json`);
}

function recoveryPhaseJournalPath(reportFile: string, sessionID: string, phase: string): string {
  return join(dirname(reportFile), `.${basename(reportFile)}.${sessionID}.${phase}.json`);
}

function cleanupRecoveryPrivateState(
  reportFile: string,
  session: RecoverySession,
  authorityPath: string,
): void {
  for (const phase of ["materialized", "restart-required", "sensitive-cleanup", ...expectedRestoreOrder]) {
    const path = recoveryPhaseJournalPath(reportFile, session.session_id, phase);
    if (existsSync(path)) unlinkSync(path);
    const intentPath = `${path}.intent`;
    if (existsSync(intentPath)) unlinkSync(intentPath);
  }
  if (existsSync(authorityPath)) unlinkSync(authorityPath);
  const sessionPath = recoverySessionPath(reportFile);
  if (existsSync(sessionPath)) unlinkSync(sessionPath);
  if (existsSync(sessionPath) || existsSync(authorityPath)) {
    throw new Error("recovery private journal cleanup failed");
  }
}

function restoredSnapshotRoot(cleanRoom: string, sourceRoot: string): string {
  if (!isCanonicalPortableAbsolutePath(sourceRoot)) throw new Error("backup source root is invalid");
  const pathAPI = posixPath.isAbsolute(sourceRoot) ? posixPath : win32Path;
  const suffix = pathAPI.relative(pathAPI.parse(sourceRoot).root, sourceRoot);
  const segments = suffix.split(/[\\/]+/);
  if (!suffix || segments.some((segment) => segment === "" || segment === "." || segment === "..")) {
    throw new Error("backup source root is invalid");
  }
  return join(cleanRoom, ...segments);
}

function isCanonicalPortableAbsolutePath(value: string): boolean {
  return (posixPath.isAbsolute(value) && posixPath.normalize(value) === value) ||
    (win32Path.isAbsolute(value) && win32Path.normalize(value) === value);
}

function requireCanonicalSessionID(value: string): void {
  if (!/^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/.test(value)) {
    throw new Error("recovery session identity is invalid");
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
