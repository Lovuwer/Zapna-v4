import { execFile } from "node:child_process";
import { createHash, randomUUID } from "node:crypto";
import {
  access,
  mkdir,
  readFile,
  readdir,
  rename,
  writeFile,
} from "node:fs/promises";
import {
  dirname,
  isAbsolute,
  join,
  resolve,
} from "node:path";
import { promisify } from "node:util";
import { detectVerticalChange } from "../../affected-change-matrix/src/lib.mjs";

const execFileAsync = promisify(execFile);
const JOURNEY_ID = /^[a-z0-9][a-z0-9-]{2,79}$/;
const FULL_SHA = /^[0-9a-f]{40}$/;
const WORKER_JOB_ID = /^job-\d{8}T\d{9}Z-[0-9a-f]{8}$/;
const SHA256 = /^[0-9a-f]{64}$/;
const COARSE_EVIDENCE_FAILURES = new Set([
  "cache-candidate-transfer",
]);
const FAILURE_CLASSES = new Set([
  "infrastructure",
  "fixture",
  "contract",
  "product",
  "evidence",
  "external",
]);
const VERDICTS = new Set([
  "COMPONENT_COMPLETE",
  "INTEGRATION_READY",
  "VERTICAL_SLICE_GREEN",
  "BLOCKED_EDGE",
  "STALLED",
  "INFRA_BLOCKED",
  "EXTERNAL_BLOCKED",
  "AUTHORITY_GAP",
]);
const STOPPED_VERDICTS = new Set([
  "STALLED",
  "INFRA_BLOCKED",
  "EXTERNAL_BLOCKED",
  "AUTHORITY_GAP",
]);
const EDGE_STATES = new Set([
  "active",
  "blocked",
  "stalled",
  "infrastructure_blocked",
  "external_blocked",
  "authority_gap",
]);
export const DEFAULT_JOURNEY_TIME_POLICY = Object.freeze({
  no_progress_minutes: 45,
  edge_ceiling_minutes: 90,
  max_repair_attempts: 2,
  max_resets_per_attempt: 1,
  max_verification_corrections: 2,
});
const PREFLIGHT_FIELDS = [
  "artifact_digest",
  "generated_client_digest",
  "migration_head",
  "configuration_digest",
  "tls_endpoint",
  "tls_valid_until",
  "supervisor_health",
];
const SAFE_IDENTIFIER_KEYS = new Set([
  "address_id",
  "available_stock",
  "cart_id",
  "correlation_id",
  "customer_actor_id",
  "decision_id",
  "device_binding_id",
  "idempotency_scope",
  "invite_id",
  "import_run_id",
  "listing_id",
  "mapping_profile_id",
  "mapping_run_id",
  "membership_id",
  "otp_challenge_id",
  "order_id",
  "outlet_id",
  "owner_actor_id",
  "picker_actor_id",
  "parse_run_id",
  "phone_binding_ref",
  "price_paise",
  "product_ref",
  "quote_id",
  "request_id",
  "rider_actor_id",
  "session_id",
  "signup_attempt_id",
  "state",
  "store_id",
  "tenant_id",
  "upload_id",
  "version",
  "window_slot_id",
]);
const EVIDENCE_ONLY_PREFIXES = [
  ".codex-local/",
  "docs/agent-evidence/integration-journeys/",
  "docs/architecture/",
  "docs/plans/",
  "docs/release/",
  "docs/research/",
  "specs/",
];
const EVIDENCE_ONLY_FILES = new Set([
  "AGENTS.md",
  "README.md",
  "progress.md",
]);
const VERIFICATION_ONLY_PREFIXES = [
  ".codex/",
  ".github/",
  "tools/",
];
const VERIFICATION_ONLY_PATHS = [
  /^scripts\/repo\/db-gate\.ts$/,
  /^scripts\/repo\/expo-gate\.ts$/,
  /^scripts\/v2-029\/upload-rc-artifacts\.ts$/,
  /^scripts\/v2-029\/upload-rc-synthetic(?:-[^/]+)?\.ts$/,
];
const TEST_PATH = /(^|\/)(?:__tests__|fixtures|testdata|tests?)(?:\/|$)|(?:^|\/)[^/]+(?:\.test|\.spec)\.[^/]+$|_test\.go$/;
const RUNTIME_AUTHORITY_PREFIXES = [
  "docs/architecture/",
  "docs/specs/",
];

export const DEFAULT_JOURNEY_DIRECTORY = ".codex-local/journeys";
export const DEFAULT_DEFINITION_DIRECTORY = "tools/execution-capsules/journeys";
export const DEFAULT_RECEIPT_DIRECTORY = "docs/agent-evidence/integration-journeys";

export function classifyJourneyDescendantPath(path) {
  const normalized = normalizePath(path);
  if (RUNTIME_AUTHORITY_PREFIXES.some((prefix) => normalized.startsWith(prefix))) {
    return "runtime_affecting";
  }
  if (EVIDENCE_ONLY_FILES.has(normalized)
    || EVIDENCE_ONLY_PREFIXES.some((prefix) => normalized.startsWith(prefix))
    || (normalized.startsWith("docs/") && normalized.endsWith(".md"))) {
    return "evidence_only";
  }
  if (TEST_PATH.test(normalized)
    || VERIFICATION_ONLY_PATHS.some((pattern) => pattern.test(normalized))
    || VERIFICATION_ONLY_PREFIXES.some((prefix) => normalized.startsWith(prefix))) {
    return "verification_only";
  }
  return "runtime_affecting";
}

export async function computeJourneyRuntimeInputDigest(root, sha) {
  assertSha(sha, "runtime input SHA");
  const { stdout } = await execFileAsync(
    "git",
    ["-C", root, "ls-tree", "-r", "--full-tree", sha],
    { windowsHide: true, maxBuffer: 32 * 1024 * 1024 },
  );
  const runtimeEntries = stdout
    .split(/\r?\n/)
    .filter(Boolean)
    .map((line) => {
      const separator = line.indexOf("\t");
      if (separator < 0) throw new Error("git ls-tree returned a malformed entry");
      return { metadata: line.slice(0, separator), path: normalizePath(line.slice(separator + 1)) };
    })
    .filter((entry) => classifyJourneyDescendantPath(entry.path) === "runtime_affecting")
    .map((entry) => `${entry.metadata}\t${entry.path}`)
    .sort();
  return digest(runtimeEntries);
}

export async function classifyJourneyDescendant(root, fromSha, toSha) {
  assertSha(fromSha, "descendant base SHA");
  assertSha(toSha, "descendant head SHA");
  if (!await gitIsAncestor(root, fromSha, toSha)) {
    return {
      current: false,
      classification: "runtime_affecting",
      reason: "candidate is not an ancestor of repository SHA",
      changed_paths: [],
    };
  }
  const paths = fromSha === toSha ? [] : await gitChangedPaths(root, fromSha, toSha);
  const grouped = {
    runtime_affecting: [],
    verification_only: [],
    evidence_only: [],
  };
  for (const path of paths) grouped[classifyJourneyDescendantPath(path)].push(path);
  const candidateRuntimeDigest = await computeJourneyRuntimeInputDigest(root, fromSha);
  const descendantRuntimeDigest = await computeJourneyRuntimeInputDigest(root, toSha);
  const runtimeUnchanged = candidateRuntimeDigest === descendantRuntimeDigest;
  const classification = grouped.runtime_affecting.length > 0 || !runtimeUnchanged
    ? "runtime_affecting"
    : grouped.verification_only.length > 0
      ? "verification_only"
      : "evidence_only";
  return {
    current: runtimeUnchanged && classification !== "runtime_affecting",
    classification,
    runtime_input_digest: descendantRuntimeDigest,
    candidate_runtime_input_digest: candidateRuntimeDigest,
    changed_paths: paths,
    paths_by_classification: grouped,
    reason: runtimeUnchanged
      ? null
      : "deployable runtime inputs changed after candidate evidence",
  };
}

export async function loadJourneyDefinition(root, reference) {
  const path = resolveDefinitionPath(root, reference);
  const definition = JSON.parse(await readFile(path, "utf8"));
  const issues = validateJourneyDefinition(definition);
  if (issues.length > 0) {
    throw new Error(formatIssues("journey definition", issues));
  }
  for (const specPath of definition.current_specs) {
    try {
      await access(join(root, ...specPath.split("/")));
    } catch {
      throw new Error(`journey definition references missing current spec: ${specPath}`);
    }
  }
  return definition;
}

export function validateJourneyDefinition(definition) {
  const issues = [];
  if (definition?.schema_version !== "integration-journey-definition.v1") {
    issues.push("schema_version must be integration-journey-definition.v1");
  }
  if (!JOURNEY_ID.test(definition?.id ?? "")) {
    issues.push("id must be a lowercase journey identifier");
  }
  requireSafeText(issues, definition?.summary, "summary");
  validateCurrentSpecs(issues, definition?.current_specs);
  validateBoundaryGroups(issues, definition?.boundary_groups, "boundary_groups");
  if (!Array.isArray(definition?.capabilities) || definition.capabilities.length === 0) {
    issues.push("capabilities must be a non-empty array");
  } else {
    for (const [index, capability] of definition.capabilities.entries()) {
      requireSafeText(issues, capability?.id, `capabilities[${index}].id`);
      requireSafeText(issues, capability?.module_id, `capabilities[${index}].module_id`);
    }
  }
  requireSafeText(issues, definition?.entry_condition, "entry_condition");
  requireSafeText(issues, definition?.terminal_condition, "terminal_condition");
  if (!Array.isArray(definition?.terminal_identifier_fields)
    || definition.terminal_identifier_fields.length === 0) {
    issues.push("terminal_identifier_fields must be a non-empty array");
  } else {
    validateIdentifierKeyList(issues, definition.terminal_identifier_fields, "terminal_identifier_fields");
  }
  if (!Array.isArray(definition?.stages) || definition.stages.length < 2) {
    issues.push("stages must contain at least two ordered boundaries");
  } else {
    const ids = new Set();
    for (const [index, stage] of definition.stages.entries()) {
      if (!JOURNEY_ID.test(stage?.id ?? "")) {
        issues.push(`stages[${index}].id must be a lowercase journey identifier`);
      } else if (ids.has(stage.id)) {
        issues.push(`stages[${index}].id is duplicated`);
      } else {
        ids.add(stage.id);
      }
      requireSafeText(issues, stage?.producer?.module_id, `stages[${index}].producer.module_id`);
      requireSafeText(issues, stage?.producer?.output, `stages[${index}].producer.output`);
      requireSafeText(issues, stage?.consumer?.module_id, `stages[${index}].consumer.module_id`);
      requireSafeText(issues, stage?.consumer?.input, `stages[${index}].consumer.input`);
      requireSafeText(issues, stage?.transport, `stages[${index}].transport`);
      requireSafeText(issues, stage?.required_state, `stages[${index}].required_state`);
      requireSafeText(issues, stage?.auth_target_version_retry, `stages[${index}].auth_target_version_retry`);
      requireSafeText(issues, stage?.success_probe, `stages[${index}].success_probe`);
      requireSafeText(issues, stage?.stable_failure, `stages[${index}].stable_failure`);
      if (!Array.isArray(stage?.identifier_fields) || stage.identifier_fields.length === 0) {
        issues.push(`stages[${index}].identifier_fields must be non-empty`);
      } else {
        validateIdentifierKeyList(issues, stage.identifier_fields, `stages[${index}].identifier_fields`);
      }
      if (stage?.checks !== undefined) {
        if (!Array.isArray(stage.checks) || stage.checks.length === 0) {
          issues.push(`stages[${index}].checks must be a non-empty array when present`);
        } else {
          const checkIDs = new Set();
          for (const [checkIndex, check] of stage.checks.entries()) {
            if (!JOURNEY_ID.test(check?.id ?? "")) {
              issues.push(`stages[${index}].checks[${checkIndex}].id is invalid`);
            } else if (checkIDs.has(check.id)) {
              issues.push(`stages[${index}].checks[${checkIndex}].id is duplicated`);
            } else {
              checkIDs.add(check.id);
            }
            requireSafeText(
              issues,
              check?.success_probe,
              `stages[${index}].checks[${checkIndex}].success_probe`,
            );
          }
        }
      }
    }
  }
  validateIdentifierBindings(issues, definition?.identifier_bindings, definition?.stages);
  return issues;
}

export function createIntegrationJourney(definition, input, options = {}) {
  const definitionIssues = validateJourneyDefinition(definition);
  if (definitionIssues.length > 0) {
    throw new Error(formatIssues("journey definition", definitionIssues));
  }
  assertSha(input?.base_sha, "base_sha");
  assertSha(input?.candidate_sha, "candidate_sha");
  if (!JOURNEY_ID.test(input?.journey_id ?? "")) {
    throw new Error("journey_id must be a lowercase identifier");
  }
  assertSafeText(input?.fixture_ref, "fixture_ref");
  assertSafeText(input?.fixture_reset_state, "fixture_reset_state");
  const now = options.now ?? new Date().toISOString();
  const preflight = {
    source_sha: input.candidate_sha,
    artifact_digest: nullableSafe(input.artifact_digest),
    generated_client_digest: nullableSafe(input.generated_client_digest),
    migration_head: nullableSafe(input.migration_head),
    configuration_digest: nullableSafe(input.configuration_digest),
    tls_endpoint: nullableSafe(input.tls_endpoint),
    tls_valid_until: nullableSafe(input.tls_valid_until),
    supervisor_health: nullableSafe(input.supervisor_health),
    evidence: [],
  };
  preflight.complete = preflightComplete(preflight);
  const journey = {
    schema_version: "integration-journey.v1",
    journey_id: input.journey_id,
    definition_id: definition.id,
    definition_digest: digest(definition),
    current_specs: [...definition.current_specs],
    boundary_groups: [...definition.boundary_groups],
    capabilities: structuredClone(definition.capabilities),
    base_sha: input.base_sha,
    candidate: {
      repo_sha: input.candidate_sha,
      working_repo_sha: input.working_repo_sha ?? input.candidate_sha,
      runtime_input_digest: input.runtime_input_digest ?? null,
      repair_batch: 0,
    },
    preflight,
    fixture: {
      ref: input.fixture_ref,
      reset_state: input.fixture_reset_state,
    },
    entry_condition: definition.entry_condition,
    terminal_condition: definition.terminal_condition,
    terminal_identifier_fields: [...definition.terminal_identifier_fields],
    identifier_bindings: structuredClone(definition.identifier_bindings),
    stages: structuredClone(definition.stages),
    stage_results: [],
    check_results: [],
    current_stage_id: definition.stages[0].id,
    current_check_id: firstStageCheckID(definition.stages[0]),
    first_broken_edge: null,
    repair_batches: [],
    preflight_rebindings: [],
    verification_corrections: [],
    failure_history: [],
    failure_class_corrections: [],
    time_policy: structuredClone(DEFAULT_JOURNEY_TIME_POLICY),
    edge_control: createEdgeControl(definition.stages[0].id, now),
    authority_gap: null,
    verdict: preflight.complete ? "INTEGRATION_READY" : "COMPONENT_COMPLETE",
    created_at: now,
    updated_at: now,
  };
  const issues = validateIntegrationJourney(journey);
  if (issues.length > 0) throw new Error(formatIssues("integration journey", issues));
  return journey;
}

