#!/usr/bin/env node
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { runProcess } from "./process.mjs";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..", "..");
const corepack = process.platform === "win32" ? "corepack.cmd" : "corepack";
const fastUnitCoreModules = new Set([
  "api",
  "catalogimport",
  "commercialconfig",
  "fulfilmentwindows",
  "httpserver",
  "importparser",
  "orderroot",
  "owneronboarding",
  "serviceability",
  "staffprovisioning",
]);

export async function runFastVerification(argv = process.argv.slice(2)) {
  const options = parseArgs(argv);
  const changedPaths = await collectChangedPaths(options);
  const steps = buildFastSteps(changedPaths, options);
  const results = [];
  let status = "passed";

  for (const step of steps) {
    const startedAt = new Date().toISOString();
    process.stderr.write(`[verify:fast] ${step.label}\n`);
    try {
      await runProcess(step.command, step.args, {
        cwd: step.cwd ?? repoRoot,
        shell: process.platform === "win32" && step.command === corepack,
      });
      results.push({ id: step.id, status: "passed", started_at: startedAt, ended_at: new Date().toISOString() });
    } catch (error) {
      results.push({
        id: step.id,
        status: "failed",
        started_at: startedAt,
        ended_at: new Date().toISOString(),
        exit_code: error?.result?.exitCode ?? 1,
      });
      status = "failed";
      break;
    }
  }

  return report(changedPaths, results, status);
}

