import assert from "node:assert/strict";
import { test } from "node:test";
import { planChangedVerification } from "./verification-plan.mjs";

test("classifies expensive gates outside the capsule critical path", () => {
  const result = planChangedVerification([
    "tools/execution-capsules/src/capsule-readiness.mjs",
    "docs/agent-guides/model-orchestration.md",
  ]);

  assert.equal(result.edit.includes("repo:format"), true);
  assert.equal(result.capsule.includes("repo:test:unit"), true);
  assert.equal(result.capsule.includes("repo:docs"), true);
  assert.equal(result.batch.includes("repo:security"), true);
  assert.equal(result.milestone.includes("repo:release-dry-run"), true);
  assert.equal(result.run_now.includes("repo:security"), false);
});

test("retains fail-closed full selection while tiering unknown changes", () => {
  const result = planChangedVerification(["unknown/new.extension"]);

  assert.equal(result.affected_detection_result, "full_run");
  assert.equal(result.batch.includes("db:migration:check"), true);
  assert.equal(result.milestone.includes("repo:production-ready"), true);
  assert.deepEqual(result.run_now, [...result.edit, ...result.capsule]);
});
