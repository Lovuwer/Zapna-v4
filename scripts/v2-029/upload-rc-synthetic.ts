import { createHash, createPrivateKey, generateKeyPairSync, randomBytes, X509Certificate } from "node:crypto";
import { chmodSync, lstatSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { tmpdir } from "node:os";
import { join } from "node:path";
import process from "node:process";
import { createRequire } from "node:module";

import { dockerComposePrefix, type ComposeTarget } from "./upload-rc-compose.ts";
import { uploadRCDeploymentSecretEnvironment, uploadRCSyntheticStartStackServices } from "./upload-rc-contract.ts";
import { renderSyntheticComposeOverride, requireCanonicalSyntheticBaseComposePath, requireCanonicalSyntheticTestComposePath, type SyntheticOverrideReport } from "./upload-rc-synthetic-compose.ts";
import {
  freezeSyntheticComposeAuthority,
  requireSyntheticAuthorityProof,
  type FrozenSyntheticComposeAuthority,
  type SyntheticAuthorityProof,
  type SyntheticComposeAuthorityProof,
  validateSyntheticComposeAuthority,
  withMaterializedSyntheticComposeAuthority,
} from "./upload-rc-synthetic-authority.ts";
import { generateSyntheticInstanceID, requireSyntheticInstanceID, syntheticComposeProjectName, syntheticNetworkSubnetEnvironment, uploadRCSyntheticAuthorityFiles, uploadRCSyntheticGeneratedFiles, uploadRCSyntheticSecretFiles } from "./upload-rc-synthetic-contract.ts";
import { canonicalExternalReportPath, canonicalExternalRoot, requireDistinctNonAncestorRoots } from "./upload-rc-external-paths.ts";
import { executeOpenBaoProvision } from "./upload-rc-operator.ts";
import { type FixedCommand, type FixedCommandResult, sanitizedDeploymentToolEnvironment } from "./upload-rc-process.ts";
import { operatorReport, type OperatorPhase, type OperatorReport, writeOperatorReportFile } from "./upload-rc-report.ts";
import { parseAttendedOpenBaoInput } from "./upload-rc-secrets.ts";
import {
  requireSeaweedRuntimeProof,
  requireExactSeaweedComposeImageID,
  seaweedPatchImageBinaryHashCommand,
  seaweedPatchImageInspectCommand,
  seaweedRuntimeBinaryHashCommand,
  seaweedRuntimeImageInspectCommand,
  type SeaweedRuntimeProof,
  verifySeaweedRuntimeComposeOutput,
  verifySeaweedRuntimeImageInspectionOutput,
  verifyWeedBinarySHA256Output,
  verifySeaweedPatchImageInspectionOutput,
  verifySeaweedPatchProvenance,
} from "./upload-rc-seaweed-patch.ts";

const forge = createRequire(import.meta.url)("node-forge");
const maximumSyntheticFixtureBytes = 64 * 1024;
const maximumSyntheticCommandBytes = 4 * 1024 * 1024;
const exactSyntheticProviderEnvironment = "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n";
const syntheticCASubject = "CN=SYNTHETIC Zapna V2-029 Test CA\nO=SYNTHETIC TEST ONLY";

export { uploadRCSyntheticGeneratedFiles, uploadRCSyntheticSecretFiles } from "./upload-rc-synthetic-contract.ts";

type SyntheticFixtureDependencies = {
  generatePKI?: typeof generateSyntheticPKI;
};

export type SyntheticStackOptions = ComposeTarget & {
  secretsRoot: string;
  reportFile: string;
  repoRoot: string;
};

export type SyntheticRuntimeContext = {
  root: string;
  instanceID: string;
  authority: FrozenSyntheticComposeAuthority;
  target: ComposeTarget & { composeProfiles: readonly string[]; projectName: string };
  environment: NodeJS.ProcessEnv;
};

type SyntheticStackDependencies = {
  run: (command: FixedCommand) => SyntheticCommandResult;
  runDiagnostic: (command: FixedCommand) => SyntheticCommandResult;
  provisionOpenBao: typeof executeOpenBaoProvision;
  removeRoot: (path: string) => void;
  verifyComposeOverride: (baseComposePath: string, testComposePath: string, syntheticRoot: string) => SyntheticOverrideReport;
};

type SyntheticCommandResult = FixedCommandResult & {
  stderr?: string;
  stderrSHA256?: string;
  commandOutputSHA256?: string;
  failureClassification?: string;
};

type SyntheticFailureDiagnostic = {
  phase_id: string;
  stderr_sha256: string;
  command_output_sha256?: string;
  classification: string;
  service_state?: string;
  service_health?: string;
  service_exit_code?: number;
  service_log_sha256?: string;
  service_log_classification?: string;
  cache_transfer_category?: string;
  cache_transfer_status_code?: number;
  cache_transfer_response_sha256?: string;
  cache_transfer_response_bytes?: number;
  cache_transfer_response_truncated?: boolean;
};

const defaultSyntheticStackDependencies: SyntheticStackDependencies = {
  run: runSyntheticFixedCommand,
  runDiagnostic: runSyntheticDiagnosticCommand,
  provisionOpenBao: executeOpenBaoProvision,
  removeRoot: (path) => rmSync(path, { recursive: true }),
  verifyComposeOverride: renderSyntheticComposeOverride,
};

export function generateSyntheticFixtureRoot(out: string, repoRoot: string, dependencies: SyntheticFixtureDependencies = {}): string {
  const root = canonicalExternalRoot(out, repoRoot, { mustExist: false, requireEmpty: true });
  let accepted = false;
  try {
    mkdirSync(root, { recursive: false, mode: 0o700 });
    accepted = true;
  } catch (error) {
    if (!isAlreadyExists(error)) throw error;
    accepted = true;
  }
  try {
    if (process.platform !== "win32") chmodSync(root, 0o700);
    const pki = (dependencies.generatePKI ?? generateSyntheticPKI)();
    writeSecret(root, "internal_ca_cert.pem", pki.caCertificate);
    for (const service of ["seaweed", "storage_ingress", "openbao", "core_internal", "nginx_public", "nginx_origin_client", "kratos"] as const) {
      writeSecret(root, `${service}_tls_cert.pem`, pki.services[service].certificate);
      writeSecret(root, `${service}_tls_key.pem`, pki.services[service].privateKey);
    }
    writeSecret(root, "postgres_password", `${syntheticSecret(48)}\n`);
    writeSecret(root, "postgres_app_password", `${syntheticSecret(48)}\n`);
    writeSecret(root, "kratos_database_password", `${syntheticSecret(48)}\n`);
    writeSecret(root, "postgres_migrator_password", `${syntheticSecret(48)}\n`);
    writeSecret(root, "candidate_sha", `${randomBytes(20).toString("hex")}\n`);
    writeSecret(root, "release_id", `synthetic-${randomBytes(16).toString("hex")}\n`);
    writeSecret(root, "migration_evidence_hash_salt", `${syntheticSecret(48)}\n`);
    writeSecret(root, "upload_variant_origin_token", `${syntheticSecret(48)}\n`);
    writeSecret(root, "upload_s3_credentials", `[default]\naws_access_key_id=${syntheticAccessKey()}\naws_secret_access_key=${syntheticSecret(64)}\n`);
    writeSecret(root, "upload_provider_environment", "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n");
    writeSecret(root, "kratos_cookie_secret", `${syntheticSecret(48)}\n`);
    writeSecret(root, "kratos_cipher_secret", `${syntheticSecret(32)}\n`);
    writeSecret(root, "msg91_auth_key", `${syntheticSecret(48)}\n`);
    writeSecret(root, "core_google_maps_api_key", `${syntheticSecret(48)}\n`);
    writeSecret(root, "core_catalog_read_cursor_secret", `${syntheticSecret(48)}\n`);
    writeSecret(root, "core_auth_reference_hmac_secret", `${syntheticSecret(48)}\n`);
    writeSecret(root, "core_kratos_admin_bearer_token", `${syntheticSecret(48)}\n`);
    const { publicKey, privateKey } = generateKeyPairSync("ed25519");
    const publicJWK = publicKey.export({ format: "jwk" });
    const privateJWK = privateKey.export({ format: "jwk" });
    if (typeof publicJWK.x !== "string" || typeof privateJWK.d !== "string") {
      throw new Error("synthetic step-up key generation failed");
    }
    const stepUpKey = {
      kid: `synthetic-${randomBytes(8).toString("hex")}`,
      x: publicJWK.x,
      publish_at: "2026-01-01T00:00:00Z",
    };
    writeSecret(root, "core_step_up_jwks_public_keys.json", jsonLine([stepUpKey]));
    writeSecret(root, "core_step_up_signing_key.json", jsonLine({ ...stepUpKey, d: privateJWK.d }));
    writeSecret(root, "upload_storage_ref_keyring.json", jsonLine({
      schema_version: "v2-029.storage-reference-keyring.v1",
      synthetic: true,
      primary: { id: "synthetic-primary", key_base64: randomBytes(32).toString("base64") },
      decrypt_only: [{ id: "synthetic-decrypt-only", key_base64: randomBytes(32).toString("base64") }],
    }));
    writeSecret(root, "synthetic-openbao-bootstrap.json", jsonLine({
      schema_version: "v2-029.synthetic-openbao-bootstrap.v1",
      synthetic: true,
      key_shares: 1,
      key_threshold: 1,
    }));
    writeSecret(root, "synthetic-fixture.json", jsonLine({
      schema_version: "v2-029.synthetic-fixture.v1",
      synthetic: true,
      synthetic_instance_id: generateSyntheticInstanceID(),
    }));
    return root;
  } catch (error) {
    if (accepted) rmSync(root, { recursive: true, force: true });
    throw error;
  }
}

export function executeSyntheticTestUp(options: SyntheticStackOptions, dependencies: Partial<SyntheticStackDependencies> = {}): OperatorReport {
  const active = {
    ...defaultSyntheticStackDependencies,
    ...dependencies,
    runDiagnostic: dependencies.runDiagnostic ?? dependencies.run ?? defaultSyntheticStackDependencies.runDiagnostic,
  };
  const reportTarget = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  const canonicalRoot = canonicalExternalRoot(options.secretsRoot, options.repoRoot, { mustExist: true });
  requireDistinctNonAncestorRoots(canonicalRoot, reportTarget.root);
  const [baseComposePath, testComposePath] = exactSyntheticComposePaths(options);
  const environment = syntheticComposeEnvironment(canonicalRoot);
  const phases: OperatorPhase[] = [];
  if (readdirSync(canonicalRoot).length === 0) generateSyntheticFixtureRoot(canonicalRoot, options.repoRoot);
  const fixture = validateSyntheticFixture(canonicalRoot, options.repoRoot, false);
  const syntheticInstanceID = fixture.instanceID;
  phases.push(successPhase("synthetic.fixtures_prepared"));

  let overrideReport: SyntheticOverrideReport;
  try {
    requireCanonicalSyntheticBaseComposePath(baseComposePath, options.repoRoot);
    overrideReport = active.verifyComposeOverride(baseComposePath, testComposePath, canonicalRoot);
  } catch {
    overrideReport = {
      schema_version: "v2-029.compose-policy.v1",
      ok: false,
      service_names: [],
      image_refs: [],
      failed_rule_ids: ["compose.render"],
      checks: [],
      baseComposeJSON: "",
      mergedComposeJSON: "",
    };
  }
  phases.push({ phase_id: "synthetic.test_override_verified", ok: overrideReport.ok, exit_code: overrideReport.ok ? 0 : 1 });
  if (!overrideReport.ok) {
    const report = syntheticOperatorReport("test-up", phases, syntheticInstanceID);
    writeOperatorReportFile(reportTarget.path, report);
    return report;
  }

  let authority: FrozenSyntheticComposeAuthority;
  try {
    authority = freezeSyntheticComposeAuthority(canonicalRoot, syntheticInstanceID, overrideReport, options.repoRoot);
    phases.push(successPhase("synthetic.compose_authority_frozen"));
  } catch {
    phases.push({ phase_id: "synthetic.compose_authority_frozen", ok: false, exit_code: 1 });
    const report = syntheticOperatorReport("test-up", phases, syntheticInstanceID);
    writeOperatorReportFile(reportTarget.path, report);
    return report;
  }
  const withMergedAuthority = <T>(
    callback: (target: ComposeTarget & { composeProfiles: readonly string[]; projectName: string }) => T,
  ): T => withMaterializedSyntheticComposeAuthority(
    authority,
    "merged",
    canonicalRoot,
    options.repoRoot,
    (path) => callback(syntheticComposeTarget(options, canonicalRoot, [path])),
  );
  let failureDiagnostic: SyntheticFailureDiagnostic | undefined;
  const runComposeRequired = (phaseID: string, profiles: readonly string[], tail: string[]): FixedCommandResult =>
    withMergedAuthority((target) => runRequired(
      active.run,
      phases,
      syntheticComposeCommand(target, environment, phaseID, profiles, tail),
      (step, result) => {
        failureDiagnostic = syntheticFailureDiagnostic(step, result);
      },
    ));
  const runComposeVerified = <T>(
    phaseID: string,
    profiles: readonly string[],
    tail: string[],
    verify: (stdout: string) => T,
  ): T => withMergedAuthority((target) => runVerifiedPhase(
    active.run,
    phases,
    syntheticComposeCommand(target, environment, phaseID, profiles, tail),
    verify,
  ));
  let fixtureAuthoritySHA256: string | undefined;

  try {
    let seaweedProvenance: ReturnType<typeof verifySeaweedPatchProvenance>;
    try {
      seaweedProvenance = verifySeaweedPatchProvenance(options.repoRoot);
      phases.push(successPhase("synthetic.seaweed_patch_source_verified"));
    } catch {
      phases.push({ phase_id: "synthetic.seaweed_patch_source_verified", ok: false, exit_code: 1 });
      throw new Error("synthetic Seaweed patch source is invalid");
    }
    runComposeRequired("synthetic.seaweed_patch_built", [], ["build", "--pull=false", "seaweed"]);
    const seaweedImageID = runVerifiedPhase(active.run, phases, seaweedPatchImageInspectCommand(environment, "synthetic.seaweed_patch_image_verified"), (stdout) =>
      verifySeaweedPatchImageInspectionOutput(stdout, seaweedProvenance));
    const builtBinarySHA256 = runVerifiedPhase(
      active.run,
      phases,
      seaweedPatchImageBinaryHashCommand(environment, "synthetic.seaweed_built_binary_verified", seaweedImageID),
      verifyWeedBinarySHA256Output,
    );
    runComposeRequired("synthetic.openbao_started", ["operator-bootstrap"], ["up", "-d", "--wait", "openbao"]);
    runComposeRequired("synthetic.openbao_zero_swap_verified", ["operator-bootstrap"], ["exec", "-T", "openbao", "/bin/sh", "-ec", 'test "$(cat /sys/fs/cgroup/memory.swap.current)" = 0 && test "$(cat /sys/fs/cgroup/memory.swap.max)" = 0']);
    const initialized = runComposeRequired("synthetic.openbao_initialized", ["operator-bootstrap"], ["exec", "-T", "openbao", "bao", "operator", "init", "-key-shares=1", "-key-threshold=1", "-format=json"]);
    const attendedInput = parseSyntheticOpenBaoInit(initialized.stdout);
    const runtimeTokenPath = join(canonicalRoot, uploadRCSyntheticSecretFiles.openbao_transit_token);
    const provisioned = withMergedAuthority((target) => active.provisionOpenBao({
        ...target,
        composeEnvironment: environment,
        runtimeTokenPath,
        attendedInput,
      }));
    phases.push({ phase_id: "synthetic.openbao_provisioned", ok: provisioned.ok, exit_code: provisioned.ok ? 0 : 1 });
    if (!provisioned.ok) throw new Error("synthetic OpenBao provisioning failed");
    if (process.platform !== "win32") chmodSync(runtimeTokenPath, 0o644);
    fixtureAuthoritySHA256 = validateSyntheticFixture(
      canonicalRoot,
      options.repoRoot,
      true,
      authority.proof,
    ).fixtureAuthoritySHA256;

    runComposeRequired("synthetic.storage_bootstrap_started", ["operator-bootstrap"], ["up", "-d", "--wait", "seaweed-bootstrap"]);
    runComposeVerified("synthetic.seaweed_bootstrap_image_verified", ["operator-bootstrap"], ["images", "-q", "seaweed-bootstrap"], (stdout) =>
      requireExactSeaweedComposeImageID(stdout, seaweedImageID));
    runComposeRequired("synthetic.storage_policy_applied", ["operator-bootstrap"], ["run", "--no-deps", "--rm", "storage-provision"]);
    runComposeRequired("synthetic.storage_bootstrap_stopped", ["operator-bootstrap"], ["stop", "seaweed-bootstrap"]);
    runComposeRequired("synthetic.storage_bootstrap_removed", ["operator-bootstrap"], ["rm", "-f", "seaweed-bootstrap"]);
    const initialLongLived = ["postgres", "seaweed", "storage-ingress", "clamd"] as const;
    const databaseJobs = ["database-baseline", "database-authority", "database-migrate"] as const;
    const finalLongLived = ["core", "variant-cache"] as const;
    const scheduledServices = [
      ...initialLongLived,
      "kratos-migrate",
      "kratos",
      ...databaseJobs,
      "upload-cache-candidate",
      ...finalLongLived,
    ].sort();
    if (JSON.stringify(scheduledServices) !== JSON.stringify([...uploadRCSyntheticStartStackServices].sort())) {
      throw new Error("synthetic service schedule is invalid");
    }
    runComposeRequired(
      "synthetic.long_lived_prerequisites_started",
      ["verification"],
      ["up", "-d", "--wait", "openbao", ...initialLongLived],
    );
    runComposeRequired(
      "synthetic.kratos_migration_completed",
      ["verification"],
      ["run", "--no-deps", "--rm", "kratos-migrate"],
    );
    runComposeRequired(
      "synthetic.kratos_started",
      ["verification"],
      ["up", "--no-deps", "-d", "--wait", "kratos"],
    );
    for (const [phaseID, service] of [
      ["synthetic.database_baseline_completed", "database-baseline"],
      ["synthetic.database_authority_completed", "database-authority"],
      ["synthetic.database_migration_completed", "database-migrate"],
    ] as const) {
      runComposeRequired(phaseID, ["verification"], ["run", "--no-deps", "--rm", service]);
    }
    runComposeRequired(
      "synthetic.cache_candidate_seeded",
      ["verification"],
      ["run", "--no-deps", "--rm", "upload-cache-candidate"],
    );
    runComposeRequired(
      "synthetic.core_started",
      ["verification"],
      ["up", "--no-deps", "-d", "--wait", finalLongLived[0]],
    );
    runComposeRequired(
      "synthetic.stack_started",
      ["verification"],
      ["up", "--no-deps", "-d", "--wait", finalLongLived[1]],
    );
    const runtimeContainerID = runComposeVerified(
      "synthetic.seaweed_runtime_container_recorded",
      [],
      ["ps", "--no-trunc", "--format", "json", "seaweed"],
      (stdout) => verifySeaweedRuntimeComposeOutput(stdout, {
        projectName: syntheticComposeProjectName(canonicalRoot),
        containerName: `${syntheticComposeProjectName(canonicalRoot)}-seaweed-1`,
      }),
    );
    const runtimeImageID = runVerifiedPhase(
      active.run,
      phases,
      seaweedRuntimeImageInspectCommand(environment, "synthetic.seaweed_runtime_image_verified", runtimeContainerID),
      (stdout) => verifySeaweedRuntimeImageInspectionOutput(stdout, runtimeContainerID),
    );
    const runtimeInspectionCommand = seaweedPatchImageInspectCommand(environment, "synthetic.seaweed_runtime_labels_verified");
    runtimeInspectionCommand.argv[runtimeInspectionCommand.argv.length - 1] = runtimeImageID;
    runVerifiedPhase(
      active.run,
      phases,
      runtimeInspectionCommand,
      (stdout) => {
        const value = verifySeaweedPatchImageInspectionOutput(stdout, seaweedProvenance);
        if (value !== runtimeImageID) throw new Error("synthetic Seaweed runtime labels are invalid");
        return value;
      },
    );
    const runtimeBinarySHA256 = runVerifiedPhase(
      active.run,
      phases,
      seaweedRuntimeBinaryHashCommand(environment, "synthetic.seaweed_runtime_binary_verified", runtimeContainerID),
      (stdout) => {
        const value = verifyWeedBinarySHA256Output(stdout);
        if (value !== builtBinarySHA256) throw new Error("synthetic Seaweed runtime binary differs from trusted build");
        return value;
      },
    );
    const seaweedRuntimeProof = requireSeaweedRuntimeProof({
      container_id: runtimeContainerID,
      built_image_id: seaweedImageID,
      running_image_id: runtimeImageID,
      weed_binary_sha256: runtimeBinarySHA256,
    });
    const finalFixture = validateSyntheticFixture(canonicalRoot, options.repoRoot, true, authority.proof);
    if (fixtureAuthoritySHA256 === undefined || finalFixture.fixtureAuthoritySHA256 !== fixtureAuthoritySHA256) {
      throw new Error("synthetic fixture authority changed during stack-up");
    }
    const syntheticAuthorityProof = requireSyntheticAuthorityProof({
      ...authority.proof,
      fixture_authority_sha256: fixtureAuthoritySHA256,
    });
    const report = syntheticOperatorReport(
      "test-up",
      phases,
      syntheticInstanceID,
      seaweedRuntimeProof,
      syntheticAuthorityProof,
    );
    writeOperatorReportFile(reportTarget.path, report);
    return report;
  } catch {
    if (phases.every((phase) => phase.ok)) phases.push(resultPhase("synthetic.lifecycle_failed", 1));
    if (failureDiagnostic !== undefined) {
      try {
        failureDiagnostic = withMergedAuthority((target) =>
          enrichSyntheticFailureDiagnostic(
            active.runDiagnostic,
            target,
            environment,
            failureDiagnostic!,
            options.repoRoot,
          ));
      } catch {
        // The original bounded diagnostic remains authoritative if inspection fails.
      }
    }
    let stopped: FixedCommandResult;
    try {
      stopped = withMergedAuthority((target) => safeRun(
        active.run,
        syntheticComposeCommand(target, environment, "synthetic.rollback_stack_stopped", ["operator-bootstrap", "verification"], ["down", "--volumes", "--remove-orphans"]),
      ));
    } catch {
      stopped = { exitCode: 1, stdout: "" };
    }
    phases.push(resultPhase("synthetic.rollback_stack_stopped", stopped.exitCode));
    const removed = stopped.exitCode === 0 && removeValidatedFixtureRoot(canonicalRoot, options.repoRoot, active.removeRoot);
    phases.push({ phase_id: "synthetic.rollback_secrets_removed", ok: removed, exit_code: removed ? 0 : 1 });
    const report = syntheticOperatorReport(
      "test-up",
      phases,
      syntheticInstanceID,
      undefined,
      undefined,
      failureDiagnostic,
    );
    writeOperatorReportFile(reportTarget.path, report);
    return report;
  }
}

export function executeSyntheticTestDown(options: SyntheticStackOptions, dependencies: Partial<SyntheticStackDependencies> = {}): OperatorReport {
  const active = { ...defaultSyntheticStackDependencies, ...dependencies };
  const reportTarget = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  const canonicalRoot = canonicalExternalRoot(options.secretsRoot, options.repoRoot, { mustExist: true });
  requireDistinctNonAncestorRoots(canonicalRoot, reportTarget.root);
  const environment = syntheticComposeEnvironment(canonicalRoot);
  const phases: OperatorPhase[] = [];
  const markerInstanceID = tryReadSyntheticFixtureInstanceID(canonicalRoot);
  const fixture = tryValidateSyntheticFixtureForCleanup(canonicalRoot, options.repoRoot);
  const authorityVerified = fixture?.authority !== undefined;
  phases.push({ phase_id: "synthetic.cleanup_authority_verified", ok: authorityVerified, exit_code: authorityVerified ? 0 : 1 });
  if (!authorityVerified || fixture === undefined || fixture.authority === undefined) {
    const report = syntheticOperatorReport("test-down", phases, fixture?.instanceID ?? markerInstanceID);
    writeOperatorReportFile(reportTarget.path, report);
    return report;
  }
  let stopped: FixedCommandResult;
  try {
    stopped = withMaterializedSyntheticComposeAuthority(
      fixture.authority,
      "base",
      canonicalRoot,
      options.repoRoot,
      (path) => safeRun(
        active.run,
        syntheticComposeCommand(
          syntheticComposeTarget(options, canonicalRoot, [path]),
          environment,
          "synthetic.stack_stopped",
          ["operator-bootstrap", "verification"],
          ["down", "--volumes", "--remove-orphans"],
        ),
      ),
    );
  } catch {
    stopped = { exitCode: 1, stdout: "" };
  }
  phases.push(resultPhase("synthetic.stack_stopped", stopped.exitCode));
  const removed = stopped.exitCode === 0 && removeValidatedFixtureRoot(canonicalRoot, options.repoRoot, active.removeRoot);
  phases.push({ phase_id: "synthetic.secrets_removed", ok: removed, exit_code: removed ? 0 : 1 });
  const report = syntheticOperatorReport("test-down", phases, fixture?.instanceID ?? markerInstanceID);
  writeOperatorReportFile(reportTarget.path, report);
  return report;
}

export function validateSyntheticFixtureRoot(
  root: string,
  repoRoot: string,
  runtimeTokenRequired: boolean,
  expectedProof?: SyntheticAuthorityProof,
): string {
  const expected = expectedProof === undefined ? undefined : requireSyntheticAuthorityProof(expectedProof);
  return validateSyntheticFixture(root, repoRoot, runtimeTokenRequired, expected, expected?.fixture_authority_sha256).root;
}

export function loadSyntheticRuntimeContext(
  options: SyntheticStackOptions,
  expectedProof?: SyntheticAuthorityProof,
): SyntheticRuntimeContext {
  const canonicalRoot = canonicalExternalRoot(options.secretsRoot, options.repoRoot, { mustExist: true });
  const [baseComposePath, testComposePath] = exactSyntheticComposePaths(options);
  requireCanonicalSyntheticBaseComposePath(baseComposePath, options.repoRoot);
  requireCanonicalSyntheticTestComposePath(testComposePath, options.repoRoot);
  const expected = expectedProof === undefined ? undefined : requireSyntheticAuthorityProof(expectedProof);
  const fixture = validateSyntheticFixture(canonicalRoot, options.repoRoot, true, expected, expected?.fixture_authority_sha256);
  if (fixture.authority === undefined) throw new Error("synthetic Compose authority is unavailable");
  return {
    root: canonicalRoot,
    instanceID: fixture.instanceID,
    authority: fixture.authority,
    target: syntheticComposeTarget(options, canonicalRoot, [fixture.authority.mergedPath]),
    environment: syntheticComposeEnvironment(canonicalRoot),
  };
}

type ValidatedSyntheticFixture = {
  root: string;
  instanceID: string;
  fixtureAuthoritySHA256: string;
  authority?: FrozenSyntheticComposeAuthority;
};

function validateSyntheticFixture(
  root: string,
  repoRoot: string,
  runtimeTokenRequired: boolean,
  expectedComposeProof?: SyntheticComposeAuthorityProof,
  expectedFixtureAuthoritySHA256?: string,
): ValidatedSyntheticFixture {
  const canonical = canonicalExternalRoot(root, repoRoot, { mustExist: true });
  const inventory = readdirSync(canonical).sort();
  const authorityFileNames = Object.values(uploadRCSyntheticAuthorityFiles).sort();
  const authorityEntryCount = authorityFileNames.filter((name) => inventory.includes(name)).length;
  if (authorityEntryCount !== 0 && authorityEntryCount !== authorityFileNames.length) throw new Error("synthetic fixture inventory is invalid");
  const fixtureFileNames = [
    ...uploadRCSyntheticGeneratedFiles,
    ...(runtimeTokenRequired ? [uploadRCSyntheticSecretFiles.openbao_transit_token] : []),
  ].sort();
  const expected = [
    ...fixtureFileNames,
    ...(authorityEntryCount === authorityFileNames.length ? authorityFileNames : []),
  ].sort();
  if (JSON.stringify(inventory) !== JSON.stringify(expected)) throw new Error("synthetic fixture inventory is invalid");
  if (process.platform !== "win32" && (lstatSync(canonical).mode & 0o077) !== 0) throw new Error("synthetic fixture root permissions are unsafe");
  for (const filename of expected) {
    const stat = lstatSync(join(canonical, filename));
    const authorityEntry = authorityFileNames.includes(filename);
    if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 1 || (!authorityEntry && stat.size > maximumSyntheticFixtureBytes)) throw new Error("synthetic fixture entry is invalid");
    if (process.platform !== "win32" &&
      (stat.mode & 0o777) !== (authorityEntry ? 0o400 : 0o644)) {
      throw new Error("synthetic fixture permissions are unsafe");
    }
  }
  const instanceID = readSyntheticFixtureInstanceID(canonical);
  const bootstrap = parseJSONFile(join(canonical, "synthetic-openbao-bootstrap.json"));
  if (!isObject(bootstrap) || bootstrap.schema_version !== "v2-029.synthetic-openbao-bootstrap.v1" || bootstrap.synthetic !== true || bootstrap.key_shares !== 1 || bootstrap.key_threshold !== 1 || Object.keys(bootstrap).length !== 4) throw new Error("synthetic bootstrap fixture is invalid");
  const keyring = parseJSONFile(join(canonical, "upload_storage_ref_keyring.json"));
  validateSyntheticKeyring(keyring);
  const postgresPassword = readFileSync(join(canonical, "postgres_password"), "utf8");
  const postgresAppPassword = readFileSync(join(canonical, "postgres_app_password"), "utf8");
  const kratosDatabasePassword = readFileSync(join(canonical, "kratos_database_password"), "utf8");
  const postgresMigratorPassword = readFileSync(join(canonical, "postgres_migrator_password"), "utf8");
  const migrationEvidenceHashSalt = readFileSync(join(canonical, "migration_evidence_hash_salt"), "utf8");
  validateSyntheticFileSecret(postgresPassword, "synthetic Postgres secret");
  validateSyntheticFileSecret(postgresAppPassword, "synthetic Postgres app secret");
  validateSyntheticFileSecret(kratosDatabasePassword, "synthetic Kratos database secret");
  validateSyntheticFileSecret(postgresMigratorPassword, "synthetic Postgres migrator secret");
  if (new Set([postgresPassword, postgresAppPassword, kratosDatabasePassword, postgresMigratorPassword, migrationEvidenceHashSalt]).size !== 5) throw new Error("synthetic migration secrets are not distinct");
  if (!/^[a-f0-9]{40}\n$/.test(readFileSync(join(canonical, "candidate_sha"), "utf8"))) throw new Error("synthetic candidate SHA is invalid");
  if (!/^synthetic-[a-f0-9]{32}\n$/.test(readFileSync(join(canonical, "release_id"), "utf8"))) throw new Error("synthetic release id is invalid");
  validateSyntheticFileSecret(migrationEvidenceHashSalt, "synthetic migration evidence hash salt");
  validateSyntheticFileSecret(readFileSync(join(canonical, "upload_variant_origin_token"), "utf8"), "synthetic variant-origin token");
  for (const [filename, label] of [
    ["kratos_cookie_secret", "Kratos cookie"],
    ["kratos_cipher_secret", "Kratos cipher"],
    ["msg91_auth_key", "MSG91"],
    ["core_google_maps_api_key", "Google Maps"],
    ["core_catalog_read_cursor_secret", "catalog read cursor"],
    ["core_auth_reference_hmac_secret", "auth-reference HMAC"],
    ["core_kratos_admin_bearer_token", "Kratos admin bearer"],
  ] as const) {
    validateSyntheticFileSecret(readFileSync(join(canonical, filename), "utf8"), `synthetic ${label} secret`);
  }
  if (readFileSync(join(canonical, "kratos_cipher_secret"), "utf8").trim().length !== 32) {
    throw new Error("synthetic Kratos cipher secret is invalid");
  }
  validateSyntheticStepUpKeys(
    parseJSONFile(join(canonical, "core_step_up_jwks_public_keys.json")),
    parseJSONFile(join(canonical, "core_step_up_signing_key.json")),
  );
  validateSyntheticS3Credentials(readFileSync(join(canonical, "upload_s3_credentials"), "utf8"));
  if (readFileSync(join(canonical, "upload_provider_environment"), "utf8") !== exactSyntheticProviderEnvironment) throw new Error("synthetic provider environment is invalid");
  const ca = new X509Certificate(readFileSync(join(canonical, "internal_ca_cert.pem")));
  if (!ca.ca || ca.subject !== syntheticCASubject || ca.issuer !== syntheticCASubject || !ca.verify(ca.publicKey)) throw new Error("synthetic certificate authority is invalid");
  for (const [name, host] of [["seaweed", "seaweed"], ["storage_ingress", "storage-ingress"], ["openbao", "openbao"], ["core_internal", "zapna-variant-origin.internal"], ["nginx_public", "images.example.test"], ["nginx_origin_client", "nginx-origin.internal"], ["kratos", "kratos"]]) {
    const certificate = new X509Certificate(readFileSync(join(canonical, `${name}_tls_cert.pem`)));
    const privateKey = createPrivateKey(readFileSync(join(canonical, `${name}_tls_key.pem`)));
    if (!certificate.subject.includes("O=SYNTHETIC TEST ONLY") || !certificate.checkHost(host) || !certificate.verify(ca.publicKey) || !certificate.checkPrivateKey(privateKey)) throw new Error("synthetic service certificate is invalid");
  }
  if (runtimeTokenRequired) validateSyntheticRuntimeToken(readFileSync(join(canonical, uploadRCSyntheticSecretFiles.openbao_transit_token), "utf8"));
  const fixtureAuthoritySHA256 = syntheticFixtureAuthoritySHA256(canonical, fixtureFileNames);
  if (expectedFixtureAuthoritySHA256 !== undefined &&
    (!/^[a-f0-9]{64}$/.test(expectedFixtureAuthoritySHA256) || fixtureAuthoritySHA256 !== expectedFixtureAuthoritySHA256)) {
    throw new Error("synthetic fixture authority changed from original proof");
  }
  const composeProof = expectedComposeProof === undefined ? undefined : {
    base_sha256: expectedComposeProof.base_sha256,
    merged_sha256: expectedComposeProof.merged_sha256,
  };
  const authority = authorityEntryCount === authorityFileNames.length
    ? validateSyntheticComposeAuthority(canonical, instanceID, repoRoot, composeProof)
    : undefined;
  return authority === undefined
    ? { root: canonical, instanceID, fixtureAuthoritySHA256 }
    : { root: canonical, instanceID, fixtureAuthoritySHA256, authority };
}

