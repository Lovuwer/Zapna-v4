import assert from "node:assert/strict";
import { test } from "node:test";

const evidence = await import("./production-readiness-evidence.ts");

test("V2-033 compatibility verification registry exactly matches Plan 32", () => {
  assert.equal(evidence.REQUIRED_V2_033_COMPATIBILITY_COMMANDS.length, 13);
  assert.equal(evidence.REQUIRED_V2_033_COMPATIBILITY_COMMANDS.at(-1),
    "corepack pnpm production-readiness:pack -- --spec V2-033 --scope current-spec-compatibility --out docs/release/production-readiness/v2-033/reviewer-packet.md");
  assert.equal(new Set(evidence.REQUIRED_V2_033_COMPATIBILITY_COMMANDS).size, 13);
  assert.deepEqual(
    evidence.REQUIRED_V2_033_COMPATIBILITY_PRE_PACKET_COMMANDS,
    evidence.REQUIRED_V2_033_COMPATIBILITY_COMMANDS.slice(0, -1),
  );
});

test("V2-029 verification command registry matches the Plan 08 gate surface", () => {
  assert.deepEqual(evidence.REQUIRED_V2_029_VERIFICATION_COMMANDS, [
    'node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/observability-gate.test.mjs',
    'node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/launch/smoke.test.mjs',
    'node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/production-readiness.test.mjs',
    'node --test --test-name-pattern "V2-029" tools/gate-runner/src/security-gate.test.mjs',
    'Push-Location services/core; go test ./internal/uploads ./internal/jobs ./internal/observability ./cmd/core ./cmd/upload-access-provision -run "Test.*Upload|Test.*Observability|Test.*Scrub|Test.*Metric|Test.*Trace|Test.*Provision" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }',
    'Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }',
    "corepack pnpm repo:observability -- --spec V2-029 --report json",
    "corepack pnpm repo:security -- --spec V2-029 --report json",
    "docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet",
    "docker compose -f infra/v2-029-upload-evidence/compose.yaml build",
    "docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/jobs -count=1",
    "corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-provider-contract --actor-role role:sre_oncall --request-id req_v2_029_provider_001",
    "corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-scanner-outage --actor-role role:sre_oncall --request-id req_v2_029_scanner_outage_001",
    "corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-rollback --actor-role role:sre_oncall --request-id req_v2_029_rollback_001",
  ]);
});

test("V2-029 verification entries fail closed before accepting raw scanner evidence", () => {
  const command = evidence.REQUIRED_V2_029_VERIFICATION_COMMANDS[0];
  const result = evidence.validateVerificationEvidence([{
    command,
    exit_code: 0,
    result: "passed",
    status: "pass",
    summary: "verification completed",
    scanner_reply: "stream FOUND",
    started_at: "2026-07-12T00:00:00.000Z",
    ended_at: "2026-07-12T00:01:00.000Z",
    actor: "role:test_harness",
    tool: "node",
    artifacts: [],
  }], evidence.REQUIRED_V2_029_VERIFICATION_COMMANDS);

  assert.equal(result.invalid_entries[0].problems.some((problem) => /unknown.*scanner_reply/i.test(problem)), true);
});

test("V2-029 evidence registry reuses the path-aware upload validator", () => {
  const path = "docs/release/production-readiness/v2-029/evidence/synthetic-upload-verification.fixture.json";
  const safe = {
    schema_version: "v2-029.synthetic-verification.v1",
    spec_id: "V2-029",
    synthetic: true,
    verification_record: {
      sample_filename: "synthetic-stock.csv",
      content_sha256: "a".repeat(64),
      final_state: "failed_validation",
    },
    scenarios: [
      ["bad_checksum", "rejected", "upload.checksum_mismatch"],
      ["oversized_type", "rejected", "upload.size_limit_exceeded"],
      ["unsupported_type", "rejected", "upload.content_type_not_allowed"],
      ["scan_pending", "not_ready", "upload.scan_pending"],
      ["quarantine", "not_ready", "upload.quarantined"],
      ["wrong_scope", "hidden", "object.not_found"],
      ["metadata_stripping", "passed", "none"],
      ["no_storage_leak", "passed", "none"],
    ].map(([scenario, result, problem_code]) => ({ scenario, result, problem_code })),
  };

  assert.deepEqual(evidence.validateV2029VerificationArtifact(safe, path), []);
  assert.notDeepEqual(evidence.validateV2029VerificationArtifact({ ...safe, signed_url: "https://example.invalid/raw" }, path), []);
});
