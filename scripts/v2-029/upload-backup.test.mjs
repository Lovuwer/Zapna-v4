import assert from "node:assert/strict";
import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { mkdtemp } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

import {
  createBackup,
  drillBackup,
  pruneBackup,
  runCLI,
  verifyBackupTarget,
} from "./upload-backup.ts";

const repoRoot = process.cwd();
const resticVersion = "restic 0.18.1 compiled with go1.23.4 on linux/amd64\n";
const ageVersion = "v1.3.1\n";

test("verify-target accepts only privacy-safe independent-target evidence", async (t) => {
  const fixture = await makeFixture(t);
  const evidenceFile = join(fixture.root, "offsite-target-evidence.json");
  const reportFile = join(fixture.root, "backup-target-report.json");
  writeFileSync(evidenceFile, `${JSON.stringify(targetEvidence())}\n`);

  const report = verifyBackupTarget({ evidenceFile, reportFile, repoRoot });

  assert.equal(report.ok, true);
  assert.equal(report.schema_version, "v2-029.backup-target.v1");
  assert.ok(report.checks.every(({ ok }) => ok));
  const retained = readFileSync(reportFile, "utf8");
  assert.deepEqual(JSON.parse(retained), report);
  assert.doesNotMatch(retained, /endpoint|credential|sha256|\/tmp|\\temp/i);
});

test("verify-target rejects shared failure domains, credentials, privacy fields, and wrong tool identities", async (t) => {
  const fixture = await makeFixture(t);
  const cases = [
    ["endpoint", { endpoint_distinct: false }],
    ["host", { host_distinct: false }],
    ["failure-domain", { failure_domain_distinct: false }],
    ["credentials", { credential_sets_distinct: false }],
    ["writer-delete", { writer_lock_delete_only: false }],
    ["restic-version", { restic_image: `restic/restic:0.18.0@sha256:${"a".repeat(64)}` }],
    ["age-version", { age_image: `ghcr.io/fylip/age:v1.3.0@sha256:${"b".repeat(64)}` }],
    ["secret-bearing", { endpoint: "https://backup.example.invalid" }],
  ];
  for (const [name, changes] of cases) {
    const evidenceFile = join(fixture.root, `${name}.json`);
    const reportFile = join(fixture.root, `${name}-report.json`);
    writeFileSync(evidenceFile, `${JSON.stringify({ ...targetEvidence(), ...changes })}\n`);
    assert.throws(() => verifyBackupTarget({ evidenceFile, reportFile, repoRoot }));
    assert.equal(existsSync(reportFile), false);
  }
});

test("create encrypts escrow before fixed restic backup/check and publishes a bounded report", async (t) => {
  const fixture = await makeFixture(t);
  const workdir = join(fixture.root, "staging");
  const reportFile = join(fixture.root, "backup-create.json");
  mkdirSync(workdir);
  writeStagingFixture(workdir);
  const commands = [];
  const run = (command) => {
    commands.push(command);
    if (command.phase_id === "backup.age_version") return { exitCode: 0, stdout: ageVersion };
    if (command.phase_id === "backup.restic_version") return { exitCode: 0, stdout: resticVersion };
    if (command.phase_id === "backup.keyring_escrow_encrypted") {
      writeFileSync(join(workdir, "storage-keyring-escrow.age"), "age-encrypted-fixture\n", { mode: 0o600 });
      return { exitCode: 0, stdout: "secret output that must never escape" };
    }
    if (command.phase_id === "backup.snapshot_created") {
      return {
        exitCode: 0,
        stdout: `${JSON.stringify({ message_type: "status", percent_done: 1 })}\n${JSON.stringify({
          message_type: "summary",
          snapshot_id: "c".repeat(64),
          total_files_processed: 8,
          total_bytes_processed: 512,
        })}\n`,
      };
    }
    return { exitCode: 0, stdout: "repository path and credential must not escape" };
  };

  const report = createBackup({ workdir, reportFile, repoRoot }, { run });

  assert.equal(report.ok, true);
  assert.deepEqual(commands.map(({ phase_id }) => phase_id), [
    "backup.age_version",
    "backup.restic_version",
    "backup.keyring_escrow_encrypted",
    "backup.snapshot_created",
    "backup.repository_checked",
  ]);
  assert.deepEqual(commands[2].argv, [
    "--encrypt",
    "--recipients-file", "/run/secrets/upload_backup_age_recipients",
    "--output", join(workdir, "storage-keyring-escrow.age"),
    join(workdir, "storage-keyring-escrow.json"),
  ]);
  assert.deepEqual(commands[3].argv, [
    "backup", "--json", "--no-scan", "--tag", "zapna-v2-029-upload-recovery", "--", workdir,
  ]);
  assert.deepEqual(commands[4].argv, ["check", "--read-data"]);
  assert.equal(existsSync(join(workdir, "storage-keyring-escrow.json")), false);
  assert.equal(existsSync(join(workdir, "storage-keyring-escrow.age")), true);
  const retained = readFileSync(reportFile, "utf8");
  assert.doesNotMatch(retained, /secret output|repository path|snapshot_id|[a-f0-9]{64}/i);
});