export function validateIntegrationJourney(journey) {
  const issues = [];
  if (journey?.schema_version !== "integration-journey.v1") {
    issues.push("schema_version must be integration-journey.v1");
  }
  if (!JOURNEY_ID.test(journey?.journey_id ?? "")) issues.push("journey_id is invalid");
  if (!JOURNEY_ID.test(journey?.definition_id ?? "")) issues.push("definition_id is invalid");
  if (!/^[0-9a-f]{64}$/.test(journey?.definition_digest ?? "")) {
    issues.push("definition_digest must be a SHA-256 digest");
  }
  validateCurrentSpecs(issues, journey?.current_specs);
  validateBoundaryGroups(issues, journey?.boundary_groups, "boundary_groups");
  assertShaIssue(issues, journey?.base_sha, "base_sha");
  assertShaIssue(issues, journey?.candidate?.repo_sha, "candidate.repo_sha");
  if (journey?.candidate?.working_repo_sha !== undefined) {
    assertShaIssue(issues, journey.candidate.working_repo_sha, "candidate.working_repo_sha");
  }
  if (journey?.candidate?.runtime_input_digest !== undefined
    && journey.candidate.runtime_input_digest !== null
    && !/^[0-9a-f]{64}$/.test(journey.candidate.runtime_input_digest)) {
    issues.push("candidate.runtime_input_digest must be a SHA-256 digest");
  }
  if (!Number.isInteger(journey?.candidate?.repair_batch)
    || journey.candidate.repair_batch < 0) {
    issues.push("candidate.repair_batch must be a non-negative integer");
  }
  validatePreflight(issues, journey?.preflight, journey?.candidate?.repo_sha);
  requireSafeText(issues, journey?.fixture?.ref, "fixture.ref");
  requireSafeText(issues, journey?.fixture?.reset_state, "fixture.reset_state");
  requireSafeText(issues, journey?.entry_condition, "entry_condition");
  requireSafeText(issues, journey?.terminal_condition, "terminal_condition");
  validateIdentifierKeyList(issues, journey?.terminal_identifier_fields, "terminal_identifier_fields");
  validateIdentifierBindings(issues, journey?.identifier_bindings, journey?.stages);
  const definitionShape = {
    schema_version: "integration-journey-definition.v1",
    id: journey?.definition_id,
    summary: "Runtime copy validated through its ordered boundary fields.",
    current_specs: journey?.current_specs,
    boundary_groups: journey?.boundary_groups,
    capabilities: journey?.capabilities,
    entry_condition: journey?.entry_condition,
    terminal_condition: journey?.terminal_condition,
    terminal_identifier_fields: journey?.terminal_identifier_fields,
    identifier_bindings: journey?.identifier_bindings,
    stages: journey?.stages,
  };
  issues.push(...validateJourneyDefinition(definitionShape)
    .filter((issue) => issue !== "summary must be a non-empty safe string"));
  const stageIDs = new Set(array(journey?.stages).map((stage) => stage.id));
  const seenPassed = new Set();
  for (const [index, result] of array(journey?.stage_results).entries()) {
    if (!stageIDs.has(result?.stage_id)) issues.push(`stage_results[${index}].stage_id is unknown`);
    if (result?.status !== "passed") issues.push(`stage_results[${index}].status must be passed`);
    if (seenPassed.has(result?.stage_id)) issues.push(`stage_results[${index}].stage_id is duplicated`);
    seenPassed.add(result?.stage_id);
    assertShaIssue(issues, result?.candidate_sha, `stage_results[${index}].candidate_sha`);
    if (result?.candidate_sha && journey?.candidate?.repo_sha
      && result.candidate_sha !== journey.candidate.repo_sha) {
      issues.push(`stage_results[${index}].candidate_sha does not match the active candidate`);
    }
    validateEvidence(issues, result?.evidence, `stage_results[${index}].evidence`);
    validateIdentifiers(issues, result?.identifiers, `stage_results[${index}].identifiers`);
  }
  validateIdentifierContinuity(
    issues,
    journey?.identifier_bindings,
    journey?.stage_results,
    "stage_results",
  );
  validateJourneyCheckResults(issues, journey);
  if (journey?.first_broken_edge !== null) {
    validateBrokenEdge(issues, journey.first_broken_edge);
    if (journey.first_broken_edge?.candidate_sha !== journey?.candidate?.repo_sha) {
      issues.push("first_broken_edge.candidate_sha does not match the active candidate");
    }
  }
  if (journey?.time_policy !== undefined) {
    validateTimePolicy(issues, journey.time_policy);
  }
  if (journey?.edge_control !== undefined && journey.edge_control !== null) {
    validateEdgeControl(issues, journey.edge_control, journey?.time_policy);
    validateRepairLedger(issues, journey);
  }
  validateFailureHistory(issues, journey?.failure_history);
  validateFailureClassCorrections(issues, journey);
  if (Array.isArray(journey?.repair_batches)
    && journey?.candidate?.repair_batch !== journey.repair_batches.length) {
    issues.push("candidate.repair_batch must match repair_batches length");
  }
  validateVerificationCorrections(issues, journey);
  validateRepairBatchArchives(issues, journey);
  validatePreflightRebindings(issues, journey);
  if (!VERDICTS.has(journey?.verdict)) issues.push("verdict is invalid");
  if (journey?.authority_gap !== null) {
    requireSafeText(issues, journey.authority_gap?.missing_rule, "authority_gap.missing_rule");
    requireSafeText(issues, journey.authority_gap?.requested_owner, "authority_gap.requested_owner");
    requireSafeText(issues, journey.authority_gap?.recorded_at, "authority_gap.recorded_at");
  }
  validateTimestamp(issues, journey?.created_at, "created_at");
  validateTimestamp(issues, journey?.updated_at, "updated_at");
  if (journey?.edge_control) {
    if (Date.parse(journey.edge_control.last_progress_at) < Date.parse(journey.edge_control.started_at)) {
      issues.push("edge_control.last_progress_at cannot precede started_at");
    }
    if (Date.parse(journey.edge_control.last_progress_at) > Date.parse(journey?.updated_at)) {
      issues.push("edge_control.last_progress_at cannot exceed updated_at");
    }
    if (journey.edge_control.stopped_at
      && Date.parse(journey.edge_control.stopped_at) < Date.parse(journey.edge_control.started_at)) {
      issues.push("edge_control.stopped_at cannot precede started_at");
    }
  }
  validateJourneyStateCoherence(issues, journey);
  return issues;
}

export function recordJourneyPreflight(journey, values, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const effective = applyJourneyTimePolicy(journey, { now });
  assertMutableJourney(effective);
  if (effective.preflight?.complete) {
    throw new Error("candidate preflight is immutable once complete; rebind a new candidate to replace it");
  }
  const next = structuredClone(effective);
  for (const field of PREFLIGHT_FIELDS) {
    assertSafeText(values?.[field], field);
    next.preflight[field] = values[field];
  }
  next.preflight.source_sha = next.candidate.repo_sha;
  next.preflight.evidence = normalizeEvidence(values?.evidence);
  if (next.preflight.evidence.length === 0) {
    throw new Error("preflight evidence is required");
  }
  next.preflight.complete = true;
  if (!next.edge_control || next.edge_control.stage_id !== next.current_stage_id) {
    next.edge_control = createEdgeControl(next.current_stage_id, now);
  } else {
    recordEdgeProgress(next.edge_control, next.preflight.evidence, now, "candidate_preflight");
  }
  next.updated_at = now;
  next.verdict = next.stage_results.length === next.stages.length
    ? "VERTICAL_SLICE_GREEN"
    : "INTEGRATION_READY";
  return validated(next);
}

export function recordJourneyStage(journey, input, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const effective = applyJourneyTimePolicy(journey, { now });
  assertMutableJourney(effective);
  if (effective.first_broken_edge) {
    throw new Error(
      `BLOCKED_EDGE ${effective.first_broken_edge.stage_id} must be repaired and rebound before recording another stage`,
    );
  }
  if (!effective.preflight?.complete && input?.status !== "blocked") {
    throw new Error("candidate preflight must be complete before stage evidence is recorded");
  }
  const expectedStage = nextUnpassedStage(effective);
  if (!expectedStage) throw new Error("all journey stages are already complete");
  if (input?.stage_id !== expectedStage.id) {
    throw new Error(`journey stage order requires ${expectedStage.id}, not ${input?.stage_id ?? "missing"}`);
  }
  const evidence = normalizeEvidence(input?.evidence);
  if (evidence.length === 0) throw new Error("stage evidence is required");
  const next = structuredClone(effective);
  preserveEdgeFailureHistory(next);
  next.edge_control ??= createEdgeControl(expectedStage.id, now);
  if (input.status === "blocked") {
    if (!FAILURE_CLASSES.has(input?.failure_class)) {
      throw new Error("blocked stage requires a valid failure_class");
    }
    for (const field of ["expected", "observed", "owner", "narrow_repair"]) {
      assertSafeText(input?.[field], field);
    }
    let stateCheckpointDigest = null;
    if (["fixture", "evidence", "infrastructure"].includes(input.failure_class)) {
      stateCheckpointDigest = input?.state_checkpoint_digest;
      if (!/^[0-9a-f]{64}$/.test(stateCheckpointDigest ?? "")) {
        throw new Error(
          `${input.failure_class} failures require a durable state_checkpoint_digest`,
        );
      }
    }
    const failureFingerprint = failureFingerprintFor(expectedStage, input);
    const previousOccurrences = next.edge_control.failure_fingerprints
      .filter((item) => item.fingerprint === failureFingerprint).length;
    const failureRecord = {
      fingerprint: failureFingerprint,
      failure_class: input.failure_class,
      recorded_at: now,
      stage_id: expectedStage.id,
      candidate_sha: next.candidate.repo_sha,
    };
    next.edge_control.failure_fingerprints.push(failureRecord);
    appendFailureHistory(next, failureRecord);
    recordEdgeProgress(next.edge_control, evidence, now, "failure_evidence");
    next.first_broken_edge = {
      stage_id: expectedStage.id,
      producer_output: expectedStage.producer.output,
      transport: expectedStage.transport,
      consumer_precondition: expectedStage.required_state,
      expected: input.expected,
      observed: input.observed,
      failure_class: input.failure_class,
      owner: input.owner,
      narrow_repair: input.narrow_repair,
      evidence,
      failure_fingerprint: failureFingerprint,
      state_checkpoint_digest: stateCheckpointDigest,
      candidate_sha: next.candidate.repo_sha,
      recorded_at: now,
    };
    next.current_stage_id = expectedStage.id;
    if (input.failure_class === "external") {
      stopJourneyAtEdge(next, "EXTERNAL_BLOCKED", "external_dependency_unavailable", now);
    } else if (previousOccurrences >= 1) {
      const verdict = input.failure_class === "infrastructure" ? "INFRA_BLOCKED" : "STALLED";
      const reason = input.failure_class === "infrastructure"
        ? "same_infrastructure_failure_twice"
        : "same_failure_fingerprint_twice";
      stopJourneyAtEdge(next, verdict, reason, now);
    } else if (repairAttemptsForFingerprint(next, failureFingerprint)
      >= journeyTimePolicy(next).max_repair_attempts) {
      stopJourneyAtEdge(next, "STALLED", "repair_attempt_limit", now);
    } else {
      next.edge_control.state = "blocked";
      next.edge_control.stop_reason = null;
      next.edge_control.stopped_at = null;
      next.verdict = "BLOCKED_EDGE";
    }
    next.updated_at = now;
    return validated(next);
  }
  if (input.status !== "passed") throw new Error("stage status must be passed or blocked");
  const incompleteCheck = nextUnpassedCheck(effective, expectedStage);
  if (incompleteCheck) {
    throw new Error(
      `journey stage ${expectedStage.id} requires check ${incompleteCheck.id} before it can pass`,
    );
  }
  const identifiers = input?.identifiers ?? {};
  validateStageIdentifiers(expectedStage, identifiers);
  validateStageIdentifierContinuity(effective, expectedStage.id, identifiers);
  next.stage_results.push({
    stage_id: expectedStage.id,
    status: "passed",
    candidate_sha: next.candidate.repo_sha,
    identifiers: structuredClone(identifiers),
    evidence,
    recorded_at: now,
  });
  const upcoming = nextUnpassedStage(next);
  next.current_stage_id = upcoming?.id ?? null;
  next.current_check_id = upcoming ? firstUnpassedCheckID(next, upcoming) : null;
  next.edge_control = upcoming ? createEdgeControlFromLedger(next, upcoming.id, now) : null;
  next.verdict = upcoming ? "INTEGRATION_READY" : "VERTICAL_SLICE_GREEN";
  next.updated_at = now;
  if (!upcoming) validateTerminalAssertion(next);
  return validated(next);
}

export function rebindJourneyCandidate(journey, input, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const effective = applyJourneyTimePolicy(journey, { now });
  assertMutableJourney(effective);
  const preflightReplacement = !effective.first_broken_edge
    && effective.preflight?.complete === false
    && array(effective.stage_results).length === 0
    && array(effective.check_results).length === 0
    && effective.verdict === "COMPONENT_COMPLETE";
  if (!effective.first_broken_edge && !preflightReplacement) {
    throw new Error("candidate rebind requires an active BLOCKED_EDGE or an incomplete untouched preflight");
  }
  assertSha(input?.candidate_sha, "candidate_sha");
  if (input.candidate_sha === effective.candidate.repo_sha) {
    throw new Error("candidate rebind requires a new candidate SHA");
  }
  assertSafeText(input?.regression, "regression");
  assertSafeText(input?.checkpoint_evidence, "checkpoint_evidence");
  const next = structuredClone(effective);
  preserveEdgeFailureHistory(next);
  if (preflightReplacement) {
    next.preflight_rebindings ??= [];
    next.preflight_rebindings.push({
      previous_candidate_sha: next.candidate.repo_sha,
      previous_runtime_input_digest: next.candidate.runtime_input_digest,
      candidate_sha: input.candidate_sha,
      runtime_input_digest: input.runtime_input_digest ?? null,
      regression: input.regression,
      checkpoint_evidence: input.checkpoint_evidence,
      rebound_at: now,
    });
    next.candidate.repo_sha = input.candidate_sha;
    next.candidate.working_repo_sha = input.candidate_sha;
    next.candidate.runtime_input_digest = input.runtime_input_digest ?? null;
    next.current_stage_id = next.stages[0].id;
    next.current_check_id = firstStageCheckID(next.stages[0]);
    next.edge_control = createEdgeControlFromLedger(next, next.current_stage_id, now);
    next.preflight = emptyCandidatePreflight(input.candidate_sha);
    next.updated_at = now;
    return validated(next);
  }
  next.edge_control ??= createEdgeControl(next.current_stage_id, now);
  const policy = journeyTimePolicy(next);
  const failureFingerprint = next.first_broken_edge.failure_fingerprint;
  const fingerprintAttempts = repairAttemptsForFingerprint(next, failureFingerprint);
  if (fingerprintAttempts >= policy.max_repair_attempts) {
    throw new Error(`repair attempt limit reached (${policy.max_repair_attempts})`);
  }
  const attempt = fingerprintAttempts + 1;
  next.repair_batches.push({
    batch: next.candidate.repair_batch + 1,
    edge_attempt: attempt,
    reset_count: 1,
    previous_candidate_sha: next.candidate.repo_sha,
    candidate_sha: input.candidate_sha,
    broken_edge: next.first_broken_edge,
    regression: input.regression,
    checkpoint_evidence: input.checkpoint_evidence,
    completed_stage_results: structuredClone(next.stage_results),
    rebound_at: now,
  });
  next.candidate.repo_sha = input.candidate_sha;
  next.candidate.working_repo_sha = input.candidate_sha;
  next.candidate.runtime_input_digest = input.runtime_input_digest ?? null;
  next.candidate.repair_batch += 1;
  next.stage_results = [];
  next.check_results = [];
  next.current_stage_id = next.stages[0].id;
  next.current_check_id = firstStageCheckID(next.stages[0]);
  next.edge_control = createEdgeControlFromLedger(next, next.current_stage_id, now);
  next.preflight = emptyCandidatePreflight(input.candidate_sha);
  next.first_broken_edge = null;
  next.verdict = "COMPONENT_COMPLETE";
  next.updated_at = now;
  return validated(next);
}

