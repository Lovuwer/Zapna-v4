import { lstatSync, readFileSync, realpathSync } from "node:fs";
import { isAbsolute, relative, resolve } from "node:path";
import { parse as parseYAML } from "yaml";

import { verifyComposeModel, type ComposePolicyReport, type PolicyCheck } from "./upload-rc-compose-policy.ts";
import { renderComposeJSON, renderComposeJSONFiles, validateUnresolvedDeploymentSecrets } from "./upload-rc-compose-render.ts";
import {
  syntheticComposeProjectName,
  syntheticNetworkSubnetEnvironment,
  syntheticNetworkSubnetVariable,
  uploadRCSyntheticNetworkNames,
  uploadRCSyntheticSecretFiles,
} from "./upload-rc-synthetic-contract.ts";
import { uploadRCCoreSyntheticRuntimeEnvironment } from "./upload-rc-contract.ts";

type ComposeObject = Record<string, unknown>;

export type SyntheticOverrideCheck = PolicyCheck;

export type SyntheticOverrideReport = ComposePolicyReport & {
  baseComposeJSON: string;
  mergedComposeJSON: string;
};

export function renderSyntheticComposeOverride(baseComposePath: string, testComposePath: string, syntheticRoot: string): SyntheticOverrideReport {
  const { baseModel, mergedModel, overrideModel } = renderSyntheticComposeModels(baseComposePath, testComposePath, syntheticRoot);
  const report = verifySyntheticComposePolicy(baseModel, mergedModel, overrideModel, syntheticRoot);
  return {
    ...report,
    baseComposeJSON: `${JSON.stringify(baseModel)}\n`,
    mergedComposeJSON: `${JSON.stringify(mergedModel)}\n`,
  };
}

export function renderSyntheticComposeModels(baseComposePath: string, testComposePath: string, syntheticRoot: string): {
  baseModel: unknown;
  mergedModel: unknown;
  overrideModel: unknown;
} {
  const projectName = syntheticComposeProjectName(syntheticRoot);
  const baseEnvironment = validateUnresolvedDeploymentSecrets(renderComposeJSON(baseComposePath, true, {}, projectName), baseComposePath);
  const base = renderComposeJSON(baseComposePath, false, baseEnvironment, projectName);
  const environment = {
    ...baseEnvironment,
    ZAPNA_V2_029_TEST_SECRETS_ROOT: syntheticRoot,
    ...syntheticNetworkSubnetEnvironment(syntheticRoot),
  };
  const merged = renderComposeJSONFiles([baseComposePath, testComposePath], false, environment, projectName);
  let override: unknown;
  try {
    override = parseYAML(readFileSync(testComposePath, "utf8"));
  } catch {
    throw new Error("synthetic Compose override is invalid");
  }
  return { baseModel: base, mergedModel: merged, overrideModel: override };
}

export function verifySyntheticOverrideInvariants(baseModel: unknown, mergedModel: unknown, overrideModel: unknown, syntheticRoot: string): SyntheticOverrideCheck[] {
  const base = isObject(baseModel) ? baseModel : {};
  const merged = isObject(mergedModel) ? mergedModel : {};
  const override = isObject(overrideModel) ? overrideModel : {};
  const rendered = renderedSyntheticInvariants(base, merged, syntheticRoot);
  const overrideSecrets = isObject(override.secrets) ? override.secrets : {};
  const overrideServices = isObject(override.services) ? override.services : {};
  const overrideNetworks = isObject(override.networks) ? override.networks : {};
  const expectedSecretNames = Object.keys(uploadRCSyntheticSecretFiles).sort();
  const overrideSecretSourcesExact = JSON.stringify(Object.keys(overrideSecrets).sort()) === JSON.stringify(expectedSecretNames) &&
    expectedSecretNames.every((name) => {
      const definition = overrideSecrets[name];
      const expectedSource = `\${ZAPNA_V2_029_TEST_SECRETS_ROOT:?synthetic test secrets root required}/${uploadRCSyntheticSecretFiles[name as keyof typeof uploadRCSyntheticSecretFiles]}`;
      return isObject(definition) && exactObjectKeys(definition, ["file"]) && definition.file === expectedSource;
    });
  const additiveOnly = exactObjectKeys(override, ["networks", "secrets", "services"]) &&
    syntheticRuntimeOverrideIsExact(overrideServices) &&
    syntheticNetworkOverrideIsExact(overrideNetworks) &&
    rendered.additiveOnly;
  const secretRootOnly = overrideSecretSourcesExact && rendered.mergedSecretRootOnly;
  return [
    { rule_id: "test_override.additive_only", ok: additiveOnly, services: additiveOnly ? [] : ["compose.test"], images: [] },
    { rule_id: "test_override.synthetic_secret_root_only", ok: secretRootOnly, services: secretRootOnly ? [] : ["compose.test"], images: [] },
    { rule_id: "test_override.synthetic_project_bound", ok: rendered.projectOwned, services: rendered.projectOwned ? [] : ["compose.test"], images: [] },
  ];
}

