#!/usr/bin/env node
import { execFile } from "node:child_process";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { promisify } from "node:util";
import {
  applyJourneyTimePolicy,
  buildJourneyReceipt,
  checkChangedJourneyEvidence,
  checkJourneyClaim,
  computeJourneyRuntimeInputDigest,
  continueJourneyVerificationDescendant,
  correctJourneyFailureToEvidence,
  createIntegrationJourney,
  loadJourneyDefinition,
  readJourneyState,
  rebindJourneyCandidate,
  recordJourneyProgress,
  recordJourneyCheck,
  recordJourneyPreflight,
  recordJourneyStage,
  setJourneyAuthorityGap,
  summarizeJourney,
  validateJourneyBinding,
  writeJourneyReceipt,
  writeJourneyState,
} from "./integration-journey.mjs";
import {
  readRunState,
  updateJourneyState,
  writeRunState,
} from "./run-state.mjs";

const execFileAsync = promisify(execFile);

async function main() {
  const args = process.argv.slice(2);
  const action = args[0];
  const root = resolve(flag(args, "--root") ?? process.cwd());
  if (action === "start") return start(root, args);
  if (action === "record") return record(root, args);
  if (action === "status") return status(root, args);
  if (action === "check") return check(root, args);
  throw new Error(
    "usage: repo:journey:start|record|status|check --journey <id> [options]",
  );
}

async function start(root, args) {
  const definitionRef = requiredFlag(args, "--definition");
  const journeyID = requiredFlag(args, "--journey");
  const head = (await git(root, ["rev-parse", "HEAD"])).trim();
  const definition = await loadJourneyDefinition(root, definitionRef);
  const candidateSha = flag(args, "--candidate") ?? head;
  const runtimeInputDigest = await computeJourneyRuntimeInputDigest(root, candidateSha);
  const journey = createIntegrationJourney(definition, {
    journey_id: journeyID,
    base_sha: flag(args, "--base") ?? head,
    candidate_sha: candidateSha,
    working_repo_sha: head,
    runtime_input_digest: runtimeInputDigest,
    fixture_ref: requiredFlag(args, "--fixture"),
    fixture_reset_state: requiredFlag(args, "--reset-state"),
    artifact_digest: flag(args, "--artifact"),
    generated_client_digest: flag(args, "--generated-client"),
    migration_head: flag(args, "--migration-head"),
    configuration_digest: flag(args, "--configuration"),
    tls_endpoint: flag(args, "--tls-endpoint"),
    tls_valid_until: flag(args, "--tls-valid-until"),
    supervisor_health: flag(args, "--supervisor-health"),
  });
  const binding = await validateJourneyBinding(root, journey, head);
  if (!binding.current) {
    throw new Error(
      `JOURNEY_DIRTY_RUNTIME: ${binding.reason ?? "candidate binding is not current"}`,
    );
  }
  const path = await writeJourneyState(root, journey);
  await syncRunState(root, journey, path);
  print({ path: relativePath(root, path), ...summarizeJourney(journey) });
}

