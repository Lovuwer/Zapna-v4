import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  chmodSync,
  existsSync,
  mkdtempSync,
  mkdirSync,
  readFileSync,
  rmSync,
  symlinkSync,
  utimesSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

import {
  providerCapabilityCommandIDs,
  providerCapabilityRuleIDs,
  rollbackDrillRuleIDs,
  verifyReleaseArtifactRoot,
  v2029LiveSmokeScenarioAuthority,
} from "./upload-rc-artifacts.ts";
import {
  abortNewReleaseProducerSession,
  createReleaseProducerSession,
  generateReleaseProducerSigningKeyPair,
  loadReleaseTeardownAuthority,
  recordReleaseProducerArtifact,
  releaseProducerSessionExists,
  removeReleaseProducerSession,
  verifyReleaseProducerJournal,
} from "./upload-release-producer-session.ts";
import {
  buildProductionRecoveryBackupCommands,
  executeProductionRecoveryBackupCommands,
  publishReleaseCleanupTransaction,
  publishReleaseUpTransaction,
  uploadRCRecoveryBackupEnvironmentVariables,
  verifyCoreRuntimeObservation,
  verifyPublishedReleaseCleanupForResume,
} from "./upload-rc-stack.ts";
import { recordValidatedRecoveryReport } from "./upload-recovery-openbao-restart.ts";
import { seaweedPatchEvidence, verifySeaweedPatchProvenance } from "./upload-rc-seaweed-patch.ts";
import { uploadRCDeploymentSecretEnvironment } from "./upload-rc-contract.ts";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const cliPath = join(repoRoot, "scripts/v2-029/upload-rc-stack.ts");
const activeComposePath = join(repoRoot, "infra/v2-029-upload-evidence/compose.yaml");
const implementationSHA = "a".repeat(40);
const window = "v2-029-rc-001";
const producerSigningKeyPair = generateReleaseProducerSigningKeyPair();
const stackRunProof = {
  schema_version: "v2-029.stack-run-proof.v2",
  stack_run_id: `run-${"1".repeat(32)}`,
  compose_sha256: "2".repeat(64),
  project_name: "v2_029_release",
  container_name: "v2_029_release-seaweed-1",
  producer_signing_public_key_base64: producerSigningKeyPair.publicKeyBase64,
  seaweed_runtime_proof: {
    container_id: "3".repeat(64),
    built_image_id: `sha256:${"4".repeat(64)}`,
    running_image_id: `sha256:${"5".repeat(64)}`,
    weed_binary_sha256: "6".repeat(64),
  },
  core_runtime_proof: {
    container_id: "7".repeat(64),
    running_image_id: `sha256:${"8".repeat(64)}`,
    rollback_binary_sha256: "9".repeat(64),
    environment: "staging",
  },
};
const stackRunProofSHA256 = createHash("sha256").update(JSON.stringify(stackRunProof)).digest("hex");
const smokeModes = [
  "upload-provider-contract",
  "upload-scanner-outage",
  "upload-rollback",
  "upload-kms-outage",
  "upload-backup-restore",
  "upload-host-recovery",
];
const artifactNames = [
  "backup-create.json",
  "backup-restore-report.json",
  "backup-target-report.json",
  "provider-capabilities.json",
  "rc-stack-cleanup.json",
  "rc-stack-report.json",
  "rollback-drill-report.json",
  ...smokeModes.map((mode) => `smoke-${mode}.json`),
  "variant-origin-report.json",
].sort();

test("core runtime proof rejects producer image, binary, container, and environment drift", () => {
  const expected = stackRunProof.core_runtime_proof;
  assert.equal(verifyCoreRuntimeObservation(expected, { ...expected }), true);
  for (const observed of [
    { ...expected, container_id: "a".repeat(64) },
    { ...expected, running_image_id: `sha256:${"b".repeat(64)}` },
    { ...expected, rollback_binary_sha256: "c".repeat(64) },
    { ...expected, environment: "local" },
  ]) {
    assert.throws(() => verifyCoreRuntimeObservation(expected, observed), /core runtime proof drifted/);
  }
});

test("release artifact CLI binds a manifest last and verifies the immutable exact inventory", () => {
  const fixture = releaseFixture();
  try {
    const bind = runCLI([
      "bind-artifact-root", "--root", fixture.artifactRoot,
      "--deployment-secrets-root", fixture.secretsRoot,
      "--verified-implementation-sha", implementationSHA,
      "--window", window,
      "--report-file", fixture.manifestPath,
    ]);
    assert.equal(bind.status, 0, bind.stderr || bind.stdout);

    const manifest = JSON.parse(readFileSync(fixture.manifestPath, "utf8"));
    assert.deepEqual(Object.keys(manifest).sort(), [
      "artifact_root_external",
      "artifact_sha256",
      "deployment_secrets_root_external",
      "roots_disjoint",
      "schema_version",
      "stack_run_proof_sha256",
      "verified_implementation_sha",
      "window",
    ]);
    assert.equal(manifest.schema_version, "v2-029.candidate-manifest.v1");
    assert.equal(manifest.verified_implementation_sha, implementationSHA);
    assert.equal(manifest.window, window);
    assert.equal(manifest.stack_run_proof_sha256, stackRunProofSHA256);
    assert.equal(manifest.artifact_root_external, true);
    assert.equal(manifest.deployment_secrets_root_external, true);
    assert.equal(manifest.roots_disjoint, true);
    assert.deepEqual(Object.keys(manifest.artifact_sha256), artifactNames);
    for (const name of artifactNames) {
      const expected = createHash("sha256").update(readFileSync(join(fixture.artifactRoot, name))).digest("hex");
      assert.equal(manifest.artifact_sha256[name], expected);
    }
    assert.doesNotMatch(JSON.stringify(manifest), new RegExp(escapeRegex(fixture.artifactRoot)));
    assert.doesNotMatch(JSON.stringify(manifest), new RegExp(escapeRegex(fixture.secretsRoot)));

    const verify = runCLI([
      "verify-artifact-root", "--root", fixture.artifactRoot,
      "--deployment-secrets-root", fixture.secretsRoot,
      "--expected-verified-implementation-sha", implementationSHA,
      "--reject-secret-material", "--report", "json",
    ]);
    assert.equal(verify.status, 0, `${verify.stdout}\n${verify.stderr}`);
    assert.equal(JSON.parse(verify.stdout).ok, true);

    assert.notEqual(runCLI([
      "bind-artifact-root", "--root", fixture.artifactRoot,
      "--deployment-secrets-root", fixture.secretsRoot,
      "--verified-implementation-sha", implementationSHA,
      "--window", window,
      "--report-file", fixture.manifestPath,
    ]).status, 0, "candidate manifest must refuse overwrite");
  } finally {
    fixture.cleanup();
  }
});

