import {
  chmodSync,
  closeSync,
  existsSync,
  fsyncSync,
  linkSync,
  lstatSync,
  openSync,
  readFileSync,
  readdirSync,
  unlinkSync,
  writeFileSync,
} from "node:fs";
import { dirname, isAbsolute, join, resolve } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

import {
  canonicalExternalRoot,
  requireDistinctNonAncestorRoots,
} from "./upload-rc-external-paths.ts";
import {
  runFixedCommand,
  sanitizedDeploymentToolEnvironment,
  type FixedCommand,
  type FixedCommandResult,
} from "./upload-rc-process.ts";
import { recordReleaseProducerArtifact } from "./upload-release-producer-session.ts";

const compose = [
  "compose",
  "-f", "infra/v2-029-upload-evidence/compose.recovery-restore.yaml",
  "--profile", "recovery-restore",
] as const;
const reportName = "backup-restore-report.json";
const maximumJSONBytes = 16 * 1024;
const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const sessionPattern = /^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/;
const bootstrapProjectPattern = /^v2-029-materialize-[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/;
const sha256Pattern = /^[a-f0-9]{64}$/;
const startedAtPattern = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z$/;
const validSecretPattern = /^[A-Za-z0-9._+/=:-]{16,4096}$/;
const recoveryComposeEnvironment = [
  "ZAPNA_V2_029_RECOVERY_PROJECT",
  "ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE",
  "ZAPNA_V2_029_RECOVERY_STORAGE_CLIENT_NETWORK",
  "ZAPNA_V2_029_RECOVERY_VARIANT_ORIGIN_NETWORK",
  "ZAPNA_V2_029_RECOVERY_CLEAN_ROOM_DIRECTORY",
  "ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY",
  "ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY",
  "ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY",
  "ZAPNA_V2_029_OFFSITE_RESTORE_READER_CREDENTIALS_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_REPOSITORY_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_REPOSITORY_PASSWORD_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_CA_CERT_FILE",
  "ZAPNA_V2_029_UPLOAD_RESTORE_OPERATOR_AUTHORIZATION_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_POSTGRES_SERVICE_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_POSTGRES_SUPERUSER_PASSWORD_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_VARIANT_ORIGIN_CURL_CONFIG_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_AGE_IDENTITY_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_DATABASE_URL_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_AUTH_REFERENCE_HMAC_SECRET_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_STORAGE_DRAIN_URL_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_S3_CREDENTIALS_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_OPENBAO_TOKEN_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_INTERNAL_CA_CERT_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_OPENBAO_TLS_CERT_FILE",
  "ZAPNA_V2_029_UPLOAD_RECOVERY_OPENBAO_TLS_KEY_FILE",
  "ZAPNA_V2_029_RECOVERY_S3_REGION",
  "ZAPNA_V2_029_RECOVERY_S3_BUCKET",
  "ZAPNA_V2_029_RECOVERY_S3_KMS_KEY_ID",
  "ZAPNA_V2_029_RECOVERY_S3_ENDPOINT",
  "ZAPNA_V2_029_RECOVERY_S3_ADDRESSING_STYLE",
] as const;

type RecoverySession = {
  schema_version: "v2-029.recovery-session.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  snapshot_id: string;
  snapshot_tag: string;
  source_root: string;
};

type OpenBaoSourceCeremony = {
  schema_version: "v2-029.openbao-source-ceremony.v1";
  root_token: string;
  unseal_shares: string[];
};

type OpenBaoCeremony = {
  schema_version: "v2-029.openbao-restore-ceremony.v2";
  session_id: string;
  snapshot_binding_sha256: string;
  container_id: string;
  volume_name: string;
  root_token: string;
  unseal_shares: string[];
};

type RestartProof = {
  schema_version: "v2-029.openbao-restart-proof.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  compose_service: "recovery-openbao";
  container_id: string;
  started_at_before: string;
  started_at_after: string;
  sealed: true;
};

type HostState = {
  schema_version: "v2-029.recovery-host-state.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  compose_project: string;
  openbao_volume_name: string;
  postgres_volume_name: string;
  snapshot_id: string;
  snapshot_tag: string;
  source_root: string;
};

type CleanroomProof = {
  schema_version: "v2-029.cleanroom-proof.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  compose_project: string;
  openbao_container_id: string;
  postgres_container_id: string;
  openbao_volume_name: string;
  postgres_volume_name: string;
  volumes_absent_before: true;
  openbao_uninitialized_before: true;
  postgres_upload_schema_absent_before: true;
};

type CleanroomIntent = {
  schema_version: "v2-029.cleanroom-intent.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  compose_project: string;
  openbao_volume_name: string;
  postgres_volume_name: string;
  volumes_absent_before: true;
};

type CleanroomResetIntent = {
  schema_version: "v2-029.cleanroom-reset-intent.v1";
  session_id: string;
  snapshot_binding_sha256: string;
  compose_project: string;
  openbao_container_id: string;
  postgres_container_id: string;
  openbao_volume_name: string;
  postgres_volume_name: string;
};

type Roots = {
  evidence: string;
  pre: string;
  post: string;
};

export function main(argv = process.argv.slice(2)): void {
  const requested = parseArguments(argv);
  const roots = canonicalRoots(requested);
  process.chdir(repoRoot);
  const sessionPath = join(roots.evidence, `.${reportName}.session.json`);
  const hostStatePath = join(roots.evidence, `.${reportName}.host.json`);
  if (!existsSync(hostStatePath) && !existsSync(join(roots.evidence, reportName))) {
    if (readdirSync(roots.pre).length !== 0 ||
        JSON.stringify(readdirSync(roots.post).sort()) !==
          JSON.stringify(["openbao-source-ceremony.json"])) {
      throw new Error("fresh recovery authority roots are invalid");
    }
    requireSourceCeremony(readPrivateJSON(join(roots.post, "openbao-source-ceremony.json")));
  }
  if (existsSync(join(roots.evidence, reportName)) && !existsSync(hostStatePath)) {
    validateAndRecordPublicReport(roots);
    requireEphemeralAuthorityRemoved(roots);
    return;
  }
  let session: RecoverySession;
  let hostState: HostState;
  if (existsSync(hostStatePath)) {
    hostState = requireHostState(readBoundedJSON(hostStatePath));
    session = existsSync(sessionPath)
      ? requireSession(readBoundedJSON(sessionPath))
      : sessionFromHostState(hostState);
    requireHostSessionBinding(hostState, session);
  } else {
    const bootstrapProject = process.env.ZAPNA_V2_029_RECOVERY_PROJECT;
    if (!bootstrapProject || !bootstrapProjectPattern.test(bootstrapProject)) {
      throw new Error("recovery materialization project is invalid");
    }
    const materialized = runMaterialization(commandEnvironment(roots, bootstrapProject));
    requireExit(materialized, 0, "recovery materialization failed");
    session = requireSession(readBoundedJSON(sessionPath));
    requireMaterialization(
      readBoundedJSON(join(roots.evidence, `.${reportName}.${session.session_id}.materialized.json`)),
      session,
    );
    hostState = hostStateFor(session);
    writeExclusiveJSON(hostStatePath, hostState);
  }

  const project = `v2-029-recovery-${session.session_id}`;
  const environment = commandEnvironment(roots, project);
  const openbaoVolume = `${project}_recovery-openbao-data`;
  const postgresVolume = `${project}_recovery-postgres-data`;
  if (hostState.compose_project !== project ||
      hostState.openbao_volume_name !== openbaoVolume ||
      hostState.postgres_volume_name !== postgresVolume) {
    throw new Error("recovery host state identity is invalid");
  }
  if (existsSync(join(roots.evidence, reportName))) {
    validateAndRecordPublicReport(roots);
    requireEphemeralAuthorityRemoved(roots);
    runCompose(["down", "--volumes", "--remove-orphans"], environment);
    unlinkSync(hostStatePath);
    return;
  }

  let cleanroom = prepareCleanroom(roots, session, environment);
  let freshCeremony = prepareCeremonies(roots, session, cleanroom, environment);
  if (freshCeremony === null) {
    resetUnstartedCleanroom(roots, session, cleanroom, environment);
    cleanroom = prepareCleanroom(roots, session, environment);
    freshCeremony = prepareCeremonies(roots, session, cleanroom, environment);
    if (freshCeremony === null) throw new Error("OpenBao initialization could not be reconciled");
  }
  runCompose([
    "exec", "-T", "recovery-openbao",
    "/openbao/config/operator-command.sh", "unseal-reconcile",
  ], environment, `${freshCeremony.root_token}\n${freshCeremony.unseal_shares.join("\n")}\n`);

  const checkpointPath = join(
    roots.evidence,
    `.${reportName}.${session.session_id}.restart-required.json`,
  );
  if (existsSync(checkpointPath)) {
    requireRestartCheckpoint(readBoundedJSON(checkpointPath), session);
  } else {
    requireExit(
      runComposeAllow(["run", "--rm", "--no-deps", "recovery-runner"], environment, "recovery.first_run"),
      75,
      "recovery runner did not stop at the restart checkpoint",
    );
    requireRestartCheckpoint(readBoundedJSON(checkpointPath), session);
  }

  reconcileRestart(roots, session, cleanroom.openbao_container_id, environment);
  requireExit(
    runComposeAllow(["run", "--rm", "--no-deps", "recovery-runner"], environment, "recovery.resume"),
    0,
    "recovery runner resume failed",
  );
  validateAndRecordPublicReport(roots);
  requireEphemeralAuthorityRemoved(roots);
  runCompose(["down", "--volumes", "--remove-orphans"], environment);
  unlinkSync(hostStatePath);
}

function parseArguments(argv: string[]): { evidence: string; pre: string; post: string } {
  if (argv.length !== 7 || argv[0] !== "orchestrate" ||
      argv[1] !== "--evidence-root" || argv[3] !== "--pre-authority-root" ||
      argv[5] !== "--post-authority-root" ||
      !isAbsolute(argv[2]) || !isAbsolute(argv[4]) || !isAbsolute(argv[6])) {
    throw new Error(
      "usage: orchestrate --evidence-root <absolute-path> " +
      "--pre-authority-root <absolute-path> --post-authority-root <absolute-path>",
    );
  }
  return { evidence: argv[2], pre: argv[4], post: argv[6] };
}

function canonicalRoots(requested: { evidence: string; pre: string; post: string }): Roots {
  const roots = {
    evidence: canonicalExternalRoot(requested.evidence, repoRoot, { mustExist: true }),
    pre: canonicalExternalRoot(requested.pre, repoRoot, { mustExist: true }),
    post: canonicalExternalRoot(requested.post, repoRoot, { mustExist: true }),
  };
  requireDistinctNonAncestorRoots(roots.evidence, roots.pre);
  requireDistinctNonAncestorRoots(roots.evidence, roots.post);
  requireDistinctNonAncestorRoots(roots.pre, roots.post);
  return roots;
}

function hostStateFor(session: RecoverySession): HostState {
  const composeProject = `v2-029-recovery-${session.session_id}`;
  return {
    schema_version: "v2-029.recovery-host-state.v1",
    session_id: session.session_id,
    snapshot_binding_sha256: session.snapshot_binding_sha256,
    compose_project: composeProject,
    openbao_volume_name: `${composeProject}_recovery-openbao-data`,
    postgres_volume_name: `${composeProject}_recovery-postgres-data`,
    snapshot_id: session.snapshot_id,
    snapshot_tag: session.snapshot_tag,
    source_root: session.source_root,
  };
}

function requireHostState(value: unknown): HostState {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "compose_project",
    "openbao_volume_name", "postgres_volume_name", "snapshot_id", "snapshot_tag", "source_root",
  ]);
  const record = value as Record<string, unknown>;
  const session = requireSession({
    schema_version: "v2-029.recovery-session.v1",
    session_id: record.session_id,
    snapshot_binding_sha256: record.snapshot_binding_sha256,
    snapshot_id: record.snapshot_id,
    snapshot_tag: record.snapshot_tag,
    source_root: record.source_root,
  });
  const expected = hostStateFor(session);
  if (record.schema_version !== expected.schema_version ||
      JSON.stringify(record) !== JSON.stringify(expected)) {
    throw new Error("recovery host state is invalid");
  }
  return expected;
}

