import { basename, dirname, resolve } from "node:path";

import {
  providerCapabilityCommandIDs,
  providerCapabilityRuleIDs,
  readBoundedJSONArtifact,
  validSyntheticTestUpReport,
} from "./upload-rc-artifacts.ts";
import { canonicalExternalReportPath, canonicalExternalRoot, requireDistinctNonAncestorRoots } from "./upload-rc-external-paths.ts";
import { type FixedCommand, type FixedCommandResult, runFixedCommand } from "./upload-rc-process.ts";
import { writeRefuseOverwriteJSONReport } from "./upload-rc-report.ts";
import {
  requireSeaweedRuntimeProof,
  seaweedPatchEvidence,
  seaweedPatchImageInspectCommand,
  seaweedRuntimeBinaryHashCommand,
  seaweedRuntimeImageInspectCommand,
  type SeaweedPatchEvidence,
  type SeaweedPatchProvenance,
  uploadRCSeaweedPatchedImage,
  verifySeaweedRuntimeComposeOutput,
  verifySeaweedRuntimeImageInspectionOutput,
  verifyWeedBinarySHA256Output,
  verifySeaweedPatchImageInspectionOutput,
  verifySeaweedPatchProvenance,
} from "./upload-rc-seaweed-patch.ts";
import {
  loadSyntheticRuntimeContext,
  syntheticComposeCommand,
  type SyntheticStackOptions,
  validateSyntheticFixtureRoot,
} from "./upload-rc-synthetic.ts";
import { withMaterializedSyntheticComposeCommand, type SyntheticAuthorityProof } from "./upload-rc-synthetic-authority.ts";

const maximumInputReportBytes = 64 * 1024;
const maximumCapabilityReportBytes = 32 * 1024;
const requiredProviderIntegrationTests = [
  { commandID: "provider.s3_integration_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestS3StorageIntegration" },
  { commandID: "provider.ready_stock_sheet_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestReadyStockSheetSourcePostgresS3Integration" },
  { commandID: "provider.public_boundary_pass_verified", packageName: "github.com/zapna/core/cmd/core", testName: "TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres" },
  { commandID: "provider.fresh_produce_end_to_end_pass_verified", packageName: "github.com/zapna/core/cmd/core", testName: "TestFreshProduceSheetPostgresS3EndToEndIntegration" },
  { commandID: "provider.validation_contract_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestValidationCreationInputEnforcesKindTypeSizeChecksumFilenameAndScope" },
  { commandID: "provider.reference_key_rotation_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestStorageReferenceKeyRotationAndConfigurationValidation" },
  { commandID: "provider.clamd_clean_eicar_limit_outage_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestClamdIntegrationCleanEICARLimitAndOutage" },
  { commandID: "provider.clamd_archive_limit_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestClamdIntegrationArchiveLimitsFailClosed" },
  { commandID: "provider.clamd_freshness_fault_matrix_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestClamdSignatureFreshnessRealProviderFaultMatrixIntegration" },
  { commandID: "provider.image_metadata_stripping_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestImageProcessingCreatesExactBoundedMetadataFreeVariants" },
  { commandID: "provider.metadata_safe_projection_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestUploadMetadataShapesOnlySafeProjection" },
  { commandID: "provider.worker_lease_recovery_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestV2029UploadWorkerLeaseAndUploadProcessConcurrent" },
  { commandID: "provider.create_guard_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestUploadCreateHandlersMapValidationGuardProviderAndKeyReuse" },
  { commandID: "provider.finalize_guard_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestUploadFinalizeFailsClosedOnGuardOrProviderTruthMismatch" },
  { commandID: "provider.readiness_pause_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestUploadReadinessPreservesExistingReadyRecoveryDuringEmergencyPause" },
  { commandID: "provider.quarantine_guard_pass_verified", packageName: "github.com/zapna/core/internal/uploads", testName: "TestPolicyGuardsCannotBypassFoundationOrQuarantineInvariants" },
  { commandID: "provider.worker_audit_rollback_pass_verified", packageName: "github.com/zapna/core/internal/jobs", testName: "TestWorkerUnitRollsBackTenantWorkWhenSuccessAuditFails" },
] as const;