function validateSyntheticStepUpKeys(publicValue: unknown, privateValue: unknown): void {
  if (!Array.isArray(publicValue) || publicValue.length !== 1 || !isObject(publicValue[0]) ||
    !exactKeys(publicValue[0], ["kid", "publish_at", "x"])) {
    throw new Error("synthetic step-up public key is invalid");
  }
  if (!isObject(privateValue) || !exactKeys(privateValue, ["d", "kid", "publish_at", "x"])) {
    throw new Error("synthetic step-up private key is invalid");
  }
  const publicKey = publicValue[0];
  for (const value of [publicKey.kid, publicKey.x, privateValue.d]) {
    if (typeof value !== "string" || !/^[A-Za-z0-9_-]{16,128}$/.test(value)) {
      throw new Error("synthetic step-up key material is invalid");
    }
  }
  if (privateValue.kid !== publicKey.kid || privateValue.x !== publicKey.x ||
    privateValue.publish_at !== publicKey.publish_at || publicKey.publish_at !== "2026-01-01T00:00:00Z") {
    throw new Error("synthetic step-up key pair is inconsistent");
  }
}

export function exactSyntheticComposePaths(options: SyntheticStackOptions): [string, string] {
  const composePaths = options.composePaths ?? [];
  if (composePaths.length !== 2 || composePaths[0] !== options.composePath || composePaths[0] === composePaths[1]) {
    throw new Error("synthetic Compose path contract is invalid");
  }
  return [composePaths[0], composePaths[1]];
}