export function continueJourneyVerificationDescendant(journey, input, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const effective = applyJourneyTimePolicy(journey, { now });
  const issues = validateIntegrationJourney(effective);
  if (issues.length > 0) throw new Error(formatIssues("integration journey", issues));
  if (effective.verdict === "VERTICAL_SLICE_GREEN") {
    throw new Error("green journeys are immutable");
  }
  const edge = effective.first_broken_edge;
  if (!edge || !["BLOCKED_EDGE", ...STOPPED_VERDICTS].includes(effective.verdict)) {
    throw new Error("verification continuation requires a recorded blocked or stopped edge");
  }
  const allowedFailure = ["fixture", "evidence"].includes(edge.failure_class)
    || (edge.failure_class === "infrastructure" && input?.control_only === true);
  if (!allowedFailure) {
    throw new Error(
      `verification continuation cannot bypass ${edge.failure_class} product or authority work`,
    );
  }
  const binding = input?.binding;
  if (!binding?.current
    || !["verification_only", "evidence_only"].includes(binding.classification)
    || binding.runtime_input_digest !== binding.candidate_runtime_input_digest) {
    throw new Error("verification continuation requires a byte-identical deployable runtime descendant");
  }
  assertSha(input?.working_repo_sha, "working_repo_sha");
  assertSafeText(input?.state_evidence, "state_evidence");
  assertSafeText(input?.resume_command, "resume_command");
  if (!/^[0-9a-f]{64}$/.test(input?.state_checkpoint_digest ?? "")) {
    throw new Error("a freshly verified state_checkpoint_digest is required");
  }
  const mayInitializeEmptyPreflightCheckpoint =
    edge.state_checkpoint_digest == null
    && input?.initialize_empty_state_checkpoint === true
    && input?.control_only === true
    && edge.failure_class === "evidence"
    && effective.edge_control?.stop_reason === "no_new_evidence_limit"
    && effective.preflight?.complete === false
    && array(effective.stage_results).length === 0
    && array(effective.check_results).length === 0;
  const priorStateCheckpointDigest = mayInitializeEmptyPreflightCheckpoint
    ? input.state_checkpoint_digest
    : edge.state_checkpoint_digest;
  if (!priorStateCheckpointDigest
    || input.state_checkpoint_digest !== priorStateCheckpointDigest) {
    throw new Error(
      "verification continuation requires the unchanged durable state/identifier checkpoint",
    );
  }
  const evidence = normalizeEvidence(input?.evidence);
  if (evidence.length === 0) throw new Error("verification continuation evidence is required");
  const prior = array(effective?.verification_corrections)
    .filter((correction) => correction?.failure_fingerprint === edge.failure_fingerprint);
  const limit = journeyTimePolicy(effective).max_verification_corrections;
  if (prior.length >= limit) {
    throw new Error(`verification correction limit reached (${limit})`);
  }
  const next = structuredClone(effective);
  preserveEdgeFailureHistory(next);
  next.verification_corrections ??= [];
  next.verification_corrections.push({
    sequence: prior.length + 1,
    failure_fingerprint: edge.failure_fingerprint,
    failure_class: edge.failure_class,
    failure_recorded_at: edge.recorded_at,
    control_only: input?.control_only === true,
    previous_working_repo_sha: next.candidate.working_repo_sha ?? next.candidate.repo_sha,
    working_repo_sha: input.working_repo_sha,
    runtime_input_digest: binding.runtime_input_digest,
    changed_paths: [...binding.changed_paths],
    journal_checkpoint_digest: journeyStateCheckpointDigest(next),
    prior_state_checkpoint_digest: priorStateCheckpointDigest,
    state_checkpoint_digest: input.state_checkpoint_digest,
    state_evidence: input.state_evidence,
    evidence,
    resume_command: input.resume_command,
    continued_at: now,
  });
  next.candidate.working_repo_sha = input.working_repo_sha;
  next.candidate.runtime_input_digest = binding.runtime_input_digest;
  next.first_broken_edge = null;
  next.edge_control ??= createEdgeControl(next.current_stage_id, now);
  next.edge_control.state = "active";
  next.edge_control.stop_reason = null;
  next.edge_control.stopped_at = null;
  next.edge_control.started_at = now;
  recordEdgeProgress(next.edge_control, evidence, now, "verification_correction");
  next.verdict = next.preflight?.complete ? "INTEGRATION_READY" : "COMPONENT_COMPLETE";
  next.updated_at = now;
  return validated(next);
}

export function correctJourneyFailureToEvidence(journey, input, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const effective = applyJourneyTimePolicy(journey, { now });
  assertMutableJourney(effective);
  const edge = effective.first_broken_edge;
  if (effective.verdict !== "BLOCKED_EDGE" || !edge) {
    throw new Error("failure classification correction requires an active BLOCKED_EDGE");
  }
  if (edge.failure_class !== "product") {
    throw new Error("only a coarse product failure can be corrected to evidence");
  }
  if (repairAttemptsForFingerprint(effective, edge.failure_fingerprint) !== 0) {
    throw new Error("failure classification cannot change after product repair begins");
  }
  const failedEvidence = validateWorkerEvidence(
    input?.failed_worker_evidence,
    "failed_worker_evidence",
  );
  const stateEvidence = validateWorkerEvidence(
    input?.state_worker_evidence,
    "state_worker_evidence",
  );
  if (failedEvidence.receipt.status !== "failed"
    || failedEvidence.receipt.exit_code === 0) {
    throw new Error("failure correction requires the active failed worker receipt");
  }
  if (failedEvidence.receipt.tree_sha !== edge.candidate_sha
    || failedEvidence.receipt.tree_sha !== effective.candidate.repo_sha) {
    throw new Error("failed worker receipt is not bound to the active candidate");
  }
  const failedObservation = failedEvidence.observations.find(
    (item) => item?.schema_version === "zapna.candidate-stack-failure.v1",
  );
  const failureClassification = failedObservation?.failure_diagnostic?.classification;
  const failedPhaseID = failedObservation?.failure_diagnostic?.phase_id;
  if (failedObservation?.candidate_sha !== edge.candidate_sha
    || !COARSE_EVIDENCE_FAILURES.has(failureClassification)
    || !Array.isArray(failedObservation?.failed_phase_ids)
    || failedObservation.failed_phase_ids.length !== 1
    || failedObservation.failed_phase_ids[0] !== failedPhaseID) {
    throw new Error("failed worker output is not an allowlisted unresolved causal diagnostic");
  }
  const failedJobEvidence = `worker-job:${failedEvidence.receipt.job_id}`;
  if (!array(edge.evidence).includes(failedJobEvidence)
    || !String(edge.observed).includes(failedEvidence.receipt.job_id)
    || !String(edge.observed).includes(failureClassification)) {
    throw new Error("failed worker receipt is not bound to the active broken edge");
  }
  if (stateEvidence.receipt.status !== "passed"
    || stateEvidence.receipt.exit_code !== 0
    || stateEvidence.receipt.tree_sha !== edge.candidate_sha
    || stateEvidence.receipt.fixture_digest !== "candidate-empty-readback-v1") {
    throw new Error("failure correction requires a passing candidate-bound empty-state receipt");
  }
  const emptyState = stateEvidence.observations.find(
    (item) => item?.schema_version === "zapna.empty-state-readback.v1",
  );
  if (emptyState?.candidate_sha !== edge.candidate_sha
    || emptyState?.fixture_state !== "candidate-project-absent"
    || emptyState?.containers !== 0
    || emptyState?.volumes !== 0
    || emptyState?.networks !== 0
    || emptyState?.secrets_root_present !== false
    || emptyState?.server_identifier_count !== 0
    || emptyState?.rollback_stack_stopped !== true
    || emptyState?.rollback_secrets_removed !== true) {
    throw new Error("empty-state worker output did not prove rollback and identifier absence");
  }
  const stateCheckpointDigest = digest({
    schema_version: "journey-state-checkpoint.v1",
    candidate_sha: edge.candidate_sha,
    observation: emptyState,
    worker_receipt_digest: stateEvidence.receipt_digest,
  });
  assertSafeText(input?.reason, "reason");
  const evidence = normalizeEvidence([
    ...array(input?.evidence),
    failedJobEvidence,
    `worker-job:${stateEvidence.receipt.job_id}`,
    `failure-classification:${failureClassification}`,
    `state-checkpoint:${stateCheckpointDigest}`,
  ]);
  const stage = array(effective.stages).find((item) => item.id === edge.stage_id);
  if (!stage) throw new Error("active failure stage is unknown");

  const next = structuredClone(effective);
  preserveEdgeFailureHistory(next);
  const original = structuredClone(next.first_broken_edge);
  const correctedFingerprint = failureFingerprintFor(stage, {
    failure_class: "evidence",
    expected: original.expected,
    observed: original.observed,
    owner: original.owner,
  });
  const correctedFailure = {
    fingerprint: correctedFingerprint,
    failure_class: "evidence",
    recorded_at: now,
    stage_id: original.stage_id,
    candidate_sha: original.candidate_sha,
  };
  next.edge_control.failure_fingerprints.push(correctedFailure);
  appendFailureHistory(next, correctedFailure);
  recordEdgeProgress(next.edge_control, evidence, now, "failure_class_correction");
  next.failure_class_corrections ??= [];
  next.failure_class_corrections.push({
    stage_id: original.stage_id,
    candidate_sha: original.candidate_sha,
    original_failure_fingerprint: original.failure_fingerprint,
    original_failure_class: original.failure_class,
    original_recorded_at: original.recorded_at,
    original_expected: original.expected,
    original_observed: original.observed,
    original_owner: original.owner,
    corrected_failure_fingerprint: correctedFingerprint,
    corrected_failure_class: "evidence",
    failure_classification: failureClassification,
    failed_phase_id: failedPhaseID,
    failed_worker_receipt: failedEvidence.receipt,
    failed_worker_receipt_digest: failedEvidence.receipt_digest,
    failed_output_digest: failedEvidence.output_digest,
    failed_structured_output: failedEvidence.observations,
    failed_observation: failedObservation,
    state_worker_receipt: stateEvidence.receipt,
    state_worker_receipt_digest: stateEvidence.receipt_digest,
    state_output_digest: stateEvidence.output_digest,
    state_structured_output: stateEvidence.observations,
    state_observation: emptyState,
    state_checkpoint_digest: stateCheckpointDigest,
    reason: input.reason,
    evidence,
    corrected_at: now,
  });
  next.first_broken_edge.failure_class = "evidence";
  next.first_broken_edge.failure_fingerprint = correctedFingerprint;
  next.first_broken_edge.state_checkpoint_digest = stateCheckpointDigest;
  next.first_broken_edge.evidence = normalizeEvidence([
    ...next.first_broken_edge.evidence,
    ...evidence,
  ]);
  next.first_broken_edge.recorded_at = now;
  next.updated_at = now;
  return validated(next);
}

export function setJourneyAuthorityGap(journey, input, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const effective = applyJourneyTimePolicy(journey, { now });
  assertMutableJourney(effective);
  assertSafeText(input?.missing_rule, "missing_rule");
  assertSafeText(input?.requested_owner, "requested_owner");
  const next = structuredClone(effective);
  next.authority_gap = {
    missing_rule: input.missing_rule,
    requested_owner: input.requested_owner,
    recorded_at: now,
  };
  next.edge_control ??= createEdgeControl(next.current_stage_id, now);
  ensureAuthorityBrokenEdge(next, input, now);
  stopJourneyAtEdge(next, "AUTHORITY_GAP", "missing_product_authority", now);
  next.updated_at = next.authority_gap.recorded_at;
  return validated(next);
}

function validateWorkerEvidence(value, name) {
  if (value?.source !== "remote-worker-status-and-logs") {
    throw new Error(`${name} must come from the remote worker status and logs commands`);
  }
  const receipt = canonicalWorkerReceipt(value?.receipt, `${name}.receipt`);
  if (typeof value?.logs !== "string" || value.logs.length === 0) {
    throw new Error(`${name}.logs are required`);
  }
  const jsonLines = [];
  const observations = [];
  for (const line of value.logs.replaceAll("\r", "").split("\n")) {
    if (!line.trimStart().startsWith("{")) continue;
    try {
      observations.push(JSON.parse(line));
      jsonLines.push(line);
    } catch {
      throw new Error(`${name}.logs contain malformed JSON output`);
    }
  }
  if (observations.length === 0) {
    throw new Error(`${name}.logs contain no structured worker output`);
  }
  const outputDigest = createHash("sha256")
    .update(`${jsonLines.join("\n")}\n`)
    .digest("hex");
  if (outputDigest !== receipt.stdout_sha256) {
    throw new Error(`${name}.logs do not match the durable stdout receipt`);
  }
  return {
    receipt,
    receipt_digest: digest(receipt),
    output_digest: outputDigest,
    observations,
  };
}

function canonicalWorkerReceipt(value, name) {
  if (value?.schema_version !== "worker-command-receipt.v1") {
    throw new Error(`${name}.schema_version is invalid`);
  }
  if (!WORKER_JOB_ID.test(value?.job_id ?? "")) {
    throw new Error(`${name}.job_id is invalid`);
  }
  if (!FULL_SHA.test(value?.tree_sha ?? "")) {
    throw new Error(`${name}.tree_sha is invalid`);
  }
  for (const field of ["command_digest", "stdout_sha256", "stderr_sha256"]) {
    if (!SHA256.test(value?.[field] ?? "")) {
      throw new Error(`${name}.${field} is invalid`);
    }
  }
  for (const field of ["worker_image", "fixture_digest"]) {
    assertSafeText(value?.[field], `${name}.${field}`);
  }
  for (const field of ["started_at", "ended_at"]) {
    if (!Number.isFinite(Date.parse(value?.[field]))) {
      throw new Error(`${name}.${field} is invalid`);
    }
  }
  if (!Number.isSafeInteger(value?.duration_ms) || value.duration_ms < 0) {
    throw new Error(`${name}.duration_ms is invalid`);
  }
  if (!Number.isSafeInteger(value?.exit_code)) {
    throw new Error(`${name}.exit_code is invalid`);
  }
  if (!["passed", "failed"].includes(value?.status)) {
    throw new Error(`${name}.status is invalid`);
  }
  if ((value.status === "passed") !== (value.exit_code === 0)) {
    throw new Error(`${name}.status and exit_code disagree`);
  }
  return {
    schema_version: value.schema_version,
    job_id: value.job_id,
    tree_sha: value.tree_sha,
    command_digest: value.command_digest,
    worker_image: value.worker_image,
    fixture_digest: value.fixture_digest,
    started_at: value.started_at,
    ended_at: value.ended_at,
    duration_ms: value.duration_ms,
    exit_code: value.exit_code,
    status: value.status,
    passed: value.passed ?? null,
    failed: value.failed ?? null,
    skipped: value.skipped ?? null,
    stdout_sha256: value.stdout_sha256,
    stderr_sha256: value.stderr_sha256,
  };
}

export function recordJourneyProgress(journey, input, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const effective = applyJourneyTimePolicy(journey, { now });
  assertMutableJourney(effective);
  if (!effective.preflight?.complete) {
    throw new Error("candidate preflight must be complete before edge progress is recorded");
  }
  if (input?.stage_id !== effective.current_stage_id) {
    throw new Error(`edge progress must target ${effective.current_stage_id}`);
  }
  const evidence = normalizeEvidence(input?.evidence);
  if (evidence.length === 0) throw new Error("edge progress requires new evidence");
  const next = structuredClone(effective);
  next.edge_control ??= createEdgeControl(next.current_stage_id, now);
  const progressDigest = digest(evidence);
  if (next.edge_control.progress_events.some((event) => event.evidence_digest === progressDigest)) {
    throw new Error("edge progress must contain genuinely new evidence");
  }
  recordEdgeProgress(next.edge_control, evidence, now, "edge_progress");
  next.updated_at = now;
  return validated(next);
}

export function recordJourneyCheck(journey, input, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const effective = applyJourneyTimePolicy(journey, { now });
  assertMutableJourney(effective);
  if (effective.first_broken_edge) {
    throw new Error(
      `BLOCKED_EDGE ${effective.first_broken_edge.stage_id} must be repaired before recording a check`,
    );
  }
  if (!effective.preflight?.complete) {
    throw new Error("candidate preflight must be complete before check evidence is recorded");
  }
  const stage = nextUnpassedStage(effective);
  if (!stage || input?.stage_id !== stage.id) {
    throw new Error(`journey check must target ${stage?.id ?? "no-active-stage"}`);
  }
  const expected = nextUnpassedCheck(effective, stage);
  if (!expected) throw new Error(`journey stage ${stage.id} has no incomplete checks`);
  if (input?.check_id !== expected.id) {
    throw new Error(`journey check order requires ${expected.id}, not ${input?.check_id ?? "missing"}`);
  }
  const evidence = normalizeEvidence(input?.evidence);
  if (evidence.length === 0) throw new Error("journey check evidence is required");
  assertSafeText(input?.resume_command, "resume_command");
  const identifiers = input?.identifiers ?? {};
  const identifierIssues = [];
  validateIdentifiers(identifierIssues, identifiers, "check identifiers");
  if (identifierIssues.length > 0) throw new Error(formatIssues("journey check", identifierIssues));
  const next = structuredClone(effective);
  next.check_results ??= [];
  next.check_results.push({
    stage_id: stage.id,
    check_id: expected.id,
    candidate_sha: next.candidate.repo_sha,
    artifact_digest: next.preflight.artifact_digest,
    identifiers: structuredClone(identifiers),
    evidence,
    resume_command: input.resume_command,
    recorded_at: now,
  });
  next.current_check_id = firstUnpassedCheckID(next, stage);
  validateResumeCommandForNextAction(input.resume_command, next, stage);
  next.edge_control ??= createEdgeControl(stage.id, now);
  recordEdgeProgress(next.edge_control, evidence, now, `check:${expected.id}`);
  next.updated_at = now;
  return validated(next);
}

