import assert from "node:assert/strict";
import { chmodSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import { mkdtempSync } from "node:fs";
import test from "node:test";

const repoRoot = resolve(dirname(new URL(import.meta.url).pathname.replace(/^\/(?:[A-Za-z]:)/, (value) => value.slice(1))), "..", "..");
const compose = join(repoRoot, "infra", "v2-029-upload-evidence", "compose.yaml");
const testCompose = join(repoRoot, "infra", "v2-029-upload-evidence", "compose.test.yaml");
const cli = join(repoRoot, "scripts", "v2-029", "upload-rc-stack.ts");

const requiredProviderIntegrationTests = [
  ["provider.s3_integration_pass_verified", "github.com/zapna/core/internal/uploads", "TestS3StorageIntegration"],
  ["provider.ready_stock_sheet_pass_verified", "github.com/zapna/core/internal/uploads", "TestReadyStockSheetSourcePostgresS3Integration"],
  ["provider.public_boundary_pass_verified", "github.com/zapna/core/cmd/core", "TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres"],
];

function providerIntegrationProofEvent(phaseID, skippedPhaseID) {
  const [, Package, Test] = requiredProviderIntegrationTests.find(([candidate]) => candidate === phaseID) ?? [];
  assert.equal(typeof Package, "string", phaseID);
  return `${JSON.stringify({ Action: phaseID === skippedPhaseID ? "skip" : "pass", Package, Test })}\n`;
}

test("capability runner reuses frozen synthetic authority and emits only the exact bounded evidence schema", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  const fixture = await preparedSyntheticStack();
  const calls = [];
  const image = seaweedImageFixture(seaweedPatch);
  try {
    const report = capabilities.executeSyntheticCapabilities({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot: fixture.secretsRoot,
      stackReportFile: fixture.stackReportFile,
      reportFile: fixture.capabilityReportFile,
      repoRoot,
    }, {
      now: monotonicClock(),
      run(command) {
        calls.push(command);
        if (command.phase_id === "provider.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${JSON.stringify(image.inspection)}\n` };
        if (command.phase_id === "provider.seaweed_rebuilt_binary_verified" || command.phase_id === "provider.seaweed_runtime_binary_verified") return { exitCode: 0, stdout: `${image.binarySHA256}  /usr/bin/weed\n` };
        if (command.phase_id === "provider.seaweed_runtime_image_recorded") return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command))}\n` };
        if (command.phase_id === "provider.integration_suite") return { exitCode: 0, stdout: "suppressed-broad-output".repeat(5_000) };
        if (command.phase_id.endsWith("_pass_verified")) return { exitCode: 0, stdout: providerIntegrationProofEvent(command.phase_id) };
        return { exitCode: 0, stdout: "SYNTHETIC_secret_child_output_must_not_escape" };
      },
    });

    assert.equal(report.ok, true);
    assert.deepEqual(Object.keys(report).sort(), [
      "checks", "command_exits", "failed_rule_ids", "finished_at", "image_digests", "ok",
      "schema_version", "seaweed_patch", "started_at", "synthetic_instance_id",
    ]);
    assert.equal(report.schema_version, "v2-029.provider-capabilities.v1");
    assert.equal(report.synthetic_instance_id, fixture.instanceID);
    assert.deepEqual(report.checks.map((check) => check.rule_id), [
      "provider.stack_instance_bound",
      "provider.lifecycle_provenance",
      "provider.seaweed_patch_verified",
      "provider.presigned_constraints",
      "provider.anonymous_denied",
      "provider.prefix_denied",
      "provider.version_pinned",
      "provider.checksum_preserved",
      "provider.sse_kms_authority",
      "provider.kms_outage_fail_closed",
      "provider.kms_recovered",
      "provider.slow_upload_drained",
    ]);
    assert.ok(report.checks.every((check) => check.ok === true));
    assert.deepEqual(report.seaweed_patch, {
      source_commit: image.provenance.source_commit,
      source_archive_sha256: image.provenance.source_archive_sha256,
      patch_sha256: image.provenance.patch_sha256,
      dockerfile_sha256: image.provenance.dockerfile_sha256,
      builder_image: image.provenance.builder_image,
      runtime_base_image: image.provenance.runtime_base_image,
      local_image: image.provenance.local_image,
      rebuilt_image_id: image.imageID,
      running_image_id: image.runningImageID,
      weed_binary_sha256: image.binarySHA256,
    });
    assert.ok(report.image_digests.length > 0);
    assert.ok(report.image_digests.every((image) => /^[a-z0-9./:_-]+@sha256:[a-f0-9]{64}$/.test(image)));
    assert.deepEqual(report.command_exits.map((entry) => entry.command_id), [
      "provider.seaweed_patch_built",
      "provider.seaweed_patch_image_verified",
      "provider.seaweed_rebuilt_binary_verified",
      "provider.seaweed_runtime_image_recorded",
      "provider.seaweed_runtime_binary_verified",
      "provider.integration_suite",
      "provider.s3_integration_pass_verified",
      "provider.ready_stock_sheet_pass_verified",
      "provider.public_boundary_pass_verified",
      "provider.kms_fixture_prepared",
      "provider.openbao_paused",
      "provider.kms_outage_checked",
      "provider.openbao_unpaused",
      "provider.kms_recovery_checked",
      "provider.slow_ingress_started",
      "provider.slow_upload_checked",
      "provider.slow_ingress_stopped",
    ]);
    assert.ok(report.command_exits.every((entry) => entry.exit_code === 0));
    assert.equal(calls.length, 17);
    const frozen = join(fixture.secretsRoot, "synthetic-compose-merged.snapshot.json");
    for (const command of calls) {
      assert.equal(command.executable, "docker");
      assert.equal(command.argv.includes(compose), false);
      assert.equal(command.argv.includes(testCompose), false);
      if (!["provider.seaweed_patch_image_verified", "provider.seaweed_rebuilt_binary_verified"].includes(command.phase_id)) assert.ok(command.argv.includes(frozen));
      assert.equal(command.environment.UNRELATED_CALLER_SECRET, undefined);
      assert.equal(command.environment.AWS_SECRET_ACCESS_KEY, undefined);
      assert.equal(command.environment.ZAPNA_V2_029_TEST_SECRETS_ROOT, fixture.secretsRoot);
    }
    assert.deepEqual(calls[0].argv.slice(-3), ["build", "--pull=false", "seaweed"]);
    assert.deepEqual(calls[1].argv.slice(-2), [seaweedPatch.uploadRCSeaweedImageInspectFormat, seaweedPatch.uploadRCSeaweedPatchedImage]);
    assert.deepEqual(calls[2].argv.slice(-2), [seaweedPatch.uploadRCSeaweedPatchedImage, "/usr/bin/weed"]);
    assert.deepEqual(calls[3].argv.slice(-4), ["ps", "--format", "json", "seaweed"]);
    assert.deepEqual(calls[4].argv.slice(-5), ["exec", "-T", "seaweed", "sha256sum", "/usr/bin/weed"]);
    assert.deepEqual(calls[5].argv.slice(-9), [
      "core-test", "./internal/uploads", "./internal/jobs", "./cmd/core", "-run",
      "TestS3StorageIntegration|TestReadyStockSheetSourcePostgresS3Integration|TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres",
      "-count=1", "-timeout=12m", "-failfast",
    ]);
    assert.deepEqual(calls[6].argv.slice(-10), ["-e", "ZAPNA_TEST_TERMINAL_EVENT=TestS3StorageIntegration", "core-test", "./internal/uploads", "-run", "^TestS3StorageIntegration$", "-count=1", "-timeout=12m", "-failfast", "-json"]);
    assert.deepEqual(calls[7].argv.slice(-10), ["-e", "ZAPNA_TEST_TERMINAL_EVENT=TestReadyStockSheetSourcePostgresS3Integration", "core-test", "./internal/uploads", "-run", "^TestReadyStockSheetSourcePostgresS3Integration$", "-count=1", "-timeout=12m", "-failfast", "-json"]);
    assert.deepEqual(calls[8].argv.slice(-10), ["-e", "ZAPNA_TEST_TERMINAL_EVENT=TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres", "core-test", "./cmd/core", "-run", "^TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres$", "-count=1", "-timeout=12m", "-failfast", "-json"]);
    assert.deepEqual(calls[10].argv.slice(-2), ["pause", "openbao"]);
    assert.deepEqual(calls[12].argv.slice(-2), ["unpause", "openbao"]);
    assert.deepEqual(calls[14].argv.slice(-10), [
      "exec", "-d", "-e", "ZAPNA_STORAGE_PORT=18333", "-e", "ZAPNA_STORAGE_DRAIN_PORT=19443", "-e",
      "ZAPNA_STORAGE_REQUEST_BODY_TIMEOUT=2s", "storage-ingress", "/usr/local/bin/start-drain-test.sh",
    ]);
    assert.deepEqual(calls[16].argv.slice(-4), ["exec", "-T", "storage-ingress", "/usr/local/bin/stop-drain-test.sh"]);
    const retained = JSON.parse(readFileSync(fixture.capabilityReportFile, "utf8"));
    assert.deepEqual(retained, report);
    const serialized = JSON.stringify(retained);
    assert.equal(serialized.includes("SYNTHETIC_secret_child_output_must_not_escape"), false);
    assert.equal(serialized.includes(fixture.secretsRoot), false);
    assert.equal(serialized.includes("raw/"), false);
  } finally {
    fixture.cleanup();
  }
});

test("capability runner rejects a green Go command when a required integration test skips", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  const fixture = await preparedSyntheticStack();
  const image = seaweedImageFixture(seaweedPatch);
  const phases = [];
  try {
    const report = capabilities.executeSyntheticCapabilities({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot: fixture.secretsRoot,
      stackReportFile: fixture.stackReportFile,
      reportFile: fixture.capabilityReportFile,
      repoRoot,
    }, {
      now: monotonicClock(),
      run(command) {
        phases.push(command.phase_id);
        if (command.phase_id === "provider.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${JSON.stringify(image.inspection)}\n` };
        if (command.phase_id === "provider.seaweed_rebuilt_binary_verified" || command.phase_id === "provider.seaweed_runtime_binary_verified") return { exitCode: 0, stdout: `${image.binarySHA256}  /usr/bin/weed\n` };
        if (command.phase_id === "provider.seaweed_runtime_image_recorded") return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command))}\n` };
        if (command.phase_id.endsWith("_pass_verified")) return { exitCode: 0, stdout: providerIntegrationProofEvent(command.phase_id, "provider.ready_stock_sheet_pass_verified") };
        return { exitCode: 0, stdout: "" };
      },
    });
    assert.equal(report.ok, false);
    assert.ok(report.failed_rule_ids.includes("provider.presigned_constraints"));
    assert.equal(report.command_exits.find((entry) => entry.command_id === "provider.integration_suite")?.exit_code, 0);
    assert.equal(report.command_exits.find((entry) => entry.command_id === "provider.ready_stock_sheet_pass_verified")?.exit_code, 1);
    assert.equal(phases.includes("provider.public_boundary_pass_verified"), false);
    assert.equal(phases.includes("provider.kms_fixture_prepared"), false);
  } finally {
    fixture.cleanup();
  }
});

test("capability runner fails closed before provider tests when labels or running binary content drift", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  for (const mutation of ["stale-label", "binary-mismatch"]) {
    const fixture = await preparedSyntheticStack();
    const image = seaweedImageFixture(seaweedPatch);
    const phases = [];
    try {
      const report = capabilities.executeSyntheticCapabilities({
        composePath: compose,
        composePaths: [compose, testCompose],
        secretsRoot: fixture.secretsRoot,
        stackReportFile: fixture.stackReportFile,
        reportFile: fixture.capabilityReportFile,
        repoRoot,
      }, {
        now: monotonicClock(),
        run(command) {
          phases.push(command.phase_id);
          if (command.phase_id === "provider.seaweed_patch_image_verified") {
            const inspection = structuredClone(image.inspection);
            if (mutation === "stale-label") inspection.labels["org.opencontainers.image.revision"] = "f".repeat(40);
            return { exitCode: 0, stdout: `${JSON.stringify(inspection)}\n` };
          }
          if (command.phase_id === "provider.seaweed_rebuilt_binary_verified") return { exitCode: 0, stdout: `${image.binarySHA256}  /usr/bin/weed\n` };
          if (command.phase_id === "provider.seaweed_runtime_image_recorded") return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command))}\n` };
          if (command.phase_id === "provider.seaweed_runtime_binary_verified") return { exitCode: 0, stdout: `${mutation === "binary-mismatch" ? "e".repeat(64) : image.binarySHA256}  /usr/bin/weed\n` };
          return { exitCode: 0, stdout: "" };
        },
      });
      assert.equal(report.ok, false);
      assert.ok(report.failed_rule_ids.includes("provider.seaweed_patch_verified"));
      assert.equal(phases.includes("provider.integration_suite"), false);
      assert.equal(report.seaweed_patch.rebuilt_image_id, mutation === "stale-label" ? null : image.imageID);
    } finally {
      fixture.cleanup();
    }
  }
});