async function record(root, args) {
  const reference = requiredFlag(args, "--journey");
  let { journey, path } = await readJourneyState(root, reference);
  const now = new Date().toISOString();
  const currentSha = (await git(root, ["rev-parse", "HEAD"])).trim();
  const binding = await validateJourneyBinding(root, journey, currentSha);
  if ((binding?.dirty_paths_by_classification?.runtime_affecting ?? []).length > 0) {
    throw new Error(
      "JOURNEY_DIRTY_RUNTIME: commit or isolate deployable runtime changes before recording evidence",
    );
  }
  const timed = applyJourneyTimePolicy(journey, { now });
  const verificationContinuation = args.includes("--continue-verification");
  if (timed.verdict !== journey.verdict && !verificationContinuation) {
    await writeJourneyState(root, timed, path);
    await syncRunState(root, timed, path);
    print({ path: relativePath(root, path), ...summarizeJourney(timed) });
    process.exitCode = 2;
    return;
  }
  journey = timed;
  const requestedRebind = flag(args, "--rebind-candidate");
  if (!verificationContinuation && !requestedRebind && !binding.current) {
    throw new Error("JOURNEY_STALE: deployable runtime inputs changed after candidate evidence");
  }
  let updated;
  if (verificationContinuation) {
    updated = continueJourneyVerificationDescendant(journey, {
      working_repo_sha: currentSha,
      binding,
      control_only: args.includes("--control-only"),
      initialize_empty_state_checkpoint: args.includes("--initialize-empty-state-checkpoint"),
      state_evidence: requiredFlag(args, "--state-evidence"),
      state_checkpoint_digest: requiredFlag(args, "--state-checkpoint-digest"),
      resume_command: requiredFlag(args, "--resume-command"),
      evidence: requiredFlag(args, "--evidence").split(",").filter(Boolean),
    }, { now });
  } else if (args.includes("--correct-failure-to-evidence")) {
    const failedWorkerEvidence = await fetchWorkerEvidence(
      root,
      requiredFlag(args, "--failed-job"),
    );
    const stateWorkerEvidence = await fetchWorkerEvidence(
      root,
      requiredFlag(args, "--state-job"),
    );
    updated = correctJourneyFailureToEvidence(journey, {
      failed_worker_evidence: failedWorkerEvidence,
      state_worker_evidence: stateWorkerEvidence,
      reason: requiredFlag(args, "--reason"),
      evidence: requiredFlag(args, "--evidence").split(",").filter(Boolean),
    }, { now });
  } else if (flag(args, "--preflight")) {
    const values = JSON.parse(await readFile(resolve(root, flag(args, "--preflight")), "utf8"));
    updated = recordJourneyPreflight(journey, values, { now });
  } else if (requestedRebind) {
    if (requestedRebind !== currentSha) {
      throw new Error("--rebind-candidate must equal the current repository SHA");
    }
    updated = rebindJourneyCandidate(journey, {
      candidate_sha: requestedRebind,
      runtime_input_digest: await computeJourneyRuntimeInputDigest(root, requestedRebind),
      regression: requiredFlag(args, "--regression"),
      checkpoint_evidence: requiredFlag(args, "--checkpoint-evidence"),
    }, { now });
  } else if (flag(args, "--authority-gap")) {
    updated = setJourneyAuthorityGap(journey, {
      missing_rule: flag(args, "--authority-gap"),
      requested_owner: requiredFlag(args, "--authority-owner"),
    }, { now });
  } else if (args.includes("--check-pass")) {
    updated = recordJourneyCheck(journey, {
      stage_id: requiredFlag(args, "--stage"),
      check_id: requiredFlag(args, "--check"),
      evidence: requiredFlag(args, "--evidence").split(",").filter(Boolean),
      identifiers: parseIdentifiers(flag(args, "--identifiers") ?? ""),
      resume_command: requiredFlag(args, "--resume-command"),
    }, { now });
  } else if (args.includes("--progress")) {
    updated = recordJourneyProgress(journey, {
      stage_id: requiredFlag(args, "--stage"),
      evidence: requiredFlag(args, "--evidence").split(",").filter(Boolean),
    }, { now });
  } else {
    const stageID = requiredFlag(args, "--stage");
    const evidence = requiredFlag(args, "--evidence").split(",").filter(Boolean);
    if (args.includes("--pass")) {
      updated = recordJourneyStage(journey, {
        stage_id: stageID,
        status: "passed",
        evidence,
        identifiers: parseIdentifiers(requiredFlag(args, "--identifiers")),
      }, { now });
    } else if (args.includes("--block")) {
      updated = recordJourneyStage(journey, {
        stage_id: stageID,
        status: "blocked",
        evidence,
        failure_class: requiredFlag(args, "--failure-class"),
        expected: requiredFlag(args, "--expected"),
        observed: requiredFlag(args, "--observed"),
        owner: requiredFlag(args, "--owner"),
        narrow_repair: requiredFlag(args, "--repair"),
        state_checkpoint_digest: flag(args, "--state-checkpoint-digest"),
      }, { now });
    } else {
      throw new Error(
        "record requires --pass, --block, --check-pass, --progress, --preflight, --continue-verification, --correct-failure-to-evidence, --rebind-candidate, or --authority-gap",
      );
    }
  }
  await writeJourneyState(root, updated, path);
  await syncRunState(root, updated, path);
  print({ path: relativePath(root, path), ...summarizeJourney(updated) });
}

async function status(root, args) {
  const reference = requiredFlag(args, "--journey");
  let { journey, path } = await readJourneyState(root, reference);
  const timed = applyJourneyTimePolicy(journey);
  if (timed.verdict !== journey.verdict) {
    journey = timed;
    await writeJourneyState(root, journey, path);
    await syncRunState(root, journey, path);
  }
  const currentSha = (await git(root, ["rev-parse", "HEAD"])).trim();
  const binding = await validateJourneyBinding(root, journey, currentSha);
  print({
    ...summarizeJourney(journey, binding),
    current_repo_sha: currentSha,
    binding,
    preflight: journey.preflight,
    completed_stages: journey.stage_results.map((result) => result.stage_id),
  });
}

