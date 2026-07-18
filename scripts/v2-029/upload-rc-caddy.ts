import { spawnSync } from "node:child_process";
import { resolve } from "node:path";

import { uploadRCCaddyFailureMarker, uploadRCImages } from "./upload-rc-contract.ts";
import { sanitizedDeploymentToolEnvironment } from "./upload-rc-process.ts";

type JSONObject = Record<string, unknown>;

export type CaddyPolicyCheck = { rule_id: string; ok: boolean };
export type CaddyPolicyReport = {
  schema_version: "v2-029.caddy-policy.v1";
  ok: boolean;
  failed_rule_ids: string[];
  checks: CaddyPolicyCheck[];
};

export function adaptPinnedCaddyfile(caddyfilePath: string): unknown {
  const absolutePath = resolve(caddyfilePath);
  const result = spawnSync("docker", [
    "run", "--rm", "--platform", "linux/amd64",
    "--mount", `type=bind,src=${absolutePath},dst=/etc/caddy/Caddyfile,readonly`,
    uploadRCImages.storageIngress,
    "caddy", "adapt", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile",
  ], {
    encoding: "utf8",
    env: sanitizedDeploymentToolEnvironment(process.env),
    maxBuffer: 1024 * 1024,
    shell: false,
  });
  if ((result.status ?? 1) !== 0) throw new Error("pinned Caddy adaptation failed");
  try {
    return JSON.parse(result.stdout);
  } catch {
    throw new Error("pinned Caddy adaptation returned invalid JSON");
  }
}

export function verifyStorageIngressCaddyModel(model: unknown): CaddyPolicyReport {
  const logs = objectAt(model, "logging", "logs") ?? {};
  const defaultLog = objectAt(logs, "default");
  const safeLog = objectAt(logs, "safe_proxy_errors");
  const encoder = objectAt(safeLog, "encoder");
  const appendFields = objectAt(encoder, "fields");
  const filterEncoder = objectAt(encoder, "wrap");
  const filterFields = objectAt(filterEncoder, "fields");
  const rules: Array<[string, boolean]> = [
    ["caddy.error_logger_single", exactKeys(logs, ["default", "safe_proxy_errors"]) && exactStrings(defaultLog?.exclude, ["http.log.error"]) && exactStrings(safeLog?.include, ["http.log.error"])],
    ["caddy.error_logger_request_redacted", objectAt(filterFields, "request")?.filter === "delete"],
    ["caddy.error_logger_marker_bounded", appendFields?.event === uploadRCCaddyFailureMarker && objectAt(filterFields, "err_trace")?.filter === "delete"],
    ["caddy.error_logger_bounded_output", safeLog?.level === "ERROR" && objectAt(safeLog, "writer")?.output === "stdout" && encoder?.format === "append" && filterEncoder?.format === "filter" && objectAt(filterEncoder, "wrap")?.format === "json"],
    ["caddy.access_logs_forbidden", httpServers(model).every((server) => server.logs === undefined)],
  ];
  const checks = rules.map(([rule_id, ok]) => ({ rule_id, ok }));
  return {
    schema_version: "v2-029.caddy-policy.v1",
    ok: checks.every((check) => check.ok),
    failed_rule_ids: checks.filter((check) => !check.ok).map((check) => check.rule_id),
    checks,
  };
}

function httpServers(model: unknown): JSONObject[] {
  const servers = objectAt(model, "apps", "http", "servers");
  return servers === undefined ? [] : Object.values(servers).filter(isObject);
}

function exactKeys(value: JSONObject, expected: readonly string[]): boolean {
  return JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...expected].sort());
}

function exactStrings(value: unknown, expected: readonly string[]): boolean {
  return Array.isArray(value) && value.every((item): item is string => typeof item === "string") && JSON.stringify([...value].sort()) === JSON.stringify([...expected].sort());
}

function objectAt(root: unknown, ...path: string[]): JSONObject | undefined {
  let current = root;
  for (const name of path) {
    if (!isObject(current) || !isObject(current[name])) return undefined;
    current = current[name];
  }
  return current as JSONObject;
}

function isObject(value: unknown): value is JSONObject {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
