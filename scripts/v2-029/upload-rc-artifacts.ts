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
import { parseUniqueJSON } from "./upload-unique-json.ts";
import {
  validateReleaseProducerPublicKey,
  verifyEmbeddedReleaseProducerEntries,
} from "./upload-release-producer-session.ts";

export { parseUniqueJSON } from "./upload-unique-json.ts";

const artifactFiles = ["provider-capabilities.json", "rc-stack-cleanup.json", "rc-stack-report.json"] as const;
export const releaseArtifactFiles = [
  "backup-create.json",
  "backup-restore-report.json",
  "backup-target-report.json",
  "provider-capabilities.json",
  "rc-stack-cleanup.json",
  "rc-stack-report.json",
  "rollback-drill-report.json",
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
type LiveSmokeEvidenceKind = "check" | "command" | "phase";
type LiveSmokeScenarioAuthority = {
  artifact: typeof releaseArtifactFiles[number];
  evidence_kind: LiveSmokeEvidenceKind;
  evidence_id: string;
};
export const v2029LiveSmokeScenarioAuthority: Record<typeof smokeModes[number], Record<string, LiveSmokeScenarioAuthority>> = {
  "upload-provider-contract": Object.fromEntries([
    ["presigned_post_finalize", "provider.presigned_constraints"],
    ["wrong_type_rejected", "provider.validation_contract_pass_verified"],
    ["wrong_size_rejected", "provider.validation_contract_pass_verified"],
    ["wrong_checksum_rejected", "provider.validation_contract_pass_verified"],
    ["policy_field_injection_rejected", "provider.s3_integration_pass_verified"],
    ["adversarial_container_rejected", "provider.s3_integration_pass_verified"],
    ["aead_context_binding", "provider.reference_key_rotation_pass_verified"],
    ["key_rotation_inventory", "provider.reference_key_rotation_pass_verified"],
    ["clamd_clean_eicar", "provider.clamd_clean_eicar_limit_outage_pass_verified"],
    ["clamd_limit_fail_closed", "provider.clamd_archive_limit_pass_verified"],
    ["metadata_stripping", "provider.image_metadata_stripping_pass_verified"],
    ["no_storage_leak", "provider.metadata_safe_projection_pass_verified"],
    ["fresh_csv_create_finalize_ready_source", "provider.fresh_produce_end_to_end_pass_verified"],
    ["fresh_xlsx_create_finalize_ready_source", "provider.fresh_produce_end_to_end_pass_verified"],
    ["fresh_guard_isolation", "provider.fresh_produce_end_to_end_pass_verified"],
    ["fresh_idempotency_scope_isolation", "provider.fresh_produce_end_to_end_pass_verified"],
  ].map(([scenario, evidence_id]) => [scenario, {
    artifact: "provider-capabilities.json",
    evidence_kind: evidence_id === "provider.presigned_constraints" ? "check" : "command",
    evidence_id,
  }])) as Record<string, LiveSmokeScenarioAuthority>,
  "upload-scanner-outage": {
    scanner_down_fail_closed: {
      artifact: "provider-capabilities.json", evidence_kind: "command",
      evidence_id: "provider.clamd_clean_eicar_limit_outage_pass_verified",
    },
    stale_signature: {
      artifact: "provider-capabilities.json", evidence_kind: "command",
      evidence_id: "provider.clamd_freshness_fault_matrix_pass_verified",
    },
    malformed_version: {
      artifact: "provider-capabilities.json", evidence_kind: "command",
      evidence_id: "provider.clamd_freshness_fault_matrix_pass_verified",
    },
    future_signature: {
      artifact: "provider-capabilities.json", evidence_kind: "command",
      evidence_id: "provider.clamd_freshness_fault_matrix_pass_verified",
    },
    cache_boundary: {
      artifact: "provider-capabilities.json", evidence_kind: "command",
      evidence_id: "provider.clamd_freshness_fault_matrix_pass_verified",
    },
    deployment_clock_jump: {
      artifact: "provider-capabilities.json", evidence_kind: "command",
      evidence_id: "provider.clamd_freshness_fault_matrix_pass_verified",
    },
    worker_recovery: {
      artifact: "provider-capabilities.json", evidence_kind: "command",
      evidence_id: "provider.worker_lease_recovery_pass_verified",
    },
  },
  "upload-rollback": {
    create_blocked: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.create_blocked",
    },
    finalize_blocked: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.finalize_blocked",
    },
    readiness_preserved: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.readiness_preserved",
    },
    fresh_create_blocked: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.fresh_create_blocked",
    },
    fresh_finalize_blocked: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.fresh_finalize_blocked",
    },
    fresh_processing_blocked: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.fresh_processing_blocked",
    },
    fresh_readiness_preserved: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.fresh_readiness_preserved",
    },
    quarantine_preserved: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.quarantine_preserved",
    },
    audit_idempotency_preserved: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.audit_idempotency_preserved",
    },
    worker_recovery: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.worker_recovery_preserved",
    },
    published_catalog_checkout_state_unchanged: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.published_catalog_checkout_state_unchanged",
    },
    guard_state_restored: {
      artifact: "rollback-drill-report.json", evidence_kind: "check",
      evidence_id: "rollback.guard_state_restored",
    },
  },
  "upload-kms-outage": {
    warm_object_read_denied: {
      artifact: "provider-capabilities.json", evidence_kind: "command", evidence_id: "provider.kms_outage_checked",
    },
    cold_sse_kms_write_denied: {
      artifact: "provider-capabilities.json", evidence_kind: "command", evidence_id: "provider.kms_outage_checked",
    },
    cold_object_read_denied: {
      artifact: "provider-capabilities.json", evidence_kind: "command", evidence_id: "provider.kms_outage_checked",
    },
    warm_object_read_recovered: {
      artifact: "provider-capabilities.json", evidence_kind: "command", evidence_id: "provider.kms_recovery_checked",
    },
    cold_sse_kms_write_read_recovered: {
      artifact: "provider-capabilities.json", evidence_kind: "command", evidence_id: "provider.kms_recovery_checked",
    },
  },
  "upload-backup-restore": {
    source_epoch_consistent: {
      artifact: "backup-create.json", evidence_kind: "check", evidence_id: "backup.source_epoch_consistent",
    },
    staging_complete: {
      artifact: "backup-create.json", evidence_kind: "check", evidence_id: "backup.staging_complete",
    },
    keyring_escrow_encrypted: {
      artifact: "backup-create.json", evidence_kind: "check", evidence_id: "backup.keyring_escrow_encrypted",
    },
    snapshot_complete: {
      artifact: "backup-create.json", evidence_kind: "check", evidence_id: "backup.snapshot_complete",
    },
    repository_checked: {
      artifact: "backup-create.json", evidence_kind: "check", evidence_id: "backup.repository_checked",
    },
    clean_room_empty: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.clean_room_empty",
    },
    postgres_openbao_restored: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.openbao_restarted",
    },
    objects_resealed: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.objects_resealed",
    },
    credentials_rotated: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.openbao_runtime_credentials_reconciled",
    },
    variant_origin_no_cache: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.variant_origin_no_cache",
    },
    ephemeral_authority_removed: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.ephemeral_authority_removed",
    },
  },
  "upload-host-recovery": {
    new_host_empty: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.clean_room_empty",
    },
    backup_restored: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.snapshot_restored",
    },
    source_epoch_unchanged: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.source_epoch_unchanged",
    },
    target_lease_verified: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.target_lease_verified",
    },
    targets_restored: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.targets_restored",
    },
    provider_authority_resealed: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.objects_resealed",
    },
    openbao_restarted: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.openbao_restarted",
    },
    runtime_credentials_reconciled: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.openbao_runtime_credentials_reconciled",
    },
    old_host_authority_revoked: {
      artifact: "backup-restore-report.json", evidence_kind: "check", evidence_id: "restore.ephemeral_authority_removed",
    },
  },
};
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
  "synthetic.long_lived_prerequisites_started",
  "synthetic.kratos_migration_completed",
  "synthetic.kratos_started",
  "synthetic.database_baseline_completed",
  "synthetic.database_authority_completed",
  "synthetic.database_migration_completed",
  "synthetic.cache_candidate_seeded",
  "synthetic.core_started",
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
  schema_version: "v2-029.stack-run-proof.v2";
  stack_run_id: string;
  compose_sha256: string;
  project_name: string;
  container_name: string;
  producer_signing_public_key_base64: string;
  seaweed_runtime_proof: SeaweedRuntimeProof;
  core_runtime_proof: {
    container_id: string;
    running_image_id: string;
    rollback_binary_sha256: string;
    environment: "staging";
  };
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