test("release artifact binding rejects missing, extra, cross-window, secret-bearing, symlink, and overlapping roots", () => {
  for (const mutate of [
    ({ artifactRoot }) => rmSync(join(artifactRoot, "backup-create.json")),
    ({ artifactRoot }) => writeJSON(join(artifactRoot, "extra.json"), { schema_version: "unexpected.v1", ok: true }),
    ({ artifactRoot }) => {
      const name = `smoke-${smokeModes[0]}.json`;
      const report = JSON.parse(readFileSync(join(artifactRoot, name), "utf8"));
      writeJSON(join(artifactRoot, name), { ...report, window: "v2-029-rc-000" });
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "provider-capabilities.json");
      const report = JSON.parse(readFileSync(path, "utf8"));
      report.command_exits = report.command_exits.filter(({ command_id }) =>
        command_id !== "provider.fresh_produce_end_to_end_pass_verified");
      writeJSON(path, report);
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "rollback-drill-report.json");
      const report = JSON.parse(readFileSync(path, "utf8"));
      report.checks = report.checks.filter(({ rule_id }) =>
        rule_id !== "rollback.fresh_processing_blocked");
      writeJSON(path, report);
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "smoke-upload-provider-contract.json");
      const report = JSON.parse(readFileSync(path, "utf8"));
      report.source_fixture.scenarios[report.source_fixture.scenarios.length - 1].scenario = "unknown";
      writeJSON(path, report);
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "smoke-upload-rollback.json");
      const report = JSON.parse(readFileSync(path, "utf8"));
      report.source_fixture.scenarios[report.source_fixture.scenarios.length - 1] = {
        ...report.source_fixture.scenarios[0],
      };
      writeJSON(path, report);
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "backup-target-report.json");
      writeJSON(path, { schema_version: "v2-029.backup-target.v1", ok: true, secret: "hvs.sensitive-material", checks: [] });
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "backup-create.json");
      rmSync(path);
      symlinkSync(join(artifactRoot, "backup-target-report.json"), path);
    },
  ]) {
    const fixture = releaseFixture();
    try {
      mutate(fixture);
      const result = bindFixture(fixture);
      assert.notEqual(result.status, 0, result.stdout);
      assert.throws(() => readFileSync(fixture.manifestPath), /ENOENT/, "manifest must be written only after all checks pass");
    } finally {
      fixture.cleanup();
    }
  }

  const fixture = releaseFixture();
  try {
    const result = runCLI([
      "bind-artifact-root", "--root", fixture.artifactRoot,
      "--deployment-secrets-root", fixture.artifactRoot,
      "--verified-implementation-sha", implementationSHA,
      "--window", window,
      "--report-file", fixture.manifestPath,
    ]);
    assert.notEqual(result.status, 0);
    assert.notEqual(runCLI([
      "bind-artifact-root", "--root", repoRoot,
      "--deployment-secrets-root", fixture.secretsRoot,
      "--verified-implementation-sha", implementationSHA,
      "--window", window,
      "--report-file", fixture.manifestPath,
    ]).status, 0);
    assert.notEqual(runCLI([
      "bind-artifact-root", "--root", fixture.artifactRoot,
      "--deployment-secrets-root", fixture.secretsRoot,
      "--verified-implementation-sha", implementationSHA,
      "--window", window,
      "--report-file", fixture.manifestPath,
      "--extra",
    ]).status, 0);
  } finally {
    fixture.cleanup();
  }
});

test("release artifact verification rejects stale implementation authority and post-bind mutation", () => {
  const fixture = releaseFixture();
  try {
    assert.equal(bindFixture(fixture).status, 0);
    const stale = verifyFixture(fixture, "b".repeat(40));
    assert.notEqual(stale.status, 0);
    assert.ok(JSON.parse(stale.stdout).failed_rule_ids.includes("artifact.verified_implementation_sha"));

    const mutablePath = join(fixture.artifactRoot, "backup-target-report.json");
    writeFileSync(mutablePath, `${readFileSync(mutablePath, "utf8")} `);
    const mutable = verifyFixture(fixture, implementationSHA);
    assert.notEqual(mutable.status, 0);
    assert.ok(JSON.parse(mutable.stdout).failed_rule_ids.includes("artifact.hashes_immutable"));
  } finally {
    fixture.cleanup();
  }
});

