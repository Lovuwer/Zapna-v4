import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdir, mkdtemp, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { test } from "node:test";

const execFileAsync = promisify(execFile);
const observabilityGate = await import("./observability-gate.ts");

const V2_029_UPLOAD_METRICS = new Map([
  ["upload_requests_total", ["kind", "result", "problem_code", "env"]],
  ["upload_finalize_rejections_total", ["kind", "problem_code", "env"]],
  ["upload_scan_transitions_total", ["kind", "state", "result", "env"]],
  ["upload_processing_failures_total", ["kind", "state", "problem_code", "env"]],
  ["upload_ready_checks_total", ["kind", "result", "problem_code", "env"]],
  ["upload_emergency_pause_active", ["env"]],
  ["upload_storage_operations_total", ["kind", "result", "problem_code", "env"]],
  ["upload_scan_queue_oldest_age_seconds", ["kind", "env"]],
  ["upload_scanner_up", ["env"]],
  ["upload_scanner_signature_age_seconds", ["env"]],
  ["upload_scanner_signatures_fresh", ["env"]],
  ["upload_worker_lease_reclaims_total", ["kind", "result", "env"]],
]);
const V2_029_UPLOAD_GAUGES = new Set([
  "upload_emergency_pause_active",
  "upload_scan_queue_oldest_age_seconds",
  "upload_scanner_up",
  "upload_scanner_signature_age_seconds",
  "upload_scanner_signatures_fresh",
]);
const V2_033_PARSER_METRICS = new Map([
  ["import_parser_runs_total", ["import_kind", "format", "state", "code", "result"]],
  ["import_parser_duration_seconds_bucket", ["import_kind", "format", "result"]],
  ["import_parser_rows_total", ["import_kind", "result"]],
  ["import_parser_security_events_total", ["code", "result"]],
  ["import_parser_idempotency_total", ["code", "result"]],
  ["import_parser_emergency_cancellations_total", ["code", "result"]],
  ["import_parser_sample_scrubs_total", ["code", "result"]],
  ["import_parser_handoff_denials_total", ["code", "result"]],
]);

test("V2-032 observability gate accepts bounded source-truth guardrail metrics", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-032-pass");
  await writeFileAt(root, "scripts/repo/fixtures/v2-032/source-truth-observability.prom", validV2032MetricsFixture());

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-032");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  assert.equal(checks.some((check) => check.code === "OBS-V2-032-METRIC" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-032-BOUNDED-LABELS" && check.status === "pass"), true);
});

test("V2-032 observability gate rejects missing metrics and unsafe labels", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-032-fail");
  await writeFileAt(root, "scripts/repo/fixtures/v2-032/source-truth-observability.prom", [
    'source_truth_guardrail_check_total{guardrail_code="guardrail.source_file_not_checkout_authority",result="blocked",source_spec="V2-029",env="test",store_id="11111111-1111-4111-8111-111111111111"} 1',
    'source_truth_guardrail_block_total{guardrail_code="guardrail.source_file_not_checkout_authority",result="blocked",source_spec="V2-029",env="test"} 1',
  ].join("\n"));

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-032");

  assert.equal(checks.some((check) => check.code === "OBS-V2-032-METRIC" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-032-BOUNDED-LABELS" && check.status === "fail"), true);
});

test("V2-024 observability gate requires bounded catalog metrics and rejects unsafe labels", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-024-catalog-"));
  const fixturePath = "scripts/repo/fixtures/v2-024/catalog-observability.prom";
  await writeFileAt(root, fixturePath, [
    'catalog_checkout_snapshot_rejections_total{reason_code="stock_unavailable"} 1',
    'catalog_import_apply_failures_total{reason_code="publish_not_approved"} 1',
    'catalog_mrp_violation_total{reason_code="price_above_mrp"} 1',
    'catalog_quantity_precision_rejections_total{reason_code="fixed_scale_required"} 1',
    'catalog_rls_denied_total{reason_code="rls_denied"} 1',
    'catalog_visibility_actions_total{action="hide",outcome="success",reason_code="updated"} 1',
    'catalog_visibility_audit_failures_total{reason_code="audit_write_failed"} 1',
  ].join("\n"));

  const fixtureOnlyChecks = await observabilityGate.collectObservabilityChecks(root, "V2-024");
  assert.equal(fixtureOnlyChecks.some((check) => check.code === "OBS-V2-024-RUNTIME-METRIC" && check.status === "fail"), true);

  await writeV2024RuntimeMetricProof(root);
  const passingChecks = await observabilityGate.collectObservabilityChecks(root, "V2-024");
  assert.equal(passingChecks.every((check) => check.status !== "fail"), true, JSON.stringify(passingChecks.filter((check) => check.status === "fail"), null, 2));
  assert.equal(passingChecks.some((check) => check.code === "OBS-V2-024-METRIC" && check.status === "pass"), true);
  assert.equal(passingChecks.some((check) => check.code === "OBS-V2-024-RUNTIME-METRIC" && check.status === "pass"), true);
  assert.equal(passingChecks.some((check) => check.code === "OBS-V2-024-BOUNDED-LABELS" && check.status === "pass"), true);

  await writeFileAt(root, fixturePath, 'catalog_checkout_snapshot_rejections_total{reason_code="stock_unavailable",listing_id="11111111-1111-4111-8111-111111111111"} 1');
  const failingChecks = await observabilityGate.collectObservabilityChecks(root, "V2-024");
  assert.equal(failingChecks.some((check) => check.code === "OBS-V2-024-BOUNDED-LABELS" && check.status === "fail"), true);
});

test("V2-029 observability gate requires descriptors production callsites dashboards and alerts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-pass-"));
  await writeV2029ObservabilityFixture(root);

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  for (const metric of V2_029_UPLOAD_METRICS.keys()) {
    assert.equal(checks.some((check) => check.code === "OBS-V2-029-DESCRIPTOR" && check.status === "pass" && check.message.includes(metric)), true);
    assert.equal(checks.some((check) => check.code === "OBS-V2-029-RUNTIME-CALLSITE" && check.status === "pass" && check.message.includes(metric)), true);
    assert.equal(checks.some((check) => check.code === "OBS-V2-029-DASHBOARD-METRIC" && check.status === "pass" && check.message.includes(metric)), true);
    assert.equal(checks.some((check) => check.code === "OBS-V2-029-ALERT-METRIC" && check.status === "pass" && check.message.includes(metric)), true);
  }
});

test("V2-029 observability gate rejects incomplete and descriptor-only telemetry", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-incomplete-"));
  await writeV2029ObservabilityFixture(root, {
    omitDescriptor: "upload_requests_total",
    omitCallsite: "upload_finalize_rejections_total",
    omitDashboard: "upload_scanner_up",
    omitAlert: "upload_worker_lease_reclaims_total",
  });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.some((check) => check.code === "OBS-V2-029-DESCRIPTOR" && check.status === "fail" && check.message.includes("upload_requests_total")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-RUNTIME-CALLSITE" && check.status === "fail" && check.message.includes("upload_finalize_rejections_total")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-DASHBOARD-METRIC" && check.status === "fail" && check.message.includes("upload_scanner_up")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-ALERT-METRIC" && check.status === "fail" && check.message.includes("upload_worker_lease_reclaims_total")), true);
});

test("V2-029 observability gate rejects identifying labels and raw scanner signature dimensions", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-unsafe-labels-"));
  await writeV2029ObservabilityFixture(root, { unsafeLabels: true, rawSignatureDimensions: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.some((check) => check.code === "OBS-V2-029-BOUNDED-LABELS" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-SIGNATURE-PRIVACY" && check.status === "fail"), true);
});

test("V2-029 observability gate rejects unsafe label values in queries and static runtime callsites", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-unsafe-values-"));
  await writeV2029ObservabilityFixture(root, { unsafeValues: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.some((check) => check.code === "OBS-V2-029-BOUNDED-LABEL-VALUES" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-RUNTIME-LABEL-VALUES" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-SIGNATURE-PRIVACY" && check.status === "fail"), true);
});

test("V2-029 observability gate rejects comment-only and inert-string runtime callsites", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-inert-calls-"));
  await writeV2029ObservabilityFixture(root, { inertCallsites: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.some((check) => check.code === "OBS-V2-029-RUNTIME-CALLSITE" && check.status === "fail" && check.message.includes("upload_finalize_rejections_total")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-RUNTIME-CALLSITE" && check.status === "fail" && check.message.includes("upload_scanner_up")), true);
});

test("V2-029 observability gate requires metrics in executable alert expressions", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-annotation-alert-"));
  await writeV2029ObservabilityFixture(root, { annotationOnlyAlert: "upload_requests_total" });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.some((check) => check.code === "OBS-V2-029-ALERT-METRIC" && check.status === "fail" && check.message.includes("upload_requests_total")), true);
});

test("V2-029 observability gate does not borrow labels from adjacent descriptors", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-borrowed-descriptor-"));
  await writeV2029ObservabilityFixture(root, { borrowedDescriptor: "upload_requests_total" });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.some((check) => check.code === "OBS-V2-029-DESCRIPTOR" && check.status === "fail" && check.message.includes("upload_requests_total")), true);
});

test("V2-029 observability gate resolves immutable local label maps and rejects unsafe or opaque maps", async () => {
  const safeRoot = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-safe-local-map-"));
  await writeV2029ObservabilityFixture(safeRoot, { runtimeLabelMode: "safe_local" });
  const safeChecks = await observabilityGate.collectObservabilityChecks(safeRoot, "V2-029");
  assert.equal(safeChecks.every((check) => check.status !== "fail"), true, JSON.stringify(safeChecks.filter((check) => check.status === "fail"), null, 2));

  const unsafeRoot = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-unsafe-local-map-"));
  await writeV2029ObservabilityFixture(unsafeRoot, { runtimeLabelMode: "unsafe_local" });
  const unsafeChecks = await observabilityGate.collectObservabilityChecks(unsafeRoot, "V2-029");
  assert.equal(unsafeChecks.some((check) => check.code === "OBS-V2-029-RUNTIME-LABEL-VALUES" && check.status === "fail"), true);
  assert.equal(unsafeChecks.some((check) => check.code === "OBS-V2-029-RUNTIME-CALLSITE" && check.status === "fail" && check.message.includes("upload_requests_total")), true);
  assert.equal(unsafeChecks.some((check) => check.code === "OBS-V2-029-SIGNATURE-PRIVACY" && check.status === "fail"), true);

  const opaqueRoot = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-opaque-map-"));
  await writeV2029ObservabilityFixture(opaqueRoot, { runtimeLabelMode: "opaque_parameter" });
  const opaqueChecks = await observabilityGate.collectObservabilityChecks(opaqueRoot, "V2-029");
  assert.equal(opaqueChecks.some((check) => check.code === "OBS-V2-029-RUNTIME-CALLSITE" && check.status === "fail" && check.message.includes("upload_requests_total")), true);
});

test("V2-029 observability gate rejects label maps that escape before recording", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-escaped-local-map-"));
  await writeV2029ObservabilityFixture(root, { runtimeLabelMode: "escaped_local" });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.some((check) => check.code === "OBS-V2-029-RUNTIME-LABEL-VALUES" && check.status === "fail"), true);
  assert.equal(checks.some((check) =>
    check.code === "OBS-V2-029-RUNTIME-CALLSITE"
    && check.status === "fail"
    && check.message.includes("upload_requests_total")), true);
});

test("V2-029 observability gate uses the declared Linux amd64 production build context", async () => {
  const productionRoot = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-production-build-context-"));
  await writeV2029ObservabilityFixture(productionRoot, { omitCallsite: "upload_requests_total", productionBuildCallsite: "upload_requests_total" });
  const productionChecks = await observabilityGate.collectObservabilityChecks(productionRoot, "V2-029");
  assert.equal(productionChecks.every((check) => check.status !== "fail"), true, JSON.stringify(productionChecks.filter((check) => check.status === "fail"), null, 2));

  const excludedRoot = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-excluded-build-context-"));
  await writeV2029ObservabilityFixture(excludedRoot, { omitCallsite: "upload_requests_total", excludedBuildCallsite: "upload_requests_total" });

  const excludedChecks = await observabilityGate.collectObservabilityChecks(excludedRoot, "V2-029");

  assert.equal(excludedChecks.some((check) =>
    check.code === "OBS-V2-029-RUNTIME-CALLSITE"
    && check.status === "fail"
    && check.message.includes("upload_requests_total")), true);
});

test("V2-029 observability gate rejects arbitrary nonliteral values for all runtime metrics", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-nonliteral-values-"));
  await writeV2029ObservabilityFixture(root, { runtimeLabelMode: "unsafe_nonliteral" });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  for (const metric of V2_029_UPLOAD_METRICS.keys()) {
    assert.equal(checks.some((check) =>
      check.code === "OBS-V2-029-RUNTIME-CALLSITE"
      && check.status === "fail"
      && check.message.includes(metric)), true, metric);
  }
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-RUNTIME-LABEL-VALUES" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-SIGNATURE-PRIVACY" && check.status === "fail"), true);

  const strongRoot = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-strong-central-runtime-"));
  await writeV2029ObservabilityFixture(strongRoot, { runtimeLabelMode: "unsafe_nonliteral", strongCentralRuntime: true });
  const strongChecks = await observabilityGate.collectObservabilityChecks(strongRoot, "V2-029");
  assert.equal(strongChecks.every((check) => check.status !== "fail"), true, JSON.stringify(strongChecks.filter((check) => check.status === "fail"), null, 2));
});

