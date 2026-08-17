import { appendFile, chmod, readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { AndroidHTTPBridge } from "./android-bridge.mjs";
import { AndroidGoldenDriver } from "./android.mjs";
import { loadConfig } from "./config.mjs";
import { createGoldenDispatcher } from "./http.mjs";
import { createOperations } from "./operations.mjs";
import { HumanInputRequired } from "./prompt.mjs";
import { safeError, sanitizeIdentifierRecord } from "./redaction.mjs";
import { SecretStore } from "./secret-store.mjs";
import {
  ensurePrivateRoot,
  loadRun,
  markHumanInputRequired,
  markStageFailed,
  markStagePassed,
  markStageRunning,
  newRun,
  reportFor,
  saveRun,
  writeProgress,
} from "./state.mjs";
import { GOLDEN_STAGES, stageIndex } from "./stages.mjs";
import { RetainedWorker } from "./worker.mjs";

export async function runGolden(repoRoot, args, dependencies = {}) {
  const config = dependencies.config ?? await loadConfig(args.config, args);
  await ensurePrivateRoot(config.private_root);
  const secrets = new SecretStore(config.private_root);
  await secrets.init();
  let run = await resolveRun(config, args);
  assertRuntimeMatch(run, config);
  const dispatcher = dependencies.dispatcher ?? await createGoldenDispatcher(config.tls);
  const androidBridge = dependencies.androidBridge ?? (
    config.device_mode === "android" && config.android?.bridge
      ? new AndroidHTTPBridge({
          origin: config.api_origin,
          dispatcher,
          secretStore: secrets,
          ...config.android.bridge,
        })
      : undefined
  );
  const context = {
    repoRoot,
    config,
    run,
    secrets,
    dispatcher,
    worker: dependencies.worker ?? new RetainedWorker(repoRoot, {
      remote: config.deployment?.remote,
    }),
    android: dependencies.android ?? new AndroidGoldenDriver({
      device: config.device,
      mode: config.mode,
      secretStore: secrets,
      repoRoot,
      apps: config.android?.apps,
      appApiOrigin: config.android?.app_api_origin,
      diagnostics: androidBridge,
    }),
    androidBridge,
    checkpoint: async () => checkpoint(repoRoot, config.private_root, run),
  };
  const operations = dependencies.operations?.(context) ?? createOperations(context);
  const untilIndex = args.until ? stageIndex(args.until) : GOLDEN_STAGES.length - 1;
  await androidBridge?.start();
  try {
    for (const [index, stage] of GOLDEN_STAGES.entries()) {
      if (index > untilIndex) break;
      if (run.stages[index].status === "passed") continue;
      markStageRunning(run, stage.id);
      await checkpoint(repoRoot, config.private_root, run);
      try {
        const result = await operations[stage.id]();
        markStagePassed(run, stage.id, result);
        await checkpoint(repoRoot, config.private_root, run);
      } catch (error) {
        if (error instanceof HumanInputRequired) {
          markHumanInputRequired(run, stage.id);
          await checkpoint(repoRoot, config.private_root, run);
          return { exitCode: 2, run, report: reportFor(run) };
        }
        await writePrivateDiagnostic(config.private_root, run.run_id, stage.id, error);
        markStageFailed(run, stage.id, safeError(error));
        await checkpoint(repoRoot, config.private_root, run);
        return { exitCode: 1, run, report: reportFor(run) };
      }
    }
    const requestedStagesPassed = run.stages
      .slice(0, untilIndex + 1)
      .every((stage) => stage.status === "passed");
    return { exitCode: requestedStagesPassed ? 0 : 1, run, report: reportFor(run) };
  } finally {
    await androidBridge?.close();
  }
}

export async function statusGolden(repoRoot, args) {
  const config = await loadConfig(args.config, args);
  await ensurePrivateRoot(config.private_root);
  const run = await resolveExistingRun(config, args.runId);
  await writeProgress(repoRoot, run);
  return run;
}

export async function checkGolden(repoRoot, args) {
  const config = await loadConfig(args.config, args);
  const run = await resolveExistingRun(config, args.runId);
  assertRuntimeMatch(run, config);
  const incomplete = run.stages.filter((stage) => stage.status !== "passed");
  if (incomplete.length > 0) {
    const error = new Error(`golden run is incomplete at ${incomplete[0].id}`);
    error.exitCode = 1;
    throw error;
  }
  if (run.device_mode !== "android") {
    const error = new Error("final golden acceptance requires an Android-backed run");
    error.exitCode = 1;
    throw error;
  }
  const missingAndroidEvidence = run.stages.find(
    (stage) => stage.android_required && typeof stage.checks?.android_outcome !== "string",
  );
  if (missingAndroidEvidence) {
    const error = new Error(`golden run is missing Android evidence for ${missingAndroidEvidence.id}`);
    error.exitCode = 1;
    throw error;
  }
  return reportFor(run);
}

export async function bootstrapGolden(repoRoot, args) {
  const config = await loadConfig(args.config, args);
  await ensurePrivateRoot(config.private_root);
  const secrets = new SecretStore(config.private_root);
  await secrets.init();
  const bootstrap = config.bootstrap;
  if (!bootstrap || typeof bootstrap !== "object") throw new Error("config.bootstrap is required");
  const run = newRun(config, {
    runId: bootstrap.run_id,
    mode: config.mode,
    target: config.target,
    catalogMode: config.catalog_mode,
    deviceMode: config.device_mode,
    device: config.device,
  });
  run.identifiers = sanitizeIdentifierRecord(bootstrap.identifiers);
  const completed = validateBootstrapStages(bootstrap.completed_stages);
  validateBootstrapIdentifiers(run.identifiers, completed);
  validateBootstrapSessions(bootstrap.session_files, completed);
  for (const stage of run.stages) {
    if (!completed.has(stage.id)) continue;
    stage.status = "passed";
    stage.attempts = 0;
    stage.started_at = bootstrap.observed_at ?? run.started_at;
    stage.ended_at = bootstrap.observed_at ?? run.started_at;
    stage.checks = { imported_retained_state: true };
  }
  const sessions = bootstrap.session_files ?? {};
  for (const [actor, files] of Object.entries(sessions)) {
    if (!/^(owner|customer|picker|rider)$/.test(actor)) throw new Error("bootstrap session actor is invalid");
    for (const [kind, target] of Object.entries({
      cookie: `${actor}.cookie`,
      device_proof: `${actor}.device-proof`,
      bearer: `${actor}.bearer`,
    })) {
      const source = files?.[kind];
      if (!source) continue;
      await secrets.write(target, await secrets.readPath(source));
    }
  }
  const next = run.stages.find((stage) => stage.status !== "passed");
  run.current_stage = next?.id ?? null;
  run.status = next ? "running" : "passed";
  await checkpoint(repoRoot, config.private_root, run);
  return reportFor(run);
}

function validateBootstrapStages(values) {
  if (!Array.isArray(values)) throw new Error("bootstrap.completed_stages must be an array");
  if (new Set(values).size !== values.length) {
    throw new Error("bootstrap.completed_stages must not contain duplicates");
  }
  const completed = new Set(values);
  for (const [index, stage] of GOLDEN_STAGES.entries()) {
    const expectedPassed = index < values.length;
    if (completed.has(stage.id) !== expectedPassed || (expectedPassed && values[index] !== stage.id)) {
      throw new Error("bootstrap.completed_stages must be an ordered prefix of the golden journey");
    }
    if (expectedPassed && stage.androidRequired) {
      throw new Error(`bootstrap cannot import Android acceptance for ${stage.id}`);
    }
  }
  return completed;
}

function validateBootstrapIdentifiers(identifiers, completed) {
  const requiredByStage = {
    "owner-bootstrap": ["owner_actor_id", "tenant_id", "store_id", "outlet_id"],
    "store-outlet-configuration": [
      "store_settings_version",
      "serviceability_version",
      "commercial_version",
      "fulfilment_template_id",
      "fulfilment_template_version",
    ],
    "staff-provisioning": ["picker_actor_id", "rider_actor_id"],
    "workbook-upload-scan": ["upload_id", "workbook_sha256"],
    "catalog-parse-map": ["parse_run_id", "mapping_run_id", "import_run_id", "preview_hash"],
    "catalog-review-publish": ["decision_set_hash", "identity_binding_set_hash", "apply_ledger_id"],
    "image-catalog-visibility": ["primary_listing_id"],
  };
  for (const stage of GOLDEN_STAGES) {
    if (!completed.has(stage.id)) continue;
    for (const field of requiredByStage[stage.id] ?? []) {
      if (typeof identifiers[field] !== "string" || identifiers[field].trim() === "") {
        throw new Error(`bootstrap identifiers are missing ${field} for ${stage.id}`);
      }
    }
  }
}

function validateBootstrapSessions(sessionFiles, completed) {
  if (!completed.has("owner-bootstrap")) return;
  if (
    typeof sessionFiles?.owner?.cookie !== "string"
    || typeof sessionFiles?.owner?.device_proof !== "string"
  ) {
    throw new Error("bootstrap owner state requires cookie and device-proof source files");
  }
}

async function writePrivateDiagnostic(privateRoot, runID, stageID, error) {
  const file = path.join(privateRoot, "runs", `${runID}.private.log`);
  const message = [
    `[${new Date().toISOString()}] ${stageID}`,
    String(error?.stack ?? error?.message ?? error ?? "unknown error"),
    "",
  ].join("\n");
  await appendFile(file, message, { encoding: "utf8", mode: 0o600 });
  try {
    await chmod(file, 0o600);
  } catch (chmodError) {
    if (process.platform !== "win32") throw chmodError;
  }
}

async function resolveRun(config, args) {
  if (args.fresh) {
    if (args.confirmFresh !== config.deployment?.compose_project || config.deployment?.fresh_isolated !== true) {
      throw new Error("--fresh confirmation must match a config-declared isolated Compose project");
    }
    return newRun(config, runOptions(config));
  }
  if (args.runId) return await loadRun(config.private_root, args.runId);
  if (args.resume !== false) {
    try {
      return await resolveExistingRun(config);
    } catch (error) {
      if (error?.code !== "ENOENT") throw error;
    }
  }
  return newRun(config, runOptions(config));
}

async function resolveExistingRun(config, runId) {
  const selected = runId ?? (await readFile(path.join(config.private_root, "latest-run"), "utf8")).trim();
  return await loadRun(config.private_root, selected);
}

function runOptions(config) {
  return {
    mode: config.mode,
    target: config.target,
    catalogMode: config.catalog_mode,
    deviceMode: config.device_mode,
    device: config.device,
  };
}

function assertRuntimeMatch(run, config) {
  if (
    run.runtime_identity.image_digest !== config.runtime.image_digest
    || run.runtime_identity.migration_head !== config.runtime.migration_head
    || run.runtime_identity.configuration_digest !== config.runtime.configuration_digest
  ) {
    throw new Error("run state belongs to a different runtime identity");
  }
}

async function checkpoint(repoRoot, privateRoot, run) {
  await saveRun(privateRoot, run);
  await writeFile(path.join(privateRoot, "latest-run"), `${run.run_id}\n`, { mode: 0o600 });
  await writeFile(
    path.join(privateRoot, "runs", `${run.run_id}.report.json`),
    `${JSON.stringify(reportFor(run), null, 2)}\n`,
    { mode: 0o600 },
  );
  await writeProgress(repoRoot, run);
}
