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
          "services/core/main.go",
        ].join("\0"),
        stderr: "",
      };
    }
    return { exitCode: 0, stdout: "ok", stderr: "" };
  };
  const environment = {
    ZAPNA_TEST_DATABASE_URL: "postgres://fixture.invalid/zapna",
  };

  for (const gate of QUALITY_GATE_IDS) {
    const checks = await collectRepositoryQualityChecks(gate, root, {
      runCommand,
      environment,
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
        item.args.includes("package.json"),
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
  assert.equal(
    commands.some((item) => /repo:build/.test(item.args.join(" "))),
    false,
    "build gate recursed through root",
  );

  const integration = repositoryQualityGateOutput(
    "repo:test:integration",
    await collectRepositoryQualityChecks("repo:test:integration", root, {
      runCommand,
      environment,
    }),
  );
  assert.deepEqual(
    integration.artifacts.map((artifact) => artifact.path),
    [
      "artifacts/repository-quality/js-smoke.tap",
      "artifacts/repository-quality/go-integration.log",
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

test("integration fails closed when its required Postgres service is unavailable", async () => {
  const root = await fixtureRoot("integration-service");
  const checks = await collectRepositoryQualityChecks(
    "repo:test:integration",
    root,
    {
      environment: {},
      runCommand: async () => ({ exitCode: 0, stdout: "ok", stderr: "" }),
    },
  );
  const service = checks.find(
    (check) => check.code === "EVIDENCE-INTEGRATION-SERVICE",
  );
  assert.equal(service?.status, "fail");
  assert.match(service?.action ?? "", /ZAPNA_TEST_DATABASE_URL/);
});

test("build rejects deferred workspace scripts and still enumerates active builds", async () => {
  const root = await fixtureRoot("deferred-build", { deferredBuild: true });
  const commands = [];
  const checks = await collectRepositoryQualityChecks("repo:build", root, {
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

test("spec lint blocks stale paths, repeated filler, hidden blockers, and invalid allowlists", async () => {
  const root = await fixtureRoot("spec-lint", {
    specs: {
      "V2-100-one.md":
        "# One\n\napps/customer-mobile\n\nGeneric resource CRUD state machine observability failure modes rollout and rollback filler repeated across specifications.\n\nImplementation is blocked pending an unnamed decision.\n",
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
  await writeAt(root, "packages/active/src.ts", "export {};\n");
  await writeAt(
    root,
    "packages/active/package.json",
    JSON.stringify({
      name: "@zapna/active",
      private: true,
      scripts: { build: "node build.mjs" },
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