function sessionFromHostState(state: HostState): RecoverySession {
  return {
    schema_version: "v2-029.recovery-session.v1",
    session_id: state.session_id,
    snapshot_binding_sha256: state.snapshot_binding_sha256,
    snapshot_id: state.snapshot_id,
    snapshot_tag: state.snapshot_tag,
    source_root: state.source_root,
  };
}

function requireHostSessionBinding(state: HostState, session: RecoverySession): void {
  if (JSON.stringify(state) !== JSON.stringify(hostStateFor(session))) {
    throw new Error("recovery host state is not bound to the materialized session");
  }
}

function prepareCleanroom(
  roots: Roots,
  session: RecoverySession,
  environment: NodeJS.ProcessEnv,
): CleanroomProof {
  const proofPath = join(roots.pre, "cleanroom-proof.json");
  const intentPath = join(roots.pre, "cleanroom-intent.json");
  const resetIntentPath = join(roots.pre, "cleanroom-reset-intent.json");
  if (existsSync(resetIntentPath)) {
    completeCleanroomReset(
      roots,
      requireCleanroomResetIntent(readBoundedJSON(resetIntentPath), session),
      environment,
    );
  }
  if (existsSync(proofPath)) {
    const proof = requireCleanroomProof(readBoundedJSON(proofPath), session);
    if (existsSync(intentPath)) {
      requireCleanroomIntent(readBoundedJSON(intentPath), session);
      unlinkSync(intentPath);
    }
    requireLiveCleanroomIdentity(proof, environment);
    return proof;
  }
  const project = `v2-029-recovery-${session.session_id}`;
  const openbaoVolume = `${project}_recovery-openbao-data`;
  const postgresVolume = `${project}_recovery-postgres-data`;
  if (existsSync(intentPath)) {
    requireCleanroomIntent(readBoundedJSON(intentPath), session);
  } else {
    if (readdirSync(roots.pre).length !== 0 ||
        JSON.stringify(readdirSync(roots.post).sort()) !==
          JSON.stringify(["openbao-source-ceremony.json"])) {
      throw new Error("fresh recovery authority roots are invalid");
    }
    requireSourceCeremony(readPrivateJSON(join(roots.post, "openbao-source-ceremony.json")));
    requireVolumeAbsent(openbaoVolume, environment);
    requireVolumeAbsent(postgresVolume, environment);
    writeExclusiveJSON(intentPath, cleanroomIntentFor(session));
  }
  runCompose(["up", "-d", "--wait", "--no-deps", "recovery-openbao", "recovery-postgres"], environment);
  const proof: CleanroomProof = {
    schema_version: "v2-029.cleanroom-proof.v1",
    session_id: session.session_id,
    snapshot_binding_sha256: session.snapshot_binding_sha256,
    compose_project: project,
    openbao_container_id: containerID("recovery-openbao", environment),
    postgres_container_id: containerID("recovery-postgres", environment),
    openbao_volume_name: openbaoVolume,
    postgres_volume_name: postgresVolume,
    volumes_absent_before: true,
    openbao_uninitialized_before: true,
    postgres_upload_schema_absent_before: true,
  };
  requireLiveCleanroomIdentity(proof, environment);
  runCompose([
    "exec", "-T", "recovery-openbao",
    "/openbao/config/operator-command.sh", "verify-uninitialized",
  ], environment);
  const postgresState = runCompose([
    "exec", "-T", "recovery-postgres",
    "psql", "--no-psqlrc", "--tuples-only", "--no-align",
    "--set", "ON_ERROR_STOP=1", "--username", "zapna_recovery", "--dbname", "zapna_recovery",
    "--command",
    "SELECT CASE WHEN EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'public' AND c.relname LIKE 'upload\\_%' ESCAPE '\\') THEN 'present' ELSE 'absent' END;",
  ], environment);
  if (postgresState.stdout.trim() !== "absent") {
    throw new Error("recovery PostgreSQL already contains upload schema");
  }
  writeExclusiveJSON(proofPath, proof);
  unlinkSync(intentPath);
  return proof;
}

