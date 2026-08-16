import assert from "node:assert/strict";
import { access, readFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

import {
  buildTaskRouting,
  loadAgentRoutingPolicy,
  validateRoutingEvidence,
} from "./agent-routing.mjs";

const repositoryRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..");

function candidate(capability, options = {}) {
  return {
    module_id: options.module_id ?? "core.example",
    path: options.path ?? "services/core/internal/example",
    capability_ids: [capability],
    confidence: options.confidence ?? "high",
    match_reasons: options.match_reasons ?? [`capability ${capability}`],
    focused_checks: options.focused_checks ?? ["pnpm repo:test:unit"],
  };
}

test("routes repository tooling as standard work without trusting weak product matches", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "simplify repository context tooling",
      path: "tools/repo-layout",
      mode: "implement",
    },
    candidates: [
      candidate("data.rls-context", {
        confidence: "medium",
        match_reasons: ["capability terms for data.rls-context", "summary terms"],
      }),
    ],
    warnings: ["stale_graph"],
  }, policy);

  assert.equal(routing.task_lane, "standard");
  assert.equal(routing.risk_level, "normal");
  assert.equal(routing.capsule_requirement, "none");
  assert.deepEqual(routing.implementation_route, {
    role: "zapna-implementer",
    model: "gpt-5.6-terra",
    reasoning_effort: "medium",
  });
  assert.equal(routing.review_route.model, "gpt-5.6-terra");
  assert.equal(routing.review_route.reasoning_effort, "high");
  assert.equal(routing.support_route.model, "gpt-5.6-luna");
  assert.equal(routing.support_route.read_only, true);
  assert.equal(routing.support_route.maximum_calls, 1);
  assert.deepEqual(routing.focused_checks, [
    "pnpm --filter @zapna/repo-layout test",
    "pnpm repo:context:eval",
  ]);
});

test("routes protected payment work to Terra implementation and Sol review", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "verify a Razorpay payment webhook",
      path: "services/core/internal/storepayments",
      mode: "implement",
    },
    candidates: [candidate("payment.razorpay")],
    warnings: [],
  }, policy);

  assert.equal(routing.task_lane, "protected");
  assert.equal(routing.risk_level, "high");
  assert.equal(routing.capsule_requirement, "full");
  assert.equal(routing.implementation_route.model, "gpt-5.6-terra");
  assert.equal(routing.implementation_route.reasoning_effort, "high");
  assert.equal(routing.review_route.model, "gpt-5.6-sol");
  assert.equal(routing.review_route.reasoning_effort, "high");
  assert.equal(routing.agent_call_limits.maximum_concurrent_subagents, 2);
  assert.equal(routing.agent_call_limits.maximum_narrow_rereviews, 1);
  assert.equal(routing.required_skills.includes("zapna-paise-discipline"), true);
});

test("uses a sole semantically supported owner for protected routing", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "redact unsafe operational fields from telemetry",
      mode: "implement",
    },
    candidates: [
      candidate("privacy.pii-log-scrubbing", {
        confidence: "low",
        match_reasons: [
          "alias terms for \"safe telemetry\"",
          "summary terms",
        ],
      }),
    ],
    warnings: ["stale_graph"],
  }, policy);

  assert.equal(routing.task_lane, "protected");
  assert.equal(routing.risk_level, "high");
  assert.equal(routing.review_route.model, "gpt-5.6-sol");
});

test("routes release adjudication to Sol xhigh with human ownership", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "decide production readiness for the release",
      path: "docs/release/production-readiness",
      mode: "plan",
    },
    candidates: [],
    warnings: ["no_match"],
  }, policy);

  assert.equal(routing.task_lane, "release");
  assert.equal(routing.risk_level, "high");
  assert.equal(routing.planning_route.required, true);
  assert.equal(routing.planning_route.model, "gpt-5.6-sol");
  assert.equal(routing.planning_route.reasoning_effort, "xhigh");
  assert.equal(routing.planning_route.human_decision_required, true);
});