test("capability runner rejects wrong instance or frozen authority before Docker", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  for (const mutation of ["wrong-instance", "authority-drift"]) {
    const fixture = await preparedSyntheticStack();
    let calls = 0;
    try {
      if (mutation === "wrong-instance") {
        const stack = JSON.parse(readFileSync(fixture.stackReportFile, "utf8"));
        stack.synthetic_instance_id = `syn-${"f".repeat(32)}`;
        writeFileSync(fixture.stackReportFile, `${JSON.stringify(stack)}\n`);
      } else {
        const snapshot = join(fixture.secretsRoot, "synthetic-compose-merged.snapshot.json");
        chmodSync(snapshot, 0o600);
        writeFileSync(snapshot, "{}\n");
      }
      assert.throws(() => capabilities.executeSyntheticCapabilities({
        composePath: compose,
        composePaths: [compose, testCompose],
        secretsRoot: fixture.secretsRoot,
        stackReportFile: fixture.stackReportFile,
        reportFile: fixture.capabilityReportFile,
        repoRoot,
      }, { run() { calls += 1; return { exitCode: 0, stdout: "" }; } }));
      assert.equal(calls, 0);
      assert.equal(existsSync(fixture.capabilityReportFile), false);
    } finally {
      fixture.cleanup();
    }
  }
});

