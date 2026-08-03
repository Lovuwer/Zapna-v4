import { createHash } from "node:crypto";
import { spawn } from "node:child_process";
import {
  chmodSync,
  closeSync,
  lstatSync,
  openSync,
  readFileSync,
  renameSync,
  unlinkSync,
  writeFileSync
} from "node:fs";
import { dirname, isAbsolute } from "node:path";

const CONFIG_SCHEMA = "v2-013.operator-host-supervisor-config.v1";
const MARKER_SCHEMA = "v2-013.operator-host-supervisor.v1";
const ROLES = new Set(["dashboard", "creator", "approver"]);

function main() {
  const configPath = process.argv[2];
  const config = readPrivateConfig(configPath);
  const identity = readProcessIdentity(process.pid);
  const marker = {
    schemaVersion: MARKER_SCHEMA,
    runId: config.runId,
    role: config.role,
    pid: identity.pid,
    startTime: identity.startTime,
    commandDigest: identity.commandDigest
  };
  writePrivateJSON(config.markerPath, marker);

  const descriptor = openSync(config.logPath, "a", 0o600);
  let child;
  try {
    child = spawn(config.command, config.args, {
      cwd: config.cwd,
      env: { ...process.env, ...config.environment },
      detached: false,
      windowsHide: true,
      stdio: ["ignore", descriptor, descriptor]
    });
  } finally {
    closeSync(descriptor);
  }
  unlinkPrivateConfig(configPath);

  let stopping = false;
  const finish = (code) => {
    removeOwnMarker(config.markerPath, marker);
    process.exit(code);
  };
  const stop = () => {
    if (stopping) return;
    stopping = true;
    if (child?.pid) {
      try {
        child.kill("SIGTERM");
      } catch {
        // The child may already have exited after the group signal.
      }
    }
    setTimeout(() => finish(0), 5_000).unref();
  };
  process.once("SIGTERM", stop);
  process.once("SIGINT", stop);
  child.once("error", () => finish(1));
  child.once("exit", (code) => finish(stopping ? 0 : (code ?? 1)));
}

function readPrivateConfig(path) {
  if (!isPrivatePath(path)) throw new Error("operator host supervisor configuration path is invalid");
  let value;
  try {
    const info = lstatSync(path);
    if (!info.isFile() || (info.mode & 0o077) !== 0) throw new Error("mode");
    value = JSON.parse(readFileSync(path, "utf8"));
  } catch {
    throw new Error("operator host supervisor configuration is invalid");
  }
  const allowed = new Set([
    "schemaVersion", "runId", "role", "markerPath", "command", "args",
    "cwd", "environment", "logPath"
  ]);
  if (
    !value ||
    typeof value !== "object" ||
    Array.isArray(value) ||
    Object.keys(value).some((key) => !allowed.has(key)) ||
    value.schemaVersion !== CONFIG_SCHEMA ||
    !/^[a-z0-9][a-z0-9-]{2,62}$/.test(value.runId ?? "") ||
    !ROLES.has(value.role) ||
    !isPrivatePath(value.markerPath) ||
    dirname(value.markerPath) !== dirname(path) ||
    typeof value.command !== "string" ||
    !value.command ||
    /[\u0000\r\n]/.test(value.command) ||
    !Array.isArray(value.args) ||
    value.args.some((item) => typeof item !== "string" || /[\u0000\r\n]/.test(item)) ||
    typeof value.cwd !== "string" ||
    !isAbsolute(value.cwd) ||
    !value.environment ||
    typeof value.environment !== "object" ||
    Array.isArray(value.environment) ||
    Object.entries(value.environment).some(([key, item]) =>
      !/^[A-Z][A-Z0-9_]*$/.test(key) || typeof item !== "string" || /[\u0000\r\n]/.test(item)
    ) ||
    !isPrivatePath(value.logPath)
  ) throw new Error("operator host supervisor configuration is invalid");
  return value;
}

function readProcessIdentity(pid) {
  const stat = readFileSync(`/proc/${pid}/stat`, "utf8");
  const closing = stat.lastIndexOf(")");
  const fields = stat.slice(closing + 2).split(" ");
  const startTime = fields[19];
  const command = readFileSync(`/proc/${pid}/cmdline`);
  if (!/^\d+$/.test(startTime) || command.length === 0) {
    throw new Error("operator host supervisor identity is invalid");
  }
  return {
    pid,
    startTime,
    commandDigest: createHash("sha256").update(command).digest("hex")
  };
}

function writePrivateJSON(path, value) {
  if (!isPrivatePath(path)) throw new Error("operator host supervisor marker path is invalid");
  const temporaryPath = `${path}.${process.pid}.tmp`;
  writeFileSync(temporaryPath, JSON.stringify(value), { encoding: "utf8", mode: 0o600 });
  chmodSync(temporaryPath, 0o600);
  renameSync(temporaryPath, path);
  chmodSync(path, 0o600);
}

function removeOwnMarker(path, expected) {
  try {
    const info = lstatSync(path);
    if (!info.isFile() || (info.mode & 0o077) !== 0) return;
    const current = JSON.parse(readFileSync(path, "utf8"));
    if (JSON.stringify(current) === JSON.stringify(expected)) unlinkSync(path);
  } catch {
    // Missing or malformed markers are never removed on another process's behalf.
  }
}

function unlinkPrivateConfig(path) {
  try {
    const info = lstatSync(path);
    if (info.isFile() && (info.mode & 0o077) === 0) unlinkSync(path);
  } catch {
    // The parent may have already scrubbed a failed launch.
  }
}

function isPrivatePath(value) {
  const normalized = typeof value === "string" ? value.replaceAll("\\", "/") : "";
  return (
    isAbsolute(value ?? "") &&
    normalized.startsWith("/var/tmp/zapna-v2-013-operator-host/") &&
    !normalized.split("/").includes("..") &&
    !/[\u0000\r\n]/.test(normalized)
  );
}

try {
  main();
} catch (error) {
  process.stderr.write(`${error instanceof Error ? error.message : "operator host supervisor failed"}\n`);
  process.exitCode = 1;
}
