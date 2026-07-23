import { lstatSync, readFileSync, realpathSync } from "node:fs";
import { posix, win32 } from "node:path";
import process from "node:process";

import { uploadRCDeploymentSecretEnvironment, uploadRCStartStackSecretMounts } from "./upload-rc-contract.ts";
import { type FixedCommandRunner, runFixedCommand, sanitizedDeploymentToolEnvironment } from "./upload-rc-process.ts";

type DeploymentSecretName = keyof typeof uploadRCDeploymentSecretEnvironment;
export type ProductionOperatorCommand = "start-openbao" | "provision-openbao" | "rotate-openbao" | "provision-storage" | "start-stack" | "verify-capabilities";

export const uploadRCPreflightSecretInventory: Readonly<Record<ProductionOperatorCommand, readonly DeploymentSecretName[]>> = {
  "start-openbao": ["internal_ca_cert", "openbao_tls_cert", "openbao_tls_key"],
  "provision-openbao": ["internal_ca_cert", "openbao_tls_cert", "openbao_tls_key"],
  "rotate-openbao": ["internal_ca_cert", "openbao_tls_cert", "openbao_tls_key", "openbao_transit_token"],
  "provision-storage": ["internal_ca_cert", "openbao_transit_token", "upload_provider_environment", "seaweed_tls_cert", "seaweed_tls_key", "storage_ingress_tls_cert", "storage_ingress_tls_key"],
  "start-stack": uploadRCStartStackSecretMounts,
  "verify-capabilities": ["internal_ca_cert", "upload_s3_credentials", "upload_provider_environment", "upload_storage_ref_keyring"],
};

type StatLike = {
  mode: number;
  isFile(): boolean;
  isDirectory(): boolean;
  isSymbolicLink(): boolean;
};

type PreflightDependencies = {
  environment: NodeJS.ProcessEnv;
  platform: NodeJS.Platform;
  realpath(path: string): string;
  lstat(path: string): StatLike;
  readFile(path: string): string;
  run: FixedCommandRunner;
};

type PreflightOptions = {
  command: ProductionOperatorCommand;
  composePath: string;
  repoRoot: string;
  outputAuthorityPath?: string;
};

const defaultDependencies: PreflightDependencies = {
  environment: process.env,
  platform: process.platform,
  realpath: (path) => realpathSync(path),
  lstat: (path) => lstatSync(path),
  readFile: (path) => readFileSync(path, "utf8"),
  run: runFixedCommand,
};

export type ProductionPreflightResult = { environment: NodeJS.ProcessEnv; outputAuthorityPath?: string };

export function runProductionPreflight(options: PreflightOptions, dependencies: PreflightDependencies = defaultDependencies): ProductionPreflightResult {
  try {
    if (dependencies.platform === "win32") throw new Error("production POSIX permission proof is unavailable");
    const canonicalRoot = dependencies.realpath(options.repoRoot);
    validateComposeFile(options.composePath, canonicalRoot, dependencies);

    const exactOverrides: NodeJS.ProcessEnv = {};
    const canonicalSecrets = new Map<DeploymentSecretName, string>();
    for (const name of uploadRCPreflightSecretInventory[options.command]) {
      const variable = uploadRCDeploymentSecretEnvironment[name];
      const path = dependencies.environment[variable];
      if (typeof path !== "string") throw new Error("required secret path is missing");
      const canonical = validateExistingSecret(path, canonicalRoot, dependencies);
      exactOverrides[variable] = canonical;
      canonicalSecrets.set(name, canonical);
    }
    if (options.command === "start-stack") validateDistinctDatabaseCredentials(canonicalSecrets, dependencies);

    const outputName = outputSecretFor(options.command);
    let outputAuthorityPath: string | undefined;
    if (outputName !== undefined) {
      if (options.outputAuthorityPath === undefined) throw new Error("output authority path is missing");
      outputAuthorityPath = validateAbsentOutput(options.outputAuthorityPath, canonicalRoot, dependencies);
      exactOverrides[uploadRCDeploymentSecretEnvironment[outputName]] = outputAuthorityPath;
    } else if (options.command === "rotate-openbao") {
      if (options.outputAuthorityPath === undefined) throw new Error("output authority path is missing");
      outputAuthorityPath = validateAbsentOutput(options.outputAuthorityPath, canonicalRoot, dependencies);
    } else if (options.outputAuthorityPath !== undefined) {
      throw new Error("unexpected output authority path");
    }

    for (const [name, variable] of Object.entries(uploadRCDeploymentSecretEnvironment)) {
      exactOverrides[variable] ??= `/var/lib/zapna-v2-029/preflight-unused/${name}`;
    }
    const environment = sanitizedDeploymentToolEnvironment(dependencies.environment, exactOverrides);
    const render = dependencies.run({
      phase_id: "operator.preflight_compose_rendered",
      executable: "docker",
      argv: ["compose", "--profile", "*", "-f", options.composePath, "config", "--format", "json"],
      environment,
    });
    if (render.exitCode !== 0) throw new Error("compose render failed");
    return outputAuthorityPath === undefined ? { environment } : { environment, outputAuthorityPath };
  } catch {
    throw new Error("operator preflight failed");
  }
}

