import { lstatSync, readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";

import { canonicalExternalRoot } from "./upload-rc-external-paths.ts";
import { seaweedPatchEvidence, type SeaweedPatchProvenance, verifySeaweedPatchProvenance } from "./upload-rc-seaweed-patch.ts";
import { isSyntheticInstanceID } from "./upload-rc-synthetic-contract.ts";

const artifactFiles = ["provider-capabilities.json", "rc-stack-cleanup.json", "rc-stack-report.json"] as const;
export const testUpPhases = [
  "synthetic.fixtures_prepared",
  "synthetic.test_override_verified",
  "synthetic.compose_authority_frozen",
  "synthetic.seaweed_patch_source_verified",
  "synthetic.seaweed_patch_built",
  "synthetic.seaweed_patch_image_verified",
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
  "synthetic.seaweed_runtime_image_verified",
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
] as const;
const maximumArtifactBytes = 64 * 1024;
const maximumArtifactEntries = 32;
const sensitiveKey = /^(?:accessor|client_token|credential|credentials|initial_root_token|private_key|root_token|secret|secret_key|shamir_shares?|token|unseal_keys?|unseal_shares?)$/i;
const privateKeyMaterial = /-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----/;
const authorityMaterial = /(?:aws_access_key_id|aws_secret_access_key|\b(?:hvs|hvb)\.[A-Za-z0-9._-]{8,})/i;
const deploymentPath = /^(?:[A-Za-z]:[\\/]|\\\\|\/)/;

type ArtifactCheck = { rule_id: string; ok: boolean };
export type ArtifactRootReport = {
  schema_version: "v2-029.artifact-root.v1";
  ok: boolean;
  failed_rule_ids: string[];
  file_names: string[];
  checks: ArtifactCheck[];
};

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

  const upInstanceID = validOperatorReportInstanceID(parsed.get("rc-stack-report.json"), "test-up", testUpPhases);
  checks.push({ rule_id: "artifact.test_up_required", ok: upInstanceID !== undefined });
  const cleanupInstanceID = validOperatorReportInstanceID(parsed.get("rc-stack-cleanup.json"), "test-down", testDownPhases);
  checks.push({ rule_id: "artifact.cleanup_required", ok: cleanupInstanceID !== undefined });
  let seaweedProvenance: SeaweedPatchProvenance | undefined;
  try {
    seaweedProvenance = verifySeaweedPatchProvenance(repoRoot);
  } catch {
    seaweedProvenance = undefined;
  }
  const capabilityInstanceID = seaweedProvenance === undefined
    ? undefined
    : validProviderCapabilitiesInstanceID(parsed.get("provider-capabilities.json"), seaweedProvenance);
  checks.push({ rule_id: "artifact.provider_capabilities_required", ok: capabilityInstanceID !== undefined });
  checks.push({
    rule_id: "artifact.synthetic_instance_binding",
    ok: upInstanceID !== undefined && cleanupInstanceID !== undefined && capabilityInstanceID !== undefined &&
      upInstanceID === cleanupInstanceID && upInstanceID === capabilityInstanceID,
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
  if (!isObject(value) || !exactKeys(value, ["schema_version", "command", "ok", "failed_phase_ids", "phases", "synthetic_instance_id"]) ||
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

export function validProviderCapabilitiesInstanceID(value: unknown, seaweedProvenance: SeaweedPatchProvenance): string | undefined {
  if (!isObject(value) || !exactKeys(value, [
    "schema_version", "synthetic_instance_id", "started_at", "finished_at", "ok", "failed_rule_ids",
    "checks", "seaweed_patch", "image_digests", "command_exits",
  ]) || value.schema_version !== "v2-029.provider-capabilities.v1" || !isSyntheticInstanceID(value.synthetic_instance_id) ||
    !validTimestamp(value.started_at) || !validTimestamp(value.finished_at) ||
    new Date(value.finished_at).getTime() < new Date(value.started_at).getTime() || value.ok !== true ||
    !Array.isArray(value.failed_rule_ids) || value.failed_rule_ids.length !== 0 || !Array.isArray(value.checks) ||
    value.checks.length !== providerCapabilityRuleIDs.length || !Array.isArray(value.image_digests) ||
    value.image_digests.length === 0 || value.image_digests.length > 16 || !Array.isArray(value.command_exits) ||
    value.command_exits.length !== providerCapabilityCommandIDs.length) return undefined;
  const checksValid = value.checks.every((check, index) => isObject(check) && exactKeys(check, ["rule_id", "ok"]) &&
    check.rule_id === providerCapabilityRuleIDs[index] && check.ok === true);
  const imageDigestPattern = /^[a-z0-9./:_-]+@sha256:[a-f0-9]{64}$/;
  const imagesValid = value.image_digests.every((image, index) => typeof image === "string" && imageDigestPattern.test(image) &&
    (index === 0 || image > value.image_digests[index - 1]));
  const seaweedPatchValid = isObject(value.seaweed_patch) && typeof value.seaweed_patch.rebuilt_image_id === "string" &&
    /^sha256:[a-f0-9]{64}$/.test(value.seaweed_patch.rebuilt_image_id) &&
    typeof value.seaweed_patch.running_image_id === "string" && /^sha256:[a-f0-9]{64}$/.test(value.seaweed_patch.running_image_id) &&
    typeof value.seaweed_patch.weed_binary_sha256 === "string" && /^[a-f0-9]{64}$/.test(value.seaweed_patch.weed_binary_sha256) &&
    JSON.stringify(value.seaweed_patch) === JSON.stringify(seaweedPatchEvidence(
      seaweedProvenance,
      value.seaweed_patch.rebuilt_image_id,
      value.seaweed_patch.running_image_id,
      value.seaweed_patch.weed_binary_sha256,
    ));
  const exitsValid = value.command_exits.every((entry, index) => isObject(entry) && exactKeys(entry, ["command_id", "exit_code"]) &&
    entry.command_id === providerCapabilityCommandIDs[index] && entry.exit_code === 0);
  return checksValid && seaweedPatchValid && imagesValid && exitsValid ? value.synthetic_instance_id : undefined;
}

function validTimestamp(value: unknown): value is string {
  return typeof value === "string" && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$/.test(value) &&
    new Date(value).toISOString() === value;
}

function containsSecretMaterial(value: unknown, key = ""): boolean {
  if (sensitiveKey.test(key)) return true;
  if (typeof value === "string") return privateKeyMaterial.test(value) || authorityMaterial.test(value) || deploymentPath.test(value);
  if (Array.isArray(value)) return value.some((item) => containsSecretMaterial(item));
  if (isObject(value)) return Object.entries(value).some(([name, item]) => containsSecretMaterial(item, name));
  return false;
}

function exactKeys(value: Record<string, unknown>, expected: readonly string[]): boolean {
  return JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...expected].sort());
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