test("V2-029 observability gate requires the exact three-kind central runtime allowlist", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-fresh-kind-"));
  await writeV2029ObservabilityFixture(root, {
    runtimeLabelMode: "unsafe_nonliteral",
    strongCentralRuntime: true,
  });
  const runtimePath = join(root, "services/core/internal/observability/storefront_runtime.go");
  const runtime = await readFile(runtimePath, "utf8");
  await writeFile(runtimePath, runtime.replace('"stock_sheet", "fresh_produce_sheet", "product_image"', '"stock_sheet", "product_image"'));

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");

  assert.equal(checks.some((check) =>
    check.code === "OBS-V2-029-RUNTIME-CALLSITE"
    && check.status === "fail"
    && check.message.includes("upload_requests_total")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-029-RUNTIME-LABEL-VALUES" && check.status === "fail"), true);
});

test("V2-029 observability gate requires canonical central qualification for literal recording calls", async () => {
  for (const runtimeRecorderMode of ["fake_module", "unqualified_local"]) {
    const root = await mkdtemp(join(tmpdir(), `zapna-observability-v2-029-${runtimeRecorderMode}-`));
    await writeV2029ObservabilityFixture(root, { runtimeRecorderMode });
    const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");
    assert.equal(checks.some((check) =>
      check.code === "OBS-V2-029-RUNTIME-CALLSITE"
      && check.status === "fail"
      && check.message.includes("upload_requests_total")), true, runtimeRecorderMode);
  }

  const aliasRoot = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-canonical-alias-"));
  await writeV2029ObservabilityFixture(aliasRoot, { runtimeRecorderMode: "canonical_alias" });
  const aliasChecks = await observabilityGate.collectObservabilityChecks(aliasRoot, "V2-029");
  assert.equal(aliasChecks.every((check) => check.status !== "fail"), true, JSON.stringify(aliasChecks.filter((check) => check.status === "fail"), null, 2));
});

test("V2-029 observability gate rejects active bindings that shadow the canonical import alias", async () => {
  for (const runtimeShadowMode of ["typed_var", "initialized_var", "short_decl", "parameter", "receiver", "package_var", "nested_active"]) {
    const root = await mkdtemp(join(tmpdir(), `zapna-observability-v2-029-shadow-${runtimeShadowMode}-`));
    await writeV2029ObservabilityFixture(root, { runtimeShadowMode });
    const checks = await observabilityGate.collectObservabilityChecks(root, "V2-029");
    assert.equal(checks.some((check) =>
      check.code === "OBS-V2-029-RUNTIME-CALLSITE"
      && check.status === "fail"
      && check.message.includes("upload_requests_total")), true, runtimeShadowMode);
  }

  const closedRoot = await mkdtemp(join(tmpdir(), "zapna-observability-v2-029-shadow-closed-"));
  await writeV2029ObservabilityFixture(closedRoot, { runtimeShadowMode: "nested_closed" });
  const closedChecks = await observabilityGate.collectObservabilityChecks(closedRoot, "V2-029");
  assert.equal(closedChecks.every((check) => check.status !== "fail"), true, JSON.stringify(closedChecks.filter((check) => check.status === "fail"), null, 2));
});

test("V2-033 observability gate requires bounded parser runtime dashboard alerts and runbook links", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-033-pass-"));
  await writeV2033ObservabilityFixture(root);

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-033");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  for (const metric of V2_033_PARSER_METRICS.keys()) {
    assert.equal(checks.some((check) => check.code === "OBS-V2-033-DESCRIPTOR" && check.status === "pass" && check.message.includes(metric)), true, metric);
    assert.equal(checks.some((check) => check.code === "OBS-V2-033-RUNTIME-CALLSITE" && check.status === "pass" && check.message.includes(metric)), true, metric);
    assert.equal(checks.some((check) => check.code === "OBS-V2-033-DASHBOARD-METRIC" && check.status === "pass" && check.message.includes(metric)), true, metric);
  }
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-ALERT-COVERAGE" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-RUN-LIFECYCLE" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-ROW-RESULTS" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-BOUNDED-LABELS" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-BOUNDED-LABEL-VALUES" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-IMPORT-KIND" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-RUNBOOK" && check.status === "pass"), true);
  const cli = await readFile(resolve("scripts/repo/observability-gate.ts"), "utf8");
  assert.match(cli, /normalizedSpec === "V2-033"[\s\S]*spec_id: normalizedSpec/);
  assert.match(cli, /V2-033"[\s\S]*docs\/release\/production-readiness\/v2-033\/evidence\/observability-gate\.json/);
});

test("V2-033 observability gate rejects missing telemetry and unlinked alerts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-033-incomplete-"));
  await writeV2033ObservabilityFixture(root, {
    omitDescriptor: "import_parser_runs_total",
    omitCallsite: "import_parser_rows_total",
    omitDashboard: "import_parser_sample_scrubs_total",
    omitAlert: "ImportParserRLSAccessDenied",
    omitRunbook: true,
    omitLifecycleCoverage: true,
    omitRowCoverage: true,
  });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-033");

  assert.equal(checks.some((check) => check.code === "OBS-V2-033-DESCRIPTOR" && check.status === "fail" && check.message.includes("import_parser_runs_total")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-RUNTIME-CALLSITE" && check.status === "fail" && check.message.includes("import_parser_rows_total")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-DASHBOARD-METRIC" && check.status === "fail" && check.message.includes("import_parser_sample_scrubs_total")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-ALERT-COVERAGE" && check.status === "fail" && check.message.includes("ImportParserRLSAccessDenied")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-RUN-LIFECYCLE" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-ROW-RESULTS" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-RUNBOOK" && check.status === "fail"), true);
});

test("V2-033 import_kind observability gate rejects identifying labels unbounded values and private parser data", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-033-privacy-"));
  await writeV2033ObservabilityFixture(root, { unsafeTelemetry: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-033");

  assert.equal(checks.some((check) => check.code === "OBS-V2-033-BOUNDED-LABELS" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-BOUNDED-LABEL-VALUES" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-033-PRIVACY" && check.status === "fail"), true);
});

test("V2-033 import_kind observability gate rejects dashboards that erase the kind dimension", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-033-kind-erased-"));
  await writeV2033ObservabilityFixture(root, { omitImportKindGrouping: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-033");

  assert.equal(checks.some((check) =>
    check.code === "OBS-V2-033-IMPORT-KIND" && check.status === "fail"), true);
});

test("V2-033 import_kind fixture ledger binds exactly stock and fresh CSV/XLSX review cases", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-033-fixture-ledger-"));
  const fixture = await writeV2033ImportKindFixtureLedgerFixture(root);

  assert.deepEqual(await observabilityGate.validateV2033ImportKindFixtureLedger(root), []);

  for (const mutate of [
    (ledger) => { ledger.cases[0].import_kind = "unknown"; },
    (ledger) => { ledger.cases[0].fixture_sha256 = `sha256:${"0".repeat(64)}`; },
    (ledger) => { ledger.cases.pop(); },
    (ledger) => { ledger.cases.push(structuredClone(ledger.cases[0])); },
    (ledger) => { ledger.cases[0].fixture_path = "../private.csv"; },
    (ledger) => { ledger.cases[0].raw_value = "customer@example.com"; },
  ]) {
    const ledger = structuredClone(fixture.ledger);
    mutate(ledger);
    await writeJson(root, fixture.ledgerPath, ledger);
    assert.notDeepEqual(await observabilityGate.validateV2033ImportKindFixtureLedger(root), []);
  }
});

test("V2-033 observability gate requires every parser alert to link the runbook", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-033-alert-link-"));
  await writeV2033ObservabilityFixture(root, { unlinkedAlert: "ImportParserWorkerRetrying" });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-033");

  assert.equal(checks.some((check) =>
    check.code === "OBS-V2-033-ALERT-RUNBOOK"
    && check.status === "fail"
    && check.message.includes("ImportParserWorkerRetrying")), true);
});