test("release binding rejects a secret hidden behind a recursive duplicate JSON key", () => {
  const fixture = releaseFixture();
  try {
    const path = join(fixture.artifactRoot, `smoke-${smokeModes[0]}.json`);
    const source = readFileSync(path, "utf8").replace(
      '"message":"passed"',
      '"message":"password=hidden-duplicate","message":"passed"',
    );
    writeFileSync(path, source, { mode: 0o600 });
    const cleanupPath = join(fixture.artifactRoot, "rc-stack-cleanup.json");
    const cleanup = JSON.parse(readFileSync(cleanupPath, "utf8"));
    cleanup.observed_artifact_sha256[`smoke-${smokeModes[0]}.json`] =
      createHash("sha256").update(readFileSync(path)).digest("hex");
    writeJSON(cleanupPath, cleanup);

    assert.notEqual(bindFixture(fixture).status, 0);
    assert.throws(() => readFileSync(fixture.manifestPath), /ENOENT/);
  } finally {
    fixture.cleanup();
  }
});

test("release binding verifies signed producer entries after private-key removal", { skip: process.platform === "win32" }, () => {
  for (const mutate of [
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "rc-stack-cleanup.json");
      const cleanup = JSON.parse(readFileSync(path, "utf8"));
      cleanup.producer_journal_sha256 = "8".repeat(64);
      writeJSON(path, cleanup);
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "rc-stack-cleanup.json");
      const cleanup = JSON.parse(readFileSync(path, "utf8"));
      cleanup.producer_entries["backup-create"].signature_base64 = Buffer.alloc(64).toString("base64");
      cleanup.producer_journal_sha256 = producerEntriesDigest(cleanup.producer_entries);
      writeJSON(path, cleanup);
    },
    ({ artifactRoot }) => {
      const backupPath = join(artifactRoot, "backup-create.json");
      writeFileSync(backupPath, ` ${readFileSync(backupPath, "utf8")}`, { mode: 0o600 });
      const cleanupPath = join(artifactRoot, "rc-stack-cleanup.json");
      const cleanup = JSON.parse(readFileSync(cleanupPath, "utf8"));
      cleanup.observed_artifact_sha256["backup-create.json"] =
        createHash("sha256").update(readFileSync(backupPath)).digest("hex");
      writeJSON(cleanupPath, cleanup);
    },
  ]) {
    const fixture = releaseFixture();
    try {
      assert.equal(releaseProducerSessionExists(fixture.artifactRoot), false);
      mutate(fixture);
      assert.notEqual(bindFixture(fixture).status, 0);
      assert.throws(() => readFileSync(fixture.manifestPath), /ENOENT/);
    } finally {
      fixture.cleanup();
    }
  }
});

test("private producer journal rejects copied stale-but-schema-valid backup evidence", { skip: process.platform === "win32" }, () => {
  const fixture = releaseFixture();
  try {
    createReleaseProducerSession(
      fixture.artifactRoot,
      stackRunProof.stack_run_id,
      stackRunProofSHA256,
      sessionOptions(fixture),
    );
    recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-target-report.json"), "backup-target");
    recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-create.json"), "backup-create");
    recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-restore-report.json"), "backup-restore");
    recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-create.json"), "backup-create");
    assert.match(verifyReleaseProducerJournal(fixture.artifactRoot, stackRunProofSHA256).sha256, /^[a-f0-9]{64}$/);

    const stale = JSON.parse(readFileSync(join(fixture.artifactRoot, "backup-create.json"), "utf8"));
    writeJSON(join(fixture.artifactRoot, "backup-create.json"), {
      ...stale,
      tool_versions: { ...stale.tool_versions, restic: "0.18.2" },
    });
    assert.throws(
      () => recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-create.json"), "backup-create"),
      /immutable/,
    );
    assert.throws(
      () => verifyReleaseProducerJournal(fixture.artifactRoot, stackRunProofSHA256),
      /changed after production/,
    );
  } finally {
    fixture.cleanup();
  }
});

test("private session removal retries every atomic tombstone crash stage", { skip: process.platform === "win32" }, () => {
  const fixture = releaseFixture();
  const stages = [
    "session-renamed",
    "entry-removed:backup-create",
    "entry-removed:backup-restore",
    "entry-removed:backup-target",
    "entries-directory-removed",
    "authority-removed",
    "tombstone-removed",
  ];
  try {
    for (const expectedStage of stages) {
      createReleaseProducerSession(
        fixture.artifactRoot,
        stackRunProof.stack_run_id,
        stackRunProofSHA256,
        sessionOptions(fixture),
      );
      recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-target-report.json"), "backup-target");
      recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-create.json"), "backup-create");
      recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-restore-report.json"), "backup-restore");
      assert.throws(() => removeReleaseProducerSession(fixture.artifactRoot, (stage) => {
        if (stage === expectedStage) throw new Error(`kill:${stage}`);
      }), new RegExp(`kill:${escapeRegex(expectedStage)}`));
      removeReleaseProducerSession(fixture.artifactRoot);
      assert.equal(releaseProducerSessionExists(fixture.artifactRoot), false);
      assert.equal(
        existsSync(join(dirname(fixture.artifactRoot), ".artifacts.v2-029-release-session.removing")),
        false,
      );
    }
  } finally {
    fixture.cleanup();
  }
});

