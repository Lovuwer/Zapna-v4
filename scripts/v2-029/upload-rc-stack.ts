import { spawnSync } from "node:child_process";
import process from "node:process";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { uploadRCDeploymentSecretEnvironment, uploadRCProductionServices, uploadRCRequiredServices, uploadRCS3Endpoint, uploadRCServiceSecretMounts, uploadRCStorageIngressHealthcheck } from "./upload-rc-contract.ts";
import { adaptPinnedCaddyfile, verifyStorageIngressCaddyModel } from "./upload-rc-caddy.ts";
import { executeOpenBaoProvision, executeOperatorPlan, executeStorageProvision, uploadRCOperatorCommands, type OperatorCommandName } from "./upload-rc-operator.ts";
import { runProductionPreflight } from "./upload-rc-preflight.ts";
import { sanitizedDeploymentToolEnvironment } from "./upload-rc-process.ts";
import { operatorReport } from "./upload-rc-report.ts";
import { readAttendedOpenBaoInput } from "./upload-rc-secrets.ts";

const forbiddenServices = new Set(["minio", "minio-setup", "kes"]);
const privateAdminServices = new Set(["postgres", "openbao", "seaweed", "storage-ingress", "clamd"]);
const digestReference = /:[^/@]+@sha256:[a-f0-9]{64}$/;
const sensitiveEnvironmentKey = /(PASSWORD|SECRET|TOKEN|CREDENTIAL|ACCESS_KEY|PRIVATE_KEY|KMS_KEY|KEYRING|SHAMIR|UNSEAL|RECOVERY_(?:KEY|SHARE)|ROOT_TOKEN|MASTER_KEY)/i;

type ComposeObject = Record<string, unknown>;
type ComposeService = Record<string, unknown>;
type PolicyCheck = {
  rule_id: string;
  ok: boolean;
  services: string[];
  images: string[];
};

export type ComposePolicyReport = {
  schema_version: "v2-029.compose-policy.v1";
  ok: boolean;
  service_names: string[];
  image_refs: string[];
  failed_rule_ids: string[];
  checks: PolicyCheck[];
};

type Rule = {
  id: string;
  evaluate: (context: PolicyContext) => string[];
};

type PolicyContext = {
  model: ComposeObject;
  services: Record<string, ComposeService>;
  serviceNames: string[];
  images: string[];
};