test("V2-033 observability gate rejects raw-invariant emitters confined to the observability wrapper", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-observability-v2-033-wrapper-only-invariant-"));
  await writeV2033ObservabilityFixture(root, { wrapperOnlyRawInvariant: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-033");

  assert.equal(checks.some((check) =>
    check.code === "OBS-V2-033-RAW-INVARIANT-CALLSITE"
    && check.status === "fail"), true);
});

test("V2-004 observability gate rejects descriptor-only runtime telemetry", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-004-runtime-gap");
  await writeV2004ObservabilityFixture(root, { descriptorOnlyRuntime: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-004");

  assert.equal(checks.some((check) => check.code === "OBS-V2-004-RUNTIME-METRIC" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-004-RUNTIME-LOG" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-004-RUNTIME-TRACE" && check.status === "fail"), true);
});

test("V2-004 observability gate rejects observability-helper-only runtime telemetry", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-004-helper-only-runtime-gap");
  await writeV2004ObservabilityFixture(root);

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-004");

  assert.equal(checks.some((check) => check.code === "OBS-V2-004-RUNTIME-PRODUCTION-CALLSITE" && check.status === "fail"), true);
});

test("V2-004 observability gate accepts production runtime callsites for telemetry proof", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-004-production-runtime-pass");
  await writeV2004ObservabilityFixture(root, { productionRuntimeCallsites: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-004");

  assert.equal(checks.some((check) => check.code === "OBS-V2-004-RUNTIME-PRODUCTION-CALLSITE" && check.status === "fail"), false, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
});

test("V2-004 observability gate requires webhook unresolved alert semantics from the spec", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-004-webhook-alert");
  await writeV2004ObservabilityFixture(root, { weakWebhookAlert: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-004");

  assert.equal(checks.some((check) => check.code === "OBS-V2-004-WEBHOOK-ALERT-SEMANTICS" && check.status === "fail"), true);
});

test("V2-004 observability gate rejects metric references outside declared descriptors", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-004-undeclared-metric");
  await writeV2004ObservabilityFixture(root, { undeclaredMetricReference: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-004");

  assert.equal(
    checks.some((check) =>
      check.code === "OBS-V2-004-DECLARED-METRIC-REFERENCE"
      && check.status === "fail"
      && check.message.includes("storefront_api_customer_phone_total")),
    true,
  );
});

test("V2-050 observability gate validates dashboards alerts smoke rollback and fixtures", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-050-pass");
  await writeV2050ObservabilityFixture(root);

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-050");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  assert.equal(checks.some((check) => check.code === "OBS-V2-050-DASHBOARD-PANEL" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-050-ALERT" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-050-ALERT" && check.status === "pass" && check.message.includes("APIVersionMobileTelemetryAbsentP1")), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-050-SUNSET-FIXTURE" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-050-ROLLBACK-FIXTURE" && check.status === "pass"), true);
});

test("V2-050 observability gate rejects unsafe dashboard labels and incomplete rollback drills", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-050-fail");
  await writeV2050ObservabilityFixture(root, { unsafeDashboardLabel: true, omitRollback: "api.generated_client_rollback" });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-050");

  assert.equal(checks.some((check) => check.code === "OBS-V2-050-NO-PII-LABELS" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-050-ROLLBACK-CONTROL" && check.status === "fail"), true);
});

test("V2-050 observability gate requires sunset dashboard query window and rounded count contract", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-050-sunset-contract-fail");
  await writeV2050ObservabilityFixture(root, { omitSunsetDashboardContract: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-050");

  assert.equal(checks.some((check) => check.code === "OBS-V2-050-DASHBOARD-SUNSET-CONTRACT" && check.status === "fail"), true);
});

test("V2-026 observability gate checks auth security event schema and plan 22 evidence", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-pass");
  await writeV2026ObservabilityFixture(root);

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  assert.equal(checks.some((check) => check.code === "PROVIDER-OBSERVABILITY-BACKEND"), false);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-AUTH-SECURITY-EVENT-SCHEMA" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-AUTH-SECURITY-EVENT-NAMES" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-AUTH-SECURITY-EVENT-SAFE-PAYLOAD" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-STEP-UP-CHALLENGE-LATENCY-EVIDENCE" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-STEP-UP-CHALLENGE-LATENCY-SLO" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-STEP-UP-CHALLENGE-LATENCY-NO-PII" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-DASHBOARD" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ALERT" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-RUNBOOK-SECTION" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ROLLOUT-FLAG" && check.status === "pass"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ROLLBACK-ACTION" && check.status === "pass"), true);
});

test("V2-026 observability gate rejects unsafe step-up challenge latency evidence", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-unsafe-latency");
  await writeV2026ObservabilityFixture(root);
  await writeV2026LatencyEvidence(root, { tenant_id: "33333333-3333-4333-8333-333333333333" });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-STEP-UP-CHALLENGE-LATENCY-NO-PII" && check.status === "fail"), true);
});

test("V2-026 observability gate rejects incomplete plan 22 artifacts", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-plan22-fail");
  await writeV2026ObservabilityFixture(root, {
    omitPlan22Panel: "Audit write failures",
    omitPlan22Alert: "AuthAuditWriteFailureP0",
    omitRolloutFlag: "auth_step_up_enforce_all_tenants_v1",
  });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-DASHBOARD-PANEL" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ALERT" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ROLLOUT-FLAG" && check.status === "fail"), true);
});

test("V2-026 observability gate rejects rollback drill queries not tied to action_key metrics", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-rollback-query-fail");
  await writeV2026ObservabilityFixture(root, { invalidRollbackMetricQuery: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ROLLBACK-ACTION" && check.status === "fail"), true);
});

test("V2-026 observability gate rejects plan 22 runtime telemetry gaps", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-runtime-gap");
  await writeV2026ObservabilityFixture(root, { omitRuntimeMetric: "auth_step_up_denied_total" });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-RUNTIME-METRIC" && check.status === "fail"), true);
});

test("V2-026 observability gate rejects spec-drift alert thresholds", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-alert-drift");
  await writeV2026ObservabilityFixture(root, { wrongAlertThresholds: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ALERT-THRESHOLD" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-SUPPORT-RECOVERY-ALERT" && check.status === "fail"), true);
});

test("V2-026 observability gate rejects uncorrelated route-drift consume alert", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-alert-uncorrelated");
  await writeV2026ObservabilityFixture(root, { uncorrelatedRouteDriftAlert: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ALERT" && check.status === "fail" && check.message.includes("AuthUnregisteredRouteConsumeSuccessP0")), true);
});

test("V2-026 observability gate ties rollout evidence to exact feature-flag registry keys", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-rollout-registry");
  await writeV2026ObservabilityFixture(root, { omitRegistryFlag: "auth_step_up_enforce_all_tenants_v1", omitRolloutApprovalFields: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ROLLOUT-REGISTRY" && check.status === "fail"), true);
  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ROLLOUT-FLAG" && check.status === "fail"), true);
});

test("V2-026 observability gate rejects rollout flags without promotion proof", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-rollout-proof");
  await writeV2026ObservabilityFixture(root, { omitRolloutPromotionProof: true });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ROLLOUT-FLAG" && check.status === "fail"), true);
});

test("V2-026 observability gate rejects forged rollout evidence artifact ids", async () => {
  const root = join(tmpdir(), "zapna-observability-v2-026-rollout-forged-artifact");
  await writeV2026ObservabilityFixture(root, { forgedRolloutArtifactIds: ["trace://rollout/fabricated-proof"] });

  const checks = await observabilityGate.collectObservabilityChecks(root, "V2-026");

  assert.equal(checks.some((check) => check.code === "OBS-V2-026-PLAN22-ROLLOUT-FLAG" && check.status === "fail"), true);
});

test("V2-050 smoke writes dashboard and rollback artifacts from fixtures", async () => {
  const root = join(tmpdir(), "zapna-smoke-v2-050-pass");
  await writeV2050ObservabilityFixture(root);
  const smokeScript = resolve("scripts/launch/smoke.ts");

  const dashboard = await execFileAsync(process.execPath, [
    "--experimental-strip-types",
    smokeScript,
    "--spec", "V2-050",
    "--window", "v2-050-staging-candidate-001",
    "--env", "staging",
    "--mode", "dashboard",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_050_dashboard_001",
  ], { cwd: root });
  assert.equal(JSON.parse(dashboard.stdout).result, "passed");

  const rollback = await execFileAsync(process.execPath, [
    "--experimental-strip-types",
    smokeScript,
    "--spec", "V2-050",
    "--window", "v2-050-staging-candidate-001",
    "--env", "staging",
    "--mode", "rollback",
    "--actor-role", "role:sre_oncall",
    "--request-id", "req_v2_050_rollback_001",
  ], { cwd: root });
  assert.equal(JSON.parse(rollback.stdout).result, "passed");
});

test("V2-050 smoke rejects local-only pass fixtures without staging export proof", async () => {
  const root = join(tmpdir(), "zapna-smoke-v2-050-local-only-fail");
  await writeV2050ObservabilityFixture(root, { localOnlySmoke: true });
  const smokeScript = resolve("scripts/launch/smoke.ts");

  let stdout = "";
  try {
    await execFileAsync(process.execPath, [
      "--experimental-strip-types",
      smokeScript,
      "--spec", "V2-050",
      "--window", "v2-050-staging-candidate-001",
      "--env", "staging",
      "--mode", "dashboard",
      "--actor-role", "role:sre_oncall",
      "--request-id", "req_v2_050_dashboard_001",
    ], { cwd: root });
  } catch (error) {
    assert.equal(error.code, 1);
    stdout = error.stdout;
  }

  const result = JSON.parse(stdout);
  assert.equal(result.result, "failed");
  assert.equal(result.checks.some((check) => check.code === "V2-050-SMOKE-STAGING-EXPORT" && check.status === "fail"), true);
});

async function writeV2033ObservabilityFixture(root, options = {}) {
  const descriptors = [...V2_033_PARSER_METRICS]
    .filter(([name]) => name !== options.omitDescriptor)
    .map(([name, labels]) => `{Name: "${name}", Type: "${name.endsWith("_bucket") ? "histogram" : "counter"}", Labels: []string{${labels.map((label) => `"${label}"`).join(", ")}}}`);
  await writeFileAt(root, "services/core/internal/observability/metrics.go", `package observability

var requiredMetrics = []MetricDescriptor{
  ${descriptors.join(",\n  ")},
}
`);

  const values = { import_kind: "stock_sheet", format: "csv", state: "created", code: "none", result: "accepted" };
  const calls = [...V2_033_PARSER_METRICS]
    .filter(([name]) => name !== options.omitCallsite)
    .map(([name, labels]) => {
      const recorder = name.endsWith("_bucket") ? "RecordStorefrontHistogram" : "RecordStorefrontMetric";
      const labelEntries = labels.map((label) => `"${label}": "${values[label]}"`);
      if (options.unsafeTelemetry && name === "import_parser_runs_total") {
        labelEntries.push('"upload_id": "11111111-1111-4111-8111-111111111111"');
      }
      const labelMap = `map[string]string{${labelEntries.join(", ")}}`;
      return name.endsWith("_bucket")
        ? `  _ = observability.${recorder}("${name}", ${labelMap}, 0.1)`
        : `  _ = observability.${recorder}("${name}", ${labelMap})`;
    }).join("\n");
  await writeFileAt(root, "services/core/internal/importparser/observability.go", `package importparser

import "github.com/zapna/core/internal/observability"

func recordParserTelemetry() {
${calls}
  ${options.wrapperOnlyRawInvariant ? '_ = observability.RecordStorefrontMetric("import_parser_security_events_total", map[string]string{"code": "raw_value_invariant", "result": "blocked"})' : ""}
  ${options.unsafeTelemetry ? 'privateLog := map[string]string{"raw_value": "customer@example.com", "signed_url": "https://example.invalid/private"}\n  _ = privateLog' : ""}
}
`);
  if (!options.wrapperOnlyRawInvariant) {
    await writeFileAt(root, "services/core/internal/importparser/handlers_read.go", `package importparser

func enforceRawValueBoundary() {
  recordParserSecurityOutcome("raw_value_invariant", "blocked")
}
`);
  }

  await writeJson(root, "infra/observability/import-parser-dashboard.grafana.json", {
    title: "V2-033 Import Parser",
    panels: [...V2_033_PARSER_METRICS]
      .filter(([name]) => name !== options.omitDashboard)
      .map(([name, labels]) => panel(
        name,
        name === "import_parser_runs_total" && options.unsafeTelemetry
          ? `${name}{code="customer@example.com"} by (format, state, code, result, tenant_id, upload_id, filename, checksum)`
          : name === "import_parser_runs_total" && !options.omitLifecycleCoverage
            ? `sum(${name}{state=~"created|staged|failed_parser_error|cancelled",result=~"accepted|success|failure|cancelled"}) by (${options.omitImportKindGrouping ? "" : "import_kind, "}format, state, code, result)`
          : name === "import_parser_rows_total" && !options.omitRowCoverage
            ? `sum(${name}{result=~"physical|staged|error"}) by (${options.omitImportKindGrouping ? "" : "import_kind, "}result)`
          : `sum(${name})${labels.length > 0 ? ` by (${labels.filter((label) => !options.omitImportKindGrouping || label !== "import_kind").join(", ")})` : ""}`,
      )),
  });

  const alerts = [
    ["ImportParserSustainedFailures", 'sum(rate(import_parser_runs_total{result="failure",code="parser_failure"}[10m])) > 0'],
    ["ImportParserUnsafeFileSpike", 'sum(rate(import_parser_security_events_total{code="unsafe_file",result="blocked"}[10m])) > 0'],
    ["ImportParserRLSAccessDenied", 'sum(increase(import_parser_security_events_total{code="rls_denied",result="denied"}[5m])) > 0'],
    ["ImportParserChecksumMismatch", 'sum(increase(import_parser_security_events_total{code="checksum_mismatch",result="blocked"}[5m])) > 0'],
    ["ImportParserWorkerRetrying", 'sum(rate(import_parser_runs_total{code="worker_retry",result="retry"}[10m])) > 0'],
    ["ImportParserTimeoutOrResourceLimit", 'sum(rate(import_parser_security_events_total{code=~"timeout|resource_limit",result="blocked"}[10m])) > 0'],
    ["ImportParserRawValueInvariantFailed", 'sum(increase(import_parser_security_events_total{code=~"raw_value_invariant|scrubber_invariant",result="blocked"}[5m])) > 0'],
  ].filter(([name]) => name !== options.omitAlert);
  await writeFileAt(root, "infra/observability/alerts/import-parser-alerts.yml", `groups:
  - name: import-parser.v2-033
    rules:
${alerts.map(([name, expression]) => `      - alert: ${name}
        expr: ${expression}
        for: 5m
        labels: { severity: P1, spec: V2-033 }
        annotations:
          summary: "${name}"
${name === options.unlinkedAlert ? "" : "          runbook_url: ops/runbooks/v2-033-parser-staging.md\n"}`).join("")}`);

  if (!options.omitRunbook) {
    await writeFileAt(root, "ops/runbooks/v2-033-parser-staging.md", "# V2-033 parser staging\n");
  }
  await writeV2033ImportKindFixtureLedgerFixture(root);
}

async function writeV2033ImportKindFixtureLedgerFixture(root) {
  const ledgerPath = "docs/release/production-readiness/v2-033/import-kind-fixture-ledger.json";
  const cases = [];
  for (const sourceFormat of ["csv", "xlsx"]) {
    const manifestPath = `services/core/internal/importparser/testdata/${sourceFormat}/manifest.json`;
    const fixtures = [];
    for (const importKind of ["stock_sheet", "fresh_produce_sheet"]) {
      const stem = importKind === "stock_sheet" ? "stock_kind" : "fresh_produce_kind";
      const filename = `${stem}.${sourceFormat}`;
      const fixturePath = `services/core/internal/importparser/testdata/${sourceFormat}/${filename}`;
      const contents = Buffer.from(`${sourceFormat}:${importKind}\n`);
      await writeFileAt(root, fixturePath, contents);
      const fixtureSHA256 = createHash("sha256").update(contents).digest("hex");
      const row = {
        source_row: 2,
        row_hash: `sha256:${importKind === "stock_sheet" ? "a" : "b"}${sourceFormat === "csv" ? "c" : "d"}${"0".repeat(62)}`,
        candidate_digest: `sha256:${importKind === "stock_sheet" ? "e" : "f"}${sourceFormat === "csv" ? "1" : "2"}${"0".repeat(62)}`,
        row_state: importKind === "stock_sheet" ? "parser_error" : "staged",
        ...(importKind === "stock_sheet" ? { safe_reasons: ["whole_pack_quantity_required"] } : {}),
      };
      const entry = {
        kind: importKind,
        file: filename,
        sha256: fixtureSHA256,
        total: 1,
        staged: importKind === "stock_sheet" ? 0 : 1,
        errors: importKind === "stock_sheet" ? 1 : 0,
        rows: [row],
      };
      fixtures.push(entry);
      cases.push({
        import_kind: importKind,
        source_format: sourceFormat,
        manifest_path: manifestPath,
        fixture_path: fixturePath,
        fixture_sha256: `sha256:${fixtureSHA256}`,
        parser_version: `v2-033-${sourceFormat}-v1`,
        row_count_physical: entry.total,
        row_count_staged: entry.staged,
        row_count_error: entry.errors,
        expected_safe_codes: row.safe_reasons ?? [],
        row_oracles: [{
          source_row: row.source_row,
          row_hash: row.row_hash,
          candidate_digest: row.candidate_digest,
          row_state: row.row_state,
          safe_reasons: row.safe_reasons ?? [],
        }],
      });
    }
    fixtures.push(
      { file: `general.${sourceFormat}`, sha256: "0".repeat(64), total: 0, staged: 0, errors: 0 },
      ...(sourceFormat === "csv"
        ? [{ kind: "generator", file: "row_limit.csv.fixture.json", sha256: "1".repeat(64), total: 50001, staged: 0, errors: 0, expected_code: "import_parser.too_many_rows" }]
        : []),
    );
    await writeJson(root, manifestPath, {
      version: 1,
      parser_version: `v2-033-${sourceFormat}-v1`,
      pilot_fixture_status: "external_evidence",
      fixtures,
    });
  }
  const ledger = {
    schema_version: "v2-033.import-kind-fixture-ledger.v1",
    spec_id: "V2-033",
    evidence_classification: "repository_synthetic_compatibility",
    pilot_evidence: false,
    manifest_interpretation: "Only the four entries declaring a closed import kind are kind-specific review cases; general safety fixtures remain kindless and generator metadata is not relabeled.",
    cases,
  };
  await writeJson(root, ledgerPath, ledger);
  return { ledger, ledgerPath };
}

async function writeV2029ObservabilityFixture(root, options = {}) {
  const descriptors = [...V2_029_UPLOAD_METRICS]
    .filter(([name]) => name !== options.omitDescriptor)
    .map(([name, labels]) =>
      name === options.borrowedDescriptor
        ? `{Name: "${name}", Type: "counter"},\n  {Name: "${name}_decoy", Type: "counter", Labels: []string{${labels.map((label) => `"${label}"`).join(", ")}}}`
        : `{Name: "${name}", Type: "${V2_029_UPLOAD_GAUGES.has(name) ? "gauge" : "counter"}", Labels: []string{${labels.map((label) => `"${label}"`).join(", ")}}}`);
  await writeFileAt(root, "services/core/internal/observability/metrics.go", `package observability

var requiredMetrics = []MetricDescriptor{
  ${descriptors.join(",\n  ")},
}

${options.strongCentralRuntime ? "" : `func RecordUploadMetric(name string, labels map[string]string) error { return nil }
func RecordUploadGauge(name string, labels map[string]string, value float64) error { return nil }`}
`);
  if (options.strongCentralRuntime) {
    await writeV2029StrongCentralRuntime(root);
  }

  const inertMetrics = new Set(options.inertCallsites ? ["upload_finalize_rejections_total", "upload_scanner_up"] : []);
  const recorderReference = options.runtimeRecorderMode === "unqualified_local"
    ? ""
    : options.runtimeRecorderMode === "canonical_alias" ? "uploadobs." : "observability.";
  const localMapMetrics = new Set(["safe_local", "unsafe_local", "escaped_local"].includes(options.runtimeLabelMode)
    ? ["upload_requests_total", "upload_ready_checks_total", "upload_scanner_signature_age_seconds"]
    : options.runtimeLabelMode === "opaque_parameter" ? ["upload_requests_total"]
      : options.runtimeLabelMode === "unsafe_nonliteral" ? [...V2_029_UPLOAD_METRICS.keys()] : []);
  const callsites = [...V2_029_UPLOAD_METRICS.keys()].filter((name) => name !== options.omitCallsite && !inertMetrics.has(name) && !localMapMetrics.has(name)).map((name) =>
    V2_029_UPLOAD_GAUGES.has(name)
      ? `  _ = ${recorderReference}RecordUploadGauge("${name}", map[string]string{${v2029SafeRuntimeLabels(V2_029_UPLOAD_METRICS.get(name))}}, 1)`
      : name === "upload_requests_total" && options.unsafeValues
        ? `  _ = ${recorderReference}RecordUploadMetric("${name}", map[string]string{"kind": "stock_sheet", "result": "accepted", "problem_code": "customer@example.com", "env": "test"})`
        : `  _ = ${recorderReference}RecordUploadMetric("${name}", map[string]string{${v2029SafeRuntimeLabels(V2_029_UPLOAD_METRICS.get(name))}})`).join("\n");
  const localMapCallsites = ["safe_local", "unsafe_local"].includes(options.runtimeLabelMode) ? `
  labels := map[string]string{"kind": "stock_sheet", "result": "accepted", "problem_code": "${options.runtimeLabelMode === "unsafe_local" ? "customer@example.com" : "none"}", "env": "staging"}
  _ = ${recorderReference}RecordUploadMetric("upload_requests_total", labels)
  _ = ${recorderReference}RecordUploadMetric("upload_ready_checks_total", labels)
  signatureLabels := map[string]string{"env": "${options.runtimeLabelMode === "unsafe_local" ? "ClamAV-1.2.3" : "staging"}"}
  _ = ${recorderReference}RecordUploadGauge("upload_scanner_signature_age_seconds", signatureLabels, 1)
` : options.runtimeLabelMode === "escaped_local" ? `
  labels := map[string]string{"kind": "stock_sheet", "result": "accepted", "problem_code": "none", "env": "staging"}
  poisonUploadLabels([]map[string]string{labels}[0])
  _ = ${recorderReference}RecordUploadMetric("upload_requests_total", labels)
  _ = ${recorderReference}RecordUploadMetric("upload_ready_checks_total", labels)
  signatureLabels := map[string]string{"env": "staging"}
  _ = ${recorderReference}RecordUploadGauge("upload_scanner_signature_age_seconds", signatureLabels, 1)
` : options.runtimeLabelMode === "opaque_parameter" ? `
  _ = ${recorderReference}RecordUploadMetric("upload_requests_total", labels)
` : options.runtimeLabelMode === "unsafe_nonliteral" ? [...V2_029_UPLOAD_METRICS].map(([name, labels]) => {
    const map = labels.map((label) => `"${label}": ${v2029UnsafeRuntimeExpression(label)}`).join(", ");
    return V2_029_UPLOAD_GAUGES.has(name)
      ? `  _ = ${recorderReference}RecordUploadGauge("${name}", map[string]string{${map}}, 1)`
      : `  _ = ${recorderReference}RecordUploadMetric("${name}", map[string]string{${map}})`;
  }).join("\n") : "";
  let functionParameters = options.runtimeLabelMode === "opaque_parameter"
    ? "labels map[string]string"
    : options.runtimeLabelMode === "unsafe_nonliteral" ? "uploadID, customerEmail, rawScannerVersion string" : "";
  if (options.runtimeShadowMode === "parameter") functionParameters = "observability fakeObservability";
  const receiver = options.runtimeShadowMode === "receiver" ? "(observability fakeObservability) " : "";
  const shadowDeclaration = options.runtimeShadowMode === "typed_var"
    ? "var observability fakeObservability"
    : options.runtimeShadowMode === "initialized_var" ? "var observability = fakeObservability{}"
      : options.runtimeShadowMode === "short_decl" ? "observability := fakeObservability{}" : "";
  const runtimeImport = options.runtimeRecorderMode === "unqualified_local"
    ? ""
    : options.runtimeRecorderMode === "canonical_alias"
      ? 'import uploadobs "github.com/zapna/core/internal/observability"'
      : options.runtimeRecorderMode === "fake_module"
        ? 'import "example.com/fake/observability"'
        : 'import "github.com/zapna/core/internal/observability"';
  const packageShadow = options.runtimeShadowMode === "package_var" ? "var observability fakeObservability" : "";
  const bodyCallsites = `${callsites}\n${localMapCallsites}`;
  const functionBody = options.runtimeShadowMode === "nested_active"
    ? `{\nvar observability fakeObservability\n${bodyCallsites}\n}`
    : options.runtimeShadowMode === "nested_closed"
      ? `{ var observability fakeObservability; _ = observability }\n${bodyCallsites}`
      : `${shadowDeclaration}\n${bodyCallsites}`;
  await writeFileAt(root, "services/core/internal/uploads/telemetry.go", `package uploads

${runtimeImport}
${packageShadow}

${options.runtimeLabelMode === "escaped_local" ? `func poisonUploadLabels(labels map[string]string) { labels["env"] = "customer-controlled" }` : ""}

func ${receiver}recordUploadTelemetry(${functionParameters}) {
${functionBody}
}
${options.inertCallsites ? `
// observability.RecordUploadMetric("upload_finalize_rejections_total", map[string]string{})
var inertUploadGaugeExample = "observability.RecordUploadGauge(\"upload_scanner_up\", map[string]string{}, 1)"
` : ""}
`);

  if (options.excludedBuildCallsite) {
    const excludedCallsite = (constraint = "") => `${constraint}package uploads
import "github.com/zapna/core/internal/observability"
func excludedBuildRecording() { _ = observability.RecordUploadMetric("${options.excludedBuildCallsite}", map[string]string{${v2029SafeRuntimeLabels(V2_029_UPLOAD_METRICS.get(options.excludedBuildCallsite))}}) }
`;
    await writeFileAt(root, "services/core/internal/uploads/telemetry_ignore.go", excludedCallsite("//go:build ignore\n\n"));
    await writeFileAt(root, "services/core/internal/uploads/telemetry_custom.go", excludedCallsite("//go:build v2029custom\n\n"));
    await writeFileAt(root, "services/core/internal/uploads/telemetry_integration.go", excludedCallsite("//go:build integration\n\n"));
    await writeFileAt(root, "services/core/internal/uploads/telemetry_windows.go", excludedCallsite());
  }
  if (options.productionBuildCallsite) {
    await writeFileAt(root, "services/core/internal/uploads/telemetry_linux_amd64.go", `//go:build linux && amd64

package uploads
import "github.com/zapna/core/internal/observability"
func productionBuildRecording() { _ = observability.RecordUploadMetric("${options.productionBuildCallsite}", map[string]string{${v2029SafeRuntimeLabels(V2_029_UPLOAD_METRICS.get(options.productionBuildCallsite))}}) }
`);
  }

  await writeJson(root, "infra/observability/upload-service-dashboard.grafana.json", {
    title: "Upload Service",
    panels: [...V2_029_UPLOAD_METRICS].filter(([name]) => name !== options.omitDashboard).map(([name, labels]) =>
      panel(name, name === "upload_requests_total" && options.unsafeLabels
        ? `sum(${name}) by (upload_id, store_id, outlet_id, actor_id, filename, checksum, variant_ref, storage_ref, storage_key, object_key, url, customer_id, customer_email)`
        : name === "upload_requests_total" && options.unsafeValues
          ? `sum(${name}{problem_code="customer@example.com"}) by (kind, result, problem_code, env)`
        : `sum(${name})${labels.length > 0 ? ` by (${labels.join(", ")})` : ""}`)),
  });

  const alertRules = [...V2_029_UPLOAD_METRICS.keys()].filter((name) => name !== options.omitAlert).map((name, index) => `
      - alert: V2029UploadMetric${index}
        expr: ${name === options.annotationOnlyAlert ? "vector(1)" : `${name}${name === "upload_scanner_signature_age_seconds" && options.rawSignatureDimensions ? '{engine="ClamAV",engine_version="1.2.3",signature_version="daily-123"}' : name === "upload_scanner_signature_age_seconds" && options.unsafeValues ? '{env="ClamAV-1.2.3"}' : ""}`} > 0
        labels: { severity: P1, spec: V2-029 }
        annotations: { summary: "${name} signal", dashboard: infra/observability/upload-service-dashboard.grafana.json }`).join("");
  await writeFileAt(root, "infra/observability/alerts/upload-service-alerts.yml", `groups:
  - name: upload-service.v2-029
    rules:${alertRules}
`);
}

function v2029SafeRuntimeLabels(labels) {
  const values = { kind: "stock_sheet", state: "requested", result: "accepted", problem_code: "none", env: "staging" };
  return labels.map((label) => `"${label}": "${values[label]}"`).join(", ");
}

function v2029UnsafeRuntimeExpression(label) {
  if (label === "kind") return "uploadID";
  if (label === "state" || label === "env") return "rawScannerVersion";
  return "customerEmail";
}

async function writeV2029StrongCentralRuntime(root) {
  await writeFileAt(root, "services/core/internal/observability/storefront_runtime.go", `package observability

var uploadMetricEnvironments = setOf("test", "local", "ci", "staging", "production", "development")
var uploadMetricKinds = setOf("stock_sheet", "fresh_produce_sheet", "product_image")
var uploadMetricResults = setOf("accepted", "rejected", "success", "failure", "retry", "ready", "not_ready", "clean", "infected", "limit_exceeded", "reclaimed", "blocked")
var uploadMetricStates = setOf("requested", "uploaded", "finalize_pending", "scan_queued", "scanning", "processing", "ready", "cancelled", "failed_validation", "failed_processing", "quarantined", "deleted", "not_required", "queued", "clean", "infected", "failed", "not_started", "in_progress", "blocked_by_policy", "complete", "scan", "sheet_safety", "image_processing", "variant_policy")
var uploadMetricProblemCodes = setOf("none", "upload.kind_not_allowed", "upload.content_type_not_allowed", "upload.size_limit_exceeded", "upload.checksum_mismatch", "upload.not_finalized", "upload.scan_pending", "upload.quarantined", "upload.deleted", "upload.wrong_store_or_outlet", "upload.feature_disabled", "request.validation_failed", "state.invalid_transition", "permission.denied", "object.not_found", "idempotency.key_missing", "idempotency.key_reuse", "idempotency.in_progress", "audit.write_unavailable", "system.internal", "system.dependency_unready")
var forbiddenMetricLabels = map[string]struct{}{"upload_id": {}}

func RecordUploadMetric(name string, labels map[string]string) error {
  descriptor, _ := requiredMetricDescriptor(name)
  safeLabels, values, err := safeUploadMetricLabels(name, descriptor, labels)
  if err != nil { return err }
  counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, nil)
  return recordStorefrontOTelCounter(name, descriptor, safeLabels)
}

func RecordUploadGauge(name string, labels map[string]string, value float64) error {
  descriptor, _ := requiredMetricDescriptor(name)
  safeLabels, values, err := safeUploadMetricLabels(name, descriptor, labels)
  if err != nil { return err }
  counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, nil)
  return recordStorefrontOTelGauge(name, descriptor, safeLabels, value)
}

func safeUploadMetricLabels(name string, descriptor MetricDescriptor, labels map[string]string) (map[string]string, []string, error) {
  for key, value := range labels {
    if _, forbidden := forbiddenMetricLabels[key]; forbidden { return nil, nil, errUnsafe }
    if !slices.Contains(descriptor.Labels, key) || ContainsUnsafeTelemetryValue(value) { return nil, nil, errUnsafe }
  }
  for _, label := range descriptor.Labels {
    value := labels[label]
    if value == "" || !uploadMetricLabelValueAllowed(label, value) { return nil, nil, errUnsafe }
  }
  return labels, nil, nil
}

func uploadMetricLabelValueAllowed(label string, value string) bool {
  switch label {
  case "env": _, ok := uploadMetricEnvironments[value]; return ok
  case "kind": _, ok := uploadMetricKinds[value]; return ok
  case "result": _, ok := uploadMetricResults[value]; return ok
  case "problem_code": _, ok := uploadMetricProblemCodes[value]; return ok
  case "state": _, ok := uploadMetricStates[value]; return ok
  default: return false
  }
}
`);
  await writeFileAt(root, "services/core/internal/observability/observability_test.go", `package observability

func TestV2029UploadMetricRecorderRejectsUnsafeOrUnboundedLabels(t *testing.T) {
  if err := RecordUploadMetric("upload_requests_total", map[string]string{"upload_id": "11111111-1111-4111-8111-111111111111"}); err == nil { t.Fatal("upload_id label accepted") }
  if err := RecordUploadMetric("upload_requests_total", map[string]string{"env": "ClamAV-1.4.3"}); err == nil { t.Fatal("unbounded environment accepted") }
  if err := RecordUploadMetric("upload_scan_transitions_total", map[string]string{"state": "customer-controlled-state"}); err == nil { t.Fatal("unbounded state accepted") }
  if err := RecordUploadMetric("upload_finalize_rejections_total", map[string]string{"problem_code": "customer@example.com"}); err == nil { t.Fatal("unbounded problem code accepted") }
}
func TestV2029UploadGaugeRecorderRejectsInvalidValues(t *testing.T) { if err := RecordUploadGauge("upload_emergency_pause_active", map[string]string{"env": "test"}, 2); err == nil { t.Fatal("binary upload gauge accepted value above one") } }
func TestV2029UploadTelemetryScrubberRejectsPrivateProviderAndContentData(t *testing.T) { if err := ValidateUploadTelemetryFields(map[string]string{"scanner reply": "ClamAV 1.4.3"}); err == nil { t.Fatal("scanner reply ClamAV 1.4.3 accepted") } }
`);
}

async function writeV2004ObservabilityFixture(root, options = {}) {
  const dashboards = [
    ["infra/observability/storefront-api-health-dashboard.grafana.json", "Storefront API Health", ["Request rate", "p95 latency", "p99 latency", "Status classes", "Top stable error codes"], "storefront_api_http_requests_total"],
    ["infra/observability/storefront-api-tenant-isolation-dashboard.grafana.json", "Storefront API Tenant Isolation", ["RLS denials", "Tenant scope mismatches", "Object authorization denials"], "storefront_api_rls_denials_total"],
    ["infra/observability/storefront-api-idempotency-dashboard.grafana.json", "Storefront API Idempotency", ["Replay rate", "In-progress conflicts", "Key reuse conflicts", "Long-running in-progress rows"], "storefront_api_idempotency_replays_total"],
    ["infra/observability/storefront-api-webhooks-dashboard.grafana.json", "Storefront API Webhooks", ["Receipt rate", "Signature failures", "Unresolved tenant mappings", "DLQ count"], "storefront_api_webhook_receipts_total"],
    ["infra/observability/storefront-api-audit-dashboard.grafana.json", "Storefront API Audit", ["Audit write latency", "Audit write failures", "High-risk event volume"], "storefront_api_audit_write_failures_total"],
    ["infra/observability/storefront-api-rate-limits-dashboard.grafana.json", "Storefront API Rate Limits", ["Route policy overages", "Rate-limit dependency health"], "storefront_api_rate_limited_total"],
    ["infra/observability/storefront-api-generated-client-dashboard.grafana.json", "Storefront API Generated Client Contract", ["OpenAPI drift", "Client generation status"], "storefront_api_generated_client_contract_drift_total"],
  ];
  for (const [path, title, panels, metric] of dashboards) {
    await writeJson(root, path, {
      title,
      panels: panels.map((panelTitle) => panel(panelTitle, `sum(rate(${metric}[5m]))`)),
    });
  }
  if (options.undeclaredMetricReference) {
    await writeJson(root, "infra/observability/storefront-api-health-dashboard.grafana.json", {
      title: "Storefront API Health",
      panels: [
        panel("Request rate", "sum(rate(storefront_api_customer_phone_total[5m]))"),
        panel("p95 latency", "histogram_quantile(0.95, sum(rate(storefront_api_http_request_duration_seconds_bucket[5m])) by (le, route, method, audience))"),
        panel("p99 latency", "histogram_quantile(0.99, sum(rate(storefront_api_http_request_duration_seconds_bucket[5m])) by (le, route, method, audience))"),
        panel("Status classes", "sum(increase(storefront_api_http_requests_total[15m])) by (status_class, audience)"),
        panel("Top stable error codes", "topk(10, sum(increase(storefront_api_http_requests_total{error_code!=\"none\"}[15m])) by (error_code, route, audience))"),
      ],
    });
  }

  await writeFileAt(root, "infra/observability/alerts/storefront-api-base.yml", v2004Alerts(options));
  await writeFileAt(root, "ops/runbooks/storefront-api-base.md", v2004Runbook());
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/staging-smoke.fixture.json", v2004StagingSmoke());
  await writeJson(root, "docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json", v2004RollbackDrill());

  const runtimeSource = options.descriptorOnlyRuntime
    ? `package observability

var storefrontMetricDescriptors = []string{
  "storefront_api_http_requests_total",
  "storefront_api_webhook_receipts_total",
}
var storefrontTraceDescriptors = []string{"api.ingress", "webhook.receipt"}
`
    : `package observability

func RecordStorefrontMetric(name string, labels map[string]string) {
  _ = []string{
    "storefront_api_http_requests_total",
    "storefront_api_http_request_duration_seconds_bucket",
    "storefront_api_idempotency_replays_total",
    "storefront_api_idempotency_conflicts_total",
    "storefront_api_rls_denials_total",
    "storefront_api_authz_denials_total",
    "storefront_api_rate_limited_total",
    "storefront_api_webhook_receipts_total",
    "storefront_api_webhook_tenant_resolution_seconds_bucket",
    "storefront_api_audit_write_failures_total",
    "storefront_api_generated_client_contract_drift_total",
    "storefront_api_rate_limit_policy_sync_total",
    "storefront_api_openapi_access_total",
    "storefront_api_rls_force_enabled",
    "storefront_api_webhook_receipt_age_seconds",
    "storefront_api_idempotency_in_progress_age_seconds",
    "storefront_api_rate_limit_dependency_up",
    "storefront_api_audit_write_duration_seconds_bucket",
    "storefront_api_audit_events_total",
  }
  _ = labels["route"]
}

func RecordStorefrontGauge(name string, labels map[string]string, value float64) {}
func RecordStorefrontHistogram(name string, labels map[string]string, value float64) {}
func StorefrontPrometheusMetricText() string { return "storefront_api_http_requests_total 1" }
`;
  await writeFileAt(root, "services/core/internal/observability/metrics.go", runtimeSource);
  await writeFileAt(root, "services/core/internal/observability/logging.go", options.descriptorOnlyRuntime
    ? "package observability\nvar requiredLogFields = []string{\"request_id\", \"trace_id\", \"operation_id\"}\n"
    : "package observability\nfunc RecordStorefrontLog(fields map[string]string) error { return nil }\nfunc ValidateRequestLogFields(fields map[string]string) error { return nil }\nfunc ScrubLogFields(fields map[string]string) map[string]string { return fields }\nfunc StorefrontRequestLogFields() []string { return []string{\"request_id\", \"trace_id\", \"route_pattern\", \"operation_id\", \"tenant_id_hash\", \"actor_id_hash\", \"error_code\", \"latency_ms\", \"idempotency_scope\", \"idempotency_key_hash\", \"rate_limit_policy\", \"audit_event\"} }\n");
  await writeFileAt(root, "services/core/internal/observability/tracing.go", options.descriptorOnlyRuntime
    ? "package observability\nvar requiredSpans = []string{\"api.ingress\", \"webhook.receipt\", \"worker.unit\"}\n"
    : "package observability\nfunc RecordRuntimeTraceSpan(traceparent string, name string, attributes map[string]string) { _ = traceparent }\nfunc StartStorefrontSpan(name string) string { _ = []string{\"api.ingress\", \"api.schema_validate\", \"api.authn\", \"api.tenant_context\", \"api.authz\", \"api.idempotency\", \"db.transaction\", \"db.rls_query\", \"api.audit_write\", \"api.response\", \"webhook.receipt\", \"webhook.tenant_map\", \"worker.unit\"}; return \"traceparent:\" + name }\n");
  await writeFileAt(root, "services/core/internal/observability/observability_test.go", "package observability\n");
  if (options.productionRuntimeCallsites) {
    await writeFileAt(root, "services/core/internal/ratelimit/middleware.go", `package ratelimit

import "services/core/internal/observability"

func runtimeCallsites() {
  _ = observability.RecordStorefrontMetric("storefront_api_http_requests_total", map[string]string{})
  _ = observability.RecordStorefrontHistogram("storefront_api_http_request_duration_seconds_bucket", map[string]string{}, 0.1)
  _ = observability.RecordStorefrontMetric("storefront_api_idempotency_replays_total", map[string]string{})
  _ = observability.RecordStorefrontMetric("storefront_api_idempotency_conflicts_total", map[string]string{})
  _ = observability.RecordStorefrontMetric("storefront_api_rls_denials_total", map[string]string{})
  _ = observability.RecordStorefrontMetric("storefront_api_authz_denials_total", map[string]string{})
  _ = observability.RecordStorefrontMetric("storefront_api_rate_limited_total", map[string]string{})
  _ = observability.RecordStorefrontMetric("storefront_api_webhook_receipts_total", map[string]string{})
  _ = observability.RecordStorefrontHistogram("storefront_api_webhook_tenant_resolution_seconds_bucket", map[string]string{}, 0.1)
  _ = observability.RecordStorefrontMetric("storefront_api_audit_write_failures_total", map[string]string{})
  _ = observability.RecordStorefrontMetric("storefront_api_generated_client_contract_drift_total", map[string]string{})
  _ = observability.RecordStorefrontMetric("storefront_api_rate_limit_policy_sync_total", map[string]string{})
  _ = observability.RecordStorefrontMetric("storefront_api_openapi_access_total", map[string]string{})
  _ = observability.RecordStorefrontGauge("storefront_api_rls_force_enabled", map[string]string{}, 1)
  _ = observability.RecordStorefrontGauge("storefront_api_webhook_receipt_age_seconds", map[string]string{}, 1)
  _ = observability.RecordStorefrontGauge("storefront_api_idempotency_in_progress_age_seconds", map[string]string{}, 1)
  _ = observability.RecordStorefrontGauge("storefront_api_rate_limit_dependency_up", map[string]string{}, 1)
  _ = observability.RecordStorefrontHistogram("storefront_api_audit_write_duration_seconds_bucket", map[string]string{}, 0.1)
  _ = observability.RecordStorefrontMetric("storefront_api_audit_events_total", map[string]string{})
  _ = observability.RecordStorefrontLog(map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "api.ingress", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "api.schema_validate", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "api.authn", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "api.tenant_context", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "api.authz", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "api.idempotency", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "db.transaction", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "db.rls_query", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "api.audit_write", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "api.response", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "webhook.receipt", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "webhook.tenant_map", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
  observability.RecordRuntimeTraceSpan("00-11111111111111111111111111111111-1111111111111111-01", "worker.unit", map[string]string{"request_id": "11111111-1111-4111-8111-111111111111"})
}
`);
  }
}

async function writeJson(root, path, value) {
  await writeFileAt(root, path, `${JSON.stringify(value, null, 2)}\n`);
}

async function writeFileAt(root, path, content) {
  await mkdir(join(root, path, ".."), { recursive: true });
  await writeFile(join(root, path), content);
}

async function writeV2024RuntimeMetricProof(root) {
  const metrics = [
    ["catalog_checkout_snapshot_rejections_total", "reason_code"],
    ["catalog_import_apply_failures_total", "reason_code"],
    ["catalog_mrp_violation_total", "reason_code"],
    ["catalog_quantity_precision_rejections_total", "reason_code"],
    ["catalog_rls_denied_total", "reason_code"],
    ["catalog_visibility_actions_total", "action", "outcome", "reason_code"],
    ["catalog_visibility_audit_failures_total", "reason_code"],
  ];
  await writeFileAt(root, "services/core/internal/observability/metrics.go", metrics
    .map(([name, ...labels]) => `{Name: "${name}", Labels: []string{${labels.map((label) => `"${label}"`).join(", ")}}}`)
    .join("\n"));
  await writeFileAt(root, "services/core/internal/observability/storefront_runtime.go", `
func RecordStorefrontMetric(name string, labels map[string]string) error { return nil }
var catalogMetricReasonCodes = setOf("guard_snapshot_unavailable", "security_boundary_invariant_failed", "checkout_revalidation_required")
`);
  await writeFileAt(root, "services/core/internal/catalog/runtime_metrics.go", metrics
    .map(([name]) => `observability.RecordStorefrontMetric("${name}", map[string]string{})`)
    .join("\n"));
}

function validV2032MetricsFixture() {
  return [
    'source_truth_guardrail_check_total{guardrail_code="guardrail.source_file_not_checkout_authority",result="blocked",source_spec="V2-029",env="test"} 1',
    'source_truth_guardrail_block_total{guardrail_code="guardrail.source_file_not_checkout_authority",result="blocked",source_spec="V2-029",env="test"} 1',
    'source_truth_import_pause_active{env="test"} 0',
    'source_truth_diagnostics_read_total{result="passed",env="test"} 1',
    "",
  ].join("\n");
}

function v2004Alerts(options = {}) {
  const webhookExpr = options.weakWebhookAlert
    ? 'max(storefront_api_webhook_receipt_age_seconds{state=~"tenant_unresolved|dead_lettered",route_class=~"money|support|provider"}) by (provider, state) > 900'
    : 'max(storefront_api_webhook_receipt_age_seconds{state="tenant_unresolved",error_code="webhook.tenant_unresolved",resolution_state="unresolved",duplicate="false",route_class=~"money|support|provider"}) by (provider, state, error_code) > 900 or max(storefront_api_webhook_receipt_age_seconds{state="dead_lettered",route_class=~"money|support|provider"}) by (provider, state) > 900';
  const alerts = [
    ["StorefrontAPIAuditWriteFailuresP0", "sum(increase(storefront_api_audit_write_failures_total[5m])) > 0"],
    ["StorefrontAPIRLSForceDisabledP0", "min(storefront_api_rls_force_enabled) by (table) == 0"],
    ["StorefrontAPIGeneratedClientDriftP0", "sum(increase(storefront_api_generated_client_contract_drift_total[5m])) > 0"],
    ["StorefrontAPIHighFiveXXRateP1", "sum(rate(storefront_api_http_requests_total{status_class=\"5xx\"}[5m])) > 0.01"],
    ["StorefrontAPIWebhookUnresolvedOrDLQP1", webhookExpr],
    ["StorefrontAPIIdempotencyInProgressSlaP1", "max(storefront_api_idempotency_in_progress_age_seconds) by (scope) > 300"],
    ["StorefrontAPIRateLimitDependencyDegradedP2", "min(storefront_api_rate_limit_dependency_up{traffic_class=\"low_risk_read\"}) == 0"],
  ];
  return `groups:
  - name: storefront-api-base.v2-004
    rules:
${alerts.map(([name, expr]) => `      - alert: ${name}
        expr: ${expr}
        for: 5m
        labels:
          severity: P1
          owner: SRE
          service: core
          spec: V2-004
        annotations:
          runbook: ops/runbooks/storefront-api-base.md
          dashboard: infra/observability/storefront-api-webhooks-dashboard.grafana.json
`).join("")}`;
}

function v2004Runbook() {
  const sections = [
    "StorefrontAPIAuditWriteFailuresP0",
    "StorefrontAPIRLSForceDisabledP0",
    "StorefrontAPIGeneratedClientDriftP0",
    "StorefrontAPIHighFiveXXRateP1",
    "StorefrontAPIWebhookUnresolvedOrDLQP1",
    "StorefrontAPIIdempotencyInProgressSlaP1",
    "StorefrontAPIRateLimitDependencyDegradedP2",
  ];
  return `# Storefront API Base Runbook

Support can search by request_id and provider plus provider event id.
Support cannot search by raw bearer token, raw webhook body, OTP, or unmasked payment identifier.

${sections.map((name) => `## ${name}
Owner team: SRE
Paging severity: P1
Dashboard: infra/observability/storefront-api-webhooks-dashboard.grafana.json
Query: see alert export
First five triage checks: check service, route, provider, request id, and recent deploy.
Rollback/disable decision tree: disable affected route or provider dispatch only.
Preserved evidence tables: api_audit_log, idempotency_record, api_webhook_receipt, api_rate_limit_policy
Customer/support communication owner: incident commander
Post-incident audit-retention note: retain staging drill artifacts.
`).join("\n")}`;
}

function v2004StagingSmoke() {
  return {
    schema_version: "v2-004.observability-smoke.v1",
    spec_id: "V2-004",
    window: "v2-004-staging-candidate-001",
    environment: "staging",
    evidence_source: "staging_observability_export",
    export_id: "export_v2_004_observability_001",
    source_system_id: "grafana-prometheus-staging",
    captured_at: "2026-07-01T00:00:00.000Z",
    privacy_classification: "internal_operational",
    smoke_checks: [
      "health",
      "readiness_failure_injection",
      "rls_denial",
      "safe_read",
      "idempotent_mutation_fixture",
      "hidden_object_denial_with_audit",
      "provider_signature_webhook",
      "tenant_unresolved_webhook",
      "rate_limit_429",
      "generated_client_call",
      "openapi_exposure_matrix",
      "dashboard_proof",
      "alert_drill",
      "rollback_drill",
    ].map((name) => ({ name, status: "pass", source: "staging_observability_export", query_results: [stagingQueryResult(name, "sum(rate(storefront_api_http_requests_total[5m]))")], artifacts: ["infra/observability/storefront-api-health-dashboard.grafana.json"] })),
  };
}

function v2004RollbackDrill() {
  return {
    schema_version: "v2-004.rollback-drill.v1",
    spec_id: "V2-004",
    window: "v2-004-staging-candidate-001",
    environment: "staging",
    evidence_source: "staging_rollback_drill_export",
    drill_execution_id: "drill_v2_004_rollback_001",
    source_system_id: "zapna-staging-smoke-runner",
    operator_role: "role:sre_oncall",
    executed_at: "2026-07-01T00:00:00.000Z",
    privacy_classification: "internal_operational",
    controls: [
      "api.route_registration.enabled_operation_ids",
      "api.generated_client.publication_state",
      "api.openapi.exposure_policy",
      "api.rate_limit_policy_version",
      "api.webhook_dispatch_enabled.razorpay",
    ].map((control) => ({ control, status: "pass", drill_execution_id: "drill_v2_004_rollback_001", artifacts: ["docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json"] })),
    preserved_evidence_tables: ["api_audit_log", "idempotency_record", "api_webhook_receipt", "api_rate_limit_policy"],
  };
}

async function writeV2026ObservabilityFixture(root, options = {}) {
  await mkdir(join(root, "services/core/migrations"), { recursive: true });
  await mkdir(join(root, "services/core/internal/authstepup"), { recursive: true });
  await mkdir(join(root, "services/core/internal/observability"), { recursive: true });
  await mkdir(join(root, "services/core/internal/apiversioning"), { recursive: true });
  await mkdir(join(root, "docs/plans/V2-026"), { recursive: true });
  await mkdir(join(root, "specs"), { recursive: true });
  await writeFile(join(root, "docs/plans/V2-026/V2-026-22-observability-alerts-runbooks-rollout.md"), "# V2-026 Observability Alerts Runbooks Rollout\n");
  await writeFile(join(root, "services/core/migrations/202606290057_v2_026_auth_security_event_audit.sql"), `
    CREATE TABLE IF NOT EXISTS auth_security_event (
      event_id UUID PRIMARY KEY,
      schema_version TEXT NOT NULL,
      event_name TEXT NOT NULL,
      tenant_id UUID,
      request_id UUID NOT NULL,
      result TEXT NOT NULL,
      reason_code TEXT NOT NULL,
      risk_level TEXT NOT NULL,
      safe_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      CONSTRAINT auth_security_event_schema_version_check CHECK (schema_version = 'auth-security-event-v1'),
      CONSTRAINT auth_security_event_name_check CHECK (event_name IN ('auth.otp.requested', 'auth.otp.verified', 'auth.otp.failed', 'auth.identity_adapter.accepted', 'auth.identity_adapter.denied', 'auth.identity_adapter.reconciled', 'auth.step_up.challenge_created', 'auth.step_up.proof_verified', 'auth.step_up.denied', 'auth.step_up.consumed', 'auth.two_person.requested', 'auth.two_person.approved', 'auth.support_recovery.opened', 'auth.support_recovery.executed', 'auth.support_recovery.rolled_back', 'auth.raw_phone_accessed', 'auth.registry.changed'))
    );
    CREATE OR REPLACE FUNCTION auth_security_event_safe_payload_is_safe(payload JSONB)
    RETURNS BOOLEAN AS $$ SELECT jsonb_typeof(payload) = 'object' $$ LANGUAGE sql IMMUTABLE;
    ALTER TABLE auth_security_event ADD CONSTRAINT auth_security_event_safe_payload_safe_check CHECK (auth_security_event_safe_payload_is_safe(safe_payload));
    CREATE TRIGGER auth_security_event_append_only BEFORE UPDATE OR DELETE ON auth_security_event FOR EACH ROW EXECUTE FUNCTION prevent_auth_security_event_mutation();
    ALTER TABLE auth_security_event FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_security_event_tenant_isolation ON auth_security_event USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
  `);
  await writeFile(join(root, "services/core/migrations/202606290058_v2_026_auth_security_event_safe_payload_repair.sql"), `
    CREATE OR REPLACE FUNCTION auth_security_event_safe_payload_is_safe(payload JSONB)
    RETURNS BOOLEAN AS $$ SELECT auth_security_event_payload_key_is_safe('provider_payload') AND auth_security_event_payload_key_is_safe('providerpayload') AND auth_security_event_payload_key_is_safe('webauthn') AND auth_security_event_payload_key_is_safe('totp') AND auth_security_event_payload_text_is_safe('Bearer token') $$ LANGUAGE sql IMMUTABLE;
    ALTER TABLE auth_security_event ADD CONSTRAINT auth_security_event_safe_payload_safe_check CHECK (auth_security_event_safe_payload_is_safe(safe_payload));
  `);
  await writeFile(join(root, "services/core/internal/authstepup/security_event.go"), `
    package authstepup
    const (
      EventAuthOTPRequested = "auth.otp.requested"
      EventAuthOTPVerified = "auth.otp.verified"
      EventAuthOTPFailed = "auth.otp.failed"
      EventAuthIdentityAdapterAccepted = "auth.identity_adapter.accepted"
      EventAuthIdentityAdapterDenied = "auth.identity_adapter.denied"
      EventAuthIdentityAdapterReconciled = "auth.identity_adapter.reconciled"
      EventAuthStepUpChallengeCreated = "auth.step_up.challenge_created"
      EventAuthStepUpProofVerified = "auth.step_up.proof_verified"
      EventAuthStepUpDenied = "auth.step_up.denied"
      EventAuthStepUpConsumed = "auth.step_up.consumed"
      EventAuthTwoPersonRequested = "auth.two_person.requested"
      EventAuthTwoPersonApproved = "auth.two_person.approved"
      EventAuthSupportRecoveryOpened = "auth.support_recovery.opened"
      EventAuthSupportRecoveryExecuted = "auth.support_recovery.executed"
      EventAuthSupportRecoveryRolledBack = "auth.support_recovery.rolled_back"
      EventAuthRawPhoneAccessed = "auth.raw_phone_accessed"
      EventAuthRegistryChanged = "auth.registry.changed"
    )
  `);
  await writeV2026RuntimeTelemetryFixture(root, options);
  await writeV2026FeatureFlagRegistry(root, options);
  await writeV2026LatencyEvidence(root);
  await writeV2026Plan22Artifacts(root, options);
}

async function writeV2026RuntimeTelemetryFixture(root, options = {}) {
  const authMetrics = [
    "auth_proof_send_total",
    "auth_proof_handoff_total",
    "auth_proof_provider_latency_seconds",
    "auth_number_intelligence_check_total",
    "auth_rate_limit_denied_total",
    "auth_rate_limit_postgres_fallback_active",
    "auth_identity_adapter_context_total",
    "auth_identity_adapter_latency_seconds",
    "auth_kratos_session_evidence_total",
    "auth_step_up_challenge_total",
    "auth_step_up_token_consume_total",
    "auth_step_up_denied_total",
    "auth_step_up_unregistered_route_consume_success_total",
    "auth_device_risk_decision_total",
    "auth_audit_write_failure_total",
    "auth_two_person_approval_total",
    "auth_support_recovery_total",
    "auth_support_recovery_two_person_violation_total",
    "auth_raw_phone_access_total",
  ].filter((metric) => metric !== options.omitRuntimeMetric);
  await writeFile(join(root, "services/core/internal/observability/auth_runtime.go"), `
    package observability
    func RecordAuthMetric(name string, labels map[string]string) error { return nil }
    func RecordAuthGauge(name string, labels map[string]string, value float64) error { return nil }
    func RecordAuthHistogram(name string, labels map[string]string, value float64) error { return nil }
    func runtimeAuthFixture() {
${authMetrics.map((metric) => `      _ = RecordAuthMetric("${metric}", map[string]string{})`).join("\n")}
    }
  `);
  await writeFile(join(root, "services/core/internal/observability/auth_exporter.go"), `
    package observability
    type AuthOperationalTelemetryExporter interface{}
    type OpenTelemetryAuthOperationalTelemetryExporter struct{}
    var _ = "go.opentelemetry.io/otel"
    var _ = "traceparent"
    var _ = "TraceContext{}.Extract"
    func exportAuthLog(fields map[string]string) {}
    func exportAuthSpan(span RuntimeTraceSpan) {}
  `);
  await writeFile(join(root, "services/core/internal/authstepup/telemetry.go"), `
    package authstepup
    func RecordAuthTelemetryEvent() {}
    func runtimeSpanFixture() {
      _ = "auth.otp.send"
      _ = "auth.number_intelligence.check"
      _ = "auth.otp.dispatch.enqueue"
      _ = "auth.otp.verify"
      _ = "auth.identity_adapter.validate"
      _ = "auth.identity_adapter.context"
      _ = "auth.step_up.challenge.create"
      _ = "auth.step_up.proof.verify"
      _ = "auth.step_up.token.issue"
      _ = "auth.step_up.token.consume"
      _ = "auth.audit.write"
    }
  `);
  await writeFile(join(root, "services/core/internal/apiversioning/prometheus.go"), `
    package apiversioning
    func prometheusFixture() string {
      for _, sample := range observability.AuthMetricSamples() { _ = sample }
      return "AuthMetricSamples"
    }
  `);
}

async function writeV2026FeatureFlagRegistry(root, options = {}) {
  const flags = [
    "auth_kratos_identity_adapter_v1",
    "auth_proof_send_policy_v1",
    "auth_number_intelligence_fail_closed_v1",
    "auth_postgres_rate_limit_fallback_v1",
    "auth_route_diff_gates_v1",
    "auth_step_up_shadow_v1",
    "auth_step_up_enforce_staff_v1",
    "auth_support_recovery_case_v1",
    "auth_step_up_enforce_pilot_tenant_v1",
    "auth_step_up_enforce_all_tenants_v1",
  ].filter((flag) => flag !== options.omitRegistryFlag);
  await writeFile(join(root, "specs/_feature_flag_registry.md"), `# Feature Flag Registry

| Flag key | Owner spec | Default / rollout state | Implementation status |
|---|---|---|---|
${flags.map((flag) => `| ${flag} | V2-026 | default off; disabled until owning rollout evidence passes; no bypass flag exists | ready_for_immediate_implementation |`).join("\n")}
`);
}

async function writeV2026LatencyEvidence(root, overrides = {}) {
  await mkdir(join(root, "docs/release/production-readiness/v2-026/evidence"), { recursive: true });
  await writeFile(join(root, "docs/release/production-readiness/v2-026/evidence/step-up-challenge-latency.v2-026-staging-candidate-001.json"), JSON.stringify({
    schema_version: "v2-026.step-up-challenge-latency.v1",
    spec_id: "V2-026",
    environment: "staging",
    window: "v2-026-staging-candidate-001",
    metric_name: "auth.step_up.challenge_create.latency_ms",
    excludes_proof_provider_latency: true,
    sample_count: 250,
    p95_ms: 184,
    query_results: [
      {
        query_id: "v2_026_step_up_challenge_create_latency_p95_5m",
        sample_count: 250,
        p95_ms: 184,
      },
    ],
    ...overrides,
  }, null, 2));
}

async function writeV2026Plan22Artifacts(root, options = {}) {
  await mkdir(join(root, "infra/observability/alerts"), { recursive: true });
  await mkdir(join(root, "ops/runbooks"), { recursive: true });
  await mkdir(join(root, "docs/release/production-readiness/v2-026/evidence"), { recursive: true });

  const panels = [
    panel("Provider health", "sum(rate(auth_proof_provider_latency_seconds_count[5m])) by (provider, operation, outcome)"),
    panel("Number-intelligence circuit state", "sum(rate(auth_number_intelligence_check_total[5m])) by (provider, outcome, risk_state)"),
    panel("Proof send and handoff outcomes", "sum(rate(auth_proof_send_total[5m])) by (purpose, channel, outcome, risk_decision) or sum(rate(auth_proof_handoff_total[5m])) by (purpose, outcome, assurance_level)"),
    panel("Kratos denials", "sum(rate(auth_identity_adapter_context_total{reason_code=\"kratos_unavailable\"}[5m])) by (actor_type, outcome, reason_code) or sum(rate(auth_kratos_session_evidence_total[5m])) by (outcome, assurance_level) or histogram_quantile(0.95, sum(rate(auth_identity_adapter_latency_seconds_bucket[5m])) by (le, outcome))"),
    panel("Assurance downgrades", "sum(rate(auth_identity_adapter_context_total{reason_code=\"assurance_downgraded\"}[5m])) by (actor_type, outcome, reason_code)"),
    panel("Ambiguous identity mappings", "sum(rate(auth_identity_adapter_context_total{reason_code=\"identity_ambiguous\"}[5m])) by (actor_type, outcome, reason_code)"),
    panel("Step-up challenge funnel", "sum(rate(auth_step_up_challenge_total[5m])) by (action_key, outcome, proof_policy) or sum(rate(auth_step_up_token_consume_total[5m])) by (action_key, outcome)"),
    panel("Denial reasons", "sum(rate(auth_step_up_denied_total[5m])) by (action_key, reason_code)"),
    panel("Device risk locks", "sum(rate(auth_device_risk_decision_total[5m])) by (client_surface, risk_level, decision)"),
    panel("Provider fail-closed counts", "sum(rate(auth_proof_send_total{outcome=\"provider_unavailable\"}[5m])) by (purpose, channel, outcome, risk_decision)"),
    panel("Exact rate-limit bucket spikes", "sum(rate(auth_rate_limit_denied_total[5m])) by (bucket, purpose)"),
    panel("Redis fallback and fail-closed state", "max(auth_rate_limit_postgres_fallback_active) by (bucket, purpose) or sum(rate(auth_rate_limit_denied_total{bucket=\"fail_closed\"}[5m])) by (bucket, purpose)"),
    panel("Route drift gate status", "sum(increase(api_version_registry_mismatch_total[5m])) by (environment, mismatch_type) or sum(increase(auth_step_up_unregistered_route_consume_success_total[5m]))"),
    panel("Two-person approval aging", "sum(rate(auth_two_person_approval_total[5m])) by (action_key, outcome, reason_code)"),
    panel("Support recovery cases", "sum(rate(auth_support_recovery_total[5m])) by (outcome, reason_code)"),
    panel("Support recovery two-person violations", "sum(rate(auth_support_recovery_two_person_violation_total[5m])) by (reason_code)"),
    panel("Raw-phone access counts", "sum(rate(auth_raw_phone_access_total[5m])) by (purpose, producer)"),
    panel("Client step-up failure reasons", "sum(rate(auth_step_up_denied_total[5m])) by (action_key, reason_code)"),
    panel("Audit write failures", "sum(rate(auth_audit_write_failure_total[5m])) by (operation)"),
  ].filter((item) => item.title !== options.omitPlan22Panel);
  await writeFile(join(root, "infra/observability/auth-step-up-dashboard.grafana.json"), JSON.stringify({
    title: "Auth Step-Up Hardening",
    panels,
  }, null, 2));

  const alertRules = (options.wrongAlertThresholds ? [
    authAlert("AuthAuditWriteFailureP0", "P0", "sum(increase(auth_audit_write_failure_total[5m])) > 0", "5m"),
    authAlert("AuthIdentityAmbiguousP0", "P0", "sum(increase(auth_identity_adapter_context_total{reason_code=\"identity_ambiguous\"}[5m])) > 0", "5m"),
    authAlert("AuthUnregisteredRouteConsumeSuccessP0", "P0", "sum(increase(api_version_registry_mismatch_total{mismatch_type=\"missing_auth_route\"}[5m])) > 0 and sum(increase(auth_step_up_token_consume_total{outcome=\"consumed\"}[5m])) > 0", "5m"),
    authAlert("AuthSupportRecoveryWithoutTwoPersonP0", "P0", "sum(increase(auth_support_recovery_total{outcome=\"executed\",reason_code!=\"two_person_required\"}[5m])) > 0", "5m"),
    authAlert("AuthProviderUnavailableRateP1", "P1", "sum(rate(auth_proof_send_total{outcome=\"provider_unavailable\"}[15m])) / clamp_min(sum(rate(auth_proof_send_total[15m])), 1) > 0.05", "5m"),
    authAlert("AuthNumberIntelligenceCircuitOpenP1", "P1", "sum(increase(auth_number_intelligence_check_total{risk_state=\"provider_unknown\"}[5m])) > 0", "5m"),
    authAlert("AuthKratosUnavailableRatioP1", "P1", "sum(rate(auth_identity_adapter_context_total{reason_code=\"kratos_unavailable\"}[10m])) / clamp_min(sum(rate(auth_identity_adapter_context_total[10m])), 1) > 0.02", "5m"),
    authAlert("AuthTargetMismatchSpikeP1", "P1", "sum(increase(auth_step_up_denied_total{reason_code=\"target_mismatch\"}[10m])) > 10", "10m"),
    authAlert("AuthNonceMismatchP1", "P1", "sum(increase(auth_step_up_denied_total{reason_code=\"nonce_mismatch\"}[10m])) > 5", "10m"),
    authAlert("AuthRedisFallbackFailClosedP1", "P1", "sum(increase(auth_rate_limit_denied_total{purpose=\"redis_unavailable\"}[5m])) > 0", "5m"),
    authAlert("AuthOTPRateLimitSpikeP2", "P2", "sum(increase(auth_rate_limit_denied_total{purpose=\"otp\"}[15m])) > 50", "15m"),
  ] : [
    authAlert("AuthAuditWriteFailureP0", "P0", "sum(increase(auth_audit_write_failure_total[1m])) > 0", "1m"),
    authAlert("AuthIdentityAmbiguousP0", "P0", "sum(increase(auth_identity_adapter_context_total{reason_code=\"identity_ambiguous\",actor_type=~\"platform_member|admin\"}[5m])) > 0", "5m"),
    authAlert("AuthUnregisteredRouteConsumeSuccessP0", "P0", options.uncorrelatedRouteDriftAlert
      ? "sum(increase(api_version_registry_mismatch_total{mismatch_type=~\"runtime_inventory_invalid|registry_db_unavailable|namespace_query_failed|route_version_query_failed|missing_namespace|missing_route_version|route_version_drift|registry_route_missing_runtime|openapi_route_missing_runtime_record|runtime_route_missing_openapi\"}[5m])) > 0 and sum(increase(auth_step_up_token_consume_total{outcome=\"consumed\"}[5m])) > 0"
      : "sum(increase(auth_step_up_unregistered_route_consume_success_total[5m])) > 0", "0m"),
    authAlert("AuthSupportRecoveryWithoutTwoPersonP0", "P0", "sum(increase(auth_support_recovery_two_person_violation_total[5m])) > 0", "0m"),
    authAlert("AuthProviderUnavailableRateP1", "P1", "(sum(rate(auth_proof_send_total{outcome=\"provider_unavailable\"}[5m])) + sum(rate(auth_number_intelligence_check_total{outcome=\"provider_unavailable\"}[5m]))) / clamp_min(sum(rate(auth_proof_send_total[5m])) + sum(rate(auth_number_intelligence_check_total[5m])), 1) > 0.05", "5m"),
    authAlert("AuthNumberIntelligenceCircuitOpenP1", "P1", "sum(increase(auth_number_intelligence_check_total{risk_state=\"provider_unknown\"}[10m])) > 0", "10m"),
    authAlert("AuthKratosUnavailableRatioP1", "P1", "sum(rate(auth_identity_adapter_context_total{reason_code=\"kratos_unavailable\"}[5m])) / clamp_min(sum(rate(auth_identity_adapter_context_total[5m])), 1) > 0.01", "5m"),
    authAlert("AuthTargetMismatchSpikeP1", "P1", "sum(increase(auth_step_up_denied_total{reason_code=\"target_mismatch\"}[10m])) > 3 * avg_over_time((sum(increase(auth_step_up_denied_total{reason_code=\"target_mismatch\"}[10m])))[7d:10m])", "10m"),
    authAlert("AuthNonceMismatchP1", "P1", "sum(increase(auth_step_up_denied_total{reason_code=\"nonce_mismatch\"}[10m])) > 5", "10m"),
    authAlert("AuthRedisFallbackFailClosedP1", "P1", "min_over_time(auth_rate_limit_postgres_fallback_active[10m]) > 0 or (sum(rate(auth_rate_limit_denied_total{bucket=\"fail_closed\"}[5m])) / clamp_min(sum(rate(auth_rate_limit_denied_total[5m])), 1) > 0.01)", "5m"),
    authAlert("AuthOTPRateLimitSpikeP2", "P2", "sum(increase(auth_rate_limit_denied_total{bucket=~\"auth\\\\.otp_send\\\\..*|auth\\\\.proof_verify_handoff\\\\..*\"}[1h])) > 3 * avg_over_time((sum(increase(auth_rate_limit_denied_total{bucket=~\"auth\\\\.otp_send\\\\..*|auth\\\\.proof_verify_handoff\\\\..*\"}[1h])))[7d:1h])", "1h"),
  ]).filter((rule) => !rule.includes(`alert: ${options.omitPlan22Alert}`));
  await writeFile(join(root, "infra/observability/alerts/auth-step-up-alerts.yml"), `groups:
  - name: auth-step-up.v2-026
    rules:
${alertRules.join("\n")}`);

  await writeFile(join(root, "ops/runbooks/auth-step-up-hardening.md"), runbookText());

  const flags = [
    "auth_kratos_identity_adapter_v1",
    "auth_proof_send_policy_v1",
    "auth_number_intelligence_fail_closed_v1",
    "auth_postgres_rate_limit_fallback_v1",
    "auth_route_diff_gates_v1",
    "auth_step_up_shadow_v1",
    "auth_step_up_enforce_staff_v1",
    "auth_support_recovery_case_v1",
    "auth_step_up_enforce_pilot_tenant_v1",
    "auth_step_up_enforce_all_tenants_v1",
  ].filter((flag) => flag !== options.omitRolloutFlag).map((flag) => ({
    flag_key: flag,
    production_default: "off",
    flag_value: "off",
    owner_approver: "Security/SRE release owner",
    approving_actor: options.omitRolloutApprovalFields ? "" : "role:security_release_owner",
    approved_at: options.omitRolloutPromotionProof ? "" : "2026-07-01T00:00:00.000Z",
    environment: options.omitRolloutPromotionProof ? "" : "staging",
    approval_gate: "V2-026 production readiness gate",
    rollback_command: options.omitRolloutApprovalFields ? "" : `set ${flag}=off and disable affected registry rows`,
    rollback_behavior: "disable entry points or registry rows; no bypass flag exists",
    bypasses_step_up: false,
    dashboard_checked: true,
    drill_result: "passed",
    evidence_artifact_ids: options.forgedRolloutArtifactIds ?? (options.omitRolloutPromotionProof ? [] : v2026RolloutEvidenceArtifacts(flag)),
    promotion_gates: options.omitRolloutPromotionProof ? [] : v2026RolloutPromotionGates(flag),
  }));
  await writeFile(join(root, "docs/release/production-readiness/v2-026/evidence/rollout-flags.fixture.json"), JSON.stringify({
    schema_version: "v2-026.rollout-flags.v1",
    spec_id: "V2-026",
    environment: "staging",
    privacy_classification: "internal_operational",
    evidence_source: "staging_rollout_flag_review",
    reviewed_at: "2026-07-01T00:00:00.000Z",
    flags,
  }, null, 2));

  await writeV2026Plan22EvidenceArtifacts(root, options);
  await writeFile(join(root, "docs/release/production-readiness/v2-026/evidence/rollback-drill.fixture.json"), JSON.stringify(validV2026RollbackFixture(options), null, 2));
}

async function writeV2026Plan22EvidenceArtifacts(root, options = {}) {
  const dir = join(root, "docs/release/production-readiness/v2-026/evidence/artifacts");
  await mkdir(dir, { recursive: true });
  for (const { action, actionKey } of v2026RollbackActions()) {
    const queryID = `rollback_${action.replaceAll(".", "_")}`;
    const name = `rollback-${safeFixtureSegment(action)}.json`;
    const query = options.invalidRollbackMetricQuery
      ? `sum(rate(auth_rollback_drill_total{action="${action}"}[5m]))`
      : v2026RollbackMetricQuery(actionKey);
    await writeFile(join(dir, name), JSON.stringify({
      schema_version: "v2-026.staging-export-artifact.v1",
      export_id: `export_${queryID}`,
      source: "staging_auth_rollback_drill",
      source_system_id: "grafana-prometheus-staging",
      captured_at: "2026-07-01T00:00:00.000Z",
      query_window: { start: "2026-07-01T00:00:00.000Z", end: "2026-07-01T00:05:00.000Z" },
      action,
      query_results: [stagingQueryResult(queryID, query)],
      observed_values: {
        no_downstream_mutation: true,
        audit_written: true,
        audit_events: 1,
        metric_written: true,
        metric_samples: 3,
        dashboard_checked: true,
        alert_rule_evaluated: true,
        support_dashboard_visible_within_minutes: 5,
        reenable_requires_same_approval_gate: true,
      },
      evidence_records: rollbackEvidenceRecords(action),
    }, null, 2));
  }
  await writeFile(
    join(root, "docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json"),
    JSON.stringify(validV2026ProviderOutageSmoke(), null, 2),
  );
  await writeFile(
    join(root, "docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json"),
    JSON.stringify(validV2026RollbackSmoke(options), null, 2),
  );
}

function stagingQueryResult(query_id, query) {
  return {
    query_id,
    source: "prometheus_staging",
    query,
    executed_at: "2026-07-01T00:04:30.000Z",
    data_points: 3,
  };
}

function rollbackEvidenceRecords(action) {
  return [
    evidenceRecord("no_downstream_mutation", true, "staging_database_audit"),
    evidenceRecord("audit_written", true, "staging_audit_log"),
    evidenceRecord("audit_events", 1, "staging_audit_log", "count"),
    evidenceRecord("metric_written", true, "prometheus_staging"),
    evidenceRecord("metric_samples", 3, "prometheus_staging", "count"),
    evidenceRecord("dashboard_checked", true, "grafana_staging"),
    evidenceRecord("alert_rule_evaluated", true, "alertmanager_staging"),
    evidenceRecord("support_dashboard_visible_within_minutes", 5, "support_dashboard_staging"),
    evidenceRecord("reenable_requires_same_approval_gate", true, "change_management_staging"),
  ].map((record) => ({ ...record, action }));
}

function evidenceRecord(assertion, value, source, valueKey = "value") {
  return {
    assertion,
    source,
    status: "pass",
    observed_at: "2026-07-01T00:04:30.000Z",
    [valueKey]: value,
  };
}

function authAlert(name, severity, expr, forValue = "5m") {
  return `      - alert: ${name}
        expr: ${expr}
        for: ${forValue}
        labels:
          severity: ${severity}
          service: core
          spec: V2-026
        annotations:
          dashboard: infra/observability/auth-step-up-dashboard.grafana.json
          runbook: ops/runbooks/auth-step-up-hardening.md`;
}

function runbookText() {
  return `# Auth Step-Up Hardening Runbook

${[
  "OTP provider outage",
  "Number-intelligence outage",
  "Kratos outage",
  "Assurance downgrade",
  "Ambiguous mapping",
  "Registry drift",
  "Audit writer outage",
  "Phone-risk false positive",
  "Support recovery rollback",
  "Two-person approval expiry",
  "Emergency action disable",
].map((heading) => `### ${heading}

Owner team: Security/SRE.
Dashboard: infra/observability/auth-step-up-dashboard.grafana.json.
Alerts: auth-step-up.v2-026 rules for this condition.
First checks: confirm request correlation, provider health, audit writes, and bounded reason codes.
Rollback: disable entry points or registry rows; never enable a bypass flag.
Evidence: preserve traces, metrics, audit rows, and staging drill artifacts.
Privacy: do not collect raw OTPs, bearer tokens, phone numbers, full IPs, provider payloads, private keys, or full addresses.
`).join("\n")}`;
}

function validV2026RollbackFixture(options = {}) {
  return {
    schema_version: "v2-026.rollback-drill.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    privacy_classification: "internal_operational",
    evidence_source: "staging_auth_rollback_drill",
    drill_execution_id: "drill_v2_026_rollback_001",
    executed_at: "2026-07-01T00:00:00.000Z",
    operator_role: "role:sre_oncall",
    disabled_action_behavior: v2026RollbackActions().map(({ action, actionKey }) => ({
      action,
      status: "pass",
      problem_code: "auth.step_up_action_disabled",
      no_downstream_mutation: true,
      audit_written: true,
      metric_written: true,
      support_dashboard_visible_within_minutes: 5,
      reenable_requires_same_approval_gate: true,
      staging_export_id: `export_rollback_${action.replaceAll(".", "_")}`,
      dashboard_checked: true,
      alert_rule_evaluated: true,
      query_results: [stagingQueryResult(
        `rollback_${action.replaceAll(".", "_")}`,
        options.invalidRollbackMetricQuery
          ? `sum(rate(auth_step_up_denied_total{action="${action}"}[5m]))`
          : v2026RollbackMetricQuery(actionKey),
      )],
      artifacts: [`docs/release/production-readiness/v2-026/evidence/artifacts/rollback-${safeFixtureSegment(action)}.json`],
    })),
  };
}

function v2026RollbackActions() {
  return [
    { action: "auth.account_delete", actionKey: "account_delete" },
    { action: "auth.payment_method_delete", actionKey: "payment_method_remove" },
    { action: "auth.payout_config_update", actionKey: "payout_config_change" },
  ];
}

function v2026RollbackMetricQuery(actionKey) {
  return `sum(rate(auth_step_up_denied_total{action_key="${actionKey}",reason_code="registry_disabled"}[5m]))`;
}

function v2026RolloutEvidenceArtifacts(flag) {
  return [
    "docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json",
    "docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json",
    "infra/observability/auth-step-up-dashboard.grafana.json",
  ];
}

function validV2026ProviderOutageSmoke() {
  const scenarios = v2026ProviderOutageComponents().map(({ component }) => ({
    component,
    status: "pass",
    fail_closed: true,
    no_downstream_mutation: true,
    audit_written: true,
    metric_written: true,
    problem_code: "auth.step_up_unavailable",
    artifacts: [`docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-${safeFixtureSegment(component)}.json`],
    staging_export_id: `export_provider_outage_${component}`,
    dashboard_checked: true,
    alert_rule_evaluated: true,
    query_results: [stagingQueryResult(`provider_outage_${component}`, v2026ProviderOutageMetricQuery(component))],
  }));
  return {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    mode: "auth-provider-outage",
    actor_role: "role:sre_oncall",
    request_id: "req_v2_026_provider_outage_001",
    result: "passed",
    checked_at: "2026-07-01T00:06:00.000Z",
    artifact_path: "docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json",
    artifacts: [
      "docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json",
      ...scenarios.flatMap((scenario) => scenario.artifacts),
    ],
    scenarios,
    checks: [
      { code: "V2-026-PROVIDER-OUTAGE-FIXTURE", status: "pass" },
      { code: "V2-026-PROVIDER-OUTAGE-PROVENANCE", status: "pass" },
      ...scenarios.map((scenario) => ({ code: `V2-026-PROVIDER-OUTAGE-${scenario.component}`, status: "pass" })),
    ],
  };
}

function validV2026RollbackSmoke(options = {}) {
  const fixture = validV2026RollbackFixture(options);
  return {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-026",
    window: "v2-026-staging-candidate-001",
    environment: "staging",
    mode: "auth-rollback",
    actor_role: "role:sre_oncall",
    request_id: "req_v2_026_rollback_001",
    result: "passed",
    checked_at: "2026-07-01T00:06:00.000Z",
    artifact_path: "docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json",
    artifacts: [
      "docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json",
      ...fixture.disabled_action_behavior.flatMap((row) => row.artifacts),
    ],
    disabled_action_behavior: fixture.disabled_action_behavior,
    checks: [
      { code: "V2-026-ROLLBACK-FIXTURE", status: "pass" },
      { code: "V2-026-ROLLBACK-PROVENANCE", status: "pass" },
      ...fixture.disabled_action_behavior.map((row) => ({ code: `V2-026-ROLLBACK-${row.action}`, status: "pass" })),
    ],
  };
}

function v2026ProviderOutageComponents() {
  return [
    { component: "otp_provider" },
    { component: "number_intelligence" },
    { component: "twilio_whatsapp" },
    { component: "kratos" },
    { component: "audit_writer" },
    { component: "redis" },
    { component: "kms" },
  ];
}

function v2026ProviderOutageMetricQuery(component) {
  const queries = {
    otp_provider: 'sum(rate(auth_proof_send_total{channel="sms",outcome="provider_unavailable"}[5m]))',
    number_intelligence: 'sum(rate(auth_number_intelligence_check_total{outcome="provider_unavailable"}[5m]))',
    twilio_whatsapp: 'sum(rate(auth_proof_send_total{channel="whatsapp",outcome="provider_unavailable"}[5m]))',
    kratos: 'sum(rate(auth_identity_adapter_context_total{reason_code="kratos_unavailable"}[5m]))',
    audit_writer: "sum(increase(auth_audit_write_failure_total[5m]))",
    redis: 'max_over_time(auth_rate_limit_postgres_fallback_active[10m]) or sum(rate(auth_rate_limit_denied_total{bucket="fail_closed"}[5m]))',
    kms: 'sum(rate(auth_step_up_denied_total{reason_code="kms_unavailable"}[5m]))',
  };
  return queries[component] ?? "";
}

function v2026RolloutPromotionGates(flag) {
  const gates = {
    auth_kratos_identity_adapter_v1: ["identity_adapter_context_green", "kratos_unavailable_alert_green", "dashboard_checked"],
    auth_proof_send_policy_v1: ["provider_drill_passed", "proof_send_dashboard_green", "audit_write_green"],
    auth_number_intelligence_fail_closed_v1: ["provider_drill_passed", "number_intelligence_dashboard_green", "fail_closed_alert_green"],
    auth_postgres_rate_limit_fallback_v1: ["redis_fallback_drill_passed", "rate_limit_bucket_dashboard_green", "fail_closed_alert_green"],
    auth_route_diff_gates_v1: ["route_diff_gate_clean_window", "unregistered_route_alert_green", "api_drift_gate_passed"],
    auth_step_up_shadow_v1: ["shadow_denial_rate_reviewed", "token_consume_dashboard_green", "support_ready"],
    auth_step_up_enforce_staff_v1: ["staff_capacity_drill_passed", "two_person_approval_ready", "support_ready"],
    auth_support_recovery_case_v1: ["support_recovery_runbook_drill_passed", "two_person_violation_alert_green", "support_ready"],
    auth_step_up_enforce_pilot_tenant_v1: ["pilot_stability_window_passed", "provider_drill_passed", "rollback_drill_passed"],
    auth_step_up_enforce_all_tenants_v1: ["all_tenant_stability_window_passed", "dashboard_alert_green", "rollback_drill_passed"],
  };
  return gates[flag] ?? [];
}

function safeFixtureSegment(value) {
  return value.replaceAll(".", "-").replaceAll("_", "-");
}

async function writeV2050ObservabilityFixture(root, options = {}) {
  await mkdir(join(root, "infra/observability/alerts"), { recursive: true });
  await mkdir(join(root, "docs/release/production-readiness/v2-050/evidence"), { recursive: true });
  await mkdir(join(root, "services/core/internal/observability"), { recursive: true });
  await mkdir(join(root, "services/core/internal/apiversioning"), { recursive: true });
  await mkdir(join(root, "services/core/internal/jobs"), { recursive: true });
  for (const path of [
    "services/core/internal/observability/metrics.go",
    "services/core/internal/observability/logging.go",
    "services/core/internal/observability/tracing.go",
    "services/core/internal/observability/observability_test.go",
    "services/core/internal/apiversioning/telemetry.go",
    "services/core/internal/apiversioning/sunset_gate.go",
    "services/core/internal/jobs/mobile_compatibility_aggregate.go",
    "services/core/internal/jobs/api_route_registry_reconcile.go",
    "services/core/internal/jobs/api_contract_snapshot_generate.go",
    "services/core/internal/jobs/api_deprecation_header_audit.go",
    "services/core/internal/jobs/mobile_policy_deadline_enforcer.go",
  ]) {
    await writeFile(join(root, path), "package fixture\n");
  }
  await writeFile(join(root, "infra/observability/api-versioning-dashboard.grafana.json"), JSON.stringify({
    title: "API Versioning Lifecycle and Mobile Compatibility",
    panels: [
      panel("Route lifecycle and traffic", "sum(rate(api_version_route_requests_total[5m])) by (route_pattern, method, route_status, client_surface)"),
      panel("Deprecated route migration progress", "sum(increase(api_version_deprecation_headers_total[1h])) by (route_pattern, method) or min(api_version_sunset_gate_pass) by (route_pattern, method, app, platform, gate_type)"),
      panel("Mobile active installs and decisions", "sum(mobile_active_installs) by (app, platform, native_version_bucket, runtime_version_bucket, api_client_version_bucket, channel) or min(api_version_active_mobile_telemetry_present{environment=\"production\"}) by (app, platform, environment) or sum(rate(api_client_compatibility_decisions_total[5m])) by (app, platform, decision, api_client_major, native_version_bucket)"),
      panel("Force-upgrade decision rate", "sum(rate(mobile_force_upgrade_responses_total[5m])) by (app, platform, reason_code)"),
      panel("EAS rollout health", "max(eas_update_rollout_error_rate) by (app, platform, channel, runtime_version, rollout_id) or sum(rate(api_version_eas_rollout_decisions_total[5m])) by (app, platform, channel, runtime_version, decision, to_state)"),
      panel("CI contract mismatch and breaking change history", "sum(increase(api_contract_breaking_change_detected_total[1d])) by (change_type)"),
      panel("Public meta endpoint latency", "histogram_quantile(0.95, sum(rate(version_policy_latency_ms_bucket[15m])) by (le, app, platform)) or histogram_quantile(0.95, sum(rate(api_version_route_inventory_latency_ms_bucket[15m])) by (le, endpoint))"),
      panel(
        "Sunset gate query window and suppressed state",
        options.omitSunsetDashboardContract
          ? "api_version_sunset_gate_pass"
          : "api_version_sunset_gate_pass or api_version_sunset_gate_query_window_start_timestamp_seconds or api_version_sunset_gate_query_window_end_timestamp_seconds or api_version_sunset_gate_rounded_active_installs",
      ),
    ],
  }));
  if (options.unsafeDashboardLabel) {
    const unsafe = JSON.parse(await (await import("node:fs/promises")).readFile(join(root, "infra/observability/api-versioning-dashboard.grafana.json"), "utf8"));
    unsafe.panels[0].targets[0].expr += " by (tenant_id)";
    await writeFile(join(root, "infra/observability/api-versioning-dashboard.grafana.json"), JSON.stringify(unsafe));
  }
  await writeFile(join(root, "infra/observability/alerts/api-versioning-alerts.yml"), `
groups:
  - name: api-versioning.v2-050
    rules:
      - alert: APIVersionRegistryMismatchP1
        expr: sum(increase(api_version_registry_mismatch_total{environment="production"}[5m])) > 0
        for: 5m
        labels: { severity: P1, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
      - alert: APIVersionDeprecatedRouteMissingHeadersP1
        expr: sum(increase(api_version_deprecation_header_audit_missing_total[1h])) > 0
        labels: { severity: P1, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
      - alert: APIVersionUnsupportedMobileClientShareP1
        expr: |
          (
            sum(rate(api_version_unsupported_route_requests_total[1h]))
            /
            clamp_min(sum(rate(api_version_route_requests_total{client_surface="mobile"}[1h])), 1)
          ) > 0.02
        for: 1h
        labels: { severity: P1, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
      - alert: APIVersionMobileTelemetryAbsentP1
        expr: min(api_version_active_mobile_telemetry_present{environment="production"}) by (app, platform, environment) == 0
        for: 30m
        labels: { severity: P1, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
      - alert: APIVersionForceUpgradeRateP0
        expr: |
          (
            sum(rate(mobile_force_upgrade_responses_total[5m]))
            /
            clamp_min(sum(rate(api_version_route_requests_total{client_surface="mobile"}[5m])), 1)
          ) > 0.20
        labels: { severity: P0, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
      - alert: APIVersionEASRolloutErrorRateP1
        expr: eas_update_rollout_error_rate > 0.001
        for: 10m
        labels: { severity: P1, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
      - alert: APIVersionPolicyLatencyP1
        expr: histogram_quantile(0.95, sum(rate(version_policy_latency_ms_bucket[15m])) by (le, app, platform)) > 500
        for: 15m
        labels: { severity: P1, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
      - alert: APIVersionRouteInventoryLatencyP1
        expr: histogram_quantile(0.95, sum(rate(api_version_route_inventory_latency_ms_bucket[15m])) by (le, endpoint)) > 300
        for: 15m
        labels: { severity: P1, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
      - alert: APIVersionCompatibilityDecisionUnavailableP0
        expr: min(api_version_compatibility_decision_service_up) == 0
        for: 5m
        labels: { severity: P0, spec: V2-050 }
        annotations: { dashboard: infra/observability/api-versioning-dashboard.grafana.json }
`);
  await writeFile(join(root, "docs/release/production-readiness/v2-050/evidence/sunset-gate.fixture.json"), JSON.stringify({
    schema_version: "v2-050.sunset-gate-evidence.v1",
    route_pattern: "/v1/customer/orders",
    method: "GET",
    query_window_start: "2026-06-15T00:00:00Z",
    query_window_end: "2026-06-29T00:00:00Z",
    consecutive_complete_utc_days: 14,
    pass: true,
    privacy_threshold_met: true,
    rounded_counts_only: true,
    dashboard_query_ids: ["dash-compatible-share", "dash-unsupported-share"],
  }));
  const smokeFixture = options.localOnlySmoke ? {
    schema_version: "v2-050.observability-smoke.v1",
    smoke_checks: [
      { name: "dashboard_proof", status: "pass", artifacts: ["infra/observability/api-versioning-dashboard.grafana.json"] },
      { name: "alert_drill", status: "pass", artifacts: ["infra/observability/alerts/api-versioning-alerts.yml"] },
      { name: "sunset_gate_fixture", status: "pass", artifacts: ["docs/release/production-readiness/v2-050/evidence/sunset-gate.fixture.json"] },
    ],
  } : {
    schema_version: "v2-050.observability-smoke.v1",
    spec_id: "V2-050",
    privacy_classification: "internal_operational",
    environment: "staging",
    window: "v2-050-staging-candidate-001",
    evidence_source: "staging_observability_export",
    export_id: "grafana-prometheus-export-v2-050-001",
    captured_at: "2026-06-29T00:15:00.000Z",
    smoke_checks: [
      {
        name: "dashboard_proof",
        status: "pass",
        source: "grafana",
        query_window: "2026-06-15T00:00:00Z/2026-06-29T00:00:00Z",
        query_results: [
          { query_id: "route-lifecycle", data_points: 12 },
          { query_id: "sunset-gate", data_points: 14 },
        ],
        artifacts: ["infra/observability/api-versioning-dashboard.grafana.json"],
      },
      {
        name: "alert_drill",
        status: "pass",
        source: "prometheus",
        query_results: [
          { query_id: "compatibility-service-up", data_points: 1 },
          { query_id: "active-mobile-telemetry-present", data_points: 1 },
        ],
        artifacts: ["infra/observability/alerts/api-versioning-alerts.yml"],
      },
      {
        name: "sunset_gate_fixture",
        status: "pass",
        source: "restricted_sunset_gate_export",
        query_results: [{ query_id: "persisted-sunset-evidence", data_points: 14 }],
        artifacts: ["docs/release/production-readiness/v2-050/evidence/sunset-gate.fixture.json"],
      },
      {
        name: "version_policy_latency_slo",
        status: "pass",
        source: "prometheus",
        query_results: [{ query_id: "version-policy-p95-ms", data_points: 12, p95_ms: 92, threshold_ms: 500 }],
        artifacts: ["infra/observability/api-versioning-dashboard.grafana.json", "infra/observability/alerts/api-versioning-alerts.yml"],
      },
      {
        name: "route_inventory_latency_slo",
        status: "pass",
        source: "prometheus",
        query_results: [{ query_id: "route-inventory-p95-ms", data_points: 12, p95_ms: 184, threshold_ms: 300 }],
        artifacts: ["infra/observability/api-versioning-dashboard.grafana.json", "infra/observability/alerts/api-versioning-alerts.yml"],
      },
      {
        name: "rollback_drill",
        status: "pass",
        source: "runbook_drill",
        drill_execution_id: "rollback-drill-v2-050-001",
        executed_at: "2026-06-29T00:30:00.000Z",
        artifacts: ["docs/release/production-readiness/v2-050/evidence/rollback-drill.fixture.json"],
      },
    ],
  };
  await writeFile(join(root, "docs/release/production-readiness/v2-050/evidence/observability-smoke.fixture.json"), JSON.stringify(smokeFixture));
  const controls = [
    "api.route_deprecation_rollback",
    "api.route_sunset_rollback",
    "api.mobile_policy_rollback",
    "api.force_upgrade_rollback",
    "api.eas_update_revert",
    "api.eas_update_republish",
    "api.eas_rollout_decision_rollback_evidence",
    "api.generated_client_rollback",
  ].filter((control) => control !== options.omitRollback);
  await writeFile(join(root, "docs/release/production-readiness/v2-050/evidence/rollback-drill.fixture.json"), JSON.stringify({
    schema_version: "v2-050.rollback-drill.v1",
    spec_id: "V2-050",
    privacy_classification: "internal_operational",
    environment: "staging",
    window: "v2-050-staging-candidate-001",
    evidence_source: "staging_rollback_drill_export",
    drill_execution_id: "rollback-drill-v2-050-001",
    executed_at: "2026-06-29T00:30:00.000Z",
    operator_role: "role:sre_oncall",
    controls: controls.map((control) => ({
      control,
      status: "pass",
      evidence_id: `${control}.fixture`,
      drill_execution_id: "rollback-drill-v2-050-001",
      executed_at: "2026-06-29T00:30:00.000Z",
      operator_role: "role:sre_oncall",
      runbook_step_id: `${control}.step`,
      artifacts: ["ops/runbooks/api-versioning.md"],
    })),
    preserved_evidence_tables: ["api_route_version", "api_audit_log", "api_compatibility_observation", "eas_rollout_decision"],
  }));
}

function panel(title, expr) {
  return { title, targets: [{ expr }] };
}