export function buildFastSteps(paths, options = {}) {
  const normalized = [...new Set(paths.map((entry) => entry.replaceAll("\\", "/")))].sort();
  const targetHead = options.head ?? "HEAD";
  const targetBase = options.base ?? `${targetHead}^`;
  const steps = [
    {
      id: "format-committed",
      label: "checking committed changed-file whitespace",
      command: "git",
      args: ["diff", "--check", `${targetBase}...${targetHead}`],
    },
    {
      id: "format-working",
      label: "checking working-tree whitespace",
      command: "git",
      args: ["diff", "--check"],
    },
  ];

  const runnerChanged = normalized.some((entry) =>
    entry.startsWith("tools/phase1-golden/") || entry.startsWith("tools/affected-change-matrix/"),
  );
  if (runnerChanged) {
    steps.push({
      id: "golden-runner-tests",
      label: "testing the golden runner and fast change matrix",
      command: process.execPath,
      args: [
        "--test",
        "tools/affected-change-matrix/src/affected-change-matrix.test.mjs",
        "tools/phase1-golden/src/golden.test.mjs",
      ],
    });
  }

  const goTestPackages = new Set();
  const goCompilePackages = new Set();
  let authStepUpChanged = false;
  let coreCommandChanged = false;
  for (const entry of normalized) {
    const internal = entry.match(/^services\/core\/internal\/([^/]+)\//)?.[1];
    if (internal === "authstepup") authStepUpChanged = true;
    else if (internal && fastUnitCoreModules.has(internal)) goTestPackages.add(`./internal/${internal}`);
    else if (internal) goCompilePackages.add(`./internal/${internal}`);
    const command = entry.match(/^services\/core\/cmd\/([^/]+)\//)?.[1];
    if (command === "core") coreCommandChanged = true;
    else if (command) goCompilePackages.add(`./cmd/${command}`);
  }
  if (goTestPackages.size > 0) {
    steps.push({
      id: "core-modules",
      label: `testing changed Core unit modules (${[...goTestPackages].join(", ")})`,
      command: "go",
      args: ["test", ...[...goTestPackages].sort()],
      cwd: path.join(repoRoot, "services", "core"),
    });
  }
  if (goCompilePackages.size > 0) {
    steps.push({
      id: "core-compile",
      label: `compile-checking changed Core modules with external integration suites (${[...goCompilePackages].join(", ")})`,
      command: "go",
      args: ["test", ...[...goCompilePackages].sort(), "-run", "^$"],
      cwd: path.join(repoRoot, "services", "core"),
    });
  }
  if (authStepUpChanged) {
    steps.push({
      id: "core-authstepup",
      label: "testing changed auth policy and demo-provider seams",
      command: "go",
      args: [
        "test",
        "./internal/authstepup",
        "-run",
        "^(TestProtectedRouteGuardAllowsFreshRecentSessionForExplicitPilotAction|TestProtectedRouteGuardRecentSessionIsNarrowAndExpires|TestDemoOTPTransport)",
      ],
      cwd: path.join(repoRoot, "services", "core"),
    });
  }
  if (coreCommandChanged) {
    steps.push({
      id: "core-runtime-config",
      label: "testing changed Core runtime configuration",
      command: "go",
      args: ["test", "./cmd/core", "-run", "^TestPilotAuthorityModesAreExplicitAndNarrow$"],
      cwd: path.join(repoRoot, "services", "core"),
    });
  }

  const workspaces = new Set();
  for (const entry of normalized) {
    const app = entry.match(/^apps\/([^/]+)\//)?.[1];
    if (app) workspaces.add(`@zapna/${app}`);
    const packageName = entry.match(/^packages\/([^/]+)\//)?.[1];
    if (packageName) workspaces.add(`@zapna/${packageName}`);
  }
  for (const workspace of [...workspaces].sort()) {
    if (workspace === "@zapna/api-contracts") continue;
    if (workspace === "@zapna/api-client-ts") {
      steps.push({
        id: "typecheck-api-client",
        label: "typechecking @zapna/api-client-ts",
        command: corepack,
        args: ["pnpm", "--filter", "@zapna/api-client-ts", "typecheck"],
      });
      continue;
    }
    steps.push({
      id: `test-${workspace.replaceAll(/[^a-z0-9]+/gi, "-")}`,
      label: `testing ${workspace}`,
      command: corepack,
      args: ["pnpm", "--filter", workspace, "test"],
    });
    steps.push({
      id: `typecheck-${workspace.replaceAll(/[^a-z0-9]+/gi, "-")}`,
      label: `typechecking ${workspace}`,
      command: corepack,
      args: ["pnpm", "--filter", workspace, "typecheck"],
    });
  }

  if (normalized.some((entry) => entry.startsWith("services/core/migrations/"))) {
    steps.push({
      id: "migration-check",
      label: "checking repository migrations",
      command: corepack,
      args: ["pnpm", "db:migration:check", "--report", "json", "--spec", "V2-029"],
    });
  }

  if (normalized.some(isAPIContractPath)) {
    steps.push({
      id: "api-drift",
      label: "checking generated API drift",
      command: corepack,
      args: ["pnpm", "api:check-drift", "--report", "json", "--spec", "V2-050"],
    });
    if (!workspaces.has("@zapna/api-client-ts")) {
      steps.push({
        id: "typecheck-api-client",
        label: "typechecking @zapna/api-client-ts",
        command: corepack,
        args: ["pnpm", "--filter", "@zapna/api-client-ts", "typecheck"],
      });
    }
  }

  return steps;
}

async function collectChangedPaths({ base, head }) {
  const targetHead = head ?? "HEAD";
  const targetBase = base ?? `${targetHead}^`;
  const committed = await gitLines(["diff", "--name-only", "--diff-filter=ACMR", `${targetBase}...${targetHead}`]);
  const working = await gitLines(["diff", "--name-only", "--diff-filter=ACMR"]);
  const untracked = await gitLines(["ls-files", "--others", "--exclude-standard"]);
  return [...new Set([...committed, ...working, ...untracked])].sort();
}

async function gitLines(args) {
  const result = await runProcess("git", args, { cwd: repoRoot, capture: true });
  return result.stdout.split(/\r?\n/).map((entry) => entry.trim()).filter(Boolean);
}

function isAPIContractPath(entry) {
  return entry.startsWith("packages/api-contracts/") ||
    entry.startsWith("packages/api-client-ts/src/generated/") ||
    /^services\/core\/internal\/api\//.test(entry) ||
    /^services\/core\/internal\/httpserver\/.*route/.test(entry);
}

function parseArgs(argv) {
  const result = {};
  for (let index = 0; index < argv.length; index += 1) {
    if (argv[index] === "--") continue;
    if (argv[index] === "--base") result.base = required(argv, ++index, "--base");
    else if (argv[index] === "--head") result.head = required(argv, ++index, "--head");
    else throw new Error(`unknown verify:fast argument: ${argv[index]}`);
  }
  return result;
}

function required(argv, index, flag) {
  if (!argv[index] || argv[index].startsWith("--")) throw new Error(`${flag} requires a value`);
  return argv[index];
}

function report(paths, results, status) {
  return {
    schema_version: "phase1-fast-verification.v1",
    status,
    changed_file_count: paths.length,
    checks: results,
  };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const result = await runFastVerification();
  process.stdout.write(`${JSON.stringify(result, null, 2)}\n`);
  if (result.status !== "passed") process.exitCode = 1;
}