export type SyntheticCapabilityOptions = SyntheticStackOptions & {
  stackReportFile: string;
};

export type CapabilityCheck = { rule_id: typeof providerCapabilityRuleIDs[number]; ok: boolean };
export type CapabilityCommandExit = { command_id: typeof providerCapabilityCommandIDs[number]; exit_code: number };

export type ProviderCapabilityReport = {
  schema_version: "v2-029.provider-capabilities.v1";
  synthetic_instance_id: string;
  synthetic_authority_proof: SyntheticAuthorityProof;
} & ProviderCapabilityResult;

export type ProviderCapabilityResult = {
  started_at: string;
  finished_at: string;
  ok: boolean;
  failed_rule_ids: string[];
  checks: CapabilityCheck[];
  seaweed_patch: SeaweedPatchEvidence;
  image_digests: string[];
  command_exits: CapabilityCommandExit[];
};

export type CapabilityDependencies = {
  run: (command: FixedCommand) => FixedCommandResult;
  now: () => Date;
};

export type CapabilityRuntimeAdapter = {
  projectName: string;
  containerName: string;
  expectedContainerID: string;
  expectedBuiltImageID: string;
  expectedRunningImageID: string;
  expectedBinarySHA256: string;
  imageDigests: string[];
  environment: NodeJS.ProcessEnv;
  composeCommand: (phaseID: string, profiles: readonly string[], tail: string[]) => FixedCommand;
  executeCommand?: (command: FixedCommand, run: CapabilityDependencies["run"]) => FixedCommandResult;
};

const defaultDependencies: CapabilityDependencies = {
  run: runFixedCommand,
  now: () => new Date(),
};

export function executeSyntheticCapabilities(
  options: SyntheticCapabilityOptions,
  dependencies: Partial<CapabilityDependencies> = {},
): ProviderCapabilityReport {
  const active = { ...defaultDependencies, ...dependencies };
  const reportTarget = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  const stackReportRoot = canonicalExternalRoot(dirname(options.stackReportFile), options.repoRoot, { mustExist: true });
  const canonicalStackReport = resolve(stackReportRoot, basename(options.stackReportFile));
  if (basename(canonicalStackReport) !== "rc-stack-report.json" || reportTarget.root !== stackReportRoot) {
    throw new Error("synthetic stack evidence authority is invalid");
  }
  const stackReport = validSyntheticTestUpReport(readBoundedJSONArtifact(canonicalStackReport));
  if (stackReport === undefined) throw new Error("synthetic stack evidence is invalid");
  const runtime = loadSyntheticRuntimeContext(options, stackReport.authorityProof);
  requireDistinctNonAncestorRoots(runtime.root, reportTarget.root);
  if (stackReport.instanceID !== runtime.instanceID) {
    throw new Error("synthetic stack evidence instance is invalid");
  }
  const imageDigests = pinnedImageDigests(runtime.authority.mergedComposeJSON);
  const seaweedProvenance = verifySeaweedPatchProvenance(options.repoRoot);
  const validateAuthority = () => validateSyntheticFixtureRoot(
    runtime.root,
    options.repoRoot,
    true,
    stackReport.authorityProof,
  );
  const result = executeProviderCapabilities({
    projectName: runtime.target.projectName,
    containerName: `${runtime.target.projectName}-seaweed-1`,
    expectedContainerID: stackReport.runtimeProof.container_id,
    expectedBuiltImageID: stackReport.runtimeProof.built_image_id,
    expectedRunningImageID: stackReport.runtimeProof.running_image_id,
    expectedBinarySHA256: stackReport.runtimeProof.weed_binary_sha256,
    imageDigests,
    environment: runtime.environment,
    executeCommand: (command, run) => {
      validateAuthority();
      try {
        if (!isComposeCommand(command)) return run(command);
        return withMaterializedSyntheticComposeCommand(runtime.authority, runtime.root, options.repoRoot, command, run);
      } finally {
        validateAuthority();
      }
    },
    composeCommand: (phaseID, profiles, tail) =>
      syntheticComposeCommand(runtime.target, runtime.environment, phaseID, profiles, tail),
  }, seaweedProvenance, active);
  const report: ProviderCapabilityReport = {
    schema_version: "v2-029.provider-capabilities.v1",
    synthetic_instance_id: runtime.instanceID,
    synthetic_authority_proof: { ...stackReport.authorityProof },
    ...result,
  };
  writeRefuseOverwriteJSONReport(reportTarget.path, report, maximumCapabilityReportBytes);
  return report;
}