function requireLiveCleanroomIdentity(
  proof: CleanroomProof,
  environment: NodeJS.ProcessEnv,
): void {
  if (containerID("recovery-openbao", environment) !== proof.openbao_container_id ||
      containerID("recovery-postgres", environment) !== proof.postgres_container_id) {
    throw new Error("recovery clean-room container identity changed");
  }
  requireContainerIdentity(
    proof.openbao_container_id,
    "recovery-openbao",
    "/openbao/file",
    proof.openbao_volume_name,
    proof.compose_project,
    environment,
  );
  requireContainerIdentity(
    proof.postgres_container_id,
    "recovery-postgres",
    "/var/lib/postgresql/data",
    proof.postgres_volume_name,
    proof.compose_project,
    environment,
  );
  requireVolumeIdentity(
    proof.openbao_volume_name,
    "recovery-openbao-data",
    proof.compose_project,
    environment,
  );
  requireVolumeIdentity(
    proof.postgres_volume_name,
    "recovery-postgres-data",
    proof.compose_project,
    environment,
  );
}

function prepareCeremonies(
  roots: Roots,
  session: RecoverySession,
  proof: CleanroomProof,
  environment: NodeJS.ProcessEnv,
): OpenBaoCeremony | null {
  const prePath = join(roots.pre, "openbao-ceremony.json");
  const postPath = join(roots.post, "openbao-ceremony.json");
  const sourcePath = join(roots.post, "openbao-source-ceremony.json");
  const intentPath = join(roots.pre, "openbao-init-intent.json");
  if (existsSync(prePath)) {
    const pre = requireBoundCeremony(readPrivateJSON(prePath), session, proof);
    const post = existsSync(postPath)
      ? requireBoundCeremony(readPrivateJSON(postPath), session, proof)
      : boundCeremony(requireSourceCeremony(readPrivateJSON(sourcePath)), session,
        proof.openbao_container_id, proof.openbao_volume_name);
    if (!existsSync(postPath)) writeExclusiveJSON(postPath, post);
    if (pre.root_token === post.root_token) throw new Error("OpenBao restore roots must be distinct");
    if (existsSync(intentPath)) unlinkSync(intentPath);
    return pre;
  }
  const source = requireSourceCeremony(readPrivateJSON(sourcePath));
  if (existsSync(intentPath)) {
    requireCleanroomProof(readBoundedJSON(intentPath), session);
    const uninitialized = runComposeAllow([
      "exec", "-T", "recovery-openbao",
      "/openbao/config/operator-command.sh", "verify-uninitialized",
    ], environment, "recovery.openbao_init_reconcile");
    if (uninitialized.exitCode !== 0) return null;
  } else {
    writeExclusiveJSON(intentPath, proof);
  }
  const initialized = runCompose([
    "exec", "-T", "recovery-openbao",
    "/openbao/config/operator-command.sh", "initialize",
  ], environment);
  const pre = boundCeremony(
    requireInitialization(initialized.stdout),
    session,
    proof.openbao_container_id,
    proof.openbao_volume_name,
  );
  const post = boundCeremony(
    source,
    session,
    proof.openbao_container_id,
    proof.openbao_volume_name,
  );
  if (pre.root_token === post.root_token) throw new Error("OpenBao restore roots must be distinct");
  writeExclusiveJSON(prePath, pre);
  writeExclusiveJSON(postPath, post);
  unlinkSync(intentPath);
  return pre;
}