const rules: Rule[] = [
  {
    id: "service.required",
    evaluate: ({ services }) => uploadRCRequiredServices.filter((name) => !services[name]),
  },
  {
    id: "service.forbidden",
    evaluate: ({ serviceNames }) => serviceNames.filter((name) => forbiddenServices.has(name)),
  },
  {
    id: "image.digest_pinned",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => typeof service.image === "string" && !digestReference.test(service.image))
      .map(([name]) => name),
  },
  {
    id: "image.linux_amd64_required",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => service.platform !== "linux/amd64")
      .map(([name]) => name),
  },
  {
    id: "service.admin_ports_private",
    evaluate: ({ services }) => entries(services)
      .filter(([name, service]) => privateAdminServices.has(name) && nonEmpty(service.ports))
      .map(([name]) => name),
  },
  {
    id: "service.host_network_forbidden",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => String(service.network_mode ?? "").toLowerCase() === "host")
      .map(([name]) => name),
  },
  {
    id: "service.network_namespace_share_forbidden",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => /^(?:service|container):/i.test(String(service.network_mode ?? "")))
      .map(([name]) => name),
  },
  {
    id: "service.privileged_forbidden",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => service.privileged === true)
      .map(([name]) => name),
  },
  {
    id: "service.cap_add_forbidden",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => nonEmpty(service.cap_add))
      .map(([name]) => name),
  },
  {
    id: "secret.literal_environment_forbidden",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => hasLiteralSecretEnvironment(service.environment))
      .map(([name]) => name),
  },
  {
    id: "service.healthcheck_required",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => !validHealthcheck(service.healthcheck))
      .map(([name]) => name),
  },
  {
    id: "storage_ingress.healthcheck_contract",
    evaluate: ({ services }) => JSON.stringify(objectAt(services["storage-ingress"], "healthcheck")?.test) === JSON.stringify(uploadRCStorageIngressHealthcheck)
      ? []
      : ["storage-ingress"],
  },
  {
    id: "service.resource_limits_required",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => {
        const limits = objectAt(service, "deploy", "resources", "limits");
        return limits === undefined || limits.cpus === undefined || limits.memory === undefined;
      })
      .map(([name]) => name),
  },
  {
    id: "service.restart_policy_required",
    evaluate: ({ services }) => uploadRCProductionServices.filter((name) => services[name]?.restart !== "unless-stopped"),
  },
  {
    id: "secret.consumer_mounts_required",
    evaluate: ({ services }) => Object.entries(uploadRCServiceSecretMounts).filter(([name, required]) => {
      const mounted = [...new Set(secretMountNames(services[name]?.secrets))].sort();
      return JSON.stringify(mounted) !== JSON.stringify([...required].sort());
    }).map(([name]) => name),
  },
  {
    id: "openbao.swap_forbidden",
    evaluate: ({ services }) => {
      const openbao = services.openbao;
      if (!openbao) return [];
      const memoryOnlyCgroup = openbao.mem_limit !== undefined && openbao.memswap_limit !== undefined &&
        String(openbao.mem_limit) === String(openbao.memswap_limit);
      return memoryOnlyCgroup ? [] : ["openbao"];
    },
  },
  {
    id: "network.internal_required",
    evaluate: ({ model }) => ["data", "storage-client", "storage-origin", "kms", "storage-bootstrap"].filter((name) => objectAt(model, "networks", name)?.internal !== true),
  },
  {
    id: "network.data_membership",
    evaluate: ({ services, serviceNames }) => exactNetworkMembershipFailures(services, serviceNames, "data", ["postgres", "clamd", "core-test"]),
  },
  {
    id: "network.storage_client_membership",
    evaluate: ({ services, serviceNames }) => exactNetworkMembershipFailures(services, serviceNames, "storage-client", ["core-test", "provider-verify", "storage-ingress"]),
  },
  {
    id: "network.storage_origin_membership",
    evaluate: ({ services, serviceNames }) => serviceNames.filter((name) => {
      const shouldJoin = name === "seaweed" || name === "storage-ingress";
      return networkNames(services[name]?.networks).includes("storage-origin") !== shouldJoin;
    }),
  },
  {
    id: "network.kms_membership",
    evaluate: ({ services, serviceNames }) => {
      const failures: string[] = [];
      for (const name of serviceNames) {
        const networks = networkNames(services[name]?.networks);
        const shouldJoin = name === "seaweed" || name === "openbao";
        if (networks.includes("kms") !== shouldJoin) failures.push(name);
      }
      return failures;
    },
  },
  {
    id: "network.storage_bootstrap_membership",
    evaluate: ({ services, serviceNames }) => exactNetworkMembershipFailures(services, serviceNames, "storage-bootstrap", ["seaweed-bootstrap", "storage-provision"]),
  },
  {
    id: "core_test.openbao_forbidden",
    evaluate: ({ services }) => ["openbao", "seaweed"].some((target) => hasDirectServiceReference(services["core-test"], target)) ? ["core-test"] : [],
  },
  {
    id: "core_test.storage_ingress_required",
    evaluate: ({ services }) => environmentEntries(services["core-test"]?.environment)
      .some(([name, value]) => name === "ZAPNA_TEST_S3_ENDPOINT" && value === uploadRCS3Endpoint) ? [] : ["core-test"],
  },
];

export function verifyComposeModel(model: unknown): ComposePolicyReport {
  const root = isObject(model) ? model : {};
  const services = isObject(root.services) ? root.services as Record<string, ComposeService> : {};
  const serviceNames = Object.keys(services).sort();
  const images = entries(services)
    .map(([, service]) => typeof service.image === "string" ? service.image : "")
    .filter(Boolean)
    .sort();
  const context: PolicyContext = { model: root, services, serviceNames, images };
  const checks = rules.map((rule): PolicyCheck => {
    const failures = [...new Set(rule.evaluate(context))].sort();
    return { rule_id: rule.id, ok: failures.length === 0, services: failures, images: rule.id === "image.digest_pinned" ? imagesForServices(services, failures) : [] };
  });
  return {
    schema_version: "v2-029.compose-policy.v1",
    ok: checks.every((check) => check.ok),
    service_names: serviceNames,
    image_refs: images,
    failed_rule_ids: checks.filter((check) => !check.ok).map((check) => check.rule_id),
    checks,
  };
}

