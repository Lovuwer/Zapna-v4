import { randomUUID } from "node:crypto";
import { mkdir, readFile, rename, writeFile, chmod } from "node:fs/promises";
import path from "node:path";
import { GOLDEN_STAGES } from "./stages.mjs";
import { assertSafeRecord, sanitizeIdentifierRecord, sha256 } from "./redaction.mjs";

export const RUN_SCHEMA = "phase1-golden-run.v1";

export function runtimeIdentity({ image_digest, migration_head, configuration_digest }) {
  for (const [name, value] of Object.entries({ image_digest, migration_head, configuration_digest })) {
    if (typeof value !== "string" || value.trim() === "") throw new Error(`runtime.${name} is required`);
  }
  if (!/^sha256:[0-9a-f]{64}$/.test(image_digest)) throw new Error("runtime.image_digest must be sha256:<64 lowercase hex>");
  if (!/^[0-9]{12,}_[a-z0-9_]+\.sql$/.test(migration_head)) throw new Error("runtime.migration_head is invalid");
  if (!/^sha256:[0-9a-f]{64}$/.test(configuration_digest)) {
    throw new Error("runtime.configuration_digest must be sha256:<64 lowercase hex>");
  }
  return {
    image_digest,
    migration_head,
    configuration_digest,
    digest: `sha256:${sha256(`${image_digest}\0${migration_head}\0${configuration_digest}`)}`,
  };
}

export async function ensurePrivateRoot(privateRoot) {
  if (!path.isAbsolute(privateRoot)) throw new Error("private_root must be absolute");
  await mkdir(privateRoot, { recursive: true, mode: 0o700 });
  await mkdir(path.join(privateRoot, "runs"), { recursive: true, mode: 0o700 });
  await mkdir(path.join(privateRoot, "secrets"), { recursive: true, mode: 0o700 });
  await bestEffortChmod(privateRoot, 0o700);
}

export function newRun(config, options = {}) {
  const now = new Date().toISOString();
  const identity = runtimeIdentity(config.runtime);
  const runId = options.runId ?? `phase1-${now.replaceAll(/[-:.TZ]/g, "").slice(0, 17)}-${randomUUID().slice(0, 8)}`;
  return {
    schema_version: RUN_SCHEMA,
    run_id: runId,
    mode: options.mode,
    target: options.target,
    catalog_mode: options.catalogMode,
    device_mode: options.deviceMode,
    device: options.device,
    runtime_identity: identity,
    status: "running",
    started_at: now,
    updated_at: now,
    current_stage: GOLDEN_STAGES[0].id,
    identifiers: {},
    stages: GOLDEN_STAGES.map(({ id, label, androidRequired }) => ({
      id,
      label,
      android_required: androidRequired,
      status: "pending",
      attempts: 0,
    })),
  };
}

export async function loadRun(privateRoot, runId) {
  const file = runFile(privateRoot, runId);
  const parsed = migrateRun(JSON.parse(await readFile(file, "utf8")));
  validateRun(parsed);
  return parsed;
}

export function migrateRun(run) {
  if (run?.schema_version === RUN_SCHEMA) return run;
  if (run?.schema_version !== "phase1-golden-run.v0") {
    throw new Error("unsupported golden run state");
  }
  return {
    ...run,
    schema_version: RUN_SCHEMA,
    stages: GOLDEN_STAGES.map((definition, index) => ({
      ...run.stages?.[index],
      id: definition.id,
      label: definition.label,
      android_required: definition.androidRequired,
    })),
  };
}

export async function saveRun(privateRoot, run) {
  validateRun(run);
  run.updated_at = new Date().toISOString();
  assertSafeRecord(run);
  const file = runFile(privateRoot, run.run_id);
  const temporary = `${file}.${process.pid}.tmp`;
  await writeFile(temporary, `${JSON.stringify(run, null, 2)}\n`, { mode: 0o600 });
  await bestEffortChmod(temporary, 0o600);
  await rename(temporary, file);
  await bestEffortChmod(file, 0o600);
  return file;
}

