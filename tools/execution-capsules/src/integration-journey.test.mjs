import assert from "node:assert/strict";
import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import {
  mkdir,
  readFile,
  rm,
  writeFile,
} from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";
import {
  applyJourneyTimePolicy,
  buildJourneyReceipt,
  classifyJourneyDescendantPath,
  checkChangedJourneyEvidence,
  checkJourneyClaim,
  computeJourneyRuntimeInputDigest,
  continueJourneyVerificationDescendant,
  correctJourneyFailureToEvidence,
  createIntegrationJourney,
  recordJourneyCheck,
  recordJourneyProgress,
  recordJourneyPreflight,
  recordJourneyStage,
  rebindJourneyCandidate,
  setJourneyAuthorityGap,
  summarizeJourney,
  validateIntegrationJourney,
  validateJourneyDefinition,
  validateJourneyBinding,
  validateJourneyReceipt,
  validateReceiptAgainstDefinition,
} from "./integration-journey.mjs";

const execFileAsync = promisify(execFile);
const repositoryRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..");
const definition = JSON.parse(await readFile(
  join(
    repositoryRoot,
    "tools",
    "execution-capsules",
    "journeys",
    "operator-import-publish.v1.json",
  ),
  "utf8",
));
const ownerBootstrapDefinition = JSON.parse(await readFile(
  join(
    repositoryRoot,
    "tools",
    "execution-capsules",
    "journeys",
    "owner-bootstrap.v1.json",
  ),
  "utf8",
));

test("the Phase 1 golden journey is one ordered candidate-bound cross-app receipt", async () => {
  const goldenDefinition = JSON.parse(await readFile(
    join(
      repositoryRoot,
      "tools",
      "execution-capsules",
      "journeys",
      "phase1-pilot-golden.v1.json",
    ),
    "utf8",
  ));

  assert.deepEqual(validateJourneyDefinition(goldenDefinition), []);
  assert.equal(goldenDefinition.id, "phase1-pilot-golden");
  assert.deepEqual(
    goldenDefinition.stages.map((stage) => stage.id),
    [
      "candidate-runtime",
      "owner-bootstrap",
      "store-outlet-configuration",
      "staff-provisioning",
      "workbook-upload-scan",
      "catalog-parse-map",
      "catalog-review-publish",
      "image-catalog-visibility",
      "customer-session",
      "customer-address",
      "customer-browse-cart",
      "cod-order-admission",
      "operator-order-observation",
      "picker-fulfilment",
      "rider-delivery",
      "customer-final-status",
    ],
  );
});

function newJourney() {
  return createIntegrationJourney(definition, {
    journey_id: "operator-import-test",
    base_sha: "a".repeat(40),
    candidate_sha: "b".repeat(40),
    runtime_input_digest: "9".repeat(64),
    fixture_ref: "sanitized-stock-fixture-v1",
    fixture_reset_state: "empty-outlet-reset-v1",
  }, {
    now: "2026-08-09T00:00:00.000Z",
  });
}

function preflight(journey) {
  return preflightAt(journey, "2026-08-09T00:01:00.000Z", "v1");
}

function preflightAt(journey, now, suffix) {
  return recordJourneyPreflight(journey, {
    artifact_digest: `core-artifact-${suffix}`,
    generated_client_digest: `generated-client-${suffix}`,
    migration_head: "migration-head-v1",
    configuration_digest: "configuration-v1",
    tls_endpoint: "https://zapna.invalid",
    tls_valid_until: "2026-08-16T00:00:00.000Z",
    supervisor_health: "wrapper-and-child-processes-healthy",
    evidence: [`artifacts/preflight-${suffix}.json`],
  }, {
    now,
  });
}

function identifiers(stage, suffix = "v1") {
  return Object.fromEntries(stage.identifier_fields.map((key) => [
    key,
    key === "price_paise" ? 1250 : key === "available_stock" ? 18 : `${key}-${suffix}`,
  ]));
}

function blockedStage(journey, failureClass, observed) {
  return {
    stage_id: journey.current_stage_id,
    status: "blocked",
    evidence: [`artifacts/${observed}.json`],
    failure_class: failureClass,
    expected: "server-issued identifier reaches the next owner",
    observed,
    owner: failureClass === "infrastructure" ? "Platform/SRE" : "core.api",
    narrow_repair: "repair only the active boundary",
    state_checkpoint_digest: ["fixture", "evidence", "infrastructure"].includes(failureClass)
      ? "8".repeat(64)
      : undefined,
  };
}

test("classifies deployable, verification, and evidence descendants mechanically", () => {
  assert.equal(
    classifyJourneyDescendantPath("services/core/internal/authstepup/msg91_otp.go"),
    "runtime_affecting",
  );
  assert.equal(
    classifyJourneyDescendantPath("services/core/internal/authstepup/msg91_otp_test.go"),
    "verification_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("tools/execution-capsules/src/integration-journey.test.mjs"),
    "verification_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("tools/affected-change-matrix/src/lib.mjs"),
    "verification_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("scripts/v2-029/upload-rc-synthetic.ts"),
    "verification_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("scripts/v2-029/upload-rc-synthetic-compose.ts"),
    "verification_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("scripts/v2-029/upload-rc-artifacts.ts"),
    "verification_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("scripts/repo/expo-gate.ts"),
    "verification_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("scripts/repo/db-gate.ts"),
    "verification_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("scripts/v2-029/upload-rc-seaweed-patch.ts"),
    "runtime_affecting",
  );
  assert.equal(classifyJourneyDescendantPath("progress.md"), "evidence_only");
  assert.equal(
    classifyJourneyDescendantPath("docs/agent-evidence/integration-journeys/green.json"),
    "evidence_only",
  );
  assert.equal(
    classifyJourneyDescendantPath("docs/specs/V2-026-identity-session-and-capability-foundation.md"),
    "runtime_affecting",
  );
  assert.equal(
    classifyJourneyDescendantPath("docs/architecture/customer-app-screen-contract-adoption.md"),
    "runtime_affecting",
  );
});

test("validates the checked-in operator import golden journey", () => {
  assert.deepEqual(validateJourneyDefinition(definition), []);
  assert.equal(definition.stages.at(-1).id, "customer-catalogue-read");
  assert.deepEqual(definition.terminal_identifier_fields, [
    "product_ref",
    "price_paise",
    "available_stock",
  ]);
  assert.equal(JSON.stringify(definition).includes("\"specs/"), false);
});

test("validates the invite-protected initial owner bootstrap journey", () => {
  assert.deepEqual(validateJourneyDefinition(ownerBootstrapDefinition), []);
  assert.equal(ownerBootstrapDefinition.stages[0].id, "invite-provisioned");
  assert.equal(ownerBootstrapDefinition.stages.at(-1).id, "store-shell-read");
  assert.deepEqual(ownerBootstrapDefinition.terminal_identifier_fields, [
    "owner_actor_id",
    "tenant_id",
    "store_id",
    "outlet_id",
  ]);
  assert.equal(
    ownerBootstrapDefinition.current_specs.includes(
      "docs/specs/V2-074-invite-only-supermarket-onboarding-and-activation.md",
    ),
    true,
  );
  assert.equal(JSON.stringify(ownerBootstrapDefinition).includes("\"specs/"), false);
});

