import { readFile } from "node:fs/promises";
import { join } from "node:path";

const POLICY_PATH = "tools/repo-layout/config/agent-routing.v1.json";
const MODES = new Set(["plan", "implement", "review"]);
const DIRECT_MATCH_PREFIXES = [
  "module id ",
  "capability ",
  "alias \"",
  "specification ",
  "path ",
];

export async function loadAgentRoutingPolicy(root, path = POLICY_PATH) {
  const policy = JSON.parse(await readFile(join(root, ...path.split("/")), "utf8"));
  validatePolicy(policy);
  return policy;
}

export function buildTaskRouting(input, policy) {
  validatePolicy(policy);
  const query = input?.query ?? {};
  const mode = query.mode ?? "implement";
  if (!MODES.has(mode)) {
    throw new Error("repo:context mode must be plan, implement, or review");
  }

  const intent = normalized(query.intent);
  const path = normalizePath(query.path);
  const candidates = array(input?.candidates);
  const warnings = new Set(array(input?.warnings));
  const directCandidates = candidates.filter((candidate) =>
    isDirectCandidate(candidate)
    || isStrongSoleCandidate(candidate, candidates.length, path));
  const capabilities = unique(
    directCandidates.flatMap((candidate) => array(candidate.capability_ids)),
  );
  const reasons = [];

  const releasePath = firstPrefix(path, policy.release_path_prefixes);
  const releaseTerm = firstTerm(intent, policy.release_terms);
  if (releasePath) reasons.push(`release_path:${releasePath}`);
  if (releaseTerm) reasons.push(`release_intent:${releaseTerm}`);
  const release = Boolean(releasePath || releaseTerm);

  const protectedCapability = capabilities.find((capability) =>
    policy.protected_capabilities.includes(capability));
  const protectedPath = firstPrefix(path, policy.protected_path_prefixes);
  if (protectedCapability) reasons.push(`protected_capability:${protectedCapability}`);
  if (protectedPath) reasons.push(`protected_path:${protectedPath}`);
  if (warnings.has("ambiguous_ownership") && candidates.length > 0) {
    reasons.push("ambiguous_ownership");
  }
  const protectedTask = release
    || Boolean(protectedCapability)
    || Boolean(protectedPath)
    || warnings.has("ambiguous_ownership") && candidates.length > 0;

  const highRiskCapability = capabilities.find((capability) =>
    policy.high_risk_capabilities.includes(capability));
  const highRiskPath = firstPrefix(path, policy.high_risk_path_prefixes);
  const highRiskTerm = firstTerm(intent, policy.high_risk_terms);
  if (highRiskCapability) reasons.push(`high_risk_capability:${highRiskCapability}`);
  if (highRiskPath) reasons.push(`high_risk_path:${highRiskPath}`);
  if (highRiskTerm) reasons.push(`high_risk_intent:${highRiskTerm}`);
  const highRisk = release
    || Boolean(highRiskCapability)
    || Boolean(highRiskPath)
    || Boolean(highRiskTerm);

  const trivialPath = firstPrefix(path, policy.trivial_path_prefixes);
  const trivialTerm = firstTerm(intent, policy.trivial_terms);
  const trivial = !protectedTask
    && directCandidates.length === 0
    && Boolean(trivialPath && trivialTerm);

  const taskLane = trivial
    ? "trivial"
    : release
      ? "release"
      : protectedTask
        ? "protected"
        : "standard";
  const riskLevel = highRisk ? "high" : "normal";
  const complexTerm = firstTerm(intent, policy.complex_terms);
  if (complexTerm) reasons.push(`complex_intent:${complexTerm}`);
  const complex = protectedTask
    || highRisk
    || warnings.has("ambiguous_ownership")
    || Boolean(complexTerm);

  const implementationRoute = taskLane === "trivial" || mode !== "implement"
    ? null
    : cloneRoute(
      complex ? policy.routes.implementation_complex : policy.routes.implementation_standard,
    );
  const reviewRequired = taskLane !== "trivial" && mode !== "plan";
  const reviewRoute = reviewRequired
    ? {
        required: true,
        ...cloneRoute(
          highRisk ? policy.routes.review_high_risk : policy.routes.review_standard,
        ),
      }
    : {
        required: false,
        role: null,
        model: null,
        reasoning_effort: null,
      };

  const planningRoute = buildPlanningRoute(mode, taskLane, complex, policy);
  const failedTerraEscalation = intent.includes("failed terra attempt")
    || intent.includes("implementation failure");
  const supportEffort = isExactSupportIntent(intent) ? "low" : "medium";
  const supportCalls = taskLane === "trivial" ? 0 : policy.call_limits.maximum_support_calls;
  const supportRoute = {
    ...cloneRoute(policy.routes.support),
    reasoning_effort: supportEffort,
    read_only: true,
    maximum_calls: supportCalls,
  };
  const requiredSkills = collectRequiredSkills(
    intent,
    mode,
    capabilities,
    directCandidates,
    input?.current_spec_paths,
    policy.skill_rules,
  );
  const focusedChecks = collectFocusedChecks(
    path,
    directCandidates,
    policy.focused_check_rules,
  );

  return {
    routing_mode: policy.routing_mode,
    task_lane: taskLane,
    risk_level: riskLevel,
    risk_reasons: unique(reasons),
    capsule_requirement: ["protected", "release"].includes(taskLane) ? "full" : "none",
    implementation_route: implementationRoute,
    review_route: reviewRoute,
    planning_route: planningRoute,
    support_route: supportRoute,
    required_skills: requiredSkills,
    focused_checks: focusedChecks,
    agent_call_limits: {
      maximum_concurrent_subagents: policy.call_limits.maximum_concurrent_subagents,
      maximum_implementation_calls: implementationRoute
        ? policy.call_limits.maximum_implementation_calls
        : 0,
      maximum_review_calls: reviewRequired
        ? policy.call_limits.maximum_review_calls
        : 0,
      maximum_support_calls: supportCalls,
      maximum_broad_rereviews: policy.call_limits.maximum_broad_rereviews,
      maximum_narrow_rereviews: taskLane === "trivial"
        ? 0
        : policy.call_limits.maximum_narrow_rereviews,
      maximum_failed_terra_escalations: implementationRoute || failedTerraEscalation
        ? policy.call_limits.maximum_failed_terra_escalations
        : 0,
      require_user_approval_above_envelope:
        policy.call_limits.require_user_approval_above_envelope,
    },
  };
}

