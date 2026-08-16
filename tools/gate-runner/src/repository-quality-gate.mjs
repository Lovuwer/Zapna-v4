#!/usr/bin/env node
import { spawn } from "node:child_process";
import { mkdir, readdir, readFile, stat, writeFile } from "node:fs/promises";
import { createConnection } from "node:net";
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
const BUILD_RECURSION_GUARD = "ZAPNA_REPOSITORY_BUILD_ACTIVE";
const FORMAT_EXTENSIONS = new Set([
  ".cjs",
  ".js",
  ".mjs",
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
  "specs/_implementation_order.md",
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
  {
    path: "artifacts/repository-quality/integration-service-contracts.json",
    privacy_classification: "internal_operational",
  },
  {
    path: "artifacts/repository-quality/service-smoke.log",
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
      options.probes ?? { tcp: probeTcp, http: probeHttp },
    );
  if (gate === "repo:build")
    return collectBuildChecks(
      root,
      run,
      options.environment ?? process.env,
      options.platform ?? process.platform,
    );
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

async function collectIntegrationChecks(root, run, environment, probes) {
  const serviceContracts = [
    {
      code: "EVIDENCE-INTEGRATION-POSTGRES",
      label: "Postgres",
      variable: "ZAPNA_TEST_DATABASE_URL",
      owner: "Data/SRE",
    },
    {
      code: "EVIDENCE-INTEGRATION-REDIS",
      label: "Redis",
      variable: "ZAPNA_TEST_REDIS_URL",
      owner: "Platform/SRE",
      probe: (value) => probes.tcp(value),
    },
    {
      code: "EVIDENCE-INTEGRATION-PROVIDER-FAKE",
      label: "provider fake",
      variable: "ZAPNA_TEST_PROVIDER_FAKE_URL",
      owner: "Backend/SRE",
      probe: (value) => probes.http(value, ["/health"]),
    },
    {
      code: "EVIDENCE-INTEGRATION-SERVICE-SMOKE",
      label: "core service smoke",
      variable: "ZAPNA_CORE_BASE_URL",
      owner: "Backend/SRE",
      probe: (value) => probes.http(value, ["/health", "/readiness"]),
    },
  ];
  const contractEvidence = [];
  const checks = [];
  for (const contract of serviceContracts) {
    const value = environment[contract.variable];
    const probe =
      value && contract.probe
        ? await contract.probe(value)
        : { ok: Boolean(value) };
    const passed = Boolean(value) && probe.ok === true;
    checks.push({
      code: contract.code,
      status: passed ? "pass" : "fail",
      message: passed
        ? `${contract.label} integration binding is reachable.`
        : `${contract.label} integration binding is missing or unreachable.`,
      owner: contract.owner,
      action: passed
        ? "No action required."
        : `Start the pinned ${contract.label} fixture, set ${contract.variable}, and make its health probe pass.`,
      paths: [".github/ci/services.lock.json", "services/core"],
    });
    contractEvidence.push({
      service: contract.label,
      environment_variable: contract.variable,
      configured: Boolean(value),
      reachable: probe.ok === true,
    });
  }
  const contractsArtifact = INTEGRATION_ARTIFACTS[2].path;
  await writeJsonArtifact(root, contractsArtifact, {
    schema_version: "repository-integration-services.v1",
    services: contractEvidence,
  });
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
  await writeJsonArtifact(root, INTEGRATION_ARTIFACTS[3].path, {
    schema_version: "repository-service-smoke.v1",
    core_service_reachable:
      contractEvidence.find(
        (item) => item.environment_variable === "ZAPNA_CORE_BASE_URL",
      )?.reachable === true,
  });
  return checks;
}

async function collectBuildChecks(root, run, environment, platform) {
  if (environment[BUILD_RECURSION_GUARD] === "1")
    return [
      failCheck(
        "V2-001-POLICY-BUILD-RECURSION",
        "repo:build was invoked recursively by an existing repository build.",
        "Remove the recursive build command and invoke a real package or application build.",
        ["package.json", "apps", "packages", "tools"],
      ),
    ];

  const checks = [];
  const childEnvironment = {
    ...environment,
    [BUILD_RECURSION_GUARD]: "1",
  };
  const goInvocation = {
    purpose: "go-build",
    gate: "repo:build",
    command: "go",
    args: ["build", "./..."],
    cwd: resolve(root, "services/core"),
    environment: childEnvironment,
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
  const expoInvocation = {
    purpose: "expo-structural-build",
    gate: "repo:build",
    command: process.execPath,
    args: [
      "--experimental-strip-types",
      "scripts/repo/expo-gate.ts",
      "gate",
      "--spec",
      "V2-001",
    ],
    cwd: root,
    environment: childEnvironment,
  };
  checks.push(
    commandCheck(
      "V2-001-POLICY-EXPO-STRUCTURAL-BUILD",
      "Expo structural config/prebuild contract",
      await run(expoInvocation),
      "Fix Expo config, EAS profile, or structural prebuild contract failures.",
      [
        "apps/customer-app",
        "apps/picker-app",
        "apps/rider-app",
        "scripts/repo/expo-gate.ts",
      ],
      expoInvocation,
    ),
  );
  for (const app of ["customer-app", "picker-app", "rider-app"]) {
    const workspaceName = `@zapna/${app}`;
    if (!isCanonicalWorkspaceName(workspaceName))
      throw new Error(`Unsafe Expo workspace name: ${workspaceName}`);
    const invocation = {
      purpose: "expo-prebuild-config",
      gate: "repo:build",
      ...corepackInvocation(
        [
          "pnpm",
          "--filter",
          workspaceName,
          "exec",
          "expo",
          "config",
          "--type",
          "prebuild",
        ],
        platform,
        environment,
      ),
      cwd: root,
      environment: childEnvironment,
    };
    checks.push(
      commandCheck(
        "V2-001-POLICY-EXPO-PREBUILD-CONFIG",
        `${app} Expo prebuild config evaluation`,
        await run(invocation),
        `Install the pinned Expo CLI for ${app} and fix its non-writing prebuild config evaluation.`,
        [`apps/${app}/package.json`, `apps/${app}/app.config.ts`],
        invocation,
      ),
    );
  }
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
    if (!isCanonicalWorkspaceName(data.name)) {
      checks.push(
        failCheck(
          "V2-001-POLICY-DEFERRED-BUILD",
          `${data.name ?? manifest.path} is not a canonical @zapna/<slug> workspace name.`,
          "Use a lowercase canonical @zapna/<slug> name without shell metacharacters.",
          [manifest.path],
        ),
      );
      continue;
    }
    if (!isAllowedWorkspaceBuild(manifest.path, script)) {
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
      ...corepackInvocation(
        ["pnpm", "--filter", data.name, "run", "build"],
        platform,
        environment,
      ),
      cwd: root,
      environment: childEnvironment,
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

function isCanonicalWorkspaceName(name) {
  return (
    typeof name === "string" && /^@zapna\/[a-z0-9]+(?:-[a-z0-9]+)*$/.test(name)
  );
}

function isAllowedWorkspaceBuild(manifestPath, script) {
  if (typeof script !== "string") return false;
  const command = script.trim();
  if (
    !command ||
    /[;&|><`$\r\n]/.test(command) ||
    /(?:deferred-gate|repository-quality-gate|repo:build)/i.test(command) ||
    /^(?:pnpm|npm|yarn)\s+(?:run\s+)?/i.test(command)
  )
    return false;

  const safeArguments = "(?:\\s+[-a-z0-9_./:=]+)*";
  const workspaceType = manifestPath.split("/", 1)[0];
  const families = {
    apps: [
      new RegExp(`^(?:next|vite)\\s+build${safeArguments}$`, "i"),
      new RegExp(`^expo\\s+export${safeArguments}$`, "i"),
      new RegExp(`^tsc${safeArguments}$`, "i"),
    ],
    packages: [
      new RegExp(`^(?:tsc|tsup|rollup)${safeArguments}$`, "i"),
      new RegExp(`^vite\\s+build${safeArguments}$`, "i"),
      new RegExp(
        `^node\\s+--experimental-strip-types\\s+(?:\\.\\.\\/)*scripts/repo/[a-z0-9_./-]+\\.ts\\s+(?:lint|check|gate)${safeArguments}$`,
        "i",
      ),
    ],
    tools: [
      new RegExp(
        `^node\\s+(?:--experimental-strip-types\\s+)?src/[a-z0-9_./-]+\\.(?:cjs|js|mjs|ts)${safeArguments}$`,
        "i",
      ),
    ],
  };
  return (families[workspaceType] ?? []).some((pattern) =>
    pattern.test(command),
  );
}

function corepackInvocation(args, platform, environment) {
  if (platform !== "win32") return { command: "corepack", args };
  if (!args.every((argument) => /^[a-z0-9@_./:-]+$/i.test(argument)))
    throw new Error(
      "Unsafe argument rejected before Windows Corepack invocation.",
    );
  const commandLine = `"${["corepack.cmd", ...args]
    .map((argument) => `"${argument}"`)
    .join(" ")}"`;
  return {
    command: environment.ComSpec || environment.COMSPEC || "cmd.exe",
    args: ["/d", "/s", "/c", commandLine],
  };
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
    const headings = [...file.text.matchAll(/^(#{2,3})\s+([^\r\n]+)$/gm)].map(
      (heading) => ({
        level: heading[1].length,
        title: heading[2].trim(),
        start: heading.index ?? 0,
        bodyStart: (heading.index ?? 0) + heading[0].length,
      }),
    );
    for (const [index, heading] of headings.entries()) {
      const container =
        /^(?:BLOCKED DECISIONS|Readiness and blocked decisions)\s*$/i.test(
          heading.title,
        );
      const explicitRecord =
        !container &&
        (/\bBD-(?:V2-)?\d/i.test(heading.title) ||
          /\bBLOCKED DECISION\b/i.test(heading.title));
      if (!explicitRecord) continue;
      const next = headings
        .slice(index + 1)
        .find((candidate) => candidate.level <= heading.level);
      const section = file.text.slice(
        heading.bodyStart,
        next?.start ?? file.text.length,
      );
      if (
        !hasSemanticField(section, ["owner"]) ||
        !hasSemanticField(section, [
          "required decision",
          "required decision/evidence",
          "required evidence",
          "decision",
        ]) ||
        !hasSemanticField(section, ["engineering gate", "implementation gate"])
      ) {
        blockers.push({
          path: file.path,
          literal: heading.title,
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

function hasSemanticField(section, names) {
  const text = section.replaceAll("**", "");
  return (
    markdownTableHasSemanticField(text, names) ||
    names.some((name) => {
      const escaped = name.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
      return (
        new RegExp(`^\\s*(?:[-*]\\s*)?${escaped}\\s*:\\s*\\S`, "im").test(
          text,
        ) ||
        new RegExp(`^\\s*\\|\\s*${escaped}\\s*\\|\\s*\\S`, "im").test(text) ||
        new RegExp(`^\\s*${escaped}\\s*\\r?\\n\\s*:\\s*\\S`, "im").test(text)
      );
    })
  );
}

function markdownTableHasSemanticField(text, names) {
  const expected = new Set(names.map((name) => name.toLowerCase()));
  const lines = text.split(/\r?\n/);

  for (let index = 0; index < lines.length - 2; index += 1) {
    const header = markdownTableCells(lines[index]);
    const separator = markdownTableCells(lines[index + 1]);
    if (
      !header ||
      !separator ||
      separator.length !== header.length ||
      !separator.every((cell) => /^:?-{3,}:?$/.test(cell))
    )
      continue;

    const matchingColumns = header
      .map((cell, column) =>
        expected.has(cell.toLowerCase()) ? column : undefined,
      )
      .filter((column) => column !== undefined);
    if (matchingColumns.length === 0) continue;

    for (let rowIndex = index + 2; rowIndex < lines.length; rowIndex += 1) {
      const row = markdownTableCells(lines[rowIndex]);
      if (!row) break;
      if (matchingColumns.some((column) => /\S/.test(row[column] ?? "")))
        return true;
    }
  }

  return false;
}

function markdownTableCells(line) {
  const trimmed = line.trim();
  if (!trimmed.startsWith("|") || !trimmed.endsWith("|")) return undefined;
  return trimmed
    .slice(1, -1)
    .split("|")
    .map((cell) => cell.trim());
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

  const inspectReference = async (file, source, target) => {
    const localTarget = localReferenceTarget(target);
    if (localTarget === undefined || localTarget.includes("*")) return;
    referencesChecked += 1;
    const destination = isRepositoryRootReference(localTarget)
      ? resolve(root, localTarget.replace(/^\//, ""))
      : resolve(file, "..", localTarget);
    if (!isInsideRoot(root, destination) || !(await pathExists(destination)))
      broken.push({ source, target, path: source });
  };

  for (const file of markdownFiles) {
    const markdown = stripFencedCode(await readFile(file, "utf8"));
    const source = slash(relative(root, file));
    if (/00-plan-index\.md$/i.test(file) && !/^\uFEFF?#\s+\S/m.test(markdown))
      invalidIndexes.push({ path: source, reason: "missing_title" });
    const historicalEvidence = source.startsWith(
      "docs/release/production-readiness/",
    );
    for (const target of historicalEvidence
      ? []
      : documentationTargets(markdown))
      await inspectReference(file, source, target);
  }

  const agentsFile = resolve(root, "AGENTS.md");
  const normativeFiles = [
    ...((await pathExists(agentsFile)) ? [agentsFile] : []),
    ...(await markdownFilesUnder(resolve(root, "docs/agent-guides"))),
    ...(await markdownFilesUnder(resolve(root, "specs"))).filter((path) =>
      /^V2-\d{3}.*\.md$/i.test(path.split(/[\\/]/).at(-1)),
    ),
  ];
  for (const file of normativeFiles) {
    const markdown = stripFencedCode(await readFile(file, "utf8"));
    const source = slash(relative(root, file));
    for (const target of inlineCodeRepositoryTargets(markdown))
      await inspectReference(file, source, target);
  }

  if (referencesChecked === 0)
    broken.push({
      path: "docs",
      reason: "no_live_references",
    });

  const generatedIndexDrift = docsExists
    ? await collectGeneratedIndexDrift(root, markdownFiles)
    : [];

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
      [...missingInputs, ...invalidIndexes, ...generatedIndexDrift],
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

async function collectGeneratedIndexDrift(root, markdownFiles) {
  const findings = [];
  const indexFiles = markdownFiles.filter((path) =>
    /00-plan-index\.md$/i.test(path),
  );
  for (const indexFile of indexFiles) {
    const directory = resolve(indexFile, "..");
    const prefix = indexFile
      .split(/[\\/]/)
      .at(-1)
      ?.match(/^(V2-\d{3})-00/i)?.[1];
    const siblings = (await readdir(directory, { withFileTypes: true }))
      .filter(
        (entry) =>
          entry.isFile() &&
          entry.name.endsWith(".md") &&
          prefix &&
          !/00-plan-index\.md$/i.test(entry.name) &&
          new RegExp(`^${prefix}-\\d{2}-`, "i").test(entry.name),
      )
      .map((entry) => entry.name);
    const indexText = await readFile(indexFile, "utf8");
    const entries = new Set();
    const coveredPlanNumbers = new Set();
    for (const match of indexText.matchAll(/`([^`\r\n]+\.md)`/g))
      entries.add(match[1].split(/[\\/]/).at(-1));
    for (const target of markdownLinkTargets(indexText))
      entries.add(target.split("#", 1)[0].split(/[\\/]/).at(-1));
    for (const match of indexText.matchAll(
      /^\|\s*(\d{2})(?:-(\d{2}))?\s*\|/gm,
    )) {
      const start = Number(match[1]);
      const end = Number(match[2] ?? match[1]);
      for (let value = start; value <= end; value += 1)
        coveredPlanNumbers.add(String(value).padStart(2, "0"));
    }
    for (const sibling of siblings) {
      const number = sibling.match(/^V2-\d{3}-(\d{2})-/i)?.[1];
      if (!entries.has(sibling) && !coveredPlanNumbers.has(number))
        findings.push({
          path: slash(relative(root, indexFile)),
          missing_entry: sibling,
          reason: "plan_not_indexed",
        });
    }
  }

  const orderPath = resolve(root, "specs/_implementation_order.md");
  if (await pathExists(orderPath)) {
    const order = await readFile(orderPath, "utf8");
    const indexed = new Set(
      [...order.matchAll(/\|\s*(V2-\d{3})\s*\|/g)].map((match) => match[1]),
    );
    const specFiles = await markdownFilesUnder(resolve(root, "specs"));
    const current = new Set(
      specFiles
        .map(
          (path) =>
            path
              .split(/[\\/]/)
              .at(-1)
              ?.match(/^(V2-\d{3})/)?.[1],
        )
        .filter(Boolean),
    );
    for (const id of current)
      if (!indexed.has(id))
        findings.push({
          path: "specs/_implementation_order.md",
          missing_entry: id,
          reason: "spec_not_indexed",
        });
  }
  return findings;
}

function documentationTargets(markdown) {
  return [...new Set(markdownLinkTargets(markdown))];
}

function inlineCodeRepositoryTargets(markdown) {
  const targets = new Set();
  let ignoredSectionLevel;
  for (const line of markdown.split(/\r?\n/)) {
    const heading = line.match(/^\s*(#{1,6})\s+(.+)$/);
    if (heading) {
      const level = heading[1].length;
      if (ignoredSectionLevel !== undefined && level <= ignoredSectionLevel)
        ignoredSectionLevel = undefined;
      if (hasNonLiveReferenceQualifier(heading[2])) ignoredSectionLevel = level;
    }
    if (
      ignoredSectionLevel !== undefined ||
      hasNonLiveReferenceQualifier(line) ||
      /^\s*(?:[-*]\s*)?(?:\*\*)?(?:create|modify|test|files?|plan(?: file)?)(?:\*\*)?\s*:/i.test(
        line,
      ) ||
      !hasRequiredReferenceContext(line)
    )
      continue;

    for (const match of line.matchAll(/`([^`\r\n]+)`/g)) {
      const target = normalizeInlineRepositoryTarget(match[1]);
      if (target !== undefined) targets.add(target);
    }
  }
  return [...targets];
}

function hasNonLiveReferenceQualifier(value) {
  return /\b(?:future|planned|generated(?:-per-run)?|per[- ]run|historical|evidence[- ]only|templates?|placeholders?|examples?|patterns?|proposed|later phase|post-launch)\b/i.test(
    value,
  );
}

function hasRequiredReferenceContext(value) {
  return /\b(?:must[- ](?:exist|be present)|source[- ]of[- ]truth|canonical(?:\s+(?:path|file|runtime|guide|location))?|authoritative(?:\s+(?:path|file|source))?|required\s+(?:path|file)|read|use)\b/i.test(
    value,
  );
}

function normalizeInlineRepositoryTarget(value) {
  const normalized = value
    .trim()
    .replaceAll("\\", "/")
    .replace(/^\.\//, "")
    .replace(/:\d+(?:-\d+)?$/, "");
  if (/\s|[<>{}*$]|\[|\]|\.\.\./.test(normalized)) return undefined;
  return /^(?:AGENTS\.md|package\.json|pnpm-(?:lock|workspace)\.yaml|(?:\.github|apps|artifacts|docs|packages|scripts|services|specs|tools)\/[^/].*)$/i.test(
    normalized,
  )
    ? normalized
    : undefined;
}

function markdownLinkTargets(markdown) {
  const targets = [];
  const pattern = /!?\[[^\]]*\]\((<[^>]+>|[^\s)]+)(?:\s+["'][^"']*["'])?\)/g;
  for (const match of markdown.matchAll(pattern))
    targets.push(match[1].replace(/^<|>$/g, ""));
  return targets;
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

function isRepositoryRootReference(target) {
  return (
    target.startsWith("/") ||
    /^(?:AGENTS\.md|package\.json|pnpm-(?:lock|workspace)\.yaml|(?:\.github|apps|artifacts|docs|packages|scripts|services|specs|tools)\/)/i.test(
      target,
    )
  );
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

async function writeJsonArtifact(root, path, value) {
  const absolute = resolve(root, path);
  await mkdir(resolve(absolute, ".."), { recursive: true });
  await writeFile(absolute, `${JSON.stringify(value, null, 2)}\n`);
}

async function probeHttp(baseURL, paths) {
  try {
    for (const path of paths) {
      const response = await fetch(new URL(path, baseURL), {
        signal: AbortSignal.timeout(3000),
      });
      if (!response.ok) return { ok: false, error: `http_${response.status}` };
    }
    return { ok: true };
  } catch {
    return { ok: false, error: "http_probe_failed" };
  }
}

async function probeTcp(address) {
  try {
    const target = new URL(address);
    const port = Number(
      target.port || (target.protocol === "rediss:" ? 6380 : 6379),
    );
    return await new Promise((resolveProbe) => {
      const socket = createConnection({ host: target.hostname, port });
      const finish = (result) => {
        socket.destroy();
        resolveProbe(result);
      };
      socket.setTimeout(3000, () =>
        finish({ ok: false, error: "tcp_timeout" }),
      );
      socket.once("connect", () => finish({ ok: true }));
      socket.once("error", () =>
        finish({ ok: false, error: "tcp_probe_failed" }),
      );
    });
  } catch {
    return { ok: false, error: "invalid_tcp_url" };
  }
}

function runCommand(invocation) {
  return new Promise((resolveResult) => {
    const child = spawn(invocation.command, invocation.args, {
      cwd: invocation.cwd,
      env: invocation.environment ?? process.env,
      shell: false,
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