function resetUnstartedCleanroom(
  roots: Roots,
  session: RecoverySession,
  proof: CleanroomProof,
  environment: NodeJS.ProcessEnv,
): void {
  const resetIntentPath = join(roots.pre, "cleanroom-reset-intent.json");
  if (existsSync(resetIntentPath)) {
    requireCleanroomResetIntent(readBoundedJSON(resetIntentPath), session);
  } else {
    writeExclusiveJSON(resetIntentPath, {
      schema_version: "v2-029.cleanroom-reset-intent.v1",
      session_id: session.session_id,
      snapshot_binding_sha256: session.snapshot_binding_sha256,
      compose_project: proof.compose_project,
      openbao_container_id: proof.openbao_container_id,
      postgres_container_id: proof.postgres_container_id,
      openbao_volume_name: proof.openbao_volume_name,
      postgres_volume_name: proof.postgres_volume_name,
    } satisfies CleanroomResetIntent);
  }
  completeCleanroomReset(roots, proof, environment);
}

function completeCleanroomReset(
  roots: Roots,
  identity: CleanroomProof | CleanroomResetIntent,
  environment: NodeJS.ProcessEnv,
): void {
  if (environment.ZAPNA_V2_029_RECOVERY_PROJECT !== identity.compose_project) {
    throw new Error("recovery clean-room reset identity is invalid");
  }
  runCompose(["down", "--volumes", "--remove-orphans"], environment);
  for (const path of [
    join(roots.pre, "cleanroom-proof.json"),
    join(roots.pre, "cleanroom-intent.json"),
    join(roots.pre, "openbao-init-intent.json"),
    join(roots.pre, "openbao-ceremony.json"),
    join(roots.post, "openbao-ceremony.json"),
    join(roots.post, "openbao-restart-proof.json"),
    join(roots.post, "openbao-restart-intent.json"),
  ]) {
    if (existsSync(path)) unlinkSync(path);
  }
  const resetIntentPath = join(roots.pre, "cleanroom-reset-intent.json");
  if (existsSync(resetIntentPath)) unlinkSync(resetIntentPath);
}