export function applyJourneyTimePolicy(journey, options = {}) {
  const now = options.now ?? new Date().toISOString();
  const next = structuredClone(journey);
  if (!next.edge_control || STOPPED_VERDICTS.has(next.verdict)
    || next.verdict === "VERTICAL_SLICE_GREEN") {
    return next;
  }
  const policy = journeyTimePolicy(next);
  const edgeElapsed = elapsedMinutes(next.edge_control.started_at, now);
  const idleElapsed = elapsedMinutes(next.edge_control.last_progress_at, now);
  if (edgeElapsed >= policy.edge_ceiling_minutes) {
    ensureTimedBrokenEdge(next, "edge_time_limit", now);
    stopJourneyAtEdge(next, "STALLED", "edge_time_limit", now);
  } else if (idleElapsed >= policy.no_progress_minutes) {
    ensureTimedBrokenEdge(next, "no_new_evidence_limit", now);
    stopJourneyAtEdge(next, "STALLED", "no_new_evidence_limit", now);
  }
  if (next.verdict === "STALLED") next.updated_at = now;
  return validated(next);
}

export function summarizeJourney(journey, binding = { current: true }, options = {}) {
  const effective = applyJourneyTimePolicy(journey, options);
  const status = !binding.current
    ? "stale"
    : effective.verdict === "VERTICAL_SLICE_GREEN"
      ? "green"
      : effective.verdict === "BLOCKED_EDGE"
        ? "blocked"
        : effective.verdict === "STALLED"
          ? "stalled"
          : effective.verdict === "INFRA_BLOCKED"
            ? "infrastructure_blocked"
            : effective.verdict === "EXTERNAL_BLOCKED"
              ? "external_blocked"
              : effective.verdict === "AUTHORITY_GAP"
                ? "authority_gap"
                : "active";
  const policy = journeyTimePolicy(effective);
  const timebox = effective.edge_control
    ? {
        ...policy,
        edge_elapsed_minutes: elapsedMinutes(effective.edge_control.started_at, options.now),
        no_progress_minutes_elapsed: elapsedMinutes(
          effective.edge_control.last_progress_at,
          options.now,
        ),
        repair_attempts: effective.edge_control.repair_attempts,
        resets_by_attempt: [...effective.edge_control.reset_counts],
      }
    : null;
  const recordedResumeCommand = status === "active"
    ? recordedResumeCommandForCurrentCheck(effective)
    : null;
  return {
    journey_id: effective.journey_id,
    status,
    candidate_sha: effective.candidate.repo_sha,
    working_repo_sha: effective.candidate.working_repo_sha ?? effective.candidate.repo_sha,
    runtime_input_digest: effective.candidate.runtime_input_digest ?? null,
    current_stage_id: effective.current_stage_id,
    current_check_id: effective.current_check_id ?? null,
    verdict: effective.verdict,
    stop_reason: effective.edge_control?.stop_reason ?? null,
    timebox,
    first_broken_edge: effective.first_broken_edge
      ? {
          stage_id: effective.first_broken_edge.stage_id,
          failure_class: effective.first_broken_edge.failure_class,
          owner: effective.first_broken_edge.owner,
          narrow_repair: effective.first_broken_edge.narrow_repair,
          failure_fingerprint: effective.first_broken_edge.failure_fingerprint,
        }
      : null,
    resume_command: recordedResumeCommand
      ?? (effective.current_check_id
      ? `pnpm repo:journey:record --journey ${effective.journey_id} --stage ${effective.current_stage_id} --check ${effective.current_check_id} --check-pass --identifiers <allowlisted-key=value,...> --evidence <safe-ref,...> --resume-command <exact-next-command>`
      : status === "blocked"
      ? `pnpm repo:context --intent "repair ${effective.first_broken_edge.stage_id}" --mode implement --journey ${effective.journey_id}`
      : ["stalled", "infrastructure_blocked", "external_blocked", "authority_gap"].includes(status)
        ? `pnpm repo:journey:status --journey ${effective.journey_id}`
      : status === "green"
        ? `pnpm repo:journey:check --journey ${effective.journey_id} --claim vertical_slice_green`
        : `pnpm repo:journey:status --journey ${effective.journey_id}`),
  };
}

export async function readJourneyState(root, reference) {
  const path = resolveJourneyPath(root, reference);
  const journey = JSON.parse(await readFile(path, "utf8"));
  const issues = validateIntegrationJourney(journey);
  if (issues.length > 0) throw new Error(formatIssues("integration journey", issues));
  return { journey, path };
}

export async function writeJourneyState(root, journey, reference = journey.journey_id) {
  const issues = validateIntegrationJourney(journey);
  if (issues.length > 0) throw new Error(formatIssues("integration journey", issues));
  const path = resolveJourneyPath(root, reference);
  await atomicJson(path, journey);
  return path;
}

export function resolveJourneyPath(root, reference) {
  if (!reference) throw new Error("journey reference is required");
  const value = String(reference);
  if (isAbsolute(value)) return value;
  if (value.includes("/") || value.includes("\\") || value.endsWith(".json")) {
    return resolve(root, value);
  }
  if (!JOURNEY_ID.test(value)) throw new Error("journey reference is invalid");
  return join(root, ...DEFAULT_JOURNEY_DIRECTORY.split("/"), `${value}.json`);
}

export async function validateJourneyBinding(root, journey, currentSha) {
  assertSha(currentSha, "current repository SHA");
  const dirtyPaths = await gitWorkingTreePaths(root);
  const dirtyGroups = groupJourneyPaths(dirtyPaths);
  if (dirtyGroups.runtime_affecting.length > 0) {
    return {
      current: false,
      classification: "runtime_affecting",
      reason: "dirty deployable runtime inputs are not part of the candidate binding",
      changed_paths: dirtyGroups.runtime_affecting,
      working_tree_paths: dirtyPaths,
      dirty_paths_by_classification: dirtyGroups,
    };
  }
  if (journey.candidate.repo_sha === currentSha) {
    const runtimeInputDigest = await computeJourneyRuntimeInputDigest(root, currentSha);
    if (journey.candidate.runtime_input_digest
      && journey.candidate.runtime_input_digest !== runtimeInputDigest) {
      return {
        current: false,
        classification: "runtime_affecting",
        reason: "stored runtime-input digest does not match the candidate tree",
        changed_paths: dirtyPaths,
      };
    }
    return {
      current: true,
      classification: "exact_candidate",
      runtime_input_digest: runtimeInputDigest,
      candidate_runtime_input_digest: runtimeInputDigest,
      changed_paths: [],
      working_tree_paths: dirtyPaths,
      dirty_paths_by_classification: dirtyGroups,
      paths_by_classification: groupJourneyPaths([]),
      evidence_only: false,
      verification_only: false,
    };
  }
  const classification = await classifyJourneyDescendant(
    root,
    journey.candidate.repo_sha,
    currentSha,
  );
  return {
    ...classification,
    working_tree_paths: dirtyPaths,
    dirty_paths_by_classification: dirtyGroups,
    evidence_only:
      classification.current && classification.classification === "evidence_only",
    verification_only:
      classification.current && classification.classification === "verification_only",
  };
}

export function buildJourneyReceipt(journey) {
  if (!["VERTICAL_SLICE_GREEN", "BLOCKED_EDGE", ...STOPPED_VERDICTS].includes(journey?.verdict)) {
    throw new Error("only green or blocked journeys can produce a sanitized receipt");
  }
  const issues = validateIntegrationJourney(journey);
  if (issues.length > 0) throw new Error(formatIssues("integration journey", issues));
  const terminal = journey.stage_results.at(-1);
  return {
    schema_version: "integration-journey-receipt.v1",
    journey_id: journey.journey_id,
    definition_id: journey.definition_id,
    definition_digest: journey.definition_digest,
    current_specs: [...journey.current_specs],
    boundary_groups: [...journey.boundary_groups],
    base_sha: journey.base_sha,
    candidate_sha: journey.candidate.repo_sha,
    candidate_binding: {
      working_repo_sha: journey.candidate.working_repo_sha ?? journey.candidate.repo_sha,
      runtime_input_digest: journey.candidate.runtime_input_digest ?? null,
      artifact_digest: journey.preflight.artifact_digest,
      generated_client_digest: journey.preflight.generated_client_digest,
      migration_head: journey.preflight.migration_head,
      configuration_digest: journey.preflight.configuration_digest,
    },
    fixture_ref: journey.fixture.ref,
    verdict: journey.verdict,
    preflight_evidence: [...journey.preflight.evidence],
    stage_evidence: journey.stage_results.map((result) => ({
      stage_id: result.stage_id,
      identifiers: structuredClone(result.identifiers),
      evidence: [...result.evidence],
    })),
    check_evidence: array(journey.check_results).map((result) => ({
      stage_id: result.stage_id,
      check_id: result.check_id,
      artifact_digest: result.artifact_digest,
      identifiers: structuredClone(result.identifiers),
      evidence: [...result.evidence],
      resume_command: result.resume_command,
    })),
    terminal_assertion: journey.verdict === "VERTICAL_SLICE_GREEN"
      ? pickIdentifiers(terminal?.identifiers, journey.terminal_identifier_fields)
      : null,
    first_broken_edge: journey.first_broken_edge
      ? {
          stage_id: journey.first_broken_edge.stage_id,
          failure_class: journey.first_broken_edge.failure_class,
          owner: journey.first_broken_edge.owner,
          failure_fingerprint: journey.first_broken_edge.failure_fingerprint ?? null,
          state_checkpoint_digest:
            journey.first_broken_edge.state_checkpoint_digest ?? null,
          evidence: [...journey.first_broken_edge.evidence],
        }
      : null,
    authority_gap: journey.authority_gap,
    time_management: journey.edge_control
      ? {
          policy: journeyTimePolicy(journey),
          repair_attempts: journey.edge_control.repair_attempts,
          resets_by_attempt: [...journey.edge_control.reset_counts],
          failure_fingerprints: journey.edge_control.failure_fingerprints
            .map((item) => item.fingerprint),
          stop_reason: journey.edge_control.stop_reason,
        }
      : null,
    recorded_at: journey.updated_at,
  };
}

export function validateJourneyReceipt(receipt) {
  const issues = [];
  if (receipt?.schema_version !== "integration-journey-receipt.v1") {
    issues.push("schema_version must be integration-journey-receipt.v1");
  }
  if (!JOURNEY_ID.test(receipt?.journey_id ?? "")) issues.push("journey_id is invalid");
  if (!JOURNEY_ID.test(receipt?.definition_id ?? "")) issues.push("definition_id is invalid");
  if (!/^[0-9a-f]{64}$/.test(receipt?.definition_digest ?? "")) {
    issues.push("definition_digest is invalid");
  }
  validateCurrentSpecs(issues, receipt?.current_specs);
  validateBoundaryGroups(issues, receipt?.boundary_groups, "boundary_groups");
  assertShaIssue(issues, receipt?.base_sha, "base_sha");
  assertShaIssue(issues, receipt?.candidate_sha, "candidate_sha");
  if (receipt?.verdict === "VERTICAL_SLICE_GREEN" && receipt?.candidate_binding === undefined) {
    issues.push("green receipts require candidate_binding");
  }
  if (receipt?.candidate_binding !== undefined) {
    assertShaIssue(
      issues,
      receipt.candidate_binding?.working_repo_sha,
      "candidate_binding.working_repo_sha",
    );
    if (receipt?.verdict === "VERTICAL_SLICE_GREEN"
      && !/^[0-9a-f]{64}$/.test(receipt.candidate_binding?.runtime_input_digest ?? "")) {
      issues.push("candidate_binding.runtime_input_digest is invalid");
    } else if (receipt.candidate_binding?.runtime_input_digest !== null
      && !/^[0-9a-f]{64}$/.test(receipt.candidate_binding?.runtime_input_digest ?? "")) {
      issues.push("candidate_binding.runtime_input_digest is invalid");
    }
    for (const field of [
      "artifact_digest",
      "generated_client_digest",
      "migration_head",
      "configuration_digest",
    ]) {
      requireSafeText(issues, receipt.candidate_binding?.[field], `candidate_binding.${field}`);
    }
  }
  requireSafeText(issues, receipt?.fixture_ref, "fixture_ref");
  if (!["VERTICAL_SLICE_GREEN", "BLOCKED_EDGE", ...STOPPED_VERDICTS].includes(receipt?.verdict)) {
    issues.push("receipt verdict is invalid");
  }
  validateEvidence(issues, receipt?.preflight_evidence, "preflight_evidence");
  if (!Array.isArray(receipt?.stage_evidence)) {
    issues.push("stage_evidence must be an array");
  } else {
    for (const [index, stage] of receipt.stage_evidence.entries()) {
      if (!JOURNEY_ID.test(stage?.stage_id ?? "")) issues.push(`stage_evidence[${index}].stage_id is invalid`);
      validateIdentifiers(issues, stage?.identifiers, `stage_evidence[${index}].identifiers`);
      validateEvidence(issues, stage?.evidence, `stage_evidence[${index}].evidence`);
    }
  }
  if (receipt?.check_evidence !== undefined) {
    if (!Array.isArray(receipt.check_evidence)) {
      issues.push("check_evidence must be an array");
    } else {
      for (const [index, check] of receipt.check_evidence.entries()) {
        if (!JOURNEY_ID.test(check?.stage_id ?? "")) {
          issues.push(`check_evidence[${index}].stage_id is invalid`);
        }
        if (!JOURNEY_ID.test(check?.check_id ?? "")) {
          issues.push(`check_evidence[${index}].check_id is invalid`);
        }
        requireSafeText(issues, check?.artifact_digest, `check_evidence[${index}].artifact_digest`);
        validateIdentifiers(issues, check?.identifiers, `check_evidence[${index}].identifiers`);
        validateEvidence(issues, check?.evidence, `check_evidence[${index}].evidence`);
        requireSafeText(issues, check?.resume_command, `check_evidence[${index}].resume_command`);
      }
    }
  }
  if (receipt?.verdict === "VERTICAL_SLICE_GREEN") {
    validateIdentifiers(issues, receipt?.terminal_assertion, "terminal_assertion");
    if (receipt?.first_broken_edge !== null) {
      issues.push("green receipt must not contain first_broken_edge");
    }
    if (!Array.isArray(receipt?.stage_evidence) || receipt.stage_evidence.length === 0) {
      issues.push("green receipt requires stage evidence");
    }
  } else {
    if (!receipt?.first_broken_edge) issues.push("blocked receipt requires first_broken_edge");
    if (receipt?.terminal_assertion !== null) {
      issues.push("blocked receipt must not contain terminal_assertion");
    }
  }
  if (receipt?.authority_gap !== null && receipt?.authority_gap !== undefined) {
    requireSafeText(issues, receipt.authority_gap?.missing_rule, "authority_gap.missing_rule");
    requireSafeText(issues, receipt.authority_gap?.requested_owner, "authority_gap.requested_owner");
  }
  if (receipt?.time_management !== null && receipt?.time_management !== undefined) {
    validateReceiptTimeManagement(issues, receipt.time_management);
  }
  requireSafeText(issues, receipt?.recorded_at, "recorded_at");
  return issues;
}

export async function writeJourneyReceipt(path, receipt) {
  const issues = validateJourneyReceipt(receipt);
  if (issues.length > 0) throw new Error(formatIssues("journey receipt", issues));
  await atomicJson(path, receipt);
}

