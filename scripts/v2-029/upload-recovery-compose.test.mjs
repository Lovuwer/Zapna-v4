import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { join, resolve } from "node:path";
import test from "node:test";
import { parse } from "yaml";

const root = resolve(".");
const infra = join(root, "infra/v2-029-upload-evidence");
const immutableRecoveryImage = "${ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE:?immutable recovery-tools name@sha256 digest required}";
const jobs = {
  "backup-writer": "compose.recovery-backup.yaml",
  "restore-reader": "compose.recovery-restore.yaml",
  "backup-pruner": "compose.recovery-prune.yaml",
};

async function compose(filename) {
  return parse(await readFile(join(infra, filename), "utf8"));
}

test("pins the recovery tools and verifies both release archives", async () => {
  const source = await readFile(join(infra, "recovery-tools.Dockerfile"), "utf8");

  assert.match(source, /^FROM golang:1\.26\.4-bookworm@sha256:b305420a68d0f229d91eb3b3ed9e519fcf2cf5461da4bef997bf927e8c0bfd2b AS recovery-build$/m);
  assert.match(source, /^FROM postgres:16\.8-bookworm@sha256:e75c0253ec375a157657c75bbb1705a8bbdd844d5f258973f9e3eb33cfcd9e33 AS postgres-client$/m);
  assert.match(source, /^FROM quay\.io\/openbao\/openbao:2\.5\.5@sha256:e59b4c73cfce6875363d25548222819433c6ce0af9c6d3ec9ede220e905723f9 AS openbao-client$/m);
  assert.match(source, /^FROM node:22\.16\.0-bookworm-slim@sha256:048ed02c5fd52e86fda6fbd2f6a76cf0d4492fd6c6fee9e2c463ed5108da0e34$/m);
  assert.match(source, /restic_0\.18\.1_linux_amd64\.bz2/);
  assert.match(source, /sha256:680838f19d67151adba227e1570cdd8af12c19cf1735783ed1ba928bc41f363d/);
  assert.match(source, /age-v1\.3\.1-linux-amd64\.tar\.gz/);
  assert.match(source, /sha256:bdc69c09cbdd6cf8b1f333d372a1f58247b3a33146406333e30c0f26e8f51377/);
  assert.match(source, /restic version \| grep -F 'restic 0\.18\.1 '/);
  assert.match(source, /test "\$\(age --version\)" = 'v1\.3\.1'/);
  assert.match(source, /go build -trimpath -o \/out\/upload-recovery \.\/cmd\/upload-recovery/);
  assert.match(source, /COPY --from=postgres-client .*\/pg_dump \/usr\/local\/bin\/pg_dump/);
  assert.match(source, /COPY --from=postgres-client .*\/pg_restore \/usr\/local\/bin\/pg_restore/);
  assert.match(source, /COPY --from=openbao-client \/bin\/bao \/usr\/local\/bin\/bao/);
  assert.match(source, /COPY --from=recovery-build \/out\/upload-recovery \/usr\/local\/bin\/upload-recovery/);
  assert.match(source, /scripts\/v2-029\/upload-release-producer-session\.ts scripts\/v2-029\/upload-unique-json\.ts/);
  assert.doesNotMatch(source, /:latest\b|\bwget\b/);
  assert.doesNotMatch(source, /docker\.sock|TODO|placeholder/i);

  for (const filename of [
    "compose.recovery-backup.yaml",
    "compose.recovery-restore.yaml",
    "compose.recovery-prune.yaml",
  ]) {
    const model = await compose(filename);
    for (const [name, service] of Object.entries(model.services)) {
      if (name === "recovery-postgres") continue;
      assert.equal(service.image, immutableRecoveryImage, `${filename}:${name}`);
      assert.equal(service.build, undefined, `${filename}:${name}`);
    }
  }
});

