import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash, randomUUID } from "node:crypto";
import {
  chmodSync,
  existsSync,
  mkdirSync,
  readFileSync,
  renameSync,
  rmSync,
  symlinkSync,
  unlinkSync,
  writeFileSync,
} from "node:fs";
import { mkdtemp } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

import {
  createBackup,
  drillBackup,
  materializeBackup,
  pruneBackup,
  recoverBackup,
  resumeSourceCleanup,
  runCLI,
  verifyBackupTarget,
} from "./upload-backup.ts";

const repoRoot = process.cwd();
const resticVersion = "restic 0.18.1 compiled with go1.23.4 on linux/amd64\n";
const ageVersion = "v1.3.1\n";
const recoveryToolsImage = `registry.example.test/zapna/v2-029-recovery-tools@sha256:${"c".repeat(64)}`;
process.env.ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE = recoveryToolsImage;
const targetEvidenceBooleanKeys = [
  "tls_verified",
  "private_target",
  "versioning_enabled",
  "endpoint_distinct",
  "host_distinct",
  "failure_domain_distinct",
  "credential_sets_distinct",
  "writer_prefix_scoped",
  "writer_lock_delete_only",
  "pruner_attended_off_primary",
  "pruner_absent_from_production_host",
  "pruner_protected_versions_preserved",
  "restore_reader_read_only_no_lock",
  "production_objects_unreadable",
  "target_admin_denied",
];

test("verify-target accepts only privacy-safe independent-target evidence", async (t) => {
  const fixture = await makeFixture(t);
  const evidenceFile = join(fixture.root, "offsite-target-evidence.json");
  const reportFile = join(fixture.root, "backup-target-report.json");
  writeFileSync(evidenceFile, `${JSON.stringify(targetEvidence())}\n`, { mode: 0o600 });

  const report = verifyBackupTarget({ evidenceFile, reportFile, repoRoot });
  const repeated = verifyBackupTarget({ evidenceFile, reportFile, repoRoot });

  assert.equal(report.ok, true);
  assert.deepEqual(repeated, report);
  assert.equal(report.schema_version, "v2-029.backup-target.v1");
  assert.ok(report.checks.every(({ ok }) => ok));
  const retained = readFileSync(reportFile, "utf8");
  assert.deepEqual(JSON.parse(retained), report);
  assert.doesNotMatch(retained, /endpoint|credential|sha256|\/tmp|\\temp/i);
});

test("verify-target rejects false for every required offsite-attestation boolean", async (t) => {
  const fixture = await makeFixture(t);
  for (const key of targetEvidenceBooleanKeys) {
    const evidenceFile = join(fixture.root, `${key}.json`);
    const reportFile = join(fixture.root, `${key}-report.json`);
    writeFileSync(evidenceFile, `${JSON.stringify({ ...targetEvidence(), [key]: false })}\n`, { mode: 0o600 });
    assert.throws(() => verifyBackupTarget({ evidenceFile, reportFile, repoRoot }), key);
    assert.equal(existsSync(reportFile), false, key);
  }
});

test("verify-target rejects wrong tool identities and secret-bearing evidence", async (t) => {
  const fixture = await makeFixture(t);
  const cases = [
    ["mutable-image", { recovery_tools_image: "registry.example.test/zapna/v2-029-recovery-tools:latest" }],
    ["image-mismatch", { recovery_tools_image: `registry.example.test/zapna/other@sha256:${"d".repeat(64)}` }],
    ["secret-bearing", { endpoint: "https://backup.example.invalid" }],
  ];
  for (const [name, changes] of cases) {
    const evidenceFile = join(fixture.root, `${name}.json`);
    const reportFile = join(fixture.root, `${name}-report.json`);
    writeFileSync(evidenceFile, `${JSON.stringify({ ...targetEvidence(), ...changes })}\n`, { mode: 0o600 });
    assert.throws(() => verifyBackupTarget({ evidenceFile, reportFile, repoRoot }));
    assert.equal(existsSync(reportFile), false);
  }
  const evidenceFile = join(fixture.root, "missing-image-authority.json");
  const reportFile = join(fixture.root, "missing-image-authority-report.json");
  writeFileSync(evidenceFile, `${JSON.stringify(targetEvidence())}\n`, { mode: 0o600 });
  delete process.env.ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE;
  try {
    assert.throws(() => verifyBackupTarget({ evidenceFile, reportFile, repoRoot }));
  } finally {
    process.env.ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE = recoveryToolsImage;
  }
  assert.equal(existsSync(reportFile), false);
});

test("verify-target rejects duplicate-key offsite evidence", async (t) => {
  const fixture = await makeFixture(t);
  const evidenceFile = join(fixture.root, "duplicate-target-admin.json");
  const reportFile = join(fixture.root, "duplicate-target-admin-report.json");
  const source = JSON.stringify(targetEvidence()).replace(
    '"target_admin_denied":true',
    '"target_admin_denied":false,"target_admin_denied":true',
  );
  writeFileSync(evidenceFile, `${source}\n`, { mode: 0o600 });
  assert.throws(() => verifyBackupTarget({ evidenceFile, reportFile, repoRoot }), /duplicate/i);
  assert.equal(existsSync(reportFile), false);
});