test("records stages in order and requires the customer-visible terminal assertion", () => {
  let journey = preflight(newJourney());
  assert.throws(
    () => recordJourneyStage(journey, {
      stage_id: journey.stages[1].id,
      status: "passed",
      evidence: ["artifacts/out-of-order.json"],
      identifiers: identifiers(journey.stages[1]),
    }, { now: journey.updated_at }),
    /stage order requires upload/i,
  );

  for (const stage of journey.stages) {
    journey = recordJourneyStage(journey, {
      stage_id: stage.id,
      status: "passed",
      evidence: [`artifacts/${stage.id}.json`],
      identifiers: identifiers(stage),
    }, { now: journey.updated_at });
  }

  assert.equal(journey.verdict, "VERTICAL_SLICE_GREEN");
  assert.equal(checkJourneyClaim(journey, "vertical_slice_green").passed, true);
  const receipt = buildJourneyReceipt(journey);
  assert.deepEqual(validateJourneyReceipt(receipt), []);
  assert.deepEqual(receipt.terminal_assertion, {
    product_ref: "product_ref-v1",
    price_paise: 1250,
    available_stock: 18,
  });
});

test("rejects identifier changes between producer and consumer stages", () => {
  let journey = preflight(newJourney());
  const upload = journey.stages[0];
  const scan = journey.stages[1];
  journey = recordJourneyStage(journey, {
    stage_id: upload.id,
    status: "passed",
    evidence: ["artifacts/upload.json"],
    identifiers: identifiers(upload, "same"),
  }, { now: journey.updated_at });

  assert.throws(
    () => recordJourneyStage(journey, {
      stage_id: scan.id,
      status: "passed",
      evidence: ["artifacts/scan.json"],
      identifiers: {
        ...identifiers(scan, "same"),
        upload_id: "upload_id-different",
      },
    }, { now: journey.updated_at }),
    /upload_id must match upload/i,
  );

  journey = recordJourneyStage(journey, {
    stage_id: scan.id,
    status: "passed",
    evidence: ["artifacts/scan.json"],
    identifiers: identifiers(scan, "same"),
  }, { now: journey.updated_at });
  const forged = structuredClone(journey);
  forged.stage_results[1].identifiers.upload_id = "upload_id-forged";
  assert.match(
    validateIntegrationJourney(forged).join("\n"),
    /upload_id changes between upload and scan/i,
  );
});

test("stops at the first broken edge and requires one regression-bound candidate rebind", () => {
  let journey = preflight(newJourney());
  const upload = journey.stages[0];
  journey = recordJourneyStage(journey, {
    stage_id: upload.id,
    status: "blocked",
    evidence: ["artifacts/upload-failure.json"],
    failure_class: "contract",
    expected: "server-issued upload identifier",
    observed: "client discarded the response identifier",
    owner: "packages.api-client-ts",
    narrow_repair: "preserve the server-issued upload identifier",
  }, { now: journey.updated_at });
  assert.equal(journey.verdict, "BLOCKED_EDGE");
  assert.throws(
    () => recordJourneyStage(journey, {
      stage_id: upload.id,
      status: "passed",
      evidence: ["artifacts/upload-pass.json"],
      identifiers: identifiers(upload),
    }, { now: journey.updated_at }),
    /must be repaired and rebound/i,
  );

  journey = rebindJourneyCandidate(journey, {
    candidate_sha: "c".repeat(40),
    regression: "packages/api-client-ts/src/upload-response.test.mjs",
    checkpoint_evidence: "artifacts/reset-checkpoint-v2.json",
  }, { now: journey.updated_at });
  assert.equal(journey.first_broken_edge, null);
  assert.equal(journey.preflight.complete, false);
  assert.equal(journey.candidate.repair_batch, 1);
  assert.equal(journey.repair_batches[0].broken_edge.stage_id, "upload");
});

test("records a first-stage preflight failure without manufacturing complete preflight evidence", () => {
  const initial = newJourney();
  const first = initial.stages[0];
  assert.equal(initial.preflight.complete, false);
  assert.throws(
    () => recordJourneyStage(initial, {
      stage_id: first.id,
      status: "passed",
      evidence: ["worker-job:unproven-preflight"],
      identifiers: identifiers(first),
    }, { now: initial.updated_at }),
    /candidate preflight must be complete/i,
  );

  const blocked = recordJourneyStage(initial, {
    stage_id: first.id,
    status: "blocked",
    evidence: ["worker-job:preflight-startup-failure"],
    failure_class: "contract",
    expected: "candidate runtime starts with every required file-backed secret",
    observed: "candidate runtime rejects one missing file-backed secret",
    owner: "runtime.retained-stack",
    narrow_repair: "bind the existing secret through the deployment contract",
  }, { now: initial.updated_at });

  assert.equal(blocked.preflight.complete, false);
  assert.equal(blocked.verdict, "BLOCKED_EDGE");
  assert.equal(blocked.first_broken_edge?.stage_id, first.id);
  assert.deepEqual(validateIntegrationJourney(blocked), []);
});

test("rebinds an incomplete preflight without manufacturing a broken edge or repair attempt", () => {
  let journey = newJourney();
  journey = rebindJourneyCandidate(journey, {
    candidate_sha: "c".repeat(40),
    runtime_input_digest: "d".repeat(64),
    regression: "provider configuration preflight passed",
    checkpoint_evidence: "worker-job:provider-config-probe",
  }, { now: journey.updated_at });
  assert.equal(journey.candidate.repo_sha, "c".repeat(40));
  assert.equal(journey.candidate.runtime_input_digest, "d".repeat(64));
  assert.equal(journey.candidate.repair_batch, 0);
  assert.deepEqual(journey.repair_batches, []);
  assert.equal(journey.preflight_rebindings.length, 1);
  assert.equal(journey.preflight_rebindings[0].previous_candidate_sha, "b".repeat(40));
  assert.equal(journey.preflight_rebindings[0].candidate_sha, "c".repeat(40));
  assert.equal(journey.first_broken_edge, null);
  assert.equal(journey.preflight.complete, false);
  assert.deepEqual(validateIntegrationJourney(journey), []);

  const completed = preflight(journey);
  assert.throws(
    () => rebindJourneyCandidate(completed, {
      candidate_sha: "e".repeat(40),
      runtime_input_digest: "f".repeat(64),
      regression: "late replacement",
      checkpoint_evidence: "worker-job:late",
    }, { now: completed.updated_at }),
    /active BLOCKED_EDGE or an incomplete untouched preflight/i,
  );
});