test("routes one failed Terra attempt to Sol high adjudication", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "adjudicate a failed Terra attempt",
      mode: "plan",
    },
    candidates: [],
    warnings: ["no_match"],
  }, policy);

  assert.equal(routing.task_lane, "standard");
  assert.equal(routing.planning_route.required, true);
  assert.equal(routing.planning_route.model, "gpt-5.6-sol");
  assert.equal(routing.planning_route.reasoning_effort, "high");
  assert.equal(routing.agent_call_limits.maximum_failed_terra_escalations, 1);
});

test("routes isolated prose changes without spawned agents", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "correct prose in an agent guide",
      path: "docs/agent-guides/example.md",
      mode: "implement",
    },
    candidates: [],
    warnings: ["no_match"],
  }, policy);

  assert.equal(routing.task_lane, "trivial");
  assert.equal(routing.capsule_requirement, "none");
  assert.equal(routing.implementation_route, null);
  assert.equal(routing.review_route.required, false);
  assert.equal(routing.support_route.maximum_calls, 0);
  assert.deepEqual(routing.required_skills, []);
});

test("ambiguous product ownership selects the protected lane", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "change the API contract and generated client",
      mode: "implement",
    },
    candidates: [
      candidate("api.contract-source"),
      candidate("api.generated-client", { module_id: "packages.api-client-ts" }),
    ],
    warnings: ["ambiguous_ownership"],
  }, policy);

  assert.equal(routing.task_lane, "protected");
  assert.equal(routing.capsule_requirement, "full");
  assert.equal(routing.risk_reasons.includes("ambiguous_ownership"), true);
});

test("emits vertical integration for explicit journeys and cross-owner capability chains", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const explicitJourney = buildTaskRouting({
    query: {
      intent: "prove the operator import flow end-to-end",
      mode: "implement",
    },
    candidates: [],
    warnings: ["no_match"],
  }, policy);
  assert.equal(
    explicitJourney.required_skills.includes("zapna-vertical-integration"),
    true,
  );

  const crossOwnerChain = buildTaskRouting({
    query: {
      intent: "connect upload creation to catalog approval",
      mode: "implement",
    },
    candidates: [
      candidate("storage.upload", { module_id: "core.upload" }),
      candidate("catalog.import-approval", {
        module_id: "core.catalog-import",
        confidence: "medium",
      }),
    ],
    warnings: [],
  }, policy);
  assert.equal(
    crossOwnerChain.required_skills.includes("zapna-vertical-integration"),
    true,
  );
});

test("emits vertical integration when an intent names multiple current specs", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "connect the accepted V2-029 handoff to V2-025",
      mode: "plan",
    },
    current_spec_paths: [
      "docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md",
      "docs/specs/V2-029-upload-service.md",
    ],
    candidates: [],
    warnings: ["no_match"],
  }, policy);

  assert.equal(routing.required_skills.includes("zapna-vertical-integration"), true);
});

test("does not emit vertical integration for isolated component work", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "repair upload checksum validation",
      mode: "implement",
    },
    candidates: [candidate("storage.upload", { module_id: "core.upload" })],
    warnings: [],
  }, policy);

  assert.equal(routing.required_skills.includes("zapna-vertical-integration"), false);
});

test("does not treat legacy or unknown V2 identifiers as current specs", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const routing = buildTaskRouting({
    query: {
      intent: "compare the legacy V2-001 contract to V2-999 notes",
      mode: "plan",
    },
    current_spec_paths: [],
    candidates: [],
    warnings: ["no_match"],
  }, policy);

  assert.equal(routing.required_skills.includes("zapna-vertical-integration"), false);
});

