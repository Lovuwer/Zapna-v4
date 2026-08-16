import { mkdir, readFile, rename, writeFile } from "node:fs/promises";
import { dirname } from "node:path";
import { randomUUID } from "node:crypto";

const STATUSES = new Set([
  "planned",
  "not_ready",
  "ready",
  "implementing",
  "verifying",
  "review",
  "repo_complete",
  "release_blocked",
  "external_e2e_blocked",
  "merged",
]);

export function createRunState(baseline) {
  assertSha(baseline, "baseline");
  return {
    schema_version: "run-state.v1",
    baseline,
    active_capsules: {},
    active_journeys: {},
    merged: {},
    external_blocks: {},
    updated_at: new Date().toISOString(),
  };
}

export function updateJourneyState(state, journeyID, patch) {
  if (!journeyID || typeof journeyID !== "string") throw new Error("journey ID is required");
  const next = structuredClone(state);
  next.active_journeys ??= {};
  next.active_journeys[journeyID] = {
    ...(next.active_journeys[journeyID] ?? {
      path: null,
      candidate_sha: null,
      status: "active",
      current_stage_id: null,
      first_broken_edge: null,
      resume_command: null,
    }),
    ...patch,
  };
  next.updated_at = new Date().toISOString();
  return next;
}

export function updateCapsuleState(state, capsuleID, patch) {
  if (!capsuleID || typeof capsuleID !== "string") throw new Error("capsule ID is required");
  if (patch.status && !STATUSES.has(patch.status)) {
    throw new Error(`unsupported capsule status: ${patch.status}`);
  }
  const next = structuredClone(state);
  next.active_capsules[capsuleID] = {
    ...(next.active_capsules[capsuleID] ?? {
      head: null,
      status: "planned",
      worker_job: null,
      blocked_by: [],
    }),
    ...patch,
  };
  next.updated_at = new Date().toISOString();
  return next;
}

export async function readRunState(path) {
  return JSON.parse(await readFile(path, "utf8"));
}

export async function writeRunState(path, state) {
  const parent = dirname(path);
  await mkdir(parent, { recursive: true });
  const temporary = `${path}.${randomUUID()}.tmp`;
  await writeFile(temporary, `${JSON.stringify(state, null, 2)}\n`, { mode: 0o600 });
  await rename(temporary, path);
}

function assertSha(value, name) {
  if (!/^[0-9a-f]{40}$/.test(value ?? "")) {
    throw new Error(`${name} must be a full 40-character SHA`);
  }
}