test("runs each recovery identity as one isolated fixed-argv job", async () => {
  const expected = {
    "backup-writer": {
      profile: "recovery-backup",
      command: [
        "create",
        "--workdir", "/recovery/staging",
        "--maintenance-epoch", "${ZAPNA_V2_029_MAINTENANCE_EPOCH:?maintenance epoch required}",
        "--source-lease-id", "${ZAPNA_V2_029_SOURCE_LEASE_ID:?source lease ID required}",
        "--source-cleanup-report", "/evidence/source-cleanup.json",
        "--report", "/evidence/backup-create.json",
      ],
      credentials: "offsite_backup_writer_credentials",
    },
    "restore-reader": {
      profile: "recovery-restore",
      command: ["materialize", "--clean-room", "--snapshot-report", "/evidence/backup-create.json", "--report", "/evidence/backup-restore-report.json"],
      credentials: "offsite_restore_reader_credentials",
    },
    "backup-pruner": {
      profile: "recovery-prune",
      command: ["prune", "--authorization-file", "/run/secrets/offsite_backup_pruner_authorization", "--report", "/evidence/backup-prune.json"],
      credentials: "offsite_backup_pruner_credentials",
    },
  };

  for (const [name, filename] of Object.entries(jobs)) {
    const model = await compose(filename);
    if (name === "backup-writer") {
      assert.deepEqual(Object.keys(model.services), [
        "source-export", "backup-writer", "cleanup-resumer", "source-resume",
      ]);
    } else if (name === "restore-reader") {
      assert.deepEqual(Object.keys(model.services), [
        name, "recovery-runner", "recovery-openbao", "recovery-postgres",
      ]);
    } else {
      assert.deepEqual(Object.keys(model.services), [name]);
    }
    const service = model.services[name];
    assert.deepEqual(service.profiles, [expected[name].profile]);
    assert.deepEqual(service.entrypoint, [
      "node", "--experimental-strip-types", "/workspace/scripts/v2-029/upload-backup.ts",
    ]);
    assert.deepEqual(service.command, expected[name].command);
    assert.equal(service.user, "1000:1000");
    assert.equal(service.read_only, true);
    assert.equal(service.restart, "no");
    assert.deepEqual(service.cap_drop, ["ALL"]);
    assert.deepEqual(service.security_opt, ["no-new-privileges:true"]);
    const expectedNetworks = ["backup-egress"];
    assert.deepEqual(service.networks, expectedNetworks);
    assert.equal(service.ports, undefined);
    assert.equal(service.environment.AWS_SHARED_CREDENTIALS_FILE, `/run/secrets/${expected[name].credentials}`);
    assert.equal(service.environment.AWS_EC2_METADATA_DISABLED, "true");
    assert.equal(service.environment.RESTIC_REPOSITORY_FILE, "/run/secrets/offsite_backup_repository");
    assert.equal(service.environment.RESTIC_PASSWORD_FILE, "/run/secrets/offsite_backup_repository_password");
    assert.equal(service.environment.AWS_CA_BUNDLE, "/run/secrets/offsite_backup_ca_cert");
    assert.ok(service.secrets.includes(expected[name].credentials));
    assert.deepEqual(model.networks["backup-egress"], {});
    for (const secret of service.secrets) {
      assert.match(model.secrets[secret].file, /^\$\{ZAPNA_V2_029_[A-Z0-9_]+:\?[^}]+\}$/);
    }
  }
});

