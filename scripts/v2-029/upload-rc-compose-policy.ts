import {
  uploadRCProductionServices,
  uploadRCRequiredServices,
  uploadRCImages,
  uploadRCKratosHealthcheck,
  uploadRCS3Endpoint,
  uploadRCServiceSecretMounts,
  uploadRCSeaweedHealthcheck,
  uploadRCStorageIngressHealthcheck,
  uploadRCCoreSyntheticRuntimeEnvironment,
} from "./upload-rc-contract.ts";
import { uploadRCSeaweedPatchedImage } from "./upload-rc-seaweed-patch.ts";

const forbiddenServices = new Set(["minio", "minio-setup", "kes"]);
const privateAdminServices = new Set(["postgres", "kratos-migrate", "kratos", "openbao", "seaweed", "storage-ingress", "clamd", "database-migrate", "upload-cache-candidate", "core"]);
const digestReference = /:[^/@]+@sha256:[a-f0-9]{64}$/;
const sensitiveEnvironmentKey = /(PASSWORD|SECRET|TOKEN|CREDENTIAL|ACCESS_KEY|PRIVATE_KEY|KMS_KEY|KEYRING|SHAMIR|UNSEAL|RECOVERY_(?:KEY|SHARE)|ROOT_TOKEN|MASTER_KEY)/i;
const nonSecretEnvironmentKeys = new Set([
  "ZAPNA_CORE_STEP_UP_TOKEN_ISSUER",
]);

type ComposeObject = Record<string, unknown>;
type ComposeService = Record<string, unknown>;

export type PolicyCheck = {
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
  syntheticRuntime: boolean;
};