export function verifySyntheticComposePolicy(baseModel: unknown, mergedModel: unknown, overrideModel: unknown, syntheticRoot: string): ComposePolicyReport {
  const baseReport = verifyComposeModel(baseModel);
  const mergedReport = verifyComposeModel(mergedModel, { syntheticRuntime: true });
  const checks = [
    ...scopeChecks("base", baseReport.checks),
    ...scopeChecks("merged", mergedReport.checks),
    ...verifySyntheticOverrideInvariants(baseModel, mergedModel, overrideModel, syntheticRoot),
  ];
  return composePolicyReport(mergedReport, checks);
}

export function verifyFrozenSyntheticComposePolicy(baseModel: unknown, mergedModel: unknown, syntheticRoot: string, repoRoot: string): ComposePolicyReport {
  const base = isObject(baseModel) ? baseModel : {};
  const merged = isObject(mergedModel) ? mergedModel : {};
  const baseReport = verifyComposeModel(base);
  const mergedReport = verifyComposeModel(merged, { syntheticRuntime: true });
  const rendered = renderedSyntheticInvariants(base, merged, syntheticRoot);
  const cleanupSafe = cleanupSafeBaseModel(base, repoRoot);
  const checks: PolicyCheck[] = [
    ...scopeChecks("base", baseReport.checks),
    ...scopeChecks("merged", mergedReport.checks),
    { rule_id: "frozen.additive_only", ok: rendered.additiveOnly, services: rendered.additiveOnly ? [] : ["compose.snapshot"], images: [] },
    { rule_id: "frozen.synthetic_secret_root_only", ok: rendered.mergedSecretRootOnly, services: rendered.mergedSecretRootOnly ? [] : ["compose.snapshot"], images: [] },
    { rule_id: "frozen.synthetic_project_owned", ok: rendered.projectOwned, services: rendered.projectOwned ? [] : ["compose.snapshot"], images: [] },
    { rule_id: "frozen.cleanup_safe", ok: cleanupSafe, services: cleanupSafe ? [] : ["compose.snapshot"], images: [] },
  ];
  return composePolicyReport(mergedReport, checks);
}

function composePolicyReport(mergedReport: ComposePolicyReport, checks: PolicyCheck[]): ComposePolicyReport {
  const failedRuleIDs = checks.filter((check) => !check.ok).map((check) => check.rule_id);
  return {
    schema_version: "v2-029.compose-policy.v1",
    ok: failedRuleIDs.length === 0,
    service_names: mergedReport.service_names,
    image_refs: mergedReport.image_refs,
    failed_rule_ids: failedRuleIDs,
    checks,
  };
}

export function requireCanonicalSyntheticBaseComposePath(baseComposePath: string, repoRoot: string): string {
  const expected = resolve(repoRoot, "infra", "v2-029-upload-evidence", "compose.yaml");
  const candidate = resolve(baseComposePath);
  const stat = lstatSync(candidate);
  if (!stat.isFile() || stat.isSymbolicLink() || candidate !== expected || realpathSync.native(candidate) !== realpathSync.native(expected)) {
    throw new Error("synthetic base Compose authority is invalid");
  }
  return candidate;
}

export function requireCanonicalSyntheticTestComposePath(testComposePath: string, repoRoot: string): string {
  const expected = resolve(repoRoot, "infra", "v2-029-upload-evidence", "compose.test.yaml");
  const candidate = resolve(testComposePath);
  const stat = lstatSync(candidate);
  if (!stat.isFile() || stat.isSymbolicLink() || candidate !== expected || realpathSync.native(candidate) !== realpathSync.native(expected)) {
    throw new Error("synthetic test Compose authority is invalid");
  }
  return candidate;
}