function reconcileRestart(
  roots: Roots,
  session: RecoverySession,
  openbaoContainer: string,
  environment: NodeJS.ProcessEnv,
): void {
  const proofPath = join(roots.post, "openbao-restart-proof.json");
  const intentPath = join(roots.post, "openbao-restart-intent.json");
  if (existsSync(proofPath)) {
    requireRestartProof(readBoundedJSON(proofPath), session, openbaoContainer);
    if (existsSync(intentPath)) unlinkSync(intentPath);
    return;
  }
  let startedBefore: string;
  if (existsSync(intentPath)) {
    startedBefore = requireRestartIntent(readBoundedJSON(intentPath), session, openbaoContainer);
  } else {
    startedBefore = startedAt(openbaoContainer, environment);
    writeExclusiveJSON(intentPath, {
      schema_version: "v2-029.openbao-restart-intent.v1",
      session_id: session.session_id,
      snapshot_binding_sha256: session.snapshot_binding_sha256,
      container_id: openbaoContainer,
      started_at_before: startedBefore,
    });
  }
  let startedAfter = startedAt(openbaoContainer, environment);
  if (startedAfter === startedBefore) {
    runCompose(["restart", "recovery-openbao"], environment);
    if (containerID("recovery-openbao", environment) !== openbaoContainer) {
      throw new Error("OpenBao restart replaced the recovery container");
    }
    startedAfter = startedAt(openbaoContainer, environment);
  }
  if (startedAfter === startedBefore) throw new Error("OpenBao restart did not change its start time");
  runCompose([
    "exec", "-T", "recovery-openbao",
    "/openbao/config/operator-command.sh", "verify-sealed",
  ], environment);
  const proof: RestartProof = {
    schema_version: "v2-029.openbao-restart-proof.v1",
    session_id: session.session_id,
    snapshot_binding_sha256: session.snapshot_binding_sha256,
    compose_service: "recovery-openbao",
    container_id: openbaoContainer,
    started_at_before: startedBefore,
    started_at_after: startedAfter,
    sealed: true,
  };
  writeExclusiveJSON(proofPath, proof);
  unlinkSync(intentPath);
}

function commandEnvironment(roots: Roots, project: string): NodeJS.ProcessEnv {
  const exact: NodeJS.ProcessEnv = {};
  for (const name of recoveryComposeEnvironment) {
    const value = process.env[name];
    if (value !== undefined) exact[name] = value;
  }
  Object.assign(exact, {
    ZAPNA_V2_029_RECOVERY_PROJECT: project,
    ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY: roots.evidence,
    ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY: roots.pre,
    ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY: roots.post,
  });
  return sanitizedDeploymentToolEnvironment(process.env, exact);
}

function runCompose(
  argv: string[],
  environment: NodeJS.ProcessEnv,
  input?: string,
): FixedCommandResult {
  const result = runComposeAllow(argv, environment, "recovery.orchestrate", input);
  requireExit(result, 0, "recovery Compose command failed");
  return result;
}

function runMaterialization(environment: NodeJS.ProcessEnv): FixedCommandResult {
  try {
    return runComposeAllow(
      ["run", "--rm", "--no-deps", "restore-reader"],
      environment,
      "recovery.materialize",
    );
  } finally {
    requireExit(
      runComposeAllow(
        ["down", "--volumes", "--remove-orphans"],
        environment,
        "recovery.materialize_cleanup",
      ),
      0,
      "recovery materialization project cleanup failed",
    );
  }
}

function runComposeAllow(
  argv: string[],
  environment: NodeJS.ProcessEnv,
  phaseID: string,
  input?: string,
): FixedCommandResult {
  return run({
    phase_id: phaseID,
    executable: "docker",
    argv: [...compose, ...argv],
    environment,
    ...(input === undefined ? {} : { input }),
  });
}

function runDocker(argv: string[], environment: NodeJS.ProcessEnv): FixedCommandResult {
  const result = run({
    phase_id: "recovery.docker_inspect",
    executable: "docker",
    argv,
    environment,
  });
  requireExit(result, 0, "recovery Docker inspection failed");
  return result;
}

function run(command: FixedCommand): FixedCommandResult {
  return runFixedCommand(command);
}

