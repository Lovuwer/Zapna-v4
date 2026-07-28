import assert from "node:assert/strict";
import { createHash } from "node:crypto";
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
  ["provider.fresh_produce_end_to_end_pass_verified", "github.com/zapna/core/cmd/core", "TestFreshProduceSheetPostgresS3EndToEndIntegration"],
  ["provider.validation_contract_pass_verified", "github.com/zapna/core/internal/uploads", "TestValidationCreationInputEnforcesKindTypeSizeChecksumFilenameAndScope"],
  ["provider.reference_key_rotation_pass_verified", "github.com/zapna/core/internal/uploads", "TestStorageReferenceKeyRotationAndConfigurationValidation"],
  ["provider.clamd_clean_eicar_limit_outage_pass_verified", "github.com/zapna/core/internal/uploads", "TestClamdIntegrationCleanEICARLimitAndOutage"],
  ["provider.clamd_archive_limit_pass_verified", "github.com/zapna/core/internal/uploads", "TestClamdIntegrationArchiveLimitsFailClosed"],
  ["provider.clamd_freshness_fault_matrix_pass_verified", "github.com/zapna/core/internal/uploads", "TestClamdSignatureFreshnessRealProviderFaultMatrixIntegration"],
  ["provider.image_metadata_stripping_pass_verified", "github.com/zapna/core/internal/uploads", "TestImageProcessingCreatesExactBoundedMetadataFreeVariants"],
  ["provider.metadata_safe_projection_pass_verified", "github.com/zapna/core/internal/uploads", "TestUploadMetadataShapesOnlySafeProjection"],
  ["provider.worker_lease_recovery_pass_verified", "github.com/zapna/core/internal/uploads", "TestV2029UploadWorkerLeaseAndUploadProcessConcurrent"],
  ["provider.create_guard_pass_verified", "github.com/zapna/core/internal/uploads", "TestUploadCreateHandlersMapValidationGuardProviderAndKeyReuse"],
  ["provider.finalize_guard_pass_verified", "github.com/zapna/core/internal/uploads", "TestUploadFinalizeFailsClosedOnGuardOrProviderTruthMismatch"],
  ["provider.readiness_pause_pass_verified", "github.com/zapna/core/internal/uploads", "TestUploadReadinessPreservesExistingReadyRecoveryDuringEmergencyPause"],
  ["provider.quarantine_guard_pass_verified", "github.com/zapna/core/internal/uploads", "TestPolicyGuardsCannotBypassFoundationOrQuarantineInvariants"],
  ["provider.worker_audit_rollback_pass_verified", "github.com/zapna/core/internal/jobs", "TestWorkerUnitRollsBackTenantWorkWhenSuccessAuditFails"],
];

const providerFaultTests = new Map([
  ["provider.kms_fixture_prepared", ["github.com/zapna/core/internal/uploads", "TestS3StorageKMSFixturePrepareIntegration"]],
  ["provider.kms_outage_checked", ["github.com/zapna/core/internal/uploads", "TestS3StorageKMSUnavailableIntegration"]],
  ["provider.kms_recovery_checked", ["github.com/zapna/core/internal/uploads", "TestS3StorageKMSRecoveryIntegration"]],
  ["provider.slow_upload_checked", ["github.com/zapna/core/internal/uploads", "TestStorageIngressSlowUploadDrainIntegration"]],
]);

function providerIntegrationProofStream(skippedPhaseID) {
  return requiredProviderIntegrationTests.map(([phaseID, Package, Test]) =>
    providerTestTerminalEvent(Package, Test, phaseID === skippedPhaseID ? "skip" : "pass").trim()
  ).join("\n") + "\n";
}

