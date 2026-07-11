#!/usr/bin/env node
import { spawn } from "node:child_process";
import { readdir, readFile, stat } from "node:fs/promises";
import { relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

import { formatGateOutput } from "./lib.mjs";

export const QUALITY_GATE_IDS = [
  "repo:format",
  "repo:test:integration",
  "repo:build",
  "repo:spec",
  "repo:docs",
];

const OWNER = "Platform/SRE";

const COMMANDS = {
  "repo:format": {
    command: "git",
    args: ["show", "--check", "--format=", "HEAD"],
    code: "V2-001-POLICY-FORMAT",
    paths: ["."],
    action: "Remove whitespace errors reported for the checked-out commit.",
  },
  "repo:test:integration": {
    command: "go",
    args: ["test", "./..."],
    cwd: "services/core",
    code: "V2-001-POLICY-INTEGRATION",
    paths: ["services/core"],
    action: "Fix the failing Go integration or package test.",
  },
  "repo:build": {
    command: process.execPath,
    args: ["node_modules/typescript/bin/tsc", "-p", "packages/api-client-ts/tsconfig.json", "--noEmit"],
    code: "V2-001-POLICY-BUILD",
    paths: ["packages/api-client-ts", "node_modules/typescript"],
    action: "Fix the generated TypeScript client compilation failure.",
  },
  "repo:spec": {
    command: process.execPath,
    args: ["--experimental-strip-types", "scripts/repo/api-gate.ts", "lint", "--report", "json"],
    code: "V2-001-POLICY-SPEC-LINT",
    paths: ["packages/api-contracts/openapi", "scripts/repo/api-gate.ts"],
    action: "Fix the API specification lint failure.",
  },
};

export async function collectRepositoryQualityChecks(gate, root = process.cwd(), options = {}) {
  if (!QUALITY_GATE_IDS.includes(gate)) {
    throw new Error(`Unsupported repository quality gate: ${gate}`);
  }

  if (gate === "repo:docs") {
    return collectDocumentationChecks(root);
  }

  const specification = COMMANDS[gate];
  const invocation = {
    gate,
    command: specification.command,
    args: [...specification.args],
    cwd: resolve(root, specification.cwd ?? "."),
  };
  const result = await (options.runCommand ?? runCommand)(invocation);
  const passed = result.exitCode === 0;
  const command = displayCommand(invocation, root);
  return [{
    code: specification.code,
    status: passed ? "pass" : "fail",
    message: passed
      ? `${gate} executable check passed.`
      : `${gate} executable check exited ${result.exitCode ?? "without an exit code"}.`,
    owner: OWNER,
    action: passed ? "No action required." : specification.action,
    command,
    paths: specification.paths,
  }];
}

export function repositoryQualityGateOutput(gate, checks) {
  return formatGateOutput(gate, checks, {
    owner: OWNER,
    mode: "blocking",
    failure_exit_code: 10,
  });
}

async function collectDocumentationChecks(root) {
  const guideRoot = resolve(root, "docs", "agent-guides");
  const markdownFiles = await markdownFilesUnder(guideRoot);
  const broken = [];
  let referencesChecked = 0;

  for (const file of markdownFiles) {
    const markdown = stripFencedCode(await readFile(file, "utf8"));
    for (const target of documentationTargets(markdown)) {
      const localTarget = localReferenceTarget(target);
      if (localTarget === undefined) continue;
      referencesChecked += 1;
      const rootRelative = localTarget.startsWith("/") || localTarget.startsWith("docs/") || localTarget === "AGENTS.md";
      const destination = rootRelative
        ? resolve(root, localTarget.replace(/^\//, ""))
        : resolve(file, "..", localTarget);
      if (!isInsideRoot(root, destination) || !(await pathExists(destination))) {
        broken.push({
          source: slash(relative(root, file)),
          target,
        });
      }
    }
  }

  return [{
    code: "DRIFT-DOCS-REFERENCE",
    status: broken.length === 0 ? "pass" : "fail",
    message: broken.length === 0
      ? `Validated ${referencesChecked} local Markdown reference(s) in ${markdownFiles.length} agent guide(s).`
      : `Found ${broken.length} broken local Markdown reference(s) in agent guides.`,
    owner: OWNER,
    action: broken.length === 0 ? "No action required." : "Restore the referenced file or correct the Markdown link.",
    paths: broken.length === 0
      ? ["docs/agent-guides"]
      : [...new Set(broken.map((finding) => finding.source))],
    findings: broken,
  }];
}

async function markdownFilesUnder(directory) {
  try {
    const entries = await readdir(directory, { withFileTypes: true });
    const nested = await Promise.all(entries.map(async (entry) => {
      const path = resolve(directory, entry.name);
      if (entry.isDirectory()) return markdownFilesUnder(path);
      return entry.isFile() && entry.name.endsWith(".md") ? [path] : [];
    }));
    return nested.flat().sort();
  } catch (error) {
    if (error?.code === "ENOENT") return [];
    throw error;
  }
}

function documentationTargets(markdown) {
  const targets = [];
  const pattern = /!?\[[^\]]*\]\((<[^>]+>|[^\s)]+)(?:\s+["'][^"']*["'])?\)/g;
  for (const match of markdown.matchAll(pattern)) {
    targets.push(match[1].replace(/^<|>$/g, ""));
  }
  for (const match of markdown.matchAll(/`(docs\/[^`\r\n]+\.md|AGENTS\.md)`/g)) {
    targets.push(match[1]);
  }
  return [...new Set(targets)];
}

function localReferenceTarget(target) {
  if (/^(?:https?:|mailto:|tel:|data:)/i.test(target) || target.startsWith("#")) return undefined;
  const withoutFragment = target.split("#", 1)[0].split("?", 1)[0];
  if (!withoutFragment) return undefined;
  try {
    return decodeURIComponent(withoutFragment);
  } catch {
    return withoutFragment;
  }
}

function stripFencedCode(markdown) {
  return markdown.replace(/^\s*(```|~~~)[\s\S]*?^\s*\1\s*$/gm, "");
}