test("records ordered resumable checks with candidate artifact and exact next command", () => {
  const checkedDefinition = structuredClone(definition);
  checkedDefinition.stages[0].checks = [
    { id: "upload-contract", success_probe: "upload request returns its server identifier" },
    { id: "upload-readback", success_probe: "upload readback returns the same identifier" },
  ];
  let journey = createIntegrationJourney(checkedDefinition, {
    journey_id: "operator-import-checks",
    base_sha: "a".repeat(40),
    candidate_sha: "b".repeat(40),
    fixture_ref: "sanitized-stock-fixture-v1",
    fixture_reset_state: "empty-outlet-reset-v1",
  }, {
    now: "2026-08-09T00:00:00.000Z",
  });
  journey = preflight(journey);
  assert.equal(journey.current_check_id, "upload-contract");
  assert.throws(
    () => recordJourneyStage(journey, {
      stage_id: journey.current_stage_id,
      status: "passed",
      evidence: ["artifacts/upload-stage.json"],
      identifiers: identifiers(journey.stages[0]),
    }, { now: journey.updated_at }),
    /requires check upload-contract/i,
  );
  journey = recordJourneyCheck(journey, {
    stage_id: journey.current_stage_id,
    check_id: "upload-contract",
    identifiers: { upload_id: "upload-check-v1" },
    evidence: ["artifacts/upload-contract.json"],
    resume_command:
      "pnpm repo:journey:record --journey operator-import-checks --stage upload --check upload-readback --check-pass",
  }, { now: journey.updated_at });
  assert.equal(journey.current_check_id, "upload-readback");
  assert.equal(journey.check_results[0].artifact_digest, "core-artifact-v1");
  assert.equal(
    summarizeJourney(journey, { current: true }, { now: journey.updated_at }).resume_command,
    journey.check_results[0].resume_command,
  );
  journey = recordJourneyCheck(journey, {
    stage_id: journey.current_stage_id,
    check_id: "upload-readback",
    identifiers: { upload_id: "upload-check-v1" },
    evidence: ["artifacts/upload-readback.json"],
    resume_command:
      "pnpm repo:journey:record --journey operator-import-checks --stage upload --pass",
  }, { now: journey.updated_at });
  assert.equal(journey.current_check_id, null);
  assert.equal(
    summarizeJourney(journey, { current: true }, { now: journey.updated_at }).resume_command,
    journey.check_results[1].resume_command,
  );
  journey = recordJourneyStage(journey, {
    ...blockedStage(journey, "fixture", "upload-readback-harness-failed"),
    stage_id: journey.current_stage_id,
  }, { now: journey.updated_at });
  const forgedReceipt = buildJourneyReceipt(journey);
  forgedReceipt.check_evidence[0].check_id = "upload-readback";
  assert.equal(
    validateReceiptAgainstDefinition(forgedReceipt, checkedDefinition).some((issue) =>
      issue.includes("ordered definition-check prefix")),
    true,
  );
});

test("candidate rebind archives old evidence and requires every stage to replay", () => {
  let journey = preflight(newJourney());
  const upload = journey.stages[0];
  const scan = journey.stages[1];
  journey = recordJourneyStage(journey, {
    stage_id: upload.id,
    status: "passed",
    evidence: ["artifacts/upload-old-candidate.json"],
    identifiers: identifiers(upload, "old"),
  }, { now: journey.updated_at });
  journey = recordJourneyStage(journey, {
    ...blockedStage(journey, "contract", "scan-contract-broken"),
    stage_id: scan.id,
  }, { now: journey.updated_at });

  journey = rebindJourneyCandidate(journey, {
    candidate_sha: "c".repeat(40),
    regression: "services/core/internal/uploads/scan_contract_test.go",
    checkpoint_evidence: "artifacts/reset-checkpoint-v2.json",
  }, { now: journey.updated_at });

  assert.equal(journey.stage_results.length, 0);
  assert.equal(journey.current_stage_id, upload.id);
  assert.equal(journey.repair_batches[0].completed_stage_results[0].candidate_sha, "b".repeat(40));
  assert.equal(
    journey.repair_batches[0].completed_stage_results[0].evidence[0],
    "artifacts/upload-old-candidate.json",
  );

  journey = preflightAt(journey, "2026-08-09T00:02:00.000Z", "rebound");
  assert.throws(
    () => recordJourneyStage(journey, {
      stage_id: scan.id,
      status: "passed",
      evidence: ["artifacts/scan-new-candidate.json"],
      identifiers: identifiers(scan, "new"),
    }, { now: journey.updated_at }),
    /stage order requires upload/i,
  );

  for (const stage of journey.stages) {
    journey = recordJourneyStage(journey, {
      stage_id: stage.id,
      status: "passed",
      evidence: [`artifacts/${stage.id}-new-candidate.json`],
      identifiers: identifiers(stage, "new"),
    }, { now: journey.updated_at });
  }
  assert.equal(journey.verdict, "VERTICAL_SLICE_GREEN");
  assert.equal(journey.stage_results.every((result) =>
    result.candidate_sha === "c".repeat(40)), true);
});

test("stops after 45 minutes without new evidence and after 90 minutes on one edge", () => {
  const preflightStall = applyJourneyTimePolicy(newJourney(), {
    now: "2026-08-09T00:45:00.000Z",
  });
  assert.equal(preflightStall.verdict, "STALLED");
  assert.equal(preflightStall.edge_control.stop_reason, "no_new_evidence_limit");

  let journey = preflight(newJourney());
  let evaluated = applyJourneyTimePolicy(journey, {
    now: "2026-08-09T00:46:00.000Z",
  });
  assert.equal(evaluated.verdict, "STALLED");
  assert.equal(evaluated.edge_control.stop_reason, "no_new_evidence_limit");
  assert.throws(
    () => recordJourneyStage(evaluated, {
      stage_id: evaluated.current_stage_id,
      status: "passed",
      evidence: ["artifacts/late-pass.json"],
      identifiers: identifiers(evaluated.stages[0]),
    }),
    /journey work is stopped/i,
  );

  journey = preflight(newJourney());
  journey = recordJourneyProgress(journey, {
    stage_id: journey.current_stage_id,
    evidence: ["artifacts/new-boundary-trace.json"],
  }, {
    now: "2026-08-09T00:45:00.000Z",
  });
  evaluated = applyJourneyTimePolicy(journey, {
    now: "2026-08-09T01:31:00.000Z",
  });
  assert.equal(evaluated.verdict, "STALLED");
  assert.equal(evaluated.edge_control.stop_reason, "edge_time_limit");
  assert.equal(summarizeJourney(evaluated, { current: true }, {
    now: "2026-08-09T01:31:00.000Z",
  }).status, "stalled");
});

test("does not allow repeated preflight evidence to reset the no-progress timer", () => {
  const journey = preflightAt(newJourney(), "2026-08-09T00:01:00.000Z", "original");
  assert.throws(
    () => preflightAt(journey, "2026-08-09T00:44:00.000Z", "duplicate"),
    /preflight is immutable once complete/i,
  );
  const stalled = applyJourneyTimePolicy(journey, {
    now: "2026-08-09T00:46:00.000Z",
  });
  assert.equal(stalled.verdict, "STALLED");
  assert.equal(stalled.edge_control.stop_reason, "no_new_evidence_limit");
  assert.equal(stalled.edge_control.progress_events.length, 1);
});