export async function checkChangedJourneyEvidence(input) {
  const vertical = detectVerticalChange(input.paths);
  const addedPlans = array(input.added_paths)
    .filter((path) => normalizePath(path).startsWith("docs/plans/"));
  if (!vertical.required) {
    const localPlanCheck = await checkLocalPlanCreation(input.root, addedPlans);
    return {
      schema_version: "integration-journey-check.v1",
      required: false,
      passed: localPlanCheck.passed,
      code: localPlanCheck.code,
      reasons: vertical.reasons,
      boundary_groups: vertical.boundary_groups,
      receipt: null,
    };
  }
  const receipts = await loadReceipts(input.root, input.receipt_directory);
  for (const item of receipts) {
    if (item.issues.length > 0 || item.receipt.verdict !== "VERTICAL_SLICE_GREEN") continue;
    if (addedPlans.length > 0 && !item.receipt.authority_gap) continue;
    if (!vertical.boundary_groups.every((group) =>
      item.receipt.boundary_groups.includes(group))) {
      continue;
    }
    if (await receiptBindsToRange(input.root, item.receipt, input.base, input.head)) {
      return {
        schema_version: "integration-journey-check.v1",
        required: true,
        passed: true,
        code: "VERTICAL_SLICE_GREEN",
        reasons: vertical.reasons,
        boundary_groups: vertical.boundary_groups,
        receipt: item.path,
      };
    }
  }
  return {
    schema_version: "integration-journey-check.v1",
    required: true,
    passed: false,
    code: receipts.find((item) =>
      item.issues.length === 0
      && ["BLOCKED_EDGE", ...STOPPED_VERDICTS].includes(item.receipt?.verdict))?.receipt?.verdict
      ?? "JOURNEY_RECEIPT_REQUIRED",
    reasons: vertical.reasons,
    boundary_groups: vertical.boundary_groups,
    receipt: null,
  };
}

export function checkJourneyClaim(journey, claim) {
  const issues = validateIntegrationJourney(journey);
  if (issues.length > 0) {
    return { passed: false, code: "JOURNEY_INVALID", issues };
  }
  if (claim === "component_complete") {
    return { passed: true, code: "COMPONENT_COMPLETE", issues: [] };
  }
  if (claim === "vertical_slice_green") {
    return journey.verdict === "VERTICAL_SLICE_GREEN"
      ? { passed: true, code: "VERTICAL_SLICE_GREEN", issues: [] }
      : { passed: false, code: journey.verdict, issues: [] };
  }
  if (claim === "release_ready") {
    return {
      passed: false,
      code: "HUMAN_RELEASE_APPROVAL_REQUIRED",
      issues: [],
    };
  }
  return { passed: false, code: "JOURNEY_CLAIM_INVALID", issues: [] };
}

async function loadReceipts(root, directory = DEFAULT_RECEIPT_DIRECTORY) {
  const absolute = resolve(root, directory);
  let entries;
  try {
    entries = await readdir(absolute, { withFileTypes: true });
  } catch (error) {
    if (error.code === "ENOENT") return [];
    throw error;
  }
  const receipts = [];
  for (const entry of entries.filter((item) => item.isFile() && item.name.endsWith(".json"))) {
    const path = join(absolute, entry.name);
    try {
      const receipt = JSON.parse(await readFile(path, "utf8"));
      const issues = validateJourneyReceipt(receipt);
      try {
        const definition = await loadJourneyDefinition(root, receipt.definition_id);
        issues.push(...validateReceiptAgainstDefinition(receipt, definition));
      } catch (error) {
        issues.push(error.message);
      }
      receipts.push({
        path: normalizePath(relativeToRoot(root, path)),
        receipt,
        issues,
      });
    } catch (error) {
      receipts.push({ path, receipt: null, issues: [error.message] });
    }
  }
  return receipts;
}

async function receiptBindsToRange(root, receipt, base, head) {
  if (!FULL_SHA.test(base ?? "") || !FULL_SHA.test(head ?? "")) return false;
  if (!await gitIsAncestor(root, base, receipt.candidate_sha)) return false;
  if (!await gitIsAncestor(root, receipt.candidate_sha, head)) return false;
  if (!await gitIsAncestor(root, receipt.base_sha, receipt.candidate_sha)) return false;
  if (!receipt?.candidate_binding?.runtime_input_digest
    || !receipt?.candidate_binding?.artifact_digest
    || !receipt?.candidate_binding?.generated_client_digest
    || !receipt?.candidate_binding?.migration_head
    || !receipt?.candidate_binding?.configuration_digest) return false;
  const candidateRuntimeDigest = await computeJourneyRuntimeInputDigest(
    root,
    receipt.candidate_sha,
  );
  if (candidateRuntimeDigest !== receipt.candidate_binding.runtime_input_digest) return false;
  if (receipt.candidate_sha === head) return true;
  const classification = await classifyJourneyDescendant(root, receipt.candidate_sha, head);
  return classification.current;
}

export function validateReceiptAgainstDefinition(receipt, definition) {
  const issues = [];
  if (receipt?.definition_digest !== digest(definition)) {
    issues.push("receipt definition digest does not match the checked-in definition");
  }
  if (JSON.stringify(receipt?.current_specs) !== JSON.stringify(definition?.current_specs)) {
    issues.push("receipt current_specs do not match the checked-in definition");
  }
  if (JSON.stringify(receipt?.boundary_groups) !== JSON.stringify(definition?.boundary_groups)) {
    issues.push("receipt boundary_groups do not match the checked-in definition");
  }
  const evidenceIDs = array(receipt?.stage_evidence).map((stage) => stage.stage_id);
  const definitionIDs = array(definition?.stages).map((stage) => stage.id);
  const expectedChecks = array(definition?.stages).flatMap((stage) =>
    stageChecks(stage).map((check) => `${stage.id}:${check.id}`));
  const actualChecks = array(receipt?.check_evidence).map((check) =>
    `${check?.stage_id}:${check?.check_id}`);
  const expectedCheckPrefix = expectedChecks.slice(0, actualChecks.length);
  if (JSON.stringify(actualChecks) !== JSON.stringify(expectedCheckPrefix)) {
    issues.push("receipt check evidence must be the ordered definition-check prefix");
  }
  validateIdentifierContinuity(
    issues,
    definition?.identifier_bindings,
    receipt?.stage_evidence,
    "stage_evidence",
  );
  if (receipt?.verdict === "VERTICAL_SLICE_GREEN") {
    if (JSON.stringify(evidenceIDs) !== JSON.stringify(definitionIDs)) {
      issues.push("green receipt must contain every definition stage in order");
    }
    if (JSON.stringify(actualChecks) !== JSON.stringify(expectedChecks)) {
      issues.push("green receipt must contain every definition check in order");
    }
    const terminalKeys = Object.keys(receipt?.terminal_assertion ?? {}).sort();
    const expectedTerminalKeys = [...array(definition?.terminal_identifier_fields)].sort();
    if (JSON.stringify(terminalKeys) !== JSON.stringify(expectedTerminalKeys)) {
      issues.push("green receipt terminal assertion does not match the definition");
    }
  } else {
    const blockedIndex = definitionIDs.indexOf(receipt?.first_broken_edge?.stage_id);
    if (blockedIndex < 0) {
      issues.push("blocked receipt names a stage outside the definition");
    } else if (JSON.stringify(evidenceIDs) !== JSON.stringify(definitionIDs.slice(0, blockedIndex))) {
      issues.push("blocked receipt evidence must be the completed prefix before the broken edge");
    }
  }
  return issues;
}

async function checkLocalPlanCreation(root, addedPlans) {
  if (addedPlans.length === 0) return { passed: true, code: "NOT_APPLICABLE" };
  const directory = join(root, ...DEFAULT_JOURNEY_DIRECTORY.split("/"));
  let entries;
  try {
    entries = await readdir(directory, { withFileTypes: true });
  } catch (error) {
    if (error.code === "ENOENT") return { passed: true, code: "NOT_APPLICABLE" };
    throw error;
  }
  for (const entry of entries.filter((item) => item.isFile() && item.name.endsWith(".json"))) {
    const journey = JSON.parse(await readFile(join(directory, entry.name), "utf8"));
    if (!["VERTICAL_SLICE_GREEN"].includes(journey.verdict) && !journey.authority_gap) {
      return { passed: false, code: "ACTIVE_JOURNEY_PLAN_FORBIDDEN" };
    }
  }
  return { passed: true, code: "NOT_APPLICABLE" };
}

function journeyTimePolicy(journey) {
  return {
    ...DEFAULT_JOURNEY_TIME_POLICY,
    ...(journey?.time_policy ?? {}),
  };
}

function validateTimePolicy(issues, policy) {
  const effective = {
    ...DEFAULT_JOURNEY_TIME_POLICY,
    ...(policy ?? {}),
  };
  for (const field of [
    "no_progress_minutes",
    "edge_ceiling_minutes",
    "max_repair_attempts",
    "max_resets_per_attempt",
    "max_verification_corrections",
  ]) {
    if (!Number.isInteger(effective[field]) || effective[field] <= 0) {
      issues.push(`time_policy.${field} must be a positive integer`);
    } else if (policy?.[field] !== undefined
      && effective[field] !== DEFAULT_JOURNEY_TIME_POLICY[field]) {
      issues.push(`time_policy.${field} must remain ${DEFAULT_JOURNEY_TIME_POLICY[field]}`);
    }
  }
  if (Number.isInteger(effective.no_progress_minutes)
    && Number.isInteger(effective.edge_ceiling_minutes)
    && effective.no_progress_minutes >= effective.edge_ceiling_minutes) {
    issues.push("time_policy.no_progress_minutes must be lower than edge_ceiling_minutes");
  }
  if (effective.max_resets_per_attempt !== 1) {
    issues.push("time_policy.max_resets_per_attempt must remain 1");
  }
}

function validateReceiptTimeManagement(issues, value) {
  validateTimePolicy(issues, value?.policy);
  if (!Number.isInteger(value?.repair_attempts) || value.repair_attempts < 0) {
    issues.push("time_management.repair_attempts must be a non-negative integer");
  }
  if (!Array.isArray(value?.resets_by_attempt)
    || value.resets_by_attempt.length !== value?.repair_attempts) {
    issues.push("time_management.resets_by_attempt must contain one entry per repair attempt");
  }
  for (const [index, count] of array(value?.resets_by_attempt).entries()) {
    if (!Number.isInteger(count)
      || count < 0
      || count > (value?.policy?.max_resets_per_attempt ?? 0)) {
      issues.push(`time_management.resets_by_attempt[${index}] is invalid`);
    }
  }
  if (!Array.isArray(value?.failure_fingerprints)) {
    issues.push("time_management.failure_fingerprints must be an array");
  } else {
    for (const [index, fingerprint] of value.failure_fingerprints.entries()) {
      if (!/^[0-9a-f]{64}$/.test(fingerprint ?? "")) {
        issues.push(`time_management.failure_fingerprints[${index}] is invalid`);
      }
    }
  }
  if (value?.stop_reason !== null) {
    requireSafeText(issues, value?.stop_reason, "time_management.stop_reason");
  }
}

function validateRepairLedger(issues, journey) {
  const batches = array(journey?.repair_batches)
    .filter((batch) => batch?.broken_edge?.stage_id === journey.edge_control.stage_id);
  if (batches.length !== journey.edge_control.repair_attempts) {
    issues.push("edge_control.repair_attempts must match repair batches for the active edge");
  }
  const resetCounts = batches.map((batch) => batch?.reset_count ?? 0);
  if (JSON.stringify(resetCounts) !== JSON.stringify(journey.edge_control.reset_counts)) {
    issues.push("edge_control.reset_counts must match the active edge repair ledger");
  }
  const fingerprints = new Set(
    journey.edge_control.failure_fingerprints.map((item) => item.fingerprint),
  );
  const attemptsByFingerprint = new Map();
  for (const [index, batch] of batches.entries()) {
    const fingerprint = batch?.broken_edge?.failure_fingerprint;
    const expectedAttempt = (attemptsByFingerprint.get(fingerprint) ?? 0) + 1;
    attemptsByFingerprint.set(fingerprint, expectedAttempt);
    if (batch?.edge_attempt !== expectedAttempt) {
      issues.push(`repair_batches active edge attempt ${index + 1} is out of order for its fingerprint`);
    }
    if (batch?.reset_count !== 1) {
      issues.push(`repair_batches active edge attempt ${index + 1} must record one reset`);
    }
    if (fingerprint && !fingerprints.has(fingerprint)) {
      issues.push(`repair_batches active edge attempt ${index + 1} lost its failure fingerprint`);
    }
  }
  const failuresByFingerprint = new Map();
  for (const failure of journey.edge_control.failure_fingerprints) {
    const recorded = failuresByFingerprint.get(failure.fingerprint) ?? [];
    recorded.push(failure);
    failuresByFingerprint.set(failure.fingerprint, recorded);
  }
  const unresolvedDuplicate = [...failuresByFingerprint.entries()].some(
    ([fingerprint, failures]) => {
      if (failures.length < 2) return false;
      const latestFailure = failures.at(-1);
      return !array(journey?.verification_corrections).some((correction) =>
        correction?.failure_fingerprint === fingerprint
        && correction?.failure_class === latestFailure?.failure_class
        && correction?.failure_recorded_at === latestFailure?.recorded_at
        && (correction?.failure_class !== "infrastructure" || correction?.control_only === true)
        && Date.parse(correction?.continued_at) > Date.parse(latestFailure?.recorded_at));
    },
  );
  if (unresolvedDuplicate && !STOPPED_VERDICTS.has(journey.verdict)) {
    issues.push("a repeated failure fingerprint requires a stopped journey");
  }
  const activeFingerprint = journey?.first_broken_edge?.failure_fingerprint;
  if (activeFingerprint
    && repairAttemptsForFingerprint(journey, activeFingerprint)
      >= journeyTimePolicy(journey).max_repair_attempts
    && journey.verdict === "BLOCKED_EDGE") {
    issues.push("an edge blocked after the final repair attempt must be stopped");
  }
}

function createEdgeControl(stageID, now) {
  assertSafeText(stageID, "edge stage");
  assertTimestamp(now, "edge start");
  return {
    stage_id: stageID,
    started_at: now,
    last_progress_at: now,
    repair_attempts: 0,
    reset_counts: [],
    failure_fingerprints: [],
    progress_events: [],
    state: "active",
    stop_reason: null,
    stopped_at: null,
  };
}

function createEdgeControlFromLedger(journey, stageID, now) {
  const control = createEdgeControl(stageID, now);
  const batches = array(journey?.repair_batches)
    .filter((batch) => batch?.broken_edge?.stage_id === stageID);
  control.repair_attempts = batches.length;
  control.reset_counts = batches.map((batch) => batch.reset_count);
  control.failure_fingerprints = batches
    .filter((batch) => batch?.broken_edge?.failure_fingerprint)
    .map((batch) => ({
      fingerprint: batch.broken_edge.failure_fingerprint,
      failure_class: batch.broken_edge.failure_class,
      recorded_at: batch.broken_edge.recorded_at,
    }));
  return control;
}

function appendFailureHistory(journey, failure) {
  journey.failure_history ??= [];
  const historicalFailure = {
    fingerprint: failure?.fingerprint,
    failure_class: failure?.failure_class,
    recorded_at: failure?.recorded_at,
    stage_id: failure?.stage_id ?? journey?.edge_control?.stage_id ?? journey?.current_stage_id,
    candidate_sha: failure?.candidate_sha ?? journey?.candidate?.repo_sha,
  };
  const duplicate = journey.failure_history.some((recorded) =>
    recorded?.fingerprint === historicalFailure.fingerprint
    && recorded?.failure_class === historicalFailure.failure_class
    && recorded?.recorded_at === historicalFailure.recorded_at);
  if (!duplicate) journey.failure_history.push(historicalFailure);
}

function preserveEdgeFailureHistory(journey) {
  for (const failure of array(journey?.edge_control?.failure_fingerprints)) {
    appendFailureHistory(journey, failure);
  }
}