test("rejects an invalid vertical integration skill rule", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const invalid = structuredClone(policy);
  invalid.skill_rules.integration.minimum_capabilities = 1;

  assert.throws(
    () => buildTaskRouting({
      query: { intent: "prove an end-to-end flow", mode: "implement" },
      candidates: [],
      warnings: ["no_match"],
    }, invalid),
    /invalid integration skill rule/,
  );
});

test("project agent profiles bound nested Luna evidence calls and avoid automatic max effort", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const serialized = JSON.stringify(policy);
  assert.equal(serialized.includes('"max"'), false);
  assert.equal(serialized.includes('"ultra"'), false);

  const lunaProfile = await readFile(
    join(repositoryRoot, ".codex", "agents", "zapna-evidence-worker.toml"),
    "utf8",
  );
  assert.match(lunaProfile, /model = "gpt-5\.6-luna"/);
  assert.match(lunaProfile, /sandbox_mode = "read-only"/);
  assert.doesNotMatch(lunaProfile, /workspace-write/);
  assert.match(lunaProfile, /Do not edit/i);
  assert.match(lunaProfile, /choose architecture/i);
  assert.match(lunaProfile, /approve work or\s+readiness/i);
  assert.match(lunaProfile, /delegate work/i);
  assert.match(lunaProfile, /spawn child agents/i);
  assert.match(lunaProfile, /multi_agent = false/);

  const projectConfig = await readFile(join(repositoryRoot, ".codex", "config.toml"), "utf8");
  assert.match(projectConfig, /\[agents\]/);
  assert.match(projectConfig, /max_concurrent_threads_per_session = 2/);

  const parentProfiles = [
    ["zapna-implementer.toml", "gpt-5\\.6-terra", /coordinator remains the primary\s+implementer/i],
    ["zapna-reviewer.toml", "gpt-5\\.6-terra", /retains the review verdict/i],
    ["zapna-critical-reviewer.toml", "gpt-5\\.6-sol", /retains the review verdict/i],
    ["zapna-adjudicator.toml", "gpt-5\\.6-sol", /retains the adjudication conclusion/i],
  ];
  for (const [file, model, parentResponsibility] of parentProfiles) {
    const profile = await readFile(join(repositoryRoot, ".codex", "agents", file), "utf8");
    assert.match(profile, new RegExp(`model = "${model}"`));
    assert.match(profile, /at most one read-only[\s\S]*zapna-evidence-worker/i);
    assert.match(profile, /global\s+two-thread envelope/i);
    assert.match(profile, parentResponsibility);
    assert.match(profile, /multi_agent = true/);
  }

  const adjudicatorProfile = await readFile(
    join(repositoryRoot, ".codex", "agents", "zapna-adjudicator.toml"),
    "utf8",
  );
  assert.match(adjudicatorProfile, /model = "gpt-5\.6-sol"/);
  assert.doesNotMatch(adjudicatorProfile, /model_reasoning_effort/);
});

test("root agent instructions stay below the always-loaded budget", async () => {
  const instructions = await readFile(join(repositoryRoot, "AGENTS.md"), "utf8");
  assert.equal(
    Math.ceil(instructions.length / 4) <= 800,
    true,
    "AGENTS.md must stay within the 800-token approximation",
  );
  assert.match(instructions, /phase1:golden/);
  assert.match(instructions, /optional legacy audit tooling/i);
  assert.doesNotMatch(instructions, /journey.*prerequisite/i);
  await assert.rejects(
    access(join(repositoryRoot, "docs", "agent-guides", "model-orchestration.md")),
    /ENOENT/,
  );
});