async function check(root, args) {
  const requestedBase = flag(args, "--base");
  const requestedHead = flag(args, "--head");
  if (requestedBase || args.includes("--ci")) {
    if (!requestedBase) throw new Error("--base is required for changed journey checks");
    const head = requestedHead ?? (await git(root, ["rev-parse", "HEAD"])).trim();
    const base = await resolveBase(root, requestedBase, head);
    const diff = await git(root, [
      "diff",
      "--name-status",
      "--diff-filter=ACMRD",
      `${base}...${head}`,
    ]);
    const changes = parseNameStatus(diff);
    const result = await checkChangedJourneyEvidence({
      root,
      base,
      head,
      paths: changes.map((change) => change.path),
      added_paths: changes.filter((change) => change.status === "A").map((change) => change.path),
      receipt_directory: flag(args, "--receipt-directory"),
    });
    print(result);
    if (!result.passed) process.exitCode = 1;
    return;
  }

  const { journey: storedJourney, path: journeyPath } = await readJourneyState(
    root,
    requiredFlag(args, "--journey"),
  );
  const journey = applyJourneyTimePolicy(storedJourney);
  if (journey.verdict !== storedJourney.verdict) {
    await writeJourneyState(root, journey, journeyPath);
    await syncRunState(root, journey, journeyPath);
  }
  const currentSha = (await git(root, ["rev-parse", "HEAD"])).trim();
  const binding = await validateJourneyBinding(root, journey, currentSha);
  const claim = flag(args, "--claim") ?? "component_complete";
  const result = checkJourneyClaim(journey, claim);
  if (!binding.current && claim !== "component_complete") {
    result.passed = false;
    result.code = "JOURNEY_STALE";
  }
  if (flag(args, "--write-receipt")) {
    if (!result.passed && ![
      "BLOCKED_EDGE",
      "STALLED",
      "INFRA_BLOCKED",
      "EXTERNAL_BLOCKED",
      "AUTHORITY_GAP",
    ].includes(journey.verdict)) {
      throw new Error(`cannot write receipt for failed claim ${result.code}`);
    }
    const receipt = buildJourneyReceipt(journey);
    const receiptPath = resolve(root, flag(args, "--write-receipt"));
    await writeJourneyReceipt(receiptPath, receipt);
    result.receipt = relativePath(root, receiptPath);
  }
  print({ ...result, binding, journey: summarizeJourney(journey, binding) });
  if (!result.passed) process.exitCode = 1;
}

async function resolveBase(root, requestedBase, head) {
  if (/^0{40}$/.test(requestedBase)) {
    try {
      return (await git(root, ["rev-parse", `${head}^`])).trim();
    } catch {
      return head;
    }
  }
  return requestedBase;
}

async function syncRunState(root, journey, journeyPath) {
  const runStatePath = resolve(root, ".codex-local/RUN_STATE.json");
  let state;
  try {
    state = await readRunState(runStatePath);
  } catch (error) {
    if (error.code === "ENOENT") return;
    throw error;
  }
  const summary = summarizeJourney(journey);
  state = updateJourneyState(state, journey.journey_id, {
    path: relativePath(root, journeyPath),
    candidate_sha: journey.candidate.repo_sha,
    status: summary.status,
    current_stage_id: summary.current_stage_id,
    current_check_id: summary.current_check_id,
    first_broken_edge: summary.first_broken_edge,
    timebox: summary.timebox,
    stop_reason: summary.stop_reason,
    resume_command: summary.resume_command,
  });
  await writeRunState(runStatePath, state);
}

function parseIdentifiers(value) {
  const result = {};
  for (const pair of value.split(",").filter(Boolean)) {
    const separator = pair.indexOf("=");
    if (separator < 1) throw new Error(`invalid identifier pair: ${pair}`);
    const key = pair.slice(0, separator).trim();
    const raw = pair.slice(separator + 1).trim();
    if (!raw) throw new Error(`identifier ${key} has an empty value`);
    result[key] = /^-?\d+$/.test(raw) ? Number.parseInt(raw, 10) : raw;
  }
  return result;
}

function parseNameStatus(output) {
  return output.split(/\r?\n/).filter(Boolean).map((line) => {
    const [status, ...parts] = line.split("\t");
    return { status: status[0], path: parts.at(-1).replaceAll("\\", "/") };
  });
}

async function git(root, args) {
  const result = await execFileAsync("git", ["-C", root, ...args], {
    windowsHide: true,
    maxBuffer: 8 * 1024 * 1024,
  });
  return result.stdout;
}

async function fetchWorkerEvidence(root, jobID) {
  if (!/^job-\d{8}T\d{9}Z-[0-9a-f]{8}$/.test(jobID)) {
    throw new Error("worker evidence requires a valid job id");
  }
  const wrapper = resolve(
    root,
    ".codex/skills/zapna-cloud-worker/scripts/worker.ps1",
  );
  const shell = process.platform === "win32" ? "powershell.exe" : "pwsh";
  const run = async (action) => {
    const result = await execFileAsync(shell, [
      "-NoProfile",
      "-File",
      wrapper,
      action,
      "-JobId",
      jobID,
    ], {
      cwd: root,
      windowsHide: true,
      maxBuffer: 8 * 1024 * 1024,
    });
    return String(result.stdout).replaceAll("\r", "").trimEnd();
  };
  const receipt = JSON.parse(await run("job-status"));
  const logs = await run("job-logs");
  return {
    source: "remote-worker-status-and-logs",
    receipt,
    logs,
  };
}

function requiredFlag(args, name) {
  const value = flag(args, name);
  if (!value) throw new Error(`${name} is required`);
  return value;
}

function flag(args, name) {
  const index = args.indexOf(name);
  return index === -1 ? undefined : args[index + 1];
}

function relativePath(root, path) {
  const normalizedRoot = resolve(root).replaceAll("\\", "/").replace(/\/+$/, "");
  const normalizedPath = resolve(path).replaceAll("\\", "/");
  return normalizedPath.startsWith(`${normalizedRoot}/`)
    ? normalizedPath.slice(normalizedRoot.length + 1)
    : normalizedPath;
}

function print(value) {
  console.log(JSON.stringify(value, null, 2));
}

main().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
