import { createHash } from "node:crypto";
import { closeSync, constants, fstatSync, lstatSync, openSync, readFileSync, readdirSync } from "node:fs";
import process from "node:process";
import { basename, join } from "node:path";

import {
  canonicalExternalReportPath,
  canonicalExternalRoot,
  requireDistinctNonAncestorRoots,
} from "./upload-rc-external-paths.ts";
import { writeRefuseOverwriteJSONReport } from "./upload-rc-report.ts";
import { requireSyntheticAuthorityProof, type SyntheticAuthorityProof } from "./upload-rc-synthetic-authority.ts";
import {
  requireSeaweedRuntimeProof,
  seaweedPatchEvidence,
  type SeaweedPatchProvenance,
  type SeaweedRuntimeProof,
  verifySeaweedPatchProvenance,
} from "./upload-rc-seaweed-patch.ts";
import { isSyntheticInstanceID } from "./upload-rc-synthetic-contract.ts";

const artifactFiles = ["provider-capabilities.json", "rc-stack-cleanup.json", "rc-stack-report.json"] as const;
export const releaseArtifactFiles = [
  "backup-create.json",
  "backup-restore-report.json",
  "backup-target-report.json",
  "provider-capabilities.json",
  "rc-stack-cleanup.json",
  "rc-stack-report.json",
  "smoke-upload-backup-restore.json",
  "smoke-upload-host-recovery.json",
  "smoke-upload-kms-outage.json",
  "smoke-upload-provider-contract.json",
  "smoke-upload-rollback.json",
  "smoke-upload-scanner-outage.json",
  "variant-origin-report.json",
] as const;
const releaseInventory = ["candidate-manifest.json", ...releaseArtifactFiles].sort();
const smokeModes = [
  "upload-provider-contract",
  "upload-scanner-outage",
  "upload-rollback",
  "upload-kms-outage",
  "upload-backup-restore",
  "upload-host-recovery",
] as const;
const variantOriginPhaseIDs = [
  "variant_origin.preflight_healthy",
  "variant_origin.no_cache_runtime",
  "variant_origin.first_request_audited",
  "variant_origin.second_request_audited",
  "variant_origin.revocation_denied",
  "variant_origin.state_denied",
  "variant_origin.origin_outage_denied",
  "variant_origin.mtls_sni_denied",
  "variant_origin.public_boundary_denied",
] as const;
export const testUpPhases = [
  "synthetic.fixtures_prepared",
  "synthetic.test_override_verified",
  "synthetic.compose_authority_frozen",
  "synthetic.seaweed_patch_source_verified",
  "synthetic.seaweed_patch_built",
  "synthetic.seaweed_patch_image_verified",
  "synthetic.seaweed_built_binary_verified",
  "synthetic.openbao_started",
  "synthetic.openbao_zero_swap_verified",
  "synthetic.openbao_initialized",
  "synthetic.openbao_provisioned",
  "synthetic.storage_bootstrap_started",
  "synthetic.seaweed_bootstrap_image_verified",
  "synthetic.storage_policy_applied",
  "synthetic.storage_bootstrap_stopped",
  "synthetic.storage_bootstrap_removed",
  "synthetic.stack_started",
  "synthetic.seaweed_runtime_container_recorded",
  "synthetic.seaweed_runtime_image_verified",
  "synthetic.seaweed_runtime_labels_verified",
  "synthetic.seaweed_runtime_binary_verified",
] as const;
const testDownPhases = ["synthetic.cleanup_authority_verified", "synthetic.stack_stopped", "synthetic.secrets_removed"] as const;
export const providerCapabilityRuleIDs = [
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
] as const;
export const providerCapabilityCommandIDs = [
  "provider.seaweed_runtime_container_recorded",
  "provider.seaweed_runtime_image_verified",
  "provider.seaweed_patch_image_verified",
  "provider.seaweed_runtime_binary_verified",
  "provider.integration_suite",
  "provider.s3_integration_pass_verified",
  "provider.ready_stock_sheet_pass_verified",
  "provider.public_boundary_pass_verified",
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
] as const;
const maximumArtifactBytes = 64 * 1024;
const maximumArtifactEntries = 32;
const sensitiveKey = /(?:accessor|address|authorization|bearer|cookie|credential|device[_-]?id|fcm|initial[_-]?root|otp|passphrase|password|payment|private[_-]?key|root[_-]?token|secret|shamir|signed[_-]?url|token|unseal)/i;
const privateKeyMaterial = /-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----/;
const authorityMaterial = /(?:aws_access_key_id|aws_secret_access_key|\bBearer\s+\S+|\b(?:authorization|bearer|cookie|passphrase|password|secret|signed[_ -]?url|token)\b\s*[:=]\s*\S+|\b(?:hvs|hvb)\.[A-Za-z0-9._-]{8,}|eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{4,}\.[A-Za-z0-9_-]{4,}|https?:\/\/\S+[?&](?:X-Amz-Signature|Signature|sig|token)=|https?:\/\/[^/\s:@]+:[^/\s@]+@)/i;
const deploymentPath = /(?:^|[\s("'=])(?:[A-Za-z]:[\\/]|\\\\|\/(?:etc|home|opt|root|run|tmp|usr|var)\/)/;
const personalMaterial = /(?:\+91[6-9][0-9]{9}\b|\b(?:pay|order|rfnd)_[A-Za-z0-9]{8,}\b|[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,})/i;

type ArtifactCheck = { rule_id: string; ok: boolean };
export type ArtifactRootReport = {
  schema_version: "v2-029.artifact-root.v1";
  ok: boolean;
  failed_rule_ids: string[];
  file_names: string[];
  checks: ArtifactCheck[];
};

export type CandidateManifest = {
  schema_version: "v2-029.candidate-manifest.v1";
  verified_implementation_sha: string;
  window: string;
  artifact_root_external: true;
  deployment_secrets_root_external: true;
  roots_disjoint: true;
  stack_run_proof_sha256: string;
  artifact_sha256: Record<typeof releaseArtifactFiles[number], string>;
};

export type StackRunProof = {
  schema_version: "v2-029.stack-run-proof.v1";
  stack_run_id: string;
  compose_sha256: string;
  project_name: string;
  container_name: string;
  seaweed_runtime_proof: SeaweedRuntimeProof;
};

type ArtifactSnapshot = {
  value: unknown;
  sha256: string;
  stat: string;
};

export type VerifyReleaseArtifactDependencies = {
  afterSnapshot?: () => void;
};

export function loadReleaseStackRunProof(path: string): {
  proof: StackRunProof;
  proofSHA256: string;
} {
  return parseReleaseStackRunProof(readBoundedJSONArtifact(path));
}

export function parseReleaseStackRunProof(value: unknown): {
  proof: StackRunProof;
  proofSHA256: string;
} {
  const report = requireReleaseUpReport(value);
  return { proof: report.proof, proofSHA256: report.proofSHA256 };
}

export function bindReleaseArtifactRoot(options: {
  root: string;
  deploymentSecretsRoot: string;
  verifiedImplementationSHA: string;
  window: string;
  reportFile: string;
  repoRoot: string;
}): CandidateManifest {
  requireImplementationSHA(options.verifiedImplementationSHA);
  requireReleaseWindow(options.window);
  const roots = canonicalReleaseRoots(options.root, options.deploymentSecretsRoot, options.repoRoot);
  const report = canonicalExternalReportPath(options.reportFile, options.repoRoot);
  if (report.root !== roots.artifactRoot || basename(report.path) !== "candidate-manifest.json") {
    throw new Error("candidate manifest authority is invalid");
  }
  requireExactInventory(roots.artifactRoot, [...releaseArtifactFiles]);
  const snapshot = snapshotArtifacts(roots.artifactRoot, releaseArtifactFiles);
  const parsed = snapshotValues(snapshot);
  const stackRunProofSHA256 = requireReleaseArtifactSchemas(
    parsed,
    options.window,
    options.repoRoot,
    snapshotHashes(snapshot),
  );
  requireSecretFreeArtifacts(parsed);
  requireSnapshotUnchanged(roots.artifactRoot, snapshot, releaseArtifactFiles);
  const artifactSHA256 = snapshotHashes(snapshot) as CandidateManifest["artifact_sha256"];
  const manifest: CandidateManifest = {
    schema_version: "v2-029.candidate-manifest.v1",
    verified_implementation_sha: options.verifiedImplementationSHA,
    window: options.window,
    artifact_root_external: true,
    deployment_secrets_root_external: true,
    roots_disjoint: true,
    stack_run_proof_sha256: stackRunProofSHA256,
    artifact_sha256: artifactSHA256,
  };
  writeRefuseOverwriteJSONReport(report.path, manifest, maximumArtifactBytes);
  return manifest;
}

export function verifyReleaseArtifactRoot(options: {
  root: string;
  deploymentSecretsRoot: string;
  expectedVerifiedImplementationSHA?: string;
  rejectSecretMaterial: boolean;
  repoRoot: string;
}, dependencies: VerifyReleaseArtifactDependencies = {}): ArtifactRootReport {
  if (options.expectedVerifiedImplementationSHA !== undefined) {
    requireImplementationSHA(options.expectedVerifiedImplementationSHA);
  }
  const roots = canonicalReleaseRoots(options.root, options.deploymentSecretsRoot, options.repoRoot);
  const checks: ArtifactCheck[] = [];
  const names = readdirSync(roots.artifactRoot).sort();
  checks.push({ rule_id: "artifact.file_inventory_exact", ok: sameValues(names, releaseInventory) });

  let snapshot = new Map<string, ArtifactSnapshot>();
  let manifest: CandidateManifest | undefined;
  try {
    snapshot = snapshotArtifacts(roots.artifactRoot, releaseInventory);
    dependencies.afterSnapshot?.();
    manifest = requireCandidateManifest(snapshot.get("candidate-manifest.json")?.value);
  } catch {
    manifest = undefined;
  }
  checks.push({ rule_id: "artifact.candidate_manifest", ok: manifest !== undefined });
  checks.push({
    rule_id: "artifact.verified_implementation_sha",
    ok: manifest !== undefined && (options.expectedVerifiedImplementationSHA === undefined ||
      manifest.verified_implementation_sha === options.expectedVerifiedImplementationSHA),
  });

  let schemasValid = false;
  let secretFree = false;
  try {
    const parsed = snapshotValues(snapshot, releaseArtifactFiles);
    const proofSHA = manifest === undefined
      ? undefined
      : requireReleaseArtifactSchemas(parsed, manifest.window, options.repoRoot, snapshotHashes(snapshot, releaseArtifactFiles));
    schemasValid = manifest !== undefined && proofSHA === manifest.stack_run_proof_sha256;
    secretFree = !options.rejectSecretMaterial ||
      [...parsed.values(), manifest].every((value) => !containsSecretMaterial(value));
  } catch {
    schemasValid = false;
  }
  checks.push({ rule_id: "artifact.release_schemas", ok: schemasValid });
  checks.push({ rule_id: "artifact.secret_material_absent", ok: secretFree });

  let hashesImmutable = manifest !== undefined;
  if (manifest !== undefined) {
    for (const name of releaseArtifactFiles) {
      hashesImmutable &&= manifest.artifact_sha256[name] === snapshot.get(name)?.sha256;
    }
  }
  checks.push({ rule_id: "artifact.hashes_immutable", ok: hashesImmutable });
  checks.push({ rule_id: "artifact.manifest_last", ok: manifest !== undefined });
  let snapshotUnchanged = false;
  try {
    requireSnapshotUnchanged(roots.artifactRoot, snapshot, releaseInventory);
    snapshotUnchanged = true;
  } catch {
    snapshotUnchanged = false;
  }
  checks.push({ rule_id: "artifact.snapshot_unchanged", ok: snapshotUnchanged });

  const failed = checks.filter((check) => !check.ok).map((check) => check.rule_id);
  return {
    schema_version: "v2-029.artifact-root.v1",
    ok: failed.length === 0,
    failed_rule_ids: failed,
    file_names: releaseInventory.filter((name) => names.includes(name)),
    checks,
  };
}

export function readBoundedJSONArtifact(path: string): unknown {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 2 || stat.size > maximumArtifactBytes) {
    throw new Error("artifact entry is invalid");
  }
  return parseUniqueJSON(readFileSync(path, "utf8"));
}

export function parseUniqueJSON(source: string): unknown {
  let offset = 0;
  const skipWhitespace = () => {
    while (offset < source.length && /[\t\n\r ]/.test(source[offset] ?? "")) offset += 1;
  };
  const parseString = (): string => {
    const start = offset;
    if (source[offset] !== '"') throw new Error("JSON string is invalid");
    offset += 1;
    while (offset < source.length) {
      const character = source[offset];
      if (character === '"') {
        offset += 1;
        return JSON.parse(source.slice(start, offset)) as string;
      }
      if (character === "\\") {
        offset += 2;
      } else {
        if (character !== undefined && character.charCodeAt(0) < 0x20) throw new Error("JSON string is invalid");
        offset += 1;
      }
    }
    throw new Error("JSON string is unterminated");
  };
  const parseValue = (): unknown => {
    skipWhitespace();
    const character = source[offset];
    if (character === '"') return parseString();
    if (character === "{") {
      offset += 1;
      skipWhitespace();
      const value = Object.create(null) as Record<string, unknown>;
      const keys = new Set<string>();
      if (source[offset] === "}") {
        offset += 1;
        return value;
      }
      while (offset < source.length) {
        skipWhitespace();
        const key = parseString();
        if (keys.has(key)) throw new Error("duplicate JSON object key");
        keys.add(key);
        skipWhitespace();
        if (source[offset] !== ":") throw new Error("JSON object is invalid");
        offset += 1;
        value[key] = parseValue();
        skipWhitespace();
        if (source[offset] === "}") {
          offset += 1;
          return value;
        }
        if (source[offset] !== ",") throw new Error("JSON object is invalid");
        offset += 1;
      }
      throw new Error("JSON object is unterminated");
    }
    if (character === "[") {
      offset += 1;
      skipWhitespace();
      const value: unknown[] = [];
      if (source[offset] === "]") {
        offset += 1;
        return value;
      }
      while (offset < source.length) {
        value.push(parseValue());
        skipWhitespace();
        if (source[offset] === "]") {
          offset += 1;
          return value;
        }
        if (source[offset] !== ",") throw new Error("JSON array is invalid");
        offset += 1;
      }
      throw new Error("JSON array is unterminated");
    }
    const literal = source.slice(offset).match(/^(?:true|false|null)(?![A-Za-z0-9_])/);
    if (literal !== null) {
      offset += literal[0].length;
      return literal[0] === "true" ? true : literal[0] === "false" ? false : null;
    }
    const number = source.slice(offset).match(/^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?/);
    if (number !== null) {
      offset += number[0].length;
      return JSON.parse(number[0]) as number;
    }
    throw new Error("JSON value is invalid");
  };
  const value = parseValue();
  skipWhitespace();
  if (offset !== source.length) throw new Error("JSON has trailing content");
  return value;
}

export function verifySyntheticArtifactRoot(root: string, repoRoot: string, rejectSecretMaterial: boolean): ArtifactRootReport {
  const canonical = canonicalExternalRoot(root, repoRoot, { mustExist: true });
  const names = readdirSync(canonical).sort();
  const checks: ArtifactCheck[] = [];
  const boundedInventory = names.length <= maximumArtifactEntries;
  checks.push({ rule_id: "artifact.inventory_bounded", ok: boundedInventory });
  const exactInventory = JSON.stringify(names) === JSON.stringify([...artifactFiles].sort());
  checks.push({ rule_id: "artifact.file_inventory_exact", ok: exactInventory });

  const parsed = new Map<string, unknown>();
  let regularBoundedJSON = true;
  let secretsAbsent = true;
  for (const name of artifactFiles) {
    const path = join(canonical, name);
    let value: unknown;
    try {
      const stat = lstatSync(path);
      if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 2 || stat.size > maximumArtifactBytes) throw new Error("artifact entry is invalid");
      value = JSON.parse(readFileSync(path, "utf8"));
      parsed.set(name, value);
    } catch {
      regularBoundedJSON = false;
    }
    if (rejectSecretMaterial && value !== undefined && containsSecretMaterial(value)) secretsAbsent = false;
  }
  checks.push({ rule_id: "artifact.regular_bounded_json", ok: regularBoundedJSON });
  checks.push({ rule_id: "artifact.secret_material_absent", ok: !rejectSecretMaterial || secretsAbsent });

  const up = validSyntheticTestUpReport(parsed.get("rc-stack-report.json"));
  const upInstanceID = up?.instanceID;
  checks.push({ rule_id: "artifact.test_up_required", ok: up !== undefined });
  const cleanupInstanceID = validOperatorReportInstanceID(parsed.get("rc-stack-cleanup.json"), "test-down", testDownPhases);
  checks.push({ rule_id: "artifact.cleanup_required", ok: cleanupInstanceID !== undefined });
  let seaweedProvenance: SeaweedPatchProvenance | undefined;
  try {
    seaweedProvenance = verifySeaweedPatchProvenance(repoRoot);
  } catch {
    seaweedProvenance = undefined;
  }
  const capability = seaweedProvenance === undefined
    ? undefined
    : validProviderCapabilitiesReport(parsed.get("provider-capabilities.json"), seaweedProvenance, up?.runtimeProof);
  const capabilityInstanceID = capability?.instanceID;
  checks.push({ rule_id: "artifact.provider_capabilities_required", ok: capability !== undefined });
  checks.push({
    rule_id: "artifact.synthetic_instance_binding",
    ok: upInstanceID !== undefined && cleanupInstanceID !== undefined && capabilityInstanceID !== undefined &&
      upInstanceID === cleanupInstanceID && upInstanceID === capabilityInstanceID,
  });
  checks.push({
    rule_id: "artifact.synthetic_authority_binding",
    ok: up !== undefined && capability !== undefined &&
      JSON.stringify(up.authorityProof) === JSON.stringify(capability.authorityProof),
  });
  const failed = checks.filter((check) => !check.ok).map((check) => check.rule_id);
  return {
    schema_version: "v2-029.artifact-root.v1",
    ok: failed.length === 0,
    failed_rule_ids: failed,
    file_names: artifactFiles.filter((name) => names.includes(name)),
    checks,
  };
}

export function validOperatorReportInstanceID(value: unknown, command: string, expectedPhases: readonly string[]): string | undefined {
  const expectedKeys = [
    "schema_version", "command", "ok", "failed_phase_ids", "phases", "synthetic_instance_id",
    ...(command === "test-up" ? ["seaweed_runtime_proof", "synthetic_authority_proof"] : []),
  ];
  if (!isObject(value) || !exactKeys(value, expectedKeys) ||
    value.schema_version !== "v2-029.operator.v1" || value.command !== command || value.ok !== true ||
    !isSyntheticInstanceID(value.synthetic_instance_id) ||
    !Array.isArray(value.failed_phase_ids) || value.failed_phase_ids.length !== 0 || !Array.isArray(value.phases) ||
    value.phases.length !== expectedPhases.length) return undefined;
  const seen = new Set<string>();
  const phasesValid = value.phases.every((phase, index) => {
    if (!isObject(phase) || !exactKeys(phase, ["phase_id", "ok", "exit_code"]) || phase.phase_id !== expectedPhases[index] ||
      typeof phase.phase_id !== "string" || seen.has(phase.phase_id) || phase.ok !== true || phase.exit_code !== 0 ||
      phase.ok !== (phase.exit_code === 0)) return false;
    seen.add(phase.phase_id);
    return true;
  });
  return phasesValid ? value.synthetic_instance_id : undefined;
}

export function validSyntheticTestUpReport(
  value: unknown,
): { instanceID: string; runtimeProof: SeaweedRuntimeProof; authorityProof: SyntheticAuthorityProof } | undefined {
  const instanceID = validOperatorReportInstanceID(value, "test-up", testUpPhases);
  if (instanceID === undefined || !isObject(value)) return undefined;
  try {
    return {
      instanceID,
      runtimeProof: requireSeaweedRuntimeProof(value.seaweed_runtime_proof),
      authorityProof: requireSyntheticAuthorityProof(value.synthetic_authority_proof),
    };
  } catch {
    return undefined;
  }
}

export function validProviderCapabilitiesReport(
  value: unknown,
  seaweedProvenance: SeaweedPatchProvenance,
  runtimeProof: SeaweedRuntimeProof | undefined,
): { instanceID: string; authorityProof: SyntheticAuthorityProof } | undefined {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "synthetic_instance_id", "synthetic_authority_proof", "started_at", "finished_at", "ok", "failed_rule_ids",
    "checks", "seaweed_patch", "image_digests", "command_exits",
  ]) || value.schema_version !== "v2-029.provider-capabilities.v1" || !isSyntheticInstanceID(value.synthetic_instance_id) ||
    !validTimestamp(value.started_at) || !validTimestamp(value.finished_at) ||
    new Date(value.finished_at).getTime() < new Date(value.started_at).getTime() || value.ok !== true ||
    !Array.isArray(value.failed_rule_ids) || value.failed_rule_ids.length !== 0 || !Array.isArray(value.checks) ||
    value.checks.length !== providerCapabilityRuleIDs.length || !Array.isArray(value.image_digests) ||
    value.image_digests.length === 0 || value.image_digests.length > 16 || !Array.isArray(value.command_exits) ||
    value.command_exits.length !== providerCapabilityCommandIDs.length) return undefined;
  let authorityProof: SyntheticAuthorityProof;
  try {
    authorityProof = requireSyntheticAuthorityProof(value.synthetic_authority_proof);
  } catch {
    return undefined;
  }
  const checksValid = value.checks.every((check, index) => isObject(check) && exactKeys(check, ["rule_id", "ok"]) &&
    check.rule_id === providerCapabilityRuleIDs[index] && check.ok === true);
  const imageDigestPattern = /^[a-z0-9./:_-]+@sha256:[a-f0-9]{64}$/;
  const imagesValid = value.image_digests.every((image, index) => typeof image === "string" && imageDigestPattern.test(image) &&
    (index === 0 || image > value.image_digests[index - 1]));
  const seaweedPatchValid = runtimeProof !== undefined && isObject(value.seaweed_patch) &&
    value.seaweed_patch.rebuilt_image_id === runtimeProof.built_image_id &&
    /^sha256:[a-f0-9]{64}$/.test(value.seaweed_patch.rebuilt_image_id) &&
    value.seaweed_patch.running_image_id === runtimeProof.running_image_id &&
    value.seaweed_patch.weed_binary_sha256 === runtimeProof.weed_binary_sha256 &&
    JSON.stringify(value.seaweed_patch) === JSON.stringify(seaweedPatchEvidence(
      seaweedProvenance,
      runtimeProof.built_image_id,
      runtimeProof.running_image_id,
      runtimeProof.weed_binary_sha256,
    ));
  const exitsValid = value.command_exits.every((entry, index) => isObject(entry) && exactKeys(entry, ["command_id", "exit_code"]) &&
    entry.command_id === providerCapabilityCommandIDs[index] && entry.exit_code === 0);
  return checksValid && seaweedPatchValid && imagesValid && exitsValid
    ? { instanceID: value.synthetic_instance_id, authorityProof }
    : undefined;
}