test("persisted teardown environment renders Compose after the current secret inventory disappears", { skip: process.platform === "win32" }, () => {
  const fixture = releaseFixture();
  const composePath = join(dirname(fixture.artifactRoot), "persisted-compose.yaml");
  const requiredVariable = Object.values(uploadRCDeploymentSecretEnvironment).sort()[0];
  try {
    createReleaseProducerSession(
      fixture.artifactRoot,
      stackRunProof.stack_run_id,
      stackRunProofSHA256,
      sessionOptions(fixture),
    );
    const authority = loadReleaseTeardownAuthority(fixture.artifactRoot);
    writeFileSync(composePath, [
      "services:",
      "  probe:",
      "    image: busybox:1.36",
      "    environment:",
      `      REQUIRED: "\${${requiredVariable}:?required}"`,
      "",
    ].join("\n"));
    const configured = spawnSync("docker", ["compose", "-f", composePath, "config"], {
      encoding: "utf8",
      env: {
        PATH: process.env.PATH,
        HOME: process.env.HOME,
        COMPOSE_DISABLE_ENV_FILE: "1",
        ...authority.environment,
      },
    });
    assert.equal(configured.status, 0, `${configured.stdout}\n${configured.stderr}`);
    assert.match(configured.stdout, new RegExp(escapeRegex(authority.environment[requiredVariable])));
    abortNewReleaseProducerSession(fixture.artifactRoot);
  } finally {
    fixture.cleanup();
  }
});

test("release-up and release-down publication transactions do not strand half-state", { skip: process.platform === "win32" }, () => {
  const fixture = releaseFixture();
  const upPath = join(fixture.artifactRoot, "transaction-up.json");
  const cleanupPath = join(fixture.artifactRoot, "transaction-cleanup.json");
  try {
    assert.throws(() => publishReleaseUpTransaction(
      fixture.artifactRoot,
      upPath,
      stackRunProof,
      { schema_version: "test.v1" },
      sessionOptions(fixture),
      {
        createSession: createReleaseProducerSession,
        writeReport() {
          throw new Error("injected publication failure");
        },
        abortSession: abortNewReleaseProducerSession,
      },
    ), /injected publication failure/);
    assert.equal(releaseProducerSessionExists(fixture.artifactRoot), false);
    assert.throws(() => readFileSync(upPath), /ENOENT/);

    writeFileSync(upPath, "preexisting\n", { mode: 0o600 });
    assert.throws(() => publishReleaseUpTransaction(
      fixture.artifactRoot,
      upPath,
      stackRunProof,
      { schema_version: "test.v1" },
      sessionOptions(fixture),
    ));
    assert.equal(readFileSync(upPath, "utf8"), "preexisting\n");
    assert.equal(releaseProducerSessionExists(fixture.artifactRoot), false);
    rmSync(upPath);

    createReleaseProducerSession(
      fixture.artifactRoot,
      stackRunProof.stack_run_id,
      stackRunProofSHA256,
      sessionOptions(fixture),
    );
    assert.equal(publishReleaseCleanupTransaction(
      fixture.artifactRoot,
      cleanupPath,
      { schema_version: "test.v1" },
    ), false, "incomplete session removal must fail after publication");
    assert.equal(JSON.parse(readFileSync(cleanupPath, "utf8")).schema_version, "test.v1");
    assert.equal(releaseProducerSessionExists(fixture.artifactRoot), true, "private evidence remains retryable");
    rmSync(cleanupPath);
    abortNewReleaseProducerSession(fixture.artifactRoot);
  } finally {
    fixture.cleanup();
  }
});

test("release verification rejects final inventory or stat drift after its snapshots", () => {
  const fixture = releaseFixture();
  try {
    assert.equal(bindFixture(fixture).status, 0);
    const mutablePath = join(fixture.artifactRoot, "backup-target-report.json");
    const report = verifyReleaseArtifactRoot({
      root: fixture.artifactRoot,
      deploymentSecretsRoot: fixture.secretsRoot,
      expectedVerifiedImplementationSHA: implementationSHA,
      rejectSecretMaterial: true,
      repoRoot,
    }, {
      afterSnapshot() {
        writeFileSync(mutablePath, readFileSync(mutablePath));
      },
    });
    assert.equal(report.ok, false);
    assert.ok(report.failed_rule_ids.includes("artifact.snapshot_unchanged"));
  } finally {
    fixture.cleanup();
  }
});

test("release binding rejects mixed stack proof, stale valid backup bytes, embedded authority, and inexact release phases", () => {
  for (const mutate of [
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "provider-capabilities.json");
      const report = JSON.parse(readFileSync(path, "utf8"));
      writeJSON(path, { ...report, stack_run_proof_sha256: "9".repeat(64) });
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "backup-target-report.json");
      writeFileSync(path, ` ${readFileSync(path, "utf8")}`);
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, `smoke-${smokeModes[0]}.json`);
      const report = JSON.parse(readFileSync(path, "utf8"));
      writeJSON(path, { ...report, checks: [{ ...report.checks[0], message: "authorization=Bearer eyJhbGciOiJIUzI1NiJ9.payload.signature" }] });
    },
    ({ artifactRoot }) => {
      const path = join(artifactRoot, "rc-stack-report.json");
      const report = JSON.parse(readFileSync(path, "utf8"));
      writeJSON(path, { ...report, phases: [...report.phases, { phase_id: "release.untrusted", ok: true, exit_code: 0 }] });
    },
  ]) {
    const fixture = releaseFixture();
    try {
      mutate(fixture);
      assert.notEqual(bindFixture(fixture).status, 0);
      assert.throws(() => readFileSync(fixture.manifestPath), /ENOENT/);
    } finally {
      fixture.cleanup();
    }
  }

  for (const secret of [
    "embedded /run/secrets/upload_password path",
    "password=swordfish",
    "passphrase: swordfish",
    "cookie=session-secret",
    "Bearer bearer-secret-value",
    "eyJhbGciOiJIUzI1NiJ9.payload.signature",
    "https://storage.invalid/object?X-Amz-Signature=abcdef",
    "Authorization: Basic Zm9vOmJhcg==",
  ]) {
    const fixture = releaseFixture();
    try {
      const path = join(fixture.artifactRoot, `smoke-${smokeModes[0]}.json`);
      const report = JSON.parse(readFileSync(path, "utf8"));
      writeJSON(path, { ...report, checks: [{ ...report.checks[0], message: secret }] });
      assert.notEqual(bindFixture(fixture).status, 0, secret);
    } finally {
      fixture.cleanup();
    }
  }
});