export function executeProviderCapabilities(
  runtime: CapabilityRuntimeAdapter,
  seaweedProvenance: SeaweedPatchProvenance,
  dependencies: Partial<CapabilityDependencies> = {},
): ProviderCapabilityResult {
  requireSeaweedRuntimeProof({
    container_id: runtime.expectedContainerID,
    built_image_id: runtime.expectedBuiltImageID,
    running_image_id: runtime.expectedRunningImageID,
    weed_binary_sha256: runtime.expectedBinarySHA256,
  });
  const active = { ...defaultDependencies, ...dependencies };
  const startedAt = exactTimestamp(active.now());
  const commandExits: CapabilityCommandExit[] = [];

  const run = (command: FixedCommand, commandID: CapabilityCommandExit["command_id"]): FixedCommandResult => {
    let result: FixedCommandResult;
    try {
      result = runtime.executeCommand === undefined
        ? active.run(command)
        : runtime.executeCommand(command, active.run);
    } catch {
      result = { exitCode: 1, stdout: "" };
    }
    const exitCode = Number.isSafeInteger(result.exitCode) && result.exitCode >= 0 && result.exitCode <= 255 ? result.exitCode : 1;
    commandExits.push({ command_id: commandID, exit_code: exitCode });
    return { exitCode, stdout: typeof result.stdout === "string" && result.stdout.length <= 64 * 1024 ? result.stdout : "" };
  };

  const runVerified = <T>(
    command: FixedCommand,
    commandID: CapabilityCommandExit["command_id"],
    verify: (stdout: string) => T,
  ): { exitCode: number; value?: T } => {
    const before = commandExits.length;
    const result = run(command, commandID);
    if (result.exitCode !== 0) return { exitCode: result.exitCode };
    try {
      return { exitCode: 0, value: verify(result.stdout) };
    } catch {
      commandExits[before] = { command_id: commandID, exit_code: 1 };
      return { exitCode: 1 };
    }
  };

  const verifyRuntime = (ids: {
    container: CapabilityCommandExit["command_id"];
    image: CapabilityCommandExit["command_id"];
    labels: CapabilityCommandExit["command_id"];
    binary: CapabilityCommandExit["command_id"];
  }): { ok: boolean; runningImageID: string | null } => {
    const container = runVerified(
      runtime.composeCommand(ids.container, [], ["ps", "--no-trunc", "--format", "json", "seaweed"]),
      ids.container,
      (stdout) => verifySeaweedRuntimeComposeOutput(stdout, {
        projectName: runtime.projectName,
        containerName: runtime.containerName,
      }),
    );
    if (container.value !== runtime.expectedContainerID) return { ok: false, runningImageID: null };
    const image = runVerified(
      seaweedRuntimeImageInspectCommand(runtime.environment, ids.image, container.value),
      ids.image,
      (stdout) => verifySeaweedRuntimeImageInspectionOutput(stdout, runtime.expectedContainerID, runtime.expectedRunningImageID),
    );
    if (image.value !== runtime.expectedRunningImageID) return { ok: false, runningImageID: image.value ?? null };
    const inspectionCommand = seaweedPatchImageInspectCommand(runtime.environment, ids.labels);
    inspectionCommand.argv[inspectionCommand.argv.length - 1] = runtime.expectedRunningImageID;
    const labels = runVerified(
      inspectionCommand,
      ids.labels,
      (stdout) => verifySeaweedPatchImageInspectionOutput(stdout, seaweedProvenance),
    );
    if (labels.value !== runtime.expectedRunningImageID) return { ok: false, runningImageID: image.value };
    const binary = runVerified(
      seaweedRuntimeBinaryHashCommand(runtime.environment, ids.binary, runtime.expectedContainerID),
      ids.binary,
      verifyWeedBinarySHA256Output,
    );
    return {
      ok: binary.value === runtime.expectedBinarySHA256,
      runningImageID: image.value,
    };
  };

  const initialRuntime = verifyRuntime({
    container: "provider.seaweed_runtime_container_recorded",
    image: "provider.seaweed_runtime_image_verified",
    labels: "provider.seaweed_patch_image_verified",
    binary: "provider.seaweed_runtime_binary_verified",
  });
  let runtimeProofOK = initialRuntime.ok;
  const runningImageID = initialRuntime.runningImageID;

  let integration: FixedCommandResult = { exitCode: 1, stdout: "" };
  if (runtimeProofOK) {
    integration = run(coreTest(runtime, "provider.integration_suite", [
      "./internal/uploads", "./internal/jobs", "./cmd/core", "-run",
      requiredProviderIntegrationTests.map(({ testName }) => testName).join("|"),
      "-count=1", "-timeout=12m", "-failfast", "-json",
    ]), "provider.integration_suite");
  }
  let integrationPassProofsOK = false;
  if (integration.exitCode === 0) {
    integrationPassProofsOK = true;
    for (const requiredTest of requiredProviderIntegrationTests) {
      let exitCode = 0;
      try {
        verifyGoTestTerminalPass(integration.stdout, requiredTest);
      } catch {
        exitCode = 1;
      }
      commandExits.push({ command_id: requiredTest.commandID, exit_code: exitCode });
      integrationPassProofsOK &&= exitCode === 0;
    }
  }
  let postIntegrationRuntimeOK = false;
  if (initialRuntime.ok) {
    postIntegrationRuntimeOK = verifyRuntime({
      container: "provider.post_integration_runtime_container_verified",
      image: "provider.post_integration_runtime_image_verified",
      labels: "provider.post_integration_runtime_labels_verified",
      binary: "provider.post_integration_runtime_binary_verified",
    }).ok;
    runtimeProofOK &&= postIntegrationRuntimeOK;
  }

  let prepared: { exitCode: number; value?: true } = { exitCode: 1 };
  let paused = { exitCode: 1 };
  let outage: { exitCode: number; value?: true } = { exitCode: 1 };
  let unpaused = { exitCode: 1 };
  let recovered: { exitCode: number; value?: true } = { exitCode: 1 };
  let drainStarted = { exitCode: 1 };
  let drained: { exitCode: number; value?: true } = { exitCode: 1 };
  let drainStopped = { exitCode: 1 };
  const integrationOK = integration.exitCode === 0 && integrationPassProofsOK && postIntegrationRuntimeOK;
  if (integrationOK) {
    prepared = runVerified(
      coreTest(runtime, "provider.kms_fixture_prepared", [
        "./internal/uploads", "-run", "^TestS3StorageKMSFixturePrepareIntegration$", "-count=1", "-timeout=2m", "-json",
      ]),
      "provider.kms_fixture_prepared",
      (stdout) => verifyGoTestTerminalPass(stdout, {
        packageName: "github.com/zapna/core/internal/uploads",
        testName: "TestS3StorageKMSFixturePrepareIntegration",
      }),
    );
  }
  if (prepared.value === true) {
    paused = run(runtime.composeCommand("provider.openbao_paused", [], ["pause", "openbao"]), "provider.openbao_paused");
    if (paused.exitCode === 0) {
      outage = runVerified(
        coreTest(runtime, "provider.kms_outage_checked", [
          "-e", "ZAPNA_TEST_KMS_OUTAGE=1", "core-test", "./internal/uploads", "-run",
          "^TestS3StorageKMSUnavailableIntegration$", "-count=1", "-timeout=2m", "-json",
        ], true),
        "provider.kms_outage_checked",
        (stdout) => verifyGoTestTerminalPass(stdout, {
          packageName: "github.com/zapna/core/internal/uploads",
          testName: "TestS3StorageKMSUnavailableIntegration",
        }),
      );
    }
    unpaused = run(runtime.composeCommand("provider.openbao_unpaused", [], ["unpause", "openbao"]), "provider.openbao_unpaused");
  }
  if (prepared.value === true) {
    recovered = runVerified(
      coreTest(runtime, "provider.kms_recovery_checked", [
        "./internal/uploads", "-run", "^TestS3StorageKMSRecoveryIntegration$", "-count=1", "-timeout=2m", "-json",
      ]),
      "provider.kms_recovery_checked",
      (stdout) => verifyGoTestTerminalPass(stdout, {
        packageName: "github.com/zapna/core/internal/uploads",
        testName: "TestS3StorageKMSRecoveryIntegration",
      }),
    );
  }
  let postKMSRuntimeOK = false;
  if (prepared.value === true) {
    postKMSRuntimeOK = verifyRuntime({
      container: "provider.post_kms_runtime_container_verified",
      image: "provider.post_kms_runtime_image_verified",
      labels: "provider.post_kms_runtime_labels_verified",
      binary: "provider.post_kms_runtime_binary_verified",
    }).ok;
    runtimeProofOK &&= postKMSRuntimeOK;
  }
  if (recovered.value === true && unpaused.exitCode === 0 && postKMSRuntimeOK) {
    drainStarted = run(runtime.composeCommand("provider.slow_ingress_started", [], [
      "exec", "-d", "-e", "ZAPNA_STORAGE_PORT=18333", "-e", "ZAPNA_STORAGE_DRAIN_PORT=19443", "-e",
      "ZAPNA_STORAGE_REQUEST_BODY_TIMEOUT=2s", "storage-ingress", "/usr/local/bin/start-drain-test.sh",
    ]), "provider.slow_ingress_started");
    if (drainStarted.exitCode === 0) {
      drained = runVerified(
        coreTest(runtime, "provider.slow_upload_checked", [
          "-e", "ZAPNA_TEST_STORAGE_DRAIN_ENDPOINT=https://storage-ingress:18333",
          "-e", "ZAPNA_TEST_STORAGE_DRAIN_METRICS_ENDPOINT=https://storage-ingress:19443/internal/storage-drain/metrics",
          "-e", "ZAPNA_TEST_STORAGE_DRAIN_BOUND=2s",
          "core-test", "./internal/uploads", "-run", "^TestStorageIngressSlowUploadDrainIntegration$", "-count=1", "-timeout=3m", "-json",
        ], true),
        "provider.slow_upload_checked",
        (stdout) => verifyGoTestTerminalPass(stdout, {
          packageName: "github.com/zapna/core/internal/uploads",
          testName: "TestStorageIngressSlowUploadDrainIntegration",
        }),
      );
    }
    drainStopped = run(runtime.composeCommand("provider.slow_ingress_stopped", [], [
      "exec", "-T", "storage-ingress", "/usr/local/bin/stop-drain-test.sh",
    ]), "provider.slow_ingress_stopped");
  }
  let finalRuntimeOK = false;
  if (recovered.value === true && unpaused.exitCode === 0 && postKMSRuntimeOK) {
    finalRuntimeOK = verifyRuntime({
      container: "provider.final_runtime_container_verified",
      image: "provider.final_runtime_image_verified",
      labels: "provider.final_runtime_labels_verified",
      binary: "provider.final_runtime_binary_verified",
    }).ok;
    runtimeProofOK &&= finalRuntimeOK;
  }
  const lifecycleProvenanceOK = commandExits.length === providerCapabilityCommandIDs.length &&
    commandExits.every((entry, index) =>
      entry.command_id === providerCapabilityCommandIDs[index] && entry.exit_code === 0
    ) &&
    initialRuntime.ok && integrationOK && prepared.value === true &&
    paused.exitCode === 0 && outage.value === true &&
    unpaused.exitCode === 0 && recovered.value === true && postKMSRuntimeOK &&
    drainStarted.exitCode === 0 && drained.value === true &&
    drainStopped.exitCode === 0 && finalRuntimeOK;

  const checks: CapabilityCheck[] = [
    { rule_id: "provider.stack_instance_bound", ok: runtimeProofOK },
    { rule_id: "provider.lifecycle_provenance", ok: lifecycleProvenanceOK },
    { rule_id: "provider.seaweed_patch_verified", ok: runtimeProofOK },
    { rule_id: "provider.presigned_constraints", ok: integrationOK },
    { rule_id: "provider.anonymous_denied", ok: integrationOK },
    { rule_id: "provider.prefix_denied", ok: integrationOK },
    { rule_id: "provider.version_pinned", ok: integrationOK },
    { rule_id: "provider.checksum_preserved", ok: integrationOK },
    { rule_id: "provider.sse_kms_authority", ok: integrationOK },
    { rule_id: "provider.kms_outage_fail_closed", ok: outage.value === true },
    { rule_id: "provider.kms_recovered", ok: unpaused.exitCode === 0 && recovered.value === true && postKMSRuntimeOK },
    { rule_id: "provider.slow_upload_drained", ok: drainStarted.exitCode === 0 && drained.value === true && drainStopped.exitCode === 0 && finalRuntimeOK },
  ];
  const failedRuleIDs = checks.filter((check) => !check.ok).map((check) => check.rule_id);
  const report: ProviderCapabilityResult = {
    started_at: startedAt,
    finished_at: exactTimestamp(active.now()),
    ok: failedRuleIDs.length === 0,
    failed_rule_ids: failedRuleIDs,
    checks,
    seaweed_patch: seaweedPatchEvidence(
      seaweedProvenance,
      runtime.expectedBuiltImageID,
      runningImageID,
      runtimeProofOK ? runtime.expectedBinarySHA256 : null,
    ),
    image_digests: runtime.imageDigests,
    command_exits: commandExits,
  };
  return report;
}

