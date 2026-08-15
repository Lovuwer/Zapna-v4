import assert from "node:assert/strict";
import { mkdir, mkdtemp, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { test } from "node:test";
import { AndroidGoldenDriver } from "./android.mjs";
import { safeProblemMessage } from "./http.mjs";
import { HumanInputRequired } from "./prompt.mjs";
import { SecretStore } from "./secret-store.mjs";
import {
  buildReviewBatch,
  readCatalogPreview,
  recentSessionRefreshRequired,
  subtractFixedQuantity,
} from "./operations.mjs";
import { assertSafeRecord, safeError } from "./redaction.mjs";
import { goldenHelp, loadConfig, parseCommonArgs } from "./config.mjs";
import { disposableResourceNames } from "./local-postgres.mjs";
import { bootstrapGolden, checkGolden, runGolden } from "./runner.mjs";
import {
  ensurePrivateRoot,
  loadRun,
  markStagePassed,
  migrateRun,
  newRun,
  runtimeIdentity,
  saveRun,
} from "./state.mjs";
import { GOLDEN_STAGES } from "./stages.mjs";
import { RetainedWorker } from "./worker.mjs";
import { buildFastSteps } from "./verify-fast.mjs";

const runtime = {
  image_digest: `sha256:${"1".repeat(64)}`,
  migration_head: "202608130034_phase1_golden.sql",
  configuration_digest: `sha256:${"2".repeat(64)}`,
};

test("runtime identity ignores documentation and source commits", () => {
  const first = runtimeIdentity(runtime);
  const second = runtimeIdentity({ ...runtime, documentation_sha: "changed", source_sha: "changed" });
  assert.deepEqual(second, first);
});

test("legacy runner state migrates to the current fixed 16-stage schema", () => {
  const legacy = newRun({
    runtime,
  }, {
    runId: "phase1-legacy-state",
    mode: "demo",
    target: "single-vm",
    catalogMode: "sampled",
    deviceMode: "android",
    device: "zapna_pixel",
  });
  legacy.schema_version = "phase1-golden-run.v0";
  for (const stage of legacy.stages) delete stage.android_required;
  const migrated = migrateRun(legacy);
  assert.equal(migrated.schema_version, "phase1-golden-run.v1");
  assert.equal(migrated.stages.length, 16);
  assert.equal(
    migrated.stages.filter((stage) => stage.android_required).length,
    GOLDEN_STAGES.filter((stage) => stage.androidRequired).length,
  );
});

test("safe state permits opaque OTP references but rejects OTP values", () => {
  assert.doesNotThrow(() => assertSafeRecord({
    otp_challenge_id: "challenge_c5c98477",
    phone_binding_ref: "sha256:opaque",
  }));
  assert.throws(() => assertSafeRecord({ otp_code: "not-persisted" }), /not safe persistent state/);
  assert.throws(() => assertSafeRecord({ detail: "The code was 123456" }), /secret or PII-shaped/);
  assert.deepEqual(safeError(new Error("ENOENT C:\\private\\owner-phone-e164")), {
    name: "GoldenStageError",
    code: "phase1.golden.failed",
    message: "The golden stage failed; inspect the private diagnostic.",
  });
});

test("safe state persists an allowlisted stage failure code without permitting OTP fields", () => {
  assert.doesNotThrow(() => assertSafeRecord({
    stages: [{
      error: {
        name: "GoldenStageError",
        code: "request.validation_failed",
        message: "The golden stage failed; inspect the private diagnostic.",
      },
    }],
  }));
  assert.throws(
    () => assertSafeRecord({ stages: [{ error: { otp_code: "not-persistable" } }] }),
    /not safe persistent state/,
  );
});

test("golden problem diagnostics retain only allowlisted field and reason metadata", () => {
  assert.equal(safeProblemMessage({
    code: "request.validation_failed",
    meta: { field: "expected_run_version", reason_code: "zero_version" },
  }), "request.validation_failed: expected_run_version zero_version");
  assert.equal(safeProblemMessage({
    code: "request.validation_failed",
    meta: { field: "raw_workbook_value", reason_code: "actual-value-929020" },
  }), "request.validation_failed");
  assert.equal(safeProblemMessage({
    code: "request.validation_failed",
    meta: { field: "phone_e164", reason_code: "+919876543210" },
  }), "request.validation_failed");
});

test("run resumes at the first incomplete stage without rerunning passed work", async () => {
  const fixture = await fixtureConfig("api-only");
  const calls = [];
  const operations = () => Object.fromEntries(GOLDEN_STAGES.map((stage) => [
    stage.id,
    async () => {
      calls.push(stage.id);
      return { identifiers: { [`${stage.id.replaceAll("-", "_")}_ref`]: `opaque_${calls.length}` } };
    },
  ]));

  const first = await runGolden(fixture.repoRoot, {
    config: fixture.configPath,
    until: "owner-bootstrap",
    resume: true,
  }, { config: fixture.config, operations });
  assert.equal(first.exitCode, 1);
  assert.deepEqual(calls, ["candidate-runtime", "owner-bootstrap"]);

  calls.length = 0;
  const resumed = await runGolden(fixture.repoRoot, {
    config: fixture.configPath,
    runId: first.run.run_id,
    until: "store-outlet-configuration",
    resume: true,
  }, { config: fixture.config, operations });
  assert.equal(resumed.run.stages[0].attempts, 1);
  assert.deepEqual(calls, ["store-outlet-configuration"]);
});

test("bootstrap imports only an ordered non-Android prefix", async () => {
  const fixture = await fixtureConfig("android");
  fixture.config.bootstrap = {
    run_id: "phase1-bootstrap-invalid-order",
    completed_stages: ["candidate-runtime", "store-outlet-configuration"],
    identifiers: {},
  };
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  await assert.rejects(
    bootstrapGolden(fixture.repoRoot, { config: fixture.configPath }),
    /ordered prefix/,
  );

  fixture.config.bootstrap = {
    run_id: "phase1-bootstrap-android-proof",
    completed_stages: GOLDEN_STAGES.slice(0, 9).map(({ id }) => id),
    identifiers: {},
  };
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  await assert.rejects(
    bootstrapGolden(fixture.repoRoot, { config: fixture.configPath }),
    /cannot import Android acceptance/,
  );
});

test("bootstrap requires the identifiers and private session files needed to resume", async () => {
  const fixture = await fixtureConfig("api-only");
  fixture.config.bootstrap = {
    run_id: "phase1-bootstrap-missing-owner-state",
    completed_stages: ["candidate-runtime", "owner-bootstrap"],
    identifiers: {
      owner_actor_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
      tenant_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
      store_id: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
      outlet_id: "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
    },
  };
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  await assert.rejects(
    bootstrapGolden(fixture.repoRoot, { config: fixture.configPath }),
    /cookie and device-proof/,
  );
});

test("production human input pauses with exit code 2 and persists no OTP", async () => {
  const fixture = await fixtureConfig("android", "production");
  const execution = await runGolden(fixture.repoRoot, {
    config: fixture.configPath,
    until: "candidate-runtime",
  }, {
    config: fixture.config,
    operations: () => ({
      "candidate-runtime": async () => {
        throw new HumanInputRequired();
      },
    }),
  });
  assert.equal(execution.exitCode, 2);
  assert.equal(execution.run.status, "human_input_required");
  const bytes = await readFile(path.join(fixture.privateRoot, "runs", `${execution.run.run_id}.json`), "utf8");
  assert.equal(/\b\d{6}\b/.test(bytes), false);
});

test("final check requires all stages and Android evidence", async () => {
  const fixture = await fixtureConfig("api-only");
  await ensurePrivateRoot(fixture.privateRoot);
  const run = newRun(fixture.config, {
    runId: "phase1-complete-api-only",
    mode: "demo",
    target: "single-vm",
    catalogMode: "sampled",
    deviceMode: "api-only",
    device: "zapna_pixel",
  });
  for (const stage of GOLDEN_STAGES) markStagePassed(run, stage.id);
  await saveRun(fixture.privateRoot, run);
  await assert.rejects(
    checkGolden(fixture.repoRoot, { config: fixture.configPath, runId: run.run_id }),
    /Android-backed run/,
  );
});

test("final check requires named Android outcomes for every Android stage", async () => {
  const fixture = await fixtureConfig("android");
  await ensurePrivateRoot(fixture.privateRoot);
  const run = newRun(fixture.config, {
    runId: "phase1-complete-missing-android-proof",
    mode: "demo",
    target: "single-vm",
    catalogMode: "sampled",
    deviceMode: "android",
    device: "zapna_pixel",
  });
  for (const stage of GOLDEN_STAGES) markStagePassed(run, stage.id);
  await saveRun(fixture.privateRoot, run);
  await assert.rejects(
    checkGolden(fixture.repoRoot, { config: fixture.configPath, runId: run.run_id }),
    /Android evidence/,
  );
});

test("demo and production configuration keep OTP authority separate", async () => {
  const demo = await fixtureConfig("api-only");
  delete demo.config.authority;
  demo.config.secret_files = { demo_otp_code: path.join(demo.privateRoot, "demo-code") };
  await writeFile(demo.configPath, JSON.stringify(demo.config), "utf8");
  const loadedDemo = await loadConfig(demo.configPath, {});
  assert.deepEqual(loadedDemo.authority, {
    operator_step_up_mode: "recent_session",
    catalog_approval_mode: "owner",
  });

  const production = await fixtureConfig("api-only", "production");
  production.config.secret_files = { demo_otp_code: path.join(production.privateRoot, "forbidden") };
  await writeFile(production.configPath, JSON.stringify(production.config), "utf8");
  await assert.rejects(loadConfig(production.configPath, {}), /demo OTP configuration is forbidden/);
});

test("single-VM tunnel TLS requires a CA-bound loopback connector", async () => {
  const fixture = await fixtureConfig("api-only");
  fixture.config.tls = {
    ca_file: path.join(fixture.privateRoot, "internal-ca.pem"),
    server_name: "images.example.test",
    connect_host: "127.0.0.1",
    connect_port: 18443,
  };
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  const loaded = await loadConfig(fixture.configPath, {});
  assert.deepEqual(loaded.tls, fixture.config.tls);

  fixture.config.tls.connect_host = "203.0.113.10";
  await writeFile(fixture.configPath, JSON.stringify(fixture.config), "utf8");
  await assert.rejects(loadConfig(fixture.configPath, {}), /must be loopback/);
});

test("disposable Postgres resources are uniquely runner-owned", () => {
  const first = disposableResourceNames("aaaaaaaaaaaa");
  const second = disposableResourceNames("bbbbbbbbbbbb");
  assert.deepEqual(first, {
    container: "zapna-phase1-integration-aaaaaaaaaaaa",
    volume: "zapna-phase1-integration-aaaaaaaaaaaa-data",
  });
  assert.notDeepEqual(first, second);
  assert.throws(() => disposableResourceNames("../unsafe"), /invalid disposable Postgres suffix/);
});

test("fast API verification uses drift and typecheck without the exhaustive legacy lint", () => {
  const steps = buildFastSteps([
    "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
    "packages/api-client-ts/src/generated/core.ts",
  ]);
  assert.equal(steps.filter((step) => step.id === "api-drift").length, 1);
  assert.equal(steps.filter((step) => step.id === "typecheck-api-client").length, 1);
  assert.equal(steps.some((step) => step.id === "test--zapna-api-contracts"), false);
  assert.equal(steps.some((step) => step.args?.includes("lint")), false);
  assert.equal(steps.some((step) => step.args?.includes("repo:test:unit")), false);
  assert.deepEqual(
    buildFastSteps([], { base: "base-sha", head: "head-sha" })[0].args,
    ["diff", "--check", "base-sha...head-sha"],
  );
});

test("fast Core verification keeps external database suites out of the unit path", () => {
  const steps = buildFastSteps([
    "services/core/internal/catalogimport/review_batch.go",
    "services/core/internal/mapping/handlers.go",
    "services/core/internal/uploads/handlers.go",
  ]);
  const units = steps.find((step) => step.id === "core-modules");
  const compile = steps.find((step) => step.id === "core-compile");
  assert.deepEqual(units.args, ["test", "./internal/catalogimport"]);
  assert.deepEqual(compile.args, [
    "test",
    "./internal/mapping",
    "./internal/uploads",
    "-run",
    "^$",
  ]);
});

test("root pnpm command separator is accepted by golden CLI parsing", () => {
  assert.deepEqual(
    parseCommonArgs(["--", "--mode", "demo", "--resume", "--device", "zapna_pixel"]),
    {
      resume: true,
      fresh: false,
      mode: "demo",
      device: "zapna_pixel",
    },
  );
});

test("golden CLI help documents the executable contract without loading private config", () => {
  const help = goldenHelp("run");
  for (const flag of [
    "--mode demo|production",
    "--resume",
    "--fresh --confirm-fresh <name>",
    "--catalog-mode sampled|full",
    "--device-mode android|api-only",
    "--target single-vm",
    "--config <absolute-private-json>",
    "--until <stage>",
  ]) {
    assert.equal(help.includes(flag), true, `missing help flag ${flag}`);
  }
});

test("catalog sampled and full modes select stable safe rows", () => {
  const rows = [
    previewRow("b", 9, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "sha256:b", "5.000"),
    previewRow("a", 3, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "sha256:c", "2.000"),
    previewRow("a", 1, "cccccccc-cccc-4ccc-8ccc-cccccccccccc", "sha256:a", "1.000"),
    previewRow("c", 1, "ffffffff-ffff-4fff-8fff-ffffffffffff", "sha256:f", "6.000"),
    previewRow("a", 2, "dddddddd-dddd-4ddd-8ddd-dddddddddddd", "sha256:d", "1.500"),
    {
      ...previewRow("a", 4, "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", "sha256:e", "4.000"),
      issues: [{ code: "unsafe" }],
    },
  ];
  const sampled = buildReviewBatch({ config: { catalog_mode: "sampled", inputs: {} } }, rows);
  assert.deepEqual(
    sampled.accepted.map((row) => row.staged_row_id),
    [
      "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
      "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
      "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
    ],
  );
  const full = buildReviewBatch({ config: { catalog_mode: "full", inputs: {} } }, rows);
  assert.deepEqual(full.accepted.map((row) => row.staged_row_id), [
    ...sampled.accepted.map((row) => row.staged_row_id),
    "ffffffff-ffff-4fff-8fff-ffffffffffff",
  ]);
  assert.equal(
    full.accepted.every((row) =>
      ["category", "product", "listing", "stock"].every(
        (kind) => row.identity_selection[kind].disposition === "create_new",
      )),
    true,
  );
});

test("catalog review treats an omitted duplicate-candidate list as no duplicates", () => {
  const row = previewRow(
    "a",
    2,
    "00000000-0000-4000-8000-000000000001",
    "sha256:1",
    "1.000",
  );
  delete row.duplicate_candidates;
  const sampled = buildReviewBatch({
    config: {
      catalog_mode: "sampled",
      inputs: { catalog_identity_matches: {} },
    },
  }, [
    row,
    previewRow("a", 3, "00000000-0000-4000-8000-000000000002", "sha256:2", "2.000"),
    previewRow("a", 4, "00000000-0000-4000-8000-000000000003", "sha256:3", "3.000"),
  ]);
  assert.equal(sampled.accepted.length, 3);
});

test("catalog approval refreshes only for stale recent-session authority", () => {
  for (const code of [
    "auth.step_up_required",
    "auth.session_expired",
    "auth.session_missing",
    "auth.device_binding_failed",
  ]) {
    assert.equal(recentSessionRefreshRequired({ code }), true, code);
  }
  for (const code of [
    "auth.rate_limited",
    "catalog_import.approval_required",
    "auth.step_up_target_not_owned",
  ]) {
    assert.equal(recentSessionRefreshRequired({ code }), false, code);
  }
});

test("private session refresh atomically updates a bootstrap source file", async () => {
  const root = await mkdtemp(path.join(tmpdir(), "zapna-golden-secret-"));
  const privateRoot = path.join(root, "private");
  const source = path.join(root, "owner-cookie");
  const secrets = new SecretStore(privateRoot);
  await secrets.init();
  await secrets.writePath(source, "first-session");
  await secrets.writePath(source, "refreshed-session");
  assert.equal((await readFile(source, "utf8")).trim(), "refreshed-session");
});

test("catalog review supplies deterministic operator provenance when the preview omits it", () => {
  const rows = [
    previewRow("a", 1, "00000000-0000-4000-8000-000000000001", "sha256:1", "1.000"),
    previewRow("a", 2, "00000000-0000-4000-8000-000000000002", "sha256:2", "2.000"),
    previewRow("a", 3, "00000000-0000-4000-8000-000000000003", "sha256:3", "3.000"),
  ];
  for (const row of rows) delete row.observation;
  const context = {
    config: { catalog_mode: "sampled", inputs: {} },
    run: {
      run_id: "phase1-golden-demo",
      started_at: "2026-08-15T10:30:48.555Z",
      identifiers: { workbook_sha256: `sha256:${"f".repeat(64)}` },
    },
  };
  const first = buildReviewBatch(context, rows);
  const second = buildReviewBatch(context, rows);
  assert.deepEqual(second, first);
  assert.deepEqual(first.accepted[0].observation, {
    kind: "operator_attested",
    source_reference: "attestation:phase1-golden",
    original_value: "2026-08-15T10:30:48.555Z",
    timezone: "UTC",
    precision: "instant",
    evidence_hash: first.accepted[0].observation.evidence_hash,
  });
  assert.match(first.accepted[0].observation.evidence_hash, /^sha256:[a-f0-9]{64}$/);
});

test("catalog review uses one authoritative version and hash across preview pages", async () => {
  const pages = [
    {
      run_version: 7,
      preview_hash: `sha256:${"a".repeat(64)}`,
      approved_decision_set_hash: `sha256:${"b".repeat(64)}`,
      rows: [{ id: "one" }],
      page: { next_cursor: "next" },
    },
    {
      run_version: 7,
      preview_hash: `sha256:${"a".repeat(64)}`,
      approved_decision_set_hash: `sha256:${"b".repeat(64)}`,
      rows: [{ id: "two" }],
      page: {},
    },
  ];
  const paths = [];
  const preview = await readCatalogPreview({
    async request(_method, pathname) {
      paths.push(pathname);
      return { data: pages.shift() };
    },
  }, "run-id", {});
  assert.deepEqual(preview, {
    rows: [{ id: "one" }, { id: "two" }],
    runVersion: 7,
    previewHash: `sha256:${"a".repeat(64)}`,
    approvedDecisionSetHash: `sha256:${"b".repeat(64)}`,
  });
  assert.match(paths[1], /cursor=next/);
});

test("catalog review rejects preview authority drift during pagination", async () => {
  const pages = [
    {
      run_version: 7,
      preview_hash: `sha256:${"a".repeat(64)}`,
      rows: [{ id: "one" }],
      page: { next_cursor: "next" },
    },
    {
      run_version: 8,
      preview_hash: `sha256:${"c".repeat(64)}`,
      rows: [{ id: "two" }],
      page: {},
    },
  ];
  await assert.rejects(
    () => readCatalogPreview({
      async request() {
        return { data: pages.shift() };
      },
    }, "run-id", {}),
    /authority changed/,
  );
});

test("catalog review reuses only explicit exact identities and rejects ambiguity", () => {
  const first = previewRow("a", 1, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "sha256:a", "1.000");
  const second = previewRow("a", 2, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "sha256:b", "2.000");
  const third = previewRow("a", 3, "cccccccc-cccc-4ccc-8ccc-cccccccccccc", "sha256:c", "3.000");
  const fourth = previewRow("a", 4, "dddddddd-dddd-4ddd-8ddd-dddddddddddd", "sha256:d", "4.000");
  const match = {
    binding_row_id: first.coordinate.staged_row_id,
    category: {
      disposition: "existing",
      selected_id: "11111111-1111-4111-8111-111111111111",
      expected_version: 0,
      rename_intent: "preserve",
      approved_name: "",
    },
    product: {
      disposition: "existing",
      selected_id: "22222222-2222-4222-8222-222222222222",
      expected_version: 0,
      rename_intent: "preserve",
      approved_name: "",
    },
    listing: {
      disposition: "existing",
      selected_id: "33333333-3333-4333-8333-333333333333",
      expected_version: 7,
      rename_intent: "not_applicable",
      approved_name: "",
    },
    stock: {
      disposition: "existing",
      selected_id: "44444444-4444-4444-8444-444444444444",
      expected_version: 9,
      rename_intent: "not_applicable",
      approved_name: "",
    },
  };
  const batch = buildReviewBatch({
    config: {
      catalog_mode: "sampled",
      inputs: {
        catalog_identity_matches: {
          [first.coordinate.staged_row_id]: match,
          [second.coordinate.staged_row_id]: { ambiguous: true },
        },
      },
    },
  }, [fourth, second, third, first]);
  assert.deepEqual(
    batch.accepted.map(({ staged_row_id }) => staged_row_id),
    [first.coordinate.staged_row_id, third.coordinate.staged_row_id, fourth.coordinate.staged_row_id],
  );
  assert.deepEqual(batch.accepted[0].identity_selection, match);
  assert.equal(batch.accepted[1].identity_selection.category.disposition, "create_new");

  assert.throws(
    () => buildReviewBatch({
      config: {
        catalog_mode: "sampled",
        inputs: { catalog_identity_matches: { [first.coordinate.staged_row_id]: { ambiguous: true } } },
      },
    }, [first, second, third]),
    /at least three/,
  );
});

test("catalog review modes handle the 6,144-row pilot workbook deterministically", () => {
  const rows = Array.from({ length: 6_144 }, (_, index) => {
    const ordinal = index + 1;
    const id = `${ordinal.toString(16).padStart(8, "0")}-aaaa-4aaa-8aaa-${ordinal.toString(16).padStart(12, "0")}`;
    return previewRow(
      `sheet-${String((index % 8) + 1).padStart(2, "0")}`,
      ordinal,
      id,
      `sha256:${ordinal.toString(16).padStart(64, "0")}`,
      `${(index % 25) + 1}.000`,
    );
  }).reverse();

  const sampled = buildReviewBatch({ config: { catalog_mode: "sampled", inputs: {} } }, rows);
  const full = buildReviewBatch({ config: { catalog_mode: "full", inputs: {} } }, rows);
  assert.equal(sampled.accepted.length, 3);
  assert.equal(full.accepted.length, 6_144);
  assert.deepEqual(sampled.accepted, full.accepted.slice(0, 3));
  assert.equal(new Set(full.accepted.map((row) => row.staged_row_id)).size, 6_144);
});

test("the generated service contract contains every golden-runner API edge", async () => {
  const contract = JSON.parse(await readFile(new URL(
    "../../../packages/api-contracts/openapi/core-service.v1.openapi.json",
    import.meta.url,
  ), "utf8"));
  const requiredOperations = [
    ["get", "/health"],
    ["post", "/v1/owner/signup/start"],
    ["post", "/v1/owner/signup/complete"],
    ["post", "/v1/auth/otp/send"],
    ["post", "/v1/auth/otp/verify"],
    ["post", "/v1/auth/session/context"],
    ["get", "/v1/operator/workspace"],
    ["get", "/v1/operator/store-settings"],
    ["put", "/v1/operator/store-settings"],
    ["get", "/v1/operator/serviceability/policy"],
    ["put", "/v1/operator/serviceability/policy"],
    ["get", "/v1/operator/commercial-configuration"],
    ["post", "/v1/operator/commercial-configuration/activations"],
    ["get", "/v1/operator/fulfilment-window-templates"],
    ["post", "/v1/operator/fulfilment-window-templates"],
    ["post", "/v1/uploads/stock-sheets"],
    ["post", "/v1/uploads/product-images"],
    ["get", "/v1/uploads/{upload_id}"],
    ["post", "/v1/uploads/{upload_id}/finalize"],
    ["post", "/v1/imports/parse-runs"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}"],
    ["post", "/v1/mapping/runs"],
    ["get", "/v1/mapping/runs/{mapping_run_id}"],
    ["post", "/v1/mapping/runs/{mapping_run_id}/profiles"],
    ["post", "/v1/catalog-import/runs"],
    ["get", "/v1/catalog-import/runs/{import_run_id}"],
    ["post", "/v1/catalog-import/runs/{import_run_id}/validate"],
    ["get", "/v1/catalog-import/runs/{import_run_id}/preview"],
    ["post", "/v1/catalog-import/runs/{import_run_id}/review-batches"],
    ["post", "/v1/catalog-import/runs/{import_run_id}/approve"],
    ["post", "/v1/catalog-import/runs/{import_run_id}/apply"],
    ["get", "/v1/operator/imports/{import_run_id}/published-confirmation"],
    ["get", "/v1/operator/catalog/listings"],
    ["post", "/v1/operator/catalog/listings/{listing_id}/primary-image"],
    ["post", "/v1/operator/catalog/listings/{listing_id}/visibility"],
    ["get", "/v1/catalog/listings"],
    ["get", "/v1/customer/addresses/selected"],
    ["post", "/v1/customer/addresses/confirm"],
    ["get", "/v1/customer/cart"],
    ["put", "/v1/customer/cart"],
    ["get", "/v1/customer/fulfilment-windows"],
    ["post", "/v1/customer/checkout/preview"],
    ["get", "/v1/customer/orders"],
    ["post", "/v1/customer/orders"],
    ["get", "/v1/operator/orders"],
    ["get", "/v1/picker/tasks"],
    ["post", "/v1/picker/orders/{order_id}/actions"],
    ["get", "/v1/rider/delivery-tasks"],
    ["post", "/v1/rider/orders/{order_id}/actions"],
  ];
  for (const [method, pathname] of requiredOperations) {
    assert.ok(contract.paths?.[pathname]?.[method], `${method.toUpperCase()} ${pathname}`);
  }
});

test("final stock readback uses exact fixed-scale quantity arithmetic", () => {
  assert.equal(subtractFixedQuantity("14.000", "1.000"), "13.000");
  assert.equal(subtractFixedQuantity("1.125", "0.125"), "1.000");
  assert.throws(() => subtractFixedQuantity("0.500", "1.000"), /exceeds/);
  assert.throws(() => subtractFixedQuantity("1", "1.000"), /fixed-scale/);
});

test("retained worker starts only from STOPPED and has no teardown path", async () => {
  const calls = [];
  const worker = new RetainedWorker("C:\\repo");
  worker.invoke = async (args) => {
    calls.push(args);
    if (args[0] === "status") return { stdout: "STOPPED\n" };
    if (args[0] === "start") return { stdout: "RUNNING\n" };
    throw new Error("unexpected");
  };
  assert.deepEqual(await worker.ensureRunning(), {
    status: "RUNNING",
    started: true,
    reason: "unexpectedly_stopped",
  });
  assert.deepEqual(calls.map((args) => args[0]), ["status", "start"]);
  assert.equal(typeof worker.stop, "undefined");
  assert.equal(typeof worker.delete, "undefined");

  const unsafe = new RetainedWorker("C:\\repo");
  unsafe.invoke = async () => ({ stdout: "PROVISIONING\n" });
  await assert.rejects(unsafe.ensureRunning(), /cannot be started/);
});

test("Core rebind preserves every stateful dependency", async () => {
  const worker = new RetainedWorker("C:\\repo");
  const commands = [];
  worker.run = async (command) => {
    commands.push(command);
    return { stdout: "" };
  };
  await worker.rebindCore({
    compose_project: "zapna-phase1-retained",
    snapshot_root: "/var/tmp/zapna-snapshot",
    compose_file: "/var/tmp/zapna-snapshot/compose.yaml",
    compose_overrides: ["/var/tmp/zapna-snapshot/compose.demo.yaml"],
    env_files: ["/var/tmp/zapna-private/demo.env"],
  });
  assert.equal(commands.length, 1);
  assert.match(commands[0], /up --no-deps -d --wait core/);
  assert.match(commands[0], /up --no-deps -d --wait variant-cache/);
  assert.doesNotMatch(commands[0], /\b(?:postgres|kratos|openbao|seaweed|storage-ingress)\b/);
});

test("runtime probe binds image, migration head, and deployed configuration digest", async () => {
  const worker = new RetainedWorker("C:\\repo");
  const commands = [];
  worker.run = async (command) => {
    commands.push(command);
    return { stdout: "healthy\n" };
  };
  const result = await worker.probeRuntime({
    compose_project: "zapna-phase1-retained",
    core_container: "zapna-phase1-retained-core-1",
    core_image_ref: "zapna/core@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    expected_repo_digest: "zapna/core@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    runtime_identity_file: "/var/tmp/zapna-private/runtime-identity.env",
  }, {
    image_digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    migration_head: "202608130034_phase1_golden.sql",
    configuration_digest: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
  });
  assert.deepEqual(result, {
    health: "healthy",
    worker: "RUNNING",
    runtime_identity_verified: true,
  });
  assert.match(commands[0], /runtime-identity\.env/);
  assert.match(commands[0], /migration_head=202608130034_phase1_golden\.sql/);
  assert.match(commands[0], /configuration_digest=sha256:b{64}/);
  assert.match(commands[0], /image_digest=sha256:a{64}/);
});

test("fresh mode requires a config-declared isolated project", async () => {
  const fixture = await fixtureConfig("api-only");
  fixture.config.deployment = {
    compose_project: "zapna-phase1-fresh",
    fresh_isolated: false,
  };
  await assert.rejects(
    runGolden(fixture.repoRoot, {
      config: fixture.configPath,
      fresh: true,
      confirmFresh: "zapna-phase1-fresh",
    }, { config: fixture.config, operations: () => ({}) }),
    /isolated Compose project/,
  );
});

test("Android driver uses durable selectors and always closes its session", async () => {
  const commands = [];
  const driver = new AndroidGoldenDriver({
    device: "zapna_pixel",
    mode: "demo",
    secretStore: { read: async () => "000000" },
  });
  driver.command = async (args) => {
    commands.push(args);
    return { exitCode: 0, stdout: "", stderr: "" };
  };
  const result = await driver.execute({
    actor: "customer",
    package: "com.zapna.customer",
    expected_outcome: "customer cart confirmed",
    steps: [
      { action: "set_location", latitude: 9.594, longitude: 76.5238 },
      { action: "grant_permission", permission: "location" },
      { action: "press", selector: "id='golden-open-cart'" },
      { action: "scroll", direction: "bottom" },
      { action: "press_if_present", selector: "label='Not Now'", timeout_ms: 1_000 },
      { action: "wait", selector: "id='golden-proceed-to-checkout'" },
    ],
  });
  assert.deepEqual(result, {
    actor: "customer",
    package: "com.zapna.customer",
    outcome: "customer cart confirmed",
  });
  assert.deepEqual(
    commands.map((args) => args[0]),
    ["open", "snapshot", "settings", "settings", "press", "scroll", "wait", "press", "wait", "close"],
  );
  assert.deepEqual(commands[2].slice(0, 5), ["settings", "location", "set", "9.594", "76.5238"]);
  assert.deepEqual(commands[3].slice(0, 4), ["settings", "permission", "grant", "location"]);
  assert.equal(commands.at(-1).includes("--session"), true);
});

function previewRow(sheet, row, id, hash, stock) {
  return {
    coordinate: {
      source_sheet_name: sheet,
      source_row_number: row,
      staged_row_id: id,
      row_sha256: hash,
    },
    decision_version: 1,
    issues: [],
    duplicate_candidates: [],
    candidate: { fields: { stock_quantity: stock, approved_name: `Product ${row}` } },
    observation: {
      kind: "operator_attested",
      source_reference: `golden:${row}`,
      original_value: stock,
      timezone: "Asia/Kolkata",
      precision: "exact",
      evidence_hash: `sha256:${String(row).padStart(64, "0")}`,
    },
  };
}

async function fixtureConfig(deviceMode, mode = "demo") {
  const root = await mkdtemp(path.join(tmpdir(), "zapna-golden-"));
  const repoRoot = path.join(root, "repo");
  const privateRoot = path.join(root, "private");
  const configPath = path.join(root, "config.json");
  const config = {
    mode,
    demo: mode === "demo",
    target: "single-vm",
    catalog_mode: "sampled",
    device_mode: deviceMode,
    device: "zapna_pixel",
    private_root: privateRoot,
    api_origin: "https://example.test",
    runtime,
    deployment: {},
    ...(mode === "demo"
      ? { secret_files: { demo_otp_code: path.join(privateRoot, "demo-otp-code") } }
      : {}),
  };
  await mkdir(repoRoot, { recursive: true });
  await ensurePrivateRoot(privateRoot);
  await writeFile(configPath, JSON.stringify(config), "utf8");
  return { root, repoRoot, privateRoot, configPath, config };
}