test("only genuinely new evidence extends the no-progress window", () => {
  let journey = preflight(newJourney());
  journey = recordJourneyProgress(journey, {
    stage_id: journey.current_stage_id,
    evidence: ["artifacts/trace-v1.json"],
  }, {
    now: "2026-08-09T00:30:00.000Z",
  });
  assert.throws(
    () => recordJourneyProgress(journey, {
      stage_id: journey.current_stage_id,
      evidence: ["artifacts/trace-v1.json"],
    }, {
      now: "2026-08-09T00:31:00.000Z",
    }),
    /genuinely new evidence/i,
  );
  const evaluated = applyJourneyTimePolicy(journey, {
    now: "2026-08-09T01:14:00.000Z",
  });
  assert.equal(evaluated.verdict, "INTEGRATION_READY");
  assert.equal(evaluated.edge_control.last_progress_at, "2026-08-09T00:30:00.000Z");
});

test("repeating an infrastructure fingerprint twice stops product repair", () => {
  let journey = preflight(newJourney());
  const failure = blockedStage(journey, "infrastructure", "supervisor-child-is-dead");
  journey = recordJourneyStage(journey, failure, {
    now: "2026-08-09T00:02:00.000Z",
  });
  journey = rebindJourneyCandidate(journey, {
    candidate_sha: "c".repeat(40),
    regression: "artifacts/supervisor-child-regression.json",
    checkpoint_evidence: "artifacts/host-reset-v1.json",
  }, {
    now: "2026-08-09T00:03:00.000Z",
  });
  journey = recordJourneyPreflight(journey, {
    artifact_digest: "core-artifact-v2",
    generated_client_digest: "generated-client-v2",
    migration_head: "migration-head-v1",
    configuration_digest: "configuration-v1",
    tls_endpoint: "https://zapna.invalid",
    tls_valid_until: "2026-08-16T00:00:00.000Z",
    supervisor_health: "wrapper-healthy-child-dead",
    evidence: ["artifacts/preflight-v2.json"],
  }, {
    now: "2026-08-09T00:04:00.000Z",
  });
  journey = recordJourneyStage(journey, {
    ...failure,
    stage_id: journey.current_stage_id,
  }, {
    now: "2026-08-09T00:05:00.000Z",
  });
  assert.equal(journey.verdict, "INFRA_BLOCKED");
  assert.equal(journey.edge_control.stop_reason, "same_infrastructure_failure_twice");
  assert.equal(journey.edge_control.repair_attempts, 1);
  assert.deepEqual(journey.edge_control.reset_counts, [1]);
  assert.equal(validateJourneyReceipt(buildJourneyReceipt(journey)).length, 0);
});

test("continues a bounded fixture correction without rebinding byte-identical runtime", () => {
  let journey = preflight(newJourney());
  journey = recordJourneyStage(
    journey,
    blockedStage(journey, "fixture", "invalid-test-idempotency-key"),
    { now: "2026-08-09T00:02:00.000Z" },
  );
  const runtimeDigest = "9".repeat(64);
  assert.throws(
    () => continueJourneyVerificationDescendant(journey, {
      working_repo_sha: "c".repeat(40),
      binding: {
        current: true,
        classification: "verification_only",
        runtime_input_digest: runtimeDigest,
        candidate_runtime_input_digest: runtimeDigest,
        changed_paths: [
          "services/core/internal/owneronboarding/postgres_store_integration_test.go",
        ],
      },
      state_evidence: "changed-pilot-state-readback",
      state_checkpoint_digest: "7".repeat(64),
      evidence: ["cloud-fixture-validation-reproducer"],
      resume_command: "pnpm repo:journey:status --journey operator-import-test",
    }, { now: "2026-08-09T00:03:00.000Z" }),
    /unchanged durable state/i,
  );
  journey = continueJourneyVerificationDescendant(journey, {
    working_repo_sha: "c".repeat(40),
    binding: {
      current: true,
      classification: "verification_only",
      runtime_input_digest: runtimeDigest,
      candidate_runtime_input_digest: runtimeDigest,
      changed_paths: [
        "services/core/internal/owneronboarding/postgres_store_integration_test.go",
      ],
    },
    state_evidence: "empty-pilot-state-readback-v1",
    state_checkpoint_digest: "8".repeat(64),
    evidence: ["cloud-fixture-validation-reproducer"],
    resume_command: "pnpm repo:journey:status --journey operator-import-test",
  }, { now: "2026-08-09T00:03:00.000Z" });

  assert.equal(journey.candidate.repo_sha, "b".repeat(40));
  assert.equal(journey.candidate.working_repo_sha, "c".repeat(40));
  assert.equal(journey.verdict, "INTEGRATION_READY");
  assert.equal(journey.first_broken_edge, null);
  assert.equal(journey.repair_batches.length, 0);
  assert.equal(journey.verification_corrections.length, 1);
  assert.equal(validateIntegrationJourney(journey).length, 0);
});

test("preserves verification correction audit history across a later product rebind", () => {
  let journey = preflight(newJourney());
  journey = recordJourneyStage(
    journey,
    blockedStage(journey, "evidence", "diagnostic-output-was-incomplete"),
    { now: "2026-08-09T00:02:00.000Z" },
  );
  journey = continueJourneyVerificationDescendant(journey, {
    working_repo_sha: "c".repeat(40),
    binding: {
      current: true,
      classification: "verification_only",
      runtime_input_digest: "9".repeat(64),
      candidate_runtime_input_digest: "9".repeat(64),
      changed_paths: ["scripts/v2-029/upload-rc-synthetic.ts"],
    },
    control_only: true,
    state_evidence: "empty-pilot-state-readback-v1",
    state_checkpoint_digest: "8".repeat(64),
    evidence: ["bounded-diagnostic-added"],
    resume_command: "resume candidate runtime source snapshot",
  }, { now: "2026-08-09T00:03:00.000Z" });
  journey = recordJourneyStage(
    journey,
    blockedStage(journey, "product", "core-runtime-config-is-invalid"),
    { now: "2026-08-09T00:04:00.000Z" },
  );
  delete journey.failure_history;

  journey = rebindJourneyCandidate(journey, {
    candidate_sha: "d".repeat(40),
    runtime_input_digest: "7".repeat(64),
    regression: "core runtime configuration regression passed",
    checkpoint_evidence: "empty-pilot-state-readback-v1",
  }, { now: "2026-08-09T00:05:00.000Z" });

  assert.equal(validateIntegrationJourney(journey).length, 0);
  assert.equal(journey.candidate.repo_sha, "d".repeat(40));
  assert.equal(journey.edge_control.failure_fingerprints.length, 1);
  assert.equal(journey.edge_control.failure_fingerprints[0].failure_class, "product");
  assert.equal(journey.edge_control.repair_attempts, 1);
  assert.equal(journey.failure_history.length, 2);
  assert.equal(journey.verification_corrections.length, 1);
});