function scopeChecks(scope: "base" | "merged", checks: readonly PolicyCheck[]): PolicyCheck[] {
  return checks.map((check) => ({ ...check, rule_id: `${scope}.${check.rule_id}` }));
}

function renderedSyntheticInvariants(base: ComposeObject, merged: ComposeObject, syntheticRoot: string): {
  additiveOnly: boolean;
  mergedSecretRootOnly: boolean;
  projectOwned: boolean;
} {
  const projectName = syntheticComposeProjectName(syntheticRoot);
  const expectedSecretNames = Object.keys(uploadRCSyntheticSecretFiles).sort();
  const mergedSecrets = isObject(merged.secrets) ? merged.secrets : {};
  const mergedSecretRootOnly = JSON.stringify(Object.keys(mergedSecrets).sort()) === JSON.stringify(expectedSecretNames) &&
    expectedSecretNames.every((name) => {
      const definition = mergedSecrets[name];
      return isObject(definition) && exactObjectKeys(definition, ["file", "name"]) &&
        definition.name === `${projectName}_${name}` && typeof definition.file === "string" &&
        resolve(definition.file) === resolve(syntheticRoot, uploadRCSyntheticSecretFiles[name as keyof typeof uploadRCSyntheticSecretFiles]);
    });
  return {
    additiveOnly: servicesOnlyAddSyntheticAuthority(base.services, merged.services) &&
      networksOnlyAddSyntheticIPAM(base.networks, merged.networks, syntheticRoot) &&
      JSON.stringify(base.volumes) === JSON.stringify(merged.volumes),
    mergedSecretRootOnly,
    projectOwned: namedResourcesOwned(base, projectName) && namedResourcesOwned(merged, projectName),
  };
}

function syntheticNetworkOverrideIsExact(networks: ComposeObject): boolean {
  return exactObjectKeys(networks, uploadRCSyntheticNetworkNames) &&
    uploadRCSyntheticNetworkNames.every((name) => {
      const network = networks[name];
      if (!isObject(network) || !exactObjectKeys(network, ["ipam"]) || !isObject(network.ipam) ||
        !exactObjectKeys(network.ipam, ["config"]) || !Array.isArray(network.ipam.config) ||
        network.ipam.config.length !== 1) return false;
      const config = network.ipam.config[0];
      return isObject(config) && exactObjectKeys(config, ["subnet"]) &&
        config.subnet === `\${${syntheticNetworkSubnetVariable(name)}:?synthetic network subnet required}`;
    });
}

function networksOnlyAddSyntheticIPAM(baseNetworks: unknown, mergedNetworks: unknown, syntheticRoot: string): boolean {
  if (!isObject(baseNetworks) || !isObject(mergedNetworks) ||
    !exactObjectKeys(baseNetworks, uploadRCSyntheticNetworkNames) ||
    !exactObjectKeys(mergedNetworks, uploadRCSyntheticNetworkNames)) return false;
  const expected = syntheticNetworkSubnetEnvironment(syntheticRoot);
  const normalizedMerged = JSON.parse(JSON.stringify(mergedNetworks)) as ComposeObject;
  for (const name of uploadRCSyntheticNetworkNames) {
    const network = normalizedMerged[name];
    if (!isObject(network) || !isObject(network.ipam) || !Array.isArray(network.ipam.config) ||
      network.ipam.config.length !== 1) return false;
    const config = network.ipam.config[0];
    if (!isObject(config) || !exactObjectKeys(config, ["subnet"]) ||
      config.subnet !== expected[syntheticNetworkSubnetVariable(name)]) return false;
    network.ipam = {};
  }
  return JSON.stringify(baseNetworks) === JSON.stringify(normalizedMerged);
}

function syntheticRuntimeOverrideIsExact(services: ComposeObject): boolean {
  const serviceNames = ["upload-cache-candidate", "core", "upload-rollback-drill"];
  return exactObjectKeys(services, serviceNames) && serviceNames.every((name) => {
    const service = services[name];
    const expectedEnvironment = name === "upload-cache-candidate"
      ? ["ZAPNA_CORE_ENVIRONMENT"]
      : ["ZAPNA_CORE_ENVIRONMENT", uploadRCCoreSyntheticRuntimeEnvironment];
    return isObject(service) && exactObjectKeys(service, ["environment"]) && isObject(service.environment) &&
      exactObjectKeys(service.environment, expectedEnvironment) &&
      service.environment.ZAPNA_CORE_ENVIRONMENT === "local" &&
      (name === "upload-cache-candidate" ||
        service.environment[uploadRCCoreSyntheticRuntimeEnvironment] === "true");
  });
}