test("capability runner derives per-test proof from one JSON run and binds the running container to stack-up proof", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  assert.equal(typeof capabilities.executeProviderCapabilities, "function");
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
        const composeFileIndex = command.argv.indexOf("-f");
        calls.push({
          ...command,
          composeSource: composeFileIndex === -1 ? undefined : readFileSync(command.argv[composeFileIndex + 1], "utf8"),
        });
        if (isRuntimeProofPhase(command.phase_id) || command.phase_id === "provider.integration_suite" ||
          providerFaultTests.has(command.phase_id)) {
          return successfulCapabilityCommand(command, image);
        }
        return { exitCode: 0, stdout: "SYNTHETIC_secret_child_output_must_not_escape" };
      },
    });

    assert.equal(report.ok, true);
    assert.deepEqual(Object.keys(report).sort(), [
      "checks", "command_exits", "failed_rule_ids", "finished_at", "image_digests", "ok",
      "schema_version", "seaweed_patch", "started_at", "synthetic_authority_proof", "synthetic_instance_id",
    ]);
    assert.equal(report.schema_version, "v2-029.provider-capabilities.v1");
    assert.equal(report.synthetic_instance_id, fixture.instanceID);
    assert.deepEqual(report.synthetic_authority_proof, fixture.authorityProof);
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
      "provider.seaweed_runtime_container_recorded",
      "provider.seaweed_runtime_image_verified",
      "provider.seaweed_patch_image_verified",
      "provider.seaweed_runtime_binary_verified",
      "provider.integration_suite",
      "provider.s3_integration_pass_verified",
      "provider.ready_stock_sheet_pass_verified",
      "provider.public_boundary_pass_verified",
      "provider.fresh_produce_end_to_end_pass_verified",
      "provider.validation_contract_pass_verified",
      "provider.reference_key_rotation_pass_verified",
      "provider.clamd_clean_eicar_limit_outage_pass_verified",
      "provider.clamd_archive_limit_pass_verified",
      "provider.clamd_freshness_fault_matrix_pass_verified",
      "provider.image_metadata_stripping_pass_verified",
      "provider.metadata_safe_projection_pass_verified",
      "provider.worker_lease_recovery_pass_verified",
      "provider.create_guard_pass_verified",
      "provider.finalize_guard_pass_verified",
      "provider.readiness_pause_pass_verified",
      "provider.quarantine_guard_pass_verified",
      "provider.worker_audit_rollback_pass_verified",
      "provider.post_integration_runtime_container_verified",
      "provider.post_integration_runtime_image_verified",
      "provider.post_integration_runtime_labels_verified",
      "provider.post_integration_runtime_binary_verified",
      "provider.kms_fixture_prepared",
      "provider.openbao_paused",
      "provider.kms_outage_checked",
      "provider.openbao_unpaused",
      "provider.kms_recovery_checked",
      "provider.post_kms_runtime_container_verified",
      "provider.post_kms_runtime_image_verified",
      "provider.post_kms_runtime_labels_verified",
      "provider.post_kms_runtime_binary_verified",
      "provider.slow_ingress_started",
      "provider.slow_upload_checked",
      "provider.slow_ingress_stopped",
      "provider.final_runtime_container_verified",
      "provider.final_runtime_image_verified",
      "provider.final_runtime_labels_verified",
      "provider.final_runtime_binary_verified",
    ]);
    assert.ok(report.command_exits.every((entry) => entry.exit_code === 0));
    assert.equal(calls.length, 25);
    const frozen = join(fixture.secretsRoot, "synthetic-compose-merged.snapshot.json");
    const frozenSource = readFileSync(frozen, "utf8");
    for (const command of calls) {
      assert.equal(command.executable, "docker");
      assert.equal(command.argv.includes(compose), false);
      assert.equal(command.argv.includes(testCompose), false);
      if (command.argv.includes("compose")) {
        const composeFileIndex = command.argv.indexOf("-f");
        assert.notEqual(composeFileIndex, -1, command.phase_id);
        const materializedPath = command.argv[composeFileIndex + 1];
        assert.notEqual(materializedPath, frozen, command.phase_id);
        assert.equal(command.composeSource, frozenSource, command.phase_id);
        assert.equal(existsSync(materializedPath), false, command.phase_id);
      }
      assert.equal(command.environment.UNRELATED_CALLER_SECRET, undefined);
      assert.equal(command.environment.AWS_SECRET_ACCESS_KEY, undefined);
      assert.equal(command.environment.ZAPNA_V2_029_TEST_SECRETS_ROOT, fixture.secretsRoot);
    }
    assert.deepEqual(calls[0].argv.slice(-5), ["ps", "--no-trunc", "--format", "json", "seaweed"]);
    assert.deepEqual(calls[1].argv, ["container", "inspect", "--format", seaweedPatch.uploadRCSeaweedContainerInspectFormat, image.containerID]);
    assert.deepEqual(calls[2].argv.slice(-2), [seaweedPatch.uploadRCSeaweedImageInspectFormat, image.runningImageID]);
    assert.deepEqual(calls[3].argv, ["exec", image.containerID, "sha256sum", "/usr/bin/weed"]);
    assert.equal(calls.some((command) => command.argv.includes("build")), false);
    assert.equal(calls.some((command) => command.argv[0] === "run"), false);
    assert.deepEqual(calls[4].argv.slice(-10), [
      "core-test", "./internal/uploads", "./internal/jobs", "./cmd/core", "-run",
      requiredProviderIntegrationTests.map(([, , testName]) => testName).join("|"),
      "-count=1", "-timeout=12m", "-failfast", "-json",
    ]);
    assert.equal(calls.filter((command) => command.phase_id === "provider.integration_suite").length, 1);
    assert.equal(calls.some((command) => command.phase_id.endsWith("_pass_verified")), false);
    const phaseIndex = (phaseID) => calls.findIndex((command) => command.phase_id === phaseID);
    assert.deepEqual(calls[phaseIndex("provider.openbao_paused")].argv.slice(-2), ["pause", "openbao"]);
    assert.deepEqual(calls[phaseIndex("provider.openbao_unpaused")].argv.slice(-2), ["unpause", "openbao"]);
    assert.deepEqual(calls[phaseIndex("provider.slow_ingress_started")].argv.slice(-10), [
      "exec", "-d", "-e", "ZAPNA_STORAGE_PORT=18333", "-e", "ZAPNA_STORAGE_DRAIN_PORT=19443", "-e",
      "ZAPNA_STORAGE_REQUEST_BODY_TIMEOUT=2s", "storage-ingress", "/usr/local/bin/start-drain-test.sh",
    ]);
    assert.deepEqual(calls[phaseIndex("provider.slow_ingress_stopped")].argv.slice(-4), ["exec", "-T", "storage-ingress", "/usr/local/bin/stop-drain-test.sh"]);
    for (const phaseID of [
      "provider.kms_fixture_prepared", "provider.openbao_paused", "provider.kms_outage_checked",
      "provider.openbao_unpaused", "provider.kms_recovery_checked", "provider.slow_ingress_started",
      "provider.slow_upload_checked", "provider.slow_ingress_stopped",
    ]) {
      assert.equal(calls.filter((command) => command.phase_id === phaseID).length, 1, phaseID);
    }
    for (const phaseID of providerFaultTests.keys()) {
      assert.ok(calls[phaseIndex(phaseID)].argv.includes("-json"), phaseID);
    }
    const kmsOutage = calls[phaseIndex("provider.kms_outage_checked")];
    assert.ok(kmsOutage.argv.includes("ZAPNA_TEST_KMS_OUTAGE=1"));
    assert.ok(phaseIndex("provider.openbao_paused") < phaseIndex("provider.kms_outage_checked"));
    assert.ok(phaseIndex("provider.kms_outage_checked") < phaseIndex("provider.openbao_unpaused"));
    const slowUpload = calls[phaseIndex("provider.slow_upload_checked")];
    assert.ok(slowUpload.argv.includes("ZAPNA_TEST_STORAGE_DRAIN_ENDPOINT=https://storage-ingress:18333"));
    assert.ok(slowUpload.argv.includes("ZAPNA_TEST_STORAGE_DRAIN_BOUND=2s"));
    assert.ok(phaseIndex("provider.slow_ingress_started") < phaseIndex("provider.slow_upload_checked"));
    assert.ok(phaseIndex("provider.slow_upload_checked") < phaseIndex("provider.slow_ingress_stopped"));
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