test("continues after an external intervention resolves a repeated evidence stop", () => {
  let journey = preflight(newJourney());
  const failure = blockedStage(journey, "evidence", "storage-policy-process-never-started");
  const runtimeDigest = "9".repeat(64);
  const continuation = (workingRepoSha, evidence, now) =>
    continueJourneyVerificationDescendant(journey, {
      working_repo_sha: workingRepoSha,
      binding: {
        current: true,
        classification: "verification_only",
        runtime_input_digest: runtimeDigest,
        candidate_runtime_input_digest: runtimeDigest,
        changed_paths: ["scripts/v2-029/upload-rc-synthetic.ts"],
      },
      control_only: true,
      state_evidence: "empty-pilot-state-readback-v1",
      state_checkpoint_digest: "8".repeat(64),
      evidence: [evidence],
      resume_command: "resume candidate runtime source snapshot",
    }, { now });

  journey = recordJourneyStage(journey, failure, {
    now: "2026-08-09T00:02:00.000Z",
  });
  journey = continuation(
    "c".repeat(40),
    "allowlisted-storage-diagnostic",
    "2026-08-09T00:03:00.000Z",
  );
  journey = recordJourneyStage(journey, failure, {
    now: "2026-08-09T00:04:00.000Z",
  });
  assert.equal(journey.verdict, "STALLED");
  assert.equal(journey.edge_control.stop_reason, "same_failure_fingerprint_twice");
  const forgedWithoutLaterIntervention = structuredClone(journey);
  forgedWithoutLaterIntervention.verdict = "INTEGRATION_READY";
  forgedWithoutLaterIntervention.first_broken_edge = null;
  forgedWithoutLaterIntervention.edge_control.state = "active";
  forgedWithoutLaterIntervention.edge_control.stop_reason = null;
  forgedWithoutLaterIntervention.edge_control.stopped_at = null;
  assert.equal(
    validateIntegrationJourney(forgedWithoutLaterIntervention).some((issue) =>
      issue.includes("repeated failure fingerprint")),
    true,
  );
  forgedWithoutLaterIntervention.verification_corrections[0].continued_at =
    "2026-08-09T00:05:01+14:00";
  assert.equal(
    validateIntegrationJourney(forgedWithoutLaterIntervention).some((issue) =>
      issue.includes("must follow its matched failure")),
    true,
  );

  journey = continuation(
    "d".repeat(40),
    "docker-disk-recovered-and-candidate-images-pretagged",
    "2026-08-09T00:05:00.000Z",
  );

  assert.equal(journey.verdict, "INTEGRATION_READY");
  assert.equal(journey.first_broken_edge, null);
  assert.equal(journey.verification_corrections.length, 2);
  assert.equal(journey.verification_corrections[1].control_only, true);
  assert.equal(
    journey.verification_corrections[1].failure_recorded_at,
    "2026-08-09T00:04:00.000Z",
  );
  assert.equal(journey.edge_control.state, "active");
  assert.equal(validateIntegrationJourney(journey).length, 0);
  const forgedEarlierFailureBinding = structuredClone(journey);
  forgedEarlierFailureBinding.verification_corrections[1].failure_recorded_at =
    "2026-08-09T00:02:00.000Z";
  assert.equal(
    validateIntegrationJourney(forgedEarlierFailureBinding).some((issue) =>
      issue.includes("repeated failure fingerprint")),
    true,
  );
});

test("rejects forged verification corrections for product and uncontrolled infrastructure failures", () => {
  let product = preflight(newJourney());
  const productFailure = blockedStage(product, "product", "provider-contract-is-broken");
  product = recordJourneyStage(product, productFailure, {
    now: "2026-08-09T00:02:00.000Z",
  });
  const productFingerprint = product.first_broken_edge.failure_fingerprint;
  product.edge_control.failure_fingerprints.push({
    fingerprint: productFingerprint,
    failure_class: "product",
    recorded_at: "2026-08-09T00:03:00.000Z",
  });
  product.first_broken_edge.recorded_at = "2026-08-09T00:03:00.000Z";
  product.verdict = "STALLED";
  product.edge_control.state = "stalled";
  product.edge_control.stop_reason = "same_failure_fingerprint_twice";
  product.edge_control.stopped_at = "2026-08-09T00:03:00.000Z";
  product.updated_at = "2026-08-09T00:03:00.000Z";
  const forgedProduct = structuredClone(product);
  forgedProduct.verification_corrections.push({
    sequence: 1,
    failure_fingerprint: productFingerprint,
    failure_class: "fixture",
    failure_recorded_at: "2026-08-09T00:03:00.000Z",
    control_only: false,
    previous_working_repo_sha: "b".repeat(40),
    working_repo_sha: "c".repeat(40),
    runtime_input_digest: "9".repeat(64),
    changed_paths: ["tools/execution-capsules/src/integration-journey.test.mjs"],
    journal_checkpoint_digest: "7".repeat(64),
    prior_state_checkpoint_digest: "8".repeat(64),
    state_checkpoint_digest: "8".repeat(64),
    state_evidence: "unchanged-pilot-state",
    evidence: ["forged-product-continuation"],
    resume_command: "resume candidate runtime source snapshot",
    continued_at: "2026-08-09T00:04:00.000Z",
  });
  forgedProduct.verdict = "INTEGRATION_READY";
  forgedProduct.first_broken_edge = null;
  forgedProduct.edge_control.state = "active";
  forgedProduct.edge_control.stop_reason = null;
  forgedProduct.edge_control.stopped_at = null;
  assert.equal(
    validateIntegrationJourney(forgedProduct).some((issue) =>
      issue.includes("failure_class does not match")),
    true,
  );

  let infrastructure = preflight(newJourney());
  infrastructure = recordJourneyStage(
    infrastructure,
    blockedStage(infrastructure, "infrastructure", "supervisor-child-is-dead"),
    { now: "2026-08-09T00:02:00.000Z" },
  );
  const forgedInfrastructure = structuredClone(infrastructure);
  const infrastructureFingerprint = infrastructure.first_broken_edge.failure_fingerprint;
  forgedInfrastructure.verification_corrections.push({
    sequence: 1,
    failure_fingerprint: infrastructureFingerprint,
    failure_class: "infrastructure",
    failure_recorded_at: "2026-08-09T00:02:00.000Z",
    control_only: false,
    previous_working_repo_sha: "b".repeat(40),
    working_repo_sha: "c".repeat(40),
    runtime_input_digest: "9".repeat(64),
    changed_paths: ["tools/execution-capsules/src/integration-journey.test.mjs"],
    journal_checkpoint_digest: "7".repeat(64),
    prior_state_checkpoint_digest: "8".repeat(64),
    state_checkpoint_digest: "8".repeat(64),
    state_evidence: "unchanged-pilot-state",
    evidence: ["forged-infrastructure-continuation"],
    resume_command: "resume candidate runtime source snapshot",
    continued_at: "2026-08-09T00:03:00.000Z",
  });
  forgedInfrastructure.verdict = "INTEGRATION_READY";
  forgedInfrastructure.first_broken_edge = null;
  forgedInfrastructure.edge_control.state = "active";
  forgedInfrastructure.edge_control.stop_reason = null;
  forgedInfrastructure.edge_control.stopped_at = null;
  assert.equal(
    validateIntegrationJourney(forgedInfrastructure).some((issue) =>
      issue.includes("requires control_only")),
    true,
  );
});

