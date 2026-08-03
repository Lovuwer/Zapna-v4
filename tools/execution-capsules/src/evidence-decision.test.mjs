import assert from "node:assert/strict";
import { test } from "node:test";
import { decideEvidenceAction, evidenceKey } from "./evidence-decision.mjs";

const baseline = {
  command: "go test ./internal/catalog/...",
  relevant_source_hash: "source-a",
  relevant_test_hash: "tests-a",
  dependency_lock_hash: "lock-a",
  generated_artifact_hash: "generated-a",
  migration_head: "migration-a",
  fixture_digest: "fixture-a",
  worker_image: "worker-a",
  tool_versions: { go: "1.25.1" },
};

test("reuses trustworthy evidence when every relevant input is equivalent", () => {
  const result = decideEvidenceAction({
    previous: {
      inputs: baseline,
      exit_code: 0,
      logs_recorded: true,
    },
    current: {
      inputs: { ...baseline },
      change_scope: "documentation_only",
    },
  });

  assert.equal(result.decision, "REUSE_VALID_EVIDENCE");
  assert.deepEqual(result.invalidated_fields, []);
  assert.equal(result.previous_evidence_key, result.current_evidence_key);
});

test("runs focused verification for bounded relevant source changes", () => {
  const result = decideEvidenceAction({
    previous: {
      inputs: baseline,
      exit_code: 0,
      logs_recorded: true,
    },
    current: {
      inputs: { ...baseline, relevant_source_hash: "source-b" },
      change_scope: "bounded",
      expected_duration_seconds: 45,
    },
  });

  assert.equal(result.decision, "RUN_FOCUSED_VERIFICATION");
  assert.deepEqual(result.invalidated_fields, ["relevant_source_hash"]);
});

test("runs a full gate for changed migration authority inputs", () => {
  const result = decideEvidenceAction({
    previous: {
      inputs: baseline,
      exit_code: 0,
      logs_recorded: true,
    },
    current: {
      inputs: { ...baseline, migration_head: "migration-b" },
      change_scope: "authority",
      expected_duration_seconds: 180,
      necessity: "The migration authority input changed.",
      cheaper_command_reason: "A package selector cannot prove full-head migration order.",
    },
  });

  assert.equal(result.decision, "RUN_FULL_GATE");
  assert.deepEqual(result.invalidated_fields, ["migration_head"]);
  assert.equal(result.time_justification_recorded, true);
});

test("inspects durable status instead of rerunning after a disconnected client", () => {
  const result = decideEvidenceAction({
    previous: {
      inputs: baseline,
      exit_code: null,
      logs_recorded: false,
      durable_job_id: "job-20260803T113744919Z-d7a3d708",
      durable_status: "running",
    },
    current: {
      inputs: { ...baseline },
      change_scope: "none",
    },
  });

  assert.equal(result.decision, "INSPECT_DURABLE_STATUS");
});

test("rejects an expensive rerun without value and narrower-command justification", () => {
  assert.throws(
    () =>
      decideEvidenceAction({
        previous: {
          inputs: baseline,
          exit_code: 0,
          logs_recorded: true,
        },
        current: {
          inputs: { ...baseline, relevant_test_hash: "tests-b" },
          change_scope: "bounded",
          expected_duration_seconds: 90,
        },
      }),
    /commands expected to exceed 60 seconds require necessity and cheaper_command_reason/,
  );
});

test("evidence keys are stable across tool-version object key order", () => {
  const reordered = {
    ...baseline,
    tool_versions: { node: "24.1.0", go: "1.25.1" },
  };
  const reversed = {
    ...baseline,
    tool_versions: { go: "1.25.1", node: "24.1.0" },
  };

  assert.equal(evidenceKey(reordered), evidenceKey(reversed));
});

test("fails closed for an unknown change scope", () => {
  assert.throws(
    () =>
      decideEvidenceAction({
        previous: {
          inputs: baseline,
          exit_code: 0,
          logs_recorded: true,
        },
        current: {
          inputs: baseline,
          change_scope: "probably-safe",
        },
      }),
    /unsupported change_scope/,
  );
});