export type ComposePolicyOptions = { syntheticRuntime?: boolean };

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
      .filter(([name, service]) => typeof service.image === "string" && !digestReference.test(service.image) &&
        !((name === "seaweed" || name === "seaweed-bootstrap") && service.image === uploadRCSeaweedPatchedImage))
      .map(([name]) => name),
  },
  {
    id: "seaweed.patch_build_contract",
    evaluate: ({ services }) => seaweedPatchBuildContractIsExact(services) ? [] : ["seaweed", "seaweed-bootstrap"],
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
    id: "kratos.healthcheck_contract",
    evaluate: ({ services }) => JSON.stringify(objectAt(services.kratos, "healthcheck")?.test) === JSON.stringify(uploadRCKratosHealthcheck)
      ? []
      : ["kratos"],
  },
  {
    id: "storage_ingress.healthcheck_contract",
    evaluate: ({ services }) => JSON.stringify(objectAt(services["storage-ingress"], "healthcheck")?.test) === JSON.stringify(uploadRCStorageIngressHealthcheck)
      ? []
      : ["storage-ingress"],
  },
  {
    id: "seaweed.healthcheck_contract",
    evaluate: ({ services }) => ["seaweed", "seaweed-bootstrap"].filter((name) =>
      JSON.stringify(objectAt(services[name], "healthcheck")?.test) !== JSON.stringify(uploadRCSeaweedHealthcheck)),
  },
  {
    id: "core.listener_contract",
    evaluate: ({ services }) => coreListenerContractIsExact(services.core) ? [] : ["core"],
  },
  {
    id: "core.image_command_suppressed",
    evaluate: ({ services }) => Array.isArray(services.core?.command) && services.core.command.length === 0 ? [] : ["core"],
  },
  {
    id: "core.synthetic_runtime_contract",
    evaluate: ({ services, serviceNames, syntheticRuntime }) => {
      const configured = serviceNames.filter((name) => new Map(environmentEntries(services[name]?.environment)).has(uploadRCCoreSyntheticRuntimeEnvironment));
      if (!syntheticRuntime) return configured;
      const expected = ["core", "upload-rollback-drill"];
      const exact = JSON.stringify(configured.sort()) === JSON.stringify(expected) && expected.every((name) =>
        new Map(environmentEntries(services[name]?.environment)).get(uploadRCCoreSyntheticRuntimeEnvironment) === "true");
      return exact ? [] : [...new Set([...expected, ...configured])];
    },
  },
  {
    id: "core.environment_contract",
    evaluate: ({ services, syntheticRuntime }) => {
      const expected = syntheticRuntime ? "local" : "staging";
      const invalid = ["upload-cache-candidate", "core", "upload-rollback-drill"].filter((name) =>
        new Map(environmentEntries(services[name]?.environment)).get("ZAPNA_CORE_ENVIRONMENT") !== expected);
      if (new Map(environmentEntries(services.core?.environment)).get("ZAPNA_CORE_COMPATIBILITY_TELEMETRY_BACKEND") !== "persistent_stream") {
        invalid.push("core");
      }
      return [...new Set(invalid)];
    },
  },
  {
    id: "core.prerequisite_contract",
    evaluate: ({ services }) => corePrerequisiteContractIsExact(services) ? [] : ["database-migrate", "upload-cache-candidate", "core"],
  },
  {
    id: "provider.configuration_contract",
    evaluate: ({ services }) => providerConfigurationContractIsExact(services) ? [] : ["kratos-migrate", "kratos", "core"],
  },
  {
    id: "variant_cache.service_contract",
    evaluate: ({ services }) => variantCacheServiceContractIsExact(services["variant-cache"], services.core) ? [] : ["variant-cache"],
  },
  {
    id: "variant_cache.secret_authority",
    evaluate: ({ services }) => {
      const mounted = secretMountNames(services["variant-cache"]?.secrets).sort();
      return JSON.stringify(mounted) === JSON.stringify([...uploadRCServiceSecretMounts["variant-cache"]].sort()) ? [] : ["variant-cache"];
    },
  },
  {
    id: "variant_cache.network_boundary",
    evaluate: ({ services, serviceNames }) => exactNetworkMembershipFailures(services, serviceNames, "variant-origin", ["core", "variant-cache"]),
  },
  {
    id: "variant_cache.only_public_edge",
    evaluate: ({ services, serviceNames }) => serviceNames.filter((name) => {
      const ports = services[name]?.ports;
      const onEdge = networkNames(services[name]?.networks).includes("edge");
      return name === "variant-cache" ? !variantCachePublicPortIsExact(ports) || !onEdge : nonEmpty(ports) || onEdge;
    }),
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
    id: "openbao.tmpfs_authority",
    evaluate: ({ services }) => JSON.stringify(services.openbao?.tmpfs) === JSON.stringify(["/tmp:size=16m,mode=1770,uid=100,gid=1000"])
      ? []
      : ["openbao"],
  },
  {
    id: "network.internal_required",
    evaluate: ({ model }) => ["data", "storage-client", "storage-origin", "kms", "storage-bootstrap", "variant-origin", "auth"].filter((name) => objectAt(model, "networks", name)?.internal !== true),
  },
  {
    id: "network.data_membership",
    evaluate: ({ services, serviceNames }) => exactNetworkMembershipFailures(services, serviceNames, "data", ["postgres", "kratos-migrate", "kratos", "clamd", "database-migrate", "upload-cache-candidate", "core", "core-test", "upload-rollback-drill"]),
  },
  {
    id: "network.storage_client_membership",
    evaluate: ({ services, serviceNames }) => exactNetworkMembershipFailures(services, serviceNames, "storage-client", ["upload-cache-candidate", "core", "core-test", "provider-verify", "storage-ingress", "upload-rollback-drill"]),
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
    id: "network.auth_membership",
    evaluate: ({ services, serviceNames }) => exactNetworkMembershipFailures(services, serviceNames, "auth", ["kratos", "core", "variant-cache"]),
  },
  {
    id: "network.provider_egress_membership",
    evaluate: ({ model, services, serviceNames }) => {
      const egress = objectAt(model, "networks", "egress");
      const invalidDefinition = egress === undefined || egress.internal === true;
      const invalidMembers = exactNetworkMembershipFailures(services, serviceNames, "egress", ["kratos", "core"]);
      return invalidDefinition ? [...new Set(["egress", ...invalidMembers])] : invalidMembers;
    },
  },
  {
    id: "core_test.openbao_forbidden",
    evaluate: ({ services }) => ["openbao", "seaweed"].some((target) => hasDirectServiceReference(services["core-test"], target)) ? ["core-test"] : [],
  },
  {
    id: "core.openbao_forbidden",
    evaluate: ({ services }) => ["openbao", "seaweed"].some((target) => hasDirectServiceReference(services.core, target)) ? ["core"] : [],
  },
  {
    id: "core_test.storage_ingress_required",
    evaluate: ({ services }) => environmentEntries(services["core-test"]?.environment)
      .some(([name, value]) => name === "ZAPNA_TEST_S3_ENDPOINT" && value === uploadRCS3Endpoint) ? [] : ["core-test"],
  },
];

