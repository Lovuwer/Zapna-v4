import assert from "node:assert/strict";
import { mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { loadAgentRoutingPolicy } from "./agent-routing.mjs";

const repositoryRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..");

async function loadSubject() {
  let subject;
  try {
    subject = await import("./capability-catalog.mjs");
  } catch {
    subject = {};
  }
  assert.equal(typeof subject.loadCapabilityCatalog, "function");
  assert.equal(typeof subject.buildAgentContext, "function");
  assert.equal(typeof subject.renderAgentContextMarkdown, "function");
  assert.equal(typeof subject.generateCatalogMarkdown, "function");
  assert.equal(typeof subject.validateGeneratedCatalog, "function");
  assert.equal(typeof subject.evaluateContextCorpus, "function");
  return subject;
}

async function fixture(name) {
  const root = join(tmpdir(), "zapna-capability-catalog", name);
  await rm(root, { recursive: true, force: true });
  await mkdir(join(root, "docs", "specs"), { recursive: true });
  await mkdir(join(root, "docs", "plans"), { recursive: true });
  await mkdir(join(root, "docs", "generated"), { recursive: true });
  await mkdir(join(root, "packages", "api-client", "src"), { recursive: true });
  await mkdir(join(root, "services", "core", "internal", "tenantdb"), { recursive: true });
  await mkdir(join(root, "specs"), { recursive: true });
  await writeFile(join(root, "docs", "specs", "V2-900-current.md"), "# Current\n");
  await writeFile(join(root, "docs", "plans", "agent-context.md"), "# Plan\n");
  await writeFile(join(root, "specs", "V2-900-legacy.md"), "# Legacy\n");
  await writeFile(
    join(root, "packages", "api-client", "src", "index.ts"),
    "export function createClient() {}\n",
  );
  await writeFile(
    join(root, "packages", "api-client", "src", "client.test.ts"),
    "createClient();\n",
  );
  await writeFile(
    join(root, "services", "core", "internal", "tenantdb", "tenant.go"),
    "package tenantdb\nfunc WithTenant() {}\n",
  );
  await writeFile(
    join(root, "services", "core", "internal", "tenantdb", "tenant_test.go"),
    "package tenantdb\nfunc TestWithTenant() { WithTenant() }\n",
  );
  return root;
}

function apiClientManifest(overrides = {}) {
  return {
    schema_version: "module.manifest.v1",
    id: "packages.api-client",
    path: "packages/api-client",
    kind: "package",
    status: "active",
    owner: "Backend/Web/Mobile",
    summary: "Generated TypeScript API client and supported transport.",
    aliases: ["generated client", "api client", "transport"],
    capabilities: [
      {
        id: "api.generated-client",
        scope: "typescript consumers",
        ownership: "exclusive",
      },
    ],
    does_not_own: ["backend route implementation"],
    public_entry_points: [
      {
        path: "packages/api-client/src/index.ts",
        symbol: "createClient",
      },
    ],
    preferred_example: {
      path: "packages/api-client/src/client.test.ts",
      symbol: "createClient",
    },
    authority: [
      {
        path: "docs/specs/V2-900-current.md",
        kind: "current-spec",
      },
    ],
    focused_checks: ["node --test packages/api-client/src/client.test.ts"],
    ...overrides,
  };
}

function tenantManifest(overrides = {}) {
  return {
    schema_version: "module.manifest.v1",
    id: "core.tenant-db",
    path: "services/core/internal/tenantdb",
    kind: "service-module",
    status: "active",
    owner: "Backend/Data",
    summary: "Tenant-scoped database transaction boundary.",
    aliases: ["tenant transaction", "tenant database", "RLS context"],
    capabilities: [
      {
        id: "data.tenant-transaction",
        scope: "core postgres",
        ownership: "exclusive",
      },
    ],
    does_not_own: ["authentication"],
    public_entry_points: [
      {
        path: "services/core/internal/tenantdb/tenant.go",
        symbol: "WithTenant",
      },
    ],
    preferred_example: {
      path: "services/core/internal/tenantdb/tenant_test.go",
      symbol: "TestWithTenant",
    },
    authority: [
      {
        path: "docs/plans/agent-context.md",
        kind: "accepted-plan",
      },
    ],
    focused_checks: ["go test ./internal/tenantdb -run TestWithTenant"],
    ...overrides,
  };
}

async function writeManifest(root, manifest) {
  const directory = join(root, ...manifest.path.split("/"));
  await mkdir(directory, { recursive: true });
  await writeFile(
    join(directory, "module.manifest.json"),
    `${JSON.stringify(manifest, null, 2)}\n`,
  );
}

test("loads valid manifests and rejects legacy specification authority", async () => {
  const subject = await loadSubject();
  const root = await fixture("authority");
  await writeManifest(root, apiClientManifest());
  await writeManifest(root, tenantManifest());

  const valid = await subject.loadCapabilityCatalog(root);
  assert.equal(valid.errors.length, 0);
  assert.equal(valid.modules.length, 2);
  assert.match(valid.digest, /^[0-9a-f]{64}$/);

  await writeManifest(
    root,
    tenantManifest({
      authority: [{ path: "specs/V2-900-legacy.md", kind: "current-spec" }],
    }),
  );
  const invalid = await subject.loadCapabilityCatalog(root);
  assert.equal(
    invalid.errors.some((error) => error.code === "CATALOG_LEGACY_AUTHORITY"),
    true,
  );
});

test("detects conflicting exclusive capability owners", async () => {
  const subject = await loadSubject();
  const root = await fixture("exclusive-conflict");
  await writeManifest(root, apiClientManifest());
  await writeManifest(
    root,
    tenantManifest({
      capabilities: [
        {
          id: "api.generated-client",
          scope: "another client",
          ownership: "exclusive",
        },
      ],
    }),
  );

  const catalog = await subject.loadCapabilityCatalog(root);
  const conflict = catalog.errors.find((error) => error.code === "CATALOG_EXCLUSIVE_CONFLICT");
  assert.ok(conflict);
  assert.match(conflict.message, /packages\.api-client/);
  assert.match(conflict.message, /packages\/api-client\/src\/index\.ts#createClient/);
  assert.match(conflict.message, /client\.test\.ts#createClient/);
  assert.match(conflict.message, /use or extend/i);
});

test("rejects focused checks that do not resolve through repository tooling", async () => {
  const subject = await loadSubject();
  const root = await fixture("focused-check");
  await writeManifest(
    root,
    apiClientManifest({
      focused_checks: ["pnpm command-that-does-not-exist"],
    }),
  );

  const catalog = await subject.loadCapabilityCatalog(root);
  assert.equal(
    catalog.errors.some((error) => error.code === "CATALOG_CHECK_NOT_FOUND"),
    true,
  );
});

test("ranks task-relevant modules, returns no_match, and excludes legacy specs", async () => {
  const subject = await loadSubject();
  const root = await fixture("context");
  await writeManifest(root, apiClientManifest());
  await writeManifest(root, tenantManifest());

  const matched = await subject.buildAgentContext(root, {
    intent: "Use the generated TypeScript API client for a new screen",
    repoSha: "a".repeat(40),
  });
  assert.equal(matched.candidates[0].module_id, "packages.api-client");
  assert.deepEqual(matched.current_spec_paths, ["docs/specs/V2-900-current.md"]);
  assert.equal(JSON.stringify(matched).includes("specs/V2-900-legacy.md"), false);
  assert.equal(matched.candidates.length <= 3, true);
  assert.equal(matched.decision_required, "use | extend | introduce");

  const unmatched = await subject.buildAgentContext(root, {
    intent: "Build a satellite telemetry decoder",
    repoSha: "a".repeat(40),
  });
  assert.equal(unmatched.candidates.length, 0);
  assert.equal(unmatched.warnings.includes("no_match"), true);
});

test("returns routed agent-context.v2 while preserving v1 programmatic callers", async () => {
  const subject = await loadSubject();
  const root = await fixture("context-v2");
  await writeManifest(root, apiClientManifest());
  const routingPolicy = await loadAgentRoutingPolicy(repositoryRoot);

  const routed = await subject.buildAgentContext(root, {
    intent: "Reuse the generated TypeScript API client",
    mode: "implement",
    repoSha: "f".repeat(40),
  }, {
    routingPolicy,
  });

  assert.equal(routed.schema_version, "agent-context.v2");
  assert.equal(routed.query.mode, "implement");
  assert.equal(routed.task_lane, "protected");
  assert.equal(routed.capsule_requirement, "full");
  assert.equal(routed.implementation_route.model, "gpt-5.6-terra");
  assert.equal(routed.review_route.model, "gpt-5.6-terra");
  assert.equal(routed.support_route.model, "gpt-5.6-luna");
  assert.equal(routed.agent_call_limits.maximum_concurrent_subagents, 2);
  assert.equal(routed.journey_requirement, "none");
  assert.equal(routed.journey_status, "not_applicable");

  const legacy = await subject.buildAgentContext(root, {
    intent: "Reuse the generated TypeScript API client",
    repoSha: "f".repeat(40),
  });
  assert.equal(legacy.schema_version, "agent-context.v1");
  assert.equal("task_lane" in legacy, false);
});

test("routes multi-capability modules with capability-specific context", async () => {
  const subject = await loadSubject();
  const root = await fixture("capability-specific-context");
  await writeFile(
    join(root, "packages", "api-client", "src", "session.ts"),
    "export function sessionContext() {}\n",
  );
  await writeFile(
    join(root, "packages", "api-client", "src", "capability.ts"),
    "export function capabilityContext() {}\n",
  );
  await writeFile(
    join(root, "packages", "api-client", "src", "session.test.ts"),
    "sessionContext();\n",
  );
  await writeFile(
    join(root, "packages", "api-client", "src", "capability.test.ts"),
    "capabilityContext();\n",
  );
  await writeManifest(root, apiClientManifest({
    summary: "OTP transport, Kratos identity sessions, and exact capability context.",
    aliases: ["OTP", "Kratos session", "capability snapshot"],
    capabilities: [
      {
        id: "notification.transactional-otp",
        scope: "OTP authentication proof",
        ownership: "exclusive",
        public_entry_points: [
          {
            path: "packages/api-client/src/index.ts",
            symbol: "createClient",
          },
        ],
        preferred_example: {
          path: "packages/api-client/src/client.test.ts",
          symbol: "createClient",
        },
        focused_checks: ["node --test packages/api-client/src/client.test.ts"],
      },
      {
        id: "auth.identity-session",
        scope: "Kratos session evidence and actor binding",
        ownership: "exclusive",
        public_entry_points: [
          {
            path: "packages/api-client/src/session.ts",
            symbol: "sessionContext",
          },
        ],
        preferred_example: {
          path: "packages/api-client/src/session.test.ts",
          symbol: "sessionContext",
        },
        focused_checks: ["node --test packages/api-client/src/session.test.ts"],
      },
      {
        id: "auth.capability-context",
        scope: "exact leaf capability snapshot resolution",
        ownership: "exclusive",
        public_entry_points: [
          {
            path: "packages/api-client/src/capability.ts",
            symbol: "capabilityContext",
          },
        ],
        preferred_example: {
          path: "packages/api-client/src/capability.test.ts",
          symbol: "capabilityContext",
        },
        focused_checks: ["node --test packages/api-client/src/capability.test.ts"],
      },
    ],
    public_entry_points: [
      {
        path: "packages/api-client/src/index.ts",
        symbol: "createClient",
      },
      {
        path: "packages/api-client/src/session.ts",
        symbol: "sessionContext",
      },
      {
        path: "packages/api-client/src/capability.ts",
        symbol: "capabilityContext",
      },
    ],
  }));
  const routingPolicy = await loadAgentRoutingPolicy(repositoryRoot);

  const context = await subject.buildAgentContext(root, {
    intent: "change Kratos session context and exact leaf capability snapshot resolution",
    mode: "plan",
    path: "packages/api-client/src/session.ts",
    repoSha: "f".repeat(40),
  }, {
    routingPolicy,
  });

  assert.deepEqual(
    context.candidates[0].capability_ids,
    ["auth.identity-session", "auth.capability-context"],
  );
  assert.equal(
    context.candidates[0].capability_ids.includes("notification.transactional-otp"),
    false,
  );
  assert.equal(
    context.required_skills.includes("zapna-india-otp-dlt"),
    false,
  );
  assert.equal(context.journey_requirement, "none");
  assert.deepEqual(
    context.candidates[0].focused_checks,
    [
      "node --test packages/api-client/src/session.test.ts",
      "node --test packages/api-client/src/capability.test.ts",
    ],
  );
  assert.equal(
    context.candidates[0].preferred_example.path,
    "packages/api-client/src/session.test.ts",
  );

  const otpContext = await subject.buildAgentContext(root, {
    intent: "change OTP authentication proof",
    mode: "plan",
    path: "packages/api-client/src/index.ts",
    repoSha: "f".repeat(40),
  }, {
    routingPolicy,
  });

  assert.deepEqual(
    otpContext.candidates[0].capability_ids,
    ["notification.transactional-otp"],
  );
  assert.deepEqual(
    otpContext.candidates[0].focused_checks,
    ["node --test packages/api-client/src/client.test.ts"],
  );

  const pathContext = await subject.buildAgentContext(root, {
    intent: "fix malformed JSON handling",
    mode: "plan",
    path: "packages/api-client/src/session.ts",
    repoSha: "f".repeat(40),
  }, {
    routingPolicy,
  });

  assert.deepEqual(
    pathContext.candidates[0].capability_ids,
    ["auth.identity-session"],
  );
  assert.equal(
    pathContext.required_skills.includes("zapna-india-otp-dlt"),
    false,
  );
  assert.deepEqual(
    pathContext.candidates[0].focused_checks,
    ["node --test packages/api-client/src/session.test.ts"],
  );
});

test("requires a candidate-bound journey for vertical work and exposes its first action", async () => {
  const subject = await loadSubject();
  const root = await fixture("context-journey");
  await writeManifest(root, apiClientManifest());
  const routingPolicy = await loadAgentRoutingPolicy(repositoryRoot);

  const missing = await subject.buildAgentContext(root, {
    intent: "prove the generated client flow end-to-end",
    mode: "implement",
    repoSha: "f".repeat(40),
  }, {
    routingPolicy,
  });
  assert.equal(missing.journey_requirement, "required");
  assert.equal(missing.journey_status, "missing");
  assert.equal(missing.completion_ceiling, "component_complete");
  assert.match(missing.allowed_next_action, /repo:journey:start/);

  const { createIntegrationJourney } = await import(
    "../../execution-capsules/src/integration-journey.mjs"
  );
  const definition = {
    schema_version: "integration-journey-definition.v1",
    id: "test-client-flow",
    summary: "Test-only generated-client integration flow.",
    current_specs: ["docs/specs/V2-900-current.md"],
    boundary_groups: ["api:generated-client", "app:customer-web"],
    capabilities: [
      { id: "api.generated-client", module_id: "packages.api-client" },
    ],
    entry_condition: "A test client and deterministic fixture are available.",
    terminal_condition: "The consumer reads the server-issued result.",
    terminal_identifier_fields: ["product_ref"],
    identifier_bindings: [
      {
        field: "request_id",
        stages: ["request", "response"],
      },
    ],
    stages: [
      {
        id: "request",
        producer: { module_id: "packages.api-client", output: "request" },
        consumer: { module_id: "test.server", input: "request" },
        transport: "generated transport",
        identifier_fields: ["request_id"],
        required_state: "test server ready",
        auth_target_version_retry: "test target and version explicit",
        success_probe: "request accepted",
        stable_failure: "request rejected",
      },
      {
        id: "response",
        producer: { module_id: "test.server", output: "response" },
        consumer: { module_id: "test.consumer", input: "response" },
        transport: "generated response decoder",
        identifier_fields: ["request_id", "product_ref"],
        required_state: "request accepted",
        auth_target_version_retry: "response version explicit",
        success_probe: "consumer reads result",
        stable_failure: "response rejected",
      },
    ],
  };
  const journey = createIntegrationJourney(definition, {
    journey_id: "test-client-flow-run",
    base_sha: "e".repeat(40),
    candidate_sha: "f".repeat(40),
    fixture_ref: "test-fixture-v1",
    fixture_reset_state: "clean-test-state",
  });
  const active = await subject.buildAgentContext(root, {
    intent: "prove the generated client flow end-to-end",
    mode: "implement",
    journey: "test-client-flow-run",
    repoSha: "f".repeat(40),
  }, {
    routingPolicy,
    journey,
    journeyBinding: { current: true, evidence_only: false },
  });
  assert.equal(active.journey_status, "active");
  assert.equal(active.journey_id, "test-client-flow-run");
  assert.equal(active.active_stage, "request");
  assert.deepEqual(active.current_spec_paths, ["docs/specs/V2-900-current.md"]);
});

test("suppresses weak cross-root candidates when a likely tooling path is supplied", async () => {
  const subject = await loadSubject();
  const root = await fixture("context-path-scope");
  await writeManifest(root, apiClientManifest());
  await writeManifest(root, tenantManifest({
    summary: "Tenant-scoped database context and transaction boundary.",
  }));
  const routingPolicy = await loadAgentRoutingPolicy(repositoryRoot);

  const context = await subject.buildAgentContext(root, {
    intent: "simplify repository context tooling",
    path: "tools/repo-layout",
    mode: "implement",
    repoSha: "f".repeat(40),
  }, {
    routingPolicy,
  });

  assert.deepEqual(context.candidates, []);
  assert.equal(context.warnings.includes("no_match"), true);
  assert.equal(context.task_lane, "standard");

  const explicitCrossRoot = await subject.buildAgentContext(root, {
    intent: "reuse the generated client",
    path: "apps/customer-web",
    mode: "implement",
    repoSha: "f".repeat(40),
  }, {
    routingPolicy,
  });
  assert.equal(explicitCrossRoot.candidates[0].module_id, "packages.api-client");
});

test("includes only current-SHA graph signatures and marks stale graph evidence", async () => {
  const subject = await loadSubject();
  const root = await fixture("graph");
  await writeManifest(root, apiClientManifest());
  await writeFile(
    join(root, "graph.json"),
    `${JSON.stringify({
      schema_version: "repo-context-symbols.v1",
      repo_sha: "b".repeat(40),
      modules: {
        "packages.api-client": [
          {
            path: "packages/api-client/src/index.ts",
            symbol: "createClient",
            signature: "createClient(): Client",
            relations: ["apps.customer"],
          },
        ],
      },
    })}\n`,
  );

  const current = await subject.buildAgentContext(root, {
    intent: "generated client",
    repoSha: "b".repeat(40),
    graphPath: "graph.json",
  });
  assert.equal(current.symbol_context.length, 1);
  assert.equal(current.warnings.includes("stale_graph"), false);

  const stale = await subject.buildAgentContext(root, {
    intent: "generated client",
    repoSha: "c".repeat(40),
    graphPath: "graph.json",
  });
  assert.equal(stale.symbol_context.length, 0);
  assert.equal(stale.warnings.includes("stale_graph"), true);

  await writeFile(
    join(root, "graph.json"),
    `${JSON.stringify({
      schema_version: "repo-context-symbols.v1",
      repo_sha: "b".repeat(40),
      modules: {
        "packages.api-client": [{
          path: "packages/api-client/src/missing.ts",
          symbol: "missing",
          signature: "missing(): void",
          relations: [],
        }],
      },
    })}\n`,
  );
  const invalid = await subject.buildAgentContext(root, {
    intent: "generated client",
    repoSha: "b".repeat(40),
    graphPath: "graph.json",
  });
  assert.equal(invalid.symbol_context.length, 0);
  assert.equal(invalid.warnings.includes("stale_graph"), true);
});

test("renders deterministic generated documentation and a bounded context bundle", async () => {
  const subject = await loadSubject();
  const root = await fixture("render");
  await writeManifest(root, apiClientManifest());
  await writeManifest(root, tenantManifest());
  const catalog = await subject.loadCapabilityCatalog(root);
  const generated = subject.generateCatalogMarkdown(catalog);
  assert.match(generated, /packages\.api-client/);
  assert.match(generated, /data\.tenant-transaction/);

  const context = await subject.buildAgentContext(root, {
    intent: "generated API client",
    repoSha: "d".repeat(40),
  });
  const markdown = subject.renderAgentContextMarkdown(context, { budgetTokens: 120 });
  assert.equal(Math.ceil(markdown.length / 4) <= 120, true);
  assert.match(markdown, /Module decision/);
});

test("detects generated catalog drift against current manifests", async () => {
  const subject = await loadSubject();
  const root = await fixture("generated-drift");
  await writeManifest(root, apiClientManifest());
  const catalog = await subject.loadCapabilityCatalog(root);
  await writeFile(join(root, "docs", "generated", "module-catalog.md"), "# stale\n");

  const drift = await subject.validateGeneratedCatalog(
    root,
    catalog,
    "docs/generated/module-catalog.md",
  );
  assert.equal(drift?.code, "CATALOG_GENERATED_DRIFT");

  await writeFile(
    join(root, "docs", "generated", "module-catalog.md"),
    subject.generateCatalogMarkdown(catalog),
  );
  assert.equal(
    await subject.validateGeneratedCatalog(root, catalog, "docs/generated/module-catalog.md"),
    null,
  );
});

test("evaluates known-owner, ambiguous, and no-match corpus cases", async () => {
  const subject = await loadSubject();
  const root = await fixture("evaluation");
  await writeManifest(root, apiClientManifest());
  await writeManifest(root, tenantManifest());
  const corpus = {
    schema_version: "agent-context-eval.v1",
    route_profiles: {
      "protected-normal": {
        task_lane: "protected",
        risk_level: "normal",
        implementation_model: "gpt-5.6-terra",
        implementation_effort: "high",
        review_model: "gpt-5.6-terra",
        review_effort: "high",
      },
    },
    cases: [
      {
        id: "known-client",
        intent: "reuse generated client transport",
        expected: {
          kind: "known-owner",
          module_id: "packages.api-client",
          route_profile: "protected-normal",
        },
      },
      {
        id: "ambiguous",
        intent: "change tenant database and generated client",
        expected: { kind: "ambiguous" },
      },
      {
        id: "new",
        intent: "add satellite telemetry decoder",
        expected: { kind: "no-match" },
      },
    ],
  };
  const routingPolicy = await loadAgentRoutingPolicy(repositoryRoot);

  const result = await subject.evaluateContextCorpus(root, corpus, {
    repoSha: "e".repeat(40),
    routingPolicy,
  });
  assert.equal(result.summary.total, 3);
  assert.equal(result.summary.known_owner_top3, 1);
  assert.equal(result.summary.no_match_correct, 1);
  assert.equal(result.summary.routing_total, 1);
  assert.equal(result.summary.routing_accuracy, 1);
  assert.equal(result.summary.maximum_context_tokens <= 1200, true);
  assert.equal(result.cases.find((item) => item.id === "ambiguous").passed, true);
});