test("shared capability executor exports a release-adapter result without synthetic report fields", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  assert.equal(typeof capabilities.executeProviderCapabilities, "function");
  const image = seaweedImageFixture(seaweedPatch);
  const projectName = "zapna-v2-029-release";
  const containerName = "zapna-v2-029-release-seaweed-1";
  const result = capabilities.executeProviderCapabilities({
    projectName,
    containerName,
    expectedContainerID: image.containerID,
    expectedBuiltImageID: image.imageID,
    expectedRunningImageID: image.runningImageID,
    expectedBinarySHA256: image.binarySHA256,
    imageDigests: [`docker.io/library/postgres:16.8-alpine@sha256:${"a".repeat(64)}`],
    environment: {},
    composeCommand(phaseID, _profiles, tail) {
      return { phase_id: phaseID, executable: "docker", argv: ["compose", ...tail], environment: {} };
    },
  }, image.provenance, {
    now: monotonicClock(),
    run(command) {
      if (command.phase_id === "provider.seaweed_runtime_container_recorded") {
        return { exitCode: 0, stdout: `${JSON.stringify({
          ID: "e".repeat(64), Project: projectName, Service: "seaweed",
          State: "running", Health: "healthy", Name: containerName,
        })}\n` };
      }
      throw new Error("trusted runtime mismatch must stop before other commands");
    },
  });
  assert.equal(result.ok, false);
  assert.deepEqual(Object.keys(result).sort(), [
    "checks", "command_exits", "failed_rule_ids", "finished_at", "image_digests", "ok",
    "seaweed_patch", "started_at",
  ]);
  assert.equal("schema_version" in result, false);
  assert.equal("synthetic_instance_id" in result, false);
  assert.equal("synthetic_authority_proof" in result, false);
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
        if (command.phase_id === "provider.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${JSON.stringify(image.runningInspection)}\n` };
        if (command.phase_id === "provider.seaweed_runtime_binary_verified") return { exitCode: 0, stdout: `${image.binarySHA256}  /usr/bin/weed\n` };
        if (command.phase_id === "provider.seaweed_runtime_container_recorded") return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command))}\n` };
        if (command.phase_id === "provider.seaweed_runtime_image_verified") return { exitCode: 0, stdout: `${JSON.stringify({ container_id: image.containerID, image_id: image.runningImageID })}\n` };
        if (command.phase_id === "provider.integration_suite") return { exitCode: 0, stdout: providerIntegrationProofStream("provider.ready_stock_sheet_pass_verified") };
        return { exitCode: 0, stdout: "" };
      },
    });
    assert.equal(report.ok, false);
    assert.ok(report.failed_rule_ids.includes("provider.presigned_constraints"));
    assert.equal(report.command_exits.find((entry) => entry.command_id === "provider.integration_suite")?.exit_code, 0);
    assert.equal(report.command_exits.find((entry) => entry.command_id === "provider.ready_stock_sheet_pass_verified")?.exit_code, 1);
    assert.equal(report.command_exits.find((entry) => entry.command_id === "provider.public_boundary_pass_verified")?.exit_code, 0);
    assert.equal(phases.filter((phase) => phase === "provider.integration_suite").length, 1);
    assert.equal(phases.some((phase) => phase.endsWith("_pass_verified")), false);
    assert.equal(phases.includes("provider.kms_fixture_prepared"), false);
  } finally {
    fixture.cleanup();
  }
});

test("capability runner rejects green KMS and slow-drain commands without an exact terminal pass event", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const image = seaweedImageFixture(seaweedPatch);
  for (const [failedPhase, [Package, Test]] of providerFaultTests) {
    const result = capabilities.executeProviderCapabilities(releaseRuntimeAdapter(image), image.provenance, {
      now: monotonicClock(),
      run(command) {
        if (command.phase_id === failedPhase) {
          return { exitCode: 0, stdout: providerTestTerminalEvent(Package, Test, "skip") };
        }
        return successfulCapabilityCommand(command, image);
      },
    });

    assert.equal(result.ok, false, failedPhase);
    assert.equal(
      result.checks.find((check) => check.rule_id === "provider.lifecycle_provenance")?.ok,
      false,
      failedPhase,
    );
    assert.equal(
      result.command_exits.find((entry) => entry.command_id === failedPhase)?.exit_code,
      1,
      failedPhase,
    );
  }
});

test("capability runner fails before provider tests on binary, container, image, or provenance mismatch", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  for (const mutation of ["stale-label", "binary-mismatch", "container-replacement", "image-mismatch"]) {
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
            const inspection = structuredClone(image.runningInspection);
            if (mutation === "stale-label") inspection.labels["org.opencontainers.image.revision"] = "f".repeat(40);
            return { exitCode: 0, stdout: `${JSON.stringify(inspection)}\n` };
          }
          if (command.phase_id === "provider.seaweed_runtime_container_recorded") {
            return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command, {
              containerID: mutation === "container-replacement" ? "e".repeat(64) : image.containerID,
            }))}\n` };
          }
          if (command.phase_id === "provider.seaweed_runtime_image_verified") {
            return { exitCode: 0, stdout: `${JSON.stringify({
              container_id: image.containerID,
              image_id: mutation === "image-mismatch" ? `sha256:${"e".repeat(64)}` : image.runningImageID,
            })}\n` };
          }
          if (command.phase_id === "provider.seaweed_runtime_binary_verified") {
            return { exitCode: 0, stdout: `${mutation === "binary-mismatch" ? "e".repeat(64) : image.binarySHA256}  /usr/bin/weed\n` };
          }
          return { exitCode: 0, stdout: "" };
        },
      });
      assert.equal(report.ok, false);
      assert.ok(report.failed_rule_ids.includes("provider.seaweed_patch_verified"));
      assert.equal(phases.includes("provider.integration_suite"), false);
      assert.equal(report.seaweed_patch.rebuilt_image_id, image.imageID);
    } finally {
      fixture.cleanup();
    }
  }
});

