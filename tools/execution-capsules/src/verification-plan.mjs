import { detectAffectedChanges } from "../../affected-change-matrix/src/lib.mjs";

const GATE_TIERS = {
  "repo:format": "edit",
  "repo:layout": "capsule",
  "repo:toolchain": "capsule",
  "repo:lint": "capsule",
  "repo:typecheck": "capsule",
  "repo:test:unit": "capsule",
  "repo:test:integration": "batch",
  "api:lint": "capsule",
  "api:check-drift": "capsule",
  "api:compat": "capsule",
  "db:migration:check": "batch",
  "repo:security": "batch",
  "repo:spec": "capsule",
  "repo:docs": "capsule",
  "repo:expo": "capsule",
  "repo:build": "batch",
  "repo:observability": "batch",
  "repo:journey:check": "capsule",
  "repo:release-dry-run": "milestone",
  "repo:production-ready": "milestone",
  "github:rulesets:verify": "batch",
  "tokens:check-drift": "capsule",
};

export function planChangedVerification(paths, options = {}) {
  const affected = detectAffectedChanges(paths, options);
  const gates = new Set(["repo:format", ...affected.gates]);
  if (affected.affected_detection_result === "full_run") {
    gates.add("repo:production-ready");
  }
  const result = {
    schema_version: "changed-verification-plan.v1",
    affected_detection_result: affected.affected_detection_result,
    reason: affected.reason,
    changed_paths: paths,
    edit: [],
    capsule: [],
    batch: [],
    milestone: [],
  };
  for (const gate of gates) {
    const tier = GATE_TIERS[gate] ?? "batch";
    result[tier].push(gate);
  }
  result.run_now = [...result.edit, ...result.capsule];
  result.deferred = [...result.batch, ...result.milestone];
  return result;
}