function validTimestamp(value: unknown): value is string {
  return typeof value === "string" && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$/.test(value) &&
    new Date(value).toISOString() === value;
}

function containsSecretMaterial(value: unknown, key = ""): boolean {
  if (key !== "deployment_secrets_root_external" && sensitiveKey.test(key)) return true;
  if (typeof value === "string") {
    return privateKeyMaterial.test(value) || authorityMaterial.test(value) ||
      deploymentPath.test(value) || personalMaterial.test(value);
  }
  if (Array.isArray(value)) return value.some((item) => containsSecretMaterial(item));
  if (isObject(value)) return Object.entries(value).some(([name, item]) => containsSecretMaterial(item, name));
  return false;
}

function canonicalReleaseRoots(artifactRoot: string, deploymentSecretsRoot: string, repoRoot: string): {
  artifactRoot: string;
  deploymentSecretsRoot: string;
} {
  if (process.platform === "win32") throw new Error("production ACL proof is unavailable on Windows");
  const canonicalArtifactRoot = canonicalExternalRoot(artifactRoot, repoRoot, { mustExist: true });
  const canonicalDeploymentSecretsRoot = canonicalExternalRoot(deploymentSecretsRoot, repoRoot, { mustExist: true });
  requireDistinctNonAncestorRoots(canonicalArtifactRoot, canonicalDeploymentSecretsRoot);
  if (!privateDirectory(canonicalArtifactRoot) || !privateDirectory(canonicalDeploymentSecretsRoot)) {
    throw new Error("release roots must be private");
  }
  return { artifactRoot: canonicalArtifactRoot, deploymentSecretsRoot: canonicalDeploymentSecretsRoot };
}