test("sequences epoch-first snapshots, backup check, and guarded source resume without shell evidence", async () => {
  const model = await compose("compose.recovery-backup.yaml");
  const sourceExport = model.services["source-export"];
  const backupWriter = model.services["backup-writer"];
  const cleanupResumer = model.services["cleanup-resumer"];
  const sourceResume = model.services["source-resume"];

  assert.deepEqual(sourceExport.entrypoint, ["/usr/local/bin/upload-recovery"]);
  assert.deepEqual(sourceExport.command, [
    "export",
    "--database-url-file", "/run/secrets/postgres_credentials",
    "--output", "/recovery/staging",
    "--authorization-file", "/run/secrets/upload_backup_service_authorization",
    "--pre-epoch-policy-file", "/run/secrets/upload_pre_epoch_policy",
    "--maintenance-epoch", "${ZAPNA_V2_029_MAINTENANCE_EPOCH:?maintenance epoch required}",
    "--source-lease-id", "${ZAPNA_V2_029_SOURCE_LEASE_ID:?source lease ID required}",
  ]);
  assert.deepEqual(backupWriter.depends_on, {
    "source-export": { condition: "service_completed_successfully" },
  });
  assert.deepEqual(backupWriter.command, [
    "create",
    "--workdir", "/recovery/staging",
    "--maintenance-epoch", "${ZAPNA_V2_029_MAINTENANCE_EPOCH:?maintenance epoch required}",
    "--source-lease-id", "${ZAPNA_V2_029_SOURCE_LEASE_ID:?source lease ID required}",
    "--source-cleanup-report", "/evidence/source-cleanup.json",
    "--report", "/evidence/backup-create.json",
  ]);
  assert.deepEqual(cleanupResumer.profiles, ["recovery-cleanup-resume"]);
  assert.deepEqual(cleanupResumer.entrypoint, [
    "node", "--experimental-strip-types", "/workspace/scripts/v2-029/upload-backup.ts",
  ]);
  assert.deepEqual(cleanupResumer.command, [
    "resume-cleanup",
    "--workdir", "/recovery/staging",
    "--snapshot-report", "/evidence/backup-create.json",
    "--maintenance-epoch", "${ZAPNA_V2_029_MAINTENANCE_EPOCH:?maintenance epoch required}",
    "--source-lease-id", "${ZAPNA_V2_029_SOURCE_LEASE_ID:?source lease ID required}",
    "--report", "/evidence/source-cleanup.json",
  ]);
  assert.deepEqual(cleanupResumer.secrets, [
    "offsite_backup_writer_credentials",
    "offsite_backup_repository",
    "offsite_backup_repository_password",
    "offsite_backup_ca_cert",
  ]);
  assert.deepEqual(cleanupResumer.networks, ["backup-egress"]);
  assert.equal(cleanupResumer.user, "1000:1000");
  assert.equal(cleanupResumer.read_only, true);
  assert.deepEqual(cleanupResumer.cap_drop, ["ALL"]);
  assert.deepEqual(cleanupResumer.security_opt, ["no-new-privileges:true"]);
  assert.equal(cleanupResumer.ports, undefined);
  assert.deepEqual(sourceResume.entrypoint, ["/usr/local/bin/upload-recovery"]);
  assert.deepEqual(sourceResume.command, [
    "resume-source",
    "--database-url-file", "/run/secrets/postgres_credentials",
    "--authorization-file", "/run/secrets/upload_backup_service_authorization",
    "--maintenance-epoch", "${ZAPNA_V2_029_MAINTENANCE_EPOCH:?maintenance epoch required}",
    "--source-lease-id", "${ZAPNA_V2_029_SOURCE_LEASE_ID:?source lease ID required}",
    "--manifest", "/recovery/staging/recovery-manifest.json",
    "--backup-create-report", "/evidence/backup-create.json",
    "--cleanup-evidence-file", "/evidence/source-cleanup.json",
  ]);
  assert.equal(sourceResume.depends_on, undefined);

  for (const service of [sourceExport, sourceResume]) {
    assert.equal(service.image, immutableRecoveryImage);
    assert.equal(service.build, undefined);
    assert.equal(service.user, "1000:1000");
    assert.equal(service.read_only, true);
    assert.deepEqual(service.cap_drop, ["ALL"]);
    assert.deepEqual(service.security_opt, ["no-new-privileges:true"]);
    assert.equal(service.ports, undefined);
  }
  assert.deepEqual(sourceExport.profiles, ["recovery-backup"]);
  assert.deepEqual(sourceResume.profiles, ["recovery-resume"]);
  assert.deepEqual(sourceExport.networks, ["data", "kms", "storage-client"]);
  assert.deepEqual(model.networks.kms, {});
  assert.ok(sourceExport.secrets.includes("upload_openbao_snapshot_token"));
  assert.ok(sourceExport.secrets.includes("upload_pre_epoch_policy"));
  assert.ok(!sourceResume.secrets.includes("upload_openbao_snapshot_token"));
  assert.ok(!sourceResume.secrets.includes("upload_pre_epoch_policy"));
  assert.ok(!sourceResume.secrets.includes("offsite_backup_writer_credentials"));
  assert.doesNotMatch(JSON.stringify(model), /\bsh\b|bash|echo.*source-cleanup|command:.*true/i);
});

