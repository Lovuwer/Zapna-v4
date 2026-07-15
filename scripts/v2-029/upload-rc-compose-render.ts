import { spawnSync } from "node:child_process";
import process from "node:process";
import { dirname, resolve } from "node:path";

import { requireComposeProjectName } from "./upload-rc-compose.ts";
import { uploadRCDeploymentSecretEnvironment } from "./upload-rc-contract.ts";
import { sanitizedDeploymentToolEnvironment } from "./upload-rc-process.ts";

type ComposeObject = Record<string, unknown>;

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

export function renderComposeJSON(composePath: string, noInterpolate: boolean, environmentOverrides: NodeJS.ProcessEnv = {}, projectName?: string): unknown {
  return renderComposeJSONFiles([composePath], noInterpolate, environmentOverrides, projectName);
}

export function renderComposeJSONFiles(composePaths: readonly string[], noInterpolate: boolean, environmentOverrides: NodeJS.ProcessEnv = {}, projectName?: string): unknown {
  const configArgs = ["compose", "--profile", "*"];
  if (projectName !== undefined) configArgs.push("--project-name", requireComposeProjectName(projectName));
  for (const composePath of composePaths) configArgs.push("-f", composePath);
  configArgs.push("config");
  if (noInterpolate) configArgs.push("--no-interpolate");
  configArgs.push("--format", "json");
  const result = spawnSync("docker", configArgs, {
    cwd: process.cwd(),
    encoding: "utf8",
    env: sanitizedDeploymentToolEnvironment(process.env, environmentOverrides),
    shell: false,
  });
  if ((result.status ?? 1) !== 0) throw new Error("compose rendering failed");
  try {
    return JSON.parse(result.stdout);
  } catch {
    throw new Error("compose rendering returned invalid JSON");
  }
}

export function validateUnresolvedDeploymentSecrets(model: unknown, composePath: string): NodeJS.ProcessEnv {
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

function isObject(value: unknown): value is ComposeObject {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