test("shared runtime proof catches replacement after integration, KMS recovery, or slow drain", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const image = seaweedImageFixture(seaweedPatch);
  const boundaries = {
    integration: "provider.post_integration_runtime_container_verified",
    kms: "provider.post_kms_runtime_container_verified",
    drain: "provider.final_runtime_container_verified",
  };

  for (const [replacementPoint, expectedBoundary] of Object.entries(boundaries)) {
    const phases = [];
    let replaced = false;
    const result = capabilities.executeProviderCapabilities(releaseRuntimeAdapter(image), image.provenance, {
      now: monotonicClock(),
      run(command) {
        phases.push(command.phase_id);
        if (command.phase_id === "provider.integration_suite") {
          if (replacementPoint === "integration") replaced = true;
          return { exitCode: 0, stdout: providerIntegrationProofStream() };
        }
        if (command.phase_id === "provider.kms_recovery_checked" && replacementPoint === "kms") replaced = true;
        if (command.phase_id === "provider.slow_upload_checked" && replacementPoint === "drain") replaced = true;
        return successfulCapabilityCommand(command, image, { replaced });
      },
    });

    assert.equal(result.ok, false, replacementPoint);
    assert.ok(result.failed_rule_ids.includes("provider.seaweed_patch_verified"), replacementPoint);
    assert.ok(phases.includes(expectedBoundary), replacementPoint);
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

test("capability runner rejects coordinated Compose authority replacement before Docker", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts");
  const fixture = await preparedSyntheticStack();
  let calls = 0;
  try {
    coordinatedReplaceAuthority(fixture.secretsRoot, fixture.instanceID);
    assert.throws(() => capabilities.executeSyntheticCapabilities({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot: fixture.secretsRoot,
      stackReportFile: fixture.stackReportFile,
      reportFile: fixture.capabilityReportFile,
      repoRoot,
    }, { run() { calls += 1; return { exitCode: 0, stdout: "" }; } }), /authority|evidence/i);
    assert.equal(calls, 0);
    assert.equal(existsSync(fixture.capabilityReportFile), false);
  } finally {
    fixture.cleanup();
  }
});

test("capability runner revalidates marker and secret authority after every Docker command", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const image = seaweedImageFixture(seaweedPatch);
  for (const mutation of ["marker", "secret"]) {
    const fixture = await preparedSyntheticStack();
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
          const result = successfulCapabilityCommand(command, image);
          if (phases.length === 1) mutateFixtureAuthority(fixture.secretsRoot, mutation);
          return result;
        },
      });
      assert.equal(report.ok, false, mutation);
      assert.deepEqual(phases, ["provider.seaweed_runtime_container_recorded"], mutation);
      assert.equal(report.command_exits[0].exit_code, 1, mutation);
    } finally {
      fixture.cleanup();
    }
  }
});