test("exact production release command shapes route to release preflight instead of synthetic/operator fallback", () => {
  const parent = mkdtempSync(join(tmpdir(), "v2-029-release-cli-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  mkdirSync(secretsRoot, { mode: 0o700 });
  mkdirSync(artifactRoot, { mode: 0o700 });
  try {
    const commands = [
      ["release-preflight", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--deployment-secrets-root", secretsRoot, "--report", "json"],
      ["release-up", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--deployment-secrets-root", secretsRoot, "--report-file", join(artifactRoot, "rc-stack-report.json")],
      ["release-capabilities", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--deployment-secrets-root", secretsRoot, "--stack-report-file", join(artifactRoot, "rc-stack-report.json"), "--report-file", join(artifactRoot, "provider-capabilities.json")],
      ["release-rollback-drill", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--deployment-secrets-root", secretsRoot, "--stack-report-file", join(artifactRoot, "rc-stack-report.json"), "--report-file", join(artifactRoot, "rollback-drill-report.json")],
      ["release-variant-origin", "--require-cache-disabled", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--deployment-secrets-root", secretsRoot, "--report-file", join(artifactRoot, "variant-origin-report.json")],
      ["release-backup", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--recovery-compose", "infra/v2-029-upload-evidence/compose.recovery-backup.yaml", "--deployment-secrets-root", secretsRoot, "--report", "json"],
    ];
    for (const args of commands) {
      const result = runCLI(args);
      assert.equal(result.status, 1);
      const report = JSON.parse(result.stdout);
      assert.equal(report.command, args[0]);
      assert.deepEqual(report.failed_phase_ids, ["release.preflight"]);
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("production recovery backup uses one sanitized exact environment and fixed fail-closed command order", () => {
  const parent = mkdtempSync(join(tmpdir(), "v2-029-recovery-authority-"));
  const providerEnvironmentFile = join(parent, "upload_provider_environment");
  const keyringFile = join(parent, "upload_storage_ref_keyring");
  writeFileSync(providerEnvironmentFile, "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n", { mode: 0o600 });
  writeFileSync(keyringFile, "{}\n", { mode: 0o600 });
  const recoveryEnvironment = Object.fromEntries(
    uploadRCRecoveryBackupEnvironmentVariables.map((name) => [name, `/external/${name.toLowerCase()}`]),
  );
  recoveryEnvironment.ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE =
    `registry.invalid/zapna-recovery@sha256:${"a".repeat(64)}`;
  const deploymentEnvironment = Object.fromEntries(
    Object.entries(uploadRCDeploymentSecretEnvironment)
      .map(([name, variable]) => [variable, `/deployment/${name}`]),
  );
  deploymentEnvironment.ZAPNA_V2_029_UPLOAD_PROVIDER_ENVIRONMENT_FILE = providerEnvironmentFile;
  deploymentEnvironment.ZAPNA_V2_029_UPLOAD_STORAGE_REF_KEYRING_FILE = keyringFile;
  try {
    const commands = buildProductionRecoveryBackupCommands({
      composePath: activeComposePath,
      recoveryComposePath: join(repoRoot, "infra/v2-029-upload-evidence/compose.recovery-backup.yaml"),
      callerEnvironment: {
        PATH: process.env.PATH,
        SHOULD_NOT_LEAK: "sentinel",
        ...recoveryEnvironment,
      },
      deploymentEnvironment,
    });

    assert.deepEqual(commands.map((command) => command.phase_id), [
      "release.backup_source_export",
      "release.backup_writer",
      "release.backup_cleanup_resume",
      "release.backup_source_resume",
    ]);
    assert.deepEqual(commands[0].argv.slice(-3), ["run", "--rm", "source-export"]);
    assert.deepEqual(commands[1].argv.slice(-4), ["run", "--rm", "--no-deps", "backup-writer"]);
    assert.deepEqual(commands[2].argv.slice(-3), ["run", "--rm", "cleanup-resumer"]);
    assert.deepEqual(commands[3].argv.slice(-3), ["run", "--rm", "source-resume"]);
    assert.ok(commands.every((command) => command.executable === "docker"));
    assert.ok(commands.every((command) => command.argv.filter((value) => value === "-f").length === 2));
    assert.ok(commands.every((command) => command.argv.every((value) => !value.includes("sentinel"))));
    assert.ok(commands.every((command) => command.environment.SHOULD_NOT_LEAK === undefined));
    assert.ok(commands.every((command) =>
      Object.entries(deploymentEnvironment).every(([name, value]) => command.environment[name] === value)));
    assert.ok(commands.every((command) =>
      Object.entries(recoveryEnvironment).every(([name, value]) => command.environment[name] === value)));
    assert.ok(commands.every((command) => command.environment.ZAPNA_V2_029_UPLOAD_S3_BUCKET === "zapna-private-uploads"));
    assert.ok(commands.every((command) => command.environment.ZAPNA_V2_029_UPLOAD_S3_KMS_KEY_ID === "zapna-v2-029-upload"));
    assert.ok(commands.every((command) => command.environment.ZAPNA_V2_029_UPLOAD_S3_ENDPOINT === "https://storage-ingress:8333"));
    assert.ok(commands.every((command) => command.environment.ZAPNA_V2_029_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE === undefined));
    assert.equal(commands[0].environment, commands[1].environment);

    assert.throws(() => buildProductionRecoveryBackupCommands({
      composePath: activeComposePath,
      recoveryComposePath: join(repoRoot, "infra/v2-029-upload-evidence/compose.recovery-backup.yaml"),
      callerEnvironment: { ...recoveryEnvironment, ZAPNA_V2_029_SOURCE_LEASE_ID: undefined },
      deploymentEnvironment,
    }), /recovery environment is incomplete/);
    assert.throws(() => buildProductionRecoveryBackupCommands({
      composePath: activeComposePath,
      recoveryComposePath: join(repoRoot, "infra/v2-029-upload-evidence/compose.recovery-backup.yaml"),
      callerEnvironment: { ...recoveryEnvironment, ZAPNA_V2_029_UPLOAD_S3_BUCKET: "attacker-bucket" },
      deploymentEnvironment,
    }), /duplicates are forbidden/);

    const calls = [];
    const failed = executeProductionRecoveryBackupCommands(commands, (command) => {
      calls.push(command.phase_id);
      return { exitCode: command.phase_id === "release.backup_writer" ? 17 : 0, stdout: "" };
    });
    assert.deepEqual(calls, ["release.backup_source_export", "release.backup_writer"]);
    assert.equal(failed.ok, false);
    assert.deepEqual(failed.failed_phase_ids, ["release.backup_writer"]);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("release-down still attempts its fixed teardown when release preflight fails", { skip: process.platform === "win32" }, () => {
  const parent = mkdtempSync(join(tmpdir(), "v2-029-release-down-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const binRoot = join(parent, "bin");
  const marker = join(parent, "docker-argv.txt");
  mkdirSync(secretsRoot, { mode: 0o700 });
  mkdirSync(artifactRoot, { mode: 0o700 });
  mkdirSync(binRoot, { mode: 0o700 });
  const fakeDocker = join(binRoot, "docker");
  writeFileSync(fakeDocker, `#!/usr/bin/env node\nrequire("node:fs").appendFileSync(${JSON.stringify(marker)}, process.argv.slice(2).join(" ") + "\\n");\n`);
  chmodSync(fakeDocker, 0o700);
  try {
    const result = runCLI([
      "release-down", "--compose", "infra/v2-029-upload-evidence/compose.yaml",
      "--deployment-secrets-root", secretsRoot,
      "--report-file", join(artifactRoot, "rc-stack-cleanup.json"),
    ], { PATH: `${binRoot}:${process.env.PATH}` });
    assert.equal(result.status, 1, `${result.stdout}\n${result.stderr}`);
    assert.match(readFileSync(marker, "utf8"), /down --remove-orphans/);
    const report = JSON.parse(result.stdout);
    assert.equal(report.command, "release-down");
    assert.ok(report.failed_phase_ids.includes("release.preflight"));
    assert.equal(report.phases.find((phase) => phase.phase_id === "release.stack_stopped")?.ok, true);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("release-down resumes a crash after cleanup publication and before private-session removal", { skip: process.platform === "win32" }, () => {
  const fixture = releaseFixture();
  const parent = dirname(fixture.artifactRoot);
  const binRoot = join(parent, "resume-bin");
  const marker = join(parent, "resume-docker-argv.txt");
  mkdirSync(binRoot, { mode: 0o700 });
  const fakeDocker = join(binRoot, "docker");
  const persistedVariable = Object.values(uploadRCDeploymentSecretEnvironment).sort()[0];
  writeFileSync(fakeDocker, `#!/usr/bin/env node\nrequire("node:fs").appendFileSync(${JSON.stringify(marker)}, process.argv.slice(2).join(" ") + "|" + (process.env[${JSON.stringify(persistedVariable)}] || "") + "\\n");\n`);
  chmodSync(fakeDocker, 0o700);
  try {
    createReleaseProducerSession(
      fixture.artifactRoot,
      stackRunProof.stack_run_id,
      stackRunProofSHA256,
      sessionOptions(fixture),
    );
    recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-target-report.json"), "backup-target");
    recordReleaseProducerArtifact(join(fixture.artifactRoot, "backup-create.json"), "backup-create");
    recordValidatedRecoveryReport(join(fixture.artifactRoot, "backup-restore-report.json"));
    const cleanupPath = join(fixture.artifactRoot, "rc-stack-cleanup.json");
    const cleanup = JSON.parse(readFileSync(cleanupPath, "utf8"));
    const producerJournal = verifyReleaseProducerJournal(fixture.artifactRoot, stackRunProofSHA256);
    cleanup.producer_journal_sha256 = producerJournal.sha256;
    cleanup.producer_entries = producerJournal.entries;
    writeJSON(cleanupPath, cleanup);
    assert.equal(
      verifyPublishedReleaseCleanupForResume(fixture.artifactRoot, cleanupPath).report.ok,
      true,
    );

    const result = runCLI([
      "release-down", "--compose", "infra/v2-029-upload-evidence/compose.yaml",
      "--deployment-secrets-root", fixture.secretsRoot,
      "--report-file", cleanupPath,
    ], { PATH: `${binRoot}:${process.env.PATH}` });
    assert.equal(result.status, 0, `${result.stdout}\n${result.stderr}`);
    assert.equal(JSON.parse(result.stdout).ok, true);
    assert.match(readFileSync(marker, "utf8"), /down --remove-orphans/);
    assert.match(readFileSync(marker, "utf8"), /--project-name v2_029_release/);
    assert.match(
      readFileSync(marker, "utf8"),
      new RegExp(escapeRegex(sessionOptions(fixture).deploymentEnvironment[persistedVariable])),
    );
    assert.equal(releaseProducerSessionExists(fixture.artifactRoot), false);
  } finally {
    fixture.cleanup();
  }
});

function releaseFixture() {
  const parent = mkdtempSync(join(tmpdir(), "v2-029-release-artifacts-"));
  const artifactRoot = join(parent, "artifacts");
  const secretsRoot = join(parent, "deployment-secrets");
  mkdirSync(artifactRoot, { mode: 0o700 });
  mkdirSync(secretsRoot, { mode: 0o700 });
  chmodSync(artifactRoot, 0o700);
  chmodSync(secretsRoot, 0o700);

  const phase = (phase_id) => ({ phase_id, ok: true, exit_code: 0 });
  writeJSON(join(artifactRoot, "rc-stack-report.json"), {
    schema_version: "v2-029.release-stack.v1",
    command: "release-up",
    ok: true,
    failed_phase_ids: [],
    phases: [phase("release.stack_started"), phase("release.runtime_proof_captured")],
    started_at: "2026-07-18T00:00:00.000Z",
    finished_at: "2026-07-18T00:00:10.000Z",
    stack_run_proof: stackRunProof,
    stack_run_proof_sha256: stackRunProofSHA256,
  });

  const provenance = verifySeaweedPatchProvenance(repoRoot);
  writeJSON(join(artifactRoot, "provider-capabilities.json"), {
    schema_version: "v2-029.provider-capabilities.v1",
    started_at: "2026-07-18T00:00:00.000Z",
    finished_at: "2026-07-18T00:01:00.000Z",
    ok: true,
    failed_rule_ids: [],
    checks: providerCapabilityRuleIDs.map((rule_id) => ({ rule_id, ok: true })),
    seaweed_patch: seaweedPatchEvidence(
      provenance,
      `sha256:${"b".repeat(64)}`,
      `sha256:${"c".repeat(64)}`,
      "d".repeat(64),
    ),
    image_digests: [`example.invalid/zapna@sha256:${"e".repeat(64)}`],
    command_exits: providerCapabilityCommandIDs.map((command_id) => ({ command_id, exit_code: 0 })),
    stack_run_proof_sha256: stackRunProofSHA256,
  });
  writeJSON(join(artifactRoot, "rollback-drill-report.json"), {
    schema_version: "v2-029.rollback-drill.v1",
    ok: true,
    failed_rule_ids: [],
    stack_run_proof_sha256: stackRunProofSHA256,
    started_at: "2026-07-18T00:00:20.000Z",
    finished_at: "2026-07-18T00:00:30.000Z",
    checks: rollbackDrillRuleIDs.map((rule_id) => ({ rule_id, ok: true })),
  });
  const variantPhases = [
    "variant_origin.preflight_healthy",
    "variant_origin.no_cache_runtime",
    "variant_origin.first_request_audited",
    "variant_origin.second_request_audited",
    "variant_origin.revocation_denied",
    "variant_origin.state_denied",
    "variant_origin.origin_outage_denied",
    "variant_origin.mtls_sni_denied",
    "variant_origin.public_boundary_denied",
  ];
  writeJSON(join(artifactRoot, "variant-origin-report.json"), {
    schema_version: "v2-029.variant-origin-report.v1",
    ok: true,
    failed_phase_ids: [],
    phases: variantPhases.map(phase),
    stack_run_proof_sha256: stackRunProofSHA256,
  });
  writeJSON(join(artifactRoot, "backup-target-report.json"), {
    schema_version: "v2-029.backup-target.v1",
    ok: true,
    checks: [
      "target.private_tls", "target.versioning", "target.failure_domain_independent", "target.identity_separation",
      "target.writer_least_privilege", "target.pruner_isolated", "target.protected_versions",
      "target.restore_reader_least_privilege", "target.cross_store_access_denied", "target.tool_images_pinned",
    ].map((rule_id) => ({ rule_id, ok: true })),
  });
  writeJSON(join(artifactRoot, "backup-create.json"), {
    schema_version: "v2-029.backup-create.v1",
    ok: true,
    tool_versions: { restic: "0.18.1", age: "1.3.1" },
    checks: [
      "backup.source_epoch_consistent", "backup.staging_complete", "backup.keyring_escrow_encrypted",
      "backup.snapshot_complete", "backup.repository_checked",
    ].map((rule_id) => ({ rule_id, ok: true })),
    command_exits: [
      "backup.age_version", "backup.restic_version", "backup.keyring_escrow_encrypted",
      "backup.snapshot_created", "backup.snapshot_selected", "backup.repository_checked",
    ].map((command_id) => ({ command_id, exit_code: 0 })),
  });
  writeJSON(join(artifactRoot, "backup-restore-report.json"), {
    schema_version: "v2-029.backup-restore.v1",
    ok: true,
    tool_versions: { restic: "0.18.1", age: "1.3.1" },
    checks: [
      "restore.clean_room_empty", "restore.repository_checked", "restore.snapshot_restored",
      "restore.keyring_decrypted", "restore.go_dry_run_applied", "restore.source_epoch_unchanged",
      "restore.target_lease_verified", "restore.targets_restored", "restore.objects_resealed",
      "restore.openbao_restarted", "restore.openbao_runtime_credentials_reconciled",
      "restore.variant_origin_no_cache", "restore.ephemeral_authority_removed",
    ].map((rule_id) => ({ rule_id, ok: true })),
    command_exits: [
      "backup.age_version", "backup.restic_version", "backup.repository_checked", "backup.snapshot_selected",
      "backup.snapshot_restored", "restore.cleanroom-verified", "restore.decrypt-keyring",
      "restore.postgres", "restore.openbao-restore",
      "restore.openbao-restart-verified", "restore.openbao-unseal", "restore.go-dry-run",
      "restore.go-apply", "restore.reconcile-runtime-credentials", "restore.variant-origin", "restore.cleanup",
    ].map((command_id) => ({ command_id, exit_code: 0 })),
  });
  for (const mode of smokeModes) {
    const sourceFixture = {
      schema_version: "v2-029.upload-smoke.v2",
      spec_id: "V2-029",
      mode,
      window,
      environment: "staging",
      actor_role: "role:sre_oncall",
      evidence_source: "staging_execution_export",
      synthetic: false,
      scrubbed: true,
      execution_id: stackRunProof.stack_run_id,
      captured_at: "2026-07-18T00:01:00.000Z",
      stack_run_proof_sha256: stackRunProofSHA256,
      scenarios: Object.entries(v2029LiveSmokeScenarioAuthority[mode]).map(([scenario, authority]) => ({
        scenario,
        result: "passed",
        ...authority,
        artifact_sha256: createHash("sha256")
          .update(readFileSync(join(artifactRoot, authority.artifact)))
          .digest("hex"),
      })),
    };
    writeJSON(join(artifactRoot, `smoke-${mode}.json`), {
      schema_version: "production-smoke-result.v1",
      spec_id: "V2-029",
      window,
      environment: "staging",
      mode,
      actor_role: "role:sre_oncall",
      request_id: `req_v2_029_${mode.replaceAll("-", "_")}_001`,
      result: "passed",
      checked_at: "2026-07-18T00:02:00.000Z",
      artifact_path: `docs/release/production-readiness/v2-029/evidence/${mode}.${window}.json`,
      artifacts: [
        `docs/release/production-readiness/v2-029/evidence/${mode}.${window}.json`,
        ...new Set(sourceFixture.scenarios.map((scenario) => scenario.artifact)),
      ],
      checks: [{
        code: "V2-029-SMOKE-MODE",
        status: "pass",
        message: "passed",
        owner: "Platform/SRE",
        action: "No action required.",
        paths: [],
      }],
      stack_run_proof_sha256: stackRunProofSHA256,
      source_fixture: sourceFixture,
    });
  }

  const producerFixture = { artifactRoot, secretsRoot };
  createReleaseProducerSession(
    artifactRoot,
    stackRunProof.stack_run_id,
    stackRunProofSHA256,
    sessionOptions(producerFixture),
  );
  recordReleaseProducerArtifact(join(artifactRoot, "backup-target-report.json"), "backup-target");
  recordReleaseProducerArtifact(join(artifactRoot, "backup-create.json"), "backup-create");
  recordReleaseProducerArtifact(join(artifactRoot, "backup-restore-report.json"), "backup-restore");
  const producerJournal = verifyReleaseProducerJournal(artifactRoot, stackRunProofSHA256);
  removeReleaseProducerSession(artifactRoot);

  const observedArtifactSHA256 = Object.fromEntries(artifactNames
    .filter((name) => name !== "rc-stack-cleanup.json")
    .map((name) => [name, createHash("sha256").update(readFileSync(join(artifactRoot, name))).digest("hex")]));
  writeJSON(join(artifactRoot, "rc-stack-cleanup.json"), {
    schema_version: "v2-029.release-cleanup.v1",
    command: "release-down",
    ok: true,
    failed_phase_ids: [],
    phases: [phase("release.runtime_proof_verified"), phase("release.artifact_journal_captured"), phase("release.stack_stopped")],
    started_at: "2026-07-18T00:03:00.000Z",
    finished_at: "2026-07-18T00:03:10.000Z",
    stack_run_proof_sha256: stackRunProofSHA256,
    producer_journal_sha256: producerJournal.sha256,
    producer_entries: producerJournal.entries,
    observed_artifact_sha256: observedArtifactSHA256,
  });

  const old = new Date("2026-07-18T00:00:00.000Z");
  for (const name of artifactNames) utimesSync(join(artifactRoot, name), old, old);
  return {
    artifactRoot,
    secretsRoot,
    manifestPath: join(artifactRoot, "candidate-manifest.json"),
    cleanup: () => rmSync(parent, { recursive: true, force: true }),
  };
}

function writeJSON(path, value) {
  writeFileSync(path, `${JSON.stringify(value)}\n`, { mode: 0o600 });
  chmodSync(path, 0o600);
}

function sessionOptions({ secretsRoot }) {
  return {
    signingKeyPair: producerSigningKeyPair,
    projectName: stackRunProof.project_name,
    deploymentEnvironment: Object.fromEntries(
      Object.entries(uploadRCDeploymentSecretEnvironment)
        .map(([name, variable]) => [variable, join(secretsRoot, name)]),
    ),
  };
}

function producerEntriesDigest(entries) {
  const digest = createHash("sha256");
  for (const kind of Object.keys(entries).sort()) {
    const entrySHA = createHash("sha256")
      .update(`${JSON.stringify(entries[kind])}\n`)
      .digest("hex");
    digest.update(`${kind}.json\0${entrySHA}\n`);
  }
  return digest.digest("hex");
}

function bindFixture(fixture) {
  return runCLI([
    "bind-artifact-root", "--root", fixture.artifactRoot,
    "--deployment-secrets-root", fixture.secretsRoot,
    "--verified-implementation-sha", implementationSHA,
    "--window", window,
    "--report-file", fixture.manifestPath,
  ]);
}

function verifyFixture(fixture, expectedSHA) {
  return runCLI([
    "verify-artifact-root", "--root", fixture.artifactRoot,
    "--deployment-secrets-root", fixture.secretsRoot,
    "--expected-verified-implementation-sha", expectedSHA,
    "--reject-secret-material", "--report", "json",
  ]);
}

function runCLI(args, environment = {}) {
  return spawnSync(process.execPath, ["--experimental-strip-types", cliPath, ...args], {
    cwd: repoRoot,
    encoding: "utf8",
    env: { ...process.env, ...environment },
  });
}

function escapeRegex(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}