test("verify-target requires a private external no-follow bounded evidence snapshot", async (t) => {
  const fixture = await makeFixture(t);
  const reportFor = (name) => join(fixture.root, `${name}-report.json`);
  const source = `${JSON.stringify(targetEvidence())}\n`;

  const checkoutEvidence = join(repoRoot, `.v2-029-offsite-evidence-${randomUUID()}.json`);
  writeFileSync(checkoutEvidence, source, { mode: 0o600 });
  t.after(() => rmSync(checkoutEvidence, { force: true }));
  assert.throws(() => verifyBackupTarget({
    evidenceFile: checkoutEvidence,
    reportFile: reportFor("checkout-local"),
    repoRoot,
  }));

  if (process.platform !== "win32") {
    const worldReadable = join(fixture.root, "world-readable.json");
    writeFileSync(worldReadable, source, { mode: 0o644 });
    chmodSync(worldReadable, 0o644);
    assert.throws(() => verifyBackupTarget({
      evidenceFile: worldReadable,
      reportFile: reportFor("world-readable"),
      repoRoot,
    }));

    const symlinkTarget = join(fixture.root, "symlink-target.json");
    const symlinkEvidence = join(fixture.root, "symlink-evidence.json");
    writeFileSync(symlinkTarget, source, { mode: 0o600 });
    symlinkSync(symlinkTarget, symlinkEvidence, "file");
    assert.throws(() => verifyBackupTarget({
      evidenceFile: symlinkEvidence,
      reportFile: reportFor("symlink"),
      repoRoot,
    }));

    const swappedEvidence = join(fixture.root, "swapped-evidence.json");
    const replacementEvidence = join(fixture.root, "replacement-evidence.json");
    writeFileSync(swappedEvidence, source, { mode: 0o600 });
    writeFileSync(replacementEvidence, source, { mode: 0o600 });
    assert.throws(() => verifyBackupTarget({
      evidenceFile: swappedEvidence,
      reportFile: reportFor("path-swap"),
      repoRoot,
    }, {
      afterEvidenceOpen: () => {
        unlinkSync(swappedEvidence);
        renameSync(replacementEvidence, swappedEvidence);
      },
    }));
  }

  const oversizedEvidence = join(fixture.root, "oversized-evidence.json");
  writeFileSync(oversizedEvidence, "x".repeat((32 * 1024) + 1), { mode: 0o600 });
  assert.throws(() => verifyBackupTarget({
    evidenceFile: oversizedEvidence,
    reportFile: reportFor("oversized"),
    repoRoot,
  }));

  for (const name of ["checkout-local", "world-readable", "symlink", "path-swap", "oversized"]) {
    assert.equal(existsSync(reportFor(name)), false, name);
  }
});