function requireExit(result: FixedCommandResult, expected: number, message: string): void {
  if (result.exitCode !== expected) throw new Error(message);
}

function requireVolumeAbsent(name: string, environment: NodeJS.ProcessEnv): void {
  const result = run({
    phase_id: "recovery.volume_absence",
    executable: "docker",
    argv: ["volume", "inspect", "--format={{.Name}}", name],
    environment,
  });
  if (result.exitCode === 0) throw new Error(`recovery volume already exists: ${name}`);
  if (result.exitCode !== 1 || result.stdout.trim() !== "") {
    throw new Error("recovery volume absence could not be proven");
  }
}

function containerID(service: string, environment: NodeJS.ProcessEnv): string {
  return requireSHA256(runCompose(["ps", "-q", service], environment).stdout.trim(), "container identity");
}

function requireContainerIdentity(
  container: string,
  service: string,
  destination: string,
  volume: string,
  project: string,
  environment: NodeJS.ProcessEnv,
): void {
  if (dockerInspect(
    `--format={{index .Config.Labels "com.docker.compose.project"}}`, container, environment,
  ) !== project ||
      dockerInspect(
        `--format={{index .Config.Labels "com.docker.compose.service"}}`, container, environment,
      ) !== service ||
      dockerInspect(
        `--format={{range .Mounts}}{{if eq .Destination "${destination}"}}{{.Name}}{{end}}{{end}}`,
        container,
        environment,
      ) !== volume) {
    throw new Error("recovery container identity is invalid");
  }
}

function requireVolumeIdentity(
  volume: string,
  logicalName: string,
  project: string,
  environment: NodeJS.ProcessEnv,
): void {
  if (dockerVolumeInspect(
    `--format={{index .Labels "com.docker.compose.project"}}`, volume, environment,
  ) !== project ||
      dockerVolumeInspect(
        `--format={{index .Labels "com.docker.compose.volume"}}`, volume, environment,
      ) !== logicalName) {
    throw new Error("recovery volume identity is invalid");
  }
}

function dockerInspect(format: string, container: string, environment: NodeJS.ProcessEnv): string {
  return runDocker(["inspect", format, container], environment).stdout.trim();
}

function dockerVolumeInspect(format: string, volume: string, environment: NodeJS.ProcessEnv): string {
  return runDocker(["volume", "inspect", format, volume], environment).stdout.trim();
}

function startedAt(container: string, environment: NodeJS.ProcessEnv): string {
  const value = dockerInspect("--format={{.State.StartedAt}}", container, environment);
  if (!startedAtPattern.test(value)) throw new Error("recovery OpenBao start time is invalid");
  return value;
}

function requireSession(value: unknown): RecoverySession {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256",
    "snapshot_id", "snapshot_tag", "source_root",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-session.v1" ||
      typeof record.session_id !== "string" || !sessionPattern.test(record.session_id) ||
      typeof record.snapshot_binding_sha256 !== "string" ||
      !sha256Pattern.test(record.snapshot_binding_sha256) ||
      typeof record.snapshot_id !== "string" || !sha256Pattern.test(record.snapshot_id) ||
      record.snapshot_tag !== `zapna-v2-029-upload-recovery-${record.session_id}` ||
      typeof record.source_root !== "string" || !isAbsolute(record.source_root) ||
      resolve(record.source_root) !== record.source_root) {
    throw new Error("recovery session is invalid");
  }
  return record as unknown as RecoverySession;
}

function requireMaterialization(value: unknown, session: RecoverySession): void {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "tool_versions", "command_exits",
  ]);
  const record = value as Record<string, unknown>;
  requireExactObject(record.tool_versions, ["restic", "age"]);
  const exits = [
    "backup.age_version",
    "backup.restic_version",
    "backup.repository_checked",
    "backup.snapshot_selected",
    "backup.snapshot_restored",
  ].map((command_id) => ({ command_id, exit_code: 0 }));
  if (record.schema_version !== "v2-029.recovery-materialization.v1" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      JSON.stringify(record.tool_versions) !== JSON.stringify({ restic: "0.18.1", age: "1.3.1" }) ||
      JSON.stringify(record.command_exits) !== JSON.stringify(exits)) {
    throw new Error("recovery materialization journal is invalid");
  }
}

function requireSourceCeremony(value: unknown): OpenBaoSourceCeremony {
  requireExactObject(value, ["schema_version", "root_token", "unseal_shares"]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.openbao-source-ceremony.v1" ||
      typeof record.root_token !== "string" || !validSecretPattern.test(record.root_token) ||
      !Array.isArray(record.unseal_shares) ||
      record.unseal_shares.length < 2 || record.unseal_shares.length > 16 ||
      record.unseal_shares.some((share) =>
        typeof share !== "string" || !validSecretPattern.test(share)
      )) {
    throw new Error("OpenBao source ceremony is invalid");
  }
  return {
    schema_version: "v2-029.openbao-source-ceremony.v1",
    root_token: record.root_token,
    unseal_shares: [...record.unseal_shares] as string[],
  };
}

