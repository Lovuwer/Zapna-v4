import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { chmodSync, mkdtempSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";

import { rollbackDrillRuleIDs, v2029LiveSmokeScenarioAuthority } from "./upload-rc-artifacts.ts";
import { generateReleaseProducerSigningKeyPair } from "./upload-release-producer-session.ts";
import { exportV2029LiveSmokeFixtures } from "./upload-smoke-export.ts";

test("exports all six current-session smoke fixtures only after every mapped artifact passes", {
  skip: process.platform === "win32",
}, () => {
  const fixture = liveArtifacts();
  try {
    const capturedAt = new Date("2026-07-18T00:02:00.000Z");
    const result = exportV2029LiveSmokeFixtures({
      artifactRoot: fixture.artifactRoot,
      fixtureRoot: fixture.fixtureRoot,
      window: "v2-029-rc-001",
      environment: "staging",
      actorRole: "role:sre_oncall",
      repoRoot: resolve("."),
      now: () => capturedAt,
    });
    const expectedFiles = Object.keys(v2029LiveSmokeScenarioAuthority).map((mode) => `${mode}.fixture.json`);
    assert.deepEqual(result.file_names, expectedFiles);
    assert.deepEqual(readdirSync(fixture.fixtureRoot).sort(), expectedFiles.sort());
    for (const mode of Object.keys(v2029LiveSmokeScenarioAuthority)) {
      const exported = JSON.parse(readFileSync(join(fixture.fixtureRoot, `${mode}.fixture.json`), "utf8"));
      assert.equal(exported.execution_id, fixture.stackRunID);
      assert.equal(exported.stack_run_proof_sha256, fixture.stackRunProofSHA256);
      assert.equal(exported.captured_at, capturedAt.toISOString());
      assert.deepEqual(exported.scenarios.map(({ scenario }) => scenario),
        Object.keys(v2029LiveSmokeScenarioAuthority[mode]));
    }
  } finally {
    fixture.cleanup();
  }
});

test("refuses partial or stale source evidence before writing any fixture", {
  skip: process.platform === "win32",
}, () => {
  const fixture = liveArtifacts();
  try {
    const providerPath = join(fixture.artifactRoot, "provider-capabilities.json");
    const provider = JSON.parse(readFileSync(providerPath, "utf8"));
    provider.command_exits = provider.command_exits.filter(({ command_id }) =>
      command_id !== "provider.clamd_freshness_fault_matrix_pass_verified");
    writePrivateJSON(providerPath, provider, false);
    assert.throws(() => exportV2029LiveSmokeFixtures({
      artifactRoot: fixture.artifactRoot,
      fixtureRoot: fixture.fixtureRoot,
      window: "v2-029-rc-001",
      environment: "staging",
      actorRole: "role:sre_oncall",
      repoRoot: resolve("."),
    }), /scenario evidence/);
    assert.deepEqual(readdirSync(fixture.fixtureRoot), []);
  } finally {
    fixture.cleanup();
  }
});

test("refuses missing fresh provider and rollback evidence before writing any fixture", {
  skip: process.platform === "win32",
}, () => {
  for (const [artifact, expectedError, mutate] of [
    ["provider-capabilities.json", /scenario evidence/, (report) => {
      report.command_exits = report.command_exits.filter(({ command_id }) =>
        command_id !== "provider.fresh_produce_end_to_end_pass_verified");
    }],
    ["rollback-drill-report.json", /rollback drill report is invalid/, (report) => {
      report.checks = report.checks.filter(({ rule_id }) =>
        rule_id !== "rollback.fresh_processing_blocked");
    }],
  ]) {
    const fixture = liveArtifacts();
    try {
      const path = join(fixture.artifactRoot, artifact);
      const report = JSON.parse(readFileSync(path, "utf8"));
      mutate(report);
      writePrivateJSON(path, report, false);
      assert.throws(() => exportV2029LiveSmokeFixtures({
        artifactRoot: fixture.artifactRoot,
        fixtureRoot: fixture.fixtureRoot,
        window: "v2-029-rc-001",
        environment: "staging",
        actorRole: "role:sre_oncall",
        repoRoot: resolve("."),
      }), expectedError);
      assert.deepEqual(readdirSync(fixture.fixtureRoot), []);
    } finally {
      fixture.cleanup();
    }
  }
});

test("refuses caller-labelled local runtime evidence as staging", {
  skip: process.platform === "win32",
}, () => {
  const fixture = liveArtifacts();
  try {
    assert.throws(() => exportV2029LiveSmokeFixtures({
      artifactRoot: fixture.artifactRoot,
      fixtureRoot: fixture.fixtureRoot,
      window: "v2-029-rc-001",
      environment: "local",
      actorRole: "role:sre_oncall",
      repoRoot: resolve("."),
    }), /runtime environment/);
    assert.deepEqual(readdirSync(fixture.fixtureRoot), []);
  } finally {
    fixture.cleanup();
  }
});

function liveArtifacts() {
  const parent = mkdtempSync(join(tmpdir(), "v2-029-smoke-export-"));
  const artifactRoot = join(parent, "artifacts");
  const fixtureRoot = join(parent, "fixtures");
  mkdirSync(artifactRoot, { mode: 0o700 });
  mkdirSync(fixtureRoot, { mode: 0o700 });
  chmodSync(artifactRoot, 0o700);
  chmodSync(fixtureRoot, 0o700);
  const signing = generateReleaseProducerSigningKeyPair();
  const stackRunID = `run-${"1".repeat(32)}`;
  const proof = {
    schema_version: "v2-029.stack-run-proof.v2",
    stack_run_id: stackRunID,
    compose_sha256: "2".repeat(64),
    project_name: "v2_029_release",
    container_name: "v2_029_release-seaweed-1",
    producer_signing_public_key_base64: signing.publicKeyBase64,
    seaweed_runtime_proof: {
      container_id: "3".repeat(64),
      built_image_id: `sha256:${"4".repeat(64)}`,
      running_image_id: `sha256:${"5".repeat(64)}`,
      weed_binary_sha256: "6".repeat(64),
    },
    core_runtime_proof: {
      container_id: "7".repeat(64),
      running_image_id: `sha256:${"8".repeat(64)}`,
      rollback_binary_sha256: "9".repeat(64),
      environment: "staging",
    },
  };
  const stackRunProofSHA256 = createHash("sha256").update(JSON.stringify(proof)).digest("hex");
  writePrivateJSON(join(artifactRoot, "rc-stack-report.json"), {
    schema_version: "v2-029.release-stack.v1",
    command: "release-up",
    ok: true,
    failed_phase_ids: [],
    phases: [
      { phase_id: "release.stack_started", ok: true, exit_code: 0 },
      { phase_id: "release.runtime_proof_captured", ok: true, exit_code: 0 },
    ],
    started_at: "2026-07-18T00:00:00.000Z",
    finished_at: "2026-07-18T00:01:00.000Z",
    stack_run_proof: proof,
    stack_run_proof_sha256: stackRunProofSHA256,
  });
  const authorities = Object.values(v2029LiveSmokeScenarioAuthority).flatMap((items) => Object.values(items));
  writePrivateJSON(join(artifactRoot, "provider-capabilities.json"), {
    schema_version: "v2-029.provider-capabilities.v1",
    ok: true,
    failed_rule_ids: [],
    checks: [...new Set(authorities.filter(({ artifact, evidence_kind }) =>
      artifact === "provider-capabilities.json" && evidence_kind === "check").map(({ evidence_id }) => evidence_id))]
      .map((rule_id) => ({ rule_id, ok: true })),
    command_exits: [...new Set(authorities.filter(({ artifact, evidence_kind }) =>
      artifact === "provider-capabilities.json" && evidence_kind === "command").map(({ evidence_id }) => evidence_id))]
      .map((command_id) => ({ command_id, exit_code: 0 })),
    stack_run_proof_sha256: stackRunProofSHA256,
  });
  writePrivateJSON(join(artifactRoot, "rollback-drill-report.json"), {
    schema_version: "v2-029.rollback-drill.v1",
    ok: true,
    failed_rule_ids: [],
    stack_run_proof_sha256: stackRunProofSHA256,
    started_at: "2026-07-18T00:01:00.000Z",
    finished_at: "2026-07-18T00:01:30.000Z",
    checks: rollbackDrillRuleIDs.map((rule_id) => ({ rule_id, ok: true })),
  });
  for (const [name, schema] of [
    ["backup-create.json", "v2-029.backup-create.v1"],
    ["backup-restore-report.json", "v2-029.backup-restore.v1"],
  ]) {
    writePrivateJSON(join(artifactRoot, name), {
      schema_version: schema,
      ok: true,
      tool_versions: { restic: "0.18.1", age: "1.3.1" },
      checks: [...new Set(authorities.filter(({ artifact, evidence_kind }) =>
        artifact === name && evidence_kind === "check").map(({ evidence_id }) => evidence_id))]
        .map((rule_id) => ({ rule_id, ok: true })),
      command_exits: [],
    });
  }
  return {
    artifactRoot,
    fixtureRoot,
    stackRunID,
    stackRunProofSHA256,
    cleanup: () => rmSync(parent, { recursive: true, force: true }),
  };
}

function writePrivateJSON(path, value, exclusive = true) {
  writeFileSync(path, `${JSON.stringify(value)}\n`, { flag: exclusive ? "wx" : "w", mode: 0o600 });
  chmodSync(path, 0o600);
}