test("create fails closed on wrong versions, malformed restic evidence, missing ciphertext, and overwrite", async (t) => {
  const mutations = [
    ["age", () => ({ exitCode: 0, stdout: "v1.3.0\n" })],
    ["restic", () => ({ exitCode: 0, stdout: "restic 0.18.0 compiled with go1.23.4 on linux/amd64\n" })],
    ["ciphertext", () => ({ exitCode: 0, stdout: "" })],
    ["summary", ({ workdir }) => {
      writeFileSync(join(workdir, "storage-keyring-escrow.age"), "encrypted\n");
      return { exitCode: 0, stdout: "{\"message_type\":\"status\"}\n" };
    }],
  ];
  for (const [name, mutation] of mutations) {
    const fixture = await makeFixture(t);
    const workdir = join(fixture.root, "staging");
    const reportFile = join(fixture.root, "backup-create.json");
    mkdirSync(workdir);
    writeStagingFixture(workdir);
    const run = (command) => {
      if (command.phase_id === "backup.age_version") return name === "age" ? mutation({ workdir }) : { exitCode: 0, stdout: ageVersion };
      if (command.phase_id === "backup.restic_version") return name === "restic" ? mutation({ workdir }) : { exitCode: 0, stdout: resticVersion };
      if (command.phase_id === "backup.keyring_escrow_encrypted") {
        if (name === "ciphertext") return mutation({ workdir });
        writeFileSync(join(workdir, "storage-keyring-escrow.age"), "encrypted\n");
        return { exitCode: 0, stdout: "" };
      }
      if (command.phase_id === "backup.snapshot_created") {
        if (name === "summary") return mutation({ workdir });
        return { exitCode: 0, stdout: `${JSON.stringify({
          message_type: "summary",
          snapshot_id: "c".repeat(64),
          total_files_processed: 1,
          total_bytes_processed: 1,
        })}\n` };
      }
      return { exitCode: 0, stdout: "" };
    };
    assert.throws(() => createBackup({ workdir, reportFile, repoRoot }, { run }));
    assert.equal(existsSync(reportFile), false);
  }

  const fixture = await makeFixture(t);
  const workdir = join(fixture.root, "staging");
  const reportFile = join(fixture.root, "backup-create.json");
  mkdirSync(workdir);
  writeStagingFixture(workdir);
  writeFileSync(reportFile, "{}\n");
  let called = false;
  assert.throws(() => createBackup({ workdir, reportFile, repoRoot }, { run: () => {
    called = true;
    return { exitCode: 0, stdout: "" };
  } }));
  assert.equal(called, false);
  assert.equal(readFileSync(reportFile, "utf8"), "{}\n");
});

test("create requires mechanical pre-epoch policy denial evidence", async (t) => {
  for (const denied of [undefined, false]) {
    const fixture = await makeFixture(t);
    const workdir = join(fixture.root, "staging");
    const reportFile = join(fixture.root, "backup-create.json");
    mkdirSync(workdir);
    writeStagingFixture(workdir);
    const inputPath = join(workdir, "backup-input-report.json");
    const input = JSON.parse(readFileSync(inputPath, "utf8"));
    if (denied === undefined) {
      delete input.pre_epoch_policy_denied;
    } else {
      input.pre_epoch_policy_denied = denied;
    }
    writeFileSync(inputPath, `${JSON.stringify(input)}\n`);
    let called = false;
    assert.throws(() => createBackup({ workdir, reportFile, repoRoot }, { run: () => {
      called = true;
      return { exitCode: 0, stdout: "" };
    } }));
    assert.equal(called, false);
    assert.equal(existsSync(reportFile), false);
  }
});

