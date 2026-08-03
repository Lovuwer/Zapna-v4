import assert from "node:assert/strict";
import { mkdir, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import {
  createRunState,
  readRunState,
  updateCapsuleState,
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
  await writeRunState(path, state);

  const loaded = await readRunState(path);
  assert.equal(loaded.baseline, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa");
  assert.equal(loaded.active_capsules["V2-900-example"].status, "ready");
  assert.equal(JSON.parse(await readFile(path, "utf8")).schema_version, "run-state.v1");
});

test("rejects unknown completion states", () => {
  const state = createRunState("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa");
  assert.throws(
    () => updateCapsuleState(state, "V2-900-example", { status: "almost-done" }),
    /unsupported capsule status/i,
  );
});