function privateDirectory(path: string): boolean {
  const stat = lstatSync(path);
  return !stat.isSymbolicLink() && stat.isDirectory() && (process.platform === "win32" || (stat.mode & 0o077) === 0);
}

function requireExactInventory(root: string, expected: readonly string[]): void {
  if (!sameValues(readdirSync(root).sort(), [...expected].sort())) throw new Error("release artifact inventory is invalid");
}

function snapshotArtifacts(root: string, names: readonly string[]): Map<string, ArtifactSnapshot> {
  const snapshot = new Map<string, ArtifactSnapshot>();
  for (const name of names) {
    const path = join(root, name);
    const flags = constants.O_RDONLY | (process.platform === "win32" ? 0 : constants.O_NOFOLLOW);
    const descriptor = openSync(path, flags);
    try {
      const before = fstatSync(descriptor);
      if (!before.isFile() || before.size < 2 || before.size > maximumArtifactBytes ||
        (process.platform !== "win32" && (before.mode & 0o077) !== 0)) {
        throw new Error("release artifact entry is invalid");
      }
      const bytes = readFileSync(descriptor);
      const after = fstatSync(descriptor);
      if (statIdentity(before) !== statIdentity(after) || bytes.length !== before.size) {
        throw new Error("release artifact changed while being read");
      }
      snapshot.set(name, {
        value: parseUniqueJSON(bytes.toString("utf8")),
        sha256: createHash("sha256").update(bytes).digest("hex"),
        stat: statIdentity(before),
      });
    } finally {
      closeSync(descriptor);
    }
  }
  return snapshot;
}

