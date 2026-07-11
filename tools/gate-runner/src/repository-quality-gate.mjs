#!/usr/bin/env node
import { spawn } from "node:child_process";
import { mkdir, readdir, readFile, stat, writeFile } from "node:fs/promises";
import { extname, relative, resolve, sep } from "node:path";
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
const FORMAT_EXTENSIONS = new Set([
  ".md",
  ".json",
  ".yaml",
  ".yml",
  ".ts",
  ".tsx",
]);
const REQUIRED_DOC_INDEX_INPUTS = [
  "docs/agent-guides/v2-foundation-spec-usage.md",
  "docs/plans/V2-001-00-plan-index.md",
  "docs/specs/00-phase1-workflow-map.md",
];
const INTEGRATION_ARTIFACTS = [
  {
    path: "artifacts/repository-quality/js-smoke.tap",
    privacy_classification: "internal_operational",
  },
  {
    path: "artifacts/repository-quality/go-integration.log",
    privacy_classification: "internal_operational",
  },
];

export async function collectRepositoryQualityChecks(
  gate,
  root = process.cwd(),
  options = {},
) {
  if (!QUALITY_GATE_IDS.includes(gate)) {
    throw new Error(`Unsupported repository quality gate: ${gate}`);
  }

  const run = options.runCommand ?? runCommand;
  if (gate === "repo:format") return collectFormatChecks(root, run);
  if (gate === "repo:test:integration")
    return collectIntegrationChecks(
      root,
      run,
      options.environment ?? process.env,
    );
  if (gate === "repo:build") return collectBuildChecks(root, run);
  if (gate === "repo:spec")
    return collectSpecChecks(root, options.now ?? new Date());
  return collectDocumentationChecks(root);
}

export function repositoryQualityGateOutput(gate, checks) {
  return formatGateOutput(gate, checks, {
    owner: OWNER,
    mode: "blocking",
    failure_exit_code: 10,
    artifacts: gate === "repo:test:integration" ? INTEGRATION_ARTIFACTS : [],
  });
}

async function collectFormatChecks(root, run) {
  const listed = await run({
    purpose: "tracked-files",
    gate: "repo:format",
    command: "git",
    args: ["ls-files", "-co", "--exclude-standard", "-z"],
    cwd: root,
  });
  if (listed.exitCode !== 0) {
    return [
      failCheck(
        "V2-001-POLICY-FORMAT-INVENTORY",
        "Could not inventory tracked and untracked working-tree files.",
        "Restore the Git working tree file inventory.",
        ["."],
      ),
    ];
  }
  const files = listed.stdout.split("\0").filter(Boolean).map(slash);
  const checks = [];
  for (const paths of chunks(
    files.filter((path) => FORMAT_EXTENSIONS.has(extname(path).toLowerCase())),
    100,
  )) {
    const invocation = {
      purpose: "prettier",
      gate: "repo:format",
      command: process.execPath,
      args: ["node_modules/prettier/bin/prettier.cjs", "--check", ...paths],
      cwd: root,
    };
    checks.push(
      commandCheck(
        "V2-001-POLICY-PRETTIER",
        "Prettier check",
        await run(invocation),
        "Format the listed Markdown, JSON, YAML, TS, or TSX files with Prettier 3.5.3.",
        paths,
        invocation,
      ),
    );
  }
  for (const paths of chunks(
    files.filter((path) => extname(path).toLowerCase() === ".go"),
    100,
  )) {
    const invocation = {
      purpose: "gofmt",
      gate: "repo:format",
      command: "gofmt",
      args: ["-l", ...paths],
      cwd: root,
    };
    const result = await run(invocation);
    const unformatted = result.stdout
      .split(/\r?\n/)
      .filter((line) => line.trim().endsWith(".go"));
    checks.push(
      commandCheck(
        "V2-001-POLICY-GOFMT",
        "gofmt check",
        {
          ...result,
          exitCode:
            result.exitCode === 0 && unformatted.length > 0
              ? 1
              : result.exitCode,
        },
        "Run gofmt on every listed Go file.",
        unformatted.length > 0 ? unformatted : paths,
        invocation,
      ),
    );
  }
  return checks.length > 0
    ? checks
    : [
        passCheck(
          "V2-001-POLICY-FORMAT-INVENTORY",
          "No tracked supported format files were found.",
          ["."],
        ),
      ];
}