function journeyFailureHistory(journey) {
  const failures = [];
  const seen = new Set();
  for (const failure of [
    ...array(journey?.failure_history),
    ...array(journey?.edge_control?.failure_fingerprints),
    ...array(journey?.repair_batches)
      .map((batch) => batch?.broken_edge)
      .filter(Boolean)
      .map((edge) => ({
        fingerprint: edge.failure_fingerprint,
        failure_class: edge.failure_class,
        recorded_at: edge.recorded_at,
        stage_id: edge.stage_id,
        candidate_sha: edge.candidate_sha,
      })),
  ]) {
    const key = `${failure?.fingerprint ?? ""}\u0000${failure?.failure_class ?? ""}\u0000${failure?.recorded_at ?? ""}`;
    if (seen.has(key)) continue;
    seen.add(key);
    failures.push(failure);
  }
  return failures;
}

function validateFailureHistory(issues, history) {
  if (history === undefined) return;
  if (!Array.isArray(history)) {
    issues.push("failure_history must be an array");
    return;
  }
  const seen = new Set();
  for (const [index, failure] of history.entries()) {
    const name = `failure_history[${index}]`;
    if (!/^[0-9a-f]{64}$/.test(failure?.fingerprint ?? "")) {
      issues.push(`${name}.fingerprint is invalid`);
    }
    if (!FAILURE_CLASSES.has(failure?.failure_class)) {
      issues.push(`${name}.failure_class is invalid`);
    }
    validateTimestamp(issues, failure?.recorded_at, `${name}.recorded_at`);
    if (!JOURNEY_ID.test(failure?.stage_id ?? "")) {
      issues.push(`${name}.stage_id is invalid`);
    }
    assertShaIssue(issues, failure?.candidate_sha, `${name}.candidate_sha`);
    const key = `${failure?.fingerprint ?? ""}\u0000${failure?.failure_class ?? ""}\u0000${failure?.recorded_at ?? ""}`;
    if (seen.has(key)) issues.push(`${name} is duplicated`);
    seen.add(key);
  }
}

function validateFailureClassCorrections(issues, journey) {
  const corrections = journey?.failure_class_corrections;
  if (corrections === undefined) return;
  if (!Array.isArray(corrections)) {
    issues.push("failure_class_corrections must be an array");
    return;
  }
  const history = journeyFailureHistory(journey);
  const seen = new Set();
  for (const [index, correction] of corrections.entries()) {
    const name = `failure_class_corrections[${index}]`;
    if (!JOURNEY_ID.test(correction?.stage_id ?? "")) {
      issues.push(`${name}.stage_id is invalid`);
    }
    assertShaIssue(issues, correction?.candidate_sha, `${name}.candidate_sha`);
    for (const field of [
      "original_failure_fingerprint",
      "corrected_failure_fingerprint",
      "failed_worker_receipt_digest",
      "failed_output_digest",
      "state_worker_receipt_digest",
      "state_output_digest",
      "state_checkpoint_digest",
    ]) {
      if (!SHA256.test(correction?.[field] ?? "")) {
        issues.push(`${name}.${field} is invalid`);
      }
    }
    if (correction?.original_failure_class !== "product"
      || correction?.corrected_failure_class !== "evidence") {
      issues.push(`${name} must correct product to evidence`);
    }
    validateTimestamp(issues, correction?.original_recorded_at, `${name}.original_recorded_at`);
    validateTimestamp(issues, correction?.corrected_at, `${name}.corrected_at`);
    if (Date.parse(correction?.corrected_at) <= Date.parse(correction?.original_recorded_at)) {
      issues.push(`${name}.corrected_at must follow the original failure`);
    }
    requireSafeText(issues, correction?.original_expected, `${name}.original_expected`);
    requireSafeText(issues, correction?.original_observed, `${name}.original_observed`);
    requireSafeText(issues, correction?.original_owner, `${name}.original_owner`);
    requireSafeText(issues, correction?.failure_classification, `${name}.failure_classification`);
    requireSafeText(issues, correction?.failed_phase_id, `${name}.failed_phase_id`);
    requireSafeText(issues, correction?.reason, `${name}.reason`);
    validateEvidence(issues, correction?.evidence, `${name}.evidence`);
    let failedReceipt;
    let stateReceipt;
    try {
      failedReceipt = canonicalWorkerReceipt(
        correction?.failed_worker_receipt,
        `${name}.failed_worker_receipt`,
      );
      stateReceipt = canonicalWorkerReceipt(
        correction?.state_worker_receipt,
        `${name}.state_worker_receipt`,
      );
    } catch (error) {
      issues.push(error.message);
    }
    if (failedReceipt) {
      if (digest(failedReceipt) !== correction?.failed_worker_receipt_digest) {
        issues.push(`${name}.failed_worker_receipt_digest does not match its receipt`);
      }
      if (failedReceipt.status !== "failed"
        || failedReceipt.exit_code === 0
        || failedReceipt.tree_sha !== correction?.candidate_sha) {
        issues.push(`${name}.failed_worker_receipt lost the failed candidate binding`);
      }
      if (!array(correction?.evidence).includes(`worker-job:${failedReceipt.job_id}`)) {
        issues.push(`${name}.evidence lost the exact failed worker job`);
      }
    }
    if (stateReceipt) {
      if (digest(stateReceipt) !== correction?.state_worker_receipt_digest) {
        issues.push(`${name}.state_worker_receipt_digest does not match its receipt`);
      }
      if (stateReceipt.status !== "passed"
        || stateReceipt.exit_code !== 0
        || stateReceipt.tree_sha !== correction?.candidate_sha
        || stateReceipt.fixture_digest !== "candidate-empty-readback-v1") {
        issues.push(`${name}.state_worker_receipt lost the empty-state candidate binding`);
      }
      if (!array(correction?.evidence).includes(`worker-job:${stateReceipt.job_id}`)) {
        issues.push(`${name}.evidence lost the exact state worker job`);
      }
    }
    for (const [field, receipt, digestField] of [
      ["failed_structured_output", failedReceipt, "failed_output_digest"],
      ["state_structured_output", stateReceipt, "state_output_digest"],
    ]) {
      const output = correction?.[field];
      if (!Array.isArray(output) || output.length === 0) {
        issues.push(`${name}.${field} must be a non-empty array`);
        continue;
      }
      const outputDigest = createHash("sha256")
        .update(`${output.map((item) => JSON.stringify(item)).join("\n")}\n`)
        .digest("hex");
      if (outputDigest !== correction?.[digestField]
        || (receipt && outputDigest !== receipt.stdout_sha256)) {
        issues.push(`${name}.${field} does not match the durable stdout receipt`);
      }
    }
    const failedObservation = correction?.failed_observation;
    if (!array(correction?.failed_structured_output).some(
      (item) => JSON.stringify(item) === JSON.stringify(failedObservation),
    )
      || failedObservation?.schema_version !== "zapna.candidate-stack-failure.v1"
      || failedObservation?.candidate_sha !== correction?.candidate_sha
      || failedObservation?.failure_diagnostic?.classification
        !== correction?.failure_classification
      || failedObservation?.failure_diagnostic?.phase_id !== correction?.failed_phase_id
      || !COARSE_EVIDENCE_FAILURES.has(correction?.failure_classification)) {
      issues.push(`${name}.failed_observation lost its unresolved causal binding`);
    }
    const stateObservation = correction?.state_observation;
    if (!array(correction?.state_structured_output).some(
      (item) => JSON.stringify(item) === JSON.stringify(stateObservation),
    )
      || stateObservation?.schema_version !== "zapna.empty-state-readback.v1"
      || stateObservation?.candidate_sha !== correction?.candidate_sha
      || stateObservation?.fixture_state !== "candidate-project-absent"
      || stateObservation?.containers !== 0
      || stateObservation?.volumes !== 0
      || stateObservation?.networks !== 0
      || stateObservation?.secrets_root_present !== false
      || stateObservation?.server_identifier_count !== 0
      || stateObservation?.rollback_stack_stopped !== true
      || stateObservation?.rollback_secrets_removed !== true) {
      issues.push(`${name}.state_observation lost its empty-state proof`);
    }
    if (stateReceipt) {
      const expectedCheckpoint = digest({
        schema_version: "journey-state-checkpoint.v1",
        candidate_sha: correction?.candidate_sha,
        observation: stateObservation,
        worker_receipt_digest: correction?.state_worker_receipt_digest,
      });
      if (expectedCheckpoint !== correction?.state_checkpoint_digest) {
        issues.push(`${name}.state_checkpoint_digest is not derived from its readback`);
      }
    }
    const stage = array(journey?.stages).find((item) => item.id === correction?.stage_id);
    if (stage) {
      const expectedOriginalFingerprint = failureFingerprintFor(stage, {
        failure_class: "product",
        expected: correction?.original_expected,
        observed: correction?.original_observed,
        owner: correction?.original_owner,
      });
      const expectedCorrectedFingerprint = failureFingerprintFor(stage, {
        failure_class: "evidence",
        expected: correction?.original_expected,
        observed: correction?.original_observed,
        owner: correction?.original_owner,
      });
      if (expectedOriginalFingerprint !== correction?.original_failure_fingerprint) {
        issues.push(`${name}.original_failure_fingerprint is not recomputable`);
      }
      if (expectedCorrectedFingerprint !== correction?.corrected_failure_fingerprint) {
        issues.push(`${name}.corrected_failure_fingerprint is not recomputable`);
      }
    } else {
      issues.push(`${name}.stage_id is not present in the journey`);
    }
    const originalRecorded = history.some((failure) =>
      failure?.fingerprint === correction?.original_failure_fingerprint
      && failure?.failure_class === correction?.original_failure_class
      && failure?.recorded_at === correction?.original_recorded_at);
    const correctedRecorded = history.some((failure) =>
      failure?.fingerprint === correction?.corrected_failure_fingerprint
      && failure?.failure_class === correction?.corrected_failure_class
      && failure?.recorded_at === correction?.corrected_at);
    if (!originalRecorded) issues.push(`${name} lost the original recorded failure`);
    if (!correctedRecorded) issues.push(`${name} lost the corrected recorded failure`);
    const originalRecord = history.find((failure) =>
      failure?.fingerprint === correction?.original_failure_fingerprint
      && failure?.failure_class === correction?.original_failure_class
      && failure?.recorded_at === correction?.original_recorded_at);
    const correctedRecord = history.find((failure) =>
      failure?.fingerprint === correction?.corrected_failure_fingerprint
      && failure?.failure_class === correction?.corrected_failure_class
      && failure?.recorded_at === correction?.corrected_at);
    if (originalRecord && (
      originalRecord.stage_id !== correction?.stage_id
      || originalRecord.candidate_sha !== correction?.candidate_sha
    )) {
      issues.push(`${name} original failure stage or candidate does not match`);
    }
    if (correctedRecord && (
      correctedRecord.stage_id !== correction?.stage_id
      || correctedRecord.candidate_sha !== correction?.candidate_sha
    )) {
      issues.push(`${name} corrected failure stage or candidate does not match`);
    }
    const activeEdge = journey?.first_broken_edge;
    if (activeEdge
      && correction?.corrected_failure_fingerprint === activeEdge.failure_fingerprint
      && (
        correction?.stage_id !== activeEdge.stage_id
        || correction?.candidate_sha !== activeEdge.candidate_sha
        || correction?.corrected_failure_class !== activeEdge.failure_class
        || correction?.corrected_at !== activeEdge.recorded_at
        || correction?.state_checkpoint_digest !== activeEdge.state_checkpoint_digest
      )) {
      issues.push(`${name} does not match the active corrected edge`);
    }
    const key = `${correction?.original_failure_fingerprint ?? ""}\u0000${correction?.original_recorded_at ?? ""}`;
    if (seen.has(key)) issues.push(`${name} duplicates an existing correction`);
    seen.add(key);
  }
  const activeEdge = journey?.first_broken_edge;
  if (activeEdge?.failure_class === "evidence" && corrections.length > 0) {
    const activeCorrection = corrections.find(
      (correction) => correction?.corrected_failure_fingerprint === activeEdge.failure_fingerprint,
    );
    if (activeCorrection !== undefined
      && (activeCorrection.candidate_sha !== activeEdge.candidate_sha
        || activeCorrection.stage_id !== activeEdge.stage_id)) {
      issues.push("latest failure_class_correction must bind the active evidence edge");
    }
  }
}

function validateEdgeControl(issues, control, configuredPolicy) {
  const policy = {
    ...DEFAULT_JOURNEY_TIME_POLICY,
    ...(configuredPolicy ?? {}),
  };
  if (!JOURNEY_ID.test(control?.stage_id ?? "")) issues.push("edge_control.stage_id is invalid");
  validateTimestamp(issues, control?.started_at, "edge_control.started_at");
  validateTimestamp(issues, control?.last_progress_at, "edge_control.last_progress_at");
  if (!Number.isInteger(control?.repair_attempts) || control.repair_attempts < 0) {
    issues.push("edge_control.repair_attempts must be a non-negative integer");
  }
  if (!Array.isArray(control?.reset_counts)
    || control.reset_counts.length !== control?.repair_attempts) {
    issues.push("edge_control.reset_counts must contain one entry per repair attempt");
  } else {
    for (const [index, count] of control.reset_counts.entries()) {
      if (!Number.isInteger(count) || count < 0 || count > policy.max_resets_per_attempt) {
        issues.push(`edge_control.reset_counts[${index}] exceeds the per-attempt reset limit`);
      }
    }
  }
  if (!Array.isArray(control?.failure_fingerprints)) {
    issues.push("edge_control.failure_fingerprints must be an array");
  } else {
    for (const [index, failure] of control.failure_fingerprints.entries()) {
      if (!/^[0-9a-f]{64}$/.test(failure?.fingerprint ?? "")) {
        issues.push(`edge_control.failure_fingerprints[${index}].fingerprint is invalid`);
      }
      if (!FAILURE_CLASSES.has(failure?.failure_class)) {
        issues.push(`edge_control.failure_fingerprints[${index}].failure_class is invalid`);
      }
      validateTimestamp(
        issues,
        failure?.recorded_at,
        `edge_control.failure_fingerprints[${index}].recorded_at`,
      );
    }
  }
  if (!Array.isArray(control?.progress_events)) {
    issues.push("edge_control.progress_events must be an array");
  } else {
    for (const [index, event] of control.progress_events.entries()) {
      if (!/^[0-9a-f]{64}$/.test(event?.evidence_digest ?? "")) {
        issues.push(`edge_control.progress_events[${index}].evidence_digest is invalid`);
      }
      requireSafeText(issues, event?.kind, `edge_control.progress_events[${index}].kind`);
      validateEvidence(issues, event?.evidence, `edge_control.progress_events[${index}].evidence`);
      validateTimestamp(issues, event?.recorded_at, `edge_control.progress_events[${index}].recorded_at`);
    }
  }
  if (!EDGE_STATES.has(control?.state)) issues.push("edge_control.state is invalid");
  if (control?.stop_reason !== null) {
    requireSafeText(issues, control.stop_reason, "edge_control.stop_reason");
  }
  if (control?.stopped_at !== null) {
    validateTimestamp(issues, control.stopped_at, "edge_control.stopped_at");
  }
  const stopped = ["stalled", "infrastructure_blocked", "external_blocked", "authority_gap"]
    .includes(control?.state);
  if (stopped !== Boolean(control?.stop_reason && control?.stopped_at)) {
    issues.push("edge_control stopped state, reason, and timestamp must agree");
  }
}

function recordEdgeProgress(control, evidence, now, kind) {
  const normalized = normalizeEvidence(evidence);
  control.progress_events.push({
    evidence_digest: digest(normalized),
    evidence: normalized,
    kind,
    recorded_at: now,
  });
  control.last_progress_at = now;
}

function failureFingerprintFor(stage, input) {
  return digest({
    stage_id: stage.id,
    failure_class: input.failure_class,
    expected: input.expected,
    observed: input.observed,
    owner: input.owner,
  });
}

function repairAttemptsForFingerprint(journey, fingerprint) {
  return array(journey?.repair_batches).filter((batch) =>
    batch?.broken_edge?.stage_id === journey?.current_stage_id
    && batch?.broken_edge?.failure_fingerprint === fingerprint).length;
}