export function renderCompose(composePath: string, allowUnresolvedDeploymentSecretPaths = false): unknown {
  const uninterpolated = renderComposeJSON(composePath, true);
  if (isObject(uninterpolated) && isObject(uninterpolated.services)) {
    for (const service of Object.values(uninterpolated.services)) {
      if (isObject(service) && typeof service.image === "string" && service.image.includes("$")) {
        throw new Error("compose image interpolation is forbidden");
      }
    }
  }
  if (!allowUnresolvedDeploymentSecretPaths) return renderComposeJSON(composePath, false);
  const secretEnvironment = validateUnresolvedDeploymentSecrets(uninterpolated, composePath);
  return renderComposeJSON(composePath, false, secretEnvironment);
}

function renderComposeJSON(composePath: string, noInterpolate: boolean, environmentOverrides: NodeJS.ProcessEnv = {}): unknown {
  const configArgs = ["compose", "--profile", "*", "-f", composePath, "config"];
  if (noInterpolate) configArgs.push("--no-interpolate");
  configArgs.push("--format", "json");
  const result = spawnSync("docker", configArgs, {
    cwd: process.cwd(),
    encoding: "utf8",
    env: composeRenderEnvironment(environmentOverrides),
    shell: false,
  });
  if ((result.status ?? 1) !== 0) throw new Error("compose rendering failed");
  try {
    return JSON.parse(result.stdout);
  } catch {
    throw new Error("compose rendering returned invalid JSON");
  }
}

function composeRenderEnvironment(overrides: NodeJS.ProcessEnv = {}): NodeJS.ProcessEnv {
  return sanitizedDeploymentToolEnvironment(process.env, overrides);
}

function validateUnresolvedDeploymentSecrets(model: unknown, composePath: string): NodeJS.ProcessEnv {
  if (!isObject(model) || !isObject(model.secrets)) throw new Error("deployment secrets are required");
  const expectedNames = Object.keys(uploadRCDeploymentSecretEnvironment).sort();
  if (JSON.stringify(Object.keys(model.secrets).sort()) !== JSON.stringify(expectedNames)) throw new Error("deployment secret inventory mismatch");
  const allowedPaths = new Set<string>();
  const environment: NodeJS.ProcessEnv = {};
  for (const [name, variable] of Object.entries(uploadRCDeploymentSecretEnvironment)) {
    const secret = model.secrets[name];
    if (!isObject(secret)) throw new Error("deployment secret definition invalid");
    const expected = `\${${variable}:?absolute deployment secret path required}`;
    if (secret.file !== resolve(dirname(composePath), expected)) throw new Error("deployment secret path interpolation invalid");
    allowedPaths.add(`secrets.${name}.file`);
    environment[variable] = `/var/lib/zapna-v2-029/deployment-secrets/${name}`;
  }
  rejectOtherInterpolation(model, [], allowedPaths);
  return environment;
}

function rejectOtherInterpolation(value: unknown, path: string[], allowedPaths: Set<string>): void {
  if (typeof value === "string") {
    if (hasUnescapedComposeInterpolation(value) && !allowedPaths.has(path.join("."))) {
      throw new Error("compose interpolation outside deployment secret paths is forbidden");
    }
    return;
  }
  if (Array.isArray(value)) {
    value.forEach((item, index) => rejectOtherInterpolation(item, [...path, String(index)], allowedPaths));
    return;
  }
  if (isObject(value)) {
    for (const [name, item] of Object.entries(value)) rejectOtherInterpolation(item, [...path, name], allowedPaths);
  }
}

