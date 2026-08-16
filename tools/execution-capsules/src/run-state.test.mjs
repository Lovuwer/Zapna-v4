import assert from "node:assert/strict";
import { mkdir, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import {
  createRunState,
  readRunState,
  updateCapsuleState,
  updateJourneyState,
  writeRunState,
} from "./run-state.mjs";

test("persists atomic machine-readable capsule state", async () => {
  const root = join(tmpdir(), "zapna-execution-capsules", "run-state");
  const path = join(root, ".codex-local", "RUN_STATE.json");
  await rm(root, { recursive: true, force: true });
  await mkdir(root, { recursive: true });

  let state = createRunState("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa");
  state = updateCapsuleState(state, "V2-900-example", {
    head: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    status: "ready",
    worker_job: null,
    blocked_by: [],
  });
  state = updateJourneyState(state, "operator-import-test", {
    path: ".codex-local/journeys/operator-import-test.json",
    candidate_sha: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    status: "blocked",
    current_stage_id: "mapping-profile",
    first_broken_edge: {
      stage_id: "mapping-profile",
      owner: "core.catalog-import",
    },
    resume_command: "pnpm repo:journey:status --journey operator-import-test",
  });
  await writeRunState(path, state);

  const loaded = await readRunState(path);
  assert.equal(loaded.baseline, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa");
  assert.equal(loaded.active_capsules["V2-900-example"].status, "ready");
  assert.equal(loaded.active_journeys["operator-import-test"].current_stage_id, "mapping-profile");
  assert.equal(JSON.parse(await readFile(path, "utf8")).schema_version, "run-state.v1");
});

test("rejects unknown completion states", () => {
  const state = createRunState("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa");
  assert.throws(
    () => updateCapsuleState(state, "V2-900-example", { status: "almost-done" }),
    /unsupported capsule status/i,
  );
});
