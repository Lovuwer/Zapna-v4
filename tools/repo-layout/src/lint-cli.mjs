#!/usr/bin/env node
import { spawn } from "node:child_process";
import { access, readFile, readdir } from "node:fs/promises";
import { dirname, join, relative, resolve, sep } from "node:path";
import { pathToFileURL } from "node:url";
import {
  collectDirectTransportChecks,
  collectWorkspaceProjects,
  formatGateOutput,
} from "./lib.mjs";

const SOURCE_EXTENSION = /\.(?:cjs|js|jsx|mjs|ts|tsx)$/;
const DEFERRED_SCRIPT = /(?:^|[\\/])deferred-gate\.mjs\b/i;
const NO_OP_SCRIPT = /(?:\bnode(?:\.exe)?\s+(?:--[^\s]+\s+)*-e\s+["'][^"']*process\.exit\s*\(\s*0\s*\)|^\s*(?:true|:|exit\s+0)\s*$|^\s*echo\b)/i;
const RECURSIVE_SCRIPT = /(?:\brepo:lint\b|repo-layout[\\/]src[\\/]lint-cli\.mjs|\bpnpm\s+(?:--recursive|-r|recursive)\b[^\r\n]*\blint\b)/i;
const SUPPORTED_SCRIPT = /^(?:node(?:\.exe)?\s+|(?:eslint|biome|oxlint|tsc)\b|(?:(?:corepack\s+)?pnpm|npm|npx)\s+(?:exec\s+)?(?:eslint|biome|oxlint|tsc)\b)/i;

export async function collectRepositoryLintChecks(root, options = {}) {
  const runCommand = options.runCommand ?? executeCommand;
  return [
    ...(await collectDirectTransportChecks(root)),
    ...(await collectWorkspaceLintChecks(root, runCommand)),
    ...(await collectImportCouplingChecks(root)),
    ...(await collectGoLintChecks(root, runCommand)),
  ];
}

export async function collectWorkspaceLintChecks(root, runCommand = executeCommand) {
  const checks = [];
  for (const project of await collectWorkspaceProjects(root)) {
    const manifest = JSON.parse(await readFile(join(project.path, "package.json"), "utf8"));
    const script = manifest.scripts?.lint?.trim();
    const problem = lintScriptProblem(script);
    if (problem) {
      checks.push({
        code: "V2-001-POLICY-LINT-SCRIPT",
        status: "fail",
        message: `${project.name ?? project.relativePath} has ${problem} lint configuration.`,
        owner: manifest.owner ?? "Platform/SRE",
        action: "Replace the lint script with a supported, non-recursive executable lint command.",
        paths: [`${project.relativePath}/package.json`],
      });
      continue;
    }

    const result = await runCommand(packageLintInvocation(project.path));
    checks.push({
      code: "V2-001-POLICY-WORKSPACE-LINT",
      status: result.exitCode === 0 ? "pass" : "fail",
      message: result.exitCode === 0
        ? `${project.name ?? project.relativePath} lint passed.`
        : `${project.name ?? project.relativePath} lint exited with code ${result.exitCode}.`,
      owner: manifest.owner ?? "Platform/SRE",
      action: result.exitCode === 0 ? "No action required." : "Run and repair the package lint command locally.",
      paths: [project.relativePath, `${project.relativePath}/package.json`],
    });
  }
  return checks;
}

export function lintScriptProblem(script) {
  if (!script) return "a missing";
  if (DEFERRED_SCRIPT.test(script)) return "a deferred";
  if (NO_OP_SCRIPT.test(script)) return "a no-op";
  if (RECURSIVE_SCRIPT.test(script)) return "a recursive";
  if (!SUPPORTED_SCRIPT.test(script)) return "an unsupported";
  return undefined;
}

export function packageLintInvocation(cwd, platform = process.platform, comspec = process.env.ComSpec) {
  if (platform === "win32") {
    return {
      command: comspec || "cmd.exe",
      args: ["/d", "/s", "/c", "corepack pnpm run lint"],
      cwd,
      shell: false,
    };
  }
  return { command: "corepack", args: ["pnpm", "run", "lint"], cwd, shell: false };
}

async function collectImportCouplingChecks(root) {
  const checks = [];
  for (const project of await collectWorkspaceProjects(root)) {
    const manifest = JSON.parse(await readFile(join(project.path, "package.json"), "utf8"));
    const declared = new Set([
      ...Object.keys(manifest.dependencies ?? {}),
      ...Object.keys(manifest.devDependencies ?? {}),
      ...Object.keys(manifest.peerDependencies ?? {}),
      ...Object.keys(manifest.optionalDependencies ?? {}),
    ]);
    for (const file of await listFiles(project.path, SOURCE_EXTENSION)) {
      const content = await readFile(file, "utf8");
      const imports = [...content.matchAll(/^\s*(?:import|export)\s+(?:[^;"']*?\s+from\s+)?["']([^"']+)["']/gm)].map((match) => match[1]);
      for (const specifier of imports) {
        const crossWorkspaceRelative = specifier.startsWith(".") && !isWithin(project.path, resolve(dirname(file), specifier));
        const undeclaredWorkspacePackage = specifier.startsWith("@zapna/")
          && specifier !== manifest.name
          && !declared.has(specifier.split("/").slice(0, 2).join("/"));
        if (!crossWorkspaceRelative && !undeclaredWorkspacePackage) continue;
        checks.push({
          code: "V2-001-POLICY-IMPORT-COUPLING",
          status: "fail",
          message: `${relative(root, file).replaceAll("\\", "/")} crosses a workspace boundary through ${specifier}.`,
          owner: manifest.owner ?? "Platform/SRE",
          action: "Use a declared @zapna workspace dependency and its public package interface.",
          paths: [relative(root, file).replaceAll("\\", "/"), `${project.relativePath}/package.json`],
        });
      }
    }
  }
  if (checks.length === 0) {
    checks.push({
      code: "V2-001-POLICY-IMPORT-COUPLING",
      status: "pass",
      message: "Workspace imports stay within package boundaries and declare @zapna dependencies.",
      owner: "Platform/SRE",
      action: "No action required.",
      paths: ["apps", "packages", "tools"],
    });
  }
  return checks;
}

async function collectGoLintChecks(root, runCommand) {
  const serviceRoot = join(root, "services", "core");
  if (!(await exists(join(serviceRoot, "go.mod")))) return [];

  const checks = [];
  const vet = await runCommand({ command: "go", args: ["vet", "./..."], cwd: serviceRoot, shell: false });
  checks.push({
    code: "V2-001-POLICY-GO-VET",
    status: vet.exitCode === 0 ? "pass" : "fail",
    message: vet.exitCode === 0 ? "go vet ./... passed for services/core." : `go vet ./... exited with code ${vet.exitCode}.`,
    owner: "Backend/SRE",
    action: vet.exitCode === 0 ? "No action required." : "Run go vet ./... in services/core and repair all findings.",
    paths: ["services/core"],
  });

  const violations = [];
  for (const file of await listFiles(serviceRoot, /\.go$/)) {
    const content = await readFile(file, "utf8");
    for (const match of content.matchAll(/["'](github\.com\/zapna\/[^"']+)["']/g)) {
      if (!match[1].startsWith("github.com/zapna/core/") && match[1] !== "github.com/zapna/core") {
        violations.push({ file, imported: match[1] });
      }
    }
  }
  const couplingChecks = violations.length === 0 ? [{
    code: "V2-001-POLICY-GO-PACKAGE-COUPLING",
    status: "pass",
    message: "Go packages do not couple directly to another Zapna module.",
    owner: "Backend/SRE",
    action: "No action required.",
    paths: ["services/core"],
  }] : violations.map(({ file, imported }) => ({
    code: "V2-001-POLICY-GO-PACKAGE-COUPLING",
    status: "fail",
    message: `${relative(root, file).replaceAll("\\", "/")} imports ${imported} outside the core module.`,
    owner: "Backend/SRE",
    action: "Depend on an approved contract or keep imports inside github.com/zapna/core.",
    paths: [relative(root, file).replaceAll("\\", "/")],
  }));
  checks.push(...couplingChecks);
  return checks;
}

export function executeCommand(invocation) {
  return new Promise((resolveResult) => {
    const child = spawn(invocation.command, invocation.args, {
      cwd: invocation.cwd,
      shell: false,
      windowsHide: true,
      stdio: ["ignore", "pipe", "pipe"],
    });
    let stdout = "";
    let stderr = "";
    child.stdout.on("data", (chunk) => { stdout += chunk; });
    child.stderr.on("data", (chunk) => { stderr += chunk; });
    child.on("error", (error) => resolveResult({ exitCode: 127, stdout, stderr: error.message }));
    child.on("close", (code) => resolveResult({ exitCode: code ?? 1, stdout, stderr }));
  });
}

async function listFiles(root, extension) {
  if (!(await exists(root))) return [];
  const files = [];
  for (const entry of await readdir(root, { withFileTypes: true })) {
    if (["node_modules", ".expo", ".next", "build", "dist", "coverage", "src/generated"].includes(entry.name)) continue;
    const path = join(root, entry.name);
    if (entry.isDirectory()) files.push(...(await listFiles(path, extension)));
    else if (extension.test(entry.name)) files.push(path);
  }
  return files;
}

function isWithin(root, path) {
  const candidate = relative(root, path);
  return candidate === "" || (!candidate.startsWith(`..${sep}`) && candidate !== "..");
}

async function exists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

async function main() {
  const checks = await collectRepositoryLintChecks(process.cwd());
  const output = formatGateOutput("repo:lint", checks, {
    owner: "Backend/Web/Mobile",
    failure_exit_code: 10,
  });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  await main();
}