export function requireV2029LiveSmokeFixture(
  value: unknown,
  expected: {
    mode: string;
    window: string;
    environment: string;
    actorRole: string;
    stackRunID: string;
    stackRunProofSHA256: string;
    startedAt: string;
    maximumCapturedAt: string;
  },
): asserts value is {
  captured_at: string;
  scenarios: Array<{
    scenario: string;
    result: "passed";
    artifact: string;
    evidence_kind: LiveSmokeEvidenceKind;
    evidence_id: string;
    artifact_sha256: string;
  }>;
} {
  const authority = v2029LiveSmokeScenarioAuthority[expected.mode as keyof typeof v2029LiveSmokeScenarioAuthority];
  if (!authority || !isObject(value) || !exactKeys(value, [
    "schema_version", "spec_id", "mode", "window", "environment", "actor_role", "evidence_source",
    "synthetic", "scrubbed", "execution_id", "captured_at", "stack_run_proof_sha256", "scenarios",
  ]) || value.schema_version !== "v2-029.upload-smoke.v2" || value.spec_id !== "V2-029" ||
    value.mode !== expected.mode || value.window !== expected.window ||
    value.environment !== expected.environment || value.actor_role !== expected.actorRole ||
    value.evidence_source !== "staging_execution_export" || value.synthetic !== false ||
    value.scrubbed !== true || value.execution_id !== expected.stackRunID ||
    value.stack_run_proof_sha256 !== expected.stackRunProofSHA256 ||
    !validTimestamp(value.captured_at) || !validTimestamp(expected.startedAt) ||
    !validTimestamp(expected.maximumCapturedAt) ||
    new Date(value.captured_at).getTime() < new Date(expected.startedAt).getTime() ||
    new Date(value.captured_at).getTime() > new Date(expected.maximumCapturedAt).getTime() ||
    !Array.isArray(value.scenarios)) {
    throw new Error("live smoke fixture is invalid");
  }
  const expectedScenarios = Object.entries(authority);
  if (value.scenarios.length !== expectedScenarios.length ||
    !value.scenarios.every((scenario, index) => {
      const [scenarioName, expectedAuthority] = expectedScenarios[index];
      return isObject(scenario) && exactKeys(scenario, [
        "scenario", "result", "artifact", "evidence_kind", "evidence_id", "artifact_sha256",
      ]) && scenario.scenario === scenarioName && scenario.result === "passed" &&
        scenario.artifact === expectedAuthority.artifact &&
        scenario.evidence_kind === expectedAuthority.evidence_kind &&
        scenario.evidence_id === expectedAuthority.evidence_id &&
        typeof scenario.artifact_sha256 === "string" && /^[a-f0-9]{64}$/.test(scenario.artifact_sha256);
    })) {
    throw new Error("live smoke scenario inventory is invalid");
  }
}