export function verifyComposeModel(model: unknown, options: ComposePolicyOptions = {}): ComposePolicyReport {
  const root = isObject(model) ? model : {};
  const services = isObject(root.services) ? root.services as Record<string, ComposeService> : {};
  const serviceNames = Object.keys(services).sort();
  const images = entries(services)
    .map(([, service]) => typeof service.image === "string" ? service.image : "")
    .filter(Boolean)
    .sort();
  const context: PolicyContext = { model: root, services, serviceNames, images, syntheticRuntime: options.syntheticRuntime === true };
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
    if (nonSecretEnvironmentKeys.has(name.toUpperCase())) return false;
    if (name.startsWith("ZAPNA_CORE_READINESS_")) return false;
    if (!sensitiveEnvironmentKey.test(name) || environmentValue === undefined || environmentValue === null || environmentValue === "") return false;
    return !(name.toUpperCase().endsWith("_FILE") && typeof environmentValue === "string" && environmentValue.startsWith("/run/secrets/"));
  });
}

function validHealthcheck(value: unknown): boolean {
  if (!isObject(value) || value.disable === true || !Array.isArray(value.test) || value.test.length === 0) return false;
  return String(value.test[0]).toUpperCase() !== "NONE";
}

function coreListenerContractIsExact(service: ComposeService | undefined): boolean {
  if (!service || nonEmpty(service.ports) || service.profiles !== undefined) return false;
  const expose = Array.isArray(service.expose) ? service.expose.map(String).sort() : [];
  const environment = new Map(environmentEntries(service.environment));
  return JSON.stringify(expose) === JSON.stringify(["8080", "8443"]) &&
    environment.get("ZAPNA_CORE_PUBLIC_LISTEN_ADDR") === ":8080" &&
    environment.get("ZAPNA_CORE_INTERNAL_LISTEN_ADDR") === ":8443";
}

function corePrerequisiteContractIsExact(services: Record<string, ComposeService>): boolean {
  const migration = services["database-migrate"];
  const candidate = services["upload-cache-candidate"];
  const core = services.core;
  if (!migration || !candidate || !core) return false;
  const migrationDependencies = objectAt(migration, "depends_on");
  const candidateDependencies = objectAt(candidate, "depends_on");
  const coreDependencies = objectAt(core, "depends_on");
  const migrationEnvironment = new Map(environmentEntries(migration.environment));
  const candidateEnvironment = new Map(environmentEntries(candidate.environment));
  return migration.restart === "no" && migration.profiles === undefined &&
    JSON.stringify(networkNames(migration.networks)) === JSON.stringify(["data"]) &&
    migrationEnvironment.get("ZAPNA_CORE_MIGRATIONS_DIR") === "/workspace/services/core/migrations" &&
    dependencyCondition(migrationDependencies, "postgres") === "service_healthy" &&
    candidate.restart === "no" && JSON.stringify(candidate.profiles) === JSON.stringify(["verification"]) &&
    JSON.stringify(networkNames(candidate.networks)) === JSON.stringify(["data", "storage-client"]) &&
    candidateEnvironment.get("ZAPNA_UPLOAD_RC_SYNTHETIC") === "true" &&
    candidateEnvironment.get("ZAPNA_CORE_UPLOAD_S3_ENDPOINT") === uploadRCS3Endpoint &&
    dependencyCondition(candidateDependencies, "database-migrate") === "service_completed_successfully" &&
    dependencyCondition(candidateDependencies, "storage-ingress") === "service_healthy" &&
    dependencyCondition(coreDependencies, "database-migrate") === "service_completed_successfully" &&
    dependencyCondition(coreDependencies, "kratos") === "service_healthy" &&
    dependencyCondition(coreDependencies, "upload-cache-candidate") === "service_completed_successfully" &&
    objectAt(coreDependencies, "upload-cache-candidate")?.required === false;
}