export function validateRoutingEvidence(evidence, policy) {
  validatePolicy(policy);
  const issues = [];
  const calls = array(evidence?.calls);
  const allowedOutcomes = new Set(["completed", "failed", "blocked", "cancelled"]);
  const allowedReruns = new Set(["none", "narrow_rereview", "terra_to_sol_escalation"]);
  const allowedRoutes = new Map([
    ["zapna-implementer", {
      model: "gpt-5.6-terra",
      efforts: new Set(["medium", "high"]),
      readOnly: false,
    }],
    ["zapna-reviewer", {
      model: "gpt-5.6-terra",
      efforts: new Set(["high"]),
      readOnly: true,
    }],
    ["zapna-critical-reviewer", {
      model: "gpt-5.6-sol",
      efforts: new Set(["high"]),
      readOnly: true,
    }],
    ["zapna-adjudicator", {
      model: "gpt-5.6-sol",
      efforts: new Set(["high", "xhigh"]),
      readOnly: true,
    }],
    ["zapna-evidence-worker", {
      model: "gpt-5.6-luna",
      efforts: new Set(["low", "medium"]),
      readOnly: true,
    }],
  ]);

  if (evidence?.schema_version !== "agent-routing-evidence.v1") {
    issues.push(routingIssue("ROUTING_EVIDENCE_SCHEMA_INVALID", "unsupported schema_version"));
  }
  if (typeof evidence?.task_id !== "string" || evidence.task_id.trim() === "") {
    issues.push(routingIssue("ROUTING_TASK_ID_INVALID", "task_id must be a non-empty string"));
  }
  if (!/^[0-9a-f]{40}$/.test(evidence?.repo_sha ?? "")) {
    issues.push(routingIssue("ROUTING_EVIDENCE_SHA_INVALID", "repo_sha must be a full SHA"));
  }
  if (!/^[0-9a-f]{64}$/.test(evidence?.catalog_digest ?? "")) {
    issues.push(routingIssue(
      "ROUTING_EVIDENCE_DIGEST_INVALID",
      "catalog_digest must be a SHA-256 digest",
    ));
  }
  if (!["trivial", "standard", "protected", "release"].includes(evidence?.task_lane)) {
    issues.push(routingIssue("ROUTING_TASK_LANE_INVALID", "task_lane is invalid"));
  }
  if (!["normal", "high"].includes(evidence?.risk_level)) {
    issues.push(routingIssue("ROUTING_RISK_LEVEL_INVALID", "risk_level is invalid"));
  }
  if (!Array.isArray(evidence?.calls)) {
    issues.push(routingIssue("ROUTING_CALLS_INVALID", "calls must be an array"));
  }
  if (!allowedOutcomes.has(evidence?.outcome)) {
    issues.push(routingIssue("ROUTING_OUTCOME_INVALID", "task outcome is invalid"));
  }
  if (typeof evidence?.user_authorized_overage !== "boolean") {
    issues.push(routingIssue(
      "ROUTING_OVERAGE_AUTHORITY_INVALID",
      "user_authorized_overage must be boolean",
    ));
  }

  for (const [index, call] of calls.entries()) {
    const route = allowedRoutes.get(call?.role);
    if (!route || call?.model !== route.model || !route.efforts.has(call?.reasoning_effort)) {
      issues.push(routingIssue(
        "ROUTING_CALL_INVALID",
        `calls[${index}] does not match an approved role, model, and effort route`,
      ));
    }
    if (route?.readOnly && call?.read_only !== true) {
      issues.push(routingIssue(
        call?.role === "zapna-evidence-worker" ? "LUNA_NOT_READ_ONLY" : "REVIEW_NOT_READ_ONLY",
        `calls[${index}] must be read-only`,
      ));
    }
    if (typeof call?.read_only !== "boolean") {
      issues.push(routingIssue(
        "ROUTING_READ_ONLY_INVALID",
        `calls[${index}] read_only must be boolean`,
      ));
    }
    if (!allowedOutcomes.has(call?.outcome)) {
      issues.push(routingIssue(
        "ROUTING_OUTCOME_INVALID",
        `calls[${index}] has an invalid outcome`,
      ));
    }
    if (!Number.isInteger(call?.confirmed_findings) || call.confirmed_findings < 0) {
      issues.push(routingIssue(
        "ROUTING_FINDINGS_INVALID",
        `calls[${index}] confirmed_findings must be a non-negative integer`,
      ));
    }
    if (!allowedReruns.has(call?.rerun_kind)) {
      issues.push(routingIssue("ROUTING_RERUN_INVALID", `calls[${index}] has an invalid rerun_kind`));
    } else if (
      call.rerun_kind === "narrow_rereview"
      && !["zapna-reviewer", "zapna-critical-reviewer"].includes(call?.role)
    ) {
      issues.push(routingIssue(
        "ROUTING_RERUN_INVALID",
        `calls[${index}] assigns a narrow rereview to a non-review role`,
      ));
    } else if (
      call.rerun_kind === "terra_to_sol_escalation"
      && call?.role !== "zapna-adjudicator"
    ) {
      issues.push(routingIssue(
        "ROUTING_RERUN_INVALID",
        `calls[${index}] assigns Terra escalation to a non-adjudicator role`,
      ));
    }
  }

  const implementationCalls = calls.filter((call) => call?.role === "zapna-implementer").length;
  const reviewCalls = calls.filter((call) =>
    ["zapna-reviewer", "zapna-critical-reviewer"].includes(call?.role)
    && call?.rerun_kind !== "narrow_rereview").length;
  const narrowReviewCalls = calls.filter((call) => call?.rerun_kind === "narrow_rereview").length;
  const supportCalls = calls.filter((call) => call?.role === "zapna-evidence-worker").length;
  const adjudicationCalls = calls.filter((call) => call?.role === "zapna-adjudicator").length;
  if (!evidence?.user_authorized_overage) {
    checkCallLimit(
      issues,
      "IMPLEMENTATION_CALLS_EXCEEDED",
      implementationCalls,
      policy.call_limits.maximum_implementation_calls,
    );
    checkCallLimit(
      issues,
      "REVIEW_CALLS_EXCEEDED",
      reviewCalls,
      policy.call_limits.maximum_review_calls,
    );
    checkCallLimit(
      issues,
      "SUPPORT_CALLS_EXCEEDED",
      supportCalls,
      policy.call_limits.maximum_support_calls,
    );
    checkCallLimit(
      issues,
      "ADJUDICATION_CALLS_EXCEEDED",
      adjudicationCalls,
      policy.call_limits.maximum_failed_terra_escalations,
    );
  }
  checkCallLimit(
    issues,
    "CONCURRENCY_EXCEEDED",
    evidence?.peak_concurrent_calls,
    policy.call_limits.maximum_concurrent_subagents,
  );
  checkCallLimit(
    issues,
    "BROAD_REREVIEW_EXCEEDED",
    evidence?.rereviews?.broad,
    policy.call_limits.maximum_broad_rereviews,
  );
  checkCallLimit(
    issues,
    "NARROW_REREVIEW_EXCEEDED",
    evidence?.rereviews?.narrow,
    policy.call_limits.maximum_narrow_rereviews,
  );
  if (
    Number.isInteger(evidence?.rereviews?.narrow)
    && evidence.rereviews.narrow !== narrowReviewCalls
  ) {
    issues.push(routingIssue(
      "NARROW_REREVIEW_COUNT_MISMATCH",
      `rereviews.narrow records ${evidence.rereviews.narrow}, but ${narrowReviewCalls} calls are marked narrow_rereview`,
    ));
  }
  if (
    evidence?.rereviews?.narrow > 0
    && (typeof evidence.rereviews.reason !== "string" || evidence.rereviews.reason.trim() === "")
  ) {
    issues.push(routingIssue(
      "NARROW_REREVIEW_REASON_MISSING",
      "a narrow rereview requires the confirmed P0/P1 repair reason",
    ));
  }

  return issues;
}