function isInsideRoot(root, path) {
  const normalizedRoot = resolve(root);
  const normalizedPath = resolve(path);
  return normalizedPath === normalizedRoot || normalizedPath.startsWith(`${normalizedRoot}${sep}`);
}

async function pathExists(path) {
  try {
    await stat(path);
    return true;
  } catch (error) {
    if (error?.code === "ENOENT" || error?.code === "ENOTDIR") return false;
    throw error;
  }
}

function runCommand(invocation) {
  return new Promise((resolveResult) => {
    const child = spawn(invocation.command, invocation.args, {
      cwd: invocation.cwd,
      env: process.env,
      shell: false,
      windowsHide: true,
    });
    let stdout = "";
    let stderr = "";
    child.stdout.on("data", (chunk) => { stdout += chunk; });
    child.stderr.on("data", (chunk) => { stderr += chunk; });
    child.on("error", (error) => resolveResult({ exitCode: null, stdout, stderr: error.message }));
    child.on("close", (exitCode) => resolveResult({ exitCode, stdout, stderr }));
  });
}

function displayCommand(invocation, root) {
  const cwd = slash(relative(root, invocation.cwd)) || ".";
  return `${invocation.command} ${invocation.args.join(" ")} (cwd: ${cwd})`;
}

function slash(path) {
  return path.replaceAll("\\", "/");
}

async function main() {
  const gate = process.argv.slice(2).find((argument) => !argument.startsWith("--") && argument !== "json") ?? "repo:unknown";
  const checks = await collectRepositoryQualityChecks(gate);
  const output = repositoryQualityGateOutput(gate, checks);
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.exit_code;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === resolve(process.argv[1])) {
  main().catch((error) => {
    const gate = process.argv[2] ?? "repo:unknown";
    const output = repositoryQualityGateOutput(gate, [{
      code: "V2-001-POLICY-QUALITY-GATE-ERROR",
      status: "fail",
      message: error.message,
      owner: OWNER,
      action: "Fix repository quality gate execution.",
      paths: ["tools/gate-runner/src/repository-quality-gate.mjs"],
    }]);
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = output.exit_code;
  });
}
