import { lstatSync, readFileSync } from "node:fs";
import { basename, dirname, resolve } from "node:path";

import {
  providerCapabilityCommandIDs,
  providerCapabilityRuleIDs,
  testUpPhases,
  validOperatorReportInstanceID,
} from "./upload-rc-artifacts.ts";
import { canonicalExternalReportPath, canonicalExternalRoot, requireDistinctNonAncestorRoots } from "./upload-rc-external-paths.ts";
import { type FixedCommand, type FixedCommandResult, runFixedCommand } from "./upload-rc-process.ts";
import { writeRefuseOverwriteJSONReport } from "./upload-rc-report.ts";
import {
  seaweedPatchEvidence,
  seaweedPatchImageBinaryHashCommand,
  seaweedPatchImageInspectCommand,
  type SeaweedPatchEvidence,
  uploadRCSeaweedPatchedImage,
  verifySeaweedRuntimeComposeOutput,
  verifyWeedBinarySHA256Output,
  verifySeaweedPatchImageInspectionOutput,
  verifySeaweedPatchProvenance,
} from "./upload-rc-seaweed-patch.ts";
import {
  loadSyntheticRuntimeContext,
  syntheticComposeCommand,
  type SyntheticStackOptions,
} from "./upload-rc-synthetic.ts";

const maximumInputReportBytes = 64 * 1024;
const maximumCapabilityReportBytes = 32 * 1024;
const requiredProviderIntegrationTests = [
  { commandID: "provider.s3_integration_pass_verified", packageName: "github.com/zapna/core/internal/uploads", packagePath: "./internal/uploads", testName: "TestS3StorageIntegration" },
  { commandID: "provider.ready_stock_sheet_pass_verified", packageName: "github.com/zapna/core/internal/uploads", packagePath: "./internal/uploads", testName: "TestReadyStockSheetSourcePostgresS3Integration" },
  { commandID: "provider.public_boundary_pass_verified", packageName: "github.com/zapna/core/cmd/core", packagePath: "./cmd/core", testName: "TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres" },
] as const;

export type SyntheticCapabilityOptions = SyntheticStackOptions & {
  stackReportFile: string;
};

type CapabilityCheck = { rule_id: typeof providerCapabilityRuleIDs[number]; ok: boolean };
type CapabilityCommandExit = { command_id: typeof providerCapabilityCommandIDs[number]; exit_code: number };

export type ProviderCapabilityReport = {
  schema_version: "v2-029.provider-capabilities.v1";
  synthetic_instance_id: string;
  started_at: string;
  finished_at: string;
  ok: boolean;
  failed_rule_ids: string[];
  checks: CapabilityCheck[];
  seaweed_patch: SeaweedPatchEvidence;
  image_digests: string[];
  command_exits: CapabilityCommandExit[];
};