export function requireV2029LiveSmokeArtifact(
  value: unknown,
  scenario: {
    artifact: string;
    evidence_kind: LiveSmokeEvidenceKind;
    evidence_id: string;
  },
  stackRunProofSHA256: string,
): void {
  if (!isObject(value) || value.ok !== true) throw new Error("live smoke artifact is invalid");
  if (scenario.artifact === "provider-capabilities.json") {
    if (value.schema_version !== "v2-029.provider-capabilities.v1" ||
      value.stack_run_proof_sha256 !== stackRunProofSHA256 ||
      !Array.isArray(value.failed_rule_ids) || value.failed_rule_ids.length !== 0) {
      throw new Error("live smoke provider artifact is invalid");
    }
  } else if (scenario.artifact === "variant-origin-report.json") {
    if (value.schema_version !== "v2-029.variant-origin-report.v1" ||
      value.stack_run_proof_sha256 !== stackRunProofSHA256 ||
      !Array.isArray(value.failed_rule_ids) || value.failed_rule_ids.length !== 0) {
      throw new Error("live smoke variant artifact is invalid");
    }
  } else if (scenario.artifact === "rollback-drill-report.json") {
    requireRollbackDrillReport(value, stackRunProofSHA256);
  } else if (scenario.artifact === "backup-create.json") {
    if (value.schema_version !== "v2-029.backup-create.v1" || !validRecoveryToolVersions(value.tool_versions)) {
      throw new Error("live smoke backup-create artifact is invalid");
    }
  } else if (scenario.artifact === "backup-restore-report.json") {
    if (value.schema_version !== "v2-029.backup-restore.v1" || !validRecoveryToolVersions(value.tool_versions)) {
      throw new Error("live smoke backup-restore artifact is invalid");
    }
  } else if (scenario.artifact === "backup-target-report.json") {
    if (value.schema_version !== "v2-029.backup-target.v1") {
      throw new Error("live smoke backup-target artifact is invalid");
    }
  } else {
    throw new Error("live smoke artifact authority is invalid");
  }
  const collection = scenario.evidence_kind === "check"
    ? value.checks
    : scenario.evidence_kind === "command"
      ? value.command_exits
      : value.phases;
  const idKey = scenario.evidence_kind === "check"
    ? "rule_id"
    : scenario.evidence_kind === "command"
      ? "command_id"
      : "phase_id";
  if (!Array.isArray(collection) || !collection.some((entry) =>
    isObject(entry) && entry[idKey] === scenario.evidence_id &&
    (scenario.evidence_kind === "command" ? entry.exit_code === 0 : entry.ok === true))) {
    throw new Error("live smoke scenario evidence is invalid");
  }
}

