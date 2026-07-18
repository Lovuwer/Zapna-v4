import { chmodSync, lstatSync, readFileSync, realpathSync, writeFileSync } from "node:fs";
import { dirname, isAbsolute, join, relative, resolve } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const schemaVersion = "v2-029.openbao-root-maintenance.v1";
const maximumConfigBytes = 32 * 1024;
const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const hardenedConfigPath = join(repoRoot, "infra", "v2-029-upload-evidence", "openbao", "openbao.hcl");
const hardenedLine = "  disable_unauthed_generate_root_endpoints = true";
const maintenanceLine = "  disable_unauthed_generate_root_endpoints = false";

export function prepareOpenBaoRootMaintenanceConfig(sourcePath, outputPath) {
  if (realpathSync(sourcePath) !== realpathSync(hardenedConfigPath)) throw new Error("maintenance source is invalid");
  const source = readBoundedRegularFile(sourcePath);
  requireListenerState(source, "hardened");
  if (!isAbsolute(outputPath)) throw new Error("maintenance output path must be absolute");
  const output = resolve(outputPath);
  const parent = dirname(output);
  const parentStat = lstatSync(parent);
  const canonicalParent = realpathSync(parent);
  const canonicalOutput = join(canonicalParent, output.slice(parent.length + 1));
  if (!parentStat.isDirectory() || parentStat.isSymbolicLink() || canonicalOutput !== output || isWithin(repoRoot, output)) {
    throw new Error("maintenance output path is invalid");
  }
  const maintenance = source.replace(hardenedLine, maintenanceLine);
  requireListenerState(maintenance, "enabled");
  writeFileSync(output, maintenance, { encoding: "utf8", flag: "wx", mode: 0o444 });
  if (process.platform !== "win32") chmodSync(output, 0o444);
  return { schema_version: schemaVersion, ok: true, state: "enabled" };
}

export function verifyOpenBaoRootListenerState(sourcePath, state) {
  const source = readBoundedRegularFile(sourcePath);
  requireListenerState(source, state);
  return { schema_version: schemaVersion, ok: true, state };
}

function readBoundedRegularFile(path) {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 2 || stat.size > maximumConfigBytes) {
    throw new Error("OpenBao configuration is invalid");
  }
  return readFileSync(path, "utf8");
}

function requireListenerState(source, state) {
  if (state !== "hardened" && state !== "enabled") throw new Error("listener state is invalid");
  const hardened = readBoundedRegularFile(hardenedConfigPath);
  if (hardened.split(hardenedLine).length !== 2 || hardened.includes(maintenanceLine)) throw new Error("listener state is invalid");
  const expected = state === "hardened" ? hardened : hardened.replace(hardenedLine, maintenanceLine);
  if (source !== expected) throw new Error("listener state is invalid");
}

function isWithin(root, target) {
  const fromRoot = relative(root, target);
  return fromRoot === "" || (!fromRoot.startsWith("..") && !isAbsolute(fromRoot));
}

function exactArguments(args, expected) {
  return args.length === expected.length && args.every((value, index) => value === expected[index]);
}

export function runCLI(args) {
  try {
    if (args[0] === "prepare" && exactArguments(args, ["prepare", "--source", args[2], "--out", args[4]]) && args[2] && args[4]) {
      process.stdout.write(`${JSON.stringify(prepareOpenBaoRootMaintenanceConfig(args[2], args[4]))}\n`);
      return 0;
    }
    if (args[0] === "verify" && exactArguments(args, ["verify", "--source", args[2], "--state", args[4]]) && args[2] && args[4]) {
      process.stdout.write(`${JSON.stringify(verifyOpenBaoRootListenerState(args[2], args[4]))}\n`);
      return 0;
    }
  } catch {
    // Emit only a bounded failure contract; paths and parser errors stay private.
  }
  process.stdout.write(`${JSON.stringify({ schema_version: schemaVersion, ok: false, state: "invalid" })}\n`);
  return 1;
}

if (resolve(process.argv[1] ?? "") === resolve(fileURLToPath(import.meta.url))) {
  process.exitCode = runCLI(process.argv.slice(2));
}
