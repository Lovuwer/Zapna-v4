import assert from "node:assert/strict";
import {
  chmodSync,
  existsSync,
  mkdtempSync,
  mkdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { parse } from "yaml";

import {
  createReleaseProducerSession,
  generateReleaseProducerSigningKeyPair,
  recordReleaseProducerArtifact,
  verifyReleaseProducerJournal,
} from "./upload-release-producer-session.ts";

const repoRoot = resolve(".");
const cli = join(repoRoot, "scripts/v2-029/upload-recovery-openbao-restart.ts");
const composePath = join(repoRoot, "infra/v2-029-upload-evidence/compose.recovery-restore.yaml");
const sessionID = "11111111-1111-4111-8111-111111111111";
const binding = "b".repeat(64);
const openbaoContainerID = "c".repeat(64);
const postgresContainerID = "d".repeat(64);
const bootstrapProject = "v2-029-materialize-22222222-2222-4222-8222-222222222222";
const project = `v2-029-recovery-${sessionID}`;
const openbaoVolume = `${project}_recovery-openbao-data`;
const postgresVolume = `${project}_recovery-postgres-data`;
const sourceCeremony = {
  schema_version: "v2-029.openbao-source-ceremony.v1",
  root_token: "source-root-token-123456789",
  unseal_shares: [
    "source-unseal-share-one-123",
    "source-unseal-share-two-123",
    "source-unseal-share-three-123",
  ],
};

test("clean-room restore uses named recovery volumes without a Docker control plane mount", () => {
  const model = parse(readFileSync(composePath, "utf8"));
  const runner = model.services["recovery-runner"];
  const openbao = model.services["recovery-openbao"];
  const postgres = model.services["recovery-postgres"];

  assert.equal(model.name, "${ZAPNA_V2_029_RECOVERY_PROJECT:?unique clean-room Compose project required}");
  assert.deepEqual(openbao.volumes, [{
    type: "volume",
    source: "recovery-openbao-data",
    target: "/openbao/file",
  }]);
  assert.deepEqual(postgres.volumes, [{
    type: "volume",
    source: "recovery-postgres-data",
    target: "/var/lib/postgresql/data",
  }]);
  assert.deepEqual(runner.volumes.filter(({ target }) => target.startsWith("/run/recovery-authority/")), [
    {
      type: "bind",
      source: "${ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY:?absolute pre-restart recovery authority directory required}",
      target: "/run/recovery-authority/pre",
    },
    {
      type: "bind",
      source: "${ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY:?absolute post-restart recovery authority directory required}",
      target: "/run/recovery-authority/post",
    },
  ]);
  assert.doesNotMatch(JSON.stringify(model), /docker\.sock|privileged/i);
});

test("orchestrate proves fresh volumes, initializes Bao, checkpoints, restarts, and resumes", () => {
  const fixture = createFixture();
  try {
    const producerProofSHA256 = bindReleaseProducerSession(fixture);
    const result = runCLI(fixture);
    assert.equal(result.status, 0, result.stderr);

    const producerJournal = verifyReleaseProducerJournal(
      fixture.evidenceRoot,
      producerProofSHA256,
    );
    assert.equal(producerJournal.entries["backup-restore"].kind, "backup-restore");
    assert.equal(
      producerJournal.entries["backup-restore"].artifact_file,
      "backup-restore-report.json",
    );

    assert.deepEqual(readJSON(join(fixture.captureRoot, "cleanroom-proof.json")), {
      schema_version: "v2-029.cleanroom-proof.v1",
      session_id: sessionID,
      snapshot_binding_sha256: binding,
      compose_project: project,
      openbao_container_id: openbaoContainerID,
      postgres_container_id: postgresContainerID,
      openbao_volume_name: openbaoVolume,
      postgres_volume_name: postgresVolume,
      volumes_absent_before: true,
      openbao_uninitialized_before: true,
      postgres_upload_schema_absent_before: true,
    });
    assert.deepEqual(readJSON(join(fixture.captureRoot, "pre-openbao-ceremony.json")), {
      schema_version: "v2-029.openbao-restore-ceremony.v2",
      session_id: sessionID,
      snapshot_binding_sha256: binding,
      container_id: openbaoContainerID,
      volume_name: openbaoVolume,
      root_token: "fresh-root-token-123456789",
      unseal_shares: [
        "fresh-unseal-share-one-123",
        "fresh-unseal-share-two-123",
        "fresh-unseal-share-three-123",
      ],
    });
    assert.deepEqual(readJSON(join(fixture.captureRoot, "post-openbao-ceremony.json")), {
      schema_version: "v2-029.openbao-restore-ceremony.v2",
      session_id: sessionID,
      snapshot_binding_sha256: binding,
      container_id: openbaoContainerID,
      volume_name: openbaoVolume,
      root_token: sourceCeremony.root_token,
      unseal_shares: sourceCeremony.unseal_shares,
    });
    assert.deepEqual(readJSON(join(fixture.captureRoot, "openbao-source-ceremony.json")), sourceCeremony);
    assert.deepEqual(readJSON(join(fixture.captureRoot, "openbao-restart-proof.json")), {
      schema_version: "v2-029.openbao-restart-proof.v1",
      session_id: sessionID,
      snapshot_binding_sha256: binding,
      compose_service: "recovery-openbao",
      container_id: openbaoContainerID,
      started_at_before: "2026-07-18T01:02:03.000000000Z",
      started_at_after: "2026-07-18T01:02:04.000000000Z",
      sealed: true,
    });
    assert.equal(readJSON(join(fixture.evidenceRoot, "backup-restore-report.json")).ok, true);
    for (const path of [
      join(fixture.preRoot, "cleanroom-proof.json"),
      join(fixture.preRoot, "openbao-ceremony.json"),
      join(fixture.postRoot, "openbao-source-ceremony.json"),
      join(fixture.postRoot, "openbao-ceremony.json"),
      join(fixture.postRoot, "openbao-restart-proof.json"),
    ]) {
      assert.equal(existsSync(path), false);
    }

    const log = readFileSync(fixture.log, "utf8").trim().split("\n");
    assert.ok(indexOf(log, "run --rm --no-deps restore-reader") <
      indexOf(log, `volume inspect --format={{.Name}} ${openbaoVolume}`));
    assert.ok(indexOf(log, `volume inspect --format={{.Name}} ${postgresVolume}`) <
      indexOf(log, "up -d --wait --no-deps recovery-openbao recovery-postgres"));
    assert.ok(indexOf(log, "operator-command.sh verify-uninitialized") <
      indexOf(log, "operator-command.sh initialize"));
    assert.ok(indexOf(log, "operator-command.sh initialize") <
      indexOf(log, "operator-command.sh unseal-reconcile"));
    const recoveryRuns = log
      .map((line, index) => line.includes("run --rm --no-deps recovery-runner") ? index : -1)
      .filter((index) => index >= 0);
    assert.equal(recoveryRuns.length, 2);
    assert.ok(recoveryRuns[0] < indexOf(log, "restart recovery-openbao"));
    assert.ok(indexOf(log, "restart recovery-openbao") < recoveryRuns[1]);
  } finally {
    rmSync(fixture.root, { recursive: true, force: true });
  }
});

test("orchestrate rejects a reused recovery volume before starting services", () => {
  const fixture = createFixture({ reusedVolume: openbaoVolume });
  try {
    const result = runCLI(fixture);
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /already exists/);
    assert.doesNotMatch(readFileSync(fixture.log, "utf8"), / up /);
    assert.equal(existsSync(join(fixture.preRoot, "cleanroom-proof.json")), false);
  } finally {
    rmSync(fixture.root, { recursive: true, force: true });
  }
});