test("prune requires exact attended off-primary authorization before fixed retention", async (t) => {
  const fixture = await makeFixture(t);
  const authorizationFile = join(fixture.root, "pruner-authorization.json");
  const reportFile = join(fixture.root, "backup-prune.json");
  writeFileSync(authorizationFile, `${JSON.stringify(prunerAuthorization())}\n`, { mode: 0o600 });
  const commands = [];
  const report = pruneBackup({ authorizationFile, reportFile, repoRoot }, { run: (command) => {
    commands.push(command);
    return {
      exitCode: 0,
      stdout: command.phase_id === "backup.restic_version" ? resticVersion : "sensitive prune output",
    };
  } });

  assert.equal(report.ok, true);
  assert.deepEqual(commands.map(({ phase_id }) => phase_id), [
    "backup.restic_version",
    "backup.retention_pruned",
    "backup.repository_checked",
  ]);
  assert.deepEqual(commands[1].argv, [
    "forget", "--keep-within", "30d", "--keep-daily", "7", "--keep-weekly", "5",
    "--keep-monthly", "12", "--prune",
  ]);
  assert.doesNotMatch(readFileSync(reportFile, "utf8"), /sensitive prune output|authorization/i);
});

test("prune rejects production-host, broad, destructive, or secret-bearing authorization before execution", async (t) => {
  const fixture = await makeFixture(t);
  const cases = [
    { production_host_present: true },
    { prefix_scoped: false },
    { protected_noncurrent_versions_preserved: false },
    { production_object_access: true },
    { credential: "must-not-escape" },
  ];
  for (const [index, changes] of cases.entries()) {
    const authorizationFile = join(fixture.root, `authorization-${index}.json`);
    const reportFile = join(fixture.root, `report-${index}.json`);
    writeFileSync(authorizationFile, `${JSON.stringify({ ...prunerAuthorization(), ...changes })}\n`);
    let called = false;
    assert.throws(() => pruneBackup({ authorizationFile, reportFile, repoRoot }, { run: () => {
      called = true;
      return { exitCode: 0, stdout: "" };
    } }));
    assert.equal(called, false);
    assert.equal(existsSync(reportFile), false);
  }
});

test("drill restores into an empty root, validates independent Go recovery evidence, and scrubs output", async (t) => {
  const fixture = await makeFixture(t);
  const cleanRoomRoot = join(fixture.root, "clean-room");
  const snapshotReport = join(fixture.root, "backup-create.json");
  const recoveryReport = join(fixture.root, "upload-recovery-report.json");
  const reportFile = join(fixture.root, "backup-restore-report.json");
  mkdirSync(cleanRoomRoot);
  writeFileSync(snapshotReport, `${JSON.stringify(createReport())}\n`);
  writeFileSync(recoveryReport, `${JSON.stringify(goRecoveryReport())}\n`);
  const commands = [];
  const report = drillBackup({ cleanRoomRoot, snapshotReport, recoveryReport, reportFile, repoRoot }, { run: (command) => {
    commands.push(command);
    if (command.phase_id === "backup.age_version") return { exitCode: 0, stdout: ageVersion };
    if (command.phase_id === "backup.restic_version") return { exitCode: 0, stdout: resticVersion };
    if (command.phase_id === "backup.snapshot_restored") writeFileSync(join(cleanRoomRoot, "restored"), "ok\n");
    return { exitCode: 0, stdout: "raw restore path and token must not escape" };
  } });

  assert.equal(report.ok, true);
  assert.deepEqual(commands.map(({ phase_id }) => phase_id), [
    "backup.age_version",
    "backup.restic_version",
    "backup.repository_checked",
    "backup.snapshot_restored",
  ]);
  assert.deepEqual(commands[3].argv, ["restore", "latest", "--target", cleanRoomRoot, "--verify"]);
  const retained = readFileSync(reportFile, "utf8");
  assert.doesNotMatch(retained, /raw restore|token|clean-room|upload-recovery-report|sha256/i);
});

test("drill rejects non-empty roots, incomplete snapshots, wrong recovery order, retained authority, and command failure", async (t) => {
  const fixture = await makeFixture(t);
  const base = {
    cleanRoomRoot: join(fixture.root, "clean-room"),
    snapshotReport: join(fixture.root, "backup-create.json"),
    recoveryReport: join(fixture.root, "upload-recovery-report.json"),
    reportFile: join(fixture.root, "backup-restore-report.json"),
    repoRoot,
  };
  mkdirSync(base.cleanRoomRoot);
  writeFileSync(base.snapshotReport, `${JSON.stringify(createReport())}\n`);
  writeFileSync(base.recoveryReport, `${JSON.stringify(goRecoveryReport())}\n`);
  writeFileSync(join(base.cleanRoomRoot, "caller-owned"), "preserve\n");
  assert.throws(() => drillBackup(base, { run: () => ({ exitCode: 0, stdout: "" }) }));
  rmSync(join(base.cleanRoomRoot, "caller-owned"));

  writeFileSync(base.snapshotReport, `${JSON.stringify({ ...createReport(), ok: false })}\n`);
  assert.throws(() => drillBackup(base, { run: () => ({ exitCode: 0, stdout: "" }) }));
  writeFileSync(base.snapshotReport, `${JSON.stringify(createReport())}\n`);

  writeFileSync(base.recoveryReport, `${JSON.stringify({ ...goRecoveryReport(), restore_order: ["objects", "postgres"] })}\n`);
  assert.throws(() => drillBackup(base, { run: () => ({ exitCode: 0, stdout: "" }) }));
  writeFileSync(base.recoveryReport, `${JSON.stringify({ ...goRecoveryReport(), ephemeral_authority_removed: false })}\n`);
  assert.throws(() => drillBackup(base, { run: () => ({ exitCode: 0, stdout: "" }) }));
  writeFileSync(base.recoveryReport, `${JSON.stringify(goRecoveryReport())}\n`);

  assert.throws(() => drillBackup(base, { run: (command) => ({
    exitCode: command.phase_id === "backup.repository_checked" ? 7 : 0,
    stdout: command.phase_id === "backup.age_version" ? ageVersion : resticVersion,
  }) }));
  assert.equal(existsSync(base.reportFile), false);
});

