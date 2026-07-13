import { spawnSync } from "node:child_process";
import process from "node:process";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";

const requiredServices = [
  "postgres",
  "openbao",
  "seaweed",
  "clamd",
  "core-test",
  "storage-provision",
  "provider-verify",
] as const;

const forbiddenServices = new Set(["minio", "minio-setup", "kes"]);
const privateAdminServices = new Set(["postgres", "openbao", "seaweed", "clamd"]);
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
    evaluate: ({ services }) => requiredServices.filter((name) => !services[name]),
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
    id: "service.resource_limits_required",
    evaluate: ({ services }) => entries(services)
      .filter(([, service]) => {
        const limits = objectAt(service, "deploy", "resources", "limits");
        return limits === undefined || limits.cpus === undefined || limits.memory === undefined;
      })
      .map(([name]) => name),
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
    evaluate: ({ model }) => ["data", "kms"].filter((name) => objectAt(model, "networks", name)?.internal !== true),
  },
  {
    id: "network.data_membership",
    evaluate: ({ services }) => exactNetworkFailures(services, {
      postgres: ["data"],
      clamd: ["data"],
      "core-test": ["data"],
      seaweed: ["data", "kms"],
      openbao: ["kms"],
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
    id: "core_test.openbao_forbidden",
    evaluate: ({ services }) => hasDirectServiceReference(services["core-test"], "openbao") ? ["core-test"] : [],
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

export function renderCompose(composePath: string): unknown {
  const uninterpolated = renderComposeJSON(composePath, true);
  if (isObject(uninterpolated) && isObject(uninterpolated.services)) {
    for (const service of Object.values(uninterpolated.services)) {
      if (isObject(service) && typeof service.image === "string" && service.image.includes("$")) {
        throw new Error("compose image interpolation is forbidden");
      }
    }
  }
  return renderComposeJSON(composePath, false);
}

function renderComposeJSON(composePath: string, noInterpolate: boolean): unknown {
  const configArgs = ["compose", "-f", composePath, "config"];
  if (noInterpolate) configArgs.push("--no-interpolate");
  configArgs.push("--format", "json");
  const result = spawnSync("docker", configArgs, {
    cwd: process.cwd(),
    encoding: "utf8",
    env: composeRenderEnvironment(),
    shell: false,
  });
  if ((result.status ?? 1) !== 0) throw new Error("compose rendering failed");
  try {
    return JSON.parse(result.stdout);
  } catch {
    throw new Error("compose rendering returned invalid JSON");
  }
}

function composeRenderEnvironment(): NodeJS.ProcessEnv {
  const allowed = new Set([
    "PATH", "PATHEXT", "SYSTEMROOT", "WINDIR", "COMSPEC", "TEMP", "TMP", "HOME", "USERPROFILE",
    "APPDATA", "LOCALAPPDATA", "PROGRAMFILES", "PROGRAMFILES(X86)", "PROGRAMDATA", "XDG_CONFIG_HOME",
  ]);
  const environment: NodeJS.ProcessEnv = { COMPOSE_DISABLE_ENV_FILE: "1" };
  for (const [name, value] of Object.entries(process.env)) {
    if (value !== undefined && allowed.has(name.toUpperCase())) environment[name] = value;
  }
  return environment;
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

function exactNetworkFailures(services: Record<string, ComposeService>, expected: Record<string, string[]>): string[] {
  return Object.entries(expected).filter(([name, networks]) => {
    if (!services[name]) return false;
    return JSON.stringify(networkNames(services[name].networks)) !== JSON.stringify([...networks].sort());
  }).map(([name]) => name);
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
  if (args[0] !== "verify-compose" || valueAfter(args, "--report") !== "json") {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"] })}\n`);
    return 1;
  }
  const composePath = valueAfter(args, "--compose");
  if (!composePath) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"] })}\n`);
    return 1;
  }
  try {
    const report = verifyComposeModel(renderCompose(resolve(composePath)));
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["compose.render"] })}\n`);
    return 1;
  }
}

const invokedPath = process.argv[1] ? resolve(process.argv[1]) : "";
if (invokedPath && invokedPath === resolve(fileURLToPath(import.meta.url))) {
  process.exitCode = runCLI(process.argv.slice(2));
}