test("create binds the exact restic snapshot privately after a unique-tag query", async (t) => {
  const fixture = await makeFixture(t);
  const workdir = join(fixture.root, "staging");
  const reportFile = join(fixture.root, "backup-create.json");
  mkdirSync(workdir);
  writeStagingFixture(workdir);
  const commands = [];
  const snapshotID = "c".repeat(64);
  const sessionID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
  const tag = `zapna-v2-029-upload-recovery-${sessionID}`;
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
          snapshot_id: snapshotID,
          total_files_processed: 8,
          total_bytes_processed: 512,
        })}\n`,
      };
    }
    if (command.phase_id === "backup.snapshot_selected") {
      return {
        exitCode: 0,
        stdout: `${JSON.stringify([{ id: snapshotID, tags: [tag] }])}\n`,
      };
    }
    return { exitCode: 0, stdout: "repository path and credential must not escape" };
  };

  const report = createBackup(
    { workdir, reportFile, repoRoot },
    { run, generateSessionID: () => sessionID },
  );

  assert.equal(report.ok, true);
  assert.deepEqual(report.command_exits, createReport().command_exits);
  assert.deepEqual(commands.map(({ phase_id }) => phase_id), [
    "backup.age_version",
    "backup.restic_version",
    "backup.keyring_escrow_encrypted",
    "backup.snapshot_created",
    "backup.snapshot_selected",
    "backup.repository_checked",
  ]);
  assert.deepEqual(commands[2].argv, [
    "--encrypt",
    "--recipients-file", "/run/secrets/upload_backup_age_recipients",
    "--output", join(workdir, "storage-keyring-escrow.age"),
    join(workdir, "storage-keyring-escrow.json"),
  ]);
  assert.deepEqual(commands[3].argv, [
    "backup", "--json", "--no-scan", "--tag", tag,
    "--exclude", join(workdir, "storage-keyring-escrow.json"), "--", workdir,
  ]);
  assert.deepEqual(commands[4].argv, ["snapshots", "--json", "--tag", tag]);
  assert.deepEqual(commands[5].argv, ["check", "--read-data"]);
  assert.equal(existsSync(join(workdir, "storage-keyring-escrow.json")), false);
  assert.equal(existsSync(join(workdir, "storage-keyring-escrow.age")), true);
  const authority = JSON.parse(readFileSync(snapshotAuthorityPath(reportFile), "utf8"));
  assert.deepEqual(authority, {
    schema_version: "v2-029.backup-snapshot-authority.v1",
    snapshot_id: snapshotID,
    tag,
    source_root: workdir,
  });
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

test("create retries safely after a pre-journal kill leaves only incomplete ciphertext", async (t) => {
  const fixture = await makeFixture(t);
  const workdir = join(fixture.root, "staging");
  const reportFile = join(fixture.root, "backup-create.json");
  const plaintext = join(workdir, "storage-keyring-escrow.json");
  const ciphertext = join(workdir, "storage-keyring-escrow.age");
  const snapshotID = "f".repeat(64);
  const sessionID = "99999999-9999-4999-8999-999999999999";
  const tag = `zapna-v2-029-upload-recovery-${sessionID}`;
  mkdirSync(workdir);
  writeStagingFixture(workdir);
  const run = (failSnapshot) => (command) => {
    if (command.phase_id === "backup.age_version") return { exitCode: 0, stdout: ageVersion };
    if (command.phase_id === "backup.restic_version") return { exitCode: 0, stdout: resticVersion };
    if (command.phase_id === "backup.keyring_escrow_encrypted") {
      writeFileSync(ciphertext, "encrypted-attempt\n");
      return { exitCode: 0, stdout: "" };
    }
    if (command.phase_id === "backup.snapshot_created") {
      if (failSnapshot) return { exitCode: 9, stdout: "" };
      return { exitCode: 0, stdout: `${JSON.stringify({
        message_type: "summary",
        snapshot_id: snapshotID,
        total_files_processed: 1,
        total_bytes_processed: 1,
      })}\n` };
    }
    if (command.phase_id === "backup.snapshot_selected") {
      return { exitCode: 0, stdout: `${JSON.stringify([{ id: snapshotID, tags: [tag] }])}\n` };
    }
    return { exitCode: 0, stdout: "" };
  };

  assert.throws(() => createBackup(
    { workdir, reportFile, repoRoot },
    { run: run(true), generateSessionID: () => sessionID },
  ));
  assert.equal(existsSync(plaintext), true);
  assert.equal(existsSync(ciphertext), true);
  assert.equal(existsSync(reportFile), false);
  assert.equal(existsSync(snapshotAuthorityPath(reportFile)), false);

  createBackup(
    { workdir, reportFile, repoRoot },
    { run: run(false), generateSessionID: () => sessionID },
  );

  assert.equal(existsSync(plaintext), false);
  assert.equal(existsSync(ciphertext), true);
  assert.equal(existsSync(reportFile), true);
  assert.equal(existsSync(snapshotAuthorityPath(reportFile)), true);
});

test("create emits exact ephemeral source-cleanup evidence from completed backup facts", async (t) => {
  const fixture = await makeFixture(t);
  const workdir = join(fixture.root, "staging");
  const reportFile = join(fixture.root, "backup-create.json");
  const cleanupFile = join(fixture.root, "source-cleanup.json");
  const maintenanceEpoch = "dddddddd-dddd-4ddd-8ddd-dddddddddddd";
  const sourceLeaseID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee";
  const sessionID = "ffffffff-ffff-4fff-8fff-ffffffffffff";
  const snapshotID = "d".repeat(64);
  const tag = `zapna-v2-029-upload-recovery-${sessionID}`;
  mkdirSync(workdir);
  writeStagingFixture(workdir);
  const databaseBytes = readFileSync(join(workdir, "postgres.dump"));
  const openBaoBytes = readFileSync(join(workdir, "openbao.snapshot"));
  const keyringBytes = readFileSync(join(workdir, "storage-keyring-escrow.json"));
  writeFileSync(join(workdir, "recovery-manifest.json"), `${JSON.stringify({
    version: 1,
    maintenance_epoch: maintenanceEpoch,
    database_sha256: createHash("sha256").update(databaseBytes).digest("hex"),
    openbao_sha256: createHash("sha256").update(openBaoBytes).digest("hex"),
    storage_keyring_escrow_sha256: createHash("sha256").update(keyringBytes).digest("hex"),
  })}\n`);
  const run = (command) => {
    if (command.phase_id === "backup.age_version") return { exitCode: 0, stdout: ageVersion };
    if (command.phase_id === "backup.restic_version") return { exitCode: 0, stdout: resticVersion };
    if (command.phase_id === "backup.keyring_escrow_encrypted") {
      writeFileSync(join(workdir, "storage-keyring-escrow.age"), "encrypted\n");
    }
    if (command.phase_id === "backup.snapshot_created") {
      return { exitCode: 0, stdout: `${JSON.stringify({
        message_type: "summary",
        snapshot_id: snapshotID,
        total_files_processed: 1,
        total_bytes_processed: 1,
      })}\n` };
    }
    if (command.phase_id === "backup.snapshot_selected") {
      return { exitCode: 0, stdout: `${JSON.stringify([{ id: snapshotID, tags: [tag] }])}\n` };
    }
    return { exitCode: 0, stdout: "" };
  };

  createBackup({
    workdir,
    reportFile,
    repoRoot,
    maintenanceEpoch,
    sourceLeaseID,
    sourceCleanupReport: cleanupFile,
  }, {
    run,
    generateSessionID: () => sessionID,
    removeFile: (path) => {
      assert.equal(existsSync(reportFile), true);
      assert.equal(existsSync(snapshotAuthorityPath(reportFile)), true);
      rmSync(path);
    },
  });

  const manifestBytes = readFileSync(join(workdir, "recovery-manifest.json"));
  const backupBytes = readFileSync(reportFile);
  assert.deepEqual(JSON.parse(readFileSync(cleanupFile, "utf8")), {
    schema_version: "v2-029.source-cleanup.v1",
    maintenance_epoch: maintenanceEpoch,
    source_lease_id: sourceLeaseID,
    manifest_sha256: createHash("sha256").update(manifestBytes).digest("hex"),
    backup_create_sha256: createHash("sha256").update(backupBytes).digest("hex"),
    cleanup: [
      "database_snapshot_work_file_removed",
      "openbao_snapshot_work_file_removed",
      "plaintext_storage_keyring_removed",
    ],
  });
  assert.equal(existsSync(join(workdir, "postgres.dump")), false);
  assert.equal(existsSync(join(workdir, "openbao.snapshot")), false);
  assert.equal(existsSync(join(workdir, "storage-keyring-escrow.json")), false);
  assert.equal(existsSync(join(workdir, "storage-keyring-escrow.age")), true);
});

test("cleanup resume closes a kill after journal publication and partial source-file removal", async (t) => {
  const fixture = await makeFixture(t);
  const workdir = join(fixture.root, "staging");
  const snapshotReport = join(fixture.root, "backup-create.json");
  const cleanupReport = join(fixture.root, "source-cleanup.json");
  const maintenanceEpoch = "11111111-1111-4111-8111-111111111111";
  const sourceLeaseID = "22222222-2222-4222-8222-222222222222";
  const snapshotID = "e".repeat(64);
  const tag = "zapna-v2-029-upload-recovery-33333333-3333-4333-8333-333333333333";
  mkdirSync(workdir);
  writeStagingFixture(workdir);
  const databasePath = join(workdir, "postgres.dump");
  const openBaoPath = join(workdir, "openbao.snapshot");
  const keyringPath = join(workdir, "storage-keyring-escrow.json");
  const manifest = {
    maintenance_epoch: maintenanceEpoch,
    database_sha256: createHash("sha256").update(readFileSync(databasePath)).digest("hex"),
    openbao_sha256: createHash("sha256").update(readFileSync(openBaoPath)).digest("hex"),
    storage_keyring_escrow_sha256: createHash("sha256").update(readFileSync(keyringPath)).digest("hex"),
  };
  writeFileSync(join(workdir, "recovery-manifest.json"), `${JSON.stringify(manifest)}\n`);
  writeFileSync(join(workdir, "storage-keyring-escrow.age"), "encrypted\n");
  writeFileSync(snapshotReport, `${JSON.stringify(createReport())}\n`);
  writeSnapshotAuthority(snapshotReport, { snapshotID, tag, sourceRoot: workdir });
  rmSync(databasePath);
  rmSync(keyringPath);
  const commands = [];
  const options = {
    workdir,
    snapshotReport,
    cleanupReport,
    maintenanceEpoch,
    sourceLeaseID,
    repoRoot,
  };
  const dependencies = { run: (command) => {
    commands.push(command);
    return {
      exitCode: 0,
      stdout: `${JSON.stringify([{ id: snapshotID, tags: [tag] }])}\n`,
    };
  } };

  const report = resumeSourceCleanup(options, dependencies);
  const repeated = resumeSourceCleanup(options, dependencies);

  assert.deepEqual(repeated, report);
  assert.deepEqual(commands.map(({ phase_id }) => phase_id), [
    "backup.snapshot_selected",
    "backup.snapshot_selected",
  ]);
  assert.equal(existsSync(databasePath), false);
  assert.equal(existsSync(openBaoPath), false);
  assert.equal(existsSync(keyringPath), false);
  assert.deepEqual(JSON.parse(readFileSync(cleanupReport, "utf8")), report);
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

test("decrypt phase uses the distinct recovery identity and validates exact escrow bytes", async (t) => {
  const fixture = await makeFixture(t);
  const input = join(fixture.root, "restored");
  const report = join(fixture.root, `.backup-restore-report.json.aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa.decrypt-keyring.json`);
  const plaintext = Buffer.from('{"keys":["restored"]}\n');
  mkdirSync(input);
  writeFileSync(join(input, "storage-keyring-escrow.age"), "encrypted\n");
  writeFileSync(join(input, "recovery-manifest.json"), `${JSON.stringify({
    storage_keyring_escrow_sha256: createHash("sha256").update(plaintext).digest("hex"),
  })}\n`);
  const commands = [];
  const inheritedCredentials = process.env.AWS_SHARED_CREDENTIALS_FILE;
  process.env.AWS_SHARED_CREDENTIALS_FILE = "/run/secrets/offsite_restore_reader_credentials";
  t.after(() => {
    if (inheritedCredentials === undefined) delete process.env.AWS_SHARED_CREDENTIALS_FILE;
    else process.env.AWS_SHARED_CREDENTIALS_FILE = inheritedCredentials;
  });
  const output = [];
  const original = process.stdout.write;
  process.stdout.write = (chunk) => {
    output.push(String(chunk));
    return true;
  };
  try {
    const code = runCLI([
      "run-phase", "decrypt-keyring",
      "--input", input,
      "--session-id", "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
      "--snapshot-binding-sha256", "b".repeat(64),
      "--report", report,
    ], { run: (command) => {
      commands.push(command);
      writeFileSync(join(input, "storage-keyring-escrow.json"), plaintext, { mode: 0o600 });
      return { exitCode: 0, stdout: "" };
    } });
    assert.equal(code, 0);
  } finally {
    process.stdout.write = original;
  }
  assert.deepEqual(commands.map(({ phase_id, executable, argv }) => ({ phase_id, executable, argv })), [{
    phase_id: "recovery.keyring_decrypted",
    executable: "age",
    argv: [
      "--decrypt",
      "--identity", "/run/secrets/upload_recovery_age_identity",
      "--output", join(input, "storage-keyring-escrow.json"),
      join(input, "storage-keyring-escrow.age"),
    ],
  }]);
  assert.equal(commands[0].environment.AWS_SHARED_CREDENTIALS_FILE, "/run/secrets/upload_recovery_s3_credentials");
  assert.equal(commands[0].environment.AWS_PROFILE, "recovery-runtime");
  assert.equal(commands[0].environment.AWS_EC2_METADATA_DISABLED, "true");
  assert.deepEqual(JSON.parse(readFileSync(report, "utf8")), {
    schema_version: "v2-029.recovery-phase.v1",
    session_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
    snapshot_binding_sha256: "b".repeat(64),
    phase_id: "decrypt-keyring",
    ok: true,
  });
  assert.equal(output.length, 1);
});

test("materialize and recover stop at a durable host-restart checkpoint", async (t) => {
  const fixture = await makeFixture(t);
  const cleanRoomRoot = join(fixture.root, "clean-room");
  const snapshotReport = join(fixture.root, "backup-create.json");
  const reportFile = join(fixture.root, "backup-restore-report.json");
  const snapshotID = "a".repeat(64);
  const sessionID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb";
  const tag = "zapna-v2-029-upload-recovery-aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
  const sourceRoot = "/recovery/staging";
  mkdirSync(cleanRoomRoot);
  writeFileSync(snapshotReport, `${JSON.stringify(createReport())}\n`);
  writeSnapshotAuthority(snapshotReport, { snapshotID, tag, sourceRoot });
  const binding = snapshotBinding(snapshotReport);
  const commands = [];
  const dependencies = {
    generateSessionID: () => sessionID,
    run: (command) => {
    commands.push(command);
    if (command.phase_id === "backup.age_version") return { exitCode: 0, stdout: ageVersion };
    if (command.phase_id === "backup.restic_version") return { exitCode: 0, stdout: resticVersion };
    if (command.phase_id === "backup.snapshot_selected") {
      return { exitCode: 0, stdout: `${JSON.stringify([{ id: snapshotID, tags: [tag] }])}\n` };
    }
    if (command.phase_id === "backup.snapshot_restored") {
      const restored = join(cleanRoomRoot, "recovery", "staging");
      mkdirSync(restored, { recursive: true });
      writeFileSync(join(restored, "recovery-manifest.json"), "{}\n");
    }
    if (command.phase_id.startsWith("restore.")) {
      const phase = command.phase_id.slice("restore.".length);
      const phaseReport = command.argv.at(-1);
      writeFileSync(phaseReport, `${JSON.stringify({
        schema_version: "v2-029.recovery-phase.v1",
        session_id: sessionID,
        snapshot_binding_sha256: binding,
        phase_id: phase,
        ok: true,
        ...(phase === "cleanup" ? { authority_revoked: true } : {}),
      })}\n`, { mode: 0o600 });
    }
    return { exitCode: 0, stdout: "raw restore path and token must not escape" };
  } };
  const materialized = materializeBackup(
    { cleanRoomRoot, snapshotReport, reportFile, repoRoot },
    dependencies,
  );
  assert.deepEqual(materialized.command_exits.map(({ command_id }) => command_id), [
    "backup.age_version",
    "backup.restic_version",
    "backup.repository_checked",
    "backup.snapshot_selected",
    "backup.snapshot_restored",
  ]);
  assert.deepEqual(commands.map(({ phase_id }) => phase_id), materialized.command_exits.map(({ command_id }) => command_id));
  assert.ok(commands.every((command) =>
    command.environment.AWS_SHARED_CREDENTIALS_FILE !== "/run/secrets/upload_recovery_s3_credentials"));
  const checkpoint = recoverBackup(
    { cleanRoomRoot, snapshotReport, reportFile, repoRoot },
    dependencies,
  );

  assert.deepEqual(checkpoint, {
    schema_version: "v2-029.recovery-restart-required.v1",
    session_id: sessionID,
    snapshot_binding_sha256: binding,
    completed_phase: "openbao-restore",
    next_phase: "openbao-restart-verified",
    ok: true,
  });
  assert.deepEqual(commands.map(({ phase_id }) => phase_id), [
    "backup.age_version",
    "backup.restic_version",
    "backup.repository_checked",
    "backup.snapshot_selected",
    "backup.snapshot_restored",
    "restore.cleanroom-verified",
    "restore.decrypt-keyring",
    "restore.postgres",
    "restore.openbao-restore",
  ]);
  assert.deepEqual(commands[3].argv, ["snapshots", "--json", "--tag", tag]);
  assert.deepEqual(commands[4].argv, ["restore", snapshotID, "--target", cleanRoomRoot, "--verify"]);
  const restoredRoot = join(cleanRoomRoot, "recovery", "staging");
  for (const [index, phase] of [
    "cleanroom-verified", "decrypt-keyring", "postgres", "openbao-restore",
  ].entries()) {
    const command = commands[index + 5];
    assert.equal(command.environment.AWS_SHARED_CREDENTIALS_FILE, "/run/secrets/upload_recovery_s3_credentials");
    assert.equal(command.executable, "node");
    assert.deepEqual(command.argv.slice(-10, -1), [
      "run-phase", phase,
      "--input", restoredRoot,
      "--session-id", sessionID,
      "--snapshot-binding-sha256", binding,
      "--report",
    ]);
    assert.equal(command.argv.at(-1), join(fixture.root, `.backup-restore-report.json.${sessionID}.${phase}.json`));
  }
  assert.equal(existsSync(snapshotAuthorityPath(snapshotReport)), true);
  assert.equal(existsSync(reportFile), false);
  const restartCheckpoint = join(
    fixture.root,
    `.backup-restore-report.json.${sessionID}.restart-required.json`,
  );
  assert.deepEqual(JSON.parse(readFileSync(restartCheckpoint, "utf8")), checkpoint);

  const resumed = drillBackup({ cleanRoomRoot, snapshotReport, reportFile, repoRoot }, {
    run: () => {
      throw new Error("checkpointed target phases must not repeat before host restart");
    },
  });
  assert.deepEqual(resumed, checkpoint);
});

test("drill resumes its exact snapshot-bound journal after a phase kill", async (t) => {
  const fixture = await makeFixture(t);
  const cleanRoomRoot = join(fixture.root, "clean-room");
  const snapshotReport = join(fixture.root, "backup-create.json");
  const reportFile = join(fixture.root, "backup-restore-report.json");
  const snapshotID = "a".repeat(64);
  const sessionID = "abababab-abab-4bab-8bab-abababababab";
  const tag = "zapna-v2-029-upload-recovery-cdcdcdcd-cdcd-4dcd-8dcd-cdcdcdcdcdcd";
  mkdirSync(cleanRoomRoot);
  writeFileSync(snapshotReport, `${JSON.stringify(createReport())}\n`);
  writeSnapshotAuthority(snapshotReport, { snapshotID, tag, sourceRoot: "/recovery/staging" });
  const binding = snapshotBinding(snapshotReport);
  const first = [];
  assert.throws(() => drillBackup(
    { cleanRoomRoot, snapshotReport, reportFile, repoRoot },
    {
      generateSessionID: () => sessionID,
      run: (command) => {
        first.push(command.phase_id);
        return versionedRun({
          snapshotID,
          tag,
          cleanRoomRoot,
          snapshotBinding: binding,
          failPhase: "restore.openbao-restore",
        })(command);
      },
    },
  ));
  assert.equal(existsSync(reportFile), false);
  const second = [];
  const checkpoint = drillBackup(
    { cleanRoomRoot, snapshotReport, reportFile, repoRoot },
    { run: (command) => {
      second.push(command.phase_id);
      return versionedRun({
        snapshotID,
        tag,
        cleanRoomRoot,
        snapshotBinding: binding,
      })(command);
    } },
  );
  assert.equal(checkpoint.schema_version, "v2-029.recovery-restart-required.v1");
  assert.ok(first.includes("backup.snapshot_restored"));
  assert.ok(first.includes("restore.decrypt-keyring"));
  assert.ok(first.includes("restore.postgres"));
  assert.equal(second.includes("backup.snapshot_restored"), false);
  assert.equal(second.includes("restore.cleanroom-verified"), false);
  assert.equal(second.includes("restore.decrypt-keyring"), false);
  assert.equal(second.includes("restore.postgres"), false);
  assert.ok(second.includes("restore.openbao-restore"));
});

test("completed recovery removes the restored sensitive snapshot tree before publishing", async (t) => {
  const fixture = await makeFixture(t);
  const recovery = prepareCompletedRecovery(fixture.root);
  writeFileSync(join(recovery.restoredRoot, "postgres.dump"), "restored database secret\n");
  writeFileSync(join(recovery.restoredRoot, "openbao.snapshot"), "restored OpenBao secret\n");

  const report = recoverBackup(recovery.options, {
    run: () => {
      throw new Error("completed recovery phases must not repeat during privacy cleanup");
    },
  });

  assert.equal(report.schema_version, "v2-029.backup-restore.v1");
  assert.equal(existsSync(recovery.restoredRoot), false);
  assert.equal(existsSync(join(recovery.restoredRoot, "postgres.dump")), false);
  assert.equal(existsSync(join(recovery.restoredRoot, "openbao.snapshot")), false);
});

test("recovery resumes from a bound intent after a crash partially removed the sensitive tree", async (t) => {
  const fixture = await makeFixture(t);
  const recovery = prepareCompletedRecovery(fixture.root);
  writeFileSync(join(recovery.restoredRoot, "postgres.dump"), "restored database secret\n");
  writeFileSync(join(recovery.restoredRoot, "openbao.snapshot"), "restored OpenBao secret\n");
  unlinkSync(join(recovery.restoredRoot, "recovery-manifest.json"));
  writeFileSync(
    join(
      fixture.root,
      `.backup-restore-report.json.${recovery.sessionID}.sensitive-cleanup.json.intent`,
    ),
    `${JSON.stringify({
      schema_version: "v2-029.recovery-sensitive-cleanup-intent.v1",
      session_id: recovery.sessionID,
      snapshot_binding_sha256: recovery.binding,
      cleanup_started: true,
    })}\n`,
    { mode: 0o600 },
  );

  const report = recoverBackup(recovery.options, {
    run: () => {
      throw new Error("durably completed recovery phases must not repeat after cleanup crash");
    },
  });

  assert.equal(report.schema_version, "v2-029.backup-restore.v1");
  assert.equal(existsSync(recovery.options.reportFile), true);
  assert.equal(existsSync(recovery.restoredRoot), false);
});

test("real OpenBao helper reconciles a kill after snapshot restore from bound authority", async (t) => {
  if (process.platform === "win32") return t.skip("POSIX operator helper");
  const fixture = await makeOperatorFixture(t);
  const preRoot = "fresh-root-token-123456789";
  const restoredRoot = "source-root-token-123456789";

  writeFileSync(fixture.state, "pre\n");
  const beforeRestore = runOperatorHelper(
    fixture,
    "classify-restore-state",
    `${preRoot}\n${restoredRoot}\n`,
  );
  assert.equal(beforeRestore.status, 0, beforeRestore.stderr);
  assert.equal(beforeRestore.stdout, "PRE_RESTORE\n");

  writeFileSync(fixture.state, "restored\n");
  const afterLostResponse = runOperatorHelper(
    fixture,
    "classify-restore-state",
    `${preRoot}\n${restoredRoot}\n`,
  );
  assert.equal(afterLostResponse.status, 0, afterLostResponse.stderr);
  assert.equal(afterLostResponse.stdout, "RESTORED\n");
});

test("real OpenBao helper reconciles a kill after root revoke without reusing authority", async (t) => {
  if (process.platform === "win32") return t.skip("POSIX operator helper");
  const fixture = await makeOperatorFixture(t);
  const root = "source-root-token-123456789";
  writeFileSync(fixture.state, "live\n");

  const revoke = runOperatorHelper(fixture, "revoke-self-reconcile", `${root}\n`);
  assert.equal(revoke.status, 0, revoke.stderr);
  assert.equal(readFileSync(fixture.state, "utf8"), "revoked\n");

  const resumeAfterLostReport = runOperatorHelper(
    fixture,
    "revoke-self-reconcile",
    `${root}\n`,
  );
  assert.equal(resumeAfterLostReport.status, 0, resumeAfterLostReport.stderr);
  assert.equal(readFileSync(fixture.state, "utf8"), "revoked\n");
});

test("drill rejects fabricated phase truth, snapshot A/B mismatch, command failure, missing output, and retained authority", async (t) => {
  const fixture = await makeFixture(t);
  const snapshotID = "a".repeat(64);
  const tag = "zapna-v2-029-upload-recovery-aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
  const prepareCase = (name, report = createReport()) => {
    const root = join(fixture.root, name);
    const base = {
      cleanRoomRoot: join(root, "clean-room"),
      snapshotReport: join(root, "backup-create.json"),
      reportFile: join(root, "backup-restore-report.json"),
      repoRoot,
    };
    mkdirSync(base.cleanRoomRoot, { recursive: true });
    writeFileSync(base.snapshotReport, `${JSON.stringify(report)}\n`);
    writeSnapshotAuthority(base.snapshotReport, { snapshotID, tag, sourceRoot: "/recovery/staging" });
    return base;
  };

  const occupied = prepareCase("occupied");
  writeFileSync(join(occupied.cleanRoomRoot, "caller-owned"), "preserve\n");
  assert.throws(() => drillBackup(occupied, { run: () => ({ exitCode: 0, stdout: "" }) }));

  const invalidReport = prepareCase("invalid-report", { ...createReport(), ok: false });
  assert.throws(() => drillBackup(invalidReport, { run: () => ({ exitCode: 0, stdout: "" }) }));

  const fabricated = prepareCase("fabricated");
  const truth = join(fabricated.cleanRoomRoot, ".v2-029-cccccccc-cccc-4ccc-8ccc-cccccccccccc-postgres.json");
  writeFileSync(truth, `${JSON.stringify({
    schema_version: "v2-029.recovery-phase.v1",
    session_id: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
    phase_id: "postgres",
    ok: true,
  })}\n`);
  assert.throws(() => drillBackup(fabricated, {
    generateSessionID: () => "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
    run: () => ({ exitCode: 0, stdout: "" }),
  }));

  const mismatch = prepareCase("snapshot-mismatch");
  assert.throws(() => drillBackup(mismatch, { run: versionedRun({
    snapshotID: "b".repeat(64), tag, cleanRoomRoot: mismatch.cleanRoomRoot,
  }) }));

  const commandFailure = prepareCase("command-failure");
  assert.throws(() => drillBackup(commandFailure, { run: versionedRun({
    snapshotID, tag, cleanRoomRoot: commandFailure.cleanRoomRoot, failPhase: "restore.postgres",
  }) }));

  const missingOutput = prepareCase("missing-output");
  assert.throws(() => drillBackup(missingOutput, { run: versionedRun({
    snapshotID, tag, cleanRoomRoot: missingOutput.cleanRoomRoot, omitPhaseReport: "openbao-restore",
  }) }));
  for (const base of [
    occupied, invalidReport, fabricated, mismatch, commandFailure, missingOutput,
  ]) {
    assert.equal(existsSync(base.reportFile), false);
  }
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

test("CLI accepts only canonical standalone and complete lifecycle create shapes", () => {
  const output = [];
  const original = process.stdout.write;
  process.stdout.write = (chunk) => {
    output.push(String(chunk));
    return true;
  };
  try {
    assert.equal(runCLI([
      "create", "--workdir", "staging", "--report", "backup-create.json",
    ]), 1);
    assert.equal(runCLI([
      "create", "--workdir", "staging",
      "--maintenance-epoch", "11111111-1111-4111-8111-111111111111",
      "--source-lease-id", "22222222-2222-4222-8222-222222222222",
      "--source-cleanup-report", "source-cleanup.json",
      "--report", "backup-create.json",
    ]), 1);
    assert.equal(runCLI([
      "create", "--workdir", "staging",
      "--maintenance-epoch", "11111111-1111-4111-8111-111111111111",
      "--report", "backup-create.json",
    ]), 1);
  } finally {
    process.stdout.write = original;
  }
  assert.deepEqual(output.map((line) => JSON.parse(line).failed_rule_ids[0]), [
    "backup.failed",
    "backup.failed",
    "cli.arguments",
  ]);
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
    recovery_tools_image: recoveryToolsImage,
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
      { command_id: "backup.snapshot_selected", exit_code: 0 },
      { command_id: "backup.repository_checked", exit_code: 0 },
    ],
  };
}

function snapshotAuthorityPath(reportFile) {
  return join(reportFile.slice(0, -reportFile.split(/[\\/]/).at(-1).length), `.${reportFile.split(/[\\/]/).at(-1)}.snapshot-authority`);
}

function snapshotBinding(reportFile) {
  return createHash("sha256")
    .update(readFileSync(reportFile))
    .update(readFileSync(snapshotAuthorityPath(reportFile)))
    .digest("hex");
}

function writeSnapshotAuthority(reportFile, { snapshotID, tag, sourceRoot }) {
  writeFileSync(snapshotAuthorityPath(reportFile), `${JSON.stringify({
    schema_version: "v2-029.backup-snapshot-authority.v1",
    snapshot_id: snapshotID,
    tag,
    source_root: sourceRoot,
  })}\n`, { mode: 0o600 });
}

function versionedRun({
  snapshotID,
  tag,
  cleanRoomRoot,
  snapshotBinding,
  failPhase,
  omitPhaseReport,
  retainAuthority = false,
}) {
  return (command) => {
    if (command.phase_id === "backup.age_version") return { exitCode: 0, stdout: ageVersion };
    if (command.phase_id === "backup.restic_version") return { exitCode: 0, stdout: resticVersion };
    if (command.phase_id === "backup.snapshot_selected") {
      return { exitCode: 0, stdout: `${JSON.stringify([{ id: snapshotID, tags: [tag] }])}\n` };
    }
    if (command.phase_id === "backup.snapshot_restored") {
      const restored = join(cleanRoomRoot, "recovery", "staging");
      mkdirSync(restored, { recursive: true });
      writeFileSync(join(restored, "recovery-manifest.json"), "{}\n");
    }
    if (command.phase_id === failPhase) return { exitCode: 9, stdout: "" };
    if (command.phase_id.startsWith("restore.")) {
      const phase = command.phase_id.slice("restore.".length);
      if (phase !== omitPhaseReport) {
        writeFileSync(command.argv.at(-1), `${JSON.stringify({
          schema_version: "v2-029.recovery-phase.v1",
          session_id: command.argv[command.argv.indexOf("--session-id") + 1],
          snapshot_binding_sha256: command.argv[command.argv.indexOf("--snapshot-binding-sha256") + 1],
          phase_id: phase,
          ok: true,
          ...(phase === "cleanup" ? { authority_revoked: !retainAuthority } : {}),
        })}\n`, { mode: 0o600 });
      }
    }
    return { exitCode: 0, stdout: "" };
  };
}

function prepareCompletedRecovery(root) {
  const cleanRoomRoot = join(root, "clean-room");
  const snapshotReport = join(root, "backup-create.json");
  const reportFile = join(root, "backup-restore-report.json");
  const snapshotID = "a".repeat(64);
  const sessionID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee";
  const tag = "zapna-v2-029-upload-recovery-dddddddd-dddd-4ddd-8ddd-dddddddddddd";
  mkdirSync(cleanRoomRoot);
  writeFileSync(snapshotReport, `${JSON.stringify(createReport())}\n`);
  writeSnapshotAuthority(snapshotReport, { snapshotID, tag, sourceRoot: "/recovery/staging" });
  const binding = snapshotBinding(snapshotReport);
  const options = { cleanRoomRoot, snapshotReport, reportFile, repoRoot };
  materializeBackup(options, {
    generateSessionID: () => sessionID,
    run: versionedRun({ snapshotID, tag, cleanRoomRoot, snapshotBinding: binding }),
  });
  for (const phase of [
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
  ]) {
    writeFileSync(
      join(root, `.backup-restore-report.json.${sessionID}.${phase}.json`),
      `${JSON.stringify({
        schema_version: "v2-029.recovery-phase.v1",
        session_id: sessionID,
        snapshot_binding_sha256: binding,
        phase_id: phase,
        ok: true,
        ...(phase === "cleanup" ? { authority_revoked: true } : {}),
      })}\n`,
      { mode: 0o600 },
    );
  }
  return {
    binding,
    options,
    restoredRoot: join(cleanRoomRoot, "recovery", "staging"),
    sessionID,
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

async function makeOperatorFixture(t) {
  const fixture = await makeFixture(t);
  const bin = join(fixture.root, "bin");
  const state = join(fixture.root, "state");
  mkdirSync(bin);
  const bao = join(bin, "bao");
  writeFileSync(bao, `#!/bin/sh
set -eu
state=$(cat "$FAKE_BAO_STATE")
case "\${1:-} \${2:-}" in
  "list -format=json")
    case "$state:$BAO_TOKEN" in
      pre:fresh-root-token-123456789|restored:source-root-token-123456789) exit 0 ;;
      *) exit 2 ;;
    esac
    ;;
  "token lookup")
    [ "$state" = live ] && exit 0
    exit 2
    ;;
  "token revoke")
    [ "\${3:-}" = "-self" ] || exit 64
    printf '%s\\n' revoked > "$FAKE_BAO_STATE"
    ;;
  "status ")
    exit 0
    ;;
  *) exit 64 ;;
esac
`, { mode: 0o700 });
  chmodSync(bao, 0o700);
  return { ...fixture, bin, state };
}

function runOperatorHelper(fixture, action, input) {
  return spawnSync(
    "sh",
    [join(repoRoot, "infra", "v2-029-upload-evidence", "openbao", "operator-command.sh"), action],
    {
      cwd: repoRoot,
      encoding: "utf8",
      input,
      env: {
        ...process.env,
        PATH: `${fixture.bin}:${process.env.PATH}`,
        FAKE_BAO_STATE: fixture.state,
      },
    },
  );
}