test("CLI rejects reordered or extended contracts before executing commands", () => {
  let called = false;
  const code = runCLI([
    "create", "--report", "report.json", "--workdir", "staging", "--extra",
  ], { run: () => {
    called = true;
    return { exitCode: 0, stdout: "" };
  } });
  assert.equal(code, 1);
  assert.equal(called, false);
});

function targetEvidence() {
  return {
    schema_version: "v2-029.offsite-target-evidence.v1",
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
    restic_image: `restic/restic:0.18.1@sha256:${"a".repeat(64)}`,
    age_image: `ghcr.io/fylip/age:v1.3.1@sha256:${"b".repeat(64)}`,
  };
}

function prunerAuthorization() {
  return {
    schema_version: "v2-029.backup-pruner-authorization.v1",
    attended: true,
    off_primary: true,
    prefix_scoped: true,
    production_host_present: false,
    protected_noncurrent_versions_preserved: true,
    production_object_access: false,
    target_admin_access: false,
  };
}

function createReport() {
  return {
    schema_version: "v2-029.backup-create.v1",
    ok: true,
    tool_versions: { restic: "0.18.1", age: "1.3.1" },
    checks: [
      { rule_id: "backup.source_epoch_consistent", ok: true },
      { rule_id: "backup.staging_complete", ok: true },
      { rule_id: "backup.keyring_escrow_encrypted", ok: true },
      { rule_id: "backup.snapshot_complete", ok: true },
      { rule_id: "backup.repository_checked", ok: true },
    ],
    command_exits: [
      { command_id: "backup.age_version", exit_code: 0 },
      { command_id: "backup.restic_version", exit_code: 0 },
      { command_id: "backup.keyring_escrow_encrypted", exit_code: 0 },
      { command_id: "backup.snapshot_created", exit_code: 0 },
      { command_id: "backup.repository_checked", exit_code: 0 },
    ],
  };
}

function goRecoveryReport() {
  return {
    schema_version: "v2-029.upload-recovery-drill.v1",
    dry_run_ok: true,
    apply_ok: true,
    source_epoch_unchanged: true,
    target_lease_verified: true,
    empty_targets_verified: true,
    postgres_restored: true,
    openbao_restored: true,
    objects_resealed: true,
    credentials_rotated: true,
    variant_origin_no_cache_verified: true,
    ephemeral_authority_removed: true,
    restore_order: [
      "postgres",
      "openbao",
      "objects",
      "re-seal",
      "rotate-credentials",
      "variant-origin",
      "cleanup",
    ],
  };
}

function writeStagingFixture(workdir) {
  writeFileSync(join(workdir, "backup-input-report.json"), `${JSON.stringify({
    schema_version: "v2-029.backup-input.v1",
    source_epoch_consistent: true,
    transfer_window_elapsed: true,
    pre_epoch_policy_denied: true,
    active_writes_drained: true,
    postgres_dump_complete: true,
    openbao_snapshot_complete: true,
    deployment_inventory_sanitized: true,
    recovery_manifest_finalized: true,
    final_epoch_unchanged: true,
    source_resume_pending: true,
  })}\n`);
  for (const name of ["postgres.dump", "openbao.snapshot", "recovery-manifest.json", "deployment-inventory.json"]) {
    writeFileSync(join(workdir, name), `${name}\n`);
  }
  writeFileSync(join(workdir, "storage-keyring-escrow.json"), "{\"keys\":[]}\n", { mode: 0o600 });
}

async function makeFixture(t) {
  const root = await mkdtemp(join(tmpdir(), "v2-029-backup-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  return { root };
}