test("orchestrate rejects a non-private attended source ceremony before Docker access", () => {
  const fixture = createFixture({ sourceMode: 0o644 });
  try {
    const result = runCLI(fixture);
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /private/);
    assert.equal(existsSync(fixture.log), false);
  } finally {
    rmSync(fixture.root, { recursive: true, force: true });
  }
});

test("orchestrate rejects a public report while ephemeral recovery authority remains", () => {
  const fixture = createFixture({ retainAuthority: true });
  try {
    const result = runCLI(fixture);
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /authority cleanup is incomplete/);
    assert.equal(readJSON(join(fixture.evidenceRoot, "backup-restore-report.json")).ok, true);
  } finally {
    rmSync(fixture.root, { recursive: true, force: true });
  }
});

for (const interruptAt of ["initialize", "restart"]) {
  test(`orchestrate resumes after a host interruption during OpenBao ${interruptAt}`, () => {
    const fixture = createFixture({ interruptAt });
    try {
      const first = runCLI(fixture);
      assert.notEqual(first.status, 0);
      const second = runCLI(fixture);
      assert.equal(second.status, 0, second.stderr);
      assert.equal(readJSON(join(fixture.evidenceRoot, "backup-restore-report.json")).ok, true);
    } finally {
      rmSync(fixture.root, { recursive: true, force: true });
    }
  });
}