test("never co-mounts writer, reader, and destructive prune authority", async () => {
  const models = Object.fromEntries(await Promise.all(Object.entries(jobs).map(async ([name, filename]) => [
    name, await compose(filename),
  ])));
  const mounted = Object.fromEntries(Object.entries(models).map(([name, model]) => [
    name, new Set(model.services[name].secrets),
  ]));
  const recoveryRunner = new Set(models["restore-reader"].services["recovery-runner"].secrets);

  assert.ok(mounted["backup-writer"].has("upload_backup_age_recipients"));
  assert.ok(!mounted["backup-writer"].has("offsite_restore_reader_credentials"));
  assert.ok(!mounted["backup-writer"].has("offsite_backup_pruner_credentials"));
  assert.ok(!mounted["restore-reader"].has("offsite_backup_writer_credentials"));
  assert.ok(!mounted["restore-reader"].has("offsite_backup_pruner_credentials"));
  assert.deepEqual([...mounted["restore-reader"]].sort(), [
    "offsite_backup_ca_cert",
    "offsite_backup_repository",
    "offsite_backup_repository_password",
    "offsite_restore_reader_credentials",
  ]);
  assert.ok(recoveryRunner.has("upload_restore_operator_authorization"));
  assert.ok(recoveryRunner.has("upload_recovery_postgres_service"));
  assert.ok(recoveryRunner.has("upload_recovery_variant_origin_curl_config"));
  assert.ok(recoveryRunner.has("upload_recovery_internal_ca_cert"));
  assert.ok(recoveryRunner.has("upload_recovery_age_identity"));
  assert.ok(recoveryRunner.has("upload_recovery_database_url"));
  assert.ok(recoveryRunner.has("upload_recovery_auth_reference_hmac_secret"));
  assert.ok(recoveryRunner.has("upload_recovery_s3_credentials"));
  assert.ok([...recoveryRunner].every((secret) => !secret.startsWith("offsite_")));
  assert.ok(!mounted["backup-pruner"].has("offsite_backup_writer_credentials"));
  assert.ok(!mounted["backup-pruner"].has("offsite_restore_reader_credentials"));
  assert.ok(mounted["backup-pruner"].has("offsite_backup_pruner_authorization"));

  for (const model of Object.values(models)) {
    assert.doesNotMatch(JSON.stringify(model), /unseal|openbao_(?:root|unseal)|production_s3_credentials/i);
  }

  const base = await readFile(join(infra, "compose.yaml"), "utf8");
  assert.doesNotMatch(base, /offsite_backup_pruner|offsite_restore_reader|offsite_backup_writer/);
});

