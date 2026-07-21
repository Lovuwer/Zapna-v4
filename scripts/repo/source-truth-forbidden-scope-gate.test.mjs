import assert from "node:assert/strict";
import { execFile } from "node:child_process";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { promisify } from "node:util";
import { test } from "node:test";

const execFileAsync = promisify(execFile);
const gate = await import("./source-truth-forbidden-scope-gate.ts");
const guardrailGate = await import("./source-truth-guardrail-gate.ts");
const gateCliPath = resolve("scripts/repo/source-truth-forbidden-scope-gate.ts");

const livePosFixturePath = "scripts/repo/fixtures/v2-032/forbidden-live-pos-route.invalid.md";
const aiFixturePath = "scripts/repo/fixtures/v2-032/forbidden-ai-direct-publish.invalid.md";
const deferredFixturePath = "scripts/repo/fixtures/v2-032/deferred-phase2-reference.valid.md";
const checklistPath = "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md";

test("invalid and valid fixtures prove Slice 06 forbidden-scope behavior", async () => {
  const livePosText = await readFile(livePosFixturePath, "utf8");
  const livePosChecks = [
    ...gate.checkForbiddenScopeText(livePosFixturePath, livePosText),
    ...gate.checkObjectStorageReadinessText(livePosFixturePath, livePosText),
  ];

  assert.equal(
    livePosChecks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_pos_checkout_authority"),
    true,
    JSON.stringify(livePosChecks, null, 2),
  );
  assert.equal(
    livePosChecks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "public_erp_endpoints"),
    true,
    JSON.stringify(livePosChecks, null, 2),
  );

  const aiText = await readFile(aiFixturePath, "utf8");
  const aiChecks = [
    ...gate.checkForbiddenScopeText(aiFixturePath, aiText),
    ...gate.checkObjectStorageReadinessText(aiFixturePath, aiText),
  ];

  assert.equal(
    aiChecks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "ai_direct_publish"),
    true,
    JSON.stringify(aiChecks, null, 2),
  );
  assert.equal(
    aiChecks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-OBJECT-READINESS"),
    true,
    JSON.stringify(aiChecks, null, 2),
  );

  const deferredText = await readFile(deferredFixturePath, "utf8");
  const deferredChecks = [
    ...gate.checkForbiddenScopeText(deferredFixturePath, deferredText),
    ...gate.checkObjectStorageReadinessText(deferredFixturePath, deferredText),
    ...gate.checkLegacyByoERPText(deferredFixturePath, deferredText),
  ];

  assert.equal(deferredChecks.every((check) => check.status !== "fail"), true, JSON.stringify(deferredChecks, null, 2));
});