function buildPlanningRoute(mode, taskLane, complex, policy) {
  if (mode !== "plan") {
    return {
      required: false,
      role: null,
      model: null,
      reasoning_effort: null,
      human_decision_required: false,
    };
  }
  if (taskLane === "release") {
    return {
      required: true,
      ...cloneRoute(policy.routes.production_adjudication),
      human_decision_required: true,
    };
  }
  if (complex) {
    return {
      required: true,
      ...cloneRoute(policy.routes.planning_escalation),
      human_decision_required: false,
    };
  }
  return {
    required: false,
    role: null,
    model: null,
    reasoning_effort: null,
    human_decision_required: false,
  };
}

function collectRequiredSkills(
  intent,
  mode,
  capabilities,
  candidates,
  currentSpecPaths,
  rules,
) {
  const skills = [];
  if (mode === "review") skills.push("zapna-slice-review-verdict");
  for (const capability of capabilities) {
    skills.push(...array(rules.capabilities?.[capability]));
  }
  for (const rule of array(rules.intent)) {
    if (array(rule.terms).some((term) => intent.includes(normalized(term)))) {
      skills.push(...array(rule.skills));
    }
  }
  const integration = rules.integration;
  const intentSpecs = unique(intent.match(/\bv2-\d{3}\b/g) ?? []);
  const currentSpecs = new Set(array(currentSpecPaths)
    .map(normalizePath)
    .filter((path) => path.startsWith("docs/specs/"))
    .flatMap((path) => path.match(/\bv2-\d{3}\b/g) ?? []));
  const matchedCurrentSpecs = intentSpecs.filter((spec) => currentSpecs.has(spec));
  const integrationTerm = array(integration?.terms).some((term) =>
    intent.includes(normalized(term)));
  const qualifiedCandidates = candidates.filter((candidate) =>
    ["high", "medium"].includes(candidate?.confidence));
  const candidateCapabilities = unique(
    qualifiedCandidates.flatMap((candidate) => array(candidate.capability_ids)),
  );
  const capabilityThreshold = Number.isInteger(integration?.minimum_capabilities)
    && candidateCapabilities.length >= integration.minimum_capabilities;
  const specThreshold = Number.isInteger(integration?.minimum_current_specs)
    && matchedCurrentSpecs.length >= integration.minimum_current_specs;
  const crossOwnerCandidate = capabilityThreshold
    && unique(qualifiedCandidates.map((candidate) => candidate.module_id).filter(Boolean)).length > 1;
  if (
    typeof integration?.skill === "string"
    && (integrationTerm || crossOwnerCandidate || specThreshold)
  ) {
    skills.push(integration.skill);
  }
  return unique(skills);
}