export function syntheticComposeTarget(options: SyntheticStackOptions, canonicalRoot: string, composePaths: readonly string[]): ComposeTarget & { composeProfiles: readonly string[]; projectName: string } {
  return {
    composePath: options.composePath,
    composePaths,
    composeProfiles: ["synthetic-test"],
    projectName: syntheticComposeProjectName(canonicalRoot),
  };
}

export function syntheticComposeEnvironment(canonicalRoot: string): NodeJS.ProcessEnv {
  const overrides: NodeJS.ProcessEnv = {
    ZAPNA_V2_029_TEST_SECRETS_ROOT: canonicalRoot,
    ...syntheticNetworkSubnetEnvironment(canonicalRoot),
  };
  for (const [name, variable] of Object.entries(uploadRCDeploymentSecretEnvironment)) {
    overrides[variable] = join(canonicalRoot, uploadRCSyntheticSecretFiles[name as keyof typeof uploadRCSyntheticSecretFiles]);
  }
  return sanitizedDeploymentToolEnvironment(process.env, overrides);
}

export function syntheticComposeCommand(target: ComposeTarget, environment: NodeJS.ProcessEnv, phase_id: string, profiles: readonly string[], tail: string[]): FixedCommand {
  return {
    phase_id,
    executable: "docker",
    argv: [...dockerComposePrefix(target, profiles), ...tail],
    environment,
  };
}