function servicesOnlyAddSyntheticAuthority(baseServices: unknown, mergedServices: unknown): boolean {
  const serviceNames = ["upload-cache-candidate", "core", "upload-rollback-drill"];
  if (!isObject(baseServices) || !isObject(mergedServices) || !serviceNames.every((name) => {
    const base = baseServices[name];
    const merged = mergedServices[name];
    return isObject(base) && isObject(merged) && isObject(base.environment) && isObject(merged.environment) &&
      base.environment.ZAPNA_CORE_ENVIRONMENT === "staging" &&
      merged.environment.ZAPNA_CORE_ENVIRONMENT === "local" &&
      (name === "upload-cache-candidate" ||
        (base.environment[uploadRCCoreSyntheticRuntimeEnvironment] === undefined &&
          merged.environment[uploadRCCoreSyntheticRuntimeEnvironment] === "true"));
  })) return false;
  const normalizedMerged = JSON.parse(JSON.stringify(mergedServices)) as ComposeObject;
  for (const name of serviceNames) {
    const service = normalizedMerged[name];
    if (!isObject(service) || !isObject(service.environment)) return false;
    service.environment.ZAPNA_CORE_ENVIRONMENT = "staging";
    delete service.environment[uploadRCCoreSyntheticRuntimeEnvironment];
  }
  return JSON.stringify(baseServices) === JSON.stringify(normalizedMerged);
}

function namedResourcesOwned(model: ComposeObject, projectName: string): boolean {
  if (model.name !== projectName) return false;
  for (const collectionName of ["networks", "volumes", "secrets"] as const) {
    const collection = model[collectionName];
    if (!isObject(collection)) return false;
    for (const [logicalName, definition] of Object.entries(collection)) {
      if (!isObject(definition) || definition.name !== `${projectName}_${logicalName}` ||
        (definition.external !== undefined && definition.external !== false)) return false;
    }
  }
  return true;
}

function cleanupSafeBaseModel(model: ComposeObject, repoRoot: string): boolean {
  if (!isObject(model.services) || !isObject(model.volumes)) return false;
  const trustedBindRoot = resolve(repoRoot, "infra", "v2-029-upload-evidence");
  const trustedSharedBindFiles = new Set([
    resolve(repoRoot, "infra", "v2-026-docker-evidence", "kratos", "identity.schema.json"),
    resolve(repoRoot, "infra", "v2-026-docker-evidence", "kratos", "msg91-login-code.template.jsonnet"),
  ]);
  for (const service of Object.values(model.services)) {
    if (!isObject(service) || service.container_name !== undefined || service.pre_stop !== undefined || service.post_start !== undefined ||
      service.volumes_from !== undefined || !commandShapeIsSafe(service.command) || !commandShapeIsSafe(service.entrypoint)) return false;
    if (service.volumes === undefined) continue;
    if (!Array.isArray(service.volumes)) return false;
    for (const mount of service.volumes) {
      if (!isObject(mount) || typeof mount.source !== "string" || typeof mount.target !== "string") return false;
      if (mount.type === "bind") {
        if (!exactObjectKeys(mount, ["type", "source", "target", "read_only", "bind"]) || mount.read_only !== true || !isObject(mount.bind) ||
          (!pathIsWithin(trustedBindRoot, mount.source) && !trustedSharedBindFiles.has(resolve(mount.source)))) return false;
      } else if (mount.type === "volume") {
        if (!exactObjectKeys(mount, ["type", "source", "target", "volume"]) || !isObject(mount.volume) || !isObject(model.volumes[mount.source])) return false;
      } else {
        return false;
      }
    }
  }
  return true;
}

function commandShapeIsSafe(value: unknown): boolean {
  return value === undefined || value === null ||
    (Array.isArray(value) && value.length <= 128 && value.every((item) => typeof item === "string" && item.length > 0 && item.length <= 4096));
}

function pathIsWithin(parent: string, candidate: string): boolean {
  const child = relative(resolve(parent), resolve(candidate));
  return child !== "" && !child.startsWith("..") && !isAbsolute(child);
}

function exactObjectKeys(value: ComposeObject, expected: readonly string[]): boolean {
  return JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...expected].sort());
}

function isObject(value: unknown): value is ComposeObject {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
