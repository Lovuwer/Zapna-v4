#!/usr/bin/env node
import { execFile } from "node:child_process";
import { resolve } from "node:path";
import { promisify } from "node:util";
import {
  createRunState,
  readRunState,
  updateCapsuleState,
  updateJourneyState,
  writeRunState,
} from "./run-state.mjs";

const execFileAsync = promisify(execFile);

async function main() {
  const args = process.argv.slice(2);
  const action = args[0];
  const path = resolve(flag(args, "--path") ?? ".codex-local/RUN_STATE.json");
  if (action === "init") {
    const baseline = flag(args, "--baseline") ?? (await git(["rev-parse", "HEAD"])).trim();
    const state = createRunState(baseline);
    await writeRunState(path, state);
    console.log(JSON.stringify(state, null, 2));
    return;
  }
  if (action === "show") {
    console.log(JSON.stringify(await readRunState(path), null, 2));
    return;
  }
  if (action === "set") {
    const capsuleID = flag(args, "--capsule");
    const state = await readRunState(path);
    const patch = {
      ...(flag(args, "--status") ? { status: flag(args, "--status") } : {}),
      ...(flag(args, "--head") ? { head: flag(args, "--head") } : {}),
      ...(flag(args, "--worker-job") ? { worker_job: flag(args, "--worker-job") } : {}),
      ...(flag(args, "--blocked-by")
        ? { blocked_by: flag(args, "--blocked-by").split(",").filter(Boolean) }
        : {}),
    };
    const updated = updateCapsuleState(state, capsuleID, patch);
    await writeRunState(path, updated);
    console.log(JSON.stringify(updated.active_capsules[capsuleID], null, 2));
    return;
  }
  if (action === "set-journey") {
    const journeyID = flag(args, "--journey");
    const state = await readRunState(path);
    const patch = {
      ...(flag(args, "--journey-path") ? { path: flag(args, "--journey-path") } : {}),
      ...(flag(args, "--candidate") ? { candidate_sha: flag(args, "--candidate") } : {}),
      ...(flag(args, "--status") ? { status: flag(args, "--status") } : {}),
      ...(flag(args, "--stage") ? { current_stage_id: flag(args, "--stage") } : {}),
      ...(flag(args, "--resume") ? { resume_command: flag(args, "--resume") } : {}),
    };
    const updated = updateJourneyState(state, journeyID, patch);
    await writeRunState(path, updated);
    console.log(JSON.stringify(updated.active_journeys[journeyID], null, 2));
    return;
  }
  throw new Error("usage: repo:run-state init|show|set|set-journey [options]");
}

async function git(args) {
  const result = await execFileAsync("git", args, { windowsHide: true });
  return result.stdout;
}

function flag(args, name) {
  const index = args.indexOf(name);
  return index === -1 ? undefined : args[index + 1];
}

main().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