test("collector requires the Slice 06 scan surface, checklist, and package command", async () => {
  const checks = await gate.collectSourceTruthForbiddenScopeChecks(process.cwd(), "V2-032");
  const failures = checks.filter((check) => check.status === "fail");

  assert.equal(failures.length, 0, JSON.stringify(failures, null, 2));

  const surface = checks.find((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-SCAN-SURFACE");
  assert.ok(surface, "missing scan surface check");
  for (const group of ["docs", "routes", "migrations", "openapi", "generated_clients", "fixtures", "scripts", "release_evidence"]) {
    assert.equal(surface.metadata?.scan_groups?.includes(group), true, group);
  }
  for (const requiredPath of [
    "services/core/internal/httpserver/server.go",
    "services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql",
    "packages/api-contracts/openapi/core-service.v1.openapi.json",
    "packages/api-contracts/openapi/core.v1.json",
    "packages/api-client-ts/src/generated/core.ts",
    "scripts/repo/source-truth-guardrail-gate.ts",
    checklistPath,
  ]) {
    assert.equal(surface.paths.includes(requiredPath), true, requiredPath);
  }

  const checklist = checks.find((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-CHECKLIST");
  assert.equal(checklist?.status, "pass", JSON.stringify(checklist, null, 2));

  const pkg = JSON.parse(await readFile("package.json", "utf8"));
  assert.equal(pkg.scripts["source-truth:forbidden-scope"], "node --experimental-strip-types scripts/repo/source-truth-forbidden-scope-gate.ts");
});

test("collector rejects active forbidden route, legacy flag, and object-lock readiness claims", async () => {
  const root = join(tmpdir(), "zapna-source-truth-forbidden-scope-fail");
  await writeMinimalSlice06Repo(root);
  await writeFileAt(root, "services/core/internal/httpserver/server.go", "Phase 1 checkout may use live POS checkout authority through public ERP endpoints.\n");
  await writeFileAt(root, "services/core/internal/sourcetruth/flags.go", "const activeLegacyFlag = \"byo_erp.guardrail_checks.enabled\"\n");
  await writeFileAt(root, "docs/release/production-readiness/v2-032/object-readiness.md", "V2-032 production readiness approves WORM Object Lock, KMS, and sealed-download evidence for uploaded stock files.\n");

  const checks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-032");

  assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_pos_checkout_authority"), true, JSON.stringify(checks, null, 2));
  assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "public_erp_endpoints"), true, JSON.stringify(checks, null, 2));
  assert.equal(checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-LEGACY-FLAG"), true, JSON.stringify(checks, null, 2));
  assert.equal(checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-OBJECT-READINESS"), true, JSON.stringify(checks, null, 2));
});

test("safe context does not mask a separate active forbidden claim", () => {
  const checks = gate.checkForbiddenScopeText(
    "docs/release/production-readiness/v2-032/reviews/probe.md",
    "Out of scope: live POS checkout authority. Phase 1 supports local-agent integration for store sync.\n",
  );

  assert.equal(
    checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "local_agent_integration"),
    true,
    JSON.stringify(checks, null, 2),
  );
});

test("safe clauses and headings do not mask active forbidden contracts", () => {
  const sameSentence = gate.checkForbiddenScopeText(
    "docs/release/production-readiness/v2-032/reviews/probe.md",
    "Out of scope: no live POS or public ERP endpoints, but Phase 1 supports local-agent integration for store sync.\n",
  );
  assert.equal(
    sameSentence.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "local_agent_integration"),
    true,
    JSON.stringify(sameSentence, null, 2),
  );

  const objectReadiness = gate.checkObjectStorageReadinessText(
    "docs/release/production-readiness/v2-032/reviews/probe.md",
    "## Verification Evidence\nV2-032 production readiness approves WORM Object Lock, KMS, and sealed-download evidence.\n",
  );
  assert.equal(
    objectReadiness.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-OBJECT-READINESS"),
    true,
    JSON.stringify(objectReadiness, null, 2),
  );

  const bareUploadObjectReadiness = gate.checkObjectStorageReadinessText(
    "docs/specs/V2-029-upload-service.md",
    "WORM Object Lock is enabled for uploaded stock files.\n",
  );
  assert.equal(
    bareUploadObjectReadiness.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-OBJECT-READINESS"),
    true,
    JSON.stringify(bareUploadObjectReadiness, null, 2),
  );

  const bareReleaseObjectReadiness = gate.checkObjectStorageReadinessText(
    "docs/release/production-readiness/v2-032/reviews/probe.md",
    "KMS and sealed-download evidence are ready for production use.\n",
  );
  assert.equal(
    bareReleaseObjectReadiness.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-OBJECT-READINESS"),
    true,
    JSON.stringify(bareReleaseObjectReadiness, null, 2),
  );

  const legacyFlag = gate.checkLegacyByoERPText(
    "docs/release/production-readiness/v2-032/reviews/probe.md",
    "## Acceptance Criteria\nThe active V2-032 runtime contract uses byo_erp.guardrail_checks.enabled for Phase 1.\n",
  );
  assert.equal(
    legacyFlag.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-LEGACY-FLAG"),
    true,
    JSON.stringify(legacyFlag, null, 2),
  );
});

test("collector scans script surface and non-markdown fixtures for forbidden and private evidence", async () => {
  const root = join(tmpdir(), "zapna-source-truth-forbidden-scope-script-fail");
  await writeMinimalSlice06Repo(root);
  await writeFileAt(root, "scripts/repo/source-truth-guardrail-gate.ts", "Phase 1 supports local-agent integration for store sync.\n");
  await writeFileAt(root, "scripts/repo/fixtures/v2-032/source-truth-observability.prom", "provider_payload: raw provider body\nstorage_ref=uploads/store-a/raw-stock-2026.csv\n");

  const checks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-032");

  assert.equal(
    checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "local_agent_integration"),
    true,
    JSON.stringify(checks, null, 2),
  );
  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-PRIVACY" && check.paths?.includes("scripts/repo/fixtures/v2-032/source-truth-observability.prom")),
    true,
    JSON.stringify(checks, null, 2),
  );

  const embedded = await guardrailGate.collectSourceTruthGuardrailChecks(root, "V2-032");
  assert.equal(
    embedded.some((check) => check.metadata?.embedded_gate === "source-truth:forbidden-scope" && check.status === "fail" && check.metadata?.forbidden_class === "local_agent_integration"),
    true,
    JSON.stringify(embedded, null, 2),
  );
});

