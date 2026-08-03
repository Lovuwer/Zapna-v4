import assert from "node:assert/strict";
import { mkdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { compileCapsuleReadiness } from "./capsule-readiness.mjs";

async function fixture(name) {
  const root = join(tmpdir(), "zapna-execution-capsules", name);
  await rm(root, { recursive: true, force: true });
  await mkdir(join(root, "docs", "specs"), { recursive: true });
  await mkdir(join(root, "docs", "plans", "V2-900"), { recursive: true });
  await mkdir(join(root, "services", "core", "internal", "example"), { recursive: true });
  await mkdir(join(root, "services", "core", "migrations"), { recursive: true });
  await writeFile(join(root, "docs", "specs", "V2-900-example.md"), "# Example\n");
  await writeFile(join(root, "docs", "plans", "V2-900", "01-example.md"), "# Plan\n");
  await writeFile(join(root, "services", "core", "internal", "example", "example.go"), "package example\n");
  await writeFile(join(root, "services", "core", "internal", "example", "example_test.go"), "package example\n");
  return root;
}

function readyCapsule() {
  return {
    schema_version: "execution-capsule.v1",
    spec_id: "V2-900",
    capsule_id: "V2-900-example",
    authority: "Example",
    base_sha: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    plan_path: "docs/plans/V2-900/01-example.md",
    production_files: [
      "services/core/internal/example/example.go",
      "services/core/internal/example/example_test.go",
    ],
    migrations: [],
    shared_contracts: [],
    dependencies: [],
    required_environment: [],
    fixtures: [],
    external_evidence: [],
    gates: {
      edit: [
        {
          id: "example-format",
          kind: "static",
          command: "gofmt -d services/core/internal/example/example.go",
        },
      ],
      capsule: [
        {
          id: "example-unit",
          kind: "unit",
          command: "go test ./internal/example -run '^TestExample$'",
        },
        {
          id: "example-integration",
          kind: "integration",
          command: "go test -tags=integration ./internal/example -run '^TestExampleIntegration$'",
        },
      ],
      batch: [],
      milestone: [],
    },
  };
}

const readyGit = {
  hasObject: async () => true,
  isAncestor: async () => true,
};

test("returns READY for a bounded capsule with satisfied foundations", async () => {
  const root = await fixture("ready");
  const result = await compileCapsuleReadiness(readyCapsule(), {
    root,
    headSha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    git: readyGit,
  });

  assert.equal(result.status, "READY");
  assert.equal(result.missing.length, 0);
  assert.equal(result.summary.production_files, 2);
  assert.equal(result.summary.capsule_gates, 2);
});

test("returns structured NOT_READY findings for oversized and unresolved work", async () => {
  const root = await fixture("not-ready");
  const capsule = readyCapsule();
  capsule.production_files = Array.from(
    { length: 13 },
    (_, index) => `services/core/internal/example/file-${index}.go`,
  );
  capsule.dependencies = [{
    spec_id: "V2-004",
    sha: "cccccccccccccccccccccccccccccccccccccccc",
  }];
  capsule.shared_contracts = [
    { name: "openapi", owner: "V2-900" },
    { name: "generated-client", owner: "V2-900" },
  ];
  capsule.external_evidence = [{ name: "staging-telemetry", tier: "capsule" }];

  const result = await compileCapsuleReadiness(capsule, {
    root,
    headSha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    git: {
      hasObject: async () => true,
      isAncestor: async () => false,
    },
  });

  assert.equal(result.status, "NOT_READY");
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_TOO_MANY_PRODUCTION_FILES"), true);
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_DEPENDENCY_NOT_ANCESTOR"), true);
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_TOO_MANY_SHARED_CONTRACTS"), true);
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_EXTERNAL_EVIDENCE_WRONG_TIER"), true);
});

test("rejects migration identifier collisions and zero-selector capsule gates", async () => {
  const root = await fixture("migration-conflict");
  await writeFile(
    join(root, "services", "core", "migrations", "202608030900_existing.sql"),
    "-- existing\n",
  );
  const capsule = readyCapsule();
  capsule.migrations = [{
    id: "202608030900",
    path: "services/core/migrations/202608030900_v2_900_example.sql",
  }];
  capsule.gates.capsule[0].command = "go test ./internal/example";

  const result = await compileCapsuleReadiness(capsule, {
    root,
    headSha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    git: readyGit,
  });

  assert.equal(result.status, "NOT_READY");
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_MIGRATION_ID_COLLISION"), true);
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_GATE_NOT_FOCUSED"), true);
});