async function collectIntegrationChecks(root, run, environment) {
  const databaseAvailable = Boolean(environment.ZAPNA_TEST_DATABASE_URL);
  const checks = [
    {
      code: "EVIDENCE-INTEGRATION-SERVICE",
      status: databaseAvailable ? "pass" : "fail",
      message: databaseAvailable
        ? "Postgres integration service binding is present."
        : "Postgres integration service binding is missing; database tests would skip.",
      owner: "Data/SRE",
      action: databaseAvailable
        ? "No action required."
        : "Start the pinned Postgres fixture and set ZAPNA_TEST_DATABASE_URL to a non-superuser, non-BYPASSRLS role.",
      paths: [".github/ci/services.lock.json", "services/core"],
    },
  ];
  const jsInvocation = {
    purpose: "js-smoke",
    gate: "repo:test:integration",
    command: process.execPath,
    args: [
      "--test",
      "scripts/launch/smoke.test.mjs",
      "scripts/launch/foundation-reality-drill.test.mjs",
    ],
    cwd: root,
  };
  const jsResult = await run(jsInvocation);
  await writeArtifact(root, INTEGRATION_ARTIFACTS[0].path, jsResult);
  checks.push(
    commandCheck(
      "V2-001-POLICY-JS-INTEGRATION",
      "JavaScript smoke/integration suite",
      jsResult,
      "Fix the JavaScript smoke or foundation integration failure.",
      [
        "scripts/launch/smoke.test.mjs",
        "scripts/launch/foundation-reality-drill.test.mjs",
        INTEGRATION_ARTIFACTS[0].path,
      ],
      jsInvocation,
    ),
  );
  const goInvocation = {
    purpose: "go-integration",
    gate: "repo:test:integration",
    command: "go",
    args: ["test", "./...", "-count=1"],
    cwd: resolve(root, "services/core"),
    environment: { ...environment, ZAPNA_REQUIRE_INTEGRATION_DB: "1" },
  };
  const goResult = await run(goInvocation);
  await writeArtifact(root, INTEGRATION_ARTIFACTS[1].path, goResult);
  checks.push(
    commandCheck(
      "V2-001-POLICY-GO-INTEGRATION",
      "Go integration suite",
      goResult,
      "Fix the Go integration failure or restore its required pinned services.",
      ["services/core", INTEGRATION_ARTIFACTS[1].path],
      goInvocation,
    ),
  );
  return checks;
}

async function collectBuildChecks(root, run) {
  const checks = [];
  const goInvocation = {
    purpose: "go-build",
    gate: "repo:build",
    command: "go",
    args: ["build", "./..."],
    cwd: resolve(root, "services/core"),
  };
  checks.push(
    commandCheck(
      "V2-001-POLICY-GO-BUILD",
      "Go core build",
      await run(goInvocation),
      "Fix the Go core build failure.",
      ["services/core"],
      goInvocation,
    ),
  );
  const manifests = await workspaceManifests(root);
  if (manifests.length === 0)
    checks.push(
      failCheck(
        "V2-001-POLICY-WORKSPACE-BUILD",
        "No active workspace manifests were found.",
        "Restore pnpm workspace package manifests.",
        ["apps", "packages", "tools"],
      ),
    );
  for (const manifest of manifests) {
    let data;
    try {
      data = JSON.parse(await readFile(manifest.absolute, "utf8"));
    } catch (error) {
      checks.push(
        failCheck(
          "V2-001-POLICY-WORKSPACE-BUILD",
          `${manifest.path} is not valid JSON: ${error.message}`,
          "Fix the workspace manifest.",
          [manifest.path],
        ),
      );
      continue;
    }
    const script = data.scripts?.build;
    if (
      !script ||
      /deferred-gate\.mjs|(?:pnpm|npm\s+run)\s+repo:build/i.test(script)
    ) {
      checks.push(
        failCheck(
          "V2-001-POLICY-DEFERRED-BUILD",
          `${data.name ?? manifest.path} does not have an executable non-recursive build script.`,
          "Replace the deferred or recursive build script with the package's real build command.",
          [manifest.path],
        ),
      );
      continue;
    }
    const invocation = {
      purpose: "workspace-build",
      gate: "repo:build",
      command: "corepack",
      args: ["pnpm", "--filter", data.name, "run", "build"],
      cwd: root,
    };
    checks.push(
      commandCheck(
        "V2-001-POLICY-WORKSPACE-BUILD",
        `${data.name} build`,
        await run(invocation),
        `Fix ${data.name}'s build failure.`,
        [manifest.path],
        invocation,
      ),
    );
  }
  return checks;
}