function runRequired(
  run: SyntheticStackDependencies["run"],
  phases: OperatorPhase[],
  step: FixedCommand,
  onFailure?: (step: FixedCommand, result: SyntheticCommandResult) => void,
): SyntheticCommandResult {
  const result = safeRun(run, step);
  phases.push(resultPhase(step.phase_id, result.exitCode));
  if (result.exitCode !== 0) {
    onFailure?.(step, result);
    throw new Error("synthetic phase failed");
  }
  return result;
}

function safeRun(run: SyntheticStackDependencies["run"], step: FixedCommand): SyntheticCommandResult {
  try {
    return run(step);
  } catch {
    return { exitCode: 1, stdout: "" };
  }
}

export function runSyntheticFixedCommand(command: FixedCommand): SyntheticCommandResult {
  return spawnSyntheticFixedCommand(command);
}

export function runSyntheticDiagnosticCommand(
  command: FixedCommand,
  timeoutMs = 60_000,
): SyntheticCommandResult {
  return spawnSyntheticFixedCommand(command, timeoutMs);
}

function spawnSyntheticFixedCommand(command: FixedCommand, timeout?: number): SyntheticCommandResult {
  const result = spawnSync(command.executable, command.argv, {
    encoding: "utf8",
    input: command.input,
    env: command.environment,
    maxBuffer: maximumSyntheticCommandBytes,
    shell: false,
    stdio: ["pipe", "pipe", "pipe"],
    timeout,
  });
  const stdout = result.stdout ?? "";
  const stderr = result.stderr ?? "";
  const commandOutput = `${stdout}${stderr}`;
  const exitCode = result.status ?? 1;
  return {
    exitCode,
    stdout: Buffer.byteLength(stdout, "utf8") <= maximumSyntheticFixtureBytes ? stdout : "",
    stderr: Buffer.byteLength(stderr, "utf8") <= maximumSyntheticFixtureBytes ? stderr : "",
    stderrSHA256: createHash("sha256").update(stderr, "utf8").digest("hex"),
    commandOutputSHA256: createHash("sha256").update(commandOutput, "utf8").digest("hex"),
    failureClassification:
      command.phase_id === "synthetic.kratos_migration_completed" && exitCode !== 0
        ? classifyKratosMigrationFailure(commandOutput)
        : undefined,
  };
}