function hasUnescapedComposeInterpolation(value: string): boolean {
  for (let index = 0; index < value.length; index += 1) {
    if (value[index] !== "$") continue;
    if (value[index + 1] === "$") {
      index += 1;
      continue;
    }
    if (value[index + 1] === "{" || /[A-Z_]/i.test(value[index + 1] ?? "")) return true;
  }
  return false;
}

function entries(value: Record<string, ComposeService>): [string, ComposeService][] {
  return Object.entries(value);
}

function isObject(value: unknown): value is ComposeObject {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function objectAt(root: unknown, ...path: string[]): ComposeObject | undefined {
  let current = root;
  for (const name of path) {
    if (!isObject(current) || !isObject(current[name])) return undefined;
    current = current[name];
  }
  return current as ComposeObject;
}

function nonEmpty(value: unknown): boolean {
  return Array.isArray(value) ? value.length > 0 : isObject(value) ? Object.keys(value).length > 0 : value !== undefined && value !== null && value !== false && value !== "";
}

function environmentEntries(value: unknown): [string, unknown][] {
  if (isObject(value)) return Object.entries(value);
  if (!Array.isArray(value)) return [];
  return value.flatMap((item): [string, unknown][] => {
    if (typeof item !== "string") return [];
    const delimiter = item.indexOf("=");
    return delimiter < 0 ? [[item, undefined]] : [[item.slice(0, delimiter), item.slice(delimiter + 1)]];
  });
}

function hasLiteralSecretEnvironment(value: unknown): boolean {
  return environmentEntries(value).some(([name, environmentValue]) => {
    if (!sensitiveEnvironmentKey.test(name) || environmentValue === undefined || environmentValue === null || environmentValue === "") return false;
    return !(name.toUpperCase().endsWith("_FILE") && typeof environmentValue === "string" && environmentValue.startsWith("/run/secrets/"));
  });
}

function validHealthcheck(value: unknown): boolean {
  if (!isObject(value) || value.disable === true || !Array.isArray(value.test) || value.test.length === 0) return false;
  return String(value.test[0]).toUpperCase() !== "NONE";
}

function networkNames(value: unknown): string[] {
  if (Array.isArray(value)) return value.filter((name): name is string => typeof name === "string").sort();
  if (isObject(value)) return Object.keys(value).sort();
  return [];
}

function secretMountNames(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.flatMap((mount): string[] => {
    if (typeof mount === "string") return [mount];
    if (!isObject(mount)) return [];
    const source = mount.source ?? mount.target;
    return typeof source === "string" ? [source] : [];
  });
}

function exactNetworkMembershipFailures(services: Record<string, ComposeService>, serviceNames: string[], network: string, allowed: readonly string[]): string[] {
  const expected = new Set(allowed);
  return serviceNames.filter((name) => networkNames(services[name]?.networks).includes(network) !== expected.has(name));
}

function hasDirectServiceReference(service: ComposeService | undefined, target: string): boolean {
  if (!service) return false;
  const dependencies = Array.isArray(service.depends_on) ? service.depends_on : isObject(service.depends_on) ? Object.keys(service.depends_on) : [];
  const links = Array.isArray(service.links) ? service.links.map(String) : [];
  return dependencies.includes(target) || links.some((link) => link.split(":", 1)[0] === target) || String(service.network_mode ?? "") === `service:${target}`;
}

function imagesForServices(services: Record<string, ComposeService>, names: string[]): string[] {
  return names.flatMap((name) => typeof services[name]?.image === "string" ? [services[name].image as string] : []).sort();
}

function valueAfter(args: string[], name: string): string | undefined {
  const index = args.indexOf(name);
  return index >= 0 ? args[index + 1] : undefined;
}

function runCLI(args: string[]): number {
  if (args[0] === "verify-caddy-config") return runCaddyCLI(args);
  if (args[0] !== "verify-compose") return runOperatorCLI(args);
  if (valueAfter(args, "--report") !== "json") {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"] })}\n`);
    return 1;
  }
  const composePath = valueAfter(args, "--compose");
  if (!composePath) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"] })}\n`);
    return 1;
  }
  const allowUnresolvedDeploymentSecretPaths = args.includes("--allow-unresolved-deployment-secret-paths");
  try {
    const report = verifyComposeModel(renderCompose(resolve(composePath), allowUnresolvedDeploymentSecretPaths));
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["compose.render"] })}\n`);
    return 1;
  }
}

function runCaddyCLI(args: string[]): number {
  const caddyfilePath = valueAfter(args, "--caddyfile");
  if (!caddyfilePath || valueAfter(args, "--report") !== "json" || !matchesExactOperatorArgs(args, ["verify-caddy-config", "--caddyfile", caddyfilePath, "--report", "json"])) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.caddy-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"], checks: [] })}\n`);
    return 1;
  }
  try {
    const report = verifyStorageIngressCaddyModel(adaptPinnedCaddyfile(caddyfilePath));
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.caddy-policy.v1", ok: false, failed_rule_ids: ["caddy.adapt"], checks: [] })}\n`);
    return 1;
  }
}