test("capability runner always unpauses OpenBao and reports the bounded failure", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  const fixture = await preparedSyntheticStack();
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const image = seaweedImageFixture(seaweedPatch);
  const phases = [];
  try {
    const report = capabilities.executeSyntheticCapabilities({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot: fixture.secretsRoot,
      stackReportFile: fixture.stackReportFile,
      reportFile: fixture.capabilityReportFile,
      repoRoot,
    }, {
      now: monotonicClock(),
      run(command) {
        phases.push(command.phase_id);
        if (command.phase_id === "provider.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${JSON.stringify(image.inspection)}\n` };
        if (command.phase_id === "provider.seaweed_rebuilt_binary_verified" || command.phase_id === "provider.seaweed_runtime_binary_verified") return { exitCode: 0, stdout: `${image.binarySHA256}  /usr/bin/weed\n` };
        if (command.phase_id === "provider.seaweed_runtime_image_recorded") return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command))}\n` };
        if (command.phase_id.endsWith("_pass_verified")) return { exitCode: 0, stdout: providerIntegrationProofEvent(command.phase_id) };
        return { exitCode: command.phase_id === "provider.kms_outage_checked" ? 7 : 0, stdout: "credential=must-not-escape" };
      },
    });
    assert.equal(report.ok, false);
    assert.ok(report.failed_rule_ids.includes("provider.kms_outage_fail_closed"));
    assert.deepEqual(phases.slice(5, 13), [
      "provider.integration_suite", "provider.s3_integration_pass_verified", "provider.ready_stock_sheet_pass_verified",
      "provider.public_boundary_pass_verified", "provider.kms_fixture_prepared", "provider.openbao_paused",
      "provider.kms_outage_checked", "provider.openbao_unpaused",
    ]);
    assert.equal(phases.includes("provider.kms_recovery_checked"), false);
    assert.equal(JSON.stringify(report).includes("must-not-escape"), false);
  } finally {
    fixture.cleanup();
  }
});

test("capability runner always stops the bounded drain process after a slow-upload failure", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  const fixture = await preparedSyntheticStack();
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const image = seaweedImageFixture(seaweedPatch);
  const phases = [];
  try {
    const report = capabilities.executeSyntheticCapabilities({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot: fixture.secretsRoot,
      stackReportFile: fixture.stackReportFile,
      reportFile: fixture.capabilityReportFile,
      repoRoot,
    }, {
      now: monotonicClock(),
      run(command) {
        phases.push(command.phase_id);
        if (command.phase_id === "provider.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${JSON.stringify(image.inspection)}\n` };
        if (command.phase_id === "provider.seaweed_rebuilt_binary_verified" || command.phase_id === "provider.seaweed_runtime_binary_verified") return { exitCode: 0, stdout: `${image.binarySHA256}  /usr/bin/weed\n` };
        if (command.phase_id === "provider.seaweed_runtime_image_recorded") return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command))}\n` };
        if (command.phase_id.endsWith("_pass_verified")) return { exitCode: 0, stdout: providerIntegrationProofEvent(command.phase_id) };
        return { exitCode: command.phase_id === "provider.slow_upload_checked" ? 9 : 0, stdout: "raw-child-output" };
      },
    });
    assert.equal(report.ok, false);
    assert.ok(report.failed_rule_ids.includes("provider.slow_upload_drained"));
    assert.deepEqual(phases.slice(-3), ["provider.slow_ingress_started", "provider.slow_upload_checked", "provider.slow_ingress_stopped"]);
    assert.equal(JSON.stringify(report).includes("raw-child-output"), false);
  } finally {
    fixture.cleanup();
  }
});

test("capability report refuses overwrite and CLI accepts only the exact typed argument contract", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  const fixture = await preparedSyntheticStack();
  try {
    writeFileSync(fixture.capabilityReportFile, "{}\n");
    assert.throws(() => capabilities.executeSyntheticCapabilities({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot: fixture.secretsRoot,
      stackReportFile: fixture.stackReportFile,
      reportFile: fixture.capabilityReportFile,
      repoRoot,
    }, { run() { throw new Error("Docker must not run"); } }));

    const incomplete = runCLI([
      "test-capabilities", "--compose", compose, "--test-compose", testCompose,
      "--secrets-root", fixture.secretsRoot, "--stack-report-file", fixture.stackReportFile,
    ]);
    assert.equal(incomplete.status, 1);
    assert.equal(JSON.parse(incomplete.stdout).failed_phase_ids[0], "cli.arguments");
  } finally {
    fixture.cleanup();
  }
});

async function preparedSyntheticStack() {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const artifacts = await import("./upload-rc-artifacts.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const image = seaweedImageFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-capabilities-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const stackReportFile = join(artifactRoot, "rc-stack-report.json");
  const capabilityReportFile = join(artifactRoot, "provider-capabilities.json");
  mkdirSync(secretsRoot, { mode: 0o700 });
  mkdirSync(artifactRoot, { mode: 0o700 });
  const up = synthetic.executeSyntheticTestUp({
    composePath: compose,
    composePaths: [compose, testCompose],
    secretsRoot,
    reportFile: stackReportFile,
    repoRoot,
  }, {
    run(command) {
      if (command.phase_id === "synthetic.openbao_initialized") {
        return { exitCode: 0, stdout: JSON.stringify({ unseal_keys_b64: ["synthetic-unseal-share"], root_token: "synthetic-root-token" }) };
      }
      if (command.phase_id === "synthetic.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${JSON.stringify(image.inspection)}\n` };
      if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified" || command.phase_id === "synthetic.seaweed_runtime_image_verified") {
        return { exitCode: 0, stdout: `${image.imageID}\n` };
      }
      return { exitCode: 0, stdout: "" };
    },
    provisionOpenBao(options) {
      writeFileSync(options.runtimeTokenPath, "SYNTHETIC_runtime_token_sentinel_value\n", { mode: 0o600 });
      return { schema_version: "v2-029.operator.v1", command: "provision-openbao", ok: true, failed_phase_ids: [], phases: [{ phase_id: "openbao.runtime_token_written", ok: true, exit_code: 0 }] };
    },
  });
  assert.equal(up.ok, true);
  assert.deepEqual(up.phases.map((phase) => phase.phase_id), artifacts.testUpPhases);
  const instanceID = JSON.parse(readFileSync(join(secretsRoot, "synthetic-fixture.json"), "utf8")).synthetic_instance_id;
  return { parent, secretsRoot, artifactRoot, stackReportFile, capabilityReportFile, instanceID, cleanup: () => rmSync(parent, { recursive: true, force: true }) };
}

