import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { join, resolve } from "node:path";
import test from "node:test";
import { parse } from "yaml";

const root = resolve(".");
const infra = join(root, "infra/v2-029-upload-evidence");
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

  assert.match(source, /^FROM node:22\.16\.0-bookworm-slim@sha256:048ed02c5fd52e86fda6fbd2f6a76cf0d4492fd6c6fee9e2c463ed5108da0e34$/m);
  assert.match(source, /restic_0\.18\.1_linux_amd64\.bz2/);
  assert.match(source, /sha256:680838f19d67151adba227e1570cdd8af12c19cf1735783ed1ba928bc41f363d/);
  assert.match(source, /age-v1\.3\.1-linux-amd64\.tar\.gz/);
  assert.match(source, /sha256:bdc69c09cbdd6cf8b1f333d372a1f58247b3a33146406333e30c0f26e8f51377/);
  assert.match(source, /restic version \| grep -F 'restic 0\.18\.1 '/);
  assert.match(source, /test "\$\(age --version\)" = 'v1\.3\.1'/);
  assert.doesNotMatch(source, /:latest\b|\bcurl\b|\bwget\b/);
});

test("runs each recovery identity as one isolated fixed-argv job", async () => {
  const expected = {
    "backup-writer": {
      profile: "recovery-backup",
      command: ["create", "--workdir", "/recovery/staging", "--report", "/evidence/backup-create.json"],
      credentials: "offsite_backup_writer_credentials",
    },
    "restore-reader": {
      profile: "recovery-restore",
      command: ["drill", "--clean-room", "--snapshot-report", "/evidence/backup-create.json", "--report", "/evidence/backup-restore-report.json"],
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
    assert.deepEqual(Object.keys(model.services), [name]);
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
    assert.deepEqual(service.networks, ["backup-egress"]);
    assert.equal(service.ports, undefined);
    assert.equal(service.environment.AWS_SHARED_CREDENTIALS_FILE, `/run/secrets/${expected[name].credentials}`);
    assert.equal(service.environment.AWS_EC2_METADATA_DISABLED, "true");
    assert.equal(service.environment.RESTIC_REPOSITORY_FILE, "/run/secrets/offsite_backup_repository");
    assert.equal(service.environment.RESTIC_PASSWORD_FILE, "/run/secrets/offsite_backup_repository_password");
    assert.equal(service.environment.AWS_CA_BUNDLE, "/run/secrets/offsite_backup_ca_cert");
    assert.ok(service.secrets.includes(expected[name].credentials));
    assert.deepEqual(model.networks, { "backup-egress": {} });
    for (const secret of service.secrets) {
      assert.match(model.secrets[secret].file, /^\$\{ZAPNA_V2_029_[A-Z0-9_]+:\?[^}]+\}$/);
    }
  }
});

test("never co-mounts writer, reader, and destructive prune authority", async () => {
  const models = Object.fromEntries(await Promise.all(Object.entries(jobs).map(async ([name, filename]) => [
    name, await compose(filename),
  ])));
  const mounted = Object.fromEntries(Object.entries(models).map(([name, model]) => [
    name, new Set(model.services[name].secrets),
  ]));

  assert.ok(mounted["backup-writer"].has("upload_backup_age_recipients"));
  assert.ok(!mounted["backup-writer"].has("offsite_restore_reader_credentials"));
  assert.ok(!mounted["backup-writer"].has("offsite_backup_pruner_credentials"));
  assert.ok(!mounted["restore-reader"].has("offsite_backup_writer_credentials"));
  assert.ok(!mounted["restore-reader"].has("offsite_backup_pruner_credentials"));
  assert.ok(!mounted["backup-pruner"].has("offsite_backup_writer_credentials"));
  assert.ok(!mounted["backup-pruner"].has("offsite_restore_reader_credentials"));
  assert.ok(mounted["backup-pruner"].has("offsite_backup_pruner_authorization"));

  for (const model of Object.values(models)) {
    assert.doesNotMatch(JSON.stringify(model), /unseal|openbao.*root|production.*s3.*credential/i);
  }

  const base = await readFile(join(infra, "compose.yaml"), "utf8");
  assert.doesNotMatch(base, /offsite_backup_pruner|offsite_restore_reader|offsite_backup_writer/);
});