function stopJourneyAtEdge(journey, verdict, reason, now) {
  const states = {
    STALLED: "stalled",
    INFRA_BLOCKED: "infrastructure_blocked",
    EXTERNAL_BLOCKED: "external_blocked",
    AUTHORITY_GAP: "authority_gap",
  };
  if (!states[verdict]) throw new Error(`unsupported stopped verdict: ${verdict}`);
  journey.edge_control.state = states[verdict];
  journey.edge_control.stop_reason = reason;
  journey.edge_control.stopped_at = now;
  journey.verdict = verdict;
}

function ensureTimedBrokenEdge(journey, reason, now) {
  if (journey.first_broken_edge) return;
  const stage = nextUnpassedStage(journey);
  if (!stage) return;
  const evidence = [`journey-time-policy-${reason}`];
  const input = {
    failure_class: "evidence",
    expected: stage.success_probe,
    observed: `No admissible progress before ${reason}`,
    owner: stage.consumer.module_id,
  };
  const fingerprint = failureFingerprintFor(stage, input);
  const failureRecord = {
    fingerprint,
    failure_class: "evidence",
    recorded_at: now,
    stage_id: stage.id,
    candidate_sha: journey.candidate.repo_sha,
  };
  journey.edge_control.failure_fingerprints.push(failureRecord);
  appendFailureHistory(journey, failureRecord);
  journey.first_broken_edge = {
    stage_id: stage.id,
    producer_output: stage.producer.output,
    transport: stage.transport,
    consumer_precondition: stage.required_state,
    expected: input.expected,
    observed: input.observed,
    failure_class: input.failure_class,
    owner: input.owner,
    narrow_repair: "Stop repeated work; inspect the durable evidence and choose an independent task or request intervention.",
    evidence,
    failure_fingerprint: fingerprint,
    candidate_sha: journey.candidate.repo_sha,
    recorded_at: now,
  };
}

function ensureAuthorityBrokenEdge(journey, input, now) {
  if (journey.first_broken_edge) return;
  const stage = nextUnpassedStage(journey);
  if (!stage) return;
  const evidence = [`authority-gap-${digest(input).slice(0, 16)}`];
  const failure = {
    failure_class: "evidence",
    expected: stage.success_probe,
    observed: input.missing_rule,
    owner: input.requested_owner,
  };
  const fingerprint = failureFingerprintFor(stage, failure);
  const failureRecord = {
    fingerprint,
    failure_class: "evidence",
    recorded_at: now,
    stage_id: stage.id,
    candidate_sha: journey.candidate.repo_sha,
  };
  journey.edge_control.failure_fingerprints.push(failureRecord);
  appendFailureHistory(journey, failureRecord);
  journey.first_broken_edge = {
    stage_id: stage.id,
    producer_output: stage.producer.output,
    transport: stage.transport,
    consumer_precondition: stage.required_state,
    expected: failure.expected,
    observed: failure.observed,
    failure_class: failure.failure_class,
    owner: failure.owner,
    narrow_repair: "Obtain an accepted current product authority before changing implementation.",
    evidence,
    failure_fingerprint: fingerprint,
    candidate_sha: journey.candidate.repo_sha,
    recorded_at: now,
  };
}

function elapsedMinutes(from, to = new Date().toISOString()) {
  const fromMs = Date.parse(from);
  const toMs = Date.parse(to ?? new Date().toISOString());
  if (!Number.isFinite(fromMs) || !Number.isFinite(toMs)) {
    throw new Error("journey time policy requires valid ISO timestamps");
  }
  return Math.round(Math.max(0, toMs - fromMs) / 600) / 100;
}

function validateTimestamp(issues, value, name) {
  requireSafeText(issues, value, name);
  if (typeof value === "string" && !Number.isFinite(Date.parse(value))) {
    issues.push(`${name} must be an ISO timestamp`);
  }
}

function assertTimestamp(value, name) {
  const issues = [];
  validateTimestamp(issues, value, name);
  if (issues.length > 0) throw new Error(issues[0]);
}

function validatePreflight(issues, preflight, candidateSha) {
  assertShaIssue(issues, preflight?.source_sha, "preflight.source_sha");
  if (preflight?.source_sha && candidateSha && preflight.source_sha !== candidateSha) {
    issues.push("preflight.source_sha must match candidate.repo_sha");
  }
  for (const field of PREFLIGHT_FIELDS) {
    if (preflight?.[field] !== null) requireSafeText(issues, preflight[field], `preflight.${field}`);
  }
  validateEvidence(issues, preflight?.evidence, "preflight.evidence", { allowEmpty: true });
  if (typeof preflight?.complete !== "boolean") issues.push("preflight.complete must be boolean");
  if (preflight?.complete !== preflightComplete(preflight)) {
    issues.push("preflight.complete does not match recorded bindings and evidence");
  }
}

function preflightComplete(preflight) {
  return PREFLIGHT_FIELDS.every((field) =>
    typeof preflight?.[field] === "string" && preflight[field].trim() !== "")
    && Array.isArray(preflight?.evidence)
    && preflight.evidence.length > 0;
}

function validateStageIdentifiers(stage, identifiers) {
  const issues = [];
  validateIdentifiers(issues, identifiers, "identifiers");
  for (const field of stage.identifier_fields) {
    if (!(field in identifiers)) issues.push(`identifiers.${field} is required for ${stage.id}`);
  }
  if (issues.length > 0) throw new Error(formatIssues("stage identifiers", issues));
}

function validateStageIdentifierContinuity(journey, stageID, identifiers) {
  const issues = [];
  for (const binding of array(journey?.identifier_bindings)) {
    const position = array(binding?.stages).indexOf(stageID);
    if (position <= 0) continue;
    const previousStageID = binding.stages[position - 1];
    const previous = array(journey?.stage_results)
      .find((result) => result.stage_id === previousStageID);
    if (!previous) {
      issues.push(`${binding.field} cannot be verified because ${previousStageID} has no result`);
      continue;
    }
    if (!Object.is(previous.identifiers?.[binding.field], identifiers?.[binding.field])) {
      issues.push(
        `${binding.field} must match ${previousStageID} across the ${binding.stages.join(" -> ")} boundary`,
      );
    }
  }
  if (issues.length > 0) throw new Error(formatIssues("stage identifier continuity", issues));
}

function validateTerminalAssertion(journey) {
  const terminal = journey.stage_results.at(-1)?.identifiers ?? {};
  const missing = journey.terminal_identifier_fields.filter((field) => !(field in terminal));
  if (missing.length > 0) {
    throw new Error(`terminal assertion is missing identifiers: ${missing.join(", ")}`);
  }
}

function validateBrokenEdge(issues, edge) {
  if (!JOURNEY_ID.test(edge?.stage_id ?? "")) issues.push("first_broken_edge.stage_id is invalid");
  for (const field of [
    "producer_output",
    "transport",
    "consumer_precondition",
    "expected",
    "observed",
    "owner",
    "narrow_repair",
    "recorded_at",
  ]) {
    requireSafeText(issues, edge?.[field], `first_broken_edge.${field}`);
  }
  if (!FAILURE_CLASSES.has(edge?.failure_class)) {
    issues.push("first_broken_edge.failure_class is invalid");
  }
  if (edge?.failure_fingerprint !== undefined
    && !/^[0-9a-f]{64}$/.test(edge.failure_fingerprint ?? "")) {
    issues.push("first_broken_edge.failure_fingerprint is invalid");
  }
  if (edge?.state_checkpoint_digest !== undefined
    && edge.state_checkpoint_digest !== null
    && !/^[0-9a-f]{64}$/.test(edge.state_checkpoint_digest ?? "")) {
    issues.push("first_broken_edge.state_checkpoint_digest is invalid");
  }
  assertShaIssue(issues, edge?.candidate_sha, "first_broken_edge.candidate_sha");
  validateEvidence(issues, edge?.evidence, "first_broken_edge.evidence");
}

function validateCurrentSpecs(issues, specs) {
  if (!Array.isArray(specs) || specs.length === 0) {
    issues.push("current_specs must be a non-empty array");
    return;
  }
  for (const [index, path] of specs.entries()) {
    if (typeof path !== "string" || !normalizePath(path).startsWith("docs/specs/")) {
      issues.push(`current_specs[${index}] must resolve under docs/specs/`);
    }
  }
}

function validateBoundaryGroups(issues, groups, name) {
  if (!Array.isArray(groups) || groups.length < 2) {
    issues.push(`${name} must contain at least two integration boundaries`);
    return;
  }
  if (new Set(groups).size !== groups.length) issues.push(`${name} must be unique`);
  for (const [index, group] of groups.entries()) {
    if (!/^[a-z]+:[a-z0-9-]+$/.test(group ?? "")) {
      issues.push(`${name}[${index}] is invalid`);
    }
  }
}

function validateJourneyStateCoherence(issues, journey) {
  const stages = array(journey?.stages);
  const results = array(journey?.stage_results);
  const actualIDs = results.map((result) => result.stage_id);
  const expectedPrefix = stages.slice(0, results.length).map((stage) => stage.id);
  if (JSON.stringify(actualIDs) !== JSON.stringify(expectedPrefix)) {
    issues.push("stage_results must be the ordered completed prefix");
  }
  const next = stages[results.length] ?? null;
  if ((journey?.current_stage_id ?? null) !== (next?.id ?? null)) {
    issues.push("current_stage_id must identify the first incomplete stage");
  }
  if (journey?.first_broken_edge && journey.first_broken_edge.stage_id !== next?.id) {
    issues.push("first_broken_edge must identify the first incomplete stage");
  }
  if (journey?.edge_control && journey.edge_control.stage_id !== next?.id) {
    issues.push("edge_control must identify the first incomplete stage");
  }
  if (journey?.verdict === "VERTICAL_SLICE_GREEN") {
    if (!journey?.preflight?.complete
      || results.length !== stages.length
      || journey?.first_broken_edge !== null
      || journey?.current_stage_id !== null
      || journey?.edge_control != null) {
      issues.push("VERTICAL_SLICE_GREEN requires complete preflight and every ordered stage");
    } else {
      const terminal = results.at(-1)?.identifiers ?? {};
      for (const field of array(journey?.terminal_identifier_fields)) {
        if (!(field in terminal)) issues.push(`green journey terminal assertion is missing ${field}`);
      }
    }
  } else if (journey?.verdict === "BLOCKED_EDGE") {
    const initialPreflightFailure = !journey?.preflight?.complete
      && results.length === 0
      && next?.id === stages[0]?.id;
    if ((!journey?.preflight?.complete && !initialPreflightFailure)
      || !journey?.first_broken_edge
      || !next
      || (journey?.edge_control !== undefined && journey.edge_control?.state !== "blocked")) {
      issues.push(
        "BLOCKED_EDGE requires complete preflight or a failure at the initial preflight stage, plus the first incomplete edge",
      );
    }
  } else if (journey?.verdict === "INTEGRATION_READY") {
    if (!journey?.preflight?.complete
      || journey?.first_broken_edge
      || !next
      || (journey?.edge_control !== undefined && journey.edge_control?.state !== "active")) {
      issues.push("INTEGRATION_READY requires complete preflight and remaining stages");
    }
  } else if (journey?.verdict === "COMPONENT_COMPLETE") {
    if (journey?.preflight?.complete || journey?.first_broken_edge) {
      issues.push("COMPONENT_COMPLETE is valid only before candidate preflight completes");
    }
  } else if (["STALLED", "INFRA_BLOCKED", "EXTERNAL_BLOCKED"].includes(journey?.verdict)) {
    const expectedState = {
      STALLED: "stalled",
      INFRA_BLOCKED: "infrastructure_blocked",
      EXTERNAL_BLOCKED: "external_blocked",
    }[journey.verdict];
    if (!journey?.first_broken_edge
      || !next
      || journey?.edge_control?.state !== expectedState) {
      issues.push(`${journey.verdict} requires the first incomplete edge and matching stopped state`);
    }
  } else if (journey?.verdict === "AUTHORITY_GAP") {
    if (!journey?.authority_gap || !next || journey?.edge_control?.state !== "authority_gap") {
      issues.push("AUTHORITY_GAP requires a recorded missing rule on the active edge");
    }
  }
}

function validateIdentifierKeyList(issues, keys, name) {
  if (!Array.isArray(keys)) {
    issues.push(`${name} must be an array`);
    return;
  }
  for (const [index, key] of keys.entries()) {
    if (!SAFE_IDENTIFIER_KEYS.has(key)) issues.push(`${name}[${index}] is not allowlisted`);
  }
}

function validateIdentifierBindings(issues, bindings, stages) {
  if (!Array.isArray(bindings) || bindings.length === 0) {
    issues.push("identifier_bindings must be a non-empty array");
    return;
  }
  const stageList = array(stages);
  const stageIndex = new Map(stageList.map((stage, index) => [stage?.id, index]));
  const seenFields = new Set();
  for (const [index, binding] of bindings.entries()) {
    const name = `identifier_bindings[${index}]`;
    if (!SAFE_IDENTIFIER_KEYS.has(binding?.field)) {
      issues.push(`${name}.field is not allowlisted`);
    } else if (seenFields.has(binding.field)) {
      issues.push(`${name}.field is duplicated`);
    } else {
      seenFields.add(binding.field);
    }
    if (!Array.isArray(binding?.stages) || binding.stages.length < 2) {
      issues.push(`${name}.stages must contain at least two ordered stages`);
      continue;
    }
    if (new Set(binding.stages).size !== binding.stages.length) {
      issues.push(`${name}.stages must be unique`);
    }
    let previousIndex = -1;
    for (const [stagePosition, stageID] of binding.stages.entries()) {
      const currentIndex = stageIndex.get(stageID);
      if (currentIndex === undefined) {
        issues.push(`${name}.stages[${stagePosition}] is unknown`);
        continue;
      }
      if (currentIndex <= previousIndex) {
        issues.push(`${name}.stages must follow journey order`);
      }
      previousIndex = currentIndex;
      if (!array(stageList[currentIndex]?.identifier_fields).includes(binding.field)) {
        issues.push(`${name}.field is not recorded by ${stageID}`);
      }
    }
  }
}

function validateIdentifierContinuity(issues, bindings, results, name) {
  const byStage = new Map(array(results).map((result) => [result?.stage_id, result]));
  for (const binding of array(bindings)) {
    let previous = null;
    for (const stageID of array(binding?.stages)) {
      const current = byStage.get(stageID);
      if (!current) break;
      if (previous
        && !Object.is(
          previous.identifiers?.[binding.field],
          current.identifiers?.[binding.field],
        )) {
        issues.push(
          `${name} ${binding.field} changes between ${previous.stage_id} and ${current.stage_id}`,
        );
      }
      previous = current;
    }
  }
}

function validateRepairBatchArchives(issues, journey) {
  const stageIDs = array(journey?.stages).map((stage) => stage.id);
  for (const [index, batch] of array(journey?.repair_batches).entries()) {
    const name = `repair_batches[${index}]`;
    assertShaIssue(issues, batch?.previous_candidate_sha, `${name}.previous_candidate_sha`);
    assertShaIssue(issues, batch?.candidate_sha, `${name}.candidate_sha`);
    if (!Array.isArray(batch?.completed_stage_results)) {
      issues.push(`${name}.completed_stage_results must be an array`);
      continue;
    }
    const actual = batch.completed_stage_results.map((result) => result?.stage_id);
    if (JSON.stringify(actual) !== JSON.stringify(stageIDs.slice(0, actual.length))) {
      issues.push(`${name}.completed_stage_results must be the ordered completed prefix`);
    }
    for (const [resultIndex, result] of batch.completed_stage_results.entries()) {
      const resultName = `${name}.completed_stage_results[${resultIndex}]`;
      assertShaIssue(issues, result?.candidate_sha, `${resultName}.candidate_sha`);
      if (result?.candidate_sha !== batch?.previous_candidate_sha) {
        issues.push(`${resultName}.candidate_sha must preserve the previous candidate binding`);
      }
      validateIdentifiers(issues, result?.identifiers, `${resultName}.identifiers`);
      validateEvidence(issues, result?.evidence, `${resultName}.evidence`);
    }
    validateIdentifierContinuity(
      issues,
      journey?.identifier_bindings,
      batch.completed_stage_results,
      `${name}.completed_stage_results`,
    );
  }
}

