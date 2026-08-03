import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { fileURLToPath } from "node:url";

import { uploadRCImages } from "./upload-rc-contract.ts";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const libraryPath = join(repoRoot, "infra/v2-029-upload-evidence/lib/file-secret.lib");
const providerLibraryPath = join(repoRoot, "infra/v2-029-upload-evidence/lib/provider-environment.lib");
const rendererPath = join(repoRoot, "infra/v2-029-upload-evidence/seaweed/render-seaweed-config.sh");
const seaweedDataPreparationPath = join(repoRoot, "infra/v2-029-upload-evidence/seaweed/prepare-data.sh");
const coreLauncherPath = join(repoRoot, "infra/v2-029-upload-evidence/run-core-tests.sh");
const coreServiceLauncherPath = join(repoRoot, "infra/v2-029-upload-evidence/run-core-service.sh");
const coreRuntimeEnvironmentLibraryPath = join(repoRoot, "infra/v2-029-upload-evidence/lib/core-runtime-environment.lib");
const attendedInputPath = join(repoRoot, "scripts/v2-029/openbao-attended-input.ps1");

test("attended stdin reader stops after the 64 KiB limit plus one detection byte", async () => {
  const { readBoundedAttendedInput } = await import("./upload-rc-secrets.ts");
  let supplied = 0;
  const requested = [];
  assert.throws(() => readBoundedAttendedInput((_fd, buffer, offset, length) => {
    requested.push(length);
    const count = Math.min(length, 70 * 1024 - supplied);
    buffer.fill(88, offset, offset + count);
    supplied += count;
    return count;
  }), /attended input is too large/);
  assert.equal(supplied, 64 * 1024 + 1);
  assert.ok(requested.reduce((sum, value) => sum + value, 0) <= 64 * 1024 + 1);
});

test("OpenBao runtime token reader accepts one bounded authority and rejects extra records", async (t) => {
  const { readOpenBaoRuntimeToken } = await import("./upload-rc-secrets.ts");
  const directory = await mkdtemp(join(tmpdir(), "v2-029-runtime-token-reader-"));
  t.after(() => rm(directory, { recursive: true, force: true }));
  const path = join(directory, "runtime-token");
  await writeFile(path, "runtime-token-sentinel-value\n", { mode: 0o600 });
  assert.equal(readOpenBaoRuntimeToken(path), "runtime-token-sentinel-value");
  await writeFile(path, "runtime-token-sentinel-value\nsecond-token-sentinel-value\n", { mode: 0o600 });
  assert.throws(() => readOpenBaoRuntimeToken(path), /runtime token input is invalid/);
});

test("PowerShell attended entry emits only the closed stdin JSON contract", async () => {
  const source = await readFile(attendedInputPath, "utf8");
  assert.match(source, /Read-Host[^\n]*-AsSecureString/);
  assert.match(source, /\[Console\]::Out\.Write\(\$json\)/);
  assert.match(source, /64 \* 1024/);
  assert.match(source, /unseal_shares/);
  assert.match(source, /initial_root_token/);
  assert.match(source, /SingleSecret/);
  assert.doesNotMatch(source, /Tee-Object|Set-Content|Out-File|Start-Transcript|Write-Output/);
});

test("shared file-secret library accepts one bounded token and rejects extra lines", async (t) => {
  const directory = await mkdtemp(join(tmpdir(), "v2-029-file-secret-"));
  t.after(() => rm(directory, { recursive: true, force: true }));
  const secretPath = join(directory, "secret");
  const baseArgs = [
    "run", "--rm", "--entrypoint", "/bin/sh",
    "--mount", `type=bind,source=${libraryPath},target=/opt/file-secret.lib,readonly`,
    "--mount", `type=bind,source=${secretPath},target=/run/secret,readonly`,
    uploadRCImages.seaweed,
    "-ec", '. /opt/file-secret.lib; value=$(read_bounded_file_secret /run/secret 32 32); [ "${#value}" -eq 32 ]',
  ];

  await writeFile(secretPath, `${"A".repeat(32)}\n`, { mode: 0o600 });
  const accepted = spawnSync("docker", baseArgs, { cwd: repoRoot, encoding: "utf8", shell: false });
  assert.equal(accepted.status, 0, `${accepted.stderr}\n${accepted.stdout}`);
  assert.equal(accepted.stdout, "");

  await writeFile(secretPath, `${"A".repeat(32)}\n\n`, { mode: 0o600 });
  const rejected = spawnSync("docker", baseArgs, { cwd: repoRoot, encoding: "utf8", shell: false });
  assert.notEqual(rejected.status, 0);
  assert.equal(rejected.stdout, "");
});