test("verification continuation refuses product and runtime-affecting corrections", () => {
  let journey = preflight(newJourney());
  journey = recordJourneyStage(
    journey,
    blockedStage(journey, "product", "provider-contract-is-broken"),
    { now: "2026-08-09T00:02:00.000Z" },
  );
  assert.throws(
    () => continueJourneyVerificationDescendant(journey, {
      working_repo_sha: "c".repeat(40),
      binding: {
        current: true,
        classification: "verification_only",
        runtime_input_digest: "9".repeat(64),
        candidate_runtime_input_digest: "9".repeat(64),
        changed_paths: ["services/core/internal/authstepup/msg91_otp_test.go"],
      },
      state_evidence: "state-readback-v1",
      state_checkpoint_digest: "8".repeat(64),
      evidence: ["product-failure-cannot-bypass"],
      resume_command: "pnpm repo:journey:status --journey operator-import-test",
    }),
    /cannot bypass product/i,
  );
});

test("corrects a coarse product failure only from bound failed and empty-state worker receipts", () => {
  let journey = preflight(newJourney());
  const candidateSHA = journey.candidate.repo_sha;
  const failedJobID = "job-20260809T000000000Z-cac4e001";
  const stateJobID = "job-20260809T000000001Z-cac4e002";
  journey = recordJourneyStage(
    journey,
    {
      ...blockedStage(
        journey,
        "product",
        `job ${failedJobID} failed with cache-candidate-transfer`,
      ),
      evidence: [`worker-job:${failedJobID}`],
    },
    { now: "2026-08-09T00:02:00.000Z" },
  );
  const original = structuredClone(journey.first_broken_edge);
  const failedObservation = {
    schema_version: "zapna.candidate-stack-failure.v1",
    candidate_sha: candidateSHA,
    failure_diagnostic: {
      phase_id: "synthetic.cache_candidate_seeded",
      stderr_sha256: "1".repeat(64),
      classification: "cache-candidate-transfer",
    },
    failed_phase_ids: ["synthetic.cache_candidate_seeded"],
  };
  const failedLogs = `${JSON.stringify({
    schema_version: "v2-029.operator.v1",
    command: "test-up",
    ok: false,
    failed_phase_ids: ["synthetic.cache_candidate_seeded"],
  })}\n${JSON.stringify(failedObservation)}\n`;
  const emptyStateObservation = {
    schema_version: "zapna.empty-state-readback.v1",
    candidate_sha: candidateSHA,
    fixture_state: "candidate-project-absent",
    containers: 0,
    volumes: 0,
    networks: 0,
    secrets_root_present: false,
    server_identifier_count: 0,
    rollback_stack_stopped: true,
    rollback_secrets_removed: true,
  };
  const stateLogs = `${JSON.stringify(emptyStateObservation)}\n`;
  const receipt = (jobID, status, exitCode, fixtureDigest, logs) => ({
    schema_version: "worker-command-receipt.v1",
    job_id: jobID,
    tree_sha: candidateSHA,
    command_digest: "2".repeat(64),
    worker_image: "zapna/test@sha256:fixture",
    fixture_digest: fixtureDigest,
    started_at: "2026-08-09T00:02:01.000Z",
    ended_at: "2026-08-09T00:02:02.000Z",
    duration_ms: 1000,
    exit_code: exitCode,
    status,
    passed: null,
    failed: null,
    skipped: null,
    stdout_sha256: createHash("sha256").update(logs).digest("hex"),
    stderr_sha256: "3".repeat(64),
  });
  const failedWorkerEvidence = {
    source: "remote-worker-status-and-logs",
    receipt: receipt(
      failedJobID,
      "failed",
      1,
      "candidate-generated-synthetic",
      failedLogs,
    ),
    logs: failedLogs,
  };
  const stateWorkerEvidence = {
    source: "remote-worker-status-and-logs",
    receipt: receipt(
      stateJobID,
      "passed",
      0,
      "candidate-empty-readback-v1",
      stateLogs,
    ),
    logs: stateLogs,
  };
  assert.throws(
    () => correctJourneyFailureToEvidence(journey, {
      failed_worker_evidence: {
        ...failedWorkerEvidence,
        receipt: {
          ...failedWorkerEvidence.receipt,
          tree_sha: "c".repeat(40),
        },
      },
      state_worker_evidence: stateWorkerEvidence,
      reason: "the allowlisted transfer label does not identify a product cause",
      evidence: [],
    }, { now: "2026-08-09T00:03:00.000Z" }),
    /active candidate/,
  );

  journey = correctJourneyFailureToEvidence(journey, {
    failed_worker_evidence: failedWorkerEvidence,
    state_worker_evidence: stateWorkerEvidence,
    reason: "the allowlisted transfer label does not identify a product cause",
    evidence: [],
  }, { now: "2026-08-09T00:03:00.000Z" });

  assert.equal(validateIntegrationJourney(journey).length, 0);
  assert.equal(journey.verdict, "BLOCKED_EDGE");
  assert.equal(journey.first_broken_edge.failure_class, "evidence");
  assert.notEqual(journey.first_broken_edge.failure_fingerprint, original.failure_fingerprint);
  assert.match(journey.first_broken_edge.state_checkpoint_digest, /^[0-9a-f]{64}$/);
  assert.equal(journey.failure_class_corrections.length, 1);
  assert.equal(
    journey.failure_class_corrections[0].original_failure_fingerprint,
    original.failure_fingerprint,
  );
  assert.equal(journey.edge_control.repair_attempts, 0);
  assert.equal(
    journey.failure_class_corrections[0].failed_worker_receipt.job_id,
    failedJobID,
  );
  assert.equal(
    journey.failure_class_corrections[0].state_worker_receipt.job_id,
    stateJobID,
  );
  assert.equal(
    journey.failure_history.some((failure) =>
      failure.fingerprint === original.failure_fingerprint
      && failure.failure_class === "product"),
    true,
  );

  const forged = structuredClone(journey);
  forged.failure_class_corrections[0].state_observation.server_identifier_count = 1;
  assert.match(
    validateIntegrationJourney(forged).join("\n"),
    /state_observation lost its empty-state proof|state_checkpoint_digest/,
  );

  const correctedFingerprint = journey.first_broken_edge.failure_fingerprint;
  journey = continueJourneyVerificationDescendant(journey, {
    working_repo_sha: "c".repeat(40),
    binding: {
      current: true,
      classification: "verification_only",
      runtime_input_digest: "9".repeat(64),
      candidate_runtime_input_digest: "9".repeat(64),
      changed_paths: ["scripts/v2-029/upload-rc-synthetic.ts"],
    },
    state_evidence: "empty-pilot-state-readback-v1",
    state_checkpoint_digest: journey.first_broken_edge.state_checkpoint_digest,
    evidence: ["worker-cache-transfer-diagnostic"],
    resume_command: "resume candidate runtime source snapshot",
  }, { now: "2026-08-09T00:04:00.000Z" });
  journey = applyJourneyTimePolicy(journey, { now: "2026-08-09T00:50:00.000Z" });
  assert.equal(journey.first_broken_edge.failure_class, "evidence");
  assert.notEqual(journey.first_broken_edge.failure_fingerprint, correctedFingerprint);
  assert.equal(validateIntegrationJourney(journey).length, 0);
});