export function markStageRunning(run, stageId) {
  const stage = stageRecord(run, stageId);
  stage.status = "running";
  stage.attempts += 1;
  stage.started_at = new Date().toISOString();
  delete stage.ended_at;
  delete stage.error;
  run.current_stage = stageId;
  run.status = "running";
}

export function markStagePassed(run, stageId, result = {}) {
  const stage = stageRecord(run, stageId);
  stage.status = "passed";
  stage.ended_at = new Date().toISOString();
  stage.identifiers = sanitizeIdentifierRecord(result.identifiers);
  stage.checks = sanitizeIdentifierRecord(result.checks);
  Object.assign(run.identifiers, stage.identifiers);
  const next = run.stages.find((candidate) => candidate.status !== "passed");
  run.current_stage = next?.id ?? null;
  run.status = next ? "running" : "passed";
}

export function markStageFailed(run, stageId, error) {
  const stage = stageRecord(run, stageId);
  stage.status = "failed";
  stage.ended_at = new Date().toISOString();
  stage.error = error;
  run.current_stage = stageId;
  run.status = "failed";
}

export function markHumanInputRequired(run, stageId) {
  const stage = stageRecord(run, stageId);
  stage.status = "human_input_required";
  stage.ended_at = new Date().toISOString();
  run.current_stage = stageId;
  run.status = "human_input_required";
}

export function validateRun(run) {
  if (run?.schema_version !== RUN_SCHEMA) throw new Error("unsupported golden run state");
  if (!/^[a-z0-9-]{8,80}$/i.test(run.run_id)) throw new Error("invalid golden run id");
  runtimeIdentity(run.runtime_identity);
  if (!Array.isArray(run.stages) || run.stages.length !== GOLDEN_STAGES.length) {
    throw new Error("golden run must contain exactly 16 stages");
  }
  for (const [index, expected] of GOLDEN_STAGES.entries()) {
    if (run.stages[index]?.id !== expected.id) throw new Error("golden stage order is invalid");
  }
  let progressionStopped = false;
  let activeStages = 0;
  for (const stage of run.stages) {
    if (stage.status === "passed") {
      if (progressionStopped) throw new Error("golden stages must pass as an ordered prefix");
      continue;
    }
    progressionStopped = true;
    if (stage.status !== "pending") activeStages += 1;
  }
  if (activeStages > 1) throw new Error("golden run has more than one active stage");
  assertSafeRecord(run);
}

export function progressMarkdown(run) {
  validateRun(run);
  const rows = run.stages.map((stage, index) =>
    `| ${index + 1} | ${stage.label} | ${stage.status} | ${stage.attempts} |`,
  );
  return [
    "# Zapna Phase 1 Golden Run",
    "",
    `Generated: ${run.updated_at}`,
    `Run: \`${run.run_id}\``,
    `Runtime: \`${run.runtime_identity.digest}\``,
    `Mode: \`${run.mode}\` · Catalog: \`${run.catalog_mode}\` · Device: \`${run.device_mode}\``,
    "",
    "| # | Stage | Status | Attempts |",
    "|---:|---|---|---:|",
    ...rows,
    "",
    `Overall: **${run.status}**`,
    "",
    "This file contains no cookies, OTPs, phone numbers, device proofs, provider credentials, or raw uploads.",
    "",
  ].join("\n");
}

export async function writeProgress(repoRoot, run) {
  await writeFile(path.join(repoRoot, "progress.md"), progressMarkdown(run), "utf8");
}

export function reportFor(run) {
  validateRun(run);
  return structuredClone(run);
}

export function runFile(privateRoot, runId) {
  return path.join(privateRoot, "runs", `${runId}.json`);
}

function stageRecord(run, stageId) {
  const stage = run.stages.find((candidate) => candidate.id === stageId);
  if (!stage) throw new Error(`unknown golden stage: ${stageId}`);
  return stage;
}

async function bestEffortChmod(file, mode) {
  try {
    await chmod(file, mode);
  } catch (error) {
    if (process.platform !== "win32") throw error;
  }
}