test("shared provider-environment parser rejects duplicate, unknown, and missing keys through both consumers", async (t) => {
  const directory = await mkdtemp(join(tmpdir(), "v2-029-provider-environment-"));
  t.after(() => rm(directory, { recursive: true, force: true }));
  const providerPath = join(directory, "provider.env");
  const tokenPath = join(directory, "token");
  const credentialsPath = join(directory, "credentials");
  const postgresPath = join(directory, "postgres");
  const cursorPath = join(directory, "catalog-read-cursor");
  const fakeCommandPath = join(directory, "fake-command");
  await writeFile(tokenPath, `${"T".repeat(32)}\n`, { mode: 0o600 });
  await writeFile(credentialsPath, `[default]\naws_access_key_id=${"A".repeat(20)}\naws_secret_access_key=${"s".repeat(32)}\n`, { mode: 0o600 });
  await writeFile(postgresPath, `${"P".repeat(32)}\n`, { mode: 0o600 });
  await writeFile(cursorPath, `${"C".repeat(32)}\n`, { mode: 0o600 });
  await writeFile(fakeCommandPath, "#!/bin/sh\nexit 0\n", { mode: 0o755 });

  const consumers = [
    {
      name: "seaweed renderer",
      mounts: [
        [rendererPath, "/opt/zapna/render-seaweed-config.sh"],
        [seaweedDataPreparationPath, "/opt/zapna/prepare-seaweed-data.sh"],
        [libraryPath, "/opt/zapna/file-secret.lib"],
        [providerLibraryPath, "/opt/zapna/provider-environment.lib"],
        [tokenPath, "/run/secrets/openbao_transit_token"],
        [credentialsPath, "/run/secrets/upload_s3_credentials"],
        [fakeCommandPath, "/usr/bin/weed"],
      ],
      command: ["/opt/zapna/render-seaweed-config.sh", "version"],
    },
    {
      name: "core test launcher",
      mounts: [
        [coreLauncherPath, "/usr/local/bin/run-core-tests.sh"],
        [coreRuntimeEnvironmentLibraryPath, "/usr/local/lib/zapna-core-runtime-environment.lib"],
        [libraryPath, "/usr/local/lib/zapna-file-secret.lib"],
        [providerLibraryPath, "/usr/local/lib/zapna-provider-environment.lib"],
        [postgresPath, "/run/secrets/postgres_app_password"],
        [fakeCommandPath, "/usr/local/bin/go"],
      ],
      command: ["/usr/local/bin/run-core-tests.sh", "./internal/uploads"],
    },
    {
      name: "core service launcher",
      mounts: [
        [coreServiceLauncherPath, "/usr/local/bin/run-core-service.sh"],
        [coreRuntimeEnvironmentLibraryPath, "/usr/local/lib/zapna-core-runtime-environment.lib"],
        [libraryPath, "/usr/local/lib/zapna-file-secret.lib"],
        [providerLibraryPath, "/usr/local/lib/zapna-provider-environment.lib"],
        [postgresPath, "/run/secrets/postgres_app_password"],
        [tokenPath, "/run/secrets/upload_variant_origin_token"],
        [cursorPath, "/run/secrets/catalog_read_cursor_secret"],
        [fakeCommandPath, "/usr/local/bin/core"],
      ],
      command: ["/usr/local/bin/run-core-service.sh"],
    },
  ];
  const invalid = {
    duplicate: "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n",
    unknown: "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\nUNKNOWN=value\n",
    missing: "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\n",
  };

  const invoke = (consumer) => {
    const mounts = [...consumer.mounts, [providerPath, "/run/secrets/upload_provider_environment"]]
      .flatMap(([source, target]) => ["--mount", `type=bind,source=${source},target=${target},readonly`]);
    return spawnSync("docker", ["run", "--rm", "--entrypoint", "/bin/sh", "--tmpfs", "/run/seaweed-config", ...mounts, uploadRCImages.seaweed, ...consumer.command], {
      cwd: repoRoot,
      encoding: "utf8",
      shell: false,
    });
  };

  await writeFile(providerPath, "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n", { mode: 0o600 });
  for (const consumer of consumers) {
    const accepted = invoke(consumer);
    assert.equal(accepted.status, 0, `${consumer.name}: ${accepted.stderr}`);
    assert.equal(accepted.stdout, "");
  }

  for (const [fixture, content] of Object.entries(invalid)) {
    await writeFile(providerPath, content, { mode: 0o600 });
    for (const consumer of consumers) {
      const result = invoke(consumer);
      assert.notEqual(result.status, 0, `${consumer.name} accepted ${fixture}`);
      assert.equal(result.stdout, "");
    }
  }
});