function requireSnapshotUnchanged(
  root: string,
  snapshot: Map<string, ArtifactSnapshot>,
  names: readonly string[],
): void {
  requireExactInventory(root, names);
  for (const name of names) {
    const stat = lstatSync(join(root, name));
    if (stat.isSymbolicLink() || !stat.isFile() || statIdentity(stat) !== snapshot.get(name)?.stat) {
      throw new Error("release artifact inventory drifted");
    }
  }
}

function snapshotValues(
  snapshot: Map<string, ArtifactSnapshot>,
  names: readonly string[] = [...snapshot.keys()],
): Map<string, unknown> {
  return new Map(names.map((name) => [name, snapshot.get(name)?.value]));
}

function snapshotHashes(
  snapshot: Map<string, ArtifactSnapshot>,
  names: readonly string[] = [...snapshot.keys()],
): Record<string, string> {
  return Object.fromEntries(names.map((name) => {
    const hash = snapshot.get(name)?.sha256;
    if (hash === undefined) throw new Error("release artifact snapshot is incomplete");
    return [name, hash];
  }));
}

function statIdentity(stat: { dev: number | bigint; ino: number | bigint; mode: number; size: number; mtimeMs: number; ctimeMs: number }): string {
  return [stat.dev, stat.ino, stat.mode, stat.size, stat.mtimeMs, stat.ctimeMs].join(":");
}