test("initializes a proven empty checkpoint only for a timed-out preflight evidence stop", () => {
  let journey = newJourney();
  journey = applyJourneyTimePolicy(journey, { now: "2026-08-09T00:46:00.000Z" });
  assert.equal(journey.verdict, "STALLED");
  assert.equal(journey.first_broken_edge.failure_class, "evidence");
  assert.equal(journey.first_broken_edge.state_checkpoint_digest, undefined);
  const runtimeDigest = "9".repeat(64);
  assert.throws(
    () => continueJourneyVerificationDescendant(journey, {
      working_repo_sha: "c".repeat(40),
      binding: {
        current: true,
        classification: "verification_only",
        runtime_input_digest: runtimeDigest,
        candidate_runtime_input_digest: runtimeDigest,
        changed_paths: ["scripts/v2-029/upload-rc-synthetic.ts"],
      },
      control_only: true,
      state_evidence: "candidate-project-absent-readback",
      state_checkpoint_digest: "8".repeat(64),
      evidence: ["worker-empty-state-receipt"],
      resume_command: "resume candidate runtime source snapshot",
    }),
    /unchanged durable state/i,
  );
  journey = continueJourneyVerificationDescendant(journey, {
    working_repo_sha: "c".repeat(40),
    binding: {
      current: true,
      classification: "verification_only",
      runtime_input_digest: runtimeDigest,
      candidate_runtime_input_digest: runtimeDigest,
      changed_paths: ["scripts/v2-029/upload-rc-synthetic.ts"],
    },
    control_only: true,
    initialize_empty_state_checkpoint: true,
    state_evidence: "candidate-project-absent-readback",
    state_checkpoint_digest: "8".repeat(64),
    evidence: ["worker-empty-state-receipt"],
    resume_command: "resume candidate runtime source snapshot",
  }, { now: "2026-08-09T00:47:00.000Z" });
  assert.equal(journey.verdict, "COMPONENT_COMPLETE");
  assert.equal(journey.first_broken_edge, null);
  assert.equal(
    journey.verification_corrections.at(-1).prior_state_checkpoint_digest,
    "8".repeat(64),
  );

  let blocked = preflight(newJourney());
  blocked = recordJourneyStage(
    blocked,
    blockedStage(blocked, "evidence", "receipt-parser-failed"),
    { now: "2026-08-09T00:02:00.000Z" },
  );
  assert.throws(
    () => continueJourneyVerificationDescendant(blocked, {
      working_repo_sha: "c".repeat(40),
      binding: {
        current: true,
        classification: "verification_only",
        runtime_input_digest: runtimeDigest,
        candidate_runtime_input_digest: runtimeDigest,
        changed_paths: ["scripts/v2-029/upload-rc-synthetic.ts"],
      },
      control_only: true,
      initialize_empty_state_checkpoint: true,
      state_evidence: "candidate-project-absent-readback",
      state_checkpoint_digest: "7".repeat(64),
      evidence: ["worker-empty-state-receipt"],
      resume_command: "resume candidate runtime source snapshot",
    }),
    /unchanged durable state/i,
  );
});

test("budgets repairs per distinct failure fingerprint and one reset per attempt", () => {
  let journey = preflight(newJourney());
  const candidateShas = ["c".repeat(40), "d".repeat(40)];
  for (let index = 0; index < candidateShas.length; index += 1) {
    journey = recordJourneyStage(
      journey,
      blockedStage(journey, "contract", `distinct-contract-failure-${index + 1}`),
      { now: `2026-08-09T00:0${index * 3 + 2}:00.000Z` },
    );
    journey = rebindJourneyCandidate(journey, {
      candidate_sha: candidateShas[index],
      regression: `artifacts/regression-${index + 1}.json`,
      checkpoint_evidence: `artifacts/reset-${index + 1}.json`,
    }, {
      now: `2026-08-09T00:0${index * 3 + 3}:00.000Z`,
    });
    journey = preflightAt(
      journey,
      `2026-08-09T00:0${index * 3 + 4}:00.000Z`,
      `v${index + 2}`,
    );
  }
  journey = recordJourneyStage(
    journey,
    blockedStage(journey, "product", "third-distinct-failure"),
    { now: "2026-08-09T00:08:00.000Z" },
  );
  assert.equal(journey.verdict, "BLOCKED_EDGE");
  assert.equal(journey.edge_control.repair_attempts, 2);
  assert.deepEqual(journey.edge_control.reset_counts, [1, 1]);
  journey = rebindJourneyCandidate(journey, {
    candidate_sha: "e".repeat(40),
    regression: "artifacts/regression-3.json",
    checkpoint_evidence: "artifacts/reset-3.json",
  }, { now: "2026-08-09T00:09:00.000Z" });
  journey = preflightAt(journey, "2026-08-09T00:10:00.000Z", "v4");
  journey = recordJourneyStage(
    journey,
    blockedStage(journey, "product", "third-distinct-failure"),
    { now: "2026-08-09T00:11:00.000Z" },
  );
  assert.equal(journey.verdict, "STALLED");
  assert.equal(journey.edge_control.stop_reason, "same_failure_fingerprint_twice");
  assert.equal(journey.edge_control.repair_attempts, 3);
  assert.deepEqual(journey.edge_control.reset_counts, [1, 1, 1]);

  const forged = structuredClone(journey);
  forged.edge_control.reset_counts[2] = 2;
  assert.equal(
    validateIntegrationJourney(forged).some((issue) =>
      issue.includes("per-attempt reset limit")),
    true,
  );
  const weakenedPolicy = structuredClone(journey);
  weakenedPolicy.time_policy.edge_ceiling_minutes = 900;
  assert.equal(
    validateIntegrationJourney(weakenedPolicy).some((issue) =>
      issue.includes("must remain 90")),
    true,
  );
});

test("classifies external and authority stops without allowing implementation to continue", () => {
  let external = preflight(newJourney());
  external = recordJourneyStage(
    external,
    blockedStage(external, "external", "provider-credential-unavailable"),
    { now: "2026-08-09T00:02:00.000Z" },
  );
  assert.equal(external.verdict, "EXTERNAL_BLOCKED");
  assert.equal(summarizeJourney(external, { current: true }, {
    now: "2026-08-09T00:02:00.000Z",
  }).status, "external_blocked");

  let authority = preflight(newJourney());
  authority = setJourneyAuthorityGap(authority, {
    missing_rule: "No accepted rule defines the consumer-visible conflict outcome",
    requested_owner: "Product owner",
  }, {
    now: "2026-08-09T00:02:00.000Z",
  });
  assert.equal(authority.verdict, "AUTHORITY_GAP");
  assert.equal(authority.edge_control.stop_reason, "missing_product_authority");
  assert.equal(validateJourneyReceipt(buildJourneyReceipt(authority)).length, 0);
});