test("restore job mounts only attended clean-room authority and never a Docker control plane", async () => {
  const model = await compose("compose.recovery-restore.yaml");
  const materializer = model.services["restore-reader"];
  const service = model.services["recovery-runner"];
  const authority = service.volumes.filter(({ target }) => target.startsWith("/run/recovery-authority/"));

  assert.deepEqual(authority, [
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
  assert.equal(service.environment.PGSERVICE, "recovery-target");
  assert.equal(service.environment.PGSERVICEFILE, "/run/secrets/upload_recovery_postgres_service");
  assert.equal(service.environment.BAO_ADDR, "https://recovery-openbao:8200");
  assert.equal(service.environment.BAO_CACERT, "/run/secrets/upload_recovery_internal_ca_cert");
  assert.deepEqual(materializer.networks, ["backup-egress"]);
  assert.deepEqual(service.networks, ["data", "kms", "storage-client", "variant-origin"]);
  assert.doesNotMatch(JSON.stringify(materializer), /upload_restore_operator|upload_recovery_|recovery-openbao/);
  assert.doesNotMatch(JSON.stringify(service), /offsite_|RESTIC_REPOSITORY|backup-egress/);
  assert.doesNotMatch(JSON.stringify(model), /docker\.sock|privileged|offsite_backup_writer_credentials|offsite_backup_pruner_credentials/i);
});

test("Plan 08 invokes the external recovery and live-smoke contracts in fail-closed order", async () => {
  const plan = await readFile(join(root, "docs/plans/V2-029/V2-029-08-observability-privacy-rollback-evidence.md"), "utf8");

  assert.match(plan, /ZAPNA_V2_029_OFFSITE_TARGET_EVIDENCE_FILE/);
  assert.doesNotMatch(plan, /docs\/release\/production-readiness\/v2-029\/offsite-target-evidence\.json/);
  assert.match(plan, /ZAPNA_V2_029_LIVE_SMOKE_FIXTURE_ROOT/);
  assert.doesNotMatch(plan, /\$expectedFixture\s*=\s*"docs\/release\/production-readiness\/v2-029\/evidence/);
  const backup = plan.indexOf("upload-rc-stack.ts release-backup");
  const restore = plan.indexOf("upload-recovery-openbao-restart.ts orchestrate");
  const exportFixtures = plan.indexOf("upload-smoke-export.ts");
  const smokeLoop = plan.indexOf("foreach ($mode");
  assert.ok(backup >= 0, "owned recovery backup adapter is required");
  assert.ok(backup < restore, "the source backup and resume must precede the clean-room restore drill");
  assert.ok(restore < exportFixtures, "the completed current-session restore must precede fixture export");
  assert.ok(exportFixtures < smokeLoop, "first-party current-session fixture export must precede smoke validation");
  assert.match(plan, /LIVE_SMOKE_FIXTURE_ROOT must be empty before the current session/);
  assert.doesNotMatch(plan, /docker compose @recoveryCompose/);
  assert.match(plan, /release-backup --compose infra\/v2-029-upload-evidence\/compose\.yaml --recovery-compose infra\/v2-029-upload-evidence\/compose\.recovery-backup\.yaml --deployment-secrets-root \$plan08DeploymentSecretsRoot --report json/);
  assert.doesNotMatch(plan, /upload-backup\.ts create --workdir \/recovery\/staging/);
  assert.match(plan, /\$recoveryComplete = \$false/);
  assert.match(plan, /\$recoveryComplete = \$true/);
  assert.match(plan, /chmod 700 \$plan08ArtifactRoot \$recoveryPreAuthorityRoot \$recoveryPostAuthorityRoot \$recoveryCleanRoomRoot \$recoverySourceRoot/);
  assert.doesNotMatch(
    plan,
    /foreach \(\$privateRoot in @\(\$recoveryPreAuthorityRoot,\$recoveryPostAuthorityRoot,\$recoveryCleanRoomRoot\)\)/,
    "failure cleanup must retain crash-resumable restore authority roots",
  );
  assert.match(plan, /if \(\$recoveryComplete\) \{[\s\S]*foreach \(\$privateRoot in @\(\$recoveryPreAuthorityRoot,\$recoveryPostAuthorityRoot,\$recoveryCleanRoomRoot,\$recoverySourceRoot\)\)/);
  assert.match(plan, /Write-Warning "Plan 08 recovery is incomplete; retain private retry authority:/);
  assert.match(plan, /if \(\$recoveryComplete\) \{/);
});

test("Plan 00 and the incident runbook preserve the amended V2-029 authority", async () => {
  const index = await readFile(join(root, "docs/plans/V2-029/V2-029-00-plan-index.md"), "utf8");
  const incident = await readFile(join(root, "ops/runbooks/v2-029-upload-incident.md"), "utf8");
  const plan13Evidence = await readFile(join(root, "docs/release/production-readiness/v2-029/plan-13-verification.md"), "utf8");
  const plan12Evidence = await readFile(join(root, "docs/release/production-readiness/v2-029/plan-12-verification.md"), "utf8");
  const plan08Evidence = await readFile(join(root, "docs/release/production-readiness/v2-029/plan-08-verification.md"), "utf8");

  assert.match(index, /\| 12 \| Implementation complete; live evidence pending \|/);
  assert.match(index, /\| 13 \| Implementation complete; live evidence pending \|/);
  assert.doesNotMatch(incident, /Block Public Access|bucket-owner-enforced|CloudFront|\bOAC\b|workload identity|CORS/);
  assert.match(incident, /SeaweedFS/);
  assert.match(incident, /OpenBao/);
  assert.match(incident, /authenticated variant origin/i);
  assert.doesNotMatch(plan13Evidence, /Reviewed implementation SHA \(`V0`\)/);
  assert.match(plan13Evidence, /Plan 13 reviewed implementation SHA/);
  assert.doesNotMatch(plan12Evidence, /Plan 13 backup\/restore is not implemented/);
  assert.match(plan08Evidence, /Superseded Pre-Amendment Blocker Record \(Historical\)/);
  assert.match(plan08Evidence, /not current V2-029 authority/);
});