function runOperatorCLI(args: string[]): number {
  const command = args[0];
  const composePath = valueAfter(args, "--compose");
  if (!isOperatorCommand(command) || !composePath || valueAfter(args, "--report") !== "json") {
    return writeOperatorCLIError(typeof command === "string" ? command : "invalid");
  }
  try {
    const absoluteComposePath = resolve(composePath);
    let report;
    switch (command) {
      case "start-openbao":
      case "start-stack":
      case "verify-capabilities":
        if (!matchesExactOperatorArgs(args, [command, "--compose", composePath, "--report", "json"])) return writeOperatorCLIError(command);
        report = executeOperatorPlan(command, {
          composePath: absoluteComposePath,
          composeEnvironment: runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot() }).environment,
        });
        break;
      case "provision-openbao": {
        const runtimeTokenPath = valueAfter(args, "--runtime-token");
        if (!runtimeTokenPath || !matchesExactOperatorArgs(args, [command, "--compose", composePath, "--runtime-token", runtimeTokenPath, "--report", "json"])) return writeOperatorCLIError(command);
        const preflight = runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot(), outputAuthorityPath: runtimeTokenPath });
        if (preflight.outputAuthorityPath === undefined) throw new Error("canonical output authority path is missing");
        const attendedInput = readAttendedOpenBaoInput();
        report = executeOpenBaoProvision({
          composePath: absoluteComposePath,
          runtimeTokenPath: preflight.outputAuthorityPath,
          attendedInput,
          composeEnvironment: preflight.environment,
        });
        break;
      }
      case "provision-storage": {
        const credentialsPath = valueAfter(args, "--credentials");
        if (!credentialsPath || !matchesExactOperatorArgs(args, [command, "--compose", composePath, "--credentials", credentialsPath, "--report", "json"])) return writeOperatorCLIError(command);
        const preflight = runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot(), outputAuthorityPath: credentialsPath });
        if (preflight.outputAuthorityPath === undefined) throw new Error("canonical output authority path is missing");
        report = executeStorageProvision({
          composePath: absoluteComposePath,
          credentialsPath: preflight.outputAuthorityPath,
          composeEnvironment: preflight.environment,
        });
        break;
      }
    }
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    return writeOperatorCLIError(command, "operator.preflight");
  }
}

function isOperatorCommand(value: string | undefined): value is OperatorCommandName {
  return typeof value === "string" && (uploadRCOperatorCommands as readonly string[]).includes(value);
}

function matchesExactOperatorArgs(actual: string[], expected: string[]): boolean {
  return actual.length === expected.length && actual.every((value, index) => value === expected[index]);
}

function writeOperatorCLIError(command: string, phaseID = "cli.arguments"): number {
  const report = operatorReport(command, [{ phase_id: phaseID, ok: false, exit_code: 1 }]);
  process.stdout.write(`${JSON.stringify(report)}\n`);
  return 1;
}

function repoRoot(): string {
  return resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
}

const invokedPath = process.argv[1] ? resolve(process.argv[1]) : "";
if (invokedPath && invokedPath === resolve(fileURLToPath(import.meta.url))) {
  process.exitCode = runCLI(process.argv.slice(2));
}