async function collectSpecChecks(root, now) {
  const allowlistPath = "docs/release/spec-lint-allowlist.json";
  const { entries, problems } = await readAllowlist(root, allowlistPath, now);
  const files = (await markdownFilesUnder(resolve(root, "specs"))).filter(
    (path) => /^V2-.*\.md$/i.test(path.split(/[\\/]/).at(-1)),
  );
  const contents = await Promise.all(
    files.map(async (absolute) => ({
      path: slash(relative(root, absolute)),
      text: await readFile(absolute, "utf8"),
    })),
  );
  const stale = [];
  const blockers = [];
  const paragraphs = new Map();
  for (const file of contents) {
    for (const match of file.text.matchAll(
      /apps\/(?:customer|picker|rider)-mobile\b/gi,
    ))
      stale.push({ path: file.path, literal: match[0] });
    const blockedSection = file.text.search(/^##\s+BLOCKED DECISIONS\b/im);
    for (const match of file.text.matchAll(
      /\b(?:implementation is blocked|blocked pending|blocked on|must wait for|cannot proceed until)\b[^\r\n]*/gi,
    )) {
      if (blockedSection === -1 || (match.index ?? 0) < blockedSection)
        blockers.push({ path: file.path, literal: match[0].trim() });
    }
    if (blockedSection !== -1) {
      const sections = file.text
        .slice(blockedSection)
        .split(/^###\s+/m)
        .slice(1);
      for (const section of sections) {
        if (!/^BD-/i.test(section)) continue;
        if (
          !/- Owner:/i.test(section) ||
          !/- Required decision:/i.test(section) ||
          !/- Engineering gate:/i.test(section)
        )
          blockers.push({
            path: file.path,
            literal: section.split(/\r?\n/, 1)[0],
            reason: "incomplete_blocked_decision",
          });
      }
    }
    for (const paragraph of file.text.split(/\r?\n\s*\r?\n/)) {
      const normalized = paragraph.replace(/\s+/g, " ").trim().toLowerCase();
      if (
        normalized.length < 80 ||
        !/(?:resource|crud|state machine)/.test(normalized) ||
        !/(?:observability|failure modes|rollout|rollback)/.test(normalized)
      )
        continue;
      const occurrences = paragraphs.get(normalized) ?? [];
      occurrences.push({
        path: file.path,
        literal: paragraph.trim().slice(0, 240),
      });
      paragraphs.set(normalized, occurrences);
    }
  }
  const filler = [...paragraphs.values()]
    .filter((items) => new Set(items.map((item) => item.path)).size >= 2)
    .flat();
  return [
    findingCheck(
      "V2-001-POLICY-STALE-MOBILE",
      stale.filter((item) => !isAllowlisted(item, entries)),
      "No stale mobile workspace terms were found.",
      "Replace stale mobile workspace names with customer-app, picker-app, or rider-app.",
    ),
    findingCheck(
      "V2-001-POLICY-SCAFFOLD-FILLER",
      filler.filter((item) => !isAllowlisted(item, entries)),
      "No repeated scaffold filler was found.",
      "Replace repeated generic scaffold prose with feature-specific contracts.",
    ),
    findingCheck(
      "V2-001-POLICY-BLOCKED-DECISION",
      blockers.filter((item) => !isAllowlisted(item, entries)),
      "Blocked decisions are contained in complete canonical sections.",
      "Move blockers into BLOCKED DECISIONS and record owner, required decision, and engineering gate.",
    ),
    findingCheck(
      "V2-001-POLICY-SPEC-ALLOWLIST",
      problems,
      "Spec lint allowlist schema, expiry, reviewer, matcher, and evidence-only rules are valid.",
      "Fix or remove invalid spec lint allowlist entries.",
      [allowlistPath],
    ),
  ];
}

async function readAllowlist(root, path, now) {
  const problems = [];
  let ledger;
  try {
    ledger = JSON.parse(await readFile(resolve(root, path), "utf8"));
  } catch (error) {
    return { entries: [], problems: [{ path, reason: error.message }] };
  }
  if (
    ledger.schema_version !== "spec-lint-allowlist.v1" ||
    !Array.isArray(ledger.entries)
  )
    return { entries: [], problems: [{ path, reason: "invalid_schema" }] };
  const valid = [];
  for (const [index, entry] of ledger.entries.entries()) {
    const reasons = [];
    if (!["literal", "glob"].includes(entry.match_type))
      reasons.push("match_type");
    for (const field of [
      "match",
      "target_file",
      "owner",
      "reason",
      "expires_at",
    ])
      if (typeof entry[field] !== "string" || !entry[field].trim())
        reasons.push(field);
    if (
      !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{3})?Z$/.test(
        entry.expires_at ?? "",
      ) ||
      Date.parse(entry.expires_at) <= now.getTime()
    )
      reasons.push("future_utc_expiry");
    if (
      !Array.isArray(entry.reviewers) ||
      !entry.reviewers.some((value) => /platform/i.test(value)) ||
      !entry.reviewers.some((value) => /security/i.test(value))
    )
      reasons.push("platform_security_reviewers");
    if (entry.evidence_only !== true) reasons.push("evidence_only");
    if (reasons.length > 0) problems.push({ path, entry: index, reasons });
    else valid.push(entry);
  }
  return { entries: valid, problems };
}

function isAllowlisted(finding, entries) {
  return entries.some(
    (entry) =>
      entry.target_file === finding.path &&
      (entry.match_type === "literal"
        ? finding.literal.includes(entry.match)
        : globPattern(entry.match).test(finding.literal)),
  );
}

function globPattern(value) {
  const escaped = value
    .replace(/[.+^${}()|[\]\\]/g, "\\$&")
    .replaceAll("*", ".*")
    .replaceAll("?", ".");
  return new RegExp(`^${escaped}$`, "i");
}

async function collectDocumentationChecks(root) {
  const docsRoot = resolve(root, "docs");
  const docsExists = await pathExists(docsRoot);
  const missingInputs = [];
  for (const path of REQUIRED_DOC_INDEX_INPUTS)
    if (!(await pathExists(resolve(root, path))))
      missingInputs.push({ path, reason: "missing" });
  const markdownFiles = docsExists ? await markdownFilesUnder(docsRoot) : [];
  const invalidIndexes = [];
  const broken = [];
  let referencesChecked = 0;

  for (const file of markdownFiles) {
    const markdown = stripFencedCode(await readFile(file, "utf8"));
    const source = slash(relative(root, file));
    if (/00-plan-index\.md$/i.test(file) && !/^#\s+\S/m.test(markdown))
      invalidIndexes.push({ path: source, reason: "missing_title" });
    for (const target of documentationTargets(markdown)) {
      const localTarget = localReferenceTarget(target);
      if (localTarget === undefined || localTarget.includes("*")) continue;
      referencesChecked += 1;
      const rootRelative =
        localTarget.startsWith("/") ||
        localTarget.startsWith("docs/") ||
        localTarget.startsWith("specs/") ||
        localTarget === "AGENTS.md";
      const destination = rootRelative
        ? resolve(root, localTarget.replace(/^\//, ""))
        : resolve(file, "..", localTarget);
      if (
        !isInsideRoot(root, destination) ||
        !(await pathExists(destination))
      ) {
        broken.push({ source, target, path: source });
      }
    }
  }

  return [
    docsExists
      ? passCheck(
          "DRIFT-DOCS-ROOT",
          `Scanned ${markdownFiles.length} Markdown files under docs/.`,
          ["docs"],
        )
      : failCheck(
          "DRIFT-DOCS-ROOT",
          "docs/ is missing.",
          "Restore the documentation root.",
          ["docs"],
        ),
    findingCheck(
      "DRIFT-DOCS-INDEX",
      [...missingInputs, ...invalidIndexes],
      "Required documentation index inputs and generated plan index surfaces are present.",
      "Restore or regenerate the required documentation index input.",
    ),
    findingCheck(
      "DRIFT-DOCS-REFERENCE",
      broken,
      `Validated ${referencesChecked} local references across all docs Markdown.`,
      "Restore the referenced file or correct the Markdown link.",
    ),
  ];
}

async function markdownFilesUnder(directory) {
  try {
    const entries = await readdir(directory, { withFileTypes: true });
    const nested = await Promise.all(
      entries.map(async (entry) => {
        const path = resolve(directory, entry.name);
        if (entry.isDirectory()) return markdownFilesUnder(path);
        return entry.isFile() && entry.name.endsWith(".md") ? [path] : [];
      }),
    );
    return nested.flat().sort();
  } catch (error) {
    if (error?.code === "ENOENT") return [];
    throw error;
  }
}

async function workspaceManifests(root) {
  const manifests = [];
  for (const directory of ["apps", "packages", "tools"]) {
    const base = resolve(root, directory);
    let entries = [];
    try {
      entries = await readdir(base, { withFileTypes: true });
    } catch (error) {
      if (error?.code !== "ENOENT") throw error;
    }
    for (const entry of entries) {
      if (!entry.isDirectory()) continue;
      const absolute = resolve(base, entry.name, "package.json");
      if (await pathExists(absolute))
        manifests.push({ absolute, path: slash(relative(root, absolute)) });
    }
  }
  return manifests.sort((a, b) => a.path.localeCompare(b.path));
}

function documentationTargets(markdown) {
  const targets = [];
  const pattern = /!?\[[^\]]*\]\((<[^>]+>|[^\s)]+)(?:\s+["'][^"']*["'])?\)/g;
  for (const match of markdown.matchAll(pattern)) {
    targets.push(match[1].replace(/^<|>$/g, ""));
  }
  for (const match of markdown.matchAll(
    /`((?:docs|specs)\/[^`\r\n]+\.md|AGENTS\.md)`/g,
  )) {
    targets.push(match[1]);
  }
  return [...new Set(targets)];
}

function localReferenceTarget(target) {
  if (/^(?:https?:|mailto:|tel:|data:)/i.test(target) || target.startsWith("#"))
    return undefined;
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
  return (
    normalizedPath === normalizedRoot ||
    normalizedPath.startsWith(`${normalizedRoot}${sep}`)
  );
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

function chunks(items, size) {
  const output = [];
  for (let index = 0; index < items.length; index += size)
    output.push(items.slice(index, index + size));
  return output;
}

function commandCheck(code, label, result, action, paths, invocation) {
  const passed = result.exitCode === 0;
  return {
    code,
    status: passed ? "pass" : "fail",
    message: passed
      ? `${label} passed.`
      : `${label} exited ${result.exitCode ?? "without an exit code"}.`,
    owner: OWNER,
    action: passed ? "No action required." : action,
    command: invocation ? displayCommand(invocation) : undefined,
    paths,
  };
}

function passCheck(code, message, paths) {
  return {
    code,
    status: "pass",
    message,
    owner: OWNER,
    action: "No action required.",
    paths,
  };
}

function failCheck(code, message, action, paths) {
  return { code, status: "fail", message, owner: OWNER, action, paths };
}

function findingCheck(code, findings, passMessage, action, paths) {
  return {
    code,
    status: findings.length === 0 ? "pass" : "fail",
    message:
      findings.length === 0
        ? passMessage
        : `Found ${findings.length} ${code.toLowerCase()} finding(s).`,
    owner: OWNER,
    action: findings.length === 0 ? "No action required." : action,
    paths: paths ?? [
      ...new Set(
        findings.map((item) => item.path ?? item.source).filter(Boolean),
      ),
    ],
    findings,
  };
}

async function writeArtifact(root, path, result) {
  const absolute = resolve(root, path);
  await mkdir(resolve(absolute, ".."), { recursive: true });
  await writeFile(
    absolute,
    `${result.stdout ?? ""}${result.stderr ? `\n${result.stderr}` : ""}`,
  );
}

function runCommand(invocation) {
  return new Promise((resolveResult) => {
    const child = spawn(invocation.command, invocation.args, {
      cwd: invocation.cwd,
      env: invocation.environment ?? process.env,
      shell: process.platform === "win32" && invocation.command === "corepack",
      windowsHide: true,
    });
    let stdout = "";
    let stderr = "";
    child.stdout.on("data", (chunk) => {
      stdout += chunk;
    });
    child.stderr.on("data", (chunk) => {
      stderr += chunk;
    });
    child.on("error", (error) =>
      resolveResult({ exitCode: null, stdout, stderr: error.message }),
    );
    child.on("close", (exitCode) =>
      resolveResult({ exitCode, stdout, stderr }),
    );
  });
}

function displayCommand(invocation) {
  return `${invocation.command} ${invocation.args.join(" ")}`;
}

function slash(path) {
  return path.replaceAll("\\", "/");
}

async function main() {
  const gate =
    process.argv
      .slice(2)
      .find((argument) => !argument.startsWith("--") && argument !== "json") ??
    "repo:unknown";
  const checks = await collectRepositoryQualityChecks(gate);
  const output = repositoryQualityGateOutput(gate, checks);
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.exit_code;
}

if (
  process.argv[1] &&
  fileURLToPath(import.meta.url) === resolve(process.argv[1])
) {
  main().catch((error) => {
    const gate = process.argv[2] ?? "repo:unknown";
    const output = repositoryQualityGateOutput(gate, [
      {
        code: "V2-001-POLICY-QUALITY-GATE-ERROR",
        status: "fail",
        message: error.message,
        owner: OWNER,
        action: "Fix repository quality gate execution.",
        paths: ["tools/gate-runner/src/repository-quality-gate.mjs"],
      },
    ]);
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = output.exit_code;
  });
}