function requireReleaseArtifactSchemas(
  parsed: Map<string, unknown>,
  window: string,
  repoRoot: string,
  hashes: Record<string, string>,
): string {
  const up = requireReleaseUpReport(parsed.get("rc-stack-report.json"));
  const down = requireReleaseDownReport(parsed.get("rc-stack-cleanup.json"), hashes, up.proofSHA256);
  requireProductionProviderReport(parsed.get("provider-capabilities.json"), repoRoot);
  requirePhasedReport(
    parsed.get("variant-origin-report.json"),
    "v2-029.variant-origin-report.v1",
    variantOriginPhaseIDs,
  );
  requireChecksReport(parsed.get("backup-target-report.json"), "v2-029.backup-target.v1", [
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
  requireBackupReport(parsed.get("backup-create.json"), "v2-029.backup-create.v1", [
    "backup.source_epoch_consistent",
    "backup.staging_complete",
    "backup.keyring_escrow_encrypted",
    "backup.snapshot_complete",
    "backup.repository_checked",
  ], [
    "backup.age_version",
    "backup.restic_version",
    "backup.keyring_escrow_encrypted",
    "backup.snapshot_created",
    "backup.snapshot_selected",
    "backup.repository_checked",
  ]);
  requireBackupReport(parsed.get("backup-restore-report.json"), "v2-029.backup-restore.v1", [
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
  ], [
    "backup.age_version",
    "backup.restic_version",
    "backup.repository_checked",
    "backup.snapshot_selected",
    "backup.snapshot_restored",
    "restore.decrypt-keyring",
    "restore.postgres",
    "restore.openbao-restore",
    "restore.openbao-restart-verified",
    "restore.openbao-unseal",
    "restore.go-dry-run",
    "restore.go-apply",
    "restore.reconcile-runtime-credentials",
    "restore.variant-origin",
    "restore.cleanup",
  ]);
  for (const mode of smokeModes) {
    requireSmokeReport(parsed.get(`smoke-${mode}.json`), mode, window, up.startedAt, down.finishedAt);
  }
  requireBoundProof(parsed.get("provider-capabilities.json"), up.proofSHA256);
  requireBoundProof(parsed.get("variant-origin-report.json"), up.proofSHA256);
  return up.proofSHA256;
}

function requireReleaseUpReport(value: unknown): { proof: StackRunProof; proofSHA256: string; startedAt: string } {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "command", "ok", "failed_phase_ids", "phases", "started_at", "finished_at",
    "stack_run_proof", "stack_run_proof_sha256",
  ]) || value.schema_version !== "v2-029.release-stack.v1" || value.command !== "release-up" || value.ok !== true ||
    !Array.isArray(value.failed_phase_ids) || value.failed_phase_ids.length !== 0 ||
    !validSuccessPhases(value.phases, ["release.stack_started", "release.runtime_proof_captured"]) ||
    !validTimestamp(value.started_at) || !validTimestamp(value.finished_at) ||
    new Date(value.finished_at).getTime() < new Date(value.started_at).getTime()) {
    throw new Error("release up report is invalid");
  }
  const proof = value.stack_run_proof as StackRunProof;
  const proofSHA256 = requireStackRunProof(proof);
  if (value.stack_run_proof_sha256 !== proofSHA256) throw new Error("release up proof is invalid");
  return { proof, proofSHA256, startedAt: value.started_at };
}