function verifyGoTestTerminalPass(
  stdout: string,
  required: { packageName: string; testName: string },
): true {
  let terminalAction: "pass" | "skip" | "fail" | undefined;
  for (const line of stdout.split(/\r?\n/)) {
    if (line.length === 0) continue;
    let event: unknown;
    try {
      event = JSON.parse(line);
    } catch {
      throw new Error("provider integration output is not structured Go test evidence");
    }
    if (event === null || typeof event !== "object") continue;
    const record = event as Record<string, unknown>;
    if (typeof record.Package !== "string" || typeof record.Test !== "string" || typeof record.Action !== "string") continue;
    if (record.Package !== required.packageName || record.Test !== required.testName) continue;
    if (record.Action !== "pass" && record.Action !== "skip" && record.Action !== "fail") continue;
    if (terminalAction !== undefined) {
      throw new Error("provider test emitted duplicate terminal evidence");
    }
    terminalAction = record.Action;
  }
  if (terminalAction !== "pass") {
    throw new Error("provider test terminal pass evidence is incomplete");
  }
  return true;
}

function coreTest(
  runtime: CapabilityRuntimeAdapter,
  phaseID: string,
  testArguments: string[],
  argumentsIncludeRunPrefix = false,
): FixedCommand {
  const tail = argumentsIncludeRunPrefix
    ? ["run", "--no-deps", "--rm", ...testArguments]
    : ["run", "--no-deps", "--rm", "core-test", ...testArguments];
  return runtime.composeCommand(phaseID, ["verification"], tail);
}