function providerConfigurationContractIsExact(services: Record<string, ComposeService>): boolean {
  const migration = services["kratos-migrate"];
  const kratos = services.kratos;
  const core = services.core;
  if (!migration || !kratos || !core ||
    migration.image !== uploadRCImages.kratos || kratos.image !== uploadRCImages.kratos ||
    migration.restart !== "no" || kratos.restart !== "unless-stopped") {
    return false;
  }
  const coreEnvironment = new Map(environmentEntries(core.environment));
  const requiredCoreEnvironment = new Map<string, string>([
    ["ZAPNA_CORE_GOOGLE_MAPS_API_KEY_FILE", "/run/secrets/core_google_maps_api_key"],
    ["ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET_FILE", "/run/secrets/core_catalog_read_cursor_secret"],
    ["ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET_FILE", "/run/secrets/core_auth_reference_hmac_secret"],
    ["ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON_FILE", "/run/secrets/core_step_up_jwks_public_keys"],
    ["ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON_FILE", "/run/secrets/core_step_up_signing_key"],
    ["ZAPNA_CORE_MSG91_OTP_AUTH_KEY_FILE", "/run/secrets/msg91_auth_key"],
    ["ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN_FILE", "/run/secrets/core_kratos_admin_bearer_token"],
    ["ZAPNA_CORE_KRATOS_TLS_CA_FILE", "/run/secrets/internal_ca_cert"],
    ["ZAPNA_CORE_KRATOS_PUBLIC_URL", "https://kratos:4433"],
    ["ZAPNA_CORE_KRATOS_ADMIN_URL", "https://kratos:4434"],
    ["ZAPNA_CORE_OWNER_SIGNUP_ENABLED", "true"],
  ]);
  if ([...requiredCoreEnvironment].some(([key, value]) => coreEnvironment.get(key) !== value)) {
    return false;
  }
  const forbiddenDirectSecrets = [
    "ZAPNA_CORE_GOOGLE_MAPS_API_KEY",
    "ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET",
    "ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET",
    "ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON",
    "ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON",
    "ZAPNA_CORE_MSG91_OTP_AUTH_KEY",
    "ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN",
  ];
  return forbiddenDirectSecrets.every((key) => !coreEnvironment.has(key)) &&
    JSON.stringify(migration.entrypoint) === JSON.stringify(["/bin/sh", "/opt/zapna/run-kratos.sh"]) &&
    JSON.stringify(kratos.entrypoint) === JSON.stringify(["/bin/sh", "/opt/zapna/run-kratos.sh"]);
}

function dependencyCondition(dependencies: ComposeObject | undefined, name: string): unknown {
  return objectAt(dependencies, name)?.condition;
}

function variantCacheServiceContractIsExact(service: ComposeService | undefined, core: ComposeService | undefined): boolean {
  if (!service || service.image !== uploadRCImages.variantCache || service.platform !== "linux/amd64" || service.user !== "101:101" || service.read_only !== true) return false;
  const serialized = JSON.stringify(service).toLowerCase();
  const publicBaseURL = new Map(environmentEntries(service.environment)).get("ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL");
  const corePublicBaseURL = new Map(environmentEntries(core?.environment)).get("ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL");
  return JSON.stringify(service.cap_drop) === JSON.stringify(["ALL"]) &&
    Array.isArray(service.security_opt) && service.security_opt.includes("no-new-privileges:true") &&
    !/(?:cache-mode-(?:on|off)|\/var\/cache\/nginx|\bpurge\b)/.test(serialized) &&
    Array.isArray(service.tmpfs) && service.tmpfs.some((mount) => String(mount).startsWith("/etc/nginx/conf.d:")) &&
    typeof publicBaseURL === "string" && publicBaseURL.startsWith("https://") && publicBaseURL === corePublicBaseURL &&
    !/(?:seaweed|openbao|postgres|clamd|s3[_-]?(?:credential|key)|object[_-]?key)/.test(serialized);
}

function variantCachePublicPortIsExact(value: unknown): boolean {
  if (!Array.isArray(value) || value.length !== 1) return false;
  if (value[0] === "443:8443") return true;
  return isObject(value[0]) && String(value[0].published) === "443" && Number(value[0].target) === 8443 && value[0].protocol === "tcp";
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

function seaweedPatchBuildContractIsExact(services: Record<string, ComposeService>): boolean {
  const runtime = services.seaweed;
  const bootstrap = services["seaweed-bootstrap"];
  if (!runtime || !bootstrap || runtime.image !== uploadRCSeaweedPatchedImage || bootstrap.image !== uploadRCSeaweedPatchedImage ||
    bootstrap.build !== undefined || !isObject(runtime.build) || !exactObjectKeys(runtime.build, ["args", "context", "dockerfile", "provenance"]) ||
    !isObject(runtime.build.args) || !exactObjectKeys(runtime.build.args, ["SOURCE_DATE_EPOCH"])) return false;
  const context = runtime.build.context;
  return typeof context === "string" && context.replaceAll("\\", "/").endsWith("/infra/v2-029-upload-evidence/seaweed-patched") &&
    runtime.build.dockerfile === "Dockerfile" && runtime.build.args.SOURCE_DATE_EPOCH === "1779774085" && runtime.build.provenance === "false";
}

function exactObjectKeys(value: ComposeObject, keys: readonly string[]): boolean {
  return JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...keys].sort());
}