export function requireReleaseDownReport(
  value: unknown,
  hashes: Record<string, string>,
  proofSHA256: string,
  expectedProducerJournalSHA256?: string,
): { finishedAt: string } {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "command", "ok", "failed_phase_ids", "phases", "started_at", "finished_at",
    "stack_run_proof_sha256", "producer_journal_sha256", "observed_artifact_sha256",
  ]) || value.schema_version !== "v2-029.release-cleanup.v1" || value.command !== "release-down" ||
    value.ok !== true || value.stack_run_proof_sha256 !== proofSHA256 ||
    typeof value.producer_journal_sha256 !== "string" || !/^[a-f0-9]{64}$/.test(value.producer_journal_sha256) ||
    value.producer_journal_sha256 === "0".repeat(64) ||
    (expectedProducerJournalSHA256 !== undefined &&
      value.producer_journal_sha256 !== expectedProducerJournalSHA256) ||
    !Array.isArray(value.failed_phase_ids) || value.failed_phase_ids.length !== 0 ||
    !validSuccessPhases(value.phases, [
      "release.runtime_proof_verified", "release.artifact_journal_captured", "release.stack_stopped",
    ]) || !validTimestamp(value.started_at) || !validTimestamp(value.finished_at) ||
    new Date(value.finished_at).getTime() < new Date(value.started_at).getTime() ||
    !isObject(value.observed_artifact_sha256)) throw new Error("release down report is invalid");
  const expectedNames = releaseArtifactFiles.filter((name) => name !== "rc-stack-cleanup.json");
  if (!sameValues(Object.keys(value.observed_artifact_sha256).sort(), [...expectedNames].sort()) ||
    expectedNames.some((name) => value.observed_artifact_sha256[name] !== hashes[name])) {
    throw new Error("release artifact journal is invalid");
  }
  return { finishedAt: value.finished_at };
}