function pinnedImageDigests(snapshotSource: string): string[] {
  if (Buffer.byteLength(snapshotSource, "utf8") < 2 || Buffer.byteLength(snapshotSource, "utf8") > maximumInputReportBytes) {
    throw new Error("synthetic image evidence is invalid");
  }
  const model = JSON.parse(snapshotSource);
  if (!isObject(model) || !isObject(model.services)) throw new Error("synthetic image evidence is invalid");
  const localImageServices: string[] = [];
  const pinnedImages: string[] = [];
  for (const [name, service] of Object.entries(model.services)) {
    if (!isObject(service) || typeof service.image !== "string") continue;
    if (service.image === uploadRCSeaweedPatchedImage) {
      localImageServices.push(name);
      continue;
    }
    pinnedImages.push(service.image);
  }
  const images = [...new Set(pinnedImages)].sort();
  if (JSON.stringify(localImageServices.sort()) !== JSON.stringify(["seaweed", "seaweed-bootstrap"]) ||
    images.length === 0 || images.length > 16 || images.some((image) => !/^[a-z0-9./:_-]+@sha256:[a-f0-9]{64}$/.test(image))) {
    throw new Error("synthetic image evidence is invalid");
  }
  return images;
}

function isComposeCommand(command: FixedCommand): boolean {
  return command.executable === "docker" && command.argv[0] === "compose";
}

function exactTimestamp(value: Date): string {
  if (!(value instanceof Date) || !Number.isFinite(value.getTime())) throw new Error("capability timestamp is invalid");
  return value.toISOString();
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
