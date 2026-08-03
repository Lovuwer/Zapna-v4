import { createHash } from "node:crypto";

const INPUT_FIELDS = [
  "command",
  "relevant_source_hash",
  "relevant_test_hash",
  "dependency_lock_hash",
  "generated_artifact_hash",
  "migration_head",
  "fixture_digest",
  "worker_image",
  "tool_versions",
];

const FULL_GATE_SCOPES = new Set(["authority", "broad"]);
const DURABLE_PENDING_STATES = new Set(["submitted", "running"]);
const CHANGE_SCOPES = new Set([
  "none",
  "documentation_only",
  "unrelated",
  "bounded",
  "authority",
  "broad",
]);

export function evidenceKey(inputs) {
  validateInputs(inputs);
  return createHash("sha256")
    .update(stableJSON(Object.fromEntries(INPUT_FIELDS.map((field) => [field, inputs[field]]))))
    .digest("hex");
}

export function decideEvidenceAction({ previous, current }) {
  if (!previous || !current) throw new Error("previous and current evidence are required");
  validateInputs(previous.inputs);
  validateInputs(current.inputs);
  if (!CHANGE_SCOPES.has(current.change_scope)) {
    throw new Error(`unsupported change_scope: ${current.change_scope ?? "missing"}`);
  }

  const previousKey = evidenceKey(previous.inputs);
  const currentKey = evidenceKey(current.inputs);
  const invalidatedFields = INPUT_FIELDS.filter(
    (field) => stableJSON(previous.inputs[field]) !== stableJSON(current.inputs[field]),
  );
  const result = (decision, reasons) => ({
    schema_version: "evidence-decision.v1",
    decision,
    previous_evidence_key: previousKey,
    current_evidence_key: currentKey,
    invalidated_fields: invalidatedFields,
    reasons,
    time_justification_recorded:
      Number(current.expected_duration_seconds ?? 0) <= 60 ||
      Boolean(current.necessity && current.cheaper_command_reason),
  });

  if (
    previous.durable_job_id &&
    DURABLE_PENDING_STATES.has(previous.durable_status) &&
    previous.exit_code == null
  ) {
    return result("INSPECT_DURABLE_STATUS", [
      "A durable worker job may still provide an authoritative receipt.",
    ]);
  }

  const trustworthyPass = previous.exit_code === 0 && previous.logs_recorded === true;
  if (
    trustworthyPass &&
    invalidatedFields.length === 0 &&
    current.previous_candidate_superseded !== true &&
    current.explicit_final_gate !== true
  ) {
    return result("REUSE_VALID_EVIDENCE", [
      "The command and every relevant verification input are unchanged.",
    ]);
  }

  const fullGateRequired =
    current.explicit_final_gate === true ||
    current.previous_candidate_superseded === true ||
    FULL_GATE_SCOPES.has(current.change_scope) ||
    invalidatedFields.includes("migration_head") ||
    invalidatedFields.includes("fixture_digest");
  const decision = fullGateRequired ? "RUN_FULL_GATE" : "RUN_FOCUSED_VERIFICATION";
  assertTimeJustification(current);

  const reasons = [];
  if (!trustworthyPass) {
    reasons.push("Prior evidence is missing a trustworthy passing exit code and logs.");
  }
  if (invalidatedFields.length > 0) {
    reasons.push(`Relevant inputs changed: ${invalidatedFields.join(", ")}.`);
  }
  if (current.explicit_final_gate === true) {
    reasons.push("The accepted plan reserves an exact-candidate final gate.");
  }
  if (current.previous_candidate_superseded === true) {
    reasons.push("The previous result is bound to a superseded candidate.");
  }
  if (FULL_GATE_SCOPES.has(current.change_scope)) {
    reasons.push(`The declared ${current.change_scope} change crosses a broad authority surface.`);
  }
  return result(decision, reasons);
}

function assertTimeJustification(current) {
  if (Number(current.expected_duration_seconds ?? 0) <= 60) return;
  if (!current.necessity || !current.cheaper_command_reason) {
    throw new Error(
      "commands expected to exceed 60 seconds require necessity and cheaper_command_reason",
    );
  }
}

function validateInputs(inputs) {
  if (!inputs || typeof inputs !== "object" || Array.isArray(inputs)) {
    throw new Error("evidence inputs must be an object");
  }
  for (const field of INPUT_FIELDS) {
    if (!(field in inputs)) throw new Error(`evidence input is missing ${field}`);
    if (field !== "tool_versions" && (
      typeof inputs[field] !== "string" ||
      inputs[field].trim() === ""
    )) {
      throw new Error(`evidence input ${field} must be a non-empty string`);
    }
  }
  if (
    !inputs.tool_versions ||
    typeof inputs.tool_versions !== "object" ||
    Array.isArray(inputs.tool_versions)
  ) {
    throw new Error("tool_versions must be an object");
  }
}

function stableJSON(value) {
  return JSON.stringify(sortValue(value));
}

function sortValue(value) {
  if (Array.isArray(value)) return value.map(sortValue);
  if (!value || typeof value !== "object") return value;
  return Object.fromEntries(
    Object.keys(value)
      .sort()
      .map((key) => [key, sortValue(value[key])]),
  );
}
