import assert from "node:assert/strict";
import { execFile } from "node:child_process";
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
  createIntegrationJourney,
  recordJourneyPreflight,
  recordJourneyStage,
} from "../../execution-capsules/src/integration-journey.mjs";

const execFileAsync = promisify(execFile);
const repositoryRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..");
const cli = join(repositoryRoot, "tools", "repo-layout", "src", "context-cli.mjs");

test("CLI blocks vertical implementation without a journey even for v1 output", async () => {
  await assert.rejects(
    execFileAsync(process.execPath, [
      cli,
      "--root",
      repositoryRoot,
      "--intent",
      "prove operator import end-to-end",
      "--mode",
      "implement",
      "--schema-version",
      "v1",
      "--format",
      "json",
    ], {
      windowsHide: true,
      maxBuffer: 8 * 1024 * 1024,
    }),
    (error) => {
      assert.equal(error.code, 2);
      assert.match(error.stderr, /JOURNEY_REQUIRED/);
      return true;
    },
  );
});

test("planning the operator walkthrough emits the checked-in golden definition", async () => {
  const result = await execFileAsync(process.execPath, [
    cli,
    "--root",
    repositoryRoot,
    "--intent",
    "plan the operator workbook end-to-end walkthrough",
    "--mode",
    "plan",
    "--format",
    "json",
  ], {
    windowsHide: true,
    maxBuffer: 8 * 1024 * 1024,
  });
  const context = JSON.parse(result.stdout);
  assert.equal(context.journey_requirement, "required");
  assert.match(context.allowed_next_action, /--definition operator-import-publish/);
});

test("CLI leaves isolated component work available without a journey", async () => {
  const result = await execFileAsync(process.execPath, [
    cli,
    "--root",
    repositoryRoot,
    "--intent",
    "repair upload checksum validation",
    "--mode",
    "implement",
    "--path",
    "services/core/internal/uploads",
    "--format",
    "json",
  ], {
    windowsHide: true,
    maxBuffer: 8 * 1024 * 1024,
  });
  const context = JSON.parse(result.stdout);
  assert.equal(context.journey_requirement, "none");
  assert.equal(context.journey_status, "not_applicable");
});

test("CLI blocks broad review until the candidate-bound journey is green", async () => {
  const root = join(tmpdir(), "zapna-context-cli", "review-gate");
  await rm(root, { recursive: true, force: true });
  await mkdir(root, { recursive: true });
  const definition = JSON.parse(await readFile(join(
    repositoryRoot,
    "tools",
    "execution-capsules",
    "journeys",
    "operator-import-publish.v1.json",
  ), "utf8"));
  const head = (await execFileAsync(
    "git",
    ["-C", repositoryRoot, "rev-parse", "HEAD"],
    { windowsHide: true },
  )).stdout.trim();
  const cleanRoot = join(root, "repository");
  await execFileAsync("git", [
    "-C",
    repositoryRoot,
    "worktree",
    "add",
    "--detach",
    cleanRoot,
    head,
  ], { windowsHide: true });
  const journey = createIntegrationJourney(definition, {
    journey_id: "operator-review-gate",
    base_sha: head,
    candidate_sha: head,
    fixture_ref: "sanitized-stock-fixture-v1",
    fixture_reset_state: "empty-outlet-reset-v1",
  });
  const journeyPath = join(root, "journey.json");
  await writeFile(journeyPath, `${JSON.stringify(journey, null, 2)}\n`);

  try {
    await assert.rejects(
      execFileAsync(process.execPath, [
        cli,
        "--root",
        cleanRoot,
      "--intent",
      "review the operator import end-to-end flow",
      "--mode",
      "review",
      "--journey",
      journeyPath,
      "--format",
      "json",
    ], {
      windowsHide: true,
      maxBuffer: 8 * 1024 * 1024,
    }),
      (error) => {
        assert.equal(error.code, 3);
        assert.match(error.stderr, /JOURNEY_REVIEW_BLOCKED/);
        return true;
      },
    );
  } finally {
    await execFileAsync("git", [
      "-C",
      repositoryRoot,
      "worktree",
      "remove",
      "--force",
      cleanRoot,
    ], { windowsHide: true });
  }
});

test("CLI blocks implementation when the active edge is externally stopped", async () => {
  const root = join(tmpdir(), "zapna-context-cli", "stopped-gate");
  await rm(root, { recursive: true, force: true });
  await mkdir(root, { recursive: true });
  const definition = JSON.parse(await readFile(join(
    repositoryRoot,
    "tools",
    "execution-capsules",
    "journeys",
    "operator-import-publish.v1.json",
  ), "utf8"));
  const head = (await execFileAsync(
    "git",
    ["-C", repositoryRoot, "rev-parse", "HEAD"],
    { windowsHide: true },
  )).stdout.trim();
  const cleanRoot = join(root, "repository");
  await execFileAsync("git", [
    "-C",
    repositoryRoot,
    "worktree",
    "add",
    "--detach",
    cleanRoot,
    head,
  ], { windowsHide: true });
  const now = new Date().toISOString();
  let journey = createIntegrationJourney(definition, {
    journey_id: "operator-stopped-gate",
    base_sha: head,
    candidate_sha: head,
    fixture_ref: "sanitized-stock-fixture-v1",
    fixture_reset_state: "empty-outlet-reset-v1",
  }, { now });
  journey = recordJourneyPreflight(journey, {
    artifact_digest: "core-artifact-v1",
    generated_client_digest: "generated-client-v1",
    migration_head: "migration-head-v1",
    configuration_digest: "configuration-v1",
    tls_endpoint: "https://zapna.invalid",
    tls_valid_until: "2026-08-16T00:00:00.000Z",
    supervisor_health: "wrapper-and-child-processes-healthy",
    evidence: ["artifacts/preflight-v1.json"],
  }, { now });
  journey = recordJourneyStage(journey, {
    stage_id: journey.current_stage_id,
    status: "blocked",
    evidence: ["artifacts/provider-block.json"],
    failure_class: "external",
    expected: "provider accepts the bounded request",
    observed: "provider credential is unavailable",
    owner: "Platform/SRE",
    narrow_repair: "obtain the external credential",
  }, { now });
  const journeyPath = join(root, "journey.json");
  await writeFile(journeyPath, `${JSON.stringify(journey, null, 2)}\n`);

  try {
    await assert.rejects(
      execFileAsync(process.execPath, [
        cli,
        "--root",
        cleanRoot,
      "--intent",
      "continue the operator import end-to-end flow",
      "--mode",
      "implement",
      "--journey",
      journeyPath,
      "--format",
      "json",
    ], {
      windowsHide: true,
      maxBuffer: 8 * 1024 * 1024,
    }),
      (error) => {
        assert.equal(error.code, 4);
        assert.match(error.stderr, /JOURNEY_STOPPED/);
        const context = JSON.parse(error.stdout);
        assert.equal(context.journey_status, "external_blocked");
        assert.equal(context.journey_stop_reason, "external_dependency_unavailable");
        return true;
      },
    );
  } finally {
    await execFileAsync("git", [
      "-C",
      repositoryRoot,
      "worktree",
      "remove",
      "--force",
      cleanRoot,
    ], { windowsHide: true });
  }
});