function requireInitialization(output: string): OpenBaoSourceCeremony {
  let value: unknown;
  try {
    value = JSON.parse(output);
  } catch {
    throw new Error("OpenBao initialization output is invalid");
  }
  if (value === null || typeof value !== "object" || Array.isArray(value)) {
    throw new Error("OpenBao initialization output is invalid");
  }
  const record = value as Record<string, unknown>;
  if (record.unseal_shares !== 3 || record.unseal_threshold !== 2 ||
      typeof record.root_token !== "string" || !validSecretPattern.test(record.root_token) ||
      !Array.isArray(record.unseal_keys_b64) || record.unseal_keys_b64.length !== 3 ||
      record.unseal_keys_b64.some((share) =>
        typeof share !== "string" || !validSecretPattern.test(share)
      )) {
    throw new Error("OpenBao initialization output is invalid");
  }
  return {
    schema_version: "v2-029.openbao-source-ceremony.v1",
    root_token: record.root_token,
    unseal_shares: [...record.unseal_keys_b64] as string[],
  };
}

function boundCeremony(
  source: OpenBaoSourceCeremony,
  session: RecoverySession,
  container: string,
  volume: string,
): OpenBaoCeremony {
  return {
    schema_version: "v2-029.openbao-restore-ceremony.v2",
    session_id: session.session_id,
    snapshot_binding_sha256: session.snapshot_binding_sha256,
    container_id: container,
    volume_name: volume,
    root_token: source.root_token,
    unseal_shares: source.unseal_shares,
  };
}

function requireRestartCheckpoint(value: unknown, session: RecoverySession): void {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256",
    "completed_phase", "next_phase", "ok",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.recovery-restart-required.v1" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      record.completed_phase !== "openbao-restore" ||
      record.next_phase !== "openbao-restart-verified" ||
      record.ok !== true) {
    throw new Error("recovery restart checkpoint is invalid");
  }
}

function requireCleanroomProof(value: unknown, session: RecoverySession): CleanroomProof {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "compose_project",
    "openbao_container_id", "postgres_container_id", "openbao_volume_name",
    "postgres_volume_name", "volumes_absent_before", "openbao_uninitialized_before",
    "postgres_upload_schema_absent_before",
  ]);
  const record = value as Record<string, unknown>;
  const project = `v2-029-recovery-${session.session_id}`;
  if (record.schema_version !== "v2-029.cleanroom-proof.v1" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      record.compose_project !== project ||
      typeof record.openbao_container_id !== "string" ||
      !sha256Pattern.test(record.openbao_container_id) ||
      typeof record.postgres_container_id !== "string" ||
      !sha256Pattern.test(record.postgres_container_id) ||
      record.openbao_volume_name !== `${project}_recovery-openbao-data` ||
      record.postgres_volume_name !== `${project}_recovery-postgres-data` ||
      record.volumes_absent_before !== true ||
      record.openbao_uninitialized_before !== true ||
      record.postgres_upload_schema_absent_before !== true) {
    throw new Error("recovery clean-room proof is invalid");
  }
  return record as unknown as CleanroomProof;
}

function cleanroomIntentFor(session: RecoverySession): CleanroomIntent {
  const project = `v2-029-recovery-${session.session_id}`;
  return {
    schema_version: "v2-029.cleanroom-intent.v1",
    session_id: session.session_id,
    snapshot_binding_sha256: session.snapshot_binding_sha256,
    compose_project: project,
    openbao_volume_name: `${project}_recovery-openbao-data`,
    postgres_volume_name: `${project}_recovery-postgres-data`,
    volumes_absent_before: true,
  };
}

function requireCleanroomIntent(value: unknown, session: RecoverySession): CleanroomIntent {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "compose_project",
    "openbao_volume_name", "postgres_volume_name", "volumes_absent_before",
  ]);
  const expected = cleanroomIntentFor(session);
  if (JSON.stringify(value) !== JSON.stringify(expected)) {
    throw new Error("recovery clean-room intent is invalid");
  }
  return expected;
}

function requireCleanroomResetIntent(
  value: unknown,
  session: RecoverySession,
): CleanroomResetIntent {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "compose_project",
    "openbao_container_id", "postgres_container_id", "openbao_volume_name",
    "postgres_volume_name",
  ]);
  const record = value as Record<string, unknown>;
  const project = `v2-029-recovery-${session.session_id}`;
  if (record.schema_version !== "v2-029.cleanroom-reset-intent.v1" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      record.compose_project !== project ||
      typeof record.openbao_container_id !== "string" ||
      !sha256Pattern.test(record.openbao_container_id) ||
      typeof record.postgres_container_id !== "string" ||
      !sha256Pattern.test(record.postgres_container_id) ||
      record.openbao_volume_name !== `${project}_recovery-openbao-data` ||
      record.postgres_volume_name !== `${project}_recovery-postgres-data`) {
    throw new Error("recovery clean-room reset intent is invalid");
  }
  return record as unknown as CleanroomResetIntent;
}