function validatePreflightRebindings(issues, journey) {
  for (const [index, rebind] of array(journey?.preflight_rebindings).entries()) {
    const name = `preflight_rebindings[${index}]`;
    assertShaIssue(issues, rebind?.previous_candidate_sha, `${name}.previous_candidate_sha`);
    assertShaIssue(issues, rebind?.candidate_sha, `${name}.candidate_sha`);
    for (const [field, value] of [
      ["previous_runtime_input_digest", rebind?.previous_runtime_input_digest],
      ["runtime_input_digest", rebind?.runtime_input_digest],
    ]) {
      if (value !== null && value !== undefined && !/^[0-9a-f]{64}$/.test(value)) {
        issues.push(`${name}.${field} is invalid`);
      }
    }
    requireSafeText(issues, rebind?.regression, `${name}.regression`);
    requireSafeText(issues, rebind?.checkpoint_evidence, `${name}.checkpoint_evidence`);
    validateTimestamp(issues, rebind?.rebound_at, `${name}.rebound_at`);
  }
}

function validateVerificationCorrections(issues, journey) {
  const counts = new Map();
  const failuresByFingerprint = new Map();
  for (const failure of journeyFailureHistory(journey)) {
    const recorded = failuresByFingerprint.get(failure?.fingerprint) ?? [];
    recorded.push(failure);
    failuresByFingerprint.set(failure?.fingerprint, recorded);
  }
  for (const [index, correction] of array(journey?.verification_corrections).entries()) {
    const name = `verification_corrections[${index}]`;
    if (!/^[0-9a-f]{64}$/.test(correction?.failure_fingerprint ?? "")) {
      issues.push(`${name}.failure_fingerprint is invalid`);
    }
    if (!["fixture", "evidence", "infrastructure"].includes(correction?.failure_class)) {
      issues.push(`${name}.failure_class is not eligible for verification continuation`);
    }
    const matchedFailures = failuresByFingerprint.get(correction?.failure_fingerprint) ?? [];
    const matchedFailure = correction?.failure_recorded_at
      ? matchedFailures.find((failure) =>
          failure?.recorded_at === correction.failure_recorded_at)
      : matchedFailures.findLast((failure) =>
          failure?.failure_class === correction?.failure_class
          && Date.parse(failure?.recorded_at) < Date.parse(correction?.continued_at));
    if (!matchedFailure) {
      issues.push(`${name} does not match a recorded failure`);
    } else {
      if (matchedFailure.failure_class !== correction?.failure_class) {
        issues.push(`${name}.failure_class does not match its recorded failure`);
      }
      if (Date.parse(correction?.continued_at)
        <= Date.parse(correction?.failure_recorded_at)) {
        issues.push(`${name}.continued_at must follow its matched failure`);
      }
    }
    if (correction?.failure_class === "infrastructure" && correction?.control_only !== true) {
      issues.push(`${name} infrastructure continuation requires control_only`);
    } else if (correction?.control_only !== undefined
      && typeof correction.control_only !== "boolean") {
      issues.push(`${name}.control_only must be boolean`);
    }
    if (correction?.failure_recorded_at !== undefined) {
      validateTimestamp(issues, correction.failure_recorded_at, `${name}.failure_recorded_at`);
    }
    const expected = (counts.get(correction?.failure_fingerprint) ?? 0) + 1;
    counts.set(correction?.failure_fingerprint, expected);
    if (correction?.sequence !== expected) {
      issues.push(`${name}.sequence is out of order for its failure fingerprint`);
    }
    assertShaIssue(issues, correction?.previous_working_repo_sha, `${name}.previous_working_repo_sha`);
    assertShaIssue(issues, correction?.working_repo_sha, `${name}.working_repo_sha`);
    if (!/^[0-9a-f]{64}$/.test(correction?.runtime_input_digest ?? "")) {
      issues.push(`${name}.runtime_input_digest is invalid`);
    }
    if (!/^[0-9a-f]{64}$/.test(correction?.journal_checkpoint_digest ?? "")) {
      issues.push(`${name}.journal_checkpoint_digest is invalid`);
    }
    if (!/^[0-9a-f]{64}$/.test(correction?.prior_state_checkpoint_digest ?? "")) {
      issues.push(`${name}.prior_state_checkpoint_digest is invalid`);
    }
    if (!/^[0-9a-f]{64}$/.test(correction?.state_checkpoint_digest ?? "")) {
      issues.push(`${name}.state_checkpoint_digest is invalid`);
    }
    if (correction?.prior_state_checkpoint_digest !== correction?.state_checkpoint_digest) {
      issues.push(`${name} changed the durable state/identifier checkpoint`);
    }
    if (!Array.isArray(correction?.changed_paths)) {
      issues.push(`${name}.changed_paths must be an array`);
    } else if (correction.changed_paths.some((path) =>
      classifyJourneyDescendantPath(path) === "runtime_affecting")) {
      issues.push(`${name}.changed_paths contains a runtime-affecting path`);
    }
    requireSafeText(issues, correction?.state_evidence, `${name}.state_evidence`);
    validateEvidence(issues, correction?.evidence, `${name}.evidence`);
    requireSafeText(issues, correction?.resume_command, `${name}.resume_command`);
    validateTimestamp(issues, correction?.continued_at, `${name}.continued_at`);
  }
  const limit = journeyTimePolicy(journey).max_verification_corrections;
  for (const [fingerprint, count] of counts) {
    if (count > limit) {
      issues.push(`verification corrections for ${fingerprint} exceed the configured limit`);
    }
  }
}

function emptyCandidatePreflight(candidateSha) {
  return {
    source_sha: candidateSha,
    artifact_digest: null,
    generated_client_digest: null,
    migration_head: null,
    configuration_digest: null,
    tls_endpoint: null,
    tls_valid_until: null,
    supervisor_health: null,
    evidence: [],
    complete: false,
  };
}

function journeyStateCheckpointDigest(journey) {
  return digest({
    fixture: journey?.fixture,
    completed_identifiers: array(journey?.stage_results).map((result) => ({
      stage_id: result.stage_id,
      identifiers: result.identifiers,
    })),
    completed_checks: array(journey?.check_results).map((result) => ({
      stage_id: result.stage_id,
      check_id: result.check_id,
      identifiers: result.identifiers,
    })),
  });
}

function validateIdentifiers(issues, identifiers, name) {
  if (!identifiers || typeof identifiers !== "object" || Array.isArray(identifiers)) {
    issues.push(`${name} must be an object`);
    return;
  }
  for (const [key, value] of Object.entries(identifiers)) {
    if (!SAFE_IDENTIFIER_KEYS.has(key)) {
      issues.push(`${name}.${key} is not an allowlisted identifier`);
      continue;
    }
    if (!["string", "number"].includes(typeof value) || String(value).trim() === "") {
      issues.push(`${name}.${key} must be a non-empty string or number`);
    } else if (typeof value === "string" && unsafeText(value)) {
      issues.push(`${name}.${key} contains secret or PII-like material`);
    }
  }
}

function validateEvidence(issues, evidence, name, options = {}) {
  if (!Array.isArray(evidence) || (!options.allowEmpty && evidence.length === 0)) {
    issues.push(`${name} must be a${options.allowEmpty ? "n" : " non-empty"} array`);
    return;
  }
  for (const [index, item] of evidence.entries()) {
    requireSafeText(issues, item, `${name}[${index}]`);
  }
}

function normalizeEvidence(value) {
  const items = Array.isArray(value)
    ? value
    : typeof value === "string"
      ? value.split(",")
      : [];
  const normalized = [...new Set(items.map((item) => String(item).trim()).filter(Boolean))];
  for (const item of normalized) assertSafeText(item, "evidence");
  return normalized;
}

function nextUnpassedStage(journey) {
  const passed = new Set(journey.stage_results.map((result) => result.stage_id));
  return journey.stages.find((stage) => !passed.has(stage.id)) ?? null;
}

function stageChecks(stage) {
  return Array.isArray(stage?.checks) ? stage.checks : [];
}

function firstStageCheckID(stage) {
  return stageChecks(stage)[0]?.id ?? null;
}

function nextUnpassedCheck(journey, stage) {
  const passed = new Set(array(journey?.check_results)
    .filter((result) => result?.stage_id === stage?.id)
    .map((result) => result.check_id));
  return stageChecks(stage).find((check) => !passed.has(check.id)) ?? null;
}

function firstUnpassedCheckID(journey, stage) {
  return nextUnpassedCheck(journey, stage)?.id ?? null;
}

function validateResumeCommandForNextAction(command, journey, stage) {
  const stageFragment = `--stage ${stage.id}`;
  const checkFragment = journey.current_check_id
    ? `--check ${journey.current_check_id}`
    : "--pass";
  if (!command.includes(stageFragment) || !command.includes(checkFragment)) {
    throw new Error(
      `resume_command must target ${stage.id} ${journey.current_check_id ?? "stage pass"}`,
    );
  }
}

function recordedResumeCommandForCurrentCheck(journey) {
  const last = [...array(journey?.check_results)].reverse()
    .find((result) => result?.stage_id === journey?.current_stage_id);
  if (!last?.resume_command) return null;
  const stage = array(journey?.stages)
    .find((item) => item?.id === journey.current_stage_id);
  if (!stage) return null;
  try {
    validateResumeCommandForNextAction(last.resume_command, journey, stage);
    return last.resume_command;
  } catch {
    return null;
  }
}

function validateJourneyCheckResults(issues, journey) {
  const stages = new Map(array(journey?.stages).map((stage) => [stage.id, stage]));
  const seen = new Set();
  for (const [index, result] of array(journey?.check_results).entries()) {
    const name = `check_results[${index}]`;
    const stage = stages.get(result?.stage_id);
    if (!stage) {
      issues.push(`${name}.stage_id is unknown`);
      continue;
    }
    if (!stageChecks(stage).some((check) => check.id === result?.check_id)) {
      issues.push(`${name}.check_id is unknown for ${stage.id}`);
    }
    const key = `${result?.stage_id}:${result?.check_id}`;
    if (seen.has(key)) issues.push(`${name} is duplicated`);
    seen.add(key);
    assertShaIssue(issues, result?.candidate_sha, `${name}.candidate_sha`);
    if (result?.candidate_sha !== journey?.candidate?.repo_sha) {
      issues.push(`${name}.candidate_sha does not match the active candidate`);
    }
    requireSafeText(issues, result?.artifact_digest, `${name}.artifact_digest`);
    validateIdentifiers(issues, result?.identifiers, `${name}.identifiers`);
    validateEvidence(issues, result?.evidence, `${name}.evidence`);
    requireSafeText(issues, result?.resume_command, `${name}.resume_command`);
    validateTimestamp(issues, result?.recorded_at, `${name}.recorded_at`);
  }
  const active = nextUnpassedStage(journey);
  const expected = active ? firstUnpassedCheckID(journey, active) : null;
  if ((journey?.current_check_id ?? null) !== expected) {
    issues.push("current_check_id must identify the first incomplete check");
  }
}

function assertMutableJourney(journey) {
  const issues = validateIntegrationJourney(journey);
  if (issues.length > 0) throw new Error(formatIssues("integration journey", issues));
  if (journey.verdict === "VERTICAL_SLICE_GREEN") {
    throw new Error("green journeys are immutable; start a new candidate-bound journey");
  }
  if (STOPPED_VERDICTS.has(journey.verdict)) {
    throw new Error(
      `${journey.verdict}: journey work is stopped; inspect status and obtain intervention before starting a new journey`,
    );
  }
}

function validated(journey) {
  const issues = validateIntegrationJourney(journey);
  if (issues.length > 0) throw new Error(formatIssues("integration journey", issues));
  return journey;
}

function nullableSafe(value) {
  if (value === undefined || value === null || value === "") return null;
  assertSafeText(value, "candidate binding");
  return String(value);
}

function pickIdentifiers(identifiers, fields) {
  return Object.fromEntries(fields.map((field) => [field, identifiers?.[field]]));
}

function isEvidenceOnlyPath(path) {
  const normalized = normalizePath(path);
  return EVIDENCE_ONLY_PREFIXES.some((prefix) => normalized.startsWith(prefix));
}

function groupJourneyPaths(paths) {
  const grouped = {
    runtime_affecting: [],
    verification_only: [],
    evidence_only: [],
  };
  for (const path of paths) grouped[classifyJourneyDescendantPath(path)].push(path);
  return grouped;
}

function resolveDefinitionPath(root, reference) {
  if (!reference) throw new Error("journey definition is required");
  const value = String(reference);
  if (isAbsolute(value)) return value;
  if (value.includes("/") || value.includes("\\") || value.endsWith(".json")) {
    return resolve(root, value);
  }
  if (!JOURNEY_ID.test(value)) throw new Error("journey definition reference is invalid");
  return join(root, ...DEFAULT_DEFINITION_DIRECTORY.split("/"), `${value}.v1.json`);
}

async function gitIsAncestor(root, ancestor, descendant) {
  try {
    await execFileAsync(
      "git",
      ["-C", root, "merge-base", "--is-ancestor", ancestor, descendant],
      { windowsHide: true },
    );
    return true;
  } catch {
    return false;
  }
}

async function gitWorkingTreePaths(root) {
  const commands = [
    ["diff", "--name-only", "--diff-filter=ACMRD"],
    ["diff", "--cached", "--name-only", "--diff-filter=ACMRD"],
    ["ls-files", "--others", "--exclude-standard"],
  ];
  const outputs = await Promise.all(commands.map((args) =>
    execFileAsync("git", ["-C", root, ...args], {
      windowsHide: true,
      maxBuffer: 16 * 1024 * 1024,
    })));
  return [...new Set(outputs.flatMap(({ stdout }) =>
    stdout.split(/\r?\n/).map(normalizePath).filter(Boolean)))].sort();
}

async function gitChangedPaths(root, from, to) {
  const { stdout } = await execFileAsync(
    "git",
    ["-C", root, "diff", "--name-only", "--diff-filter=ACMRD", `${from}..${to}`],
    { windowsHide: true, maxBuffer: 8 * 1024 * 1024 },
  );
  return stdout.split(/\r?\n/).map(normalizePath).filter(Boolean);
}

async function atomicJson(path, value) {
  await mkdir(dirname(path), { recursive: true });
  const temporary = `${path}.${randomUUID()}.tmp`;
  await writeFile(temporary, `${JSON.stringify(value, null, 2)}\n`, { mode: 0o600 });
  await rename(temporary, path);
}

function relativeToRoot(root, path) {
  const normalizedRoot = resolve(root).replaceAll("\\", "/").replace(/\/+$/, "");
  const normalizedPath = resolve(path).replaceAll("\\", "/");
  return normalizedPath.startsWith(`${normalizedRoot}/`)
    ? normalizedPath.slice(normalizedRoot.length + 1)
    : normalizedPath;
}

function assertSha(value, name) {
  if (!FULL_SHA.test(value ?? "")) throw new Error(`${name} must be a full 40-character SHA`);
}

function assertShaIssue(issues, value, name) {
  if (!FULL_SHA.test(value ?? "")) issues.push(`${name} must be a full 40-character SHA`);
}

function assertSafeText(value, name) {
  const issues = [];
  requireSafeText(issues, value, name);
  if (issues.length > 0) throw new Error(issues[0]);
}

function requireSafeText(issues, value, name) {
  if (typeof value !== "string" || value.trim() === "") {
    issues.push(`${name} must be a non-empty safe string`);
  } else if (unsafeText(value)) {
    issues.push(`${name} contains secret or PII-like material`);
  }
}

function unsafeText(value) {
  const text = String(value);
  return /bearer\s+[a-z0-9._~+/=-]+/i.test(text)
    || /\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b/i.test(text)
    || /(?:\+?91[-\s]?)?[6-9]\d{9}\b/.test(text)
    || /\b(password|secret|authorization|cookie|private[_ -]?key)\s*[:=]/i.test(text);
}

function digest(value) {
  return createHash("sha256").update(JSON.stringify(value)).digest("hex");
}

function formatIssues(label, issues) {
  return `${label} is invalid: ${issues.join("; ")}`;
}

function normalizePath(value) {
  return String(value ?? "").replaceAll("\\", "/").replace(/^\.\/+/, "");
}

function array(value) {
  return Array.isArray(value) ? value : [];
}