test("orchestrate resumes after clean-room volumes are created before proof publication", () => {
  const fixture = createFixture({ interruptAt: "cleanroom-up" });
  try {
    bindReleaseProducerSession(fixture);
    const first = runCLI(fixture);
    assert.notEqual(first.status, 0);
    assert.equal(existsSync(join(fixture.preRoot, "cleanroom-intent.json")), true);
    assert.equal(existsSync(join(fixture.preRoot, "cleanroom-proof.json")), false);

    const second = runCLI(fixture);
    assert.equal(second.status, 0, second.stderr);
    assert.equal(readJSON(join(fixture.evidenceRoot, "backup-restore-report.json")).ok, true);
  } finally {
    rmSync(fixture.root, { recursive: true, force: true });
  }
});

test("orchestrate resumes a reset killed after volume deletion with stale proof", () => {
  const fixture = createFixture({ interruptAt: "reset-down" });
  try {
    bindReleaseProducerSession(fixture);
    const initializeLost = runCLI(fixture);
    assert.notEqual(initializeLost.status, 0);

    const resetLost = runCLI(fixture);
    assert.notEqual(resetLost.status, 0);
    assert.equal(existsSync(join(fixture.preRoot, "cleanroom-reset-intent.json")), true);
    assert.equal(existsSync(join(fixture.preRoot, "cleanroom-proof.json")), true);

    const resumed = runCLI(fixture);
    assert.equal(resumed.status, 0, resumed.stderr);
    assert.equal(readJSON(join(fixture.evidenceRoot, "backup-restore-report.json")).ok, true);
  } finally {
    rmSync(fixture.root, { recursive: true, force: true });
  }
});