function collectFocusedChecks(path, candidates, rules) {
  const commands = candidates.flatMap((candidate) => array(candidate.focused_checks));
  for (const rule of array(rules)) {
    if (path === rule.path_prefix || path.startsWith(`${rule.path_prefix}/`)) {
      commands.push(...array(rule.commands));
    }
  }
  return unique(commands);
}

function isDirectCandidate(candidate) {
  if (candidate?.confidence === "high") return true;
  return array(candidate?.match_reasons).some((reason) =>
    DIRECT_MATCH_PREFIXES.some((prefix) => reason.startsWith(prefix))
    && !reason.startsWith("capability terms ")
    && !reason.startsWith("alias terms "));
}

function isStrongSoleCandidate(candidate, candidateCount, queryPath) {
  if (candidateCount !== 1) return false;
  const candidatePath = normalizePath(candidate?.path);
  if (queryPath && candidatePath && firstPathSegment(queryPath) !== firstPathSegment(candidatePath)) {
    return false;
  }
  const semanticReasons = array(candidate?.match_reasons).filter((reason) =>
    reason.startsWith("capability terms ")
    || reason.startsWith("alias terms ")
    || reason === "summary terms");
  return semanticReasons.length >= 2;
}

function firstPathSegment(value) {
  return normalizePath(value).split("/")[0] ?? "";
}