test("validates routing evidence against the call envelope", async () => {
  const policy = await loadAgentRoutingPolicy(repositoryRoot);
  const evidence = JSON.parse(await readFile(
    join(repositoryRoot, "docs", "agent-guides", "agent-routing-evidence.example.json"),
    "utf8",
  ));

  assert.deepEqual(validateRoutingEvidence(evidence, policy), []);

  const narrowed = structuredClone(evidence);
  narrowed.calls.push({
    role: "zapna-reviewer",
    model: "gpt-5.6-terra",
    reasoning_effort: "high",
    read_only: true,
    outcome: "completed",
    confirmed_findings: 0,
    rerun_kind: "narrow_rereview",
  });
  narrowed.rereviews.narrow = 1;
  narrowed.rereviews.reason = "confirmed P1 repair";
  assert.deepEqual(validateRoutingEvidence(narrowed, policy), []);

  evidence.calls.push({
    role: "zapna-evidence-worker",
    model: "gpt-5.6-luna",
    reasoning_effort: "medium",
    read_only: false,
    outcome: "approved",
    confirmed_findings: 0,
  });
  evidence.rereviews.broad = 1;
  const issues = validateRoutingEvidence(evidence, policy);
  assert.equal(issues.some((issue) => issue.code === "LUNA_NOT_READ_ONLY"), true);
  assert.equal(issues.some((issue) => issue.code === "ROUTING_OUTCOME_INVALID"), true);
  assert.equal(issues.some((issue) => issue.code === "BROAD_REREVIEW_EXCEEDED"), true);

  const malformed = structuredClone(narrowed);
  malformed.outcome = "approved";
  malformed.user_authorized_overage = null;
  malformed.rereviews.reason = null;
  const malformedIssues = validateRoutingEvidence(malformed, policy);
  assert.equal(malformedIssues.some((issue) => issue.code === "ROUTING_OUTCOME_INVALID"), true);
  assert.equal(
    malformedIssues.some((issue) => issue.code === "ROUTING_OVERAGE_AUTHORITY_INVALID"),
    true,
  );
  assert.equal(
    malformedIssues.some((issue) => issue.code === "NARROW_REREVIEW_REASON_MISSING"),
    true,
  );
});

test("retired universal prompt is only a short compatibility redirect", async () => {
  const retired = await readFile(
    join(repositoryRoot, "docs", "agent-guides", "phase1-universal-agent-prompt.md"),
    "utf8",
  );
  const currentPromptGuide = await readFile(
    join(repositoryRoot, "docs", "agent-guides", "v2-029-universal-prompts.md"),
    "utf8",
  );

  assert.match(retired, /retired/i);
  assert.equal(Math.ceil(retired.length / 4) <= 250, true);
  assert.doesNotMatch(currentPromptGuide, /phase1-universal-agent-prompt/);
});

test("model replay manifest is capped and contains the required 8/8/4 corpus", async () => {
  const manifest = JSON.parse(await readFile(
    join(repositoryRoot, "tools", "repo-layout", "fixtures", "agent-model-replay.v1.json"),
    "utf8",
  ));

  assert.equal(manifest.schema_version, "agent-model-replay.v1");
  assert.equal(manifest.weekly_allowance_cap, 0.05);
  assert.equal(manifest.implementation_cases.length, 8);
  assert.equal(manifest.standard_review_cases.length, 8);
  assert.equal(manifest.high_risk_review_cases.length, 4);
  for (const item of manifest.implementation_cases) {
    assert.match(item.base_sha, /^[0-9a-f]{40}$/);
    assert.match(item.head_sha, /^[0-9a-f]{40}$/);
    assert.equal(item.route, "terra-medium");
  }
  assert.equal(manifest.standard_review_cases.every((item) =>
    item.route === "terra-high"), true);
  assert.equal(manifest.high_risk_review_cases.every((item) =>
    item.route === "sol-high"), true);
  for (const item of [
    ...manifest.implementation_cases,
    ...manifest.standard_review_cases,
    ...manifest.high_risk_review_cases,
  ]) {
    await access(join(repositoryRoot, ...item.evidence_path.split("/")));
  }
  for (const item of manifest.high_risk_review_cases) {
    assert.equal(item.expected_findings.every((finding) =>
      ["P0", "P1"].includes(finding.priority)), true);
  }
});
