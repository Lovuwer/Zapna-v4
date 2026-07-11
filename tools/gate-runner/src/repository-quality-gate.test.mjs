import assert from "node:assert/strict";
import { mkdir, mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

import {
  QUALITY_GATE_IDS,
  collectRepositoryQualityChecks,
  repositoryQualityGateOutput,
} from "./repository-quality-gate.mjs";

test("quality gates run the exact non-recursive format, integration, and build subchecks", async () => {
  const root = await fixtureRoot("commands");
  const commands = [];
  const runCommand = async (invocation) => {
    commands.push(invocation);
    if (invocation.purpose === "tracked-files") {
      return {
        exitCode: 0,
        stdout: [
          "docs/agent-guides/v2-foundation-spec-usage.md",
          "package.json",
          "packages/active/src.ts",
          "scripts/check.js",
          "scripts/check.mjs",
          "scripts/check.cjs",
          "services/core/main.go",
        ].join("\0"),
        stderr: "",
      };
    }
    return { exitCode: 0, stdout: "ok", stderr: "" };
  };
  const environment = {
    ZAPNA_TEST_DATABASE_URL: "postgres://fixture.invalid/zapna",
    ZAPNA_TEST_REDIS_URL: "redis://fixture.invalid:6379",
    ZAPNA_TEST_PROVIDER_FAKE_URL: "http://provider-fake.invalid",
    ZAPNA_CORE_BASE_URL: "http://core.invalid",
  };
  const probeCalls = [];
  const probes = {
    tcp: async (url) => {
      probeCalls.push(["tcp", url]);
      return { ok: true };
    },
    http: async (url, paths) => {
      probeCalls.push(["http", url, paths]);
      return { ok: true };
    },
  };

  for (const gate of QUALITY_GATE_IDS) {
    const checks = await collectRepositoryQualityChecks(gate, root, {
      runCommand,
      environment,
      probes,
      platform: "linux",
    });
    const output = repositoryQualityGateOutput(gate, checks);
    assert.ok(checks.length > 0, gate);
    assert.equal(
      checks.some((check) => check.status === "not_applicable"),
      false,
      gate,
    );
    assert.equal(output.result, "passed", JSON.stringify(output, null, 2));
    assert.equal(output.mode, "blocking", gate);
  }

  assertInvocation(commands, "tracked-files", "git", [
    "ls-files",
    "-co",
    "--exclude-standard",
    "-z",
  ]);
  assert.equal(
    commands.some(
      (item) =>
        item.purpose === "prettier" &&
        item.args.includes("--check") &&
        item.args.includes("package.json") &&
        item.args.includes("scripts/check.js") &&
        item.args.includes("scripts/check.mjs") &&
        item.args.includes("scripts/check.cjs"),
    ),
    true,
  );
  assert.equal(
    commands.some(
      (item) =>
        item.purpose === "gofmt" &&
        item.command === "gofmt" &&
        item.args.includes("services/core/main.go"),
    ),
    true,
  );
  assert.equal(
    commands.some(
      (item) =>
        item.purpose === "js-smoke" &&
        item.args.includes("scripts/launch/smoke.test.mjs"),
    ),
    true,
  );
  assert.equal(
    commands.some(
      (item) =>
        item.purpose === "go-integration" &&
        item.command === "go" &&
        item.args.join(" ") === "test ./... -count=1",
    ),
    true,
  );
  assert.equal(
    commands.some(
      (item) =>
        item.purpose === "go-build" &&
        item.command === "go" &&
        item.args.join(" ") === "build ./...",
    ),
    true,
  );
  assert.equal(
    commands.some(
      (item) =>
        item.purpose === "workspace-build" &&
        item.args.includes("@zapna/active"),
    ),
    true,
  );
  for (const app of ["customer-app", "picker-app", "rider-app"]) {
    assert.equal(
      commands.some(
        (item) =>
          item.purpose === "expo-prebuild-config" &&
          item.args.join(" ") ===
            `pnpm --filter @zapna/${app} exec expo config --type prebuild`,
      ),
      true,
      app,
    );
  }
  assert.equal(
    probeCalls.some(([kind]) => kind === "tcp"),
    true,
  );
  assert.equal(probeCalls.filter(([kind]) => kind === "http").length, 2);
  assert.equal(
    commands.some((item) => /repo:build/.test(item.args.join(" "))),
    false,
    "build gate recursed through root",
  );
  assert.equal(
    commands
      .filter((item) => item.gate === "repo:build")
      .every((item) => item.environment?.ZAPNA_REPOSITORY_BUILD_ACTIVE === "1"),
    true,
    "build children did not inherit the recursion guard",
  );

  const integration = repositoryQualityGateOutput(
    "repo:test:integration",
    await collectRepositoryQualityChecks("repo:test:integration", root, {
      runCommand,
      environment,
      probes,
      platform: "linux",
    }),
  );
  assert.deepEqual(
    integration.artifacts.map((artifact) => artifact.path),
    [
      "artifacts/repository-quality/js-smoke.tap",
      "artifacts/repository-quality/go-integration.log",
      "artifacts/repository-quality/integration-service-contracts.json",
      "artifacts/repository-quality/service-smoke.log",
    ],
  );
});

test("format fails on dirty working-tree Go files reported by gofmt", async () => {
  const root = await fixtureRoot("gofmt-dirty");
  const runCommand = async (invocation) => {
    if (invocation.purpose === "tracked-files")
      return { exitCode: 0, stdout: "services/core/main.go\0", stderr: "" };
    if (invocation.purpose === "gofmt")
      return { exitCode: 0, stdout: "services/core/main.go\n", stderr: "" };
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  const checks = await collectRepositoryQualityChecks("repo:format", root, {
    runCommand,
  });
  assert.equal(
    checks.some(
      (check) =>
        check.code === "V2-001-POLICY-GOFMT" && check.status === "fail",
    ),
    true,
  );
});

test("integration fails closed on each required service contract", async () => {
  const root = await fixtureRoot("integration-service");
  const checks = await collectRepositoryQualityChecks(
    "repo:test:integration",
    root,
    {
      environment: {},
      runCommand: async () => ({ exitCode: 0, stdout: "ok", stderr: "" }),
    },
  );
  const expected = new Map([
    ["EVIDENCE-INTEGRATION-POSTGRES", "ZAPNA_TEST_DATABASE_URL"],
    ["EVIDENCE-INTEGRATION-REDIS", "ZAPNA_TEST_REDIS_URL"],
    ["EVIDENCE-INTEGRATION-PROVIDER-FAKE", "ZAPNA_TEST_PROVIDER_FAKE_URL"],
    ["EVIDENCE-INTEGRATION-SERVICE-SMOKE", "ZAPNA_CORE_BASE_URL"],
  ]);
  for (const [code, variable] of expected) {
    const service = checks.find((check) => check.code === code);
    assert.equal(service?.status, "fail", code);
    assert.match(service?.action ?? "", new RegExp(variable), code);
  }
});

test("integration rejects configured service bindings when active probes fail", async () => {
  const root = await fixtureRoot("integration-probes");
  const checks = await collectRepositoryQualityChecks(
    "repo:test:integration",
    root,
    {
      environment: {
        ZAPNA_TEST_DATABASE_URL: "postgres://fixture.invalid/zapna",
        ZAPNA_TEST_REDIS_URL: "redis://fixture.invalid:6379",
        ZAPNA_TEST_PROVIDER_FAKE_URL: "http://provider.invalid",
        ZAPNA_CORE_BASE_URL: "http://core.invalid",
      },
      probes: {
        tcp: async () => ({ ok: false, error: "connection refused" }),
        http: async () => ({ ok: false, error: "unhealthy" }),
      },
      runCommand: async () => ({ exitCode: 0, stdout: "ok", stderr: "" }),
    },
  );
  for (const code of [
    "EVIDENCE-INTEGRATION-REDIS",
    "EVIDENCE-INTEGRATION-PROVIDER-FAKE",
    "EVIDENCE-INTEGRATION-SERVICE-SMOKE",
  ]) {
    assert.equal(
      checks.find((check) => check.code === code)?.status,
      "fail",
      code,
    );
  }
});

test("build rejects deferred workspace scripts and still enumerates active builds", async () => {
  const root = await fixtureRoot("deferred-build", { deferredBuild: true });
  const commands = [];
  const checks = await collectRepositoryQualityChecks("repo:build", root, {
    platform: "linux",
    runCommand: async (invocation) => {
      commands.push(invocation);
      return { exitCode: 0, stdout: "ok", stderr: "" };
    },
  });
  assert.equal(
    checks.some(
      (check) =>
        check.code === "V2-001-POLICY-DEFERRED-BUILD" &&
        check.status === "fail",
    ),
    true,
  );
  assert.equal(
    commands.some(
      (item) =>
        item.purpose === "workspace-build" &&
        item.args.includes("@zapna/active"),
    ),
    true,
  );
  assert.equal(
    commands.some((item) => item.args.includes("@zapna/deferred")),
    false,
  );
});

test("build uses a safe Windows cmd invocation and rejects recursion, no-ops, and metachar names", async () => {
  const recursiveRoot = await fixtureRoot("recursive-build");
  const recursiveCommands = [];
  const recursiveChecks = await collectRepositoryQualityChecks(
    "repo:build",
    recursiveRoot,
    {
      environment: { ZAPNA_REPOSITORY_BUILD_ACTIVE: "1" },
      runCommand: async (invocation) => {
        recursiveCommands.push(invocation);
        return { exitCode: 0, stdout: "ok", stderr: "" };
      },
    },
  );
  assert.equal(recursiveCommands.length, 0);
  assert.equal(
    recursiveChecks.some(
      (check) =>
        check.code === "V2-001-POLICY-BUILD-RECURSION" &&
        check.status === "fail",
    ),
    true,
  );

  const root = await fixtureRoot("unsafe-builds");
  await writeAt(
    root,
    "packages/direct-recursion/package.json",
    JSON.stringify({
      name: "@zapna/direct-recursion",
      scripts: {
        build:
          "node ../../tools/gate-runner/src/repository-quality-gate.mjs repo:build",
      },
    }),
  );
  await writeAt(
    root,
    "packages/renamed-recursion/package.json",
    JSON.stringify({
      name: "@zapna/renamed-recursion",
      scripts: {
        build: "pnpm run compile",
        compile:
          "node ../../tools/gate-runner/src/repository-quality-gate.mjs repo:build",
      },
    }),
  );
  await writeAt(
    root,
    "packages/no-op/package.json",
    JSON.stringify({
      name: "@zapna/no-op",
      scripts: { build: 'node -e "process.exit(0)"' },
    }),
  );
  await writeAt(
    root,
    "packages/metachar/package.json",
    JSON.stringify({
      name: "@zapna/metachar;whoami",
      scripts: { build: "tsc -p tsconfig.json --noEmit" },
    }),
  );
  await writeAt(
    root,
    "apps/real-web/package.json",
    JSON.stringify({
      name: "@zapna/real-web",
      scripts: { build: "vite build" },
    }),
  );
  await writeAt(
    root,
    "tools/real-cli/package.json",
    JSON.stringify({
      name: "@zapna/real-cli",
      scripts: { build: "node src/cli.mjs --report json" },
    }),
  );

  const commands = [];
  const checks = await collectRepositoryQualityChecks("repo:build", root, {
    environment: { ComSpec: "C:\\Windows\\System32\\cmd.exe" },
    platform: "win32",
    runCommand: async (invocation) => {
      commands.push(invocation);
      return { exitCode: 0, stdout: "ok", stderr: "" };
    },
  });
  const rejected = checks.filter(
    (check) =>
      check.code === "V2-001-POLICY-DEFERRED-BUILD" && check.status === "fail",
  );
  assert.equal(rejected.length, 4);
  for (const name of [
    "@zapna/direct-recursion",
    "@zapna/renamed-recursion",
    "@zapna/no-op",
    "@zapna/metachar;whoami",
  ])
    assert.equal(
      commands.some((item) => item.args.join(" ").includes(name)),
      false,
      name,
    );
  for (const name of ["@zapna/active", "@zapna/real-web", "@zapna/real-cli"])
    assert.equal(
      commands.some(
        (item) =>
          item.purpose === "workspace-build" &&
          item.args.join(" ").includes(name),
      ),
      true,
      name,
    );
  const windowsBuild = commands.find(
    (item) =>
      item.purpose === "workspace-build" &&
      item.args.join(" ").includes("@zapna/active"),
  );
  assert.equal(windowsBuild?.command, "C:\\Windows\\System32\\cmd.exe");
  assert.deepEqual(windowsBuild?.args.slice(0, 3), ["/d", "/s", "/c"]);
  assert.equal(
    windowsBuild?.args[3],
    '""corepack.cmd" "pnpm" "--filter" "@zapna/active" "run" "build""',
  );
});

test("spec lint blocks stale paths, repeated filler, hidden blockers, and invalid allowlists", async () => {
  const root = await fixtureRoot("spec-lint", {
    specs: {
      "V2-100-one.md":
        "# One\n\napps/customer-mobile\n\nGeneric resource CRUD state machine observability failure modes rollout and rollback filler repeated across specifications.\n\n## Delivery\n\n### BLOCKED DECISION BD-100\n",
      "V2-101-two.md":
        "# Two\n\nGeneric resource CRUD state machine observability failure modes rollout and rollback filler repeated across specifications.\n",
    },
    allowlist: {
      schema_version: "spec-lint-allowlist.v1",
      entries: [
        {
          match_type: "regex",
          match: ".*",
          target_file: "specs/V2-100-one.md",
          owner: "x",
          reason: "x",
          expires_at: "2020-01-01",
          reviewers: ["Platform"],
          evidence_only: false,
        },
      ],
    },
  });
  const checks = await collectRepositoryQualityChecks("repo:spec", root, {
    now: new Date("2026-07-11T00:00:00Z"),
  });
  for (const code of [
    "V2-001-POLICY-STALE-MOBILE",
    "V2-001-POLICY-SCAFFOLD-FILLER",
    "V2-001-POLICY-BLOCKED-DECISION",
    "V2-001-POLICY-SPEC-ALLOWLIST",
  ]) {
    assert.equal(
      checks.some((check) => check.code === code && check.status === "fail"),
      true,
      code,
    );
  }
});

test("blocked-decision lint accepts V2-003, V2-015, V2-020, V2-022, and V2-058 variants", async () => {
  const root = await fixtureRoot("blocked-valid-forms", {
    specs: {
      "V2-003-singular.md":
        "# V2-003\n\n## BLOCKED DECISION\n\n| ID | Owner | Required decision | Engineering gate |\n|---|---|---|---|\n| BD-001 | Commerce | Approve production compatibility. | Keep customer-paid flags off. |\n",
      "V2-015-h2-records.md":
        "# V2-015\n\n## BLOCKED DECISION BD-015-001 - Dependency readiness\n\nOwner: Release.\n\nRequired decision: approve versions.\n\nEngineering gate: no production traffic.\n\n## BLOCKED DECISION BD-015-002 - Thresholds\n\n| Field | Value |\n|---|---|\n| Owner | Mobile |\n| Required decision | approve thresholds |\n| Engineering gate | remain disabled |\n",
      "V2-020-global-follow-up.md":
        "# V2-020\n\n## BLOCKED DECISIONS\n\n### BLOCKED DECISION BD-001: Global follow-up\n\n| ID | Required evidence | Owner | Implementation gate |\n|---|---|---|---|\n| BD-001 | Verify the merged notification contract. | Notifications | Keep Mailgun disabled. |\n",
      "V2-022-required-evidence.md":
        "# V2-022\n\n## BLOCKED DECISIONS\n\n### BLOCKED DECISION: Live AI Provider Evidence\n\nOwner: AI platform.\n\nRequired evidence: approved provider proof.\n\nEngineering gate: provider calls remain disabled.\n",
      "V2-058-readiness.md":
        "# V2-058\n\n## Readiness and blocked decisions\n\n### BLOCKED DECISION BD-001: Named owners\n\nOwner\n: Payments\n\nDecision\n: name owners\n\nImplementation gate\n: remain disabled\n",
    },
  });
  const checks = await collectRepositoryQualityChecks("repo:spec", root);
  assert.equal(
    checks.find((check) => check.code === "V2-001-POLICY-BLOCKED-DECISION")
      ?.status,
    "pass",
  );
});

test("docs scans every Markdown tree and fails on missing roots, indexes, and references", async () => {
  const missingRoot = await mkdtemp(
    join(tmpdir(), "zapna-quality-docs-missing-"),
  );
  const missingChecks = await collectRepositoryQualityChecks(
    "repo:docs",
    missingRoot,
  );
  assert.equal(
    missingChecks.some(
      (check) => check.code === "DRIFT-DOCS-ROOT" && check.status === "fail",
    ),
    true,
  );
  assert.equal(
    missingChecks.some(
      (check) => check.code === "DRIFT-DOCS-INDEX" && check.status === "fail",
    ),
    true,
  );

  const root = await fixtureRoot("broken-docs", {
    extraDocs: {
      "runbooks/broken.md": "# Broken\n\n[Missing](../missing.md)\n",
    },
  });
  const checks = await collectRepositoryQualityChecks("repo:docs", root);
  assert.equal(
    checks.some(
      (check) =>
        check.code === "DRIFT-DOCS-REFERENCE" && check.status === "fail",
    ),
    true,
  );
});

test("docs ignores planned inline-code paths but detects canonical index drift", async () => {
  const root = await fixtureRoot("planned-docs", {
    extraDocs: {
      "runbooks/planned.md":
        "# Planned\n\nCreate: `docs/release/future-review.md`\n\nHistorical evidence: `docs/old/missing.md`.\n",
      "plans/V2-001-01-future.md": "# Future plan\n",
    },
  });
  const checks = await collectRepositoryQualityChecks("repo:docs", root);
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DOCS-REFERENCE")?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DOCS-INDEX")?.status,
    "fail",
  );
});