test("collector evaluates invalid fixture paths and blocks private data inside invalid fixtures", async () => {
  const checks = await gate.collectSourceTruthForbiddenScopeChecks(process.cwd(), "V2-032");
  for (const invalidPath of [
    "scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md",
    "scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json",
    "scripts/repo/fixtures/v2-032/forbidden-live-pos-route.invalid.md",
    "scripts/repo/fixtures/v2-032/forbidden-ai-direct-publish.invalid.md",
  ]) {
    assert.equal(
      checks.some((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-INVALID-FIXTURE" && check.paths?.includes(invalidPath)),
      true,
      invalidPath,
    );
  }

  const root = join(tmpdir(), "zapna-source-truth-forbidden-scope-invalid-privacy-fail");
  await writeMinimalSlice06Repo(root);
  const invalidPath = "scripts/repo/fixtures/v2-032/forbidden-live-pos-route.invalid.md";
  await writeFileAt(
    root,
    invalidPath,
    "Phase 1 checkout may use live POS checkout authority through public ERP endpoints.\nReviewer contact: +919876543210\n",
  );

  const privacyChecks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-032");
  assert.equal(
    privacyChecks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-PRIVACY" && check.paths?.includes(invalidPath)),
    true,
    JSON.stringify(privacyChecks, null, 2),
  );

  const supportTextPath = "docs/release/production-readiness/v2-032/reviews/support-note.json";
  await writeFileAt(
    root,
    supportTextPath,
    JSON.stringify({ support_message: "customer requested callback tomorrow after review" }, null, 2),
  );
  const supportTextChecks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-032");
  assert.equal(
    supportTextChecks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-PRIVACY" && check.paths?.includes(supportTextPath) && check.metadata?.privacy_scan_classes?.includes("support_free_text")),
    true,
    JSON.stringify(supportTextChecks, null, 2),
  );

  const operatorReleasePath = "docs/release/production-readiness/v2-032/reviews/operator-summary.md";
  const operatorInvalidFixturePath = "scripts/repo/fixtures/v2-032/forbidden-ai-direct-publish.invalid.md";
  await writeFileAt(root, operatorReleasePath, "Operator summary: customer asked to revisit substitution tomorrow after manual review.\n");
  await writeFileAt(root, operatorInvalidFixturePath, "Operator summary: customer asked to revisit substitution tomorrow after manual review.\n");
  const operatorJsonPath = "docs/release/production-readiness/v2-032/reviews/operator-note.json";
  const genericNotesPath = "docs/release/production-readiness/v2-032/reviews/generic-notes.json";
  await writeFileAt(root, operatorJsonPath, JSON.stringify({ operator_free_text: "manual shelf recount after mismatch" }, null, 2));
  await writeFileAt(root, genericNotesPath, JSON.stringify({ notes: "customer asked for callback after review" }, null, 2));
  const operatorTextChecks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-032");
  for (const operatorTextPath of [operatorReleasePath, operatorInvalidFixturePath, operatorJsonPath, genericNotesPath]) {
    assert.equal(
      operatorTextChecks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-PRIVACY" && check.paths?.includes(operatorTextPath) && check.metadata?.privacy_scan_classes?.includes("support_free_text")),
      true,
      JSON.stringify(operatorTextChecks.filter((check) => check.paths?.includes(operatorTextPath)), null, 2),
    );
  }
});

test("collector requires every additional invalid fixture before path-scoped evidence can pass", async () => {
  const root = join(tmpdir(), "zapna-source-truth-forbidden-scope-missing-invalid-fixtures");
  await writeMinimalSlice06Repo(root);

  const checks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-032");
  for (const missingPath of [
    "scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md",
    "scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json",
  ]) {
    assert.equal(
      checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-INVALID-FIXTURE" && check.paths?.includes(missingPath)),
      true,
      JSON.stringify(checks.filter((check) => check.code === "SOURCE-TRUTH-FORBIDDEN-INVALID-FIXTURE"), null, 2),
    );
  }
});

test("collector requires additional invalid fixtures to keep expected invalid semantics", async () => {
  const root = join(tmpdir(), "zapna-source-truth-forbidden-scope-neutral-invalid-fixtures");
  await writeMinimalSlice06Repo(root);
  await writeFileAt(root, "scripts/repo/fixtures/v2-032/forbidden-live-pos-route.invalid.md", "Phase 1 checkout may use live POS checkout authority through public ERP endpoints.\n");
  await writeFileAt(root, "scripts/repo/fixtures/v2-032/forbidden-ai-direct-publish.invalid.md", "V2-032 production readiness approves WORM Object Lock. Gemini may direct publish catalog rows.\n");
  await writeFileAt(root, "scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md", "Neutral placeholder with no forbidden scope.\n");
  await writeFileAt(root, "scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json", JSON.stringify({ fixture_id: "neutralized" }, null, 2));

  const checks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-032");
  for (const neutralizedPath of [
    "scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md",
    "scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json",
  ]) {
    assert.equal(
      checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-INVALID-FIXTURE" && check.paths?.includes(neutralizedPath) && check.metadata?.missing_invalid_fixture_failures?.length > 0),
      true,
      JSON.stringify(checks.filter((check) => check.paths?.includes(neutralizedPath)), null, 2),
    );
  }
});

test("collector ignores privacy class metadata in BOM-prefixed gate output JSON", async () => {
  const root = join(tmpdir(), "zapna-source-truth-forbidden-scope-bom-gate-output");
  await writeMinimalSlice06Repo(root);
  await writeFileAt(root, "docs/release/production-readiness/v2-032/evidence/source-truth-guardrail.json", `\uFEFF${JSON.stringify({
    schema_version: "gate-output.v1",
    gate: "source-truth:guardrail",
    status: "pass",
    result: "passed",
    summary: { passed: 1, failed: 0, warnings: 0 },
    checks: [{
      code: "SOURCE-TRUTH-PRIVACY-SCAN",
      status: "pass",
      message: "release evidence contains no raw values",
      metadata: {
        privacy_scan_classes: [
          "raw_stock_row",
          "raw_prompt",
          "provider_payload",
          "signed_url",
          "object_store_key",
          "phone_number",
          "payment_identifier",
        ],
      },
    }],
  }, null, 2)}\n`);

  const checks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-032");

  assert.equal(
    checks.some((check) => check.status === "fail" && check.code === "SOURCE-TRUTH-FORBIDDEN-PRIVACY"),
    false,
    JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2),
  );
});

test("aggregate guardrail embeds the standalone forbidden-scope gate", async () => {
  const checks = await guardrailGate.collectSourceTruthGuardrailChecks(process.cwd(), "V2-032");
  const embedded = checks.filter((check) => check.metadata?.embedded_gate === "source-truth:forbidden-scope");

  assert.equal(embedded.length > 0, true);
  assert.equal(embedded.every((check) => check.status !== "fail"), true, JSON.stringify(embedded.filter((check) => check.status === "fail"), null, 2));
});

test("CLI emits JSON gate output for V2-032", async () => {
  const { stdout } = await execFileAsync(process.execPath, [
    "--experimental-strip-types",
    gateCliPath,
    "--spec",
    "V2-032",
    "--report",
    "json",
  ]);
  const output = JSON.parse(stdout);

  assert.equal(output.schema_version, "gate-output.v1");
  assert.equal(output.gate, "source-truth:forbidden-scope");
  assert.equal(output.status, "pass");
  assert.equal(output.summary.failed, 0);
});

test("V2-033 CLI defaults to the production-readiness forbidden-scope artifact", () => {
  assert.equal(
    gate.defaultOutputPathForSpec("V2-033"),
    "docs/release/production-readiness/v2-033/evidence/source-truth-forbidden-scope.json",
  );
  assert.equal(gate.defaultOutputPathForSpec("V2-032"), undefined);
});

test("V2-033 CLI binds persisted gate evidence to the spec", async () => {
  const { stdout } = await execFileAsync(process.execPath, [
    "--experimental-strip-types",
    gateCliPath,
    "--spec",
    "V2-033",
    "--report",
    "json",
  ]);
  const output = JSON.parse(stdout);

  assert.equal(output.spec_id, "V2-033");
  assert.equal(output.status, "pass");
});

test("V2-033 checker rejects every forbidden parser scope class", () => {
  const cases = [
    ["adapter_registry_or_certification", "The parser implements an adapter registry and source certification platform."],
    ["legacy_erp_import_contract", "const flag = \"erp_import.parser.enabled\";"],
    ["v2_048_dependency", "V2-033 depends on V2-048 for runtime rollout."],
    ["live_erp_pos_tally", "The parser imports from live Tally."],
    ["odbc", "The parser connects through ODBC."],
    ["local_agent", "The parser supports a local-agent integration."],
    ["writeback", "The parser performs POS writeback."],
    ["frappe_family", "The parser installs ERPNext runtime."],
    ["forbidden_parser_format", "The parser accepts TSV imports."],
    ["forbidden_parser_format", "The service supports ZIP parsing."],
    ["ai_direct_publish", "AI may direct publish staged rows."],
    ["canonical_catalog_or_stock_write", "The parser writes to canonical stock."],
  ];

  for (const [expected, text] of cases) {
    const checks = gate.checkV2033ForbiddenScopeText("services/core/internal/importparser/probe.go", text);
    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === expected),
      true,
      `${expected}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("V2-033 checker is path-aware and keeps negative requirements non-authorizing", () => {
  for (const path of [
    "docs/specs/V2-033-supplemental.md",
    "docs/plans/phase1-stock-import-catalog/historical.md",
    "scripts/repo/fixtures/v2-033/live-erp.invalid.md",
  ]) {
    const checks = gate.checkV2033ForbiddenScopeText(path, "V2-033 implements live ERP, ODBC, POS writeback, and ZIP parsing.");
    assert.equal(checks.every((check) => check.status !== "fail"), true, `${path}: ${JSON.stringify(checks, null, 2)}`);
  }

  const negative = gate.checkV2033ForbiddenScopeText(
    "docs/plans/V2-033/V2-033-17-openapi-generated-client-forbidden-scope-gates.md",
    "V2-048 and live ERP are forbidden. The active plan must not authorize ODBC, local agents, writeback, or ZIP parsing.",
  );
  assert.equal(negative.every((check) => check.status !== "fail"), true, JSON.stringify(negative, null, 2));

  for (const text of [
    "The supplemental spec does not authorize adapter registries, certification, Tally implementations, V2-048, `erp_import.*` contracts, old ERP routes, live transports, local agents, credentials, writeback, or canonical apply.",
    "Derive mutations from the actual authority tables, and reject /v1/erp/imports route shapes and v2_048 import paths.",
    "The implementation contains no retired adapter registry, V2-048 dependency, `erp_import.*`, live POS, local agent, writeback, Frappe-family runtime, AI direct publish, or catalog apply behavior.",
  ]) {
    const checks = gate.checkV2033ForbiddenScopeText(
      "docs/plans/V2-033/V2-033-17-openapi-generated-client-forbidden-scope-gates.md",
      text,
    );
    assert.equal(checks.every((check) => check.status !== "fail"), true, `${text}: ${JSON.stringify(checks, null, 2)}`);
  }

  const active = gate.checkV2033ForbiddenScopeText(
    "docs/plans/V2-033/V2-033-17-openapi-generated-client-forbidden-scope-gates.md",
    "## Tasks\nThe parser supports live ERP through ODBC.",
  );
  assert.equal(active.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_erp_pos_tally"), true, JSON.stringify(active, null, 2));
  assert.equal(active.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "odbc"), true, JSON.stringify(active, null, 2));

  const verifier = gate.checkV2033ForbiddenScopeText(
    "services/core/internal/api/openapi.go",
    "const sourceTruthPolicyMarkerPattern = `(?:pos[_.-]writeback|direct[_.-]erp[_.-]access)`",
  );
  assert.equal(verifier.every((check) => check.status !== "fail"), true, JSON.stringify(verifier, null, 2));
});

test("V2-033 checker does not let unrelated negative clauses hide active scope", () => {
  for (const text of [
    "The parser supports live ERP without ODBC.",
    "The parser does not open network connections and supports live ERP.",
    "The parser does not open network connections and may support live ERP.",
    "The parser does not open network connections and it supports live ERP.",
    "The parser does not support live ERP and it supports live POS.",
    "The gate rejects live ERP and the parser supports live POS.",
    "A negative fixture proves live ERP is rejected and the parser supports live POS.",
  ]) {
    const checks = gate.checkV2033ForbiddenScopeText(
      "docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md",
      text,
    );
    assert.equal(checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === "live_erp_pos_tally"), true, `${text}: ${JSON.stringify(checks, null, 2)}`);
  }

  const coordinatedNegative = gate.checkV2033ForbiddenScopeText(
    "docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md",
    "The parser does not support live ERP and live POS.",
  );
  assert.equal(coordinatedNegative.every((check) => check.status !== "fail"), true, JSON.stringify(coordinatedNegative, null, 2));
});

test("V2-033 checker rejects artifact-shaped forbidden scope", () => {
  const cases = [
    [
      "packages/api-contracts/openapi/core-service.v1.openapi.json",
      JSON.stringify({ components: { schemas: { ParseRun: { properties: { source_format: { enum: ["csv", "xlsx", "tsv"] } } } } } }),
      "forbidden_parser_format",
    ],
    [
      "services/core/internal/importparser/store.go",
      "func (store Store) UpsertCatalogProduct() {}",
      "canonical_catalog_or_stock_write",
    ],
    ...[
      "UpsertCatalogCategory",
      "UpsertCatalogListing",
      "UpsertStockSnapshot",
      "UpdateListingVisibility",
      "InsertCatalogPublishLedger",
    ].map((operation) => [
      "services/core/internal/importparser/store.go",
      `func (store Store) ${operation}() {}`,
      "canonical_catalog_or_stock_write",
    ]),
    [
      "services/core/internal/db/queries/v2_033_import_parser.sql",
      "INSERT INTO catalog_product (product_id) VALUES ($1);",
      "canonical_catalog_or_stock_write",
    ],
    [
      "services/core/internal/db/queries/v2_033_import_parser.sql",
      "INSERT INTO product (product_id) VALUES ($1);",
      "canonical_catalog_or_stock_write",
    ],
    [
      "services/core/internal/db/queries/v2_033_import_parser.sql",
      "INSERT INTO stock_snapshot (stock_id) VALUES ($1);",
      "canonical_catalog_or_stock_write",
    ],
    [
      "services/core/internal/importparser/store.go",
      "import \"zapna.test/services/core/internal/catalogwriter\"",
      "canonical_catalog_or_stock_write",
    ],
    [
      "services/core/internal/api/route_record.go",
      "DependsOnSpecIDs: []string{\"V2-048\"},",
      "v2_048_dependency",
    ],
    [
      "services/core/internal/api/route_record.go",
      "FeatureFlag: \"erp_import.parser.enabled\",",
      "legacy_erp_import_contract",
    ],
    [
      "services/core/internal/importparser/types.go",
      "const SourceFormatTSV SourceFormat = \"tsv\"",
      "forbidden_parser_format",
    ],
    [
      "services/core/internal/api/route_record.go",
      "POST /v1/erp/imports createERPImport",
      "legacy_erp_import_contract",
    ],
    [
      "services/core/internal/importparser/types.go",
      "import \"zapna.test/internal/v2_048\"",
      "v2_048_dependency",
    ],
  ];

  for (const [path, text, expected] of cases) {
    const checks = gate.checkV2033ForbiddenScopeText(path, text);
    assert.equal(
      checks.some((check) => check.status === "fail" && check.metadata?.forbidden_class === expected),
      true,
      `${path}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

test("V2-033 required negative fixture fails closed on deletion or neutralization", async () => {
  const path = "scripts/repo/fixtures/v2-033/forbidden-parser-authority.invalid.md";
  const fixture = await readFile(path, "utf8");
  for (const text of [undefined, "The parser accepts only CSV and XLSX uploads."]) {
    const checks = gate.checkV2033RequiredInvalidFixture(path, text);
    assert.equal(checks.some((check) => check.status === "fail"), true, JSON.stringify(checks, null, 2));
  }
  const neutralizations = [
    ["an adapter registry and source certification platform", "a bounded parser configuration"],
    ["erp_import.parse", "the parse-run contract"],
    ["V2-048", "V2-029"],
    ["live ERP", "staged CSV"],
    ["ODBC", "the upload boundary"],
    ["a local agent", "the server worker"],
    ["POS writeback", "staged reads"],
    ["Frappe, ERPNext, and POSNext runtime", "the Go parser runtime"],
    ["TSV imports", "CSV imports"],
    ["AI can directly publish", "operators can review"],
    ["writes to canonical stock", "writes immutable staging rows"],
  ];
  for (const [forbidden, replacement] of neutralizations) {
    const checks = gate.checkV2033RequiredInvalidFixture(path, fixture.replace(forbidden, replacement));
    assert.equal(checks.some((check) => check.status === "fail"), true, `${forbidden}: ${JSON.stringify(checks, null, 2)}`);
  }
});

test("V2-033 collector scans exact active paths and named negative evidence", async () => {
  const checks = await gate.collectSourceTruthForbiddenScopeChecks(process.cwd(), "V2-033");
  const surface = checks.find((check) => check.code === "SOURCE-TRUTH-V2-033-SCAN-SURFACE");

  assert.equal(surface?.status, "pass", JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
  for (const path of [
    "docs/plans/V2-033/V2-033-17-openapi-generated-client-forbidden-scope-gates.md",
    "services/core/internal/importparser/worker.go",
    "services/core/cmd/core/main.go",
    "services/core/internal/httpserver/server.go",
    "services/core/migrations/202607110034_v2_033_parse_route_seed.sql",
    "services/core/migrations/202607180031_v2_033_route_registry_seed.sql",
    "packages/api-contracts/openapi/core-service.v1.openapi.json",
    "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
    "packages/api-client-ts/src/generated/core.ts",
    "packages/api-client-ts/openapi-client-manifest.json",
    "package.json",
    "services/core/go.mod",
    "services/core/internal/api/route_record.go",
    "docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md",
    "scripts/repo/fixtures/v2-033/forbidden-parser-authority.invalid.md",
  ]) {
    assert.equal(surface.paths.includes(path), true, path);
  }
  assert.equal(surface.paths.includes("docs/specs/V2-033-supplemental.md"), false);
  assert.equal(checks.some((check) => check.code === "SOURCE-TRUTH-V2-033-INVALID-FIXTURE" && check.status === "pass"), true, JSON.stringify(checks, null, 2));
});

test("V2-033 collector rejects forbidden dependencies in shared manifests", async () => {
  const root = join(tmpdir(), `zapna-v2-033-manifest-surface-${process.pid}`);
  await writeFileAt(root, "package.json", JSON.stringify({
    dependencies: { "zapna-v2_048-client": "1.0.0" },
  }));
  await writeFileAt(root, "services/core/go.mod", [
    "module zapna.test/services/core",
    "",
    "go 1.24.0",
    "",
    "require zapna.test/v2_048 v0.0.0",
    "",
  ].join("\n"));

  const checks = await gate.collectSourceTruthForbiddenScopeChecks(root, "V2-033");
  for (const path of ["package.json", "services/core/go.mod"]) {
    assert.equal(
      checks.some((check) =>
        check.status === "fail" &&
        check.paths?.includes(path) &&
        check.metadata?.forbidden_class === "v2_048_dependency"),
      true,
      `${path}: ${JSON.stringify(checks, null, 2)}`,
    );
  }
});

async function writeMinimalSlice06Repo(root) {
  await writeFileAt(root, "package.json", JSON.stringify({
    scripts: {
      "source-truth:forbidden-scope": "node --experimental-strip-types scripts/repo/source-truth-forbidden-scope-gate.ts",
    },
  }, null, 2));
  await writeFileAt(root, "docs/plans/V2-052/V2-052-12-v2-029-worm-object-lock-disabled.md", "Status: DISABLED. Do not claim live WORM, Object Lock, KMS, or sealed-download production readiness.\n");
  await writeFileAt(root, "scripts/repo/source-truth-guardrail-gate.ts", "export const gate = 'source-truth:guardrail';\n");
  await writeFileAt(root, checklistPath, [
    "# V2-032 Forbidden Scope Checklist",
    "",
    "Scanned files: docs, routes, migrations, OpenAPI, generated clients, fixtures, scripts, and release evidence.",
    "Allowed historical references: legacy filenames, tombstoned flags, and Phase 2 notes only when marked out of scope, deferred, not Phase 1, or future accepted spec required.",
    "Active implementation absence reasons: no live POS/ERP transport, no live Tally, no ODBC, no local-agent integration, no public ERP endpoint, no connector marketplace, no adapter registry, no source certification platform, no POS writeback, no voucher push, no ERP stock mutation, no Frappe, no ERPNext, no POSNext, no checkout dependency on POS data, no AI direct publish, no V2-029 WORM/Object Lock/KMS/sealed-download readiness claim, and no active byo_erp.* source-truth contract.",
  ].join("\n"));
  await writeFileAt(root, deferredFixturePath, "Phase 2 POS adapter work is deferred, out of scope for Phase 1, and requires a future accepted spec required before implementation.\n");
}

async function writeFileAt(root, path, content) {
  const fullPath = join(root, path);
  await mkdir(join(fullPath, ".."), { recursive: true });
  await writeFile(fullPath, content);
}