function validateDistinctDatabaseCredentials(paths: ReadonlyMap<DeploymentSecretName, string>, dependencies: PreflightDependencies): void {
  const names = ["postgres_password", "postgres_app_password", "postgres_migrator_password"] as const;
  const canonical = names.map((name) => paths.get(name));
  if (canonical.some((path) => path === undefined) || new Set(canonical).size !== names.length) {
    throw new Error("database credential paths are not distinct");
  }
  const values = canonical.map((path) => readDatabaseCredential(dependencies.readFile(path!)));
  if (new Set(values).size !== names.length) throw new Error("database credential values are not distinct");
}

function readDatabaseCredential(raw: string): string {
  const match = /^([A-Za-z0-9._-]{32,128})(?:\r?\n)?$/.exec(raw);
  if (!match) throw new Error("database credential is invalid");
  return match[1];
}

function validateComposeFile(path: string, canonicalRoot: string, dependencies: PreflightDependencies): void {
  if (!pathAPI(dependencies.platform).isAbsolute(path)) throw new Error("compose path is not absolute");
  const stat = dependencies.lstat(path);
  const canonical = dependencies.realpath(path);
  if (stat.isSymbolicLink() || !stat.isFile() || !isWithin(canonicalRoot, canonical, dependencies.platform)) throw new Error("compose path is invalid");
}

function validateExistingSecret(path: string, canonicalRoot: string, dependencies: PreflightDependencies): string {
  if (!pathAPI(dependencies.platform).isAbsolute(path)) throw new Error("secret path is not absolute");
  const stat = dependencies.lstat(path);
  const canonical = dependencies.realpath(path);
  if (stat.isSymbolicLink() || !stat.isFile() || isWithin(canonicalRoot, canonical, dependencies.platform)) throw new Error("secret path is invalid");
  requireSecretPermissions(stat, dependencies.platform);
  return canonical;
}

function validateAbsentOutput(path: string, canonicalRoot: string, dependencies: PreflightDependencies): string {
  const paths = pathAPI(dependencies.platform);
  if (!paths.isAbsolute(path)) throw new Error("output path is not absolute");
  try {
    dependencies.lstat(path);
    throw new Error("output path already exists");
  } catch (error) {
    if (!isMissing(error)) throw error;
  }
  const resolved = paths.resolve(path);
  const parent = paths.dirname(resolved);
  const canonicalParent = dependencies.realpath(parent);
  const canonicalParentStat = dependencies.lstat(canonicalParent);
  if (!canonicalParentStat.isDirectory() || isWithin(canonicalRoot, canonicalParent, dependencies.platform)) throw new Error("output parent is invalid");
  requireOutputParentPermissions(canonicalParentStat, dependencies.platform);
  return paths.join(canonicalParent, paths.basename(resolved));
}

function requireSecretPermissions(stat: StatLike, platform: NodeJS.Platform): void {
  if (platform !== "win32" && ((stat.mode & 0o077) !== 0 || (stat.mode & 0o400) === 0)) throw new Error("secret permissions are unsafe");
}

function requireOutputParentPermissions(stat: StatLike, platform: NodeJS.Platform): void {
  if (platform !== "win32" && ((stat.mode & 0o077) !== 0 || (stat.mode & 0o300) !== 0o300)) throw new Error("output parent permissions are unsafe");
}

function outputSecretFor(command: ProductionOperatorCommand): DeploymentSecretName | undefined {
  if (command === "provision-openbao") return "openbao_transit_token";
  if (command === "provision-storage") return "upload_s3_credentials";
  return undefined;
}

function isWithin(root: string, target: string, platform: NodeJS.Platform): boolean {
  const paths = pathAPI(platform);
  const fromRoot = paths.relative(root, target);
  return fromRoot === "" || (!fromRoot.startsWith("..") && !paths.isAbsolute(fromRoot));
}

function pathAPI(platform: NodeJS.Platform): typeof posix {
  return platform === "win32" ? win32 : posix;
}

function isMissing(error: unknown): boolean {
  return typeof error === "object" && error !== null && "code" in error && (error as { code?: unknown }).code === "ENOENT";
}