function requireProductionProviderReport(value: unknown, repoRoot: string): void {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "started_at", "finished_at", "ok", "failed_rule_ids", "checks",
    "seaweed_patch", "image_digests", "command_exits", "stack_run_proof_sha256",
  ]) || value.schema_version !== "v2-029.provider-capabilities.v1" || value.ok !== true ||
    !validTimestamp(value.started_at) || !validTimestamp(value.finished_at) ||
    new Date(value.finished_at).getTime() < new Date(value.started_at).getTime() ||
    !Array.isArray(value.failed_rule_ids) || value.failed_rule_ids.length !== 0 ||
    !validChecks(value.checks, providerCapabilityRuleIDs) ||
    !validCommandExits(value.command_exits, providerCapabilityCommandIDs) ||
    !Array.isArray(value.image_digests) || value.image_digests.length < 1 || value.image_digests.length > 16 ||
    !value.image_digests.every((item, index) => typeof item === "string" &&
      /^[a-z0-9./:_-]+@sha256:[a-f0-9]{64}$/.test(item) &&
      (index === 0 || item > value.image_digests[index - 1]))) {
    throw new Error("production provider report is invalid");
  }
  if (!isObject(value.seaweed_patch)) throw new Error("production provider report is invalid");
  const patch = value.seaweed_patch;
  if (typeof patch.rebuilt_image_id !== "string" || !/^sha256:[a-f0-9]{64}$/.test(patch.rebuilt_image_id) ||
    typeof patch.running_image_id !== "string" || !/^sha256:[a-f0-9]{64}$/.test(patch.running_image_id) ||
    typeof patch.weed_binary_sha256 !== "string" || !/^[a-f0-9]{64}$/.test(patch.weed_binary_sha256)) {
    throw new Error("production provider report is invalid");
  }
  const expected = seaweedPatchEvidence(
    verifySeaweedPatchProvenance(repoRoot),
    patch.rebuilt_image_id,
    patch.running_image_id,
    patch.weed_binary_sha256,
  );
  if (JSON.stringify(patch) !== JSON.stringify(expected)) throw new Error("production provider report is invalid");
}

function requirePhasedReport(value: unknown, schemaVersion: string, phaseIDs: readonly string[]): void {
  if (!isObject(value) || !exactKeys(value, ["schema_version", "ok", "failed_phase_ids", "phases", "stack_run_proof_sha256"]) ||
    value.schema_version !== schemaVersion || value.ok !== true ||
    !Array.isArray(value.failed_phase_ids) || value.failed_phase_ids.length !== 0 ||
    !validSuccessPhases(value.phases, phaseIDs)) throw new Error("phased report is invalid");
}

function validSuccessPhases(value: unknown, expected?: readonly string[]): boolean {
  if (!Array.isArray(value) || value.length < 1 || value.length > 32 ||
    (expected !== undefined && value.length !== expected.length)) return false;
  const seen = new Set<string>();
  return value.every((phase, index) => {
    if (!isObject(phase) || !exactKeys(phase, ["phase_id", "ok", "exit_code"]) ||
      typeof phase.phase_id !== "string" || !/^[a-z0-9][a-z0-9._-]{0,63}$/.test(phase.phase_id) ||
      (expected !== undefined && phase.phase_id !== expected[index]) || seen.has(phase.phase_id) ||
      phase.ok !== true || phase.exit_code !== 0) return false;
    seen.add(phase.phase_id);
    return true;
  });
}

function requireChecksReport(value: unknown, schemaVersion: string, ruleIDs: readonly string[]): void {
  if (!isObject(value) || !exactKeys(value, ["schema_version", "ok", "checks"]) ||
    value.schema_version !== schemaVersion || value.ok !== true || !validChecks(value.checks, ruleIDs)) {
    throw new Error("checks report is invalid");
  }
}

function requireBackupReport(
  value: unknown,
  schemaVersion: string,
  ruleIDs: readonly string[],
  commandIDs: readonly string[],
): void {
  if (!isObject(value) || !exactKeys(value, ["schema_version", "ok", "tool_versions", "checks", "command_exits"]) ||
    value.schema_version !== schemaVersion || value.ok !== true || !isObject(value.tool_versions) ||
    !exactKeys(value.tool_versions, ["restic", "age"]) ||
    value.tool_versions.restic !== "0.18.1" || value.tool_versions.age !== "1.3.1" ||
    !validChecks(value.checks, ruleIDs) || !validCommandExits(value.command_exits, commandIDs)) {
    throw new Error("backup report is invalid");
  }
}

function validChecks(value: unknown, ruleIDs: readonly string[]): boolean {
  return Array.isArray(value) && value.length === ruleIDs.length &&
    value.every((check, index) => isObject(check) && exactKeys(check, ["rule_id", "ok"]) &&
      check.rule_id === ruleIDs[index] && check.ok === true);
}