function runVerifiedPhase<T>(run: SyntheticStackDependencies["run"], phases: OperatorPhase[], step: FixedCommand, verify: (stdout: string) => T): T {
  const result = safeRun(run, step);
  try {
    if (result.exitCode !== 0) throw new Error("synthetic phase failed");
    const value = verify(result.stdout);
    phases.push(successPhase(step.phase_id));
    return value;
  } catch {
    phases.push({ phase_id: step.phase_id, ok: false, exit_code: result.exitCode === 0 ? 1 : result.exitCode });
    throw new Error("synthetic phase failed");
  }
}

function successPhase(phase_id: string): OperatorPhase {
  return { phase_id, ok: true, exit_code: 0 };
}

function syntheticOperatorReport(
  command: "test-up" | "test-down",
  phases: OperatorPhase[],
  syntheticInstanceID: string | undefined,
  seaweedRuntimeProof?: SeaweedRuntimeProof,
  syntheticAuthorityProof?: SyntheticAuthorityProof,
  failureDiagnostic?: SyntheticFailureDiagnostic,
): OperatorReport & {
  seaweed_runtime_proof?: SeaweedRuntimeProof;
  synthetic_authority_proof?: SyntheticAuthorityProof;
  failure_diagnostic?: SyntheticFailureDiagnostic;
} {
  const report = operatorReport(command, phases, syntheticInstanceID === undefined ? {} : { syntheticInstanceID });
  if (seaweedRuntimeProof === undefined || syntheticAuthorityProof === undefined) {
    return failureDiagnostic === undefined ? report : { ...report, failure_diagnostic: failureDiagnostic };
  }
  return {
    ...report,
    seaweed_runtime_proof: requireSeaweedRuntimeProof(seaweedRuntimeProof),
    synthetic_authority_proof: requireSyntheticAuthorityProof(syntheticAuthorityProof),
  };
}