test("sanitized receipts reject secret-like evidence", () => {
  let journey = preflight(newJourney());
  for (const stage of journey.stages) {
    journey = recordJourneyStage(journey, {
      stage_id: stage.id,
      status: "passed",
      evidence: [`artifacts/${stage.id}.json`],
      identifiers: identifiers(stage),
    }, { now: journey.updated_at });
  }
  const receipt = buildJourneyReceipt(journey);
  receipt.preflight_evidence = ["Authorization: Bearer unsafe-token"];
  assert.equal(
    validateJourneyReceipt(receipt).some((issue) => issue.includes("secret or PII")),
    true,
  );
});

test("rejects forged green state and receipts that omit definition stages", () => {
  let journey = preflight(newJourney());
  for (const stage of journey.stages) {
    journey = recordJourneyStage(journey, {
      stage_id: stage.id,
      status: "passed",
      evidence: [`artifacts/${stage.id}.json`],
      identifiers: identifiers(stage),
    }, { now: journey.updated_at });
  }
  const forgedState = structuredClone(journey);
  forgedState.stage_results = [];
  forgedState.current_stage_id = forgedState.stages[0].id;
  assert.equal(
    validateIntegrationJourney(forgedState).some((issue) =>
      issue.includes("VERTICAL_SLICE_GREEN requires")),
    true,
  );

  const forgedReceipt = buildJourneyReceipt(journey);
  forgedReceipt.stage_evidence.pop();
  assert.equal(
    validateReceiptAgainstDefinition(forgedReceipt, definition).some((issue) =>
      issue.includes("every definition stage")),
    true,
  );
});

test("CI accepts only an evidence-only descendant of the exact green candidate", async () => {
  const root = join(tmpdir(), "zapna-integration-journey", "candidate-binding");
  await rm(root, { recursive: true, force: true });
  await mkdir(root, { recursive: true });
  await git(root, ["init"]);
  await git(root, ["config", "user.email", "journey-test@zapna.invalid"]);
  await git(root, ["config", "user.name", "Zapna Journey Test"]);
  await writeFile(join(root, "README.md"), "# fixture\n");
  const definitionDirectory = join(root, "tools", "execution-capsules", "journeys");
  await mkdir(definitionDirectory, { recursive: true });
  await writeFile(
    join(definitionDirectory, "operator-import-publish.v1.json"),
    `${JSON.stringify(definition, null, 2)}\n`,
  );
  for (const specPath of definition.current_specs) {
    const absolute = join(root, ...specPath.split("/"));
    await mkdir(dirname(absolute), { recursive: true });
    await writeFile(absolute, "# Current test authority\n");
  }
  await git(root, ["add", "."]);
  await git(root, ["commit", "-m", "fixture: baseline"]);
  const base = await rev(root);

  await mkdir(join(root, "services", "core", "internal", "catalogimport"), { recursive: true });
  await mkdir(join(root, "apps", "operator-dashboard", "src"), { recursive: true });
  await writeFile(
    join(root, "services", "core", "internal", "catalogimport", "apply.go"),
    "package catalogimport\n",
  );
  await writeFile(
    join(root, "apps", "operator-dashboard", "src", "import.ts"),
    "export const importFlow = true;\n",
  );
  await git(root, ["add", "."]);
  await git(root, ["commit", "-m", "feat: integrate import flow"]);
  const candidate = await rev(root);

  let journey = createIntegrationJourney(definition, {
    journey_id: "operator-import-ci",
    base_sha: base,
    candidate_sha: candidate,
    runtime_input_digest: await computeJourneyRuntimeInputDigest(root, candidate),
    fixture_ref: "sanitized-stock-fixture-v1",
    fixture_reset_state: "empty-outlet-reset-v1",
  }, {
    now: "2026-08-09T00:00:00.000Z",
  });
  journey = preflight(journey);
  await writeFile(
    join(root, "services", "core", "internal", "catalogimport", "apply.go"),
    "package catalogimport\n// uncommitted runtime contamination\n",
  );
  const dirtyBinding = await validateJourneyBinding(root, journey, candidate);
  assert.equal(dirtyBinding.current, false);
  assert.match(dirtyBinding.reason, /dirty deployable runtime inputs/i);
  await writeFile(
    join(root, "services", "core", "internal", "catalogimport", "apply.go"),
    "package catalogimport\n",
  );
  for (const stage of journey.stages) {
    journey = recordJourneyStage(journey, {
      stage_id: stage.id,
      status: "passed",
      evidence: [`artifacts/${stage.id}.json`],
      identifiers: identifiers(stage),
    }, { now: journey.updated_at });
  }
  const receiptDirectory = join(root, "docs", "agent-evidence", "integration-journeys");
  await mkdir(receiptDirectory, { recursive: true });
  const greenReceipt = buildJourneyReceipt(journey);
  const unboundGreenReceipt = structuredClone(greenReceipt);
  delete unboundGreenReceipt.candidate_binding;
  assert.equal(
    validateJourneyReceipt(unboundGreenReceipt).some((issue) =>
      issue.includes("green receipts require candidate_binding")),
    true,
  );
  await writeFile(
    join(receiptDirectory, "operator-import-ci.json"),
    `${JSON.stringify(greenReceipt, null, 2)}\n`,
  );
  await git(root, ["add", "."]);
  await git(root, ["commit", "-m", "evidence: bind green import journey"]);
  await writeFile(
    join(root, "services", "core", "internal", "catalogimport", "apply_test.go"),
    "package catalogimport\n// verification-only descendant\n",
  );
  await git(root, ["add", "."]);
  await git(root, ["commit", "-m", "test: add candidate verification"]);
  const evidenceHead = await rev(root);
  const paths = await changedPaths(root, base, evidenceHead);
  const accepted = await checkChangedJourneyEvidence({
    root,
    base,
    head: evidenceHead,
    paths,
    added_paths: paths,
  });
  assert.equal(accepted.passed, true);
  assert.equal(accepted.code, "VERTICAL_SLICE_GREEN");

  await writeFile(
    join(root, "services", "core", "internal", "catalogimport", "apply.go"),
    "package catalogimport\n// changed after evidence\n",
  );
  await git(root, ["add", "."]);
  await git(root, ["commit", "-m", "fix: mutate candidate after evidence"]);
  const staleHead = await rev(root);
  const stale = await checkChangedJourneyEvidence({
    root,
    base,
    head: staleHead,
    paths: await changedPaths(root, base, staleHead),
    added_paths: [],
  });
  assert.equal(stale.passed, false);
  assert.equal(stale.code, "JOURNEY_RECEIPT_REQUIRED");
});

async function git(root, args) {
  return execFileAsync("git", ["-C", root, ...args], { windowsHide: true });
}

async function rev(root) {
  return (await git(root, ["rev-parse", "HEAD"])).stdout.trim();
}

async function changedPaths(root, base, head) {
  const output = (await git(root, [
    "diff",
    "--name-only",
    "--diff-filter=ACMRD",
    `${base}...${head}`,
  ])).stdout;
  return output.split(/\r?\n/).filter(Boolean).map((path) => path.replaceAll("\\", "/"));
}