function createFixture({
  reusedVolume = "",
  sourceMode = 0o600,
  retainAuthority = false,
  interruptAt = "",
} = {}) {
  const root = mkdtempSync(join(tmpdir(), "v2-029-openbao-orchestrate-"));
  const evidenceRoot = join(root, "evidence");
  const preRoot = join(root, "pre");
  const postRoot = join(root, "post");
  const cleanRoomRoot = join(root, "clean-room");
  const captureRoot = join(root, "captured");
  const bin = join(root, "bin");
  const log = join(root, "docker.log");
  const recoveryRun = join(root, "recovery-run");
  const restarted = join(root, "restarted");
  const initialized = join(root, "initialized");
  const interrupted = join(root, "interrupted");
  const resources = join(root, "resources");
  const resetInterrupted = join(root, "reset-interrupted");
  for (const path of [evidenceRoot, preRoot, postRoot, cleanRoomRoot, captureRoot, bin]) {
    mkdirSync(path, { mode: 0o700 });
  }
  writeJSON(join(postRoot, "openbao-source-ceremony.json"), sourceCeremony, sourceMode);
  chmodSync(join(postRoot, "openbao-source-ceremony.json"), sourceMode);

  const fakeDocker = join(bin, "docker");
  writeFileSync(fakeDocker, `#!/bin/sh
set -eu
printf '%s\\n' "$*" >> ${shQuote(log)}

if [ "$1" = volume ] && [ "$2" = inspect ]; then
  if [ "$3" = '--format={{.Name}}' ]; then
    [ "$4" = ${shQuote(reusedVolume)} ] && { printf '%s\\n' "$4"; exit 0; }
    if [ -f ${shQuote(resources)} ]; then
      case "$4" in
        ${shQuote(openbaoVolume)}|${shQuote(postgresVolume)}) printf '%s\\n' "$4"; exit 0 ;;
      esac
    fi
    exit 1
  fi
  [ -f ${shQuote(resources)} ] || exit 1
  case "$3:$4" in
    '--format={{index .Labels "com.docker.compose.project"}}':${shQuote(openbaoVolume)}|'--format={{index .Labels "com.docker.compose.project"}}':${shQuote(postgresVolume)})
      printf '%s\\n' ${shQuote(project)}
      ;;
    '--format={{index .Labels "com.docker.compose.volume"}}':${shQuote(openbaoVolume)})
      printf '%s\\n' recovery-openbao-data
      ;;
    '--format={{index .Labels "com.docker.compose.volume"}}':${shQuote(postgresVolume)})
      printf '%s\\n' recovery-postgres-data
      ;;
    *) exit 90 ;;
  esac
  exit 0
fi

if [ "$1" = inspect ]; then
  [ -f ${shQuote(resources)} ] || exit 1
  case "$2:$3" in
    '--format={{index .Config.Labels "com.docker.compose.project"}}':*)
      printf '%s\\n' ${shQuote(project)}
      ;;
    '--format={{index .Config.Labels "com.docker.compose.service"}}':${shQuote(openbaoContainerID)})
      printf '%s\\n' recovery-openbao
      ;;
    '--format={{index .Config.Labels "com.docker.compose.service"}}':${shQuote(postgresContainerID)})
      printf '%s\\n' recovery-postgres
      ;;
    '--format={{range .Mounts}}{{if eq .Destination "/openbao/file"}}{{.Name}}{{end}}{{end}}':*)
      printf '%s\\n' ${shQuote(openbaoVolume)}
      ;;
    '--format={{range .Mounts}}{{if eq .Destination "/var/lib/postgresql/data"}}{{.Name}}{{end}}{{end}}':*)
      printf '%s\\n' ${shQuote(postgresVolume)}
      ;;
    '--format={{.State.StartedAt}}':${shQuote(openbaoContainerID)})
      if [ -f ${shQuote(restarted)} ]; then
        printf '%s\\n' '2026-07-18T01:02:04.000000000Z'
      else
        printf '%s\\n' '2026-07-18T01:02:03.000000000Z'
      fi
      ;;
    *) exit 90 ;;
  esac
  exit 0
fi

[ "$1" = compose ] || exit 90
if [ "$6" = up ]; then
  : > ${shQuote(resources)}
  if [ ${shQuote(interruptAt)} = cleanroom-up ] && [ ! -f ${shQuote(interrupted)} ]; then
    : > ${shQuote(interrupted)}
    exit 97
  fi
fi
case "$6:\${9:-}" in
  run:restore-reader)
    ${writeShellJSON("session", {
      schema_version: "v2-029.recovery-session.v1",
      session_id: sessionID,
      snapshot_binding_sha256: binding,
      snapshot_id: "a".repeat(64),
      snapshot_tag: `zapna-v2-029-upload-recovery-${sessionID}`,
      source_root: "/recovery/source",
    }, `"$ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY/.backup-restore-report.json.session.json"`)}
    ${writeShellJSON("materialized", {
      schema_version: "v2-029.recovery-materialization.v1",
      session_id: sessionID,
      snapshot_binding_sha256: binding,
      tool_versions: { restic: "0.18.1", age: "1.3.1" },
      command_exits: [
        { command_id: "backup.age_version", exit_code: 0 },
        { command_id: "backup.restic_version", exit_code: 0 },
        { command_id: "backup.repository_checked", exit_code: 0 },
        { command_id: "backup.snapshot_selected", exit_code: 0 },
        { command_id: "backup.snapshot_restored", exit_code: 0 },
      ],
    }, `"$ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY/.backup-restore-report.json.${sessionID}.materialized.json"`)}
    ;;
  run:recovery-runner)
    if [ ! -f ${shQuote(recoveryRun)} ]; then
      : > ${shQuote(recoveryRun)}
      ${writeShellJSON("restart", {
        schema_version: "v2-029.recovery-restart-required.v1",
        session_id: sessionID,
        snapshot_binding_sha256: binding,
        completed_phase: "openbao-restore",
        next_phase: "openbao-restart-verified",
        ok: true,
      }, `"$ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY/.backup-restore-report.json.${sessionID}.restart-required.json"`)}
      exit 75
    fi
    for private_file in \\
      "$ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY/cleanroom-proof.json" \\
      "$ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY/openbao-ceremony.json" \\
      "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-source-ceremony.json" \\
      "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-ceremony.json" \\
      "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-restart-proof.json"
    do
      [ "$(stat -c %a "$private_file")" = 600 ] || exit 91
    done
    cp "$ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY/cleanroom-proof.json" ${shQuote(join(captureRoot, "cleanroom-proof.json"))}
    cp "$ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY/openbao-ceremony.json" ${shQuote(join(captureRoot, "pre-openbao-ceremony.json"))}
    cp "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-source-ceremony.json" ${shQuote(join(captureRoot, "openbao-source-ceremony.json"))}
    cp "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-ceremony.json" ${shQuote(join(captureRoot, "post-openbao-ceremony.json"))}
    cp "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-restart-proof.json" ${shQuote(join(captureRoot, "openbao-restart-proof.json"))}
    if [ ${retainAuthority ? true : false} != true ]; then
      rm -f "$ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY/cleanroom-proof.json" \\
        "$ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY/openbao-ceremony.json" \\
        "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-source-ceremony.json" \\
        "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-ceremony.json" \\
        "$ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY/openbao-restart-proof.json"
    fi
    ${writeShellJSON("report", {
      schema_version: "v2-029.backup-restore.v1",
      ok: true,
    }, `"$ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY/backup-restore-report.json"`)}
    chmod 600 "$ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY/backup-restore-report.json"
    ;;
esac

if [ "$6" = ps ] && [ "$8" = recovery-openbao ]; then
  printf '%s\\n' ${shQuote(openbaoContainerID)}
fi
if [ "$6" = ps ] && [ "$8" = recovery-postgres ]; then
  printf '%s\\n' ${shQuote(postgresContainerID)}
fi

case "$6:\${8:-}:\${10:-}" in
  exec:recovery-openbao:verify-uninitialized)
    [ ! -f ${shQuote(initialized)} ] || exit 2
    ;;
  exec:recovery-openbao:initialize)
    : > ${shQuote(initialized)}
    if { [ ${shQuote(interruptAt)} = initialize ] || [ ${shQuote(interruptAt)} = reset-down ]; } &&
       [ ! -f ${shQuote(interrupted)} ]; then
      : > ${shQuote(interrupted)}
      exit 97
    fi
    printf '%s\\n' '{"unseal_keys_b64":["fresh-unseal-share-one-123","fresh-unseal-share-two-123","fresh-unseal-share-three-123"],"unseal_shares":3,"unseal_threshold":2,"root_token":"fresh-root-token-123456789"}'
    ;;
  exec:recovery-openbao:unseal-reconcile)
    ;;
  exec:recovery-openbao:verify-sealed)
    ;;
  exec:recovery-postgres:*)
    printf '%s\\n' absent
    ;;
esac

if [ "$6" = restart ] && [ "$7" = recovery-openbao ]; then
  : > ${shQuote(restarted)}
  if [ ${shQuote(interruptAt)} = restart ] && [ ! -f ${shQuote(interrupted)} ]; then
    : > ${shQuote(interrupted)}
    exit 97
  fi
fi
if [ "$6" = down ] && [ "\${7:-}" = --volumes ]; then
  rm -f ${shQuote(initialized)} ${shQuote(restarted)} ${shQuote(resources)}
  if [ ${shQuote(interruptAt)} = reset-down ] &&
     [ "$ZAPNA_V2_029_RECOVERY_PROJECT" = ${shQuote(project)} ] &&
     [ ! -f ${shQuote(resetInterrupted)} ]; then
    : > ${shQuote(resetInterrupted)}
    exit 97
  fi
fi
`, { mode: 0o700 });
  chmodSync(fakeDocker, 0o700);
  return { root, evidenceRoot, preRoot, postRoot, cleanRoomRoot, captureRoot, bin, log };
}