function syntheticFailureDiagnostic(
  step: FixedCommand,
  result: SyntheticCommandResult,
): SyntheticFailureDiagnostic {
  const stderr = result.stderr ?? "";
  if (step.phase_id === "synthetic.kratos_migration_completed") {
    const output = `${result.stdout}${stderr}`;
    return {
      phase_id: step.phase_id,
      stderr_sha256: result.stderrSHA256 ?? createHash("sha256").update(stderr, "utf8").digest("hex"),
      command_output_sha256: result.commandOutputSHA256 ?? createHash("sha256").update(output, "utf8").digest("hex"),
      classification: result.failureClassification ?? classifyKratosMigrationFailure(output),
    };
  }
  const cacheCandidateStage = /cache candidate failed stage=(configuration|bootstrap|create|transfer|finalize|evidence|unknown)(?:\s|$)/i.exec(stderr)?.[1];
  if (cacheCandidateStage !== undefined) {
    return {
      phase_id: step.phase_id,
      stderr_sha256: result.stderrSHA256 ?? createHash("sha256").update(stderr, "utf8").digest("hex"),
      classification: `cache-candidate-${cacheCandidateStage.toLowerCase()}`,
    };
  }
  const storageBootstrapCode = /^storage bootstrap failed: (setup|bucket_contract|head_bucket|create_bucket|delete_bucket_policy|put_bucket_acl|put_bucket_versioning|put_bucket_lifecycle|verify_bucket_acl|verify_bucket_versioning|verify_bucket_lifecycle)\s*$/im.exec(stderr)?.[1];
  if (storageBootstrapCode !== undefined) {
    return {
      phase_id: step.phase_id,
      stderr_sha256: result.stderrSHA256 ?? createHash("sha256").update(stderr, "utf8").digest("hex"),
      classification: `storage-bootstrap-${storageBootstrapCode.replaceAll("_", "-").toLowerCase()}`,
    };
  }
  const expectedServices = [
    "upload-cache-candidate",
    "database-authority",
    "database-baseline",
    "database-migrate",
    "storage-ingress",
    "kratos-migrate",
    "variant-cache",
    "openbao",
    "postgres",
    "kratos",
    "seaweed",
    "clamd",
    "core",
  ];
  const service = expectedServices.find((name) =>
    new RegExp(`(?:service\\s+["']?${name}["']?|container\\s+[^\\s]*${name}[^\\s]*)`, "i").test(stderr)
  );
  const reason = /unhealthy/i.test(stderr)
    ? "unhealthy"
    : /(?:exited|didn['’]?t complete successfully)/i.test(stderr)
      ? "exited"
      : /dependency failed to start/i.test(stderr)
        ? "dependency-start-failed"
        : "command-failed";
  return {
    phase_id: step.phase_id,
    stderr_sha256: result.stderrSHA256 ?? createHash("sha256").update(stderr, "utf8").digest("hex"),
    classification: service === undefined ? reason : `service:${service}:${reason}`,
  };
}

function classifyKratosMigrationFailure(stderr: string): string {
  if (/kratos_(?:database_password|cookie_secret|cipher_secret) secret is invalid/i.test(stderr)) {
    return "kratos-secret-invalid";
  }
  if (/permission denied|operation not permitted/i.test(stderr)) return "kratos-permission-denied";
  if (/connection refused|could not connect|dial tcp|no such host|i\/o timeout/i.test(stderr)) {
    return "kratos-database-connect-failed";
  }
  if (/yaml:\s*(?:line|unmarshal|decode|parse)|failed to (?:parse|decode|unmarshal).*config|invalid configuration/i.test(stderr)) {
    return "kratos-configuration-invalid";
  }
  if (/migrat|database|sqlstate|postgres/i.test(stderr)) return "kratos-migration-failed";
  return "kratos-migration-unclassified";
}

function enrichSyntheticFailureDiagnostic(
  run: SyntheticStackDependencies["run"],
  target: ComposeTarget,
  environment: NodeJS.ProcessEnv,
  diagnostic: SyntheticFailureDiagnostic,
  repoRoot: string,
): SyntheticFailureDiagnostic {
  if (diagnostic.classification === "cache-candidate-transfer") {
    const buildRoot = mkdtempSync(join(tmpdir(), "zapna-cache-transfer-diagnostic-"));
    try {
      const binaryPath = join(buildRoot, "uploadrc.test");
      const build = safeRun(run, {
        phase_id: "synthetic.cache_candidate_transfer_diagnostic_built",
        executable: "docker",
        argv: [
          "run",
          "--rm",
          "--user",
          "0:0",
          "-v",
          `${join(repoRoot, "services/core")}:/workspace/services/core:ro`,
          "-v",
          `${buildRoot}:/out`,
          "-w",
          "/workspace/services/core",
          "--entrypoint",
          "go",
          `${target.projectName}-upload-cache-candidate`,
          "test",
          "-c",
          "-o",
          "/out/uploadrc.test",
          "./internal/uploadrc",
        ],
        environment,
      });
      const result = build.exitCode === 0
        ? safeRun(run, syntheticComposeCommand(
            target,
            environment,
            "synthetic.cache_candidate_transfer_diagnostic",
            ["verification"],
            [
              "run",
              "--no-deps",
              "--rm",
              "-v",
              `${binaryPath}:/usr/local/bin/uploadrc-diagnostic:ro`,
              "-e",
              "ZAPNA_UPLOAD_RC_TRANSFER_DIAGNOSTIC=true",
              "--entrypoint",
              "/bin/sh",
              "upload-cache-candidate",
              "-c",
              [
                "set -eu",
                ". /usr/local/lib/zapna-file-secret.lib",
                ". /usr/local/lib/zapna-provider-environment.lib",
                ". /usr/local/lib/zapna-core-runtime-environment.lib",
                "load_zapna_database_environment /run/secrets/postgres_app_password",
                "load_zapna_upload_provider_environment /run/secrets/upload_provider_environment",
                "exec /usr/local/bin/uploadrc-diagnostic -test.run '^TestProductionCacheTransferDiagnostic$' -test.count=1 -test.v",
              ].join("; "),
            ],
          ))
        : build;
      const output = `${result.stdout ?? ""}${result.stderr ?? ""}`;
      const parsed = parseCacheTransferDiagnostic(output);
      return {
        ...diagnostic,
        command_output_sha256: createHash("sha256").update(output, "utf8").digest("hex"),
        classification: parsed === undefined
          ? build.exitCode === 0
            ? "cache-candidate-transfer-diagnostic-unclassified"
            : "cache-candidate-transfer-diagnostic-build-failed"
          : parsed.status_code === undefined
            ? `cache-candidate-transfer-diagnostic-${parsed.category}`
            : `cache-candidate-transfer-diagnostic-${parsed.category}-${parsed.status_code}`,
        ...(parsed === undefined ? {} : {
          cache_transfer_category: parsed.category,
          ...(parsed.status_code === undefined ? {} : {
            cache_transfer_status_code: parsed.status_code,
          }),
          ...(parsed.response_sha256 === undefined ? {} : {
            cache_transfer_response_sha256: parsed.response_sha256,
          }),
          ...(parsed.response_bytes === undefined ? {} : {
            cache_transfer_response_bytes: parsed.response_bytes,
          }),
          ...(parsed.response_truncated === undefined ? {} : {
            cache_transfer_response_truncated: parsed.response_truncated,
          }),
        }),
      };
    } finally {
      rmSync(buildRoot, { recursive: true, force: true });
    }
  }
  const service = /^service:([a-z0-9-]+):/.exec(diagnostic.classification)?.[1];
  if (service === undefined) return diagnostic;
  const status = safeRun(run, syntheticComposeCommand(
    target,
    environment,
    "synthetic.failure_service_status",
    ["operator-bootstrap", "verification"],
    ["ps", "--no-trunc", "--format", "json", service],
  ));
  const logs = safeRun(run, syntheticComposeCommand(
    target,
    environment,
    "synthetic.failure_service_logs",
    ["operator-bootstrap", "verification"],
    ["logs", "--no-color", "--tail", "64", service],
  ));
  const serviceStatus = parseSyntheticServiceStatus(status.stdout);
  const logOutput = `${logs.stdout ?? ""}${logs.stderr ?? ""}`;
  return {
    ...diagnostic,
    ...serviceStatus,
    ...(logOutput === "" ? {} : {
      service_log_sha256: createHash("sha256").update(logOutput, "utf8").digest("hex"),
      service_log_classification: classifySyntheticServiceLog(logOutput),
    }),
  };
}

function parseCacheTransferDiagnostic(output: string): {
  category: string;
  status_code?: number;
  response_sha256?: string;
  response_bytes?: number;
  response_truncated?: boolean;
} | undefined {
  const match = /cache transfer diagnostic category=([a-z-]+)(?: status=(\d{1,3}) response_sha256=([0-9a-f]{64}) response_bytes=(\d{1,4}) truncated=(true|false))?/i.exec(output);
  if (match === null) return undefined;
  const category = match[1].toLowerCase();
  const allowed = new Set([
    "configuration",
    "database",
    "storage-configuration",
    "tls-configuration",
    "request",
    "multipart",
    "transport",
    "transport-timeout",
    "transport-dns",
    "transport-tls",
    "response-read",
    "provider-status",
    "workflow",
    "success",
  ]);
  if (!allowed.has(category)) return undefined;
  if (match[2] === undefined) return { category };
  const statusCode = Number(match[2]);
  const responseBytes = Number(match[4]);
  if (!Number.isSafeInteger(statusCode)
    || statusCode < 100
    || statusCode > 599
    || !Number.isSafeInteger(responseBytes)
    || responseBytes < 0
    || responseBytes > 4096) {
    return undefined;
  }
  return {
    category,
    status_code: statusCode,
    response_sha256: match[3],
    response_bytes: responseBytes,
    response_truncated: match[5].toLowerCase() === "true",
  };
}

function parseSyntheticServiceStatus(output: string): Pick<
  SyntheticFailureDiagnostic,
  "service_state" | "service_health" | "service_exit_code"
> {
  try {
    const parsed = JSON.parse(output);
    const record = Array.isArray(parsed) ? parsed[0] : parsed;
    if (!isObject(record)) return {};
    const state = typeof record.State === "string" && /^[a-z]+$/.test(record.State) ? record.State : undefined;
    const health = typeof record.Health === "string" && /^[a-z]+$/.test(record.Health) ? record.Health : undefined;
    const exitCode = Number.isSafeInteger(record.ExitCode) && record.ExitCode >= 0 && record.ExitCode <= 255
      ? record.ExitCode
      : undefined;
    return {
      ...(state === undefined ? {} : { service_state: state }),
      ...(health === undefined || health === "" ? {} : { service_health: health }),
      ...(exitCode === undefined ? {} : { service_exit_code: exitCode }),
    };
  } catch {
    return {};
  }
}

function classifySyntheticServiceLog(output: string): string {
  const candidateStage = /cache candidate failed stage=(configuration|bootstrap|create|transfer|finalize|evidence|unknown)(?:\s|$)/i.exec(output)?.[1];
  if (candidateStage !== undefined) return `cache-candidate-${candidateStage.toLowerCase()}`;
  if (/(?:V2-026 auth session (?:service|database|proof verifier|HTTPS client)|V2-026 OTP login session runtime) unavailable/i.test(output)) {
    return "core-auth-session-runtime-unavailable";
  }
  if (/owner signup database runtime unavailable/i.test(output)) return "core-owner-database-runtime-unavailable";
  if (/persistent compatibility telemetry (?:database|table|backend).* unavailable/i.test(output)) {
    return "core-compatibility-telemetry-unavailable";
  }
  if (/reconcile route registry|route registry reconciliation/i.test(output)) return "core-route-registry-reconciliation-failed";
  if (/core: .* unavailable/i.test(output)) return "core-runtime-unavailable";
  if (/permission denied/i.test(output)) return "permission-denied";
  if (/connection refused|could not connect|dial tcp/i.test(output)) return "dependency-connect-failed";
  if (/certificate|tls|x509/i.test(output)) return "tls-failed";
  if (/invalid|missing|required|configuration/i.test(output)) return "configuration-invalid";
  if (/panic|fatal|segmentation fault/i.test(output)) return "process-fatal";
  return "unclassified";
}

function resultPhase(phase_id: string, exitCode: number): OperatorPhase {
  return { phase_id, ok: exitCode === 0, exit_code: exitCode };
}

function parseSyntheticOpenBaoInit(source: string) {
  let parsed: unknown;
  try {
    parsed = JSON.parse(source);
  } catch {
    throw new Error("synthetic OpenBao initialization response is invalid");
  }
  if (!isObject(parsed) || !Array.isArray(parsed.unseal_keys_b64) || parsed.unseal_keys_b64.length !== 1 || typeof parsed.root_token !== "string") {
    throw new Error("synthetic OpenBao initialization response is invalid");
  }
  return parseAttendedOpenBaoInput(JSON.stringify({ unseal_shares: parsed.unseal_keys_b64, initial_root_token: parsed.root_token }));
}

function tryValidateSyntheticFixtureForCleanup(root: string, repoRoot: string): ValidatedSyntheticFixture | undefined {
  try {
    const runtimeTokenRequired = readdirSync(root).includes(uploadRCSyntheticSecretFiles.openbao_transit_token);
    return validateSyntheticFixture(root, repoRoot, runtimeTokenRequired);
  } catch {
    return undefined;
  }
}

function tryReadSyntheticFixtureInstanceID(root: string): string | undefined {
  try {
    return readSyntheticFixtureInstanceID(root);
  } catch {
    return undefined;
  }
}

function readSyntheticFixtureInstanceID(root: string): string {
  const marker = parseJSONFile(join(root, "synthetic-fixture.json"));
  if (!isObject(marker) || !exactKeys(marker, ["schema_version", "synthetic", "synthetic_instance_id"]) ||
    marker.schema_version !== "v2-029.synthetic-fixture.v1" || marker.synthetic !== true) {
    throw new Error("synthetic fixture marker is invalid");
  }
  return requireSyntheticInstanceID(marker.synthetic_instance_id);
}

function removeValidatedFixtureRoot(root: string, repoRoot: string, removeRoot: (path: string) => void): boolean {
  try {
    const inventory = readdirSync(root);
    const runtimeTokenPresent = inventory.includes(uploadRCSyntheticSecretFiles.openbao_transit_token);
    validateSyntheticFixtureRoot(root, repoRoot, runtimeTokenPresent);
    removeRoot(root);
    return true;
  } catch {
    return false;
  }
}

function validateSyntheticRuntimeToken(value: string): void {
  if (!/^SYNTHETIC_[A-Za-z0-9._-]{16,4096}\n$/.test(value) && !/^[A-Za-z0-9._-]{16,4096}\n$/.test(value)) throw new Error("synthetic runtime token is invalid");
}

function validateSyntheticFileSecret(source: string, label: string): void {
  const value = singleLineValue(source);
  if (value.length < 32 || value.length > 128 || !value.startsWith("SYNTHETIC_") || !/^[A-Za-z0-9._-]+$/.test(value)) throw new Error(`${label} is invalid`);
}

function validateSyntheticS3Credentials(source: string): void {
  const normalized = source.endsWith("\n") ? source.slice(0, -1) : source;
  const lines = normalized.split("\n");
  if (lines.length !== 3 || lines[0] !== "[default]") throw new Error("synthetic S3 credentials are invalid");
  const accessKey = exactAssignment(lines[1], "aws_access_key_id");
  const secretKey = exactAssignment(lines[2], "aws_secret_access_key");
  if (!accessKey.startsWith("SYNTHETIC") || !/^[A-Z0-9]{20,64}$/.test(accessKey) ||
    !secretKey.startsWith("SYNTHETIC_") || !/^[A-Za-z0-9_-]{32,128}$/.test(secretKey)) throw new Error("synthetic S3 credentials are invalid");
}

function singleLineValue(source: string): string {
  const value = source.endsWith("\n") ? source.slice(0, -1) : source;
  if (value.includes("\n") || value.includes("\r")) throw new Error("synthetic file secret is invalid");
  return value;
}

function exactAssignment(line: string, name: string): string {
  const prefix = `${name}=`;
  if (!line.startsWith(prefix) || line.indexOf("=", prefix.length) !== -1) throw new Error("synthetic assignment is invalid");
  return line.slice(prefix.length);
}

function validateSyntheticKeyring(value: unknown): void {
  if (!isObject(value) || !exactKeys(value, ["schema_version", "synthetic", "primary", "decrypt_only"]) || value.schema_version !== "v2-029.storage-reference-keyring.v1" || value.synthetic !== true || !isObject(value.primary) || !Array.isArray(value.decrypt_only) || value.decrypt_only.length !== 1 || !isObject(value.decrypt_only[0])) throw new Error("synthetic keyring is invalid");
  for (const key of [value.primary, value.decrypt_only[0]]) {
    if (!exactKeys(key, ["id", "key_base64"]) || typeof key.id !== "string" || !/^synthetic-[a-z0-9_-]{1,53}$/.test(key.id) || typeof key.key_base64 !== "string" || Buffer.from(key.key_base64, "base64").length !== 32 || Buffer.from(key.key_base64, "base64").toString("base64") !== key.key_base64) throw new Error("synthetic keyring is invalid");
  }
  if (value.primary.id === value.decrypt_only[0].id || value.primary.key_base64 === value.decrypt_only[0].key_base64) throw new Error("synthetic keyring is invalid");
}

function syntheticFixtureAuthoritySHA256(root: string, filenames: readonly string[]): string {
  const hash = createHash("sha256").update("v2-029.synthetic-fixture-authority.v1\0");
  for (const filename of filenames) {
    const source = readFileSync(join(root, filename));
    hash.update(`${Buffer.byteLength(filename, "utf8")}\0${filename}\0${source.length}\0`);
    hash.update(source);
  }
  return hash.digest("hex");
}

function parseJSONFile(path: string): unknown {
  const source = readFileSync(path, "utf8");
  if (Buffer.byteLength(source, "utf8") > maximumSyntheticFixtureBytes) throw new Error("synthetic fixture is too large");
  return JSON.parse(source);
}

function exactKeys(value: Record<string, unknown>, expected: readonly string[]): boolean {
  return JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...expected].sort());
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function generateSyntheticPKI() {
  const caKeys = forge.pki.rsa.generateKeyPair(2048);
  const ca = forge.pki.createCertificate();
  ca.publicKey = caKeys.publicKey;
  ca.serialNumber = certificateSerial();
  setValidity(ca);
  const caSubject = [
    { name: "commonName", value: "SYNTHETIC Zapna V2-029 Test CA" },
    { name: "organizationName", value: "SYNTHETIC TEST ONLY" },
  ];
  ca.setSubject(caSubject);
  ca.setIssuer(caSubject);
  ca.setExtensions([
    { name: "basicConstraints", cA: true, critical: true },
    { name: "keyUsage", keyCertSign: true, cRLSign: true, critical: true },
    { name: "subjectKeyIdentifier" },
  ]);
  ca.sign(caKeys.privateKey, forge.md.sha256.create());

  const services = {};
  const identities = [
    ["seaweed", "seaweed", true, false],
    ["storage_ingress", "storage-ingress", true, false],
    ["openbao", "openbao", true, false],
    ["core_internal", "zapna-variant-origin.internal", true, false],
    ["nginx_public", "images.example.test", true, false],
    ["nginx_origin_client", "nginx-origin.internal", false, true],
    ["kratos", "kratos", true, false],
  ];
  for (const [name, host, serverAuth, clientAuth] of identities) {
    const keys = forge.pki.rsa.generateKeyPair(2048);
    const certificate = forge.pki.createCertificate();
    certificate.publicKey = keys.publicKey;
    certificate.serialNumber = certificateSerial();
    setValidity(certificate);
    certificate.setSubject([
      { name: "commonName", value: host },
      { name: "organizationName", value: "SYNTHETIC TEST ONLY" },
    ]);
    certificate.setIssuer(ca.subject.attributes);
    certificate.setExtensions([
      { name: "basicConstraints", cA: false, critical: true },
      { name: "keyUsage", digitalSignature: true, keyEncipherment: true, critical: true },
      { name: "extKeyUsage", serverAuth, clientAuth },
      { name: "subjectAltName", altNames: [{ type: 2, value: host }] },
      { name: "subjectKeyIdentifier" },
    ]);
    certificate.sign(caKeys.privateKey, forge.md.sha256.create());
    services[name] = {
      certificate: forge.pki.certificateToPem(certificate),
      privateKey: forge.pki.privateKeyToPem(keys.privateKey),
    };
  }
  return { caCertificate: forge.pki.certificateToPem(ca), services };
}

function setValidity(certificate) {
  const now = Date.now();
  certificate.validity.notBefore = new Date(now - 5 * 60 * 1000);
  certificate.validity.notAfter = new Date(now + 7 * 24 * 60 * 60 * 1000);
}

function certificateSerial(): string {
  const serial = randomBytes(16);
  serial[0] &= 0x7f;
  serial[0] |= 0x01;
  return serial.toString("hex");
}

function syntheticAccessKey(): string {
  return `SYNTHETIC${randomBytes(12).toString("hex").toUpperCase()}`;
}

function syntheticSecret(length: number): string {
  return `SYNTHETIC_${randomBytes(length).toString("base64url")}`.slice(0, length);
}

function writeSecret(root: string, filename: string, value: string): void {
  const path = join(root, filename);
  writeFileSync(path, value, { encoding: "utf8", flag: "wx", mode: 0o644 });
  if (process.platform !== "win32") chmodSync(path, 0o644);
}

function jsonLine(value: unknown): string {
  return `${JSON.stringify(value)}\n`;
}

function isAlreadyExists(error: unknown): boolean {
  return typeof error === "object" && error !== null && "code" in error && (error as { code?: unknown }).code === "EEXIST";
}