test("docs validates normative inline-code paths and ignores declared future work", async () => {
  const root = await fixtureRoot("normative-inline-docs");
  await writeAt(
    root,
    "AGENTS.md",
    [
      "# Instructions",
      "",
      "The canonical runtime is `services/core/main.go`.",
      "The V2-001 source-of-truth path is must-exist: `docs/agent-guides/missing.md`.",
      "Create: `docs/release/future-review.md`.",
      "Historical evidence only: `artifacts/old/missing.json`.",
      "",
    ].join("\n"),
  );
  await writeAt(
    root,
    "specs/V2-002-planned-inline.md",
    "# Planned\n\nModify: `apps/future-app/package.json`\n\nTest: `packages/future/test.mjs`\n",
  );
  await writeAt(
    root,
    "specs/V2-023-generated-evidence.md",
    "# V2-023\n\nThe future pilot generates per-run evidence at `artifacts/pilots/<tenant_id>/<NNN>/result.json`.\n\nThe evidence template must use `docs/release/pilots/{run_id}/evidence.json`.\n",
  );
  await writeAt(
    root,
    "specs/V2-047-template-paths.md",
    "# V2-047\n\nPlanned template path: `packages/templates/*/schema.json`.\n\nReference example: `docs/privacy/missing-neutral.md`.\n\nThe generated-per-run artifact will be `artifacts/privacy/{tenant_id}/report.json`.\n",
  );
  await writeAt(
    root,
    "specs/_historical_integration_report.md",
    "# Historical report\n\nThe archived report says to use `services/missing/history.go`.\n",
  );

  const checks = await collectRepositoryQualityChecks("repo:docs", root);
  const references = checks.find(
    (check) => check.code === "DRIFT-DOCS-REFERENCE",
  );
  assert.equal(references?.status, "fail");
  assert.deepEqual(references?.findings, [
    {
      source: "AGENTS.md",
      target: "docs/agent-guides/missing.md",
      path: "AGENTS.md",
    },
  ]);
  assert.doesNotMatch(references?.message ?? "", /Validated 0/);

  const noReferencesRoot = await fixtureRoot("no-live-doc-references");
  await writeAt(
    noReferencesRoot,
    "docs/agent-guides/v2-foundation-spec-usage.md",
    "# Foundation guide\n",
  );
  const noReferenceChecks = await collectRepositoryQualityChecks(
    "repo:docs",
    noReferencesRoot,
  );
  const noReferences = noReferenceChecks.find(
    (check) => check.code === "DRIFT-DOCS-REFERENCE",
  );
  assert.equal(noReferences?.status, "fail");
  assert.equal(
    noReferences?.findings.some(
      (finding) => finding.reason === "no_live_references",
    ),
    true,
  );
});