function bindReleaseProducerSession(fixture) {
  const stackRunID = `run-${"a".repeat(32)}`;
  const proofSHA256 = "e".repeat(64);
  writeJSON(join(fixture.evidenceRoot, "backup-target-report.json"), { ok: true });
  writeJSON(join(fixture.evidenceRoot, "backup-create.json"), { ok: true });
  createReleaseProducerSession(
    fixture.evidenceRoot,
    stackRunID,
    proofSHA256,
    {
      signingKeyPair: generateReleaseProducerSigningKeyPair(),
      deploymentEnvironment: {
        ZAPNA_V2_029_TEST_SECRET_FILE: join(fixture.root, "release-secret"),
      },
      projectName: "v2-029-release",
    },
  );
  recordReleaseProducerArtifact(
    join(fixture.evidenceRoot, "backup-target-report.json"),
    "backup-target",
  );
  recordReleaseProducerArtifact(
    join(fixture.evidenceRoot, "backup-create.json"),
    "backup-create",
  );
  return proofSHA256;
}

function runCLI(fixture) {
  return spawnSync(process.execPath, [
    "--experimental-strip-types",
    cli,
    "orchestrate",
    "--evidence-root", fixture.evidenceRoot,
    "--pre-authority-root", fixture.preRoot,
    "--post-authority-root", fixture.postRoot,
  ], {
    cwd: repoRoot,
    encoding: "utf8",
    env: {
      PATH: `${fixture.bin}:${process.env.PATH ?? ""}`,
      HOME: process.env.HOME,
      ZAPNA_V2_029_RECOVERY_PROJECT: bootstrapProject,
      ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY: fixture.evidenceRoot,
      ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY: fixture.preRoot,
      ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY: fixture.postRoot,
      ZAPNA_V2_029_RECOVERY_CLEAN_ROOM_DIRECTORY: fixture.cleanRoomRoot,
    },
  });
}

function readJSON(path) {
  return JSON.parse(readFileSync(path, "utf8"));
}

function writeJSON(path, value, mode = 0o600) {
  writeFileSync(path, `${JSON.stringify(value)}\n`, { mode });
}

function writeShellJSON(delimiter, value, path) {
  return `cat > ${path} <<'${delimiter}'\n${JSON.stringify(value)}\n${delimiter}`;
}

function indexOf(lines, fragment) {
  const index = lines.findIndex((line) => line.includes(fragment));
  assert.notEqual(index, -1, `missing command containing ${fragment}`);
  return index;
}

function shQuote(value) {
  return `'${value.replaceAll("'", "'\\''")}'`;
}