function validRecoveryToolVersions(value: unknown): boolean {
  return isObject(value) && exactKeys(value, ["restic", "age"]) &&
    value.restic === "0.18.1" && value.age === "1.3.1";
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
  const down = requireReleaseDownReport(parsed.get("rc-stack-cleanup.json"), hashes, up.proof);
  requireProductionProviderReport(parsed.get("provider-capabilities.json"), repoRoot);
  requireRollbackDrillReport(parsed.get("rollback-drill-report.json"), up.proofSHA256);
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
    "restore.cleanroom-verified",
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
    requireSmokeReport(
      parsed.get(`smoke-${mode}.json`),
      mode,
      window,
      up.startedAt,
      down.finishedAt,
      up.proof.stack_run_id,
      up.proofSHA256,
      hashes,
    );
  }
  requireBoundProof(parsed.get("provider-capabilities.json"), up.proofSHA256);
  requireBoundProof(parsed.get("variant-origin-report.json"), up.proofSHA256);
  return up.proofSHA256;
}

export const rollbackDrillRuleIDs = [
  "rollback.create_blocked",
  "rollback.finalize_blocked",
  "rollback.readiness_preserved",
  "rollback.fresh_create_blocked",
  "rollback.fresh_finalize_blocked",
  "rollback.fresh_processing_blocked",
  "rollback.fresh_readiness_preserved",
  "rollback.quarantine_preserved",
  "rollback.audit_idempotency_preserved",
  "rollback.worker_recovery_preserved",
  "rollback.published_catalog_checkout_state_unchanged",
  "rollback.guard_state_restored",
] as const;