test("capability runner revalidates secret authority after the final Docker command", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const fixture = await preparedSyntheticStack();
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
        const result = successfulCapabilityCommand(command, image);
        if (command.phase_id === "provider.final_runtime_binary_verified") {
          mutateFixtureAuthority(fixture.secretsRoot, "secret");
        }
        return result;
      },
    });
    assert.equal(report.ok, false);
    assert.equal(
      report.command_exits.find((entry) => entry.command_id === "provider.final_runtime_binary_verified")?.exit_code,
      1,
    );
  } finally {
    fixture.cleanup();
  }
});

test("capability runner always attempts KMS recovery after outage or unpause failure", async () => {
  const capabilities = await import("./upload-rc-capabilities.ts").catch(() => ({}));
  assert.equal(typeof capabilities.executeSyntheticCapabilities, "function");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  for (const failedPhase of ["provider.kms_outage_checked", "provider.openbao_unpaused"]) {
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
          if (command.phase_id === failedPhase) return { exitCode: 7, stdout: "credential=must-not-escape" };
          return successfulCapabilityCommand(command, image);
        },
      });
      assert.equal(report.ok, false, failedPhase);
      assert.ok(phases.includes("provider.kms_recovery_checked"), failedPhase);
      assert.ok(phases.indexOf("provider.openbao_unpaused") < phases.indexOf("provider.kms_recovery_checked"), failedPhase);
      assert.equal(phases.filter((phase) => phase === "provider.kms_recovery_checked").length, 1, failedPhase);
      assert.equal(JSON.stringify(report).includes("must-not-escape"), false);
    } finally {
      fixture.cleanup();
    }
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
        if (command.phase_id === "provider.slow_upload_checked") return { exitCode: 9, stdout: "raw-child-output" };
        return successfulCapabilityCommand(command, image);
      },
    });
    assert.equal(report.ok, false);
    assert.ok(report.failed_rule_ids.includes("provider.slow_upload_drained"));
    const slowStart = phases.indexOf("provider.slow_ingress_started");
    assert.deepEqual(phases.slice(slowStart, slowStart + 3), [
      "provider.slow_ingress_started", "provider.slow_upload_checked", "provider.slow_ingress_stopped",
    ]);
    assert.ok(phases.indexOf("provider.final_runtime_container_verified") > phases.indexOf("provider.slow_ingress_stopped"));
    assert.equal(phases.filter((phase) => phase === "provider.slow_upload_checked").length, 1);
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
      if (command.phase_id === "synthetic.seaweed_built_binary_verified" || command.phase_id === "synthetic.seaweed_runtime_binary_verified") {
        return { exitCode: 0, stdout: `${image.binarySHA256}  /usr/bin/weed\n` };
      }
      if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
        return { exitCode: 0, stdout: `${image.imageID}\n` };
      }
      if (command.phase_id === "synthetic.seaweed_runtime_container_recorded") {
        return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command))}\n` };
      }
      if (command.phase_id === "synthetic.seaweed_runtime_image_verified") {
        return { exitCode: 0, stdout: `${JSON.stringify({ container_id: image.containerID, image_id: image.runningImageID })}\n` };
      }
      if (command.phase_id === "synthetic.seaweed_runtime_labels_verified") {
        return { exitCode: 0, stdout: `${JSON.stringify(image.runningInspection)}\n` };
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
  const retainedUp = JSON.parse(readFileSync(stackReportFile, "utf8"));
  const instanceID = JSON.parse(readFileSync(join(secretsRoot, "synthetic-fixture.json"), "utf8")).synthetic_instance_id;
  return {
    parent, secretsRoot, artifactRoot, stackReportFile, capabilityReportFile, instanceID,
    authorityProof: retainedUp.synthetic_authority_proof,
    cleanup: () => rmSync(parent, { recursive: true, force: true }),
  };
}

function seaweedImageFixture(seaweedPatch) {
  const provenance = seaweedPatch.verifySeaweedPatchProvenance(repoRoot);
  const imageID = `sha256:${"a".repeat(64)}`;
  const runningImageID = `sha256:${"b".repeat(64)}`;
  const labels = { ...seaweedPatch.expectedSeaweedPatchImageLabels(provenance) };
  return {
    provenance,
    imageID,
    containerID: "c".repeat(64),
    runningImageID,
    binarySHA256: "d".repeat(64),
    inspection: {
      image_id: imageID,
      architecture: "amd64",
      os: "linux",
      labels,
    },
    runningInspection: { image_id: runningImageID, architecture: "amd64", os: "linux", labels },
  };
}

function runtimeInspectionForCommand(image, command, overrides = {}) {
  const projectIndex = command.argv.indexOf("--project-name");
  assert.ok(projectIndex >= 0);
  const project = command.argv[projectIndex + 1];
  return {
    ID: overrides.containerID ?? image.containerID,
    Project: project,
    Service: "seaweed",
    State: "running",
    Health: "healthy",
    Name: `${project}-seaweed-1`,
  };
}

function releaseRuntimeAdapter(image) {
  const projectName = "zapna-v2-029-release";
  return {
    projectName,
    containerName: `${projectName}-seaweed-1`,
    expectedContainerID: image.containerID,
    expectedBuiltImageID: image.imageID,
    expectedRunningImageID: image.runningImageID,
    expectedBinarySHA256: image.binarySHA256,
    imageDigests: [`docker.io/library/postgres:16.8-alpine@sha256:${"a".repeat(64)}`],
    environment: {},
    composeCommand(phaseID, _profiles, tail) {
      return { phase_id: phaseID, executable: "docker", argv: ["compose", "--project-name", projectName, ...tail], environment: {} };
    },
  };
}

function successfulCapabilityCommand(command, image, { replaced = false } = {}) {
  if (command.phase_id.endsWith("runtime_container_verified") ||
    command.phase_id === "provider.seaweed_runtime_container_recorded") {
    return { exitCode: 0, stdout: `${JSON.stringify(runtimeInspectionForCommand(image, command, {
      containerID: replaced ? "e".repeat(64) : image.containerID,
    }))}\n` };
  }
  if (command.phase_id.endsWith("runtime_image_verified") ||
    command.phase_id === "provider.seaweed_runtime_image_verified") {
    return { exitCode: 0, stdout: `${JSON.stringify({
      container_id: image.containerID,
      image_id: image.runningImageID,
    })}\n` };
  }
  if (command.phase_id.endsWith("runtime_labels_verified") ||
    command.phase_id === "provider.seaweed_patch_image_verified") {
    return { exitCode: 0, stdout: `${JSON.stringify(image.runningInspection)}\n` };
  }
  if (command.phase_id.endsWith("runtime_binary_verified") ||
    command.phase_id === "provider.seaweed_runtime_binary_verified") {
    return { exitCode: 0, stdout: `${image.binarySHA256}  /usr/bin/weed\n` };
  }
  if (command.phase_id === "provider.integration_suite") {
    return { exitCode: 0, stdout: providerIntegrationProofStream() };
  }
  const faultTest = providerFaultTests.get(command.phase_id);
  if (faultTest !== undefined) {
    return { exitCode: 0, stdout: providerTestTerminalEvent(...faultTest) };
  }
  return { exitCode: 0, stdout: "" };
}

function providerTestTerminalEvent(Package, Test, Action = "pass") {
  return `${JSON.stringify({ Action, Package, Test })}\n`;
}

function isRuntimeProofPhase(phaseID) {
  return phaseID.startsWith("provider.seaweed_runtime_") ||
    phaseID === "provider.seaweed_patch_image_verified" ||
    phaseID.includes("_runtime_");
}

function coordinatedReplaceAuthority(root, instanceID) {
  const basePath = join(root, "synthetic-compose-base.snapshot.json");
  const mergedPath = join(root, "synthetic-compose-merged.snapshot.json");
  const baseSource = reorderedCanonicalJSON(readFileSync(basePath, "utf8"));
  const mergedSource = reorderedCanonicalJSON(readFileSync(mergedPath, "utf8"));
  rewritePrivateAuthority(basePath, baseSource);
  rewritePrivateAuthority(mergedPath, mergedSource);
  rewritePrivateAuthority(join(root, "synthetic-compose-authority.json"), `${JSON.stringify({
    schema_version: "v2-029.synthetic-compose-authority.v1",
    synthetic_instance_id: instanceID,
    base_sha256: createHash("sha256").update(baseSource).digest("hex"),
    merged_sha256: createHash("sha256").update(mergedSource).digest("hex"),
  })}\n`);
}

function mutateFixtureAuthority(root, mutation) {
  if (mutation === "marker") {
    const path = join(root, "synthetic-fixture.json");
    const marker = JSON.parse(readFileSync(path, "utf8"));
    writeFileSync(path, `${JSON.stringify({ ...marker, replaced: true })}\n`);
    return;
  }
  writeFileSync(join(root, "upload_variant_origin_token"), "SYNTHETIC_replaced_origin_authority_value\n");
}

function rewritePrivateAuthority(path, source) {
  chmodSync(path, 0o600);
  writeFileSync(path, source);
  chmodSync(path, 0o400);
}

function reorderedCanonicalJSON(source) {
  return `${JSON.stringify(Object.fromEntries(Object.entries(JSON.parse(source)).reverse()))}\n`;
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
