import assert from "node:assert/strict";
import { test } from "node:test";
import { detectAffectedChanges, detectVerticalChange } from "./lib.mjs";

test("selects full run for ambiguous and unknown inputs", () => {
  const result = detectAffectedChanges(["mystery/file.weird"]);
  assert.equal(result.affected_detection_result, "full_run");
  assert.equal(result.reason, "unknown_file_type");
  assert.equal(result.gates.includes("repo:layout"), true);
  assert.equal(result.gates.includes("repo:release-dry-run"), true);
});

test("maps API source changes to API gates", () => {
  const result = detectAffectedChanges(["services/core/internal/api/health.go"]);
  assert.equal(result.affected_detection_result, "selected");
  assert.deepEqual(result.gates, ["api:lint", "api:check-drift", "api:compat", "repo:test:unit"]);
});

test("maps Expo app changes to Expo and mobile release gates", () => {
  const result = detectAffectedChanges(["apps/customer-app/app.config.ts"]);
  assert.equal(result.affected_detection_result, "selected");
  assert.equal(result.gates.includes("repo:expo"), true);
  assert.equal(result.gates.includes("repo:release-dry-run"), true);
});

test("maps repository-owned agent skills to deterministic docs and security gates", () => {
  const result = detectAffectedChanges([
    ".codex/skills/zapna-cloud-worker/SKILL.md",
  ]);
  assert.equal(result.affected_detection_result, "selected");
  assert.deepEqual(result.gates, ["repo:docs", "repo:security"]);
});

test("maps capability manifests to catalog drift and retrieval evaluation", () => {
  const result = detectAffectedChanges([
    "services/core/internal/catalogimport/module.manifest.json",
  ]);
  assert.equal(result.affected_detection_result, "selected");
  assert.deepEqual(result.gates, ["repo:catalog:validate", "repo:context:eval"]);
});

test("maps generated catalog edits back to manifest drift validation", () => {
  const result = detectAffectedChanges(["docs/generated/module-catalog.md"]);
  assert.equal(result.affected_detection_result, "selected");
  assert.deepEqual(result.gates, ["repo:catalog:validate"]);
});

test("maps context retrieval tooling to its focused catalog gates", () => {
  const result = detectAffectedChanges([
    "tools/repo-layout/src/capability-catalog.mjs",
  ]);
  assert.equal(result.affected_detection_result, "selected");
  assert.deepEqual(result.gates, [
    "repo:layout",
    "repo:catalog:validate",
    "repo:context:eval",
    "repo:test:unit",
    "repo:security",
  ]);
});

test("requires a journey for production changes crossing integration boundaries", () => {
  const vertical = detectVerticalChange([
    "services/core/internal/catalogimport/apply.go",
    "apps/operator-dashboard/src/app/import/page.tsx",
    "packages/api-client-ts/src/generated/catalog-import.ts",
  ]);
  assert.equal(vertical.required, true);
  assert.deepEqual(vertical.boundary_groups, [
    "api:generated-client",
    "app:operator-dashboard",
    "core:catalogimport",
  ]);

  const affected = detectAffectedChanges([
    "services/core/internal/catalogimport/apply.go",
    "apps/operator-dashboard/src/app/import/page.tsx",
  ]);
  assert.equal(affected.gates.includes("repo:journey:check"), true);
});

test("does not require a journey for isolated component or test-only changes", () => {
  assert.equal(detectVerticalChange([
    "services/core/internal/catalogimport/apply.go",
  ]).required, false);
  assert.equal(detectVerticalChange([
    "services/core/internal/catalogimport/apply_test.go",
    "services/core/internal/uploads/store_test.go",
  ]).required, false);
});

test("treats release evidence as a completion claim but ignores journey receipts", () => {
  assert.equal(detectVerticalChange([
    "docs/release/production-readiness/v2-900/verdict.json",
  ]).required, true);
  assert.equal(detectVerticalChange([
    "docs/agent-evidence/integration-journeys/operator-import.json",
  ]).required, false);
});

test("invalidates vertical evidence when current product authority changes", () => {
  const result = detectVerticalChange([
    "docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md",
  ]);
  assert.equal(result.required, true);
  assert.deepEqual(result.boundary_groups, ["authority:current-specs"]);
  assert.match(result.reasons[0], /current_spec_authority_change/);
});