type CapabilityDependencies = {
  run: (command: FixedCommand) => FixedCommandResult;
  now: () => Date;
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
  const runtime = loadSyntheticRuntimeContext(options);
  requireDistinctNonAncestorRoots(runtime.root, reportTarget.root);
  const stackReport = readBoundedJSONFile(canonicalStackReport);
  const stackInstanceID = validOperatorReportInstanceID(stackReport, "test-up", testUpPhases);
  if (stackInstanceID === undefined || stackInstanceID !== runtime.instanceID) {
    throw new Error("synthetic stack evidence instance is invalid");
  }
  const imageDigests = pinnedImageDigests(runtime.authority.mergedPath);
  const seaweedProvenance = verifySeaweedPatchProvenance(options.repoRoot);
  const startedAt = exactTimestamp(active.now());
  const commandExits: CapabilityCommandExit[] = [];

  const run = (command: FixedCommand, commandID: CapabilityCommandExit["command_id"]): FixedCommandResult => {
    let result: FixedCommandResult;
    try {
      result = active.run(command);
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

  const built = run(syntheticComposeCommand(runtime.target, runtime.environment, "provider.seaweed_patch_built", [], [
    "build", "--pull=false", "seaweed",
  ]), "provider.seaweed_patch_built");
  let seaweedImageID: string | null = null;
  let inspected = { exitCode: 1 };
  let rebuiltBinary = { exitCode: 1 };
  let runningImage = { exitCode: 1 };
  let runningBinary = { exitCode: 1 };
  let rebuiltBinarySHA256: string | null = null;
  let runningImageID: string | null = null;
  let runningBinarySHA256: string | null = null;
  if (built.exitCode === 0) {
    inspected = runVerified(
      seaweedPatchImageInspectCommand(runtime.environment, "provider.seaweed_patch_image_verified"),
      "provider.seaweed_patch_image_verified",
      (stdout) => verifySeaweedPatchImageInspectionOutput(stdout, seaweedProvenance),
    );
    seaweedImageID = inspected.value ?? null;
  }
  if (seaweedImageID !== null) {
    rebuiltBinary = runVerified(
      seaweedPatchImageBinaryHashCommand(runtime.environment, "provider.seaweed_rebuilt_binary_verified"),
      "provider.seaweed_rebuilt_binary_verified",
      verifyWeedBinarySHA256Output,
    );
    rebuiltBinarySHA256 = rebuiltBinary.value ?? null;
  }
  if (rebuiltBinarySHA256 !== null) {
    runningImage = runVerified(
      syntheticComposeCommand(runtime.target, runtime.environment, "provider.seaweed_runtime_image_recorded", [], ["ps", "--format", "json", "seaweed"]),
      "provider.seaweed_runtime_image_recorded",
      (stdout) => verifySeaweedRuntimeComposeOutput(stdout, runtime.target.projectName),
    );
    runningImageID = runningImage.value ?? null;
    runningBinary = runVerified(
      syntheticComposeCommand(runtime.target, runtime.environment, "provider.seaweed_runtime_binary_verified", [], ["exec", "-T", "seaweed", "sha256sum", "/usr/bin/weed"]),
      "provider.seaweed_runtime_binary_verified",
      verifyWeedBinarySHA256Output,
    );
    runningBinarySHA256 = runningBinary.value ?? null;
  }
  const boundBinarySHA256 = rebuiltBinarySHA256 !== null && rebuiltBinarySHA256 === runningBinarySHA256 ? rebuiltBinarySHA256 : null;
  const seaweedPatchOK = built.exitCode === 0 && inspected.exitCode === 0 && rebuiltBinary.exitCode === 0 &&
    runningImage.exitCode === 0 && runningBinary.exitCode === 0 && boundBinarySHA256 !== null;

  let integration: { exitCode: number } = { exitCode: 1 };
  if (seaweedPatchOK) {
    integration = run(coreTest(runtime, "provider.integration_suite", [
      "./internal/uploads", "./internal/jobs", "./cmd/core", "-run",
      requiredProviderIntegrationTests.map(({ testName }) => testName).join("|"),
      "-count=1", "-timeout=12m", "-failfast",
    ]), "provider.integration_suite");
  }
  const integrationPassProofs: { exitCode: number }[] = [];
  if (integration.exitCode === 0) {
    for (const requiredTest of requiredProviderIntegrationTests) {
      const proof = runVerified(coreTest(runtime, requiredTest.commandID, [
        "-e", `ZAPNA_TEST_TERMINAL_EVENT=${requiredTest.testName}`, "core-test", requiredTest.packagePath,
        "-run", `^${requiredTest.testName}$`, "-count=1", "-timeout=12m", "-failfast", "-json",
      ], true), requiredTest.commandID, (stdout) => verifyRequiredProviderIntegrationPass(stdout, requiredTest));
      integrationPassProofs.push(proof);
      if (proof.exitCode !== 0) break;
    }
  }

  let prepared = { exitCode: 1 };
  let paused = { exitCode: 1 };
  let outage = { exitCode: 1 };
  let unpaused = { exitCode: 1 };
  let recovered = { exitCode: 1 };
  let drainStarted = { exitCode: 1 };
  let drained = { exitCode: 1 };
  let drainStopped = { exitCode: 1 };
  const integrationOK = integration.exitCode === 0 && integrationPassProofs.length === requiredProviderIntegrationTests.length &&
    integrationPassProofs.every((proof) => proof.exitCode === 0);
  if (integrationOK) {
    prepared = run(coreTest(runtime, "provider.kms_fixture_prepared", [
      "./internal/uploads", "-run", "^TestS3StorageKMSFixturePrepareIntegration$", "-count=1", "-timeout=2m",
    ]), "provider.kms_fixture_prepared");
  }
  if (prepared.exitCode === 0) {
    paused = run(syntheticComposeCommand(runtime.target, runtime.environment, "provider.openbao_paused", [], ["pause", "openbao"]), "provider.openbao_paused");
    if (paused.exitCode === 0) {
      outage = run(coreTest(runtime, "provider.kms_outage_checked", [
        "-e", "ZAPNA_TEST_KMS_OUTAGE=1", "core-test", "./internal/uploads", "-run",
        "^TestS3StorageKMSUnavailableIntegration$", "-count=1", "-timeout=2m",
      ], true), "provider.kms_outage_checked");
    }
    unpaused = run(syntheticComposeCommand(runtime.target, runtime.environment, "provider.openbao_unpaused", [], ["unpause", "openbao"]), "provider.openbao_unpaused");
  }
  if (outage.exitCode === 0 && unpaused.exitCode === 0) {
    recovered = run(coreTest(runtime, "provider.kms_recovery_checked", [
      "./internal/uploads", "-run", "^TestS3StorageKMSRecoveryIntegration$", "-count=1", "-timeout=2m",
    ]), "provider.kms_recovery_checked");
  }
  if (recovered.exitCode === 0) {
    drainStarted = run(syntheticComposeCommand(runtime.target, runtime.environment, "provider.slow_ingress_started", [], [
      "exec", "-d", "-e", "ZAPNA_STORAGE_PORT=18333", "-e", "ZAPNA_STORAGE_DRAIN_PORT=19443", "-e",
      "ZAPNA_STORAGE_REQUEST_BODY_TIMEOUT=2s", "storage-ingress", "/usr/local/bin/start-drain-test.sh",
    ]), "provider.slow_ingress_started");
    if (drainStarted.exitCode === 0) {
      drained = run(coreTest(runtime, "provider.slow_upload_checked", [
        "-e", "ZAPNA_TEST_STORAGE_DRAIN_ENDPOINT=https://storage-ingress:18333",
        "-e", "ZAPNA_TEST_STORAGE_DRAIN_METRICS_ENDPOINT=https://storage-ingress:19443/internal/storage-drain/metrics",
        "-e", "ZAPNA_TEST_STORAGE_DRAIN_BOUND=2s",
        "core-test", "./internal/uploads", "-run", "^TestStorageIngressSlowUploadDrainIntegration$", "-count=1", "-timeout=3m",
      ], true), "provider.slow_upload_checked");
    }
    drainStopped = run(syntheticComposeCommand(runtime.target, runtime.environment, "provider.slow_ingress_stopped", [], [
      "exec", "-T", "storage-ingress", "/usr/local/bin/stop-drain-test.sh",
    ]), "provider.slow_ingress_stopped");
  }

  const checks: CapabilityCheck[] = [
    { rule_id: "provider.stack_instance_bound", ok: true },
    { rule_id: "provider.lifecycle_provenance", ok: true },
    { rule_id: "provider.seaweed_patch_verified", ok: seaweedPatchOK },
    { rule_id: "provider.presigned_constraints", ok: integrationOK },
    { rule_id: "provider.anonymous_denied", ok: integrationOK },
    { rule_id: "provider.prefix_denied", ok: integrationOK },
    { rule_id: "provider.version_pinned", ok: integrationOK },
    { rule_id: "provider.checksum_preserved", ok: integrationOK },
    { rule_id: "provider.sse_kms_authority", ok: integrationOK },
    { rule_id: "provider.kms_outage_fail_closed", ok: outage.exitCode === 0 },
    { rule_id: "provider.kms_recovered", ok: recovered.exitCode === 0 },
    { rule_id: "provider.slow_upload_drained", ok: drainStarted.exitCode === 0 && drained.exitCode === 0 && drainStopped.exitCode === 0 },
  ];
  const failedRuleIDs = checks.filter((check) => !check.ok).map((check) => check.rule_id);
  const report: ProviderCapabilityReport = {
    schema_version: "v2-029.provider-capabilities.v1",
    synthetic_instance_id: runtime.instanceID,
    started_at: startedAt,
    finished_at: exactTimestamp(active.now()),
    ok: failedRuleIDs.length === 0,
    failed_rule_ids: failedRuleIDs,
    checks,
    seaweed_patch: seaweedPatchEvidence(seaweedProvenance, seaweedImageID, runningImageID, boundBinarySHA256),
    image_digests: imageDigests,
    command_exits: commandExits,
  };
  writeRefuseOverwriteJSONReport(reportTarget.path, report, maximumCapabilityReportBytes);
  return report;
}

function verifyRequiredProviderIntegrationPass(
  stdout: string,
  required: typeof requiredProviderIntegrationTests[number],
): true {
  let passed = false;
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
    if (record.Action === "skip" || record.Action === "fail") {
      throw new Error("required provider integration did not pass");
    }
    if (record.Action === "pass") passed = true;
  }
  if (!passed) {
    throw new Error("required provider integration pass evidence is incomplete");
  }
  return true;
}

function coreTest(
  runtime: ReturnType<typeof loadSyntheticRuntimeContext>,
  phaseID: string,
  testArguments: string[],
  argumentsIncludeRunPrefix = false,
): FixedCommand {
  const tail = argumentsIncludeRunPrefix
    ? ["run", "--no-deps", "--rm", ...testArguments]
    : ["run", "--no-deps", "--rm", "core-test", ...testArguments];
  return syntheticComposeCommand(runtime.target, runtime.environment, phaseID, ["verification"], tail);
}

function readBoundedJSONFile(path: string): unknown {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 2 || stat.size > maximumInputReportBytes) {
    throw new Error("synthetic stack evidence is invalid");
  }
  return JSON.parse(readFileSync(path, "utf8"));
}

function pinnedImageDigests(snapshotPath: string): string[] {
  const model = readBoundedJSONFile(snapshotPath);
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

function exactTimestamp(value: Date): string {
  if (!(value instanceof Date) || !Number.isFinite(value.getTime())) throw new Error("capability timestamp is invalid");
  return value.toISOString();
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