test("unknown repository quality gate fails closed", async () => {
  await assert.rejects(
    collectRepositoryQualityChecks(
      "repo:unknown",
      await fixtureRoot("unknown"),
    ),
    /Unsupported repository quality gate/,
  );
});

function assertInvocation(commands, purpose, command, args) {
  const invocation = commands.find((item) => item.purpose === purpose);
  assert.equal(invocation?.command, command);
  assert.deepEqual(invocation?.args, args);
}

async function fixtureRoot(name, options = {}) {
  const root = await mkdtemp(join(tmpdir(), `zapna-quality-${name}-`));
  await writeAt(
    root,
    "package.json",
    JSON.stringify({ name: "@zapna/repo", private: true }),
  );
  await writeAt(
    root,
    "services/core/main.go",
    "package main\n\nfunc main() {}\n",
  );
  await writeAt(
    root,
    "docs/agent-guides/v2-foundation-spec-usage.md",
    "# Foundation guide\n\n[Plan](../plans/V2-001-00-plan-index.md)\n[Map](../specs/00-phase1-workflow-map.md)\n",
  );
  await writeAt(root, "docs/plans/V2-001-00-plan-index.md", "# V2-001 plan\n");
  await writeAt(
    root,
    "docs/specs/00-phase1-workflow-map.md",
    "# Phase 1 map\n",
  );
  await writeAt(root, "scripts/launch/smoke.test.mjs", "// fixture\n");
  await writeAt(
    root,
    "scripts/launch/foundation-reality-drill.test.mjs",
    "// fixture\n",
  );
  await writeAt(root, "scripts/repo/expo-gate.ts", "// fixture\n");
  await writeAt(root, "packages/active/src.ts", "export {};\n");
  await writeAt(
    root,
    "packages/active/package.json",
    JSON.stringify({
      name: "@zapna/active",
      private: true,
      scripts: { build: "tsc -p tsconfig.json --noEmit" },
    }),
  );
  if (options.deferredBuild) {
    await writeAt(
      root,
      "packages/deferred/package.json",
      JSON.stringify({
        name: "@zapna/deferred",
        private: true,
        scripts: {
          build: "node ../../tools/repo-layout/src/deferred-gate.mjs deferred",
        },
      }),
    );
  }
  const specs = options.specs ?? {
    "V2-001-fixture.md": "# Fixture\n\n## BLOCKED DECISIONS\n\nNone.\n",
  };
  for (const [path, contents] of Object.entries(specs))
    await writeAt(root, `specs/${path}`, contents);
  await writeAt(
    root,
    "specs/_implementation_order.md",
    `# Implementation Order\n\n${[
      ...new Set(Object.keys(specs).map((path) => path.match(/^V2-\d+/)?.[0])),
    ]
      .filter(Boolean)
      .map((id) => `| ${id} | active |`)
      .join("\n")}\n`,
  );
  await writeAt(
    root,
    "docs/release/spec-lint-allowlist.json",
    JSON.stringify(
      options.allowlist ?? {
        schema_version: "spec-lint-allowlist.v1",
        entries: [],
      },
    ),
  );
  for (const [path, contents] of Object.entries(options.extraDocs ?? {}))
    await writeAt(root, `docs/${path}`, contents);
  return root;
}

async function writeAt(root, path, contents) {
  const destination = join(root, path);
  await mkdir(join(destination, ".."), { recursive: true });
  await writeFile(destination, contents);
}
