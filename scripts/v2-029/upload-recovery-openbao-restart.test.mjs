import assert from "node:assert/strict";
import {
  chmodSync,
  existsSync,
  mkdtempSync,
  mkdirSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { parse } from "yaml";

const repoRoot = resolve(".");
const cli = join(repoRoot, "scripts/v2-029/upload-recovery-openbao-restart.ts");
const composePath = join(repoRoot, "infra/v2-029-upload-evidence/compose.recovery-restore.yaml");
const sessionID = "11111111-1111-4111-8111-111111111111";
const binding = "b".repeat(64);
const containerID = "c".repeat(64);

test("clean-room restore uses a separate OpenBao raft volume and recovery-only authority", () => {
  const model = parse(readFileSync(composePath, "utf8"));
  const materializer = model.services["restore-reader"];
  const runner = model.services["recovery-runner"];
  const openbao = model.services["recovery-openbao"];
  const postgres = model.services["recovery-postgres"];

  assert.equal(model.name, "${ZAPNA_V2_029_RECOVERY_PROJECT:?unique clean-room Compose project required}");
  assert.deepEqual(model.networks["storage-client"], {
    name: "${ZAPNA_V2_029_RECOVERY_STORAGE_CLIENT_NETWORK:?external clean-room storage-client network required}",
    external: true,
  });
  assert.deepEqual(model.networks["variant-origin"], {
    name: "${ZAPNA_V2_029_RECOVERY_VARIANT_ORIGIN_NETWORK:?external clean-room variant-origin network required}",
    external: true,
  });
  assert.equal(model.services["materialize-reader"], undefined);
  assert.ok(materializer);
  assert.ok(runner);
  assert.ok(openbao);
  assert.ok(postgres);
  assert.deepEqual(materializer.command, [
    "materialize", "--clean-room",
    "--snapshot-report", "/evidence/backup-create.json",
    "--report", "/evidence/backup-restore-report.json",
  ]);
  assert.deepEqual(runner.command, [
    "recover", "--clean-room",
    "--snapshot-report", "/evidence/backup-create.json",
    "--report", "/evidence/backup-restore-report.json",
  ]);
  assert.deepEqual(openbao.profiles, ["recovery-restore"]);
  assert.deepEqual(openbao.entrypoint, ["bao", "server", "-config=/openbao/config/recovery-openbao.hcl"]);
  assert.equal(openbao.user, "1000:1000");
  assert.equal(openbao.read_only, true);
  assert.deepEqual(openbao.cap_drop, ["ALL"]);
  assert.deepEqual(openbao.security_opt, ["no-new-privileges:true"]);
  assert.deepEqual(openbao.networks, ["kms"]);
  assert.deepEqual(openbao.volumes, [{
    type: "volume",
    source: "recovery-openbao-data",
    target: "/openbao/file",
  }]);
  assert.deepEqual(model.volumes["recovery-openbao-data"], {});
  assert.equal(
    postgres.image,
    "postgres:16.8-bookworm@sha256:e75c0253ec375a157657c75bbb1705a8bbdd844d5f258973f9e3eb33cfcd9e33",
  );
  assert.deepEqual(postgres.profiles, ["recovery-restore"]);
  assert.deepEqual(postgres.networks, ["data"]);
  assert.deepEqual(postgres.volumes, [{
    type: "volume",
    source: "recovery-postgres-data",
    target: "/var/lib/postgresql/data",
  }]);
  assert.deepEqual(model.volumes["recovery-postgres-data"], {});
  assert.deepEqual(runner.depends_on, {
    "restore-reader": { condition: "service_completed_successfully" },
    "recovery-openbao": { condition: "service_healthy" },
    "recovery-postgres": { condition: "service_healthy" },
  });

  assert.deepEqual(materializer.networks, ["backup-egress"]);
  assert.equal(materializer.environment.AWS_SHARED_CREDENTIALS_FILE, "/run/secrets/offsite_restore_reader_credentials");
  assert.equal(materializer.environment.AWS_PROFILE, "restore-reader");
  assert.doesNotMatch(JSON.stringify(materializer), /upload_restore_operator|upload_recovery_|recovery-openbao/);
  assert.deepEqual(runner.networks, ["data", "kms", "storage-client", "variant-origin"]);
  assert.equal(runner.environment.BAO_ADDR, "https://recovery-openbao:8200");
  assert.equal(runner.environment.BAO_CACERT, "/run/secrets/upload_recovery_internal_ca_cert");
  assert.equal(runner.environment.AWS_SHARED_CREDENTIALS_FILE, "/run/secrets/upload_recovery_s3_credentials");
  assert.equal(runner.environment.AWS_PROFILE, "recovery-runtime");
  assert.equal(runner.environment.ZAPNA_UPLOAD_RECOVERY_DATABASE_URL_FILE, "/run/secrets/upload_recovery_database_url");
  assert.equal(
    runner.environment.ZAPNA_UPLOAD_RECOVERY_AUTH_REFERENCE_HMAC_SECRET_FILE,
    "/run/secrets/upload_recovery_auth_reference_hmac_secret",
  );
  assert.equal(runner.environment.ZAPNA_UPLOAD_RECOVERY_OPENBAO_ADDRESS, "https://recovery-openbao:8200");
  assert.equal(runner.environment.ZAPNA_UPLOAD_RECOVERY_OPENBAO_CA_FILE, "/run/secrets/upload_recovery_internal_ca_cert");
  assert.ok(runner.secrets.includes("upload_recovery_age_identity"));
  assert.ok(runner.secrets.includes("upload_recovery_database_url"));
  assert.ok(runner.secrets.includes("upload_recovery_auth_reference_hmac_secret"));
  assert.ok(runner.secrets.includes("upload_recovery_s3_credentials"));
  assert.ok(openbao.secrets.includes("upload_recovery_openbao_tls_cert"));
  assert.ok(openbao.secrets.includes("upload_recovery_openbao_tls_key"));
  assert.doesNotMatch(JSON.stringify(runner), /offsite_|RESTIC_REPOSITORY|backup-egress/);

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
  assert.doesNotMatch(JSON.stringify(model), /docker\.sock|privileged|production_s3_credentials/i);
});

test("restart binds the exact recovery journal to a real sealed container restart", () => {
  const fixture = createFixture();
  try {
    const result = runCLI(fixture);
    assert.equal(result.status, 0, result.stderr);

    const proof = JSON.parse(readFileSync(join(fixture.postRoot, "openbao-restart-proof.json"), "utf8"));
    assert.deepEqual(proof, {
      schema_version: "v2-029.openbao-restart-proof.v1",
      session_id: sessionID,
      snapshot_binding_sha256: binding,
      compose_service: "recovery-openbao",
      container_id: containerID,
      started_at_before: "2026-07-18T01:02:03.000000000Z",
      started_at_after: "2026-07-18T01:02:04.000000000Z",
      sealed: true,
    });
    if (process.platform !== "win32") {
      assert.equal(statSync(join(fixture.postRoot, "openbao-restart-proof.json")).mode & 0o777, 0o600);
    }
    assert.deepEqual(readFileSync(fixture.log, "utf8").trim().split("\n"), [
      "compose -f infra/v2-029-upload-evidence/compose.recovery-restore.yaml --profile recovery-restore ps -q recovery-openbao",
      `inspect --format={{.State.StartedAt}} ${containerID}`,
      "compose -f infra/v2-029-upload-evidence/compose.recovery-restore.yaml --profile recovery-restore restart recovery-openbao",
      "compose -f infra/v2-029-upload-evidence/compose.recovery-restore.yaml --profile recovery-restore ps -q recovery-openbao",
      `inspect --format={{.State.StartedAt}} ${containerID}`,
      "compose -f infra/v2-029-upload-evidence/compose.recovery-restore.yaml --profile recovery-restore exec -T recovery-openbao /openbao/config/operator-command.sh verify-sealed",
    ]);

    const rerun = runCLI(fixture);
    assert.equal(rerun.status, 0, rerun.stderr);
    assert.equal(readFileSync(fixture.log, "utf8").trim().split("\n").length, 6);
  } finally {
    rmSync(fixture.root, { recursive: true, force: true });
  }
});

test("restart rejects an unbound OpenBao restore phase before Docker access", () => {
  const fixture = createFixture({ phaseBinding: "d".repeat(64) });
  try {
    const result = runCLI(fixture);
    assert.notEqual(result.status, 0);
    assert.equal(existsSync(fixture.log), false);
    assert.equal(existsSync(join(fixture.postRoot, "openbao-restart-proof.json")), false);
  } finally {
    rmSync(fixture.root, { recursive: true, force: true });
  }
});

function createFixture({ phaseBinding = binding } = {}) {
  const root = mkdtempSync(join(tmpdir(), "v2-029-openbao-restart-"));
  const evidenceRoot = join(root, "evidence");
  const postRoot = join(root, "post");
  const bin = join(root, "bin");
  const log = join(root, "docker.log");
  const restarted = join(root, "restarted");
  mkdirSync(evidenceRoot, { mode: 0o700 });
  mkdirSync(postRoot, { mode: 0o700 });
  mkdirSync(bin, { mode: 0o700 });
  const report = "backup-restore-report.json";
  writeJSON(join(evidenceRoot, `.${report}.session.json`), {
    schema_version: "v2-029.recovery-session.v1",
    session_id: sessionID,
    snapshot_binding_sha256: binding,
    snapshot_id: "a".repeat(64),
    snapshot_tag: "zapna-v2-029-upload-recovery-11111111-1111-4111-8111-111111111111",
    source_root: "/recovery/source",
  });
  writeJSON(join(evidenceRoot, `.${report}.${sessionID}.openbao-restore.json`), {
    schema_version: "v2-029.recovery-phase.v1",
    session_id: sessionID,
    snapshot_binding_sha256: phaseBinding,
    phase_id: "openbao-restore",
    ok: true,
  });
  const fakeDocker = join(bin, "docker");
  writeFileSync(fakeDocker, `#!/bin/sh
set -eu
printf '%s\\n' "$*" >> ${shQuote(log)}
case "$*" in
  "compose -f infra/v2-029-upload-evidence/compose.recovery-restore.yaml --profile recovery-restore ps -q recovery-openbao")
    printf '%s\\n' ${shQuote(containerID)}
    ;;
  "inspect --format={{.State.StartedAt}} ${containerID}")
    if [ -f ${shQuote(restarted)} ]; then
      printf '%s\\n' '2026-07-18T01:02:04.000000000Z'
    else
      printf '%s\\n' '2026-07-18T01:02:03.000000000Z'
    fi
    ;;
  "compose -f infra/v2-029-upload-evidence/compose.recovery-restore.yaml --profile recovery-restore restart recovery-openbao")
    : > ${shQuote(restarted)}
    ;;
  "compose -f infra/v2-029-upload-evidence/compose.recovery-restore.yaml --profile recovery-restore exec -T recovery-openbao /openbao/config/operator-command.sh verify-sealed")
    ;;
  *) exit 90 ;;
esac
`, { mode: 0o700 });
  chmodSync(fakeDocker, 0o700);
  return { root, evidenceRoot, postRoot, bin, log };
}

function runCLI(fixture) {
  return spawnSync(process.execPath, [
    "--experimental-strip-types",
    cli,
    "restart",
    "--evidence-root", fixture.evidenceRoot,
    "--post-authority-root", fixture.postRoot,
  ], {
    cwd: repoRoot,
    encoding: "utf8",
    env: { ...process.env, PATH: `${fixture.bin}:${process.env.PATH ?? ""}` },
  });
}

function writeJSON(path, value) {
  writeFileSync(path, `${JSON.stringify(value)}\n`, { mode: 0o600 });
}

function shQuote(value) {
  return `'${value.replaceAll("'", "'\\''")}'`;
}