test("core service launcher derives runtime-only values without exposing secret material", async (t) => {
  const directory = await mkdtemp(join(tmpdir(), "v2-029-core-service-launcher-"));
  t.after(() => rm(directory, { recursive: true, force: true }));
  const providerPath = join(directory, "provider.env");
  const tokenPath = join(directory, "origin-token");
  const postgresPath = join(directory, "postgres");
  const cursorPath = join(directory, "catalog-read-cursor");
  const fakeCorePath = join(directory, "core");
  const token = "SYNTHETIC_variant_origin_token_1234567890";
  const cursorSecret = "SYNTHETIC_catalog_read_cursor_secret_1234567890";
  const tokenHash = createHash("sha256").update(token).digest("hex");
  await writeFile(providerPath, "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n", { mode: 0o600 });
  await writeFile(tokenPath, `${token}\n`, { mode: 0o600 });
  await writeFile(postgresPath, `${"P".repeat(32)}\n`, { mode: 0o600 });
  await writeFile(cursorPath, `${cursorSecret}\n`, { mode: 0o600 });
  await writeFile(fakeCorePath, `#!/bin/sh\nset -eu\n[ "$ZAPNA_CORE_UPLOAD_S3_BUCKET" = zapna-private-uploads ] || exit 91\n[ "$ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID" = zapna-v2-029-upload ] || exit 92\n[ "$ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SERVICE_TOKEN_SHA256" = ${tokenHash} ] || exit 93\n[ "$ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET" = ${cursorSecret} ] || exit 94\ncase "$ZAPNA_DATABASE_URL" in postgres://zapna_v2029_test:*@postgres:5432/zapna_v2029_test?sslmode=disable) ;; *) exit 95 ;; esac\n`, { mode: 0o755 });

  const mountPairs = [
    [coreServiceLauncherPath, "/usr/local/bin/run-core-service.sh"],
    [coreRuntimeEnvironmentLibraryPath, "/usr/local/lib/zapna-core-runtime-environment.lib"],
    [libraryPath, "/usr/local/lib/zapna-file-secret.lib"],
    [providerLibraryPath, "/usr/local/lib/zapna-provider-environment.lib"],
    [providerPath, "/run/secrets/upload_provider_environment"],
    [tokenPath, "/run/secrets/upload_variant_origin_token"],
    [postgresPath, "/run/secrets/postgres_app_password"],
    [cursorPath, "/run/secrets/catalog_read_cursor_secret"],
    [fakeCorePath, "/usr/local/bin/core"],
  ];
  const mountArguments = (pairs) => pairs.flatMap(([source, target]) => ["--mount", `type=bind,source=${source},target=${target},readonly`]);
  const invoke = (pairs = mountPairs) => spawnSync("docker", ["run", "--rm", "--entrypoint", "/bin/sh", ...mountArguments(pairs), uploadRCImages.seaweed, "/usr/local/bin/run-core-service.sh"], {
    cwd: repoRoot,
    encoding: "utf8",
    shell: false,
  });

  const accepted = invoke();
  assert.equal(accepted.status, 0, `${accepted.stderr}\n${accepted.stdout}`);
  assert.equal(accepted.stdout, "");
  assert.equal(accepted.stderr, "");

  await writeFile(tokenPath, `${token}\nsecond-token-authority\n`, { mode: 0o600 });
  const rejected = invoke();
  assert.equal(rejected.status, 78);
  assert.equal(rejected.stdout, "");
  assert.doesNotMatch(rejected.stderr, new RegExp(token));

  await writeFile(tokenPath, `${token}\n`, { mode: 0o600 });
  const missingCursor = invoke(mountPairs.filter(([, target]) => target !== "/run/secrets/catalog_read_cursor_secret"));
  assert.equal(missingCursor.status, 78);
  assert.equal(missingCursor.stdout, "");

  for (const invalid of ["short\n", `${cursorSecret}\nsecond-line\n`, `${"C".repeat(129)}\n`]) {
    await writeFile(cursorPath, invalid, { mode: 0o600 });
    const invalidCursor = invoke();
    assert.equal(invalidCursor.status, 78);
    assert.equal(invalidCursor.stdout, "");
    assert.doesNotMatch(invalidCursor.stderr, /short|second-line|C{32}/);
  }
});
