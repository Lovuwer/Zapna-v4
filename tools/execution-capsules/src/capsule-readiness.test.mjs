import assert from "node:assert/strict";
import { mkdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { loadCapabilityCatalog } from "../../repo-layout/src/capability-catalog.mjs";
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
  await writeFile(
    join(root, "services", "core", "internal", "example", "example.go"),
    "package example\n\nfunc Example() {}\n",
  );
  await writeFile(
    join(root, "services", "core", "internal", "example", "example_test.go"),
    "package example\n\nfunc TestExample() {}\n",
  );
  await writeFile(
    join(root, "services", "core", "internal", "example", "module.manifest.json"),
    `${JSON.stringify({
      schema_version: "module.manifest.v1",
      id: "core.example",
      path: "services/core/internal/example",
      kind: "service-module",
      status: "active",
      owner: "Test",
      summary: "Example capability boundary used by capsule readiness tests.",
      aliases: ["example capability"],
      capabilities: [{
        id: "example.capability",
        scope: "Example test behavior.",
        ownership: "exclusive",
      }],
      does_not_own: [],
      public_entry_points: [{
        path: "services/core/internal/example/example.go",
        symbol: "Example",
      }],
      preferred_example: {
        path: "services/core/internal/example/example_test.go",
        symbol: "TestExample",
      },
      authority: [{
        path: "docs/specs/V2-900-example.md",
        kind: "current-spec",
      }],
      focused_checks: ["go test ./internal/example -run '^TestExample$'"],
    }, null, 2)}\n`,
  );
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

async function readyCapsuleV2(root) {
  const capsule = readyCapsule();
  const catalog = await loadCapabilityCatalog(root);
  capsule.schema_version = "execution-capsule.v2";
  capsule.context = {
    repo_sha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    catalog_digest: catalog.digest,
    intent: "Extend the example capability.",
    selected_modules: ["core.example"],
  };
  capsule.module_decisions = [{
    capability: "example.capability",
    action: "extend",
    module_id: "core.example",
    rationale: "The catalog identifies the existing example boundary.",
  }];
  capsule.discovery_evidence = {
    context_tokens: 240,
    candidate_count: 1,
    selected_candidate_rank: 1,
    commands_before_relevant_file: 1,
  };
  return capsule;
}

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

test("accepts execution-capsule.v2 with fresh catalog context and an extension decision", async () => {
  const root = await fixture("ready-v2");
  const capsule = await readyCapsuleV2(root);
  const result = await compileCapsuleReadiness(capsule, {
    root,
    headSha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    git: readyGit,
  });

  assert.equal(result.status, "READY");
  assert.equal(result.missing.length, 0);
  assert.equal(result.summary.selected_modules, 1);
  assert.equal(result.summary.module_decisions, 1);
});

test("rejects stale v2 context and use decisions that name no catalog owner", async () => {
  const root = await fixture("stale-v2");
  const capsule = await readyCapsuleV2(root);
  capsule.context.repo_sha = "cccccccccccccccccccccccccccccccccccccccc";
  capsule.context.catalog_digest = "0".repeat(64);
  capsule.context.selected_modules = ["core.missing"];
  capsule.module_decisions[0].module_id = "core.missing";

  const result = await compileCapsuleReadiness(capsule, {
    root,
    headSha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    git: readyGit,
  });

  assert.equal(result.status, "NOT_READY");
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_CONTEXT_SHA_STALE"), true);
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_CATALOG_DIGEST_STALE"), true);
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_SELECTED_MODULE_UNKNOWN"), true);
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_DECISION_MODULE_UNKNOWN"), true);
});

test("requires a rationale when v2 deliberately introduces a capability", async () => {
  const root = await fixture("introduce-v2");
  const capsule = await readyCapsuleV2(root);
  capsule.context.selected_modules = [];
  capsule.module_decisions = [{
    capability: "example.new-capability",
    action: "introduce",
    module_id: null,
    rationale: "",
  }];
  capsule.discovery_evidence.candidate_count = 0;
  capsule.discovery_evidence.selected_candidate_rank = null;

  const result = await compileCapsuleReadiness(capsule, {
    root,
    headSha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    git: readyGit,
  });

  assert.equal(result.status, "NOT_READY");
  assert.equal(result.missing.some((item) => item.code === "CAPSULE_INTRODUCE_RATIONALE_MISSING"), true);
});

test("accepts a legitimate v2 introduction with no catalog owner and a rationale", async () => {
  const root = await fixture("valid-introduce-v2");
  const capsule = await readyCapsuleV2(root);
  capsule.context.intent = "Introduce a genuinely new satellite decoder capability.";
  capsule.context.selected_modules = [];
  capsule.module_decisions = [{
    capability: "satellite.frame-decoding",
    action: "introduce",
    module_id: null,
    rationale: "The catalog contains no satellite or binary frame-decoding owner that can be extended.",
  }];
  capsule.discovery_evidence.candidate_count = 0;
  capsule.discovery_evidence.selected_candidate_rank = null;

  const result = await compileCapsuleReadiness(capsule, {
    root,
    headSha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    git: readyGit,
  });

  assert.equal(result.status, "READY");
  assert.equal(result.missing.length, 0);
});