export function requireRollbackDrillReport(value: unknown, stackRunProofSHA256: string): void {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "ok", "failed_rule_ids", "stack_run_proof_sha256",
    "started_at", "finished_at", "checks",
  ]) || value.schema_version !== "v2-029.rollback-drill.v1" || value.ok !== true ||
    value.stack_run_proof_sha256 !== stackRunProofSHA256 ||
    !Array.isArray(value.failed_rule_ids) || value.failed_rule_ids.length !== 0 ||
    !validTimestamp(value.started_at) || !validTimestamp(value.finished_at) ||
    new Date(value.finished_at).getTime() < new Date(value.started_at).getTime() ||
    !validChecks(value.checks, rollbackDrillRuleIDs)) {
    throw new Error("rollback drill report is invalid");
  }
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
  proof: StackRunProof,
  expectedProducerJournalSHA256?: string,
): { finishedAt: string } {
  const proofSHA256 = requireStackRunProof(proof);
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "command", "ok", "failed_phase_ids", "phases", "started_at", "finished_at",
    "stack_run_proof_sha256", "producer_journal_sha256", "producer_entries", "observed_artifact_sha256",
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
  const producerJournal = verifyEmbeddedReleaseProducerEntries(
    value.producer_entries,
    proof.stack_run_id,
    proofSHA256,
    proof.producer_signing_public_key_base64,
    hashes,
  );
  if (value.producer_journal_sha256 !== producerJournal.sha256) {
    throw new Error("release producer journal digest is invalid");
  }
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
  stackRunID: string,
  stackRunProofSHA256: string,
  hashes: Record<string, string>,
): void {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "spec_id", "window", "environment", "mode", "actor_role", "request_id",
    "result", "checked_at", "artifact_path", "artifacts", "checks", "stack_run_proof_sha256",
    "source_fixture",
  ]) || value.schema_version !== "production-smoke-result.v1" || value.spec_id !== "V2-029" ||
    value.window !== window || value.environment !== "staging" || value.mode !== mode ||
    value.actor_role !== "role:sre_oncall" ||
    value.request_id !== `req_v2_029_${mode.replaceAll("-", "_")}_001` ||
    value.result !== "passed" || !validTimestamp(value.checked_at) ||
    new Date(value.checked_at).getTime() < new Date(startedAt).getTime() ||
    new Date(value.checked_at).getTime() > new Date(finishedAt).getTime() ||
    value.stack_run_proof_sha256 !== stackRunProofSHA256 ||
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
  requireV2029LiveSmokeFixture(value.source_fixture, {
    mode,
    window,
    environment: "staging",
    actorRole: "role:sre_oncall",
    stackRunID,
    stackRunProofSHA256,
    startedAt,
    maximumCapturedAt: finishedAt,
  });
  for (const scenario of value.source_fixture.scenarios) {
    if (hashes[scenario.artifact] !== scenario.artifact_sha256) {
      throw new Error("smoke report artifact binding is invalid");
    }
  }
  const expectedArtifacts = [
    value.artifact_path,
    ...new Set(value.source_fixture.scenarios.map((scenario) => scenario.artifact)),
  ];
  if (!sameValues(value.artifacts as string[], expectedArtifacts)) {
    throw new Error("smoke report artifact inventory is invalid");
  }
}

function requireBoundProof(value: unknown, expected: string): void {
  if (!isObject(value) || value.stack_run_proof_sha256 !== expected) {
    throw new Error("release report stack proof is invalid");
  }
}

function requireStackRunProof(value: unknown): string {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "stack_run_id", "compose_sha256", "project_name", "container_name",
    "producer_signing_public_key_base64", "seaweed_runtime_proof", "core_runtime_proof",
  ]) || value.schema_version !== "v2-029.stack-run-proof.v2" ||
    typeof value.stack_run_id !== "string" || !/^run-[a-f0-9]{32}$/.test(value.stack_run_id) ||
    typeof value.compose_sha256 !== "string" || !/^[a-f0-9]{64}$/.test(value.compose_sha256) ||
    typeof value.project_name !== "string" || !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(value.project_name) ||
    typeof value.container_name !== "string" || !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(value.container_name) ||
    typeof value.producer_signing_public_key_base64 !== "string") {
    throw new Error("release stack proof is invalid");
  }
  validateReleaseProducerPublicKey(value.producer_signing_public_key_base64);
  requireSeaweedRuntimeProof(value.seaweed_runtime_proof);
  requireCoreRuntimeProof(value.core_runtime_proof);
  return createHash("sha256").update(JSON.stringify(value)).digest("hex");
}

function requireCoreRuntimeProof(value: unknown): void {
  if (!isObject(value) || !exactKeys(value, [
    "container_id", "running_image_id", "rollback_binary_sha256", "environment",
  ]) || typeof value.container_id !== "string" || !/^[a-f0-9]{64}$/.test(value.container_id) ||
    typeof value.running_image_id !== "string" || !/^sha256:[a-f0-9]{64}$/.test(value.running_image_id) ||
    typeof value.rollback_binary_sha256 !== "string" || !/^[a-f0-9]{64}$/.test(value.rollback_binary_sha256) ||
    value.environment !== "staging") {
    throw new Error("release core runtime proof is invalid");
  }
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