function isExactSupportIntent(intent) {
  return [
    "compare exact",
    "extract",
    "find symbol",
    "list files",
    "locate",
  ].some((term) => intent.includes(term));
}

function firstPrefix(path, prefixes) {
  if (!path) return null;
  return array(prefixes).find((prefix) =>
    path === withoutTrailingSlash(prefix) || path.startsWith(prefix)) ?? null;
}

function firstTerm(intent, terms) {
  return array(terms).find((term) => intent.includes(normalized(term))) ?? null;
}

function cloneRoute(route) {
  return {
    role: route.role,
    model: route.model,
    ...(route.reasoning_effort
      ? { reasoning_effort: route.reasoning_effort }
      : {}),
  };
}

function validatePolicy(policy) {
  if (policy?.schema_version !== "agent-routing.v1") {
    throw new Error("agent routing policy must use agent-routing.v1");
  }
  if (!["advisory", "blocking"].includes(policy.routing_mode)) {
    throw new Error("agent routing policy mode must be advisory or blocking");
  }
  for (const key of [
    "implementation_standard",
    "implementation_complex",
    "review_standard",
    "review_high_risk",
    "planning_escalation",
    "production_adjudication",
    "support",
  ]) {
    if (!policy.routes?.[key]?.role || !policy.routes[key].model) {
      throw new Error(`agent routing policy is missing route ${key}`);
    }
  }
  const integration = policy.skill_rules?.integration;
  if (
    typeof integration?.skill !== "string"
    || integration.skill.trim() === ""
    || !Array.isArray(integration.terms)
    || !Number.isInteger(integration.minimum_capabilities)
    || integration.minimum_capabilities < 2
    || !Number.isInteger(integration.minimum_current_specs)
    || integration.minimum_current_specs < 2
  ) {
    throw new Error("agent routing policy has an invalid integration skill rule");
  }
}

function normalized(value) {
  return String(value ?? "").toLowerCase().replaceAll("\\", "/");
}

function normalizePath(value) {
  return normalized(value).replace(/^\.\/+/, "");
}

function withoutTrailingSlash(value) {
  return String(value).replace(/\/+$/, "");
}

function unique(values) {
  return [...new Set(values)];
}

function checkCallLimit(issues, code, actual, maximum) {
  if (!Number.isInteger(actual) || actual < 0) {
    issues.push(routingIssue(code, "value must be a non-negative integer"));
  } else if (actual > maximum) {
    issues.push(routingIssue(code, `${actual} exceeds the configured maximum of ${maximum}`));
  }
}

function routingIssue(code, message) {
  return { code, message };
}

function array(value) {
  return Array.isArray(value) ? value : [];
}