function requireBoundCeremony(
  value: unknown,
  session: RecoverySession,
  proof: CleanroomProof,
): OpenBaoCeremony {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "container_id",
    "volume_name", "root_token", "unseal_shares",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.openbao-restore-ceremony.v2" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      record.container_id !== proof.openbao_container_id ||
      record.volume_name !== proof.openbao_volume_name ||
      typeof record.root_token !== "string" || !validSecretPattern.test(record.root_token) ||
      !Array.isArray(record.unseal_shares) ||
      record.unseal_shares.length < 2 || record.unseal_shares.length > 16 ||
      record.unseal_shares.some((share) =>
        typeof share !== "string" || !validSecretPattern.test(share)
      )) {
    throw new Error("OpenBao bound ceremony is invalid");
  }
  return record as unknown as OpenBaoCeremony;
}

function requireRestartIntent(
  value: unknown,
  session: RecoverySession,
  container: string,
): string {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256",
    "container_id", "started_at_before",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.openbao-restart-intent.v1" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      record.container_id !== container ||
      typeof record.started_at_before !== "string" ||
      !startedAtPattern.test(record.started_at_before)) {
    throw new Error("OpenBao restart intent is invalid");
  }
  return record.started_at_before;
}

function requireRestartProof(
  value: unknown,
  session: RecoverySession,
  container: string,
): void {
  requireExactObject(value, [
    "schema_version", "session_id", "snapshot_binding_sha256", "compose_service",
    "container_id", "started_at_before", "started_at_after", "sealed",
  ]);
  const record = value as Record<string, unknown>;
  if (record.schema_version !== "v2-029.openbao-restart-proof.v1" ||
      record.session_id !== session.session_id ||
      record.snapshot_binding_sha256 !== session.snapshot_binding_sha256 ||
      record.compose_service !== "recovery-openbao" ||
      record.container_id !== container ||
      typeof record.started_at_before !== "string" ||
      !startedAtPattern.test(record.started_at_before) ||
      typeof record.started_at_after !== "string" ||
      !startedAtPattern.test(record.started_at_after) ||
      record.started_at_before === record.started_at_after ||
      record.sealed !== true) {
    throw new Error("OpenBao restart proof is invalid");
  }
}

function requirePublicReport(value: unknown): void {
  if (value === null || typeof value !== "object" || Array.isArray(value) ||
      (value as Record<string, unknown>).schema_version !== "v2-029.backup-restore.v1" ||
      (value as Record<string, unknown>).ok !== true) {
    throw new Error("recovery public report is invalid");
  }
}

function validateAndRecordPublicReport(roots: Roots): void {
  recordValidatedRecoveryReport(join(roots.evidence, reportName));
}

export function recordValidatedRecoveryReport(reportPath: string): void {
  requirePublicReport(readBoundedJSON(reportPath));
  recordReleaseProducerArtifact(reportPath, "backup-restore");
}

function requireEphemeralAuthorityRemoved(roots: Roots): void {
  for (const path of [
    join(roots.pre, "cleanroom-proof.json"),
    join(roots.pre, "cleanroom-intent.json"),
    join(roots.pre, "cleanroom-reset-intent.json"),
    join(roots.pre, "openbao-ceremony.json"),
    join(roots.pre, "openbao-init-intent.json"),
    join(roots.post, "openbao-source-ceremony.json"),
    join(roots.post, "openbao-ceremony.json"),
    join(roots.post, "openbao-restart-proof.json"),
    join(roots.post, "openbao-restart-intent.json"),
    join(roots.post, "openbao-runtime-rotation.json"),
    join(roots.post, "openbao-runtime-token.next"),
  ]) {
    if (existsSync(path)) throw new Error("recovery ephemeral authority cleanup is incomplete");
  }
}

function requireSHA256(value: string, name: string): string {
  if (!sha256Pattern.test(value)) throw new Error(`recovery ${name} is invalid`);
  return value;
}

function readPrivateJSON(path: string): unknown {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isFile() ||
      (process.platform !== "win32" && (stat.mode & 0o777) !== 0o600)) {
    throw new Error("attended source ceremony must be a private 0600 regular file");
  }
  return readBoundedJSON(path);
}

function readBoundedJSON(path: string): unknown {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 2 || stat.size > maximumJSONBytes) {
    throw new Error("recovery journal file is invalid");
  }
  try {
    return JSON.parse(readFileSync(path, "utf8"));
  } catch {
    throw new Error("recovery journal JSON is invalid");
  }
}

function requireExactObject(value: unknown, keys: string[]): void {
  if (value === null || typeof value !== "object" || Array.isArray(value) ||
      JSON.stringify(Object.keys(value).sort()) !== JSON.stringify([...keys].sort())) {
    throw new Error("recovery journal schema is invalid");
  }
}

function writeExclusiveJSON(path: string, value: unknown): void {
  const temporary = join(dirname(path), `.${path.split(/[\\/]/).at(-1)}.${process.pid}.tmp`);
  let fd: number | undefined;
  try {
    fd = openSync(temporary, "wx", 0o600);
    writeFileSync(fd, `${JSON.stringify(value)}\n`, "utf8");
    fsyncSync(fd);
    closeSync(fd);
    fd = undefined;
    if (process.platform !== "win32") chmodSync(temporary, 0o600);
    linkSync(temporary, path);
  } finally {
    if (fd !== undefined) closeSync(fd);
    if (existsSync(temporary)) unlinkSync(temporary);
  }
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    main();
  } catch (error) {
    process.stderr.write(`${error instanceof Error ? error.message : "recovery orchestration failed"}\n`);
    process.exitCode = 1;
  }
}
