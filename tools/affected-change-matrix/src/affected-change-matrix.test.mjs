import assert from "node:assert/strict";
import { test } from "node:test";
import { detectAffectedChanges } from "./lib.mjs";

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