function seaweedImageFixture(seaweedPatch) {
  const provenance = seaweedPatch.verifySeaweedPatchProvenance(repoRoot);
  const imageID = `sha256:${"a".repeat(64)}`;
  return {
    provenance,
    imageID,
    runningImageID: `sha256:${"b".repeat(64)}`,
    binarySHA256: "d".repeat(64),
    inspection: {
      image_id: imageID,
      architecture: "amd64",
      os: "linux",
      labels: { ...seaweedPatch.expectedSeaweedPatchImageLabels(provenance) },
    },
  };
}

function runtimeInspectionForCommand(image, command) {
  const projectIndex = command.argv.indexOf("--project-name");
  assert.ok(projectIndex >= 0);
  const project = command.argv[projectIndex + 1];
  return {
    ID: "c".repeat(12),
    Image: image.runningImageID,
    Project: project,
    Service: "seaweed",
    State: "running",
    Health: "healthy",
    Name: `${project}-seaweed-1`,
  };
}

function monotonicClock() {
  const values = [new Date("2026-07-14T00:00:00.000Z"), new Date("2026-07-14T00:01:00.000Z")];
  return () => values.shift() ?? new Date("2026-07-14T00:01:00.000Z");
}

function runCLI(args) {
  return spawnSync(process.execPath, ["--experimental-strip-types", cli, ...args], {
    cwd: repoRoot,
    encoding: "utf8",
    env: { PATH: process.env.PATH, PATHEXT: process.env.PATHEXT, SYSTEMROOT: process.env.SYSTEMROOT, WINDIR: process.env.WINDIR },
  });
}