function validCommandExits(value: unknown, commandIDs: readonly string[]): boolean {
  return Array.isArray(value) && value.length === commandIDs.length &&
    value.every((entry, index) => isObject(entry) && exactKeys(entry, ["command_id", "exit_code"]) &&
      entry.command_id === commandIDs[index] && entry.exit_code === 0);
}

function requireSmokeReport(
  value: unknown,
  mode: typeof smokeModes[number],
  window: string,
  startedAt: string,
  finishedAt: string,
): void {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "spec_id", "window", "environment", "mode", "actor_role", "request_id",
    "result", "checked_at", "artifact_path", "artifacts", "checks",
  ]) || value.schema_version !== "production-smoke-result.v1" || value.spec_id !== "V2-029" ||
    value.window !== window || value.environment !== "staging" || value.mode !== mode ||
    value.actor_role !== "role:sre_oncall" ||
    value.request_id !== `req_v2_029_${mode.replaceAll("-", "_")}_001` ||
    value.result !== "passed" || !validTimestamp(value.checked_at) ||
    new Date(value.checked_at).getTime() < new Date(startedAt).getTime() ||
    new Date(value.checked_at).getTime() > new Date(finishedAt).getTime() ||
    value.artifact_path !== `docs/release/production-readiness/v2-029/evidence/${mode}.${window}.json` ||
    !validRelativeArtifactPaths(value.artifacts) || !Array.isArray(value.checks) ||
    value.checks.length < 1 || value.checks.length > 32 ||
    !value.checks.every((check) => isObject(check) &&
      exactKeys(check, ["code", "status", "message", "owner", "action", "paths"]) &&
      typeof check.code === "string" && /^V2-029-[A-Z0-9-]{1,64}$/.test(check.code) &&
      check.status === "pass" && check.owner === "Platform/SRE" &&
      typeof check.message === "string" && check.message.length > 0 && check.message.length <= 512 &&
      check.action === "No action required." && validRelativeArtifactPaths(check.paths))) {
    throw new Error("smoke report is invalid");
  }
}

function requireBoundProof(value: unknown, expected: string): void {
  if (!isObject(value) || value.stack_run_proof_sha256 !== expected) {
    throw new Error("release report stack proof is invalid");
  }
}

function requireStackRunProof(value: unknown): string {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "stack_run_id", "compose_sha256", "project_name", "container_name", "seaweed_runtime_proof",
  ]) || value.schema_version !== "v2-029.stack-run-proof.v1" ||
    typeof value.stack_run_id !== "string" || !/^run-[a-f0-9]{32}$/.test(value.stack_run_id) ||
    typeof value.compose_sha256 !== "string" || !/^[a-f0-9]{64}$/.test(value.compose_sha256) ||
    typeof value.project_name !== "string" || !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(value.project_name) ||
    typeof value.container_name !== "string" || !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(value.container_name)) {
    throw new Error("release stack proof is invalid");
  }
  requireSeaweedRuntimeProof(value.seaweed_runtime_proof);
  return createHash("sha256").update(JSON.stringify(value)).digest("hex");
}

function validRelativeArtifactPaths(value: unknown): boolean {
  return Array.isArray(value) && value.length <= 32 && value.every((path) =>
    typeof path === "string" && /^[A-Za-z0-9][A-Za-z0-9._/-]{0,255}$/.test(path) &&
    !deploymentPath.test(path) && !path.split("/").includes(".."));
}

function requireSecretFreeArtifacts(parsed: Map<string, unknown>): void {
  if ([...parsed.values()].some((value) => containsSecretMaterial(value))) {
    throw new Error("release artifacts contain secret material");
  }
}

function requireCandidateManifest(value: unknown): CandidateManifest {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "verified_implementation_sha", "window", "artifact_root_external",
    "deployment_secrets_root_external", "roots_disjoint", "stack_run_proof_sha256", "artifact_sha256",
  ]) || value.schema_version !== "v2-029.candidate-manifest.v1" ||
    value.artifact_root_external !== true || value.deployment_secrets_root_external !== true ||
    value.roots_disjoint !== true || !isObject(value.artifact_sha256) ||
    typeof value.stack_run_proof_sha256 !== "string" || !/^[a-f0-9]{64}$/.test(value.stack_run_proof_sha256) ||
    !sameValues(Object.keys(value.artifact_sha256).sort(), [...releaseArtifactFiles]) ||
    !Object.values(value.artifact_sha256).every((hash) => typeof hash === "string" && /^[a-f0-9]{64}$/.test(hash))) {
    throw new Error("candidate manifest is invalid");
  }
  requireImplementationSHA(value.verified_implementation_sha);
  requireReleaseWindow(value.window);
  return value as CandidateManifest;
}

function requireImplementationSHA(value: unknown): asserts value is string {
  if (typeof value !== "string" || !/^[a-f0-9]{40}$/.test(value)) {
    throw new Error("verified implementation SHA is invalid");
  }
}

function requireReleaseWindow(value: unknown): asserts value is string {
  if (typeof value !== "string" || !/^v2-029-rc-[0-9]{3}$/.test(value)) {
    throw new Error("release window is invalid");
  }
}

function sameValues(left: readonly string[], right: readonly string[]): boolean {
  return JSON.stringify(left) === JSON.stringify(right);
}

function exactKeys(value: Record<string, unknown>, expected: readonly string[]): boolean {
  return JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...expected].sort());
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
